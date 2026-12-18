package main

import (
	"context"
	"testing"
)

func TestAuthStartupRequiresDatabaseAndTLS(t *testing.T) {
	for mask := 0; mask < 7; mask++ {
		t.Run(string(rune('0'+mask)), func(t *testing.T) {
			t.Setenv("AUTH_CONFIG_FILE", "synthetic-protected-config-not-opened")
			for bit, name := range []string{"DATABASE_URL", "TLS_CERT_FILE", "TLS_KEY_FILE"} {
				value := ""
				if mask&(1<<bit) != 0 {
					value = "synthetic-prerequisite-not-opened"
				}
				t.Setenv(name, value)
			}
			ctx, cancel := context.WithCancel(context.Background())
			cancel()
			err := run(ctx)
			if err == nil || err.Error() != "authentication requires database and HTTPS configuration" {
				t.Fatalf("incomplete prerequisites did not stop before dependencies: %v", err)
			}
		})
	}
}
