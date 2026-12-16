package postgres

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestPoolConfigBounded(t *testing.T) {
	cfg, e := poolConfig("postgres://app:synthetic-password@127.0.0.1:1/unused?sslmode=disable&pool_max_conns=10000")
	if e != nil {
		t.Fatal(e)
	}
	if cfg.MaxConns != 4 || cfg.MinConns != 0 || cfg.ConnConfig.ConnectTimeout != 2*time.Second {
		t.Fatal("unbounded config")
	}
}
func TestPoolInvalidConfigRedacted(t *testing.T) {
	_, e := Open(context.Background(), "postgres://synthetic-secret:%zz@invalid/db")
	if e == nil || strings.Contains(e.Error(), "synthetic-secret") {
		t.Fatal("error leak", e)
	}
}
func TestOpenDoesNotRequireDatabase(t *testing.T) {
	p, e := Open(context.Background(), "postgres://app:synthetic-password@127.0.0.1:1/unused?sslmode=disable")
	if e != nil {
		t.Fatal(e)
	}
	defer p.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	if p.Ping(ctx) == nil {
		t.Fatal("unexpected live DB")
	}
}
