//go:build integration

package command

import (
	"bytes"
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

func TestPopulatedReceiptUpgrade(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	t.Setenv("SIMRS_TEST_DISPOSABLE", "1")
	db, err := disposable.Start(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cleanup, stop := context.WithTimeout(context.Background(), 15*time.Second)
		defer stop()
		if err := db.Close(cleanup); err != nil {
			t.Error(err)
		}
	})
	apply := func(name string) {
		t.Helper()
		raw, err := os.ReadFile("../../../migrations/" + name)
		if err != nil {
			t.Fatal(err)
		}
		if err := db.WithTx(ctx, func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, strings.Split(string(raw), "-- +goose Down")[0])
			return err
		}); err != nil {
			t.Fatal(err)
		}
	}
	apply("00004_command_receipts.sql")
	keys := fixtureKeys(t)
	request, err := NewRequest("POST", "/api/v1/synthetic/upgrade", "v1", []byte(`{"fixture":"upgrade"}`), "")
	if err != nil {
		t.Fatal(err)
	}
	expected := Result{Status: 201, ETag: `"v1"`, Body: []byte(`{"fixture":"preserved"}`)}
	var sealed []byte
	var created time.Time
	err = db.WithConn(ctx, func(owner *pgx.Conn) error {
		config, err := pgxpool.ParseConfig("")
		if err != nil {
			return err
		}
		config.ConnConfig = owner.Config()
		config.MaxConns, config.MinConns = 2, 0
		pool, err := pgxpool.NewWithConfig(ctx, config)
		if err != nil {
			return err
		}
		defer pool.Close()
		executor, err := NewExecutor(pool, keys, "v1")
		if err != nil {
			return err
		}
		sealed, err = executor.seal(fixtureScope, "upgrade", request.fingerprint, expected)
		if err != nil {
			return err
		}
		// Seed the pre-upgrade column shape with the established replay codec, not the new executor INSERT.
		return owner.QueryRow(ctx, `INSERT INTO commands.receipts(facility_id,actor_id,command,request_key,fingerprint,key_id,result)
			VALUES($1::uuid,$2::uuid,$3,'upgrade',$4,'v1',$5) RETURNING created_at`,
			fixtureScope.FacilityID, fixtureScope.ActorID, fixtureScope.Command, request.fingerprint, sealed).Scan(&created)
	})
	if err != nil {
		t.Fatal(err)
	}
	apply("00005_command_origin_version.sql")
	err = db.WithConn(ctx, func(owner *pgx.Conn) error {
		var facility, actor, command, key, fingerprint, keyID, origin string
		var actual []byte
		var actualCreated time.Time
		err := owner.QueryRow(ctx, `SELECT facility_id::text,actor_id::text,command,request_key,fingerprint,key_id,result,created_at,origin_if_match
			FROM commands.receipts WHERE request_key='upgrade'`).Scan(&facility, &actor, &command, &key, &fingerprint, &keyID, &actual, &actualCreated, &origin)
		if err != nil {
			return err
		}
		if facility != fixtureScope.FacilityID || actor != fixtureScope.ActorID || command != fixtureScope.Command || key != "upgrade" || fingerprint != request.fingerprint || keyID != "v1" || !bytes.Equal(actual, sealed) || !actualCreated.Equal(created) || origin != "" {
			t.Fatal("populated upgrade changed receipt or failed compatibility default")
		}
		config, err := pgxpool.ParseConfig("")
		if err != nil {
			return err
		}
		config.ConnConfig = owner.Config()
		config.MaxConns, config.MinConns = 2, 0
		pool, err := pgxpool.NewWithConfig(ctx, config)
		if err != nil {
			return err
		}
		defer pool.Close()
		executor, err := NewExecutor(pool, keys, "v1")
		if err != nil {
			return err
		}
		replayed, err := executor.Execute(ctx, fixtureScope, "upgrade", request,
			func(context.Context, pgx.Tx) error { return nil },
			func(context.Context, pgx.Tx) (Result, error) {
				t.Fatal("upgrade replay executed action")
				return Result{}, nil
			})
		if err != nil || replayed.Status != expected.Status || replayed.ETag != expected.ETag || !bytes.Equal(replayed.Body, expected.Body) {
			t.Fatalf("upgraded receipt replay failed: %v", err)
		}
		_, err = owner.Exec(ctx, `UPDATE commands.receipts SET origin_if_match='"changed"' WHERE request_key='upgrade'`)
		var pgerr *pgconn.PgError
		if !errors.As(err, &pgerr) || pgerr.Code != "42501" {
			t.Fatalf("completed origin mutation not denied42501: %v", err)
		}
		tx, err := owner.Begin(ctx)
		if err != nil {
			return err
		}
		defer cleanupRollback(tx)
		if _, err = tx.Exec(ctx, `INSERT INTO commands.receipts(facility_id,actor_id,command,request_key,fingerprint,origin_if_match)
			VALUES($1::uuid,$2::uuid,$3,'pending-upgrade',$4,'"original"')`, fixtureScope.FacilityID, fixtureScope.ActorID, fixtureScope.Command, request.fingerprint); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `UPDATE commands.receipts SET origin_if_match='"changed"' WHERE request_key='pending-upgrade'`)
		pgerr = nil
		if !errors.As(err, &pgerr) || pgerr.Code != "42501" {
			t.Fatalf("pending origin mutation not denied42501: %v", err)
		}
		cleanupRollback(tx)
		var count int
		if err = owner.QueryRow(ctx, "SELECT count(*) FROM commands.receipts").Scan(&count); err != nil {
			return err
		}
		if count != 1 {
			t.Fatalf("upgrade mutation left unexpected receipt count: %d", count)
		}
		if err = owner.QueryRow(ctx, "SELECT result,origin_if_match FROM commands.receipts WHERE request_key='upgrade'").Scan(&actual, &origin); err != nil {
			return err
		}
		if !bytes.Equal(actual, sealed) || origin != "" {
			t.Fatal("denied mutation changed upgraded evidence")
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
