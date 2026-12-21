package command

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"strings"
	"testing"
)

func fixtureKeys(t *testing.T) map[string][]byte {
	t.Helper()
	k := make([]byte, 32)
	if _, e := rand.Read(k); e != nil {
		t.Fatal(e)
	}
	return map[string][]byte{"v1": k}
}

var fixtureScope = Scope{"10000000-0000-4000-8000-000000000001", "20000000-0000-4000-8000-000000000001", "synthetic.update"}

func TestInvalidExecutorConfiguration(t *testing.T) {
	keys := fixtureKeys(t)
	for _, tc := range []struct {
		pool   *pgxpool.Pool
		keys   map[string][]byte
		active string
	}{{nil, keys, "v1"}, {&pgxpool.Pool{}, nil, "v1"}, {&pgxpool.Pool{}, keys, "missing"}, {&pgxpool.Pool{}, map[string][]byte{"v1": {1}}, "v1"}} {
		if _, e := NewExecutor(tc.pool, tc.keys, tc.active); !errors.Is(e, ErrInvalid) {
			t.Fatal("invalid constructor accepted", e)
		}
	}
}
func TestReplayStorageRoundTrip(t *testing.T) {
	keys := fixtureKeys(t)
	e, err := NewExecutor(&pgxpool.Pool{}, keys, "v1")
	if err != nil {
		t.Fatal(err)
	}
	expected := Result{Status: 201, ETag: `"v1"`, Body: []byte(`{"synthetic":"receipt"}`)}
	sealed, err := e.seal(fixtureScope, "key", strings.Repeat("a", 64), expected)
	if err != nil {
		t.Fatal(err)
	}
	keys["v1"][0] ^= 1
	actual, err := e.open(fixtureScope, "key", strings.Repeat("a", 64), "v1", sealed)
	if err != nil || actual.Status != 201 || actual.ETag != expected.ETag || !bytes.Equal(actual.Body, expected.Body) {
		t.Fatal("persisted result roundtrip failed", err)
	}
	rotated := fixtureKeys(t)
	rotated["v2"] = rotated["v1"]
	rotated["v1"] = append([]byte(nil), keys["v1"]...)
	rotated["v1"][0] ^= 1
	next, err := NewExecutor(&pgxpool.Pool{}, rotated, "v2")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = next.open(fixtureScope, "key", strings.Repeat("a", 64), "v1", sealed); err != nil {
		t.Fatal("old result unreadable during key rotation", err)
	}
	for _, tc := range []struct {
		scope                   Scope
		key, fingerprint, keyID string
		payload                 []byte
	}{
		{fixtureScope, "different", strings.Repeat("a", 64), "v1", sealed},
		{fixtureScope, "key", strings.Repeat("b", 64), "v1", sealed},
		{fixtureScope, "key", strings.Repeat("a", 64), "missing", sealed},
		{fixtureScope, "key", strings.Repeat("a", 64), "v1", sealed[:1]},
	} {
		result, err := e.open(tc.scope, tc.key, tc.fingerprint, tc.keyID, tc.payload)
		if !errors.Is(err, ErrUnavailable) || len(result.Body) != 0 {
			t.Fatal("invalid stored envelope did not fail closed")
		}
	}
	for _, r := range []Result{{Status: 500, Body: []byte(`{}`)}, {Status: 200, Body: []byte(`bad`)}, {Status: 204, Body: []byte(`{}`)}, {Status: 200, Body: []byte(`{}`), ETag: "raw"}, {Status: 200, Body: bytes.Repeat([]byte{' '}, 65537)}} {
		if validResult(r) {
			t.Fatal("invalid result accepted")
		}
	}
}

type unavailableDB struct{}

func (unavailableDB) BeginTx(context.Context, pgx.TxOptions) (pgx.Tx, error) {
	return nil, errors.New("private connection endpoint details")
}
func TestInfrastructureErrorRedacted(t *testing.T) {
	e, err := NewExecutor(&pgxpool.Pool{}, fixtureKeys(t), "v1")
	if err != nil {
		t.Fatal(err)
	}
	e.db = unavailableDB{}
	request, err := NewRequest("POST", "/api/v1/x", "v1", []byte(`{}`), "")
	if err != nil {
		t.Fatal(err)
	}
	_, err = e.Execute(context.Background(), fixtureScope, "redaction", request, func(context.Context, pgx.Tx) error { return nil }, func(context.Context, pgx.Tx) (Result, error) {
		t.Fatal("action reached unavailable DB")
		return Result{}, nil
	})
	if !errors.Is(err, ErrUnavailable) {
		t.Fatal("infrastructure error not redacted", err)
	}
}

func TestCommandInputValidation(t *testing.T) {
	for _, scope := range []Scope{{}, {fixtureScope.FacilityID, fixtureScope.ActorID, "invalid space"}, {"00000000-0000-0000-0000-000000000000", fixtureScope.ActorID, "synthetic.update"}} {
		if ValidScope(scope) {
			t.Fatal("invalid scope accepted")
		}
	}
	for _, key := range []string{"", "\n", "key space"} {
		if ValidKey(key) {
			t.Fatal("invalid key accepted")
		}
	}
	called := false
	e := &Executor{}
	if _, err := e.Execute(context.Background(), Scope{}, "", Request{}, func(context.Context, pgx.Tx) error { called = true; return nil }, func(context.Context, pgx.Tx) (Result, error) { called = true; return Result{}, nil }); !errors.Is(err, ErrInvalid) || called {
		t.Fatal("invalid command reached callbacks", err)
	}
}
