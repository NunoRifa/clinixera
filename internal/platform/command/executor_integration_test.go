//go:build integration

package command_test

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"clinixera/internal/audit"
	"clinixera/internal/integrations"
	"clinixera/internal/platform/command"
	"clinixera/internal/testsupport/disposable"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var scope = command.Scope{FacilityID: "10000000-0000-4000-8000-000000000001", ActorID: "20000000-0000-4000-8000-000000000001", Command: "synthetic.update"}

const resource = "30000000-0000-4000-8000-000000000001"

func fingerprint(body string) command.Request {
	raw, _ := json.Marshal(map[string]string{"fixture": body})
	request, err := command.NewRequest("POST", "/api/v1/synthetic/1", "v1", raw, "")
	if err != nil {
		panic("invalid static request fixture")
	}
	return request
}
func TestAtomicReceipts(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	t.Setenv("SIMRS_TEST_DISPOSABLE", "1")
	db, e := disposable.Start(ctx)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() {
		c, stop := context.WithTimeout(context.Background(), 15*time.Second)
		defer stop()
		if e := db.Close(c); e != nil {
			t.Error(e)
		}
	})
	for _, file := range []string{"00001_access_audit.sql", "00004_command_receipts.sql", "00005_command_origin_version.sql"} {
		raw, e := os.ReadFile("../../../migrations/" + file)
		if e != nil {
			t.Fatal(e)
		}
		if e = db.WithTx(ctx, func(tx pgx.Tx) error { _, e := tx.Exec(ctx, strings.Split(string(raw), "-- +goose Down")[0]); return e }); e != nil {
			t.Fatal(e)
		}
	}
	e = db.WithTx(ctx, func(tx pgx.Tx) error {
		_, e := tx.Exec(ctx, `CREATE TABLE public.synthetic_effects (request_key text PRIMARY KEY); CREATE TABLE public.synthetic_grant(enabled boolean NOT NULL); INSERT INTO public.synthetic_grant VALUES(true);`)
		return e
	})
	if e != nil {
		t.Fatal(e)
	}
	e = db.WithConn(ctx, func(owner *pgx.Conn) error {
		cfg, e := pgxpool.ParseConfig("")
		if e != nil {
			return e
		}
		password := make([]byte, 32)
		if _, err := rand.Read(password); err != nil {
			return err
		}
		if _, err := owner.Exec(ctx, "CREATE ROLE c03_app LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOINHERIT NOREPLICATION NOBYPASSRLS PASSWORD '"+hex.EncodeToString(password)+"'"); err != nil {
			return errors.New("command app-role setup failed")
		}
		if _, err := owner.Exec(ctx, `GRANT USAGE ON SCHEMA commands,audit,public TO c03_app;
          GRANT SELECT ON commands.receipts,public.synthetic_grant TO c03_app;
          GRANT INSERT(facility_id,actor_id,command,request_key,fingerprint,origin_if_match),UPDATE(key_id,result) ON commands.receipts TO c03_app;
          GRANT INSERT(id,facility_id,actor_id,command,request_key,kind,resource_id) ON commands.outbox TO c03_app;
          GRANT INSERT ON public.synthetic_effects TO c03_app;
          GRANT INSERT(actor_id,facility_id,unit_id,resource_id,correlation_id,action) ON audit.events TO c03_app;`); err != nil {
			return err
		}
		cfg.ConnConfig = owner.Config()
		cfg.ConnConfig.User = "c03_app"
		cfg.ConnConfig.Password = hex.EncodeToString(password)
		cfg.ConnConfig.RuntimeParams = map[string]string{}
		cfg.ConnConfig.Fallbacks = nil
		cfg.MaxConns = 4
		cfg.MinConns = 0
		pool, e := pgxpool.NewWithConfig(ctx, cfg)
		if e != nil {
			return e
		}
		defer pool.Close()
		key := make([]byte, 32)
		if _, e = rand.Read(key); e != nil {
			return e
		}
		keys := map[string][]byte{"v1": key}
		executor, e := command.NewExecutor(pool, keys, "v1")
		if e != nil {
			return e
		}
		denied := errors.New("synthetic permission denied")
		authorize := func(ctx context.Context, tx pgx.Tx) error {
			var enabled bool
			if e := tx.QueryRow(ctx, "SELECT enabled FROM public.synthetic_grant").Scan(&enabled); e != nil {
				return e
			}
			if !enabled {
				return denied
			}
			return nil
		}
		action := func(key string) func(context.Context, pgx.Tx) (command.Result, error) {
			return func(ctx context.Context, tx pgx.Tx) (command.Result, error) {
				if _, e := tx.Exec(ctx, "INSERT INTO public.synthetic_effects VALUES($1)", key); e != nil {
					return command.Result{}, e
				}
				if e := audit.Append(ctx, tx, audit.Entry{ActorID: scope.ActorID, FacilityID: scope.FacilityID, ResourceID: resource, CorrelationID: resource, Action: "medication.dispense.approve"}); e != nil {
					return command.Result{}, e
				}
				id := "40000000-0000-4000-8000-0000000000" + map[string]string{"first": "01", "parallel": "02", "rollback": "03", "cancel": "04"}[key]
				if e := integrations.AppendOutbox(ctx, tx, scope, key, integrations.Event{ID: id, Kind: "synthetic.changed", ResourceID: resource}); e != nil {
					return command.Result{}, e
				}
				return command.Result{Status: 201, ETag: `"v1"`, Body: []byte(`{"result":"synthetic-only"}`)}, nil
			}
		}
		counts := func(t *testing.T, key string, want int) {
			t.Helper()
			for _, table := range []string{"commands.receipts", "commands.outbox", "public.synthetic_effects"} {
				var n int
				if e := owner.QueryRow(ctx, "SELECT count(*) FROM "+table+" WHERE request_key=$1", key).Scan(&n); e != nil {
					t.Fatal(e)
				}
				if n != want {
					t.Fatalf("%s key%s rows=%d want%d", table, key, n, want)
				}
			}
		}
		t.Run("same key replays", func(t *testing.T) {
			first, e := executor.Execute(ctx, scope, "first", fingerprint("POST /synthetic/1 {} v1"), authorize, action("first"))
			if e != nil || first.Status != 201 {
				t.Fatal("first execution", e)
			}
			replay, e := executor.Execute(ctx, scope, "first", fingerprint("POST /synthetic/1 {} v1"), authorize, func(context.Context, pgx.Tx) (command.Result, error) {
				t.Fatal("replay executed action")
				return command.Result{}, nil
			})
			if e != nil || string(replay.Body) != string(first.Body) || replay.ETag != first.ETag {
				t.Fatal("replay mismatch", e)
			}
			counts(t, "first", 1)
			var sealed []byte
			if e := owner.QueryRow(ctx, "SELECT result FROM commands.receipts WHERE request_key='first'").Scan(&sealed); e != nil {
				t.Fatal(e)
			}
			if strings.Contains(string(sealed), "synthetic-only") {
				t.Fatal("replay body plaintext")
			}
		})
		if t.Failed() {
			return nil
		}
		for _, body := range []string{"POST /synthetic/1 {changed} v1", "POST /synthetic/2 {} v1"} {
			t.Run("different body or target conflict", func(t *testing.T) {
				_, e := executor.Execute(ctx, scope, "first", fingerprint(body), authorize, action("first"))
				if !errors.Is(e, command.ErrConflict) {
					t.Fatal("expected conflict", e)
				}
				counts(t, "first", 1)
			})
		}
		t.Run("revoked permission blocks replay", func(t *testing.T) {
			if _, e := owner.Exec(ctx, "UPDATE public.synthetic_grant SET enabled=false"); e != nil {
				t.Fatal(e)
			}
			_, e := executor.Execute(ctx, scope, "first", fingerprint("POST /synthetic/1 {} v1"), authorize, action("first"))
			if !errors.Is(e, denied) {
				t.Fatal("revoked replay allowed", e)
			}
			if _, e = owner.Exec(ctx, "UPDATE public.synthetic_grant SET enabled=true"); e != nil {
				t.Fatal(e)
			}
		})
		t.Run("parallel key once", func(t *testing.T) {
			start := make(chan struct{})
			errs := make([]error, 2)
			var wg sync.WaitGroup
			for i := range errs {
				wg.Go(func() {
					<-start
					_, errs[i] = executor.Execute(ctx, scope, "parallel", fingerprint("parallel"), authorize, action("parallel"))
				})
			}
			close(start)
			wg.Wait()
			for _, e := range errs {
				if e != nil {
					t.Fatal(e)
				}
			}
			counts(t, "parallel", 1)
		})
		t.Run("rollback clears writes", func(t *testing.T) {
			failure := errors.New("synthetic failure after all writes")
			_, e := executor.Execute(ctx, scope, "rollback", fingerprint("rollback"), authorize, func(ctx context.Context, tx pgx.Tx) (command.Result, error) {
				r, e := action("rollback")(ctx, tx)
				if e != nil {
					return r, e
				}
				return r, failure
			})
			if !errors.Is(e, failure) {
				t.Fatal(e)
			}
			counts(t, "rollback", 0)
		})
		t.Run("invalid result rolls back every write", func(t *testing.T) {
			_, err := executor.Execute(ctx, scope, "rollback", fingerprint("invalid-result"), authorize, func(c context.Context, tx pgx.Tx) (command.Result, error) {
				r, e := action("rollback")(c, tx)
				if e != nil {
					return r, e
				}
				r.Status = 500
				return r, nil
			})
			if !errors.Is(err, command.ErrInvalid) {
				t.Fatal("invalid result accepted", err)
			}
			counts(t, "rollback", 0)
		})
		t.Run("cancellation rolls back", func(t *testing.T) {
			c, stop := context.WithCancel(ctx)
			defer stop()
			_, e := executor.Execute(c, scope, "cancel", fingerprint("cancel"), authorize, func(ctx context.Context, tx pgx.Tx) (command.Result, error) {
				r, e := action("cancel")(ctx, tx)
				stop()
				return r, e
			})
			if e == nil {
				t.Fatal("cancelled command success")
			}
			counts(t, "cancel", 0)
		})
		t.Run("revoked grant after claim wait blocks new action", func(t *testing.T) {
			claimed := make(chan struct{})
			release := make(chan struct{})
			authorized := make(chan struct{}, 1)
			firstDone := make(chan error, 1)
			secondDone := make(chan error, 1)
			failure := errors.New("synthetic rollback claim")
			go func() {
				_, err := executor.Execute(ctx, scope, "wait-revoke", fingerprint("wait"), authorize, func(c context.Context, _ pgx.Tx) (command.Result, error) {
					close(claimed)
					select {
					case <-release:
					case <-c.Done():
						return command.Result{}, c.Err()
					}
					return command.Result{}, failure
				})
				firstDone <- err
			}()
			select {
			case <-claimed:
			case <-ctx.Done():
				t.Fatal("claim owner did not start")
			}
			go func() {
				_, err := executor.Execute(ctx, scope, "wait-revoke", fingerprint("wait"), func(c context.Context, tx pgx.Tx) error {
					err := authorize(c, tx)
					if err == nil {
						select {
						case authorized <- struct{}{}:
						default:
						}
					}
					return err
				}, func(context.Context, pgx.Tx) (command.Result, error) {
					return command.Result{Status: 200, Body: []byte(`{}`)}, nil
				})
				secondDone <- err
			}()
			select {
			case <-authorized:
			case <-ctx.Done():
				t.Fatal("waiting command did not authorize")
			}
			if _, err := owner.Exec(ctx, "UPDATE public.synthetic_grant SET enabled=false"); err != nil {
				close(release)
				t.Fatal(err)
			}
			close(release)
			if err := <-firstDone; !errors.Is(err, failure) {
				t.Fatal("claim rollback failed", err)
			}
			err := <-secondDone
			if _, e := owner.Exec(ctx, "UPDATE public.synthetic_grant SET enabled=true"); e != nil {
				t.Fatal(e)
			}
			if !errors.Is(err, denied) {
				t.Fatal("new action used stale authorization after claim wait", err)
			}
			counts(t, "wait-revoke", 0)
		})
		t.Run("receipt and app role SQL invariants", func(t *testing.T) {
			var user string
			var elevated bool
			if err := pool.QueryRow(ctx, "SELECT current_user,rolsuper OR rolcreatedb OR rolcreaterole OR rolbypassrls FROM pg_roles WHERE rolname=current_user").Scan(&user, &elevated); err != nil || user != "c03_app" || elevated {
				t.Fatal("not restricted app login")
			}
			for _, query := range []string{"DELETE FROM commands.receipts", "TRUNCATE commands.receipts", "ALTER TABLE commands.receipts ADD COLUMN blocked int", "UPDATE commands.receipts SET fingerprint=repeat('0',64)", "UPDATE commands.receipts SET result=result WHERE request_key='first'", "TRUNCATE commands.outbox", "SET ROLE postgres"} {
				_, err := pool.Exec(ctx, query)
				var pgerr *pgconn.PgError
				if !errors.As(err, &pgerr) || pgerr.Code != "42501" {
					t.Fatalf("expected app-role42501 got %v", err)
				}
			}
			tx, err := pool.Begin(ctx)
			if err != nil {
				t.Fatal(err)
			}
			defer tx.Rollback(context.Background())
			if _, err = tx.Exec(ctx, "INSERT INTO commands.receipts(facility_id,actor_id,command,request_key,fingerprint) VALUES($1::uuid,$2::uuid,$3,'incomplete',$4)", scope.FacilityID, scope.ActorID, scope.Command, strings.Repeat("a", 64)); err != nil {
				t.Fatal(err)
			}
			err = tx.Commit(ctx)
			var pgerr *pgconn.PgError
			if !errors.As(err, &pgerr) || pgerr.Code != "23514" {
				t.Fatalf("incomplete claim committed: %v", err)
			}
			counts(t, "incomplete", 0)
		})
		var audits int
		if e := owner.QueryRow(ctx, "SELECT count(*) FROM audit.events").Scan(&audits); e != nil {
			return e
		}
		if audits != 2 {
			t.Fatalf("audit rows=%d want2", audits)
		}
		return nil
	})
	if e != nil {
		t.Fatal(e)
	}
}
