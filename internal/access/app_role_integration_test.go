//go:build integration

package access

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// Called only inside the disposable harness's guarded WithConn callback.
func connectAppRole(t *testing.T, ctx context.Context, owner *pgx.Conn) *pgx.Conn {
	t.Helper()
	password, err := opaqueID()
	if err != nil {
		t.Fatal("app-role fixture entropy unavailable")
	}
	// opaqueID is generated base64url, never caller input or a persistent credential.
	if _, err = owner.Exec(ctx, "CREATE ROLE c02_app LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOINHERIT NOREPLICATION NOBYPASSRLS PASSWORD '"+password+"'"); err != nil {
		t.Fatal("app-role fixture creation failed")
	}
	database := pgx.Identifier{owner.Config().Database}.Sanitize()
	if _, err = owner.Exec(ctx, "REVOKE CREATE,TEMPORARY ON DATABASE "+database+" FROM PUBLIC"); err != nil {
		t.Fatal(err)
	}
	if _, err = owner.Exec(ctx, `REVOKE CREATE ON SCHEMA public FROM PUBLIC;
        GRANT USAGE ON SCHEMA access,audit TO c02_app;
        GRANT SELECT ON access.principals,access.grants,access.sessions,access.login_flows TO c02_app;
        GRANT INSERT(id_hash,actor_id,facility_id,issuer,subject,key_id,payload,expires_at),UPDATE(revoked_at) ON access.sessions TO c02_app;
        GRANT INSERT(state_hash,binding_hash,key_id,payload),DELETE,UPDATE(expires_at) ON access.login_flows TO c02_app;
        GRANT INSERT(actor_id,facility_id,unit_id,resource_id,correlation_id,action) ON audit.events TO c02_app;`); err != nil {
		t.Fatal(err)
	}
	cfg := owner.Config()
	cfg.User, cfg.Password = "c02_app", password
	cfg.RuntimeParams = map[string]string{}
	cfg.Fallbacks = nil
	app, err := pgx.ConnectConfig(ctx, cfg)
	if err != nil {
		t.Fatal("app-role fixture connection failed")
	}
	t.Cleanup(func() {
		cleanup, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		if err := app.Close(cleanup); err != nil {
			t.Error("app-role fixture close failed")
		}
	})
	var current, session string
	var elevated, member, ownerOfObjects bool
	err = app.QueryRow(ctx, `SELECT current_user,session_user,
        rolsuper OR rolcreatedb OR rolcreaterole OR rolinherit OR rolreplication OR rolbypassrls,
        EXISTS(SELECT 1 FROM pg_auth_members WHERE member=r.oid),
        EXISTS(SELECT 1 FROM pg_class WHERE relnamespace IN ('access'::regnamespace,'audit'::regnamespace) AND relowner=r.oid)
        OR EXISTS(SELECT 1 FROM pg_namespace WHERE nspname IN ('access','audit') AND nspowner=r.oid)
        FROM pg_roles AS r WHERE rolname=current_user`).Scan(&current, &session, &elevated, &member, &ownerOfObjects)
	if err != nil || current != "c02_app" || session != "c02_app" || elevated || member || ownerOfObjects {
		t.Fatal("app-role fixture is not an independent unprivileged login")
	}
	return app
}

func assertAppRoleDenials(t *testing.T, ctx context.Context, app *pgx.Conn) {
	t.Helper()
	for _, privilege := range []string{"UPDATE", "DELETE", "TRUNCATE"} {
		var allowed bool
		if err := app.QueryRow(ctx, "SELECT has_table_privilege(current_user,'audit.events',$1)", privilege).Scan(&allowed); err != nil || allowed {
			t.Fatalf("audit %s effective table privilege: allowed=%v err=%v", privilege, allowed, err)
		}
	}
	var columnUpdate bool
	if err := app.QueryRow(ctx, "SELECT has_any_column_privilege(current_user,'audit.events','UPDATE')").Scan(&columnUpdate); err != nil || columnUpdate {
		t.Fatalf("audit effective column UPDATE privilege: allowed=%v err=%v", columnUpdate, err)
	}
	for _, tc := range []struct{ name, sql string }{
		{"read audit", "SELECT * FROM audit.events"},
		{"edit audit", "UPDATE audit.events SET action='session.read'"},
		{"delete audit", "DELETE FROM audit.events"},
		{"truncate audit", "TRUNCATE audit.events"},
		{"forge audit time", "INSERT INTO audit.events(occurred_at) VALUES(clock_timestamp())"},
		{"forge audit id", "INSERT INTO audit.events(id) OVERRIDING SYSTEM VALUE VALUES(1)"},
		{"reset audit sequence", "SELECT setval('audit.events_id_seq',1)"},
		{"insert principal", "INSERT INTO access.principals(issuer,subject,actor_id,facility_id) VALUES('https://synthetic.invalid','blocked','10000000-0000-4000-8000-000000000001','20000000-0000-4000-8000-000000000001')"},
		{"edit principal", "UPDATE access.principals SET enabled=true"},
		{"delete principal", "DELETE FROM access.principals"},
		{"insert grant", "INSERT INTO access.grants SELECT * FROM access.grants"},
		{"edit grant", "UPDATE access.grants SET permission='reports.export'"},
		{"delete grant", "DELETE FROM access.grants"},
		{"edit session identity", "UPDATE access.sessions SET actor_id=facility_id"},
		{"edit session payload", "UPDATE access.sessions SET payload=payload"},
		{"delete session", "DELETE FROM access.sessions"},
		{"truncate session", "TRUNCATE access.sessions"},
		{"create access table", "CREATE TABLE access.forbidden(id int)"},
		{"create audit table", "CREATE TABLE audit.forbidden(id int)"},
		{"create public table", "CREATE TABLE public.forbidden(id int)"},
		{"create schema", "CREATE SCHEMA forbidden"},
		{"create temp", "CREATE TEMP TABLE forbidden(id int)"},
		{"alter table", "ALTER TABLE access.sessions ADD COLUMN forbidden int"},
		{"drop table", "DROP TABLE access.sessions"},
		{"disable audit trigger", "ALTER TABLE audit.events DISABLE TRIGGER ALL"},
		{"assume owner", "SET ROLE postgres"},
		{"create role", "CREATE ROLE forbidden"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := app.Exec(ctx, tc.sql)
			var pgerr *pgconn.PgError
			if !errors.As(err, &pgerr) || pgerr.Code != "42501" {
				t.Fatalf("expected privilege denial SQLSTATE42501, got %v", err)
			}
		})
	}
}
