//go:build integration

package audit

import (
	"clinixera/internal/testsupport/disposable"
	"context"
	"errors"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"os"
	"strings"
	"testing"
	"time"
)

func TestDurableReadAndMutationRollback(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	t.Setenv("SIMRS_TEST_DISPOSABLE", "1")
	db, err := disposable.Start(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		c, stop := context.WithTimeout(context.Background(), 15*time.Second)
		defer stop()
		if e := db.Close(c); e != nil {
			t.Error(e)
		}
	})
	migration, err := os.ReadFile("../../migrations/00001_access_audit.sql")
	if err != nil {
		t.Fatal(err)
	}
	up := strings.Split(string(migration), "-- +goose Down")[0]
	if err = db.WithTx(ctx, func(tx pgx.Tx) error { _, e := tx.Exec(ctx, up); return e }); err != nil {
		t.Fatal(err)
	}
	entry := testEntry()
	expected := errors.New("business failure")
	if err = db.WithTx(ctx, func(tx pgx.Tx) error {
		if e := Append(ctx, tx, entry); e != nil {
			return e
		}
		return expected
	}); !errors.Is(err, expected) {
		t.Fatal(err)
	}
	count := func(want int) {
		t.Helper()
		if e := db.WithTx(ctx, func(tx pgx.Tx) error {
			var n int
			e := tx.QueryRow(ctx, "SELECT count(*) FROM audit.events").Scan(&n)
			if e == nil && n != want {
				t.Fatalf("events=%d want %d", n, want)
			}
			return e
		}); e != nil {
			t.Fatal(e)
		}
	}
	count(0)
	if err = db.WithConn(ctx, func(conn *pgx.Conn) error { return recordRead(ctx, conn.Begin, entry) }); err != nil {
		t.Fatal(err)
	}
	count(1) // A separate subsequent transaction observes the committed read event.
	for _, sql := range []string{"UPDATE audit.events SET action='reports.export'", "DELETE FROM audit.events", "TRUNCATE audit.events"} {
		err = db.WithTx(ctx, func(tx pgx.Tx) error { _, e := tx.Exec(ctx, sql); return e })
		var pgerr *pgconn.PgError
		if !errors.As(err, &pgerr) || pgerr.Code != "42501" {
			t.Fatalf("expected immutable42501, got %v", err)
		}
	}
	for _, sql := range []string{"INSERT INTO audit.events(actor_id,facility_id,resource_id,correlation_id,action) SELECT actor_id,facility_id,resource_id,correlation_id,'raw-secret' FROM audit.events", "INSERT INTO audit.events(actor_id,facility_id,resource_id,correlation_id,action) SELECT '00000000-0000-0000-0000-000000000000'::uuid,facility_id,resource_id,correlation_id,action FROM audit.events"} {
		err = db.WithTx(ctx, func(tx pgx.Tx) error { _, e := tx.Exec(ctx, sql); return e })
		var pgerr *pgconn.PgError
		if !errors.As(err, &pgerr) || pgerr.Code != "23514" {
			t.Fatalf("expected check23514, got %v", err)
		}
	}
	count(1)
	if err = db.WithConn(ctx, func(conn *pgx.Conn) error {
		cancelled, stop := context.WithCancel(ctx)
		stop()
		if recordRead(cancelled, conn.Begin, entry) == nil {
			t.Fatal("cancelled audit accepted")
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	count(1)
}
