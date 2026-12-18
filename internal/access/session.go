package access

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrUnauthenticated = errors.New("unauthenticated")
var ErrSessionUnavailable = errors.New("session unavailable")
var keyIDPattern = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,64}$`)

type sessionDB interface {
	Begin(context.Context) (pgx.Tx, error)
	QueryRow(context.Context, string, ...any) pgx.Row
	Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
}
type SessionStore struct {
	db       sessionDB
	keys     map[string]cipher.AEAD
	active   string
	lifetime time.Duration
}

// Session is server-only. Never serialize it into an HTTP response or logs.
type Session struct {
	ActorID, FacilityID, Issuer, Subject string
	AccessToken, RefreshToken, CSRF      string
	ExpiresAt                            time.Time
}

func NewSessionStore(pool *pgxpool.Pool, keys map[string][]byte, active string, lifetime time.Duration) (*SessionStore, error) {
	if lifetime < time.Second || lifetime > 24*time.Hour || !keyIDPattern.MatchString(active) {
		return nil, errors.New("invalid session configuration")
	}
	s := &SessionStore{keys: map[string]cipher.AEAD{}, active: active, lifetime: lifetime}
	if pool != nil {
		s.db = pool
	}
	for id, key := range keys {
		if !keyIDPattern.MatchString(id) || len(key) != 32 {
			return nil, errors.New("invalid session keyring")
		}
		block, err := aes.NewCipher(append([]byte(nil), key...))
		if err != nil {
			return nil, ErrSessionUnavailable
		}
		aead, err := cipher.NewGCM(block)
		if err != nil {
			return nil, ErrSessionUnavailable
		}
		s.keys[id] = aead
	}
	if s.keys[active] == nil {
		return nil, errors.New("active session key unavailable")
	}
	return s, nil
}
func (s *SessionStore) seal(plain, aad []byte) ([]byte, error) {
	aead := s.keys[s.active]
	nonce := make([]byte, aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, ErrSessionUnavailable
	}
	return aead.Seal(nonce, nonce, plain, aad), nil
}
func (s *SessionStore) open(keyID string, sealed, aad []byte) ([]byte, error) {
	aead := s.keys[keyID]
	if aead == nil || len(sealed) < aead.NonceSize()+aead.Overhead() {
		return nil, ErrSessionUnavailable
	}
	plain, err := aead.Open(nil, sealed[:aead.NonceSize()], sealed[aead.NonceSize():], aad)
	if err != nil {
		return nil, ErrSessionUnavailable
	}
	return plain, nil
}
func opaqueID() (string, error) {
	var b [32]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", ErrSessionUnavailable
	}
	return base64.RawURLEncoding.EncodeToString(b[:]), nil
}
func sessionHash(id string) ([32]byte, error) {
	b, err := base64.RawURLEncoding.DecodeString(id)
	if err != nil || len(b) != 32 || base64.RawURLEncoding.EncodeToString(b) != id {
		return [32]byte{}, ErrUnauthenticated
	}
	return sha256.Sum256([]byte(id)), nil
}
func sessionAAD(hash [32]byte, key string, e Session) []byte {
	b, _ := json.Marshal([]string{base64.RawURLEncoding.EncodeToString(hash[:]), key, e.ActorID, e.FacilityID, e.Issuer, e.Subject, e.ExpiresAt.UTC().Format(time.RFC3339Nano)})
	return b
}
func validSession(e Session) bool {
	return validID(e.ActorID) && validID(e.FacilityID) && len(e.Issuer) > 0 && len(e.Issuer) <= 2048 && len(e.Subject) > 0 && len(e.Subject) <= 255 && len(e.AccessToken) <= 16384 && len(e.RefreshToken) <= 16384
}

func (s *SessionStore) insert(ctx context.Context, tx pgx.Tx, e Session) (string, error) {
	if !validSession(e) {
		return "", errors.New("invalid server session identity")
	}
	id, err := opaqueID()
	if err != nil {
		return "", err
	}
	hash, _ := sessionHash(id)
	csrf, err := opaqueID()
	if err != nil {
		return "", err
	}
	e.CSRF = csrf
	if err = tx.QueryRow(ctx, "SELECT clock_timestamp()+$1::bigint*interval '1 second'", int64(s.lifetime/time.Second)).Scan(&e.ExpiresAt); err != nil {
		return "", ErrSessionUnavailable
	}
	plain, err := json.Marshal(struct{ Access, Refresh, CSRF string }{e.AccessToken, e.RefreshToken, e.CSRF})
	if err != nil {
		return "", ErrSessionUnavailable
	}
	sealed, err := s.seal(plain, sessionAAD(hash, s.active, e))
	if err != nil {
		return "", err
	}
	_, err = tx.Exec(ctx, `INSERT INTO access.sessions(id_hash,actor_id,facility_id,issuer,subject,key_id,payload,expires_at) VALUES($1,$2::uuid,$3::uuid,$4,$5,$6,$7,$8)`, hash[:], e.ActorID, e.FacilityID, e.Issuer, e.Subject, s.active, sealed, e.ExpiresAt)
	if err != nil {
		return "", ErrSessionUnavailable
	}
	return id, nil
}
func rollback(tx pgx.Tx) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	_ = tx.Rollback(ctx)
}
func (s *SessionStore) Create(ctx context.Context, e Session) (string, error) {
	if s.db == nil {
		return "", ErrSessionUnavailable
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return "", ErrSessionUnavailable
	}
	defer rollback(tx)
	id, err := s.insert(ctx, tx, e)
	if err != nil {
		return "", err
	}
	if tx.Commit(ctx) != nil {
		return "", ErrSessionUnavailable
	}
	return id, nil
}
func (s *SessionStore) load(ctx context.Context, q interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}, id string, lock bool) (Session, error) {
	hash, err := sessionHash(id)
	if err != nil {
		return Session{}, err
	}
	sql := `SELECT actor_id::text,facility_id::text,issuer,subject,key_id,payload,expires_at FROM access.sessions WHERE id_hash=$1 AND revoked_at IS NULL AND expires_at>clock_timestamp()`
	if lock {
		sql += " FOR UPDATE"
	}
	var e Session
	var key string
	var sealed []byte
	err = q.QueryRow(ctx, sql, hash[:]).Scan(&e.ActorID, &e.FacilityID, &e.Issuer, &e.Subject, &key, &sealed, &e.ExpiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Session{}, ErrUnauthenticated
	}
	if err != nil {
		return Session{}, ErrSessionUnavailable
	}
	plain, err := s.open(key, sealed, sessionAAD(hash, key, e))
	if err != nil {
		return Session{}, err
	}
	var p struct{ Access, Refresh, CSRF string }
	if json.Unmarshal(plain, &p) != nil {
		return Session{}, ErrSessionUnavailable
	}
	e.AccessToken = p.Access
	e.RefreshToken = p.Refresh
	e.CSRF = p.CSRF
	if !validSession(e) {
		return Session{}, ErrSessionUnavailable
	}
	if _, err = sessionHash(e.CSRF); err != nil {
		return Session{}, ErrSessionUnavailable
	}
	return e, nil
}
func (s *SessionStore) Load(ctx context.Context, id string) (Session, error) {
	if s.db == nil {
		return Session{}, ErrSessionUnavailable
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	return s.load(ctx, s.db, id, false)
}
func (s *SessionStore) Revoke(ctx context.Context, id string) error {
	hash, err := sessionHash(id)
	if err != nil {
		return err
	}
	if s.db == nil {
		return ErrSessionUnavailable
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	_, err = s.db.Exec(ctx, "UPDATE access.sessions SET revoked_at=clock_timestamp() WHERE id_hash=$1 AND revoked_at IS NULL", hash[:])
	if err != nil {
		return ErrSessionUnavailable
	}
	return nil
}
func (s *SessionStore) Rotate(ctx context.Context, id string) (string, error) {
	if s.db == nil {
		return "", ErrSessionUnavailable
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return "", ErrSessionUnavailable
	}
	defer rollback(tx)
	e, err := s.load(ctx, tx, id, true)
	if err != nil {
		return "", err
	}
	fresh, err := s.insert(ctx, tx, e)
	if err != nil {
		return "", err
	}
	hash, _ := sessionHash(id)
	if _, err = tx.Exec(ctx, "UPDATE access.sessions SET revoked_at=clock_timestamp() WHERE id_hash=$1", hash[:]); err != nil {
		return "", ErrSessionUnavailable
	}
	if tx.Commit(ctx) != nil {
		return "", ErrSessionUnavailable
	}
	return fresh, nil
}

func SetSessionCookie(w http.ResponseWriter, id string, expires time.Time) {
	http.SetCookie(w, &http.Cookie{Name: "__Host-clinixera-session", Value: id, Path: "/", Expires: expires, Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode})
}
func ClearSessionCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{Name: "__Host-clinixera-session", Value: "", Path: "/", MaxAge: -1, Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode})
}
func ValidCSRF(r *http.Request, origin, expected string) bool {
	u, err := url.Parse(origin)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil || u.Path != "" || u.RawQuery != "" || u.Fragment != "" {
		return false
	}
	if r.Method == "GET" || r.Method == "HEAD" || r.Method == "OPTIONS" {
		return false
	}
	actual := r.Header.Get("X-CSRF-Token")
	if len(expected) != 43 || len(actual) != 43 || len(r.Header.Values("Origin")) != 1 || r.Header.Get("Origin") != origin {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(actual), []byte(expected)) == 1 && !strings.Contains(actual, " ")
}
