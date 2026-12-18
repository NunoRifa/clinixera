package access

import (
	"clinixera/internal/audit"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func fixtureDeps() ReadDependencies {
	p, r := fixture()
	return ReadDependencies{Resolve: func(context.Context) (Principal, error) { return p, nil }, Resource: func(*http.Request) (Resource, error) { return r, nil }, Record: func(context.Context, audit.Entry) error { return nil }}
}
func TestSensitiveReadHasDurableAudit(t *testing.T) {
	d := fixtureDeps()
	recorded := false
	d.Record = func(_ context.Context, e audit.Entry) error {
		if e.ActorID != actorID || e.FacilityID != facilityID || e.Action != "patients.read" {
			t.Fatal("untrusted audit identity")
		}
		recorded = true
		return nil
	}
	called := false
	h := SensitiveRead(d, "patients.read", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !recorded {
			t.Fatal("data released before audit")
		}
		called = true
		w.Write([]byte("synthetic-sensitive"))
	}))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/synthetic", nil))
	if !called || w.Code != 200 || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatal(w.Code, called)
	}
}
func TestReadAuditFailure503WithoutData(t *testing.T) {
	d := fixtureDeps()
	d.Record = func(context.Context, audit.Entry) error { return errors.New("private SQL message") }
	h := SensitiveRead(d, "patients.read", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { t.Fatal("released data despite audit failure") }))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/synthetic", nil))
	if w.Code != 503 || strings.Contains(w.Body.String(), "private") {
		t.Fatal(w.Code, w.Body.String())
	}
}
func TestForgedActorIgnored(t *testing.T) {
	d := fixtureDeps()
	d.Record = func(_ context.Context, e audit.Entry) error {
		if e.ActorID != actorID {
			t.Fatal("actor forged")
		}
		return nil
	}
	h := SensitiveRead(d, "patients.read", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	req := httptest.NewRequest("GET", "/synthetic?actor=forged", strings.NewReader(`{"actor":"forged"}`))
	req.Header.Set("X-Actor-ID", "forged")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != 200 {
		t.Fatal(w.Code)
	}
}
func TestReadResolverFailure(t *testing.T) {
	for _, resolver := range []func(context.Context) (Principal, error){nil, func(context.Context) (Principal, error) { return Principal{}, errors.New("session failure") }, func(context.Context) (Principal, error) { return Principal{}, nil }} {
		d := fixtureDeps()
		d.Resolve = resolver
		w := httptest.NewRecorder()
		SensitiveRead(d, "patients.read", http.HandlerFunc(func(http.ResponseWriter, *http.Request) { t.Fatal("handler called") })).ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
		if w.Code != 401 && w.Code != 503 {
			t.Fatal(w.Code)
		}
	}
}
func TestReadRejectsMutationAction(t *testing.T) {
	d := fixtureDeps()
	p, r := fixture()
	p.Grants = []Grant{{"medication.dispense.approve", unitID, patientID}}
	d.Resolve = func(context.Context) (Principal, error) { return p, nil }
	d.Resource = func(*http.Request) (Resource, error) { return r, nil }
	d.Record = func(context.Context, audit.Entry) error { t.Fatal("mutation action audited as read"); return nil }
	w := httptest.NewRecorder()
	SensitiveRead(d, "medication.dispense.approve", http.HandlerFunc(func(http.ResponseWriter, *http.Request) { t.Fatal("mutation permission invoked read handler") })).ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
	if w.Code != 503 {
		t.Fatal(w.Code)
	}
}

func TestReadOnlyGet(t *testing.T) {
	w := httptest.NewRecorder()
	SensitiveRead(fixtureDeps(), "patients.read", http.HandlerFunc(func(http.ResponseWriter, *http.Request) { t.Fatal("mutation allowed") })).ServeHTTP(w, httptest.NewRequest("POST", "/", nil))
	if w.Code != 405 {
		t.Fatal(w.Code)
	}
}
