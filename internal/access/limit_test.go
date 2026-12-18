package access

import (
	"context"
	"errors"
	"github.com/jackc/pgx/v5/pgconn"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestLoginBudgetBounded(t *testing.T) {
	now := time.Unix(1000, 0)
	var b requestBudget
	for i := 0; i < 20; i++ {
		if !b.allow(now, 20) {
			t.Fatal("early rejection")
		}
	}
	if b.allow(now, 20) {
		t.Fatal("budget exceeded")
	}
	if !b.allow(now.Add(time.Minute), 20) {
		t.Fatal("window did not reset")
	}
}

func TestLoginBudgetConcurrent(t *testing.T) {
	var b requestBudget
	var accepted atomic.Int32
	var wg sync.WaitGroup
	now := time.Now()
	for range 100 {
		wg.Go(func() {
			if b.allow(now, 20) {
				accepted.Add(1)
			}
		})
	}
	wg.Wait()
	if got := accepted.Load(); got != 20 {
		t.Fatalf("accepted %d concurrent requests; want 20", got)
	}
}

type failedCleanupDB struct {
	disabledPrincipalDB
	calls int
}

func (d *failedCleanupDB) Exec(context.Context, string, ...any) (pgconn.CommandTag, error) {
	d.calls++
	return pgconn.CommandTag{}, errors.New("cleanup unavailable")
}

func TestBFFRequestBudgets(t *testing.T) {
	store, err := NewSessionStore(nil, sessionKeys(t), "key-1", time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	store.db = disabledPrincipalDB{}
	b := &BFF{store: store}
	failed := &failedCleanupDB{}
	store.db = failed
	for range 20 {
		w := httptest.NewRecorder()
		b.Handler().ServeHTTP(w, httptest.NewRequest("GET", "https://app.invalid/auth/login", nil))
		if w.Code != 503 || len(w.Result().Cookies()) != 0 || w.Header().Get("Location") != "" {
			t.Fatalf("cleanup failure: status=%d headers=%v", w.Code, w.Header())
		}
	}
	if failed.calls != 20 {
		t.Fatalf("cleanup calls=%d want20", failed.calls)
	}
	for _, path := range []string{"/auth/callback", "/auth/callback?state=invalid&code=invalid"} {
		w := httptest.NewRecorder()
		b.Handler().ServeHTTP(w, httptest.NewRequest("GET", "https://app.invalid"+path, nil))
		if w.Code != 400 {
			t.Fatalf("login budget blocked callback: %d", w.Code)
		}
	}
	for range 2 {
		w := httptest.NewRecorder()
		b.Handler().ServeHTTP(w, httptest.NewRequest("GET", "https://app.invalid/auth/login", nil))
		if w.Code != 429 || w.Header().Get("Retry-After") != "60" || w.Header().Get("Cache-Control") != "no-store" || len(w.Result().Cookies()) != 0 || w.Header().Get("Location") != "" {
			t.Fatalf("exhausted login: status=%d headers=%v", w.Code, w.Header())
		}
	}
	for range 58 {
		w := httptest.NewRecorder()
		b.Handler().ServeHTTP(w, httptest.NewRequest("GET", "https://app.invalid/auth/callback", nil))
		if w.Code != 400 {
			t.Fatalf("callback rejected before its own budget: %d", w.Code)
		}
	}
	w := httptest.NewRecorder()
	b.Handler().ServeHTTP(w, httptest.NewRequest("GET", "https://app.invalid/auth/callback", nil))
	if w.Code != 429 || w.Header().Get("Retry-After") != "60" || len(w.Result().Cookies()) != 0 {
		t.Fatalf("exhausted callback: %d", w.Code)
	}
	for _, tc := range []struct {
		method, path string
		want         int
	}{
		{"GET", "/api/v1/session", http.StatusUnauthorized},
		{"POST", "/auth/logout", http.StatusUnauthorized},
		{"POST", "/auth/login", http.StatusMethodNotAllowed},
		{"HEAD", "/auth/login", http.StatusMethodNotAllowed},
		{"HEAD", "/auth/callback", http.StatusMethodNotAllowed},
		{"GET", "/auth/unknown", http.StatusNotFound},
	} {
		w := httptest.NewRecorder()
		b.Handler().ServeHTTP(w, httptest.NewRequest(tc.method, "https://app.invalid"+tc.path, nil))
		if w.Code != tc.want {
			t.Fatalf("%s %s: %d want %d", tc.method, tc.path, w.Code, tc.want)
		}
	}
	if failed.calls != 20 {
		t.Fatalf("denied request reached DB: calls=%d", failed.calls)
	}
	fresh := &BFF{store: store}
	for _, path := range []string{"/auth/login", "/auth/callback"} {
		w := httptest.NewRecorder()
		fresh.Handler().ServeHTTP(w, httptest.NewRequest("HEAD", "https://app.invalid"+path, nil))
		if w.Code != 405 || w.Header().Get("Allow") != "GET" || len(w.Result().Cookies()) != 0 || w.Header().Get("Location") != "" {
			t.Fatalf("HEAD before budget exhaustion: %d %v", w.Code, w.Header())
		}
	}
	if failed.calls != 20 {
		t.Fatalf("HEAD reached DB: calls=%d", failed.calls)
	}
}
