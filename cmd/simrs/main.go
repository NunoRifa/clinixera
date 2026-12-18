package main

import (
	"clinixera/internal/access"
	"clinixera/internal/app"
	"clinixera/internal/platform/postgres"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx); err != nil {
		slog.Error("backend stopped")
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	deps := app.Dependencies{}
	authFile := os.Getenv("AUTH_CONFIG_FILE")
	certFile, keyFile := os.Getenv("TLS_CERT_FILE"), os.Getenv("TLS_KEY_FILE")
	if authFile != "" && (os.Getenv("DATABASE_URL") == "" || certFile == "" || keyFile == "") {
		return errors.New("authentication requires database and HTTPS configuration")
	}
	if dsn := os.Getenv("DATABASE_URL"); dsn != "" {
		pool, err := postgres.Open(ctx, dsn)
		if err != nil {
			return err
		}
		defer pool.Close()
		deps.Ping = pool.Ping
		if authFile != "" {
			cfg, err := access.LoadConfig(authFile)
			if err != nil {
				return err
			}
			store, err := access.NewSessionStore(pool, cfg.Keys, cfg.ActiveKey, cfg.Lifetime)
			if err != nil {
				return errors.New("authentication session store configuration failed")
			}
			bff, err := access.NewBFF(ctx, cfg.OIDC, store, &http.Client{})
			if err != nil {
				return errors.New("authentication provider configuration failed")
			}
			deps.Auth = bff.Handler()
		}
	}
	address := os.Getenv("HTTP_ADDR")
	if address == "" {
		address = "127.0.0.1:8080"
	}
	return app.RunTLS(ctx, address, deps, certFile, keyFile)
}
