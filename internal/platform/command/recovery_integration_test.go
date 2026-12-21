//go:build integration

package command

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"clinixera/internal/testsupport/disposable"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type commitFaultDB struct {
	pool   *pgxpool.Pool
	mode   string
	begins int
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
		return &commitFaultTx{Tx: tx, mode: d.mode}, nil
	}
	return tx, nil
}

type commitFaultTx struct {
	pgx.Tx
	mode string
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
	for _, name := range []string{"00004_command_receipts.sql", "00005_command_origin_version.sql"} {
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
		if _, err := owner.Exec(ctx, `CREATE TABLE public.version_probe(id int PRIMARY KEY, version bigint NOT NULL); INSERT INTO public.version_probe VALUES(1,1); CREATE TABLE public.recovery_effects(request_key text PRIMARY KEY)`); err != nil {
			return err
		}
		config, err := pgxpool.ParseConfig("")
		if err != nil {
			return err
		}
		config.ConnConfig = owner.Config()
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
		authorize := func(context.Context, pgx.Tx) error { return nil }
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
				calls, auths := 0, 0
				result, err := e.Execute(ctx, fixtureScope, mode, request(t, ""), func(context.Context, pgx.Tx) error { auths++; return nil }, func(c context.Context, tx pgx.Tx) (Result, error) {
					calls++
					_, err := tx.Exec(c, "INSERT INTO public.recovery_effects VALUES($1)", mode)
					return Result{Status: 201, Body: []byte(`{"created":true}`)}, err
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
			})
		}
		t.Run("bounded retries stop after three rolled back attempts", func(t *testing.T) {
			fault := &commitFaultDB{pool: pool, mode: "always-40001"}
			e, err := NewExecutor(pool, keys, "v1")
			if err != nil {
				t.Fatal(err)
			}
			e.db = fault
			calls := 0
			_, err = e.Execute(ctx, fixtureScope, "bounded", request(t, ""), authorize, func(c context.Context, tx pgx.Tx) (Result, error) {
				calls++
				_, err := tx.Exec(c, "INSERT INTO public.recovery_effects VALUES('bounded')")
				return Result{Status: 200, Body: []byte(`{}`)}, err
			})
			if !errors.Is(err, ErrUnavailable) || calls != 3 || fault.begins != 3 {
				t.Fatal("retry limit not enforced", calls, fault.begins, err)
			}
		})
		for _, mode := range []string{"denied", "recovery-unavailable"} {
			t.Run("recovery "+mode, func(t *testing.T) {
				faultMode := "lost"
				if mode == "recovery-unavailable" {
					faultMode = mode
				}
				fault := &commitFaultDB{pool: pool, mode: faultMode}
				e, err := NewExecutor(pool, keys, "v1")
				if err != nil {
					t.Fatal(err)
				}
				e.db = fault
				denied := errors.New("synthetic current grant denied")
				auths, calls := 0, 0
				result, err := e.Execute(ctx, fixtureScope, "recovery-"+mode, request(t, ""), func(context.Context, pgx.Tx) error {
					auths++
					if mode == "denied" && auths >= 3 {
						return denied
					}
					return nil
				}, func(c context.Context, tx pgx.Tx) (Result, error) {
					calls++
					_, err := tx.Exec(c, "INSERT INTO public.recovery_effects VALUES($1)", "recovery-"+mode)
					return Result{Status: 201, Body: []byte(`{}`)}, err
				})
				want := ErrOutcomeUnconfirmed
				if mode == "denied" {
					want = denied
				}
				if !errors.Is(err, want) || len(result.Body) != 0 || calls != 1 {
					t.Fatal("recovery exposed body or retried action", calls, err)
				}
			})
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
