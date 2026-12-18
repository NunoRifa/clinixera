package access

import (
	"clinixera/internal/audit"
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/jackc/pgx/v5"
	"golang.org/x/oauth2"
	"net/http"
	"net/url"
	"time"
)

type OIDCConfig struct{ Issuer, Origin, ClientID, ClientSecret string }
type BFF struct {
	config         OIDCConfig
	store          *SessionStore
	oauth          oauth2.Config
	verifier       *oidc.IDTokenVerifier
	client         *http.Client
	budget         requestBudget
	callbackBudget requestBudget
}

func httpsURL(raw string, origin bool) bool {
	u, e := url.Parse(raw)
	return e == nil && u.Scheme == "https" && u.Host != "" && u.User == nil && u.RawQuery == "" && u.Fragment == "" && (!origin || u.Path == "")
}
func NewBFF(ctx context.Context, cfg OIDCConfig, store *SessionStore, client *http.Client) (*BFF, error) {
	if !httpsURL(cfg.Issuer, false) || !httpsURL(cfg.Origin, true) || cfg.ClientID == "" || len(cfg.ClientID) > 255 || store == nil || store.db == nil || client == nil {
		return nil, errors.New("invalid OIDC server configuration")
	}
	copyClient := *client
	copyClient.Timeout = 5 * time.Second
	copyClient.CheckRedirect = func(*http.Request, []*http.Request) error { return errors.New("OIDC redirects disabled") }
	ctx = oidc.ClientContext(ctx, &copyClient)
	provider, err := oidc.NewProvider(ctx, cfg.Issuer)
	if err != nil {
		return nil, ErrSessionUnavailable
	}
	ep := provider.Endpoint()
	if !httpsURL(ep.AuthURL, false) || !httpsURL(ep.TokenURL, false) {
		return nil, errors.New("OIDC endpoints require HTTPS")
	}
	var metadata struct {
		JWKS string `json:"jwks_uri"`
	}
	if provider.Claims(&metadata) != nil || !httpsURL(metadata.JWKS, false) {
		return nil, errors.New("OIDC keys require HTTPS")
	}
	return &BFF{config: cfg, store: store, oauth: oauth2.Config{ClientID: cfg.ClientID, ClientSecret: cfg.ClientSecret, RedirectURL: cfg.Origin + "/auth/callback", Endpoint: ep, Scopes: []string{oidc.ScopeOpenID}}, verifier: provider.Verifier(&oidc.Config{ClientID: cfg.ClientID}), client: &copyClient}, nil
}
func (b *BFF) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /auth/login", b.login)
	mux.HandleFunc("GET /auth/callback", b.callback)
	rejectHead := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Allow", "GET")
		problem(w, http.StatusMethodNotAllowed, "method_not_allowed", "")
	}
	mux.HandleFunc("HEAD /auth/login", rejectHead)
	mux.HandleFunc("HEAD /auth/callback", rejectHead)
	mux.HandleFunc("GET /api/v1/session", b.session)
	mux.HandleFunc("POST /auth/logout", b.logout)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Referrer-Policy", "no-referrer")
		if r.Method == http.MethodGet {
			allowed := true
			switch r.URL.Path {
			case "/auth/login":
				allowed = b.budget.allow(time.Now(), 20)
			case "/auth/callback":
				allowed = b.callbackBudget.allow(time.Now(), 60)
			}
			if !allowed {
				w.Header().Set("Retry-After", "60")
				problem(w, http.StatusTooManyRequests, "auth_rate_limited", "")
				return
			}
		}
		mux.ServeHTTP(w, r)
	})
}
func loginCookie(w http.ResponseWriter, value string, expires time.Time) {
	http.SetCookie(w, &http.Cookie{Name: "__Host-clinixera-login", Value: value, Path: "/", Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode, Expires: expires})
}
func flowAAD(state, binding [32]byte, key string) []byte {
	return append(append(append([]byte("oidc-login-flow:"+key+":"), state[:]...), ':'), binding[:]...)
}
func (b *BFF) login(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	if _, err := b.store.db.Exec(ctx, `WITH expired AS (
        SELECT state_hash FROM access.login_flows WHERE expires_at<=clock_timestamp()
        ORDER BY expires_at,state_hash LIMIT 100 FOR UPDATE SKIP LOCKED
    ) DELETE FROM access.login_flows AS flows USING expired WHERE flows.state_hash=expired.state_hash`); err != nil {
		problem(w, 503, "login_unavailable", "")
		return
	}
	state, e := opaqueID()
	if e != nil {
		problem(w, 503, "login_unavailable", "")
		return
	}
	binding, e := opaqueID()
	if e != nil {
		problem(w, 503, "login_unavailable", "")
		return
	}
	nonce, e := opaqueID()
	if e != nil {
		problem(w, 503, "login_unavailable", "")
		return
	}
	verifier, e := opaqueID()
	if e != nil {
		problem(w, 503, "login_unavailable", "")
		return
	}
	sh, _ := sessionHash(state)
	bh, _ := sessionHash(binding)
	plain, _ := json.Marshal(struct{ Nonce, Verifier string }{nonce, verifier})
	sealed, e := b.store.seal(plain, flowAAD(sh, bh, b.store.active))
	if e != nil {
		problem(w, 503, "login_unavailable", "")
		return
	}
	_, e = b.store.db.Exec(ctx, "INSERT INTO access.login_flows(state_hash,binding_hash,key_id,payload) VALUES($1,$2,$3,$4)", sh[:], bh[:], b.store.active, sealed)
	if e != nil {
		problem(w, 503, "login_unavailable", "")
		return
	}
	loginCookie(w, binding, time.Now().Add(5*time.Minute))
	http.Redirect(w, r, b.oauth.AuthCodeURL(state, oidc.Nonce(nonce), oauth2.S256ChallengeOption(verifier)), http.StatusFound)
}
func one(q url.Values, key string) string {
	v := q[key]
	if len(v) != 1 || v[0] == "" {
		return ""
	}
	return v[0]
}
func (b *BFF) callback(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	ctx = oidc.ClientContext(ctx, b.client)
	q := r.URL.Query()
	state, code := one(q, "state"), one(q, "code")
	cookie, e := r.Cookie("__Host-clinixera-login")
	if e != nil || state == "" || code == "" || len(code) > 4096 || q.Get("error") != "" {
		problem(w, 400, "invalid_login_callback", "")
		return
	}
	sh, e := sessionHash(state)
	if e != nil {
		problem(w, 400, "invalid_login_state", "")
		return
	}
	bh, e := sessionHash(cookie.Value)
	if e != nil {
		problem(w, 400, "invalid_login_state", "")
		return
	}
	var key string
	var sealed []byte
	e = b.store.db.QueryRow(ctx, "DELETE FROM access.login_flows WHERE state_hash=$1 AND binding_hash=$2 AND expires_at>clock_timestamp() RETURNING key_id,payload", sh[:], bh[:]).Scan(&key, &sealed)
	if errors.Is(e, pgx.ErrNoRows) {
		problem(w, 400, "invalid_login_state", "")
		return
	}
	if e != nil {
		problem(w, 503, "login_unavailable", "")
		return
	}
	plain, e := b.store.open(key, sealed, flowAAD(sh, bh, key))
	var flow struct{ Nonce, Verifier string }
	if e != nil || json.Unmarshal(plain, &flow) != nil {
		problem(w, 503, "login_unavailable", "")
		return
	}
	token, e := b.oauth.Exchange(ctx, code, oauth2.VerifierOption(flow.Verifier))
	if e != nil {
		problem(w, 401, "login_verification_failed", "")
		return
	}
	raw, ok := token.Extra("id_token").(string)
	if !ok {
		problem(w, 401, "login_verification_failed", "")
		return
	}
	id, e := b.verifier.Verify(ctx, raw)
	if e != nil || subtle.ConstantTimeCompare([]byte(id.Nonce), []byte(flow.Nonce)) != 1 || id.Nonce == "" {
		problem(w, 401, "login_verification_failed", "")
		return
	}
	var s Session
	s.Issuer = b.config.Issuer
	s.Subject = id.Subject
	s.AccessToken = token.AccessToken
	s.RefreshToken = token.RefreshToken
	tx, e := b.store.db.Begin(ctx)
	if e != nil {
		problem(w, 503, "login_unavailable", "")
		return
	}
	defer rollback(tx)
	e = tx.QueryRow(ctx, "SELECT actor_id::text,facility_id::text FROM access.principals WHERE issuer=$1 AND subject=$2 AND enabled", s.Issuer, s.Subject).Scan(&s.ActorID, &s.FacilityID)
	if errors.Is(e, pgx.ErrNoRows) {
		problem(w, 403, "identity_not_authorized", "")
		return
	}
	if e != nil {
		problem(w, 503, "login_unavailable", "")
		return
	}
	fresh, e := b.store.insert(ctx, tx, s)
	if e != nil {
		problem(w, 503, "login_unavailable", "")
		return
	}
	if old, err := r.Cookie("__Host-clinixera-session"); err == nil {
		if hash, err := sessionHash(old.Value); err == nil {
			if _, e = tx.Exec(ctx, "UPDATE access.sessions SET revoked_at=clock_timestamp() WHERE id_hash=$1 AND revoked_at IS NULL", hash[:]); e != nil {
				problem(w, 503, "login_unavailable", "")
				return
			}
		}
	}
	cid, e := correlationID()
	if e != nil {
		problem(w, 503, "login_unavailable", "")
		return
	}
	if e = audit.Append(ctx, tx, audit.Entry{ActorID: s.ActorID, FacilityID: s.FacilityID, ResourceID: s.ActorID, CorrelationID: cid, Action: "auth.login"}); e != nil {
		problem(w, 503, "login_audit_unavailable", cid)
		return
	}
	if tx.Commit(ctx) != nil {
		problem(w, 503, "login_commit_unconfirmed", cid)
		return
	}
	SetSessionCookie(w, fresh, time.Now().Add(b.store.lifetime))
	loginCookie(w, "", time.Unix(1, 0))
	http.Redirect(w, r, "/", http.StatusFound)
}
func (b *BFF) current(ctx context.Context, r *http.Request) (Session, Principal, error) {
	cookie, e := r.Cookie("__Host-clinixera-session")
	if e != nil {
		return Session{}, Principal{}, ErrUnauthenticated
	}
	s, e := b.store.Load(ctx, cookie.Value)
	if e != nil {
		return Session{}, Principal{}, e
	}
	var actor, facility string
	e = b.store.db.QueryRow(ctx, "SELECT actor_id::text,facility_id::text FROM access.principals WHERE issuer=$1 AND subject=$2 AND enabled", s.Issuer, s.Subject).Scan(&actor, &facility)
	if errors.Is(e, pgx.ErrNoRows) || e == nil && (actor != s.ActorID || facility != s.FacilityID) {
		return Session{}, Principal{}, ErrUnauthenticated
	}
	if e != nil {
		return Session{}, Principal{}, ErrSessionUnavailable
	}
	// Preserve complete grant tuples; independent dimension arrays invent new permissions.
	var raw []byte
	e = b.store.db.QueryRow(ctx, `SELECT coalesce(jsonb_agg(jsonb_build_object('permission',permission,'unitId',unit_id::text,'patientId',patient_id::text)),'[]'::jsonb) FROM access.grants WHERE issuer=$1 AND subject=$2`, s.Issuer, s.Subject).Scan(&raw)
	if e != nil {
		return Session{}, Principal{}, ErrSessionUnavailable
	}
	grants := []Grant{}
	if json.Unmarshal(raw, &grants) != nil {
		return Session{}, Principal{}, ErrSessionUnavailable
	}
	return s, Principal{ActorID: actor, FacilityID: facility, Grants: grants}, nil
}
func (b *BFF) session(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	s, p, e := b.current(ctx, r)
	if e != nil {
		status := 503
		if errors.Is(e, ErrUnauthenticated) {
			status = 401
		}
		problem(w, status, "session_unavailable", "")
		return
	}
	cid, e := correlationID()
	if e != nil {
		problem(w, 503, "session_unavailable", "")
		return
	}
	if e = auditReadFromDB(ctx, b.store.db, audit.Entry{ActorID: p.ActorID, FacilityID: p.FacilityID, ResourceID: p.ActorID, CorrelationID: cid, Action: "session.read"}); e != nil {
		problem(w, 503, "read_audit_unavailable", cid)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(struct {
		ActorID    string  `json:"actorId"`
		FacilityID string  `json:"facilityId"`
		Grants     []Grant `json:"grants"`
		CSRF       string  `json:"csrfToken"`
	}{p.ActorID, p.FacilityID, p.Grants, s.CSRF})
}
func auditReadFromDB(ctx context.Context, db sessionDB, e audit.Entry) error {
	tx, err := db.Begin(ctx)
	if err != nil {
		return ErrSessionUnavailable
	}
	defer rollback(tx)
	if _, err = tx.Exec(ctx, "SET LOCAL synchronous_commit=on"); err != nil {
		return ErrSessionUnavailable
	}
	if err = audit.Append(ctx, tx, e); err != nil {
		return err
	}
	if tx.Commit(ctx) != nil {
		return ErrSessionUnavailable
	}
	return nil
}

// Logout authenticates the stored session, not grants or principal enablement.
// A disabled principal must still be able to revoke its own valid session.
func (b *BFF) logoutSession(ctx context.Context, r *http.Request) (Session, error) {
	cookie, e := r.Cookie("__Host-clinixera-session")
	if e != nil {
		return Session{}, ErrUnauthenticated
	}
	return b.store.Load(ctx, cookie.Value)
}

func (b *BFF) logout(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	s, e := b.logoutSession(ctx, r)
	if e != nil {
		status := 503
		if errors.Is(e, ErrUnauthenticated) {
			status = 401
		}
		problem(w, status, "session_unavailable", "")
		return
	}
	if !ValidCSRF(r, b.config.Origin, s.CSRF) {
		problem(w, 403, "csrf_invalid", "")
		return
	}
	cookie, _ := r.Cookie("__Host-clinixera-session")
	hash, _ := sessionHash(cookie.Value)
	tx, e := b.store.db.Begin(ctx)
	if e != nil {
		problem(w, 503, "logout_unavailable", "")
		return
	}
	defer rollback(tx)
	if _, e = tx.Exec(ctx, "UPDATE access.sessions SET revoked_at=clock_timestamp() WHERE id_hash=$1", hash[:]); e != nil {
		problem(w, 503, "logout_unavailable", "")
		return
	}
	cid, e := correlationID()
	if e != nil {
		problem(w, 503, "logout_unavailable", "")
		return
	}
	if e = audit.Append(ctx, tx, audit.Entry{ActorID: s.ActorID, FacilityID: s.FacilityID, ResourceID: s.ActorID, CorrelationID: cid, Action: "auth.logout"}); e != nil {
		problem(w, 503, "logout_audit_unavailable", cid)
		return
	}
	if tx.Commit(ctx) != nil {
		problem(w, 503, "logout_commit_unconfirmed", cid)
		return
	}
	ClearSessionCookie(w)
	w.WriteHeader(204)
}
