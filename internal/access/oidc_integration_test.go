//go:build integration

package access

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"errors"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"clinixera/internal/testsupport/disposable"
	"github.com/jackc/pgx/v5"
)

type issuerFixture struct {
	server *httptest.Server
	key    *rsa.PrivateKey
	mu     sync.Mutex
	codes  map[string]struct{ nonce, challenge, mode string }
	mode   string
}

func newIssuerFixture(t *testing.T) *issuerFixture { return issuerWithCertificate(t, nil) }
func issuerWithCertificate(t *testing.T, certificate *tls.Certificate) *issuerFixture {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	f := &issuerFixture{key: key, codes: map[string]struct{ nonce, challenge, mode string }{}}
	encode := base64.RawURLEncoding.EncodeToString
	f.server = httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/.well-known/openid-configuration":
			json.NewEncoder(w).Encode(map[string]any{"issuer": f.server.URL, "authorization_endpoint": f.server.URL + "/authorize", "token_endpoint": f.server.URL + "/token", "jwks_uri": f.server.URL + "/jwks", "response_types_supported": []string{"code"}, "subject_types_supported": []string{"public"}, "id_token_signing_alg_values_supported": []string{"RS256"}})
		case "/jwks":
			json.NewEncoder(w).Encode(map[string]any{"keys": []any{map[string]any{"kty": "RSA", "kid": "fixture-key", "use": "sig", "alg": "RS256", "n": encode(f.key.N.Bytes()), "e": encode(big.NewInt(int64(f.key.E)).Bytes())}}})
		case "/authorize":
			q := r.URL.Query()
			if q.Get("code_challenge_method") != "S256" || q.Get("nonce") == "" {
				http.Error(w, "invalid fixture request", 400)
				return
			}
			code, err := opaqueID()
			if err != nil {
				http.Error(w, "entropy unavailable", 503)
				return
			}
			f.mu.Lock()
			f.codes[code] = struct{ nonce, challenge, mode string }{q.Get("nonce"), q.Get("code_challenge"), f.mode}
			f.mu.Unlock()
			u, err := url.Parse(q.Get("redirect_uri"))
			if err != nil {
				http.Error(w, "bad redirect", 400)
				return
			}
			v := u.Query()
			v.Set("state", q.Get("state"))
			v.Set("code", code)
			u.RawQuery = v.Encode()
			http.Redirect(w, r, u.String(), 302)
		case "/token":
			if r.ParseForm() != nil {
				http.Error(w, "bad form", 400)
				return
			}
			code := r.Form.Get("code")
			f.mu.Lock()
			item, ok := f.codes[code]
			delete(f.codes, code)
			f.mu.Unlock()
			sum := sha256.Sum256([]byte(r.Form.Get("code_verifier")))
			if !ok || encode(sum[:]) != item.challenge {
				http.Error(w, "invalid code or proof", 400)
				return
			}
			nonce, issuer, aud := item.nonce, f.server.URL, "c02-local-client"
			exp := time.Now().Add(time.Hour).Unix()
			key := f.key
			switch item.mode {
			case "nonce":
				nonce = "wrong"
			case "issuer":
				issuer += "/wrong"
			case "audience":
				aud = "wrong"
			case "expiry":
				exp = time.Now().Add(-time.Hour).Unix()
			case "signature":
				var e error
				key, e = rsa.GenerateKey(rand.Reader, 2048)
				if e != nil {
					http.Error(w, "entropy unavailable", 503)
					return
				}
			}
			header, _ := json.Marshal(map[string]any{"alg": "RS256", "kid": "fixture-key"})
			body, _ := json.Marshal(map[string]any{"iss": issuer, "aud": aud, "sub": "synthetic-verified-subject", "exp": exp, "iat": time.Now().Unix(), "nonce": nonce})
			input := encode(header) + "." + encode(body)
			digest := sha256.Sum256([]byte(input))
			sig, e := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, digest[:])
			if e != nil {
				http.Error(w, "signature unavailable", 503)
				return
			}
			json.NewEncoder(w).Encode(map[string]any{"access_token": "synthetic-provider-access-only-on-server", "refresh_token": "synthetic-provider-refresh-only-on-server", "token_type": "Bearer", "expires_in": 3600, "id_token": input + "." + encode(sig)})
		default:
			http.NotFound(w, r)
		}
	}))
	if certificate != nil {
		f.server.TLS = &tls.Config{Certificates: []tls.Certificate{*certificate}, MinVersion: tls.VersionTLS12}
	}
	f.server.StartTLS()
	t.Cleanup(f.server.Close)
	return f
}
func requestBFF(h http.Handler, method, path string, cookies []*http.Cookie, headers map[string]string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, "https://app.invalid"+path, nil)
	for _, c := range cookies {
		r.AddCookie(c)
	}
	for k, v := range headers {
		r.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}
