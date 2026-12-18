package app

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"io"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestAuthRequiresTLS(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	deps := Dependencies{Auth: http.NotFoundHandler()}
	for _, run := range []func() error{
		func() error { return Run(ctx, "127.0.0.1:0", deps) },
		func() error { return RunTLS(ctx, "127.0.0.1:0", deps, "", "") },
	} {
		if err := run(); err == nil || err.Error() != "authentication requires TLS" {
			t.Fatalf("auth host accepted plaintext configuration: %v", err)
		}
	}
}

func TestTLSConfigFailsClosed(t *testing.T) {
	dir := t.TempDir()
	missing := filepath.Join(dir, "missing")
	invalid := filepath.Join(dir, "invalid.pem")
	if err := os.WriteFile(invalid, []byte("synthetic-invalid-PEM"), 0600); err != nil {
		t.Fatal(err)
	}
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "synthetic.invalid"}, NotBefore: time.Now().Add(-time.Minute), NotAfter: time.Now().Add(time.Hour)}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	certFile := filepath.Join(dir, "cert.pem")
	if err = os.WriteFile(certFile, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), 0600); err != nil {
		t.Fatal(err)
	}
	other, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	rawKey, err := x509.MarshalPKCS8PrivateKey(other)
	if err != nil {
		t.Fatal(err)
	}
	otherKey := filepath.Join(dir, "other-key.pem")
	if err = os.WriteFile(otherKey, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: rawKey}), 0600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ name, cert, key, want string }{
		{"missing key", missing, "", "both TLS certificate and key are required"},
		{"missing certificate", "", missing, "both TLS certificate and key are required"},
		{"missing files", missing, missing, "TLS certificate could not load"},
		{"invalid PEM", invalid, invalid, "TLS certificate could not load"},
		{"mismatched key", certFile, otherKey, "TLS certificate could not load"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			cancel()
			called := false
			err := RunTLS(ctx, "127.0.0.1:0", Dependencies{Auth: http.NotFoundHandler(), Worker: func(context.Context) error { called = true; return nil }}, tc.cert, tc.key)
			if err == nil || err.Error() != tc.want || called {
				t.Fatalf("unsafe TLS config reached runtime: err=%v worker=%v", err, called)
			}
		})
	}
}

func TestConfiguredAuthRoutes(t *testing.T) {
	called := false
	handler := NewHandler(Dependencies{Auth: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { called = true; w.WriteHeader(401) })})
	for _, path := range []string{"/auth/login", "/api/v1/session"} {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != 401 || !called {
			t.Fatalf("auth route missing: %s %d", path, w.Code)
		}
	}
	w := httptest.NewRecorder()
	NewHandler(Dependencies{}).ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/session", nil))
	if w.Code != 404 {
		t.Fatal("unconfigured auth route activated")
	}
}

