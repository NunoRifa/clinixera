//go:build integration

package command

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"clinixera/internal/audit"
	"clinixera/internal/testsupport/disposable"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type commitFaultDB struct {
	pool        *pgxpool.Pool
	mode        string
	begins      int
	afterCommit func(context.Context) error
}

func (d *commitFaultDB) BeginTx(ctx context.Context, options pgx.TxOptions) (pgx.Tx, error) {
	d.begins++
	if d.mode == "recovery-unavailable" && d.begins > 1 {
		return nil, errors.New("synthetic recovery pool unavailable")
	}
	tx, err := d.pool.BeginTx(ctx, options)
	if err != nil {
		return nil, err
	}
	if d.begins == 1 || d.mode == "always-40001" {
		return &commitFaultTx{Tx: tx, mode: d.mode, afterCommit: d.afterCommit}, nil
	}
	return tx, nil
}

type commitFaultTx struct {
	pgx.Tx
	mode        string
	afterCommit func(context.Context) error
}

func (t *commitFaultTx) Commit(ctx context.Context) error {
	switch t.mode {
	case "40001", "40P01", "always-40001":
		if err := t.Tx.Rollback(ctx); err != nil {
			return err
		}
		code := t.mode
		if code == "always-40001" {
			code = "40001"
		}
		return &pgconn.PgError{Code: code, Message: "synthetic known rollback"}
	case "lost", "recovery-unavailable":
		if err := t.Tx.Commit(ctx); err != nil {
			return err
		}
		if t.afterCommit != nil {
			if err := t.afterCommit(ctx); err != nil {
				return err
			}
		}
		return errors.New("synthetic lost acknowledgement")
	case "absent":
		if err := t.Tx.Rollback(ctx); err != nil {
			return err
		}
		return errors.New("synthetic lost connection before confirmed commit")
	default:
		return t.Tx.Commit(ctx)
	}
}
func TestRequestVersionAndRecovery(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	t.Setenv("SIMRS_TEST_DISPOSABLE", "1")
	db, err := disposable.Start(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		c, stop := context.WithTimeout(context.Background(), 15*time.Second)
		defer stop()
		if err := db.Close(c); err != nil {
			t.Error(err)
		}
	})
	for _, name := range []string{"00001_access_audit.sql", "00004_command_receipts.sql", "00005_command_origin_version.sql"} {
		raw, err := os.ReadFile("../../../migrations/" + name)
		if err != nil {
			t.Fatal(err)
		}
		if err = db.WithTx(ctx, func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, strings.Split(string(raw), "-- +goose Down")[0])
			return err
		}); err != nil {
			t.Fatal(err)
		}
	}
	err = db.WithConn(ctx, func(owner *pgx.Conn) error {
		if _, err := owner.Exec(ctx, `CREATE TABLE public.version_probe(id int PRIMARY KEY, version bigint NOT NULL); INSERT INTO public.version_probe VALUES(1,1); CREATE TABLE public.recovery_effects(request_key text PRIMARY KEY); CREATE TABLE public.recovery_grants(enabled boolean NOT NULL); INSERT INTO public.recovery_grants VALUES(true)`); err != nil {
			return err
		}
		config, err := pgxpool.ParseConfig("")
		if err != nil {
			return err
		}
		password := make([]byte, 32)
		if _, err := rand.Read(password); err != nil {
			return err
		}
		if _, err := owner.Exec(ctx, "CREATE ROLE recovery_app LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOINHERIT NOREPLICATION NOBYPASSRLS PASSWORD '"+hex.EncodeToString(password)+"'"); err != nil {
			return errors.New("recovery role setup failed")
		}
		if _, err := owner.Exec(ctx, `GRANT USAGE ON SCHEMA commands,audit,public TO recovery_app;
            GRANT SELECT ON commands.receipts,public.recovery_grants,public.version_probe TO recovery_app;
            GRANT INSERT(facility_id,actor_id,command,request_key,fingerprint,origin_if_match),UPDATE(key_id,result) ON commands.receipts TO recovery_app;
            GRANT INSERT(id,facility_id,actor_id,command,request_key,kind,resource_id) ON commands.outbox TO recovery_app;
            GRANT INSERT ON public.recovery_effects TO recovery_app;
            GRANT UPDATE(version) ON public.version_probe TO recovery_app;
            GRANT INSERT(actor_id,facility_id,unit_id,resource_id,correlation_id,action) ON audit.events TO recovery_app;`); err != nil {
			return err
		}
		config.ConnConfig = owner.Config()
		config.ConnConfig.User = "recovery_app"
		config.ConnConfig.Password = hex.EncodeToString(password)
		config.ConnConfig.RuntimeParams = map[string]string{}
		config.ConnConfig.Fallbacks = nil
		config.MaxConns = 3
		config.MinConns = 0
		pool, err := pgxpool.NewWithConfig(ctx, config)
		if err != nil {
			return err
		}
		defer pool.Close()
		keys := fixtureKeys(t)
		executor, err := NewExecutor(pool, keys, "v1")
		if err != nil {
			return err
		}
		deniedGrant := errors.New("synthetic current grant denied")
		readonlyChecks := 0
		authorize := func(c context.Context, tx pgx.Tx) error {
			var user, readonly string
			var allowed, elevated, owns bool
			err := tx.QueryRow(c, `SELECT current_user,current_setting('transaction_read_only'),g.enabled,
                r.rolsuper OR r.rolcreatedb OR r.rolcreaterole OR r.rolbypassrls,
                EXISTS(SELECT 1 FROM pg_class WHERE relnamespace IN ('commands'::regnamespace,'audit'::regnamespace) AND relowner=r.oid)
                FROM public.recovery_grants g CROSS JOIN pg_roles r WHERE r.rolname=current_user`).Scan(&user, &readonly, &allowed, &elevated, &owns)
			if err != nil {
				return err
			}
			if user != "recovery_app" || elevated || owns {
				return errors.New("unexpected recovery role")
			}
			if readonly == "on" {
				readonlyChecks++
			}
			if !allowed {
				return deniedGrant
			}
			return nil
		}
		resourceID := "30000000-0000-4000-8000-000000000001"
		writeEffects := func(c context.Context, tx pgx.Tx, key string) error {
			if _, err := tx.Exec(c, "INSERT INTO public.recovery_effects VALUES($1)", key); err != nil {
				return err
			}
			if err := audit.Append(c, tx, audit.Entry{ActorID: fixtureScope.ActorID, FacilityID: fixtureScope.FacilityID, ResourceID: resourceID, CorrelationID: resourceID, Action: "medication.dispense.approve"}); err != nil {
				return err
			}
			// Event ID is generated in the test before each write; only randomness, no business effect.
			raw := make([]byte, 16)
			if _, err := rand.Read(raw); err != nil {
				return err
			}
			raw[6] = (raw[6] & 15) | 64
			raw[8] = (raw[8] & 63) | 128
			hexID := hex.EncodeToString(raw)
			eventID := hexID[:8] + "-" + hexID[8:12] + "-" + hexID[12:16] + "-" + hexID[16:20] + "-" + hexID[20:]
			_, err := tx.Exec(c, `INSERT INTO commands.outbox(id,facility_id,actor_id,command,request_key,kind,resource_id) VALUES($1::uuid,$2::uuid,$3::uuid,$4,$5,'synthetic.recovery',$6::uuid)`, eventID, fixtureScope.FacilityID, fixtureScope.ActorID, fixtureScope.Command, key, resourceID)
			return err
		}
		counts := func(t *testing.T, key string, want int) {
			t.Helper()
			for _, table := range []string{"public.recovery_effects", "commands.outbox", "commands.receipts"} {
				var got int
				if err := owner.QueryRow(ctx, "SELECT count(*) FROM "+table+" WHERE request_key=$1", key).Scan(&got); err != nil {
					t.Fatal(err)
				}
				if got != want {
					t.Fatalf("%s key%s got%d want%d", table, key, got, want)
				}
			}
		}
		auditCount := func(t *testing.T) int {
			t.Helper()
			var n int
			if err := owner.QueryRow(ctx, "SELECT count(*) FROM audit.events").Scan(&n); err != nil {
				t.Fatal(err)
			}
			return n
		}
		request := func(t *testing.T, header string) Request {
			t.Helper()
			r, e := NewRequest("PATCH", "/api/v1/synthetic/1", "v1", []byte(`{"value":"synthetic"}`), header)
			if e != nil {
				t.Fatal(e)
			}
			return r
		}
		t.Run("committed retry with old ETag replays", func(t *testing.T) {
			old, _ := ETag(1)
			r := request(t, old)
			action := func(c context.Context, tx pgx.Tx) (Result, error) {
				var version int64
				if e := tx.QueryRow(c, "SELECT version FROM public.version_probe WHERE id=1 FOR UPDATE").Scan(&version); e != nil {
					return Result{}, e
				}
				if e := r.CheckVersion(version); e != nil {
					return Result{}, e
				}
				tag, e := tx.Exec(c, "UPDATE public.version_probe SET version=version+1 WHERE id=1 AND version=$1", version)
				if e != nil {
					return Result{}, e
				}
				if tag.RowsAffected() != 1 {
					return Result{}, ErrPreconditionFailed
				}
				etag, _ := ETag(version + 1)
				return Result{Status: 200, ETag: etag, Body: []byte(`{"saved":true}`)}, nil
			}
			first, e := executor.Execute(ctx, fixtureScope, "version", r, authorize, action)
			if e != nil {
				t.Fatal(e)
			}
			replay, e := executor.Execute(ctx, fixtureScope, "version", r, authorize, func(context.Context, pgx.Tx) (Result, error) {
				t.Fatal("old ETag replay ran action")
				return Result{}, nil
			})
			if e != nil || string(first.Body) != string(replay.Body) || first.ETag != replay.ETag {
				t.Fatal("old ETag replay failed", e)
			}
			var origin string
			if e := owner.QueryRow(ctx, "SELECT origin_if_match FROM commands.receipts WHERE request_key='version'").Scan(&origin); e != nil || origin != old {
				t.Fatal("origin IfMatch not persisted", e)
			}
			for _, tc := range []struct {
				key, header string
				want        error
			}{{"missing", "", ErrPreconditionRequired}, {"stale", old, ErrPreconditionFailed}} {
				req := request(t, tc.header)
				_, e := executor.Execute(ctx, fixtureScope, tc.key, req, authorize, func(c context.Context, tx pgx.Tx) (Result, error) {
					var current int64
					if e := tx.QueryRow(c, "SELECT version FROM public.version_probe WHERE id=1 FOR UPDATE").Scan(&current); e != nil {
						return Result{}, e
					}
					return Result{}, req.CheckVersion(current)
				})
				if !errors.Is(e, tc.want) {
					t.Fatalf("%s got%v want%v", tc.key, e, tc.want)
				}
			}
			var version int64
			if e := owner.QueryRow(ctx, "SELECT version FROM public.version_probe WHERE id=1").Scan(&version); e != nil || version != 2 {
				t.Fatal("stale/missing version changed resource", version, e)
			}
		})
		for _, mode := range []string{"40001", "40P01", "lost", "absent"} {
			t.Run(mode, func(t *testing.T) {
				fault := &commitFaultDB{pool: pool, mode: mode}
				e, err := NewExecutor(pool, keys, "v1")
				if err != nil {
					t.Fatal(err)
				}
				e.db = fault
				beforeAudit := auditCount(t)
				beforeReadonly := readonlyChecks
				calls, auths := 0, 0
				result, err := e.Execute(ctx, fixtureScope, mode, request(t, ""), func(c context.Context, tx pgx.Tx) error { auths++; return authorize(c, tx) }, func(c context.Context, tx pgx.Tx) (Result, error) {
					calls++
					return Result{Status: 201, Body: []byte(`{"created":true}`)}, writeEffects(c, tx, mode)
				})
				wantCalls := 1
				if mode == "40001" || mode == "40P01" {
					wantCalls = 2
				}
				if mode == "absent" {
					if !errors.Is(err, ErrOutcomeUnconfirmed) || len(result.Body) != 0 {
						t.Fatal("absent receipt not unknown", err)
					}
				} else if err != nil || result.Status != 201 {
					t.Fatal("retry/recovery failed", err)
				}
				if calls != wantCalls {
					t.Fatalf("action calls=%d want%d", calls, wantCalls)
				}
				if fault.begins < 2 || auths < 3 {
					t.Fatal("new transaction/current authorization not used", fault.begins, auths)
				}
				var count int
				if err := owner.QueryRow(ctx, "SELECT count(*) FROM public.recovery_effects WHERE request_key=$1", mode).Scan(&count); err != nil {
					t.Fatal(err)
				}
				want := 1
				if mode == "absent" {
					want = 0
				}
				if count != want {
					t.Fatal("effect count", count, want)
				}
				counts(t, mode, want)
				if delta := auditCount(t) - beforeAudit; delta != want {
					t.Fatalf("audit delta%d want%d", delta, want)
				}
				if (mode == "lost" || mode == "absent") && readonlyChecks != beforeReadonly+1 {
					t.Fatal("reconciliation did not use read-only authorization")
				}
				if (mode == "40001" || mode == "40P01") && readonlyChecks != beforeReadonly {
					t.Fatal("known rollback unexpectedly reconciled")
				}

			})
		}
		t.Run("bounded retries stop after three rolled back attempts", func(t *testing.T) {
			fault := &commitFaultDB{pool: pool, mode: "always-40001"}
			e, err := NewExecutor(pool, keys, "v1")
			if err != nil {
				t.Fatal(err)
			}
			e.db = fault
			beforeAudit := auditCount(t)
			calls := 0
			_, err = e.Execute(ctx, fixtureScope, "bounded", request(t, ""), authorize, func(c context.Context, tx pgx.Tx) (Result, error) {
				calls++
				return Result{Status: 200, Body: []byte(`{}`)}, writeEffects(c, tx, "bounded")
			})
			if !errors.Is(err, ErrUnavailable) || calls != 3 || fault.begins != 3 {
				t.Fatal("retry limit not enforced", calls, fault.begins, err)
			}
			counts(t, "bounded", 0)
			if auditCount(t) != beforeAudit {
				t.Fatal("exhausted retries left audit evidence")
			}
		})
		for _, mode := range []string{"denied", "recovery-unavailable"} {
			t.Run("recovery "+mode, func(t *testing.T) {
				faultMode := "lost"
				if mode == "recovery-unavailable" {
					faultMode = mode
				}
				fault := &commitFaultDB{pool: pool, mode: faultMode}
				if mode == "denied" {
					fault.afterCommit = func(c context.Context) error {
						_, err := owner.Exec(c, "UPDATE public.recovery_grants SET enabled=false")
						return err
					}
					t.Cleanup(func() {
						cleanup, cancel := context.WithTimeout(context.Background(), time.Second)
						defer cancel()
						if _, err := owner.Exec(cleanup, "UPDATE public.recovery_grants SET enabled=true"); err != nil {
							t.Error(err)
						}
					})
				}
				e, err := NewExecutor(pool, keys, "v1")
				if err != nil {
					t.Fatal(err)
				}
				e.db = fault
				beforeAudit, beforeReadonly := auditCount(t), readonlyChecks
				auths, calls := 0, 0
				result, err := e.Execute(ctx, fixtureScope, "recovery-"+mode, request(t, ""), func(c context.Context, tx pgx.Tx) error {
					auths++
					return authorize(c, tx)
				}, func(c context.Context, tx pgx.Tx) (Result, error) {
					calls++
					return Result{Status: 201, Body: []byte(`{}`)}, writeEffects(c, tx, "recovery-"+mode)
				})
				want := ErrOutcomeUnconfirmed
				if mode == "denied" {
					want = deniedGrant
				}
				if !errors.Is(err, want) || len(result.Body) != 0 || calls != 1 {
					t.Fatal("recovery exposed body or retried action", calls, err)
				}
				counts(t, "recovery-"+mode, 1)
				if auditCount(t) != beforeAudit+1 {
					t.Fatal("uncertain response lost committed audit")
				}
				if mode == "denied" && (auths != 3 || readonlyChecks != beforeReadonly+1) {
					t.Fatal("revocation not read in read-only recovery")
				}
				if mode == "recovery-unavailable" && (auths != 2 || readonlyChecks != beforeReadonly) {
					t.Fatal("unavailable recovery invoked authorization")
				}
			})
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
