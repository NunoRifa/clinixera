package access

import (
	"bytes"
	"crypto/rand"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func sessionKeys(t *testing.T) map[string][]byte {
	t.Helper()
	b := make([]byte, 32)
	if _, e := rand.Read(b); e != nil {
		t.Fatal(e)
	}
	return map[string][]byte{"key-1": b}
}
func TestSessionCipherAndCookie(t *testing.T) {
	keys := sessionKeys(t)
	s, err := NewSessionStore(nil, keys, "key-1", time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	plain := []byte("synthetic-provider-token")
	aad := []byte("bound-session")
	encrypted, err := s.seal(plain, aad)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(encrypted, plain) {
		t.Fatal("plaintext stored")
	}
	keys["key-1"][0] ^= 1
	got, err := s.open("key-1", encrypted, aad)
	if err != nil || !bytes.Equal(got, plain) {
		t.Fatal("copied keyring roundtrip", err)
	}
	if _, err = s.open("key-1", encrypted, []byte("different-session")); err == nil {
		t.Fatal("AAD mismatch accepted")
	}
	encrypted[len(encrypted)-1] ^= 1
	if _, err = s.open("key-1", encrypted, aad); err == nil {
		t.Fatal("tamper accepted")
	}
	w := httptest.NewRecorder()
	SetSessionCookie(w, "opaque-id", time.Now().Add(time.Hour))
	cookies := w.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatal(cookies)
	}
	c := cookies[0]
	if c.Name != "__Host-clinixera-session" || !c.Secure || !c.HttpOnly || c.Path != "/" || c.Domain != "" || c.SameSite != http.SameSiteLaxMode {
		t.Fatal("unsafe cookie")
	}
}
func TestSessionRejectsInvalidKeys(t *testing.T) {
	if _, err := NewSessionStore(nil, map[string][]byte{"k": []byte("short")}, "k", time.Hour); err == nil {
		t.Fatal("invalid key accepted")
	}
	if _, err := NewSessionStore(nil, sessionKeys(t), "missing", time.Hour); err == nil {
		t.Fatal("missing active key accepted")
	}
}
func TestCookieMutationNeedsCSRF(t *testing.T) {
	expected := "0123456789012345678901234567890123456789012"
	req := httptest.NewRequest("POST", "https://example.invalid/action", nil)
	req.Header.Set("Origin", "https://example.invalid")
	req.Header.Set("X-CSRF-Token", expected)
	if !ValidCSRF(req, "https://example.invalid", expected) {
		t.Fatal("valid session CSRF rejected")
	}
	req.Header.Set("X-CSRF-Token", "wrong")
	if ValidCSRF(req, "https://example.invalid", expected) {
		t.Fatal("wrong token accepted")
	}
	req.Header.Set("X-CSRF-Token", expected)
	req.Header.Set("Origin", "https://foreign.invalid")
	if ValidCSRF(req, "https://example.invalid", expected) {
		t.Fatal("cross origin accepted")
	}
}