func TestLiveWithoutDatabase(t *testing.T) {
	w := httptest.NewRecorder()
	NewHandler(Dependencies{}).ServeHTTP(w, httptest.NewRequest("GET", "/health/live", nil))
	if w.Code != 200 || w.Body.String() != "{\"status\":\"live\"}\n" {
		t.Fatalf("%d %s", w.Code, w.Body.String())
	}
	if w.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("cache policy")
	}
}
func TestReadyWithoutDatabase(t *testing.T) {
	for _, ping := range []func(context.Context) error{nil, func(context.Context) error { return errors.New("secret DB message") }} {
		w := httptest.NewRecorder()
		NewHandler(Dependencies{Ping: ping}).ServeHTTP(w, httptest.NewRequest("GET", "/health/ready", nil))
		if w.Code != 503 || strings.Contains(w.Body.String(), "secret") {
			t.Fatalf("%d %s", w.Code, w.Body.String())
		}
	}
}
func TestReadyWithDatabase(t *testing.T) {
	w := httptest.NewRecorder()
	NewHandler(Dependencies{Ping: func(ctx context.Context) error {
		if _, ok := ctx.Deadline(); !ok {
			t.Fatal("unbounded readiness")
		}
		return nil
	}}).ServeHTTP(w, httptest.NewRequest("GET", "/health/ready", nil))
	if w.Code != 200 {
		t.Fatal(w.Code)
	}
}
func TestHealthMethods(t *testing.T) {
	w := httptest.NewRecorder()
	NewHandler(Dependencies{}).ServeHTTP(w, httptest.NewRequest("POST", "/health/live", nil))
	if w.Code != 405 {
		t.Fatal(w.Code)
	}
}
func TestRequestBodyLimit(t *testing.T) {
	h := boundary(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, err := io.Copy(io.Discard, r.Body)
		if err != nil {
			http.Error(w, "body too large", 413)
		}
	}))
	for _, length := range []int64{MaxBodyBytes + 1, -1} {
		r := httptest.NewRequest("POST", "/", strings.NewReader(strings.Repeat("x", MaxBodyBytes+1)))
		r.ContentLength = length
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != 413 {
			t.Fatal(w.Code)
		}
	}
}
func TestRecoveryRedactsPanic(t *testing.T) {
	w := httptest.NewRecorder()
	boundary(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic("private-payload") })).ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
	if w.Code != 500 || strings.Contains(w.Body.String(), "private") {
		t.Fatalf("%d %s", w.Code, w.Body.String())
	}
}
func TestSSEUsesRouteSpecificTimeout(t *testing.T) {
	s := newServer(Dependencies{})
	if s.WriteTimeout != 0 || s.ReadHeaderTimeout <= 0 || s.IdleTimeout <= 0 || s.MaxHeaderBytes <= 0 {
		t.Fatal("server timeouts unsafe")
	}
}
func TestShutdownStopsWorker(t *testing.T) {
	l, e := net.Listen("tcp", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	started := make(chan struct{})
	stopped := make(chan struct{})
	done := make(chan error, 1)
	go func() {
		done <- serve(ctx, l, Dependencies{Worker: func(c context.Context) error { close(started); <-c.Done(); close(stopped); return nil }})
	}()
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("worker not started")
	}
	cancel()
	select {
	case e := <-done:
		if e != nil {
			t.Fatal(e)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("shutdown blocked")
	}
	select {
	case <-stopped:
	default:
		t.Fatal("worker still running")
	}
}
func TestBodyReadDeadline(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	server := newServer(Dependencies{})
	if server.ReadTimeout <= 0 {
		t.Fatal("body reads have no deadline")
	}
	server.ReadTimeout = 50 * time.Millisecond
	server.Handler = boundary(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, err := io.Copy(io.Discard, r.Body); err == nil {
			t.Error("withheld request body unexpectedly read")
		}
		w.Header().Set("Connection", "close")
		w.WriteHeader(408)
	}))
	done := make(chan error, 1)
	go func() { done <- server.Serve(listener) }()
	defer func() { server.Close(); <-done }()
	conn, err := net.Dial("tcp", listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(time.Second))
	if _, err = io.WriteString(conn, "POST / HTTP/1.1\r\nHost: localhost\r\nContent-Length: 1\r\n\r\n"); err != nil {
		t.Fatal(err)
	}
	response, err := io.ReadAll(conn)
	if err != nil {
		t.Fatalf("server kept body read open: %v", err)
	}
	if !strings.Contains(string(response), "408") {
		t.Fatalf("missing bounded body response: %s", response)
	}
}

func TestWorkerResultCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := workerResult(ctx, context.Canceled); err != nil {
		t.Fatalf("normal cancellation returned error: %v", err)
	}
	failure := errors.New("worker failure")
	if err := workerResult(ctx, failure); !errors.Is(err, failure) {
		t.Fatal("lost failure")
	}
	if err := workerResult(context.Background(), context.Canceled); err == nil {
		t.Fatal("unexpected cancellation hidden")
	}
}

func TestWorkerCancellationIsNormal(t *testing.T) {
	for i := 0; i < 1000; i++ {
		listener, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithCancel(context.Background())
		err = serve(ctx, listener, Dependencies{Worker: func(c context.Context) error { cancel(); return c.Err() }})
		cancel()
		if err != nil {
			t.Fatalf("iteration %d: normal cancellation: %v", i, err)
		}
	}
}

func TestWorkerFailureStopsHost(t *testing.T) {
	l, e := net.Listen("tcp", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	expected := errors.New("worker failed")
	if e = serve(context.Background(), l, Dependencies{Worker: func(context.Context) error { return expected }}); !errors.Is(e, expected) {
		t.Fatal(e)
	}
}
