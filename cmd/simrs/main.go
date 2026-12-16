package main

import (
	"clinixera/internal/app"
	"clinixera/internal/platform/postgres"
	"context"
	"log/slog"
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
	if dsn := os.Getenv("DATABASE_URL"); dsn != "" {
		pool, err := postgres.Open(ctx, dsn)
		if err != nil {
			return err
		}
		defer pool.Close()
		deps.Ping = pool.Ping
	}
	address := os.Getenv("HTTP_ADDR")
	if address == "" {
		address = "127.0.0.1:8080"
	}
	return app.Run(ctx, address, deps)
}
