//go:build integration

package access

import (
	"bytes"
	"clinixera/internal/testsupport/disposable"
	"context"
	"errors"
	"github.com/jackc/pgx/v5"
	"os"
	"strings"
	"testing"
	"time"
)

func TestSessionConcurrentRotation(t *testing.T) {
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
		if e := db.Close(cleanup); e != nil {
			t.Error(e)
		}
	})
	raw, err := os.ReadFile("../../migrations/00002_sessions.sql")
	if err != nil {
		t.Fatal(err)
	}
	if err = db.WithTx(ctx, func(tx pgx.Tx) error { _, e := tx.Exec(ctx, strings.Split(string(raw), "-- +goose Down")[0]); return e }); err != nil {
		t.Fatal(err)
	}
	keys := sessionKeys(t)
	var id string
	if err = db.WithConn(ctx, func(conn *pgx.Conn) error {
		s, e := NewSessionStore(nil, keys, "key-1", time.Hour)
		if e != nil {
			return e
		}
		s.db = conn
		id, e = s.Create(ctx, Session{ActorID: actorID, FacilityID: facilityID, Issuer: "https://issuer.invalid", Subject: "concurrent-synthetic"})
		return e
	}); err != nil {
		t.Fatal(err)
	}
	results := make(chan error, 2)
	start := make(chan struct{})
	for i := 0; i < 2; i++ {
		go func() {
			<-start
			results <- db.WithConn(ctx, func(conn *pgx.Conn) error {
				s, e := NewSessionStore(nil, keys, "key-1", time.Hour)
				if e != nil {
					return e
				}
				s.db = conn
				_, e = s.Rotate(ctx, id)
				return e
			})
		}()
	}
	close(start)
	success, denied := 0, 0
	for i := 0; i < 2; i++ {
		e := <-results
		if e == nil {
			success++
		} else if errors.Is(e, ErrUnauthenticated) {
			denied++
		} else {
			t.Fatalf("unexpected rotation error: %v", e)
		}
	}
	if success != 1 || denied != 1 {
		t.Fatalf("rotations success=%d denied=%d", success, denied)
	}
	if err = db.WithConn(ctx, func(conn *pgx.Conn) error {
		var n int
		if e := conn.QueryRow(ctx, "SELECT count(*) FROM access.sessions WHERE revoked_at IS NULL").Scan(&n); e != nil {
			return e
		}
		if n != 1 {
			t.Fatalf("active sessions=%d", n)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

func TestSessionRevocationAcrossInstances(t *testing.T) {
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
	raw, err := os.ReadFile("../../migrations/00002_sessions.sql")
	if err != nil {
		t.Fatal(err)
	}
	up := strings.Split(string(raw), "-- +goose Down")[0]
	if err = db.WithTx(ctx, func(tx pgx.Tx) error { _, e := tx.Exec(ctx, up); return e }); err != nil {
		t.Fatal(err)
	}
	keys := sessionKeys(t)
	first, _ := NewSessionStore(nil, keys, "key-1", time.Hour)
	second, _ := NewSessionStore(nil, keys, "key-1", time.Hour)
	entry := Session{ActorID: actorID, FacilityID: facilityID, Issuer: "https://issuer.invalid", Subject: "synthetic-subject", AccessToken: "synthetic-access-token", RefreshToken: "synthetic-refresh-token"}
	var id string
	if err = db.WithConn(ctx, func(conn *pgx.Conn) error {
		first.db = conn
		second.db = conn
		var e error
		id, e = first.Create(ctx, entry)
		if e != nil {
			return e
		}
		got, e := second.Load(ctx, id)
		if e != nil || got.AccessToken != entry.AccessToken || len(got.CSRF) != 43 {
			t.Fatalf("load failed %v", e)
		}
		hash, _ := sessionHash(id)
		var storedHash, payload []byte
		if e = conn.QueryRow(ctx, "SELECT id_hash,payload FROM access.sessions WHERE id_hash=$1", hash[:]).Scan(&storedHash, &payload); e != nil {
			return e
		}
		if bytes.Contains(payload, []byte(entry.AccessToken)) || bytes.Equal(storedHash, []byte(id)) {
			t.Fatal("plaintext session persisted")
		}
		fresh, e := first.Rotate(ctx, id)
		if e != nil {
			return e
		}
		if _, e = second.Load(ctx, id); !errors.Is(e, ErrUnauthenticated) {
			t.Fatal("old session active after rotation", e)
		}
		rotated, e := second.Load(ctx, fresh)
		if e != nil || rotated.CSRF == got.CSRF {
			t.Fatal("rotation failed", e)
		}
		if e = first.Revoke(ctx, fresh); e != nil {
			return e
		}
		if _, e = second.Load(ctx, fresh); !errors.Is(e, ErrUnauthenticated) {
			t.Fatal("revocation not observed", e)
		}
		// Rotation of server keys keeps older active sessions decryptable only with retained old key version.
		active, e := first.Create(ctx, entry)
		if e != nil {
			return e
		}
		newKeys := sessionKeys(t)
		newKeys["key-2"] = newKeys["key-1"]
		newKeys["key-1"] = keys["key-1"]
		rotatedKeys, e := NewSessionStore(nil, newKeys, "key-2", time.Hour)
		if e != nil {
			return e
		}
		rotatedKeys.db = conn
		if _, e = rotatedKeys.Load(ctx, active); e != nil {
			t.Fatal("old key not readable", e)
		}
		missing, _ := NewSessionStore(nil, map[string][]byte{"key-2": newKeys["key-2"]}, "key-2", time.Hour)
		missing.db = conn
		if _, e = missing.Load(ctx, active); !errors.Is(e, ErrSessionUnavailable) {
			t.Fatal("unknown key fail-open", e)
		}
		hash, _ = sessionHash(active)
		if _, e = conn.Exec(ctx, "UPDATE access.sessions SET expires_at=created_at+interval '1 microsecond' WHERE id_hash=$1", hash[:]); e != nil {
			return e
		}
		if _, e = first.Load(ctx, active); !errors.Is(e, ErrUnauthenticated) {
			t.Fatal("expired accepted", e)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}
