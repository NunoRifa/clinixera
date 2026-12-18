package app

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"time"
)

const MaxBodyBytes = 1 << 20
const shutdownTimeout = 5 * time.Second

type Dependencies struct {
	Auth   http.Handler
	Ping   func(context.Context) error
	Worker func(context.Context) error
}

func NewHandler(d Dependencies) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health/live", func(w http.ResponseWriter, r *http.Request) { health(w, http.StatusOK, "live") })
	mux.HandleFunc("GET /health/ready", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), time.Second)
		defer cancel()
		if d.Ping == nil || d.Ping(ctx) != nil {
			health(w, http.StatusServiceUnavailable, "not_ready")
			return
		}
		health(w, http.StatusOK, "ready")
	})
	if d.Auth != nil {
		mux.Handle("/auth/", d.Auth)
		mux.Handle("/api/v1/session", d.Auth)
	}
	return boundary(mux)
}

func health(w http.ResponseWriter, status int, value string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	fmt.Fprintf(w, "{\"status\":%q}\n", value)
}

func boundary(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		defer func() {
			if recover() != nil {
				slog.Error("request panic recovered")
				http.Error(w, "internal server error", http.StatusInternalServerError)
			}
		}()
		if r.ContentLength > MaxBodyBytes {
			http.Error(w, "body too large", http.StatusRequestEntityTooLarge)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, MaxBodyBytes)
		next.ServeHTTP(w, r)
	})
}

func newServer(d Dependencies) *http.Server {
	return &http.Server{Handler: NewHandler(d), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 16 << 10}
}

func Run(ctx context.Context, address string, d Dependencies) error {
	return RunTLS(ctx, address, d, "", "")
}

func RunTLS(ctx context.Context, address string, d Dependencies, certFile, keyFile string) error {
	if d.Auth != nil && certFile == "" && keyFile == "" {
		return errors.New("authentication requires TLS")
	}
	if (certFile == "") != (keyFile == "") {
		return errors.New("both TLS certificate and key are required")
	}
	var tlsConfig *tls.Config
	if certFile != "" {
		cert, err := tls.LoadX509KeyPair(certFile, keyFile)
		if err != nil {
			return errors.New("TLS certificate could not load")
		}
		tlsConfig = &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS12}
	}
	listener, err := net.Listen("tcp", address)
	if err != nil {
		return errors.New("HTTP listener could not start")
	}
	if tlsConfig != nil {
		listener = tls.NewListener(listener, tlsConfig)
	}
	return serve(ctx, listener, d)
}

func workerResult(parent context.Context, err error) error {
	if parent.Err() != nil && errors.Is(err, parent.Err()) {
		return nil
	}
	if err != nil {
		return err
	}
	return errors.New("worker stopped unexpectedly")
}

func serve(parent context.Context, listener net.Listener, d Dependencies) error {
	defer listener.Close()
	ctx, cancel := context.WithCancel(parent)
	defer cancel()
	server := newServer(d)
	server.BaseContext = func(net.Listener) context.Context { return ctx }
	httpDone := make(chan error, 1)
	workerDone := make(chan error, 1)
	go func() { httpDone <- server.Serve(listener) }()
	if d.Worker != nil {
		go func() { workerDone <- d.Worker(ctx) }()
	} else {
		workerDone = nil
	}
	var result error
	select {
	case <-ctx.Done():
	case err := <-httpDone:
		if !errors.Is(err, http.ErrServerClosed) {
			result = errors.New("HTTP server stopped unexpectedly")
		}
	case err := <-workerDone:
		workerDone = nil
		result = workerResult(parent, err)
	}
	cancel()
	cleanup, stop := context.WithTimeout(context.Background(), shutdownTimeout)
	defer stop()
	if err := server.Shutdown(cleanup); err != nil {
		_ = server.Close()
		result = errors.Join(result, errors.New("HTTP shutdown deadline exceeded"))
	}
	if workerDone != nil {
		select {
		case err := <-workerDone:
			if err != nil && !errors.Is(err, context.Canceled) {
				result = errors.Join(result, err)
			}
		case <-cleanup.Done():
			result = errors.Join(result, errors.New("worker shutdown deadline exceeded"))
		}
	}
	return result
}