func TestOIDCBFFLoginSessionLogout(t *testing.T) {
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
		if e := db.Close(c); e != nil {
			t.Error(e)
		}
	})
	for _, file := range []string{"00001_access_audit.sql", "00002_sessions.sql", "00003_oidc_bff.sql"} {
		raw, e := os.ReadFile("../../migrations/" + file)
		if e != nil {
			t.Fatal(e)
		}
		if e = db.WithTx(ctx, func(tx pgx.Tx) error { _, e := tx.Exec(ctx, strings.Split(string(raw), "-- +goose Down")[0]); return e }); e != nil {
			t.Fatal(e)
		}
	}
	issuer := newIssuerFixture(t)
	keys := sessionKeys(t)
	err = db.WithConn(ctx, func(conn *pgx.Conn) error {
		store, e := NewSessionStore(nil, keys, "key-1", time.Hour)
		if e != nil {
			return e
		}
		appConn := connectAppRole(t, ctx, conn)
		store.db = appConn
		cfg := OIDCConfig{Issuer: issuer.server.URL, Origin: "https://app.invalid", ClientID: "c02-local-client"}
		first, e := NewBFF(ctx, cfg, store, issuer.server.Client())
		if e != nil {
			return e
		}
		second, e := NewBFF(ctx, cfg, store, issuer.server.Client())
		if e != nil {
			return e
		}
		start := func(t *testing.T) (string, []*http.Cookie) {
			t.Helper()
			w := requestBFF(first.Handler(), "GET", "/auth/login", nil, nil)
			if w.Code != 302 {
				t.Fatalf("login %d %s", w.Code, w.Body.String())
			}
			req, _ := http.NewRequest("GET", w.Header().Get("Location"), nil)
			client := *issuer.server.Client()
			client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
			resp, e := client.Do(req)
			if e != nil {
				t.Fatal(e)
			}
			defer resp.Body.Close()
			u, e := url.Parse(resp.Header.Get("Location"))
			if e != nil {
				t.Fatal(e)
			}
			return u.RequestURI(), w.Result().Cookies()
		}
		t.Run("bounded expired flow cleanup", func(t *testing.T) {
			_, e := conn.Exec(ctx, `INSERT INTO access.login_flows(state_hash,binding_hash,key_id,payload,expires_at)
                SELECT decode(lpad(to_hex(i),64,'0'),'hex'),decode(repeat('ab',32),'hex'),'key-1',decode('00','hex'),clock_timestamp()-interval '1 minute'
                FROM generate_series(1,101) AS i`)
			if e != nil {
				t.Fatal(e)
			}
			active, bindings := start(t)
			var expired, live int
			if e = conn.QueryRow(ctx, `SELECT count(*) FILTER(WHERE expires_at<=clock_timestamp()),count(*) FILTER(WHERE expires_at>clock_timestamp()) FROM access.login_flows`).Scan(&expired, &live); e != nil {
				t.Fatal(e)
			}
			if expired != 1 || live != 1 {
				t.Fatalf("cleanup counts expired=%d live=%d; want 1,1", expired, live)
			}
			start(t)
			if e = conn.QueryRow(ctx, `SELECT count(*) FILTER(WHERE expires_at<=clock_timestamp()),count(*) FILTER(WHERE expires_at>clock_timestamp()) FROM access.login_flows`).Scan(&expired, &live); e != nil {
				t.Fatal(e)
			}
			if expired != 0 || live != 2 {
				t.Fatalf("next cleanup counts expired=%d live=%d; want 0,2", expired, live)
			}
			if w := requestBFF(second.Handler(), "GET", active, bindings, nil); w.Code != 403 {
				t.Fatalf("active flow removed: %d", w.Code)
			}
		})
		if t.Failed() {
			return nil
		}
		path, binding := start(t)
		w := requestBFF(second.Handler(), "GET", path, binding, nil)
		if w.Code != 403 {
			t.Fatalf("unmapped identity %d %s", w.Code, w.Body.String())
		}
		if _, e = conn.Exec(ctx, "INSERT INTO access.principals(issuer,subject,actor_id,facility_id,enabled) VALUES($1,$2,$3::uuid,$4::uuid,true)", issuer.server.URL, "synthetic-verified-subject", actorID, facilityID); e != nil {
			return e
		}
		if _, e = conn.Exec(ctx, "INSERT INTO access.grants VALUES($1,$2,'patients.read',$3::uuid,$4::uuid)", issuer.server.URL, "synthetic-verified-subject", unitID, patientID); e != nil {
			return e
		}
		for _, mode := range []string{"nonce", "issuer", "audience", "expiry", "signature"} {
			issuer.mu.Lock()
			issuer.mode = mode
			issuer.mu.Unlock()
			path, binding = start(t)
			w = requestBFF(second.Handler(), "GET", path, binding, nil)
			if w.Code != 401 {
				t.Fatalf("invalid %s accepted: %d", mode, w.Code)
			}
		}
		issuer.mu.Lock()
		issuer.mode = ""
		issuer.mu.Unlock()
		for _, mode := range []string{"expired", "tampered"} {
			path, binding = start(t)
			u, parseErr := url.Parse(path)
			if parseErr != nil {
				return parseErr
			}
			hash, hashErr := sessionHash(u.Query().Get("state"))
			if hashErr != nil {
				return hashErr
			}
			query := "UPDATE access.login_flows SET expires_at=clock_timestamp()-interval '1 second' WHERE state_hash=$1"
			want := 400
			if mode == "tampered" {
				query = "UPDATE access.login_flows SET payload=decode('00','hex') WHERE state_hash=$1"
				want = 503
			}
			if _, e = conn.Exec(ctx, query, hash[:]); e != nil {
				return e
			}
			w = requestBFF(second.Handler(), "GET", path, binding, nil)
			if w.Code != want || len(w.Result().Cookies()) != 0 {
				t.Fatalf("%s flow: status=%d cookies=%d", mode, w.Code, len(w.Result().Cookies()))
			}
		}
		path, binding = start(t)
		w = requestBFF(second.Handler(), "GET", path, nil, nil)
		if w.Code != 400 {
			t.Fatal("missing binding accepted", w.Code)
		}
		w = requestBFF(second.Handler(), "GET", path, binding, nil)
		if w.Code != 302 {
			t.Fatalf("valid callback %d %s", w.Code, w.Body.String())
		}
		cookies := w.Result().Cookies()
		var sessionCookie *http.Cookie
		for _, c := range cookies {
			if c.Name == "__Host-clinixera-session" {
				sessionCookie = c
			}
		}
		if sessionCookie == nil {
			t.Fatal("session cookie absent")
		}
		if strings.Contains(w.Header().Get("Set-Cookie"), "synthetic-provider") {
			t.Fatal("provider token leaked")
		}
		if replay := requestBFF(first.Handler(), "GET", path, binding, nil); replay.Code != 400 {
			t.Fatal("state replay accepted", replay.Code)
		}
		current := requestBFF(second.Handler(), "GET", "/api/v1/session", []*http.Cookie{sessionCookie}, nil)
		if current.Code != 200 {
			t.Fatalf("session %d %s", current.Code, current.Body.String())
		}
		assertAPIResponse(t, "get", "/api/v1/session", current)
		if strings.Contains(current.Body.String(), "synthetic-provider") {
			t.Fatal("provider tokens in DTO")
		}
		var dto struct {
			CSRF   string  `json:"csrfToken"`
			Grants []Grant `json:"grants"`
		}
		if json.Unmarshal(current.Body.Bytes(), &dto) != nil || len(dto.CSRF) != 43 || len(dto.Grants) != 1 {
			t.Fatal("invalid safe session DTO")
		}
		auditCount := func(action string) int {
			t.Helper()
			var n int
			if e := conn.QueryRow(ctx, "SELECT count(*) FROM audit.events WHERE action=$1", action).Scan(&n); e != nil {
				t.Fatal(e)
			}
			return n
		}
		failAudit := func(t *testing.T) func() {
			t.Helper()
			if _, e := conn.Exec(ctx, "ALTER TABLE audit.events ADD CONSTRAINT test_audit_outage CHECK(action NOT IN ('session.read','auth.login','auth.logout')) NOT VALID"); e != nil {
				t.Fatal(e)
			}
			restore := func() {
				t.Helper()
				cleanup, stop := context.WithTimeout(context.Background(), time.Second)
				defer stop()
				if _, e := conn.Exec(cleanup, "ALTER TABLE audit.events DROP CONSTRAINT IF EXISTS test_audit_outage"); e != nil {
					t.Error(e)
				}
			}
			t.Cleanup(restore)
			return restore
		}
		assertAuditFailure := func(t *testing.T, w *httptest.ResponseRecorder, code string) {
			t.Helper()
			if w.Code != 503 || w.Header().Get("Cache-Control") != "no-store" || len(w.Result().Cookies()) != 0 || w.Header().Get("Location") != "" {
				t.Fatalf("audit failure response: %d %v", w.Code, w.Header())
			}
			var detail struct {
				Code string `json:"code"`
			}
			if json.Unmarshal(w.Body.Bytes(), &detail) != nil || detail.Code != code {
				t.Fatalf("wrong failure path: code=%q want%q", detail.Code, code)
			}
			for _, secret := range []string{actorID, facilityID, "grants", "csrfToken", dto.CSRF, "synthetic-provider", "test_audit_outage", "audit persistence failed"} {
				if strings.Contains(w.Body.String(), secret) {
					t.Fatalf("audit failure leaked protected response field %q", secret)
				}
			}
		}
		adoptSession := func(t *testing.T, w *httptest.ResponseRecorder) {
			t.Helper()
			if w.Code != 302 {
				t.Fatalf("login recovery: %d", w.Code)
			}
			sessionCookie = nil
			for _, cookie := range w.Result().Cookies() {
				if cookie.Name == "__Host-clinixera-session" {
					sessionCookie = cookie
				}
			}
			if sessionCookie == nil {
				t.Fatal("recovery session cookie absent")
			}
			current := requestBFF(second.Handler(), "GET", "/api/v1/session", []*http.Cookie{sessionCookie}, nil)
			if current.Code != 200 || json.Unmarshal(current.Body.Bytes(), &dto) != nil || len(dto.CSRF) != 43 {
				t.Fatalf("recovery session read: %d", current.Code)
			}
		}
		t.Run("session audit failure", func(t *testing.T) {
			before := auditCount("session.read")
			restore := failAudit(t)
			denied := requestBFF(first.Handler(), "GET", "/api/v1/session", []*http.Cookie{sessionCookie}, nil)
			assertAuditFailure(t, denied, "read_audit_unavailable")
			assertAPIResponse(t, "get", "/api/v1/session", denied)
			if got := auditCount("session.read"); got != before {
				t.Fatalf("failed read committed audit: %d want%d", got, before)
			}
			restore()
			recovered := requestBFF(second.Handler(), "GET", "/api/v1/session", []*http.Cookie{sessionCookie}, nil)
			if recovered.Code != 200 {
				t.Fatalf("new read did not recover: %d", recovered.Code)
			}
			if got := auditCount("session.read"); got != before+1 {
				t.Fatalf("recovered read audit count: %d want%d", got, before+1)
			}
		})
		if t.Failed() {
			return nil
		}
		t.Run("login audit failure", func(t *testing.T) {
			before := auditCount("auth.login")
			var sessions int
			if e := conn.QueryRow(ctx, "SELECT count(*) FROM access.sessions").Scan(&sessions); e != nil {
				t.Fatal(e)
			}
			old := sessionCookie
			path, binding := start(t)
			restore := failAudit(t)
			denied := requestBFF(second.Handler(), "GET", path, append(binding, old), nil)
			assertAuditFailure(t, denied, "login_audit_unavailable")
			var after int
			if e := conn.QueryRow(ctx, "SELECT count(*) FROM access.sessions").Scan(&after); e != nil {
				t.Fatal(e)
			}
			if after != sessions || auditCount("auth.login") != before {
				t.Fatal("failed login committed session/audit")
			}
			if _, e := store.Load(ctx, old.Value); e != nil {
				t.Fatalf("failed login revoked old session: %v", e)
			}
			if replay := requestBFF(first.Handler(), "GET", path, binding, nil); replay.Code != 400 {
				t.Fatalf("failed login flow replay: %d", replay.Code)
			}
			restore()
			path, binding = start(t)
			adoptSession(t, requestBFF(first.Handler(), "GET", path, append(binding, old), nil))
			if _, e := store.Load(ctx, old.Value); !errors.Is(e, ErrUnauthenticated) {
				t.Fatalf("recovered login did not revoke old session: %v", e)
			}
			if auditCount("auth.login") != before+1 {
				t.Fatal("recovered login audit not exactly once")
			}
		})
		if t.Failed() {
			return nil
		}
		t.Run("logout audit failure", func(t *testing.T) {
			before := auditCount("auth.logout")
			headers := map[string]string{"Origin": "https://app.invalid", "X-CSRF-Token": dto.CSRF}
			old := sessionCookie
			restore := failAudit(t)
			denied := requestBFF(first.Handler(), "POST", "/auth/logout", []*http.Cookie{old}, headers)
			assertAuditFailure(t, denied, "logout_audit_unavailable")
			assertAPIResponse(t, "post", "/auth/logout", denied)
			if auditCount("auth.logout") != before {
				t.Fatal("failed logout committed audit")
			}
			if _, e := store.Load(ctx, old.Value); e != nil {
				t.Fatalf("failed logout revoked session: %v", e)
			}
			restore()
			recovered := requestBFF(second.Handler(), "POST", "/auth/logout", []*http.Cookie{old}, headers)
			if recovered.Code != 204 {
				t.Fatalf("logout recovery: %d", recovered.Code)
			}
			if auditCount("auth.logout") != before+1 {
				t.Fatal("recovered logout audit not exactly once")
			}
			if read := requestBFF(first.Handler(), "GET", "/api/v1/session", []*http.Cookie{old}, nil); read.Code != 401 {
				t.Fatalf("recovered logout session accepted: %d", read.Code)
			}
			path, binding := start(t)
			adoptSession(t, requestBFF(second.Handler(), "GET", path, binding, nil))
		})
		if t.Failed() {
			return nil
		}
		secondUnit := "30000000-0000-4000-8000-000000000002"
		secondPatient := "40000000-0000-4000-8000-000000000002"
		if _, e = conn.Exec(ctx, "INSERT INTO access.grants VALUES($1,$2,'reports.export',$3::uuid,$4::uuid)", issuer.server.URL, "synthetic-verified-subject", secondUnit, secondPatient); e != nil {
			return e
		}
		principalRequest := httptest.NewRequest("GET", "https://app.invalid/api/v1/session", nil)
		principalRequest.AddCookie(sessionCookie)
		_, principal, e := second.current(ctx, principalRequest)
		if e != nil {
			return e
		}
		if got := Authorize(principal, "patients.read", Resource{FacilityID: facilityID, UnitID: secondUnit, PatientID: secondPatient, ID: secondPatient}); got == 0 {
			t.Fatal("hydration invented mixed permission scope")
		}
		if _, e = conn.Exec(ctx, "DELETE FROM access.grants"); e != nil {
			return e
		}
		current = requestBFF(first.Handler(), "GET", "/api/v1/session", []*http.Cookie{sessionCookie}, nil)
		if current.Code != 200 || strings.Contains(current.Body.String(), "patients.read") {
			t.Fatal("revoked permission cached")
		}
		w = requestBFF(first.Handler(), "POST", "/auth/logout", []*http.Cookie{sessionCookie}, nil)
		if w.Code != 403 {
			t.Fatal("logout without CSRF accepted")
		}
		if _, e = conn.Exec(ctx, "UPDATE access.principals SET enabled=false"); e != nil {
			return e
		}
		w = requestBFF(first.Handler(), "POST", "/auth/logout", []*http.Cookie{sessionCookie}, map[string]string{"Origin": "https://app.invalid", "X-CSRF-Token": dto.CSRF})
		if w.Code != 204 {
			t.Fatalf("logout %d %s", w.Code, w.Body.String())
		}
		if _, e = conn.Exec(ctx, "UPDATE access.principals SET enabled=true"); e != nil {
			return e
		}
		w = requestBFF(second.Handler(), "GET", "/api/v1/session", []*http.Cookie{sessionCookie}, nil)
		if w.Code != 401 {
			t.Fatal("logout not observed by second handler", w.Code)
		}
		var beforeDenials int
		if e = conn.QueryRow(ctx, "SELECT count(*) FROM audit.events").Scan(&beforeDenials); e != nil {
			return e
		}
		assertAppRoleDenials(t, ctx, appConn)
		var afterDenials int
		if e = conn.QueryRow(ctx, "SELECT count(*) FROM audit.events").Scan(&afterDenials); e != nil {
			return e
		}
		if afterDenials != beforeDenials {
			t.Fatal("denied app-role operations changed audit evidence")
		}
		var n int
		if e = conn.QueryRow(ctx, "SELECT count(*) FROM audit.events WHERE action IN ('auth.login','auth.logout','session.read')").Scan(&n); e != nil || n < 4 {
			t.Fatal("authentication audit absent", n, e)
		}
		return nil
	})
	if err != nil && !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}
