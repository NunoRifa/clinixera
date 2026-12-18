package access

import (
	"context"
	"errors"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

type logoutRow func(...any) error

func (r logoutRow) Scan(dest ...any) error { return r(dest...) }

type disabledPrincipalDB struct {
	session Session
	key     string
	payload []byte
}

func (d disabledPrincipalDB) QueryRow(_ context.Context, sql string, _ ...any) pgx.Row {
	return logoutRow(func(dest ...any) error {
		if len(dest) != 7 {
			return pgx.ErrNoRows
		} // Disabled principal mapping is not returned.
		*dest[0].(*string) = d.session.ActorID
		*dest[1].(*string) = d.session.FacilityID
		*dest[2].(*string) = d.session.Issuer
		*dest[3].(*string) = d.session.Subject
		*dest[4].(*string) = d.key
		*dest[5].(*[]byte) = d.payload
		*dest[6].(*time.Time) = d.session.ExpiresAt
		return nil
	})
}
func (disabledPrincipalDB) Begin(context.Context) (pgx.Tx, error) { return nil, errors.New("not used") }
func (disabledPrincipalDB) Exec(context.Context, string, ...any) (pgconn.CommandTag, error) {
	return pgconn.CommandTag{}, errors.New("not used")
}

func TestDisabledPrincipalCanAuthenticateLogout(t *testing.T) {
	store, e := NewSessionStore(nil, sessionKeys(t), "key-1", time.Hour)
	if e != nil {
		t.Fatal(e)
	}
	id, e := opaqueID()
	if e != nil {
		t.Fatal(e)
	}
	hash, _ := sessionHash(id)
	csrf, e := opaqueID()
	if e != nil {
		t.Fatal(e)
	}
	session := Session{ActorID: actorID, FacilityID: facilityID, Issuer: "https://issuer.invalid", Subject: "disabled-subject", ExpiresAt: time.Now().Add(time.Hour)}
	plain := []byte(`{"Access":"","Refresh":"","CSRF":"` + csrf + `"}`)
	payload, e := store.seal(plain, sessionAAD(hash, "key-1", session))
	if e != nil {
		t.Fatal(e)
	}
	store.db = disabledPrincipalDB{session, "key-1", payload}
	b := &BFF{store: store}
	req := httptest.NewRequest("POST", "https://app.invalid/auth/logout", nil)
	req.AddCookie(&http.Cookie{Name: "__Host-clinixera-session", Value: id})
	if _, _, e = b.current(context.Background(), req); !errors.Is(e, ErrUnauthenticated) {
		t.Fatal("disabled principal still authorized", e)
	}
	got, e := b.logoutSession(context.Background(), req)
	if e != nil || got.ActorID != actorID || got.CSRF != csrf {
		t.Fatalf("disabled principal cannot logout: %v", e)
	}
}
