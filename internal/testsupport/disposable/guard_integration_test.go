//go:build integration

package disposable

import (
	"context"
	"errors"
	"github.com/jackc/pgx/v5"
	"testing"
	"time"
)

func TestCleanupAfterLostProvisioningResponse(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	t.Setenv("SIMRS_TEST_DISPOSABLE", "1")
	db, err := Start(ctx)
	if err != nil {
		t.Fatal(err)
	}
	originalID := db.id
	defer func() {
		db.id = originalID
		cleanup, stop := context.WithTimeout(context.Background(), 10*time.Second)
		defer stop()
		_, _ = docker(cleanup, "", "rm", "-f", "-v", originalID)
	}()
	db.id = "" // Model the daemon creating the container but the CLI response being lost.
	if err = db.Close(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err = docker(ctx, "", "inspect", originalID); err == nil {
		t.Fatal("container leaked when provisioning ID response was lost")
	}
}

func TestDisposableGuardIntegration(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	t.Setenv("SIMRS_TEST_DISPOSABLE", "1")
	db, err := Start(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cleanup, stop := context.WithTimeout(context.Background(), 15*time.Second)
		defer stop()
		if e := db.Close(cleanup); e != nil {
			t.Error(e)
		}
	})
	if err = db.Verify(ctx, []string{db.endpoint}); err != nil {
		t.Fatal(err)
	}
	if err = db.Verify(ctx, []string{"127.0.0.1:1"}); err == nil {
		t.Fatal("wrong allowlist accepted")
	}
	if err = db.WithTx(ctx, func(tx pgx.Tx) error { _, e := tx.Exec(ctx, "CREATE TABLE guard_probe(value int)"); return e }); err != nil {
		t.Fatal(err)
	}
	called := false
	t.Setenv("SIMRS_TEST_DISPOSABLE", "0")
	if err = db.WithTx(ctx, func(pgx.Tx) error { called = true; return nil }); err == nil || called {
		t.Fatal("missing flag allowed mutation")
	}
	t.Setenv("SIMRS_TEST_DISPOSABLE", "1")
	expected := errors.New("rollback probe")
	if err = db.WithTx(ctx, func(tx pgx.Tx) error {
		if _, e := tx.Exec(ctx, "INSERT INTO guard_probe VALUES (1)"); e != nil {
			return e
		}
		return expected
	}); !errors.Is(err, expected) {
		t.Fatal(err)
	}
	var count int
	if err = db.pool.QueryRow(ctx, "SELECT count(*) FROM guard_probe").Scan(&count); err != nil || count != 0 {
		t.Fatal("rollback failed", count, err)
	}
	// Deliberately corrupt only the owned fixture marker to prove denial before writes.
	if err = db.WithTx(ctx, func(tx pgx.Tx) error {
		_, e := tx.Exec(ctx, "UPDATE public.clinixera_test_identity SET run_id='mismatch'")
		return e
	}); err != nil {
		t.Fatal(err)
	}
	if err = db.WithTx(ctx, func(pgx.Tx) error { called = true; return nil }); err == nil || called {
		t.Fatal("mismatched marker allowed mutation")
	}
	ownedID := db.id
	db.id = "not-an-owned-container"
	err = db.Verify(ctx, []string{db.endpoint})
	db.id = ownedID
	if err == nil {
		t.Fatal("wrong container identity accepted")
	}
	// Restore only the saved ownership reference for cleanup, never repair the DB marker.
}
