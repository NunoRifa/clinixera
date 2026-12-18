package access

import (
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAuthConfigFailsClosed(t *testing.T) {
	p := filepath.Join(t.TempDir(), "auth.json")
	key := sessionKeys(t)["key-1"]
	valid := map[string]any{"issuer": "https://issuer.invalid", "origin": "https://app.invalid", "clientId": "fixture", "clientSecret": "synthetic", "activeKey": "v1", "keys": map[string]string{"v1": base64.StdEncoding.EncodeToString(key)}, "sessionSeconds": 3600}
	b, _ := json.Marshal(valid)
	if e := os.WriteFile(p, b, 0600); e != nil {
		t.Fatal(e)
	}
	cfg, e := LoadConfig(p)
	if e != nil || len(cfg.Keys["v1"]) != 32 {
		t.Fatal("valid config", e)
	}
	for _, tc := range []struct {
		name, field string
		value       any
	}{
		{"HTTP issuer", "issuer", "http://issuer.invalid"},
		{"issuer userinfo", "issuer", "https://synthetic-secret@issuer.invalid"},
		{"origin path", "origin", "https://app.invalid/path"},
		{"origin query", "origin", "https://app.invalid?secret=synthetic"},
		{"missing client", "clientId", ""},
		{"long client", "clientId", strings.Repeat("x", 256)},
		{"missing secret", "clientSecret", ""},
		{"long secret", "clientSecret", strings.Repeat("x", 8193)},
		{"no keys", "keys", map[string]string{}},
		{"invalid base64", "keys", map[string]string{"v1": "not-base64"}},
		{"wrong key size", "keys", map[string]string{"v1": base64.StdEncoding.EncodeToString(make([]byte, 31))}},
		{"absent active key", "activeKey", "missing"},
		{"zero lifetime", "sessionSeconds", 0},
		{"negative lifetime", "sessionSeconds", -1},
		{"excess lifetime", "sessionSeconds", 86401},
	} {
		t.Run(tc.name, func(t *testing.T) {
			changed := make(map[string]any, len(valid))
			for k, v := range valid {
				changed[k] = v
			}
			changed[tc.field] = tc.value
			raw, err := json.Marshal(changed)
			if err != nil {
				t.Fatal(err)
			}
			if err = os.WriteFile(p, raw, 0600); err != nil {
				t.Fatal(err)
			}
			got, err := LoadConfig(p)
			if err == nil || err.Error() != "invalid protected authentication configuration" || got.Keys != nil || got.OIDC.ClientSecret != "" {
				t.Fatal("invalid config did not fail closed with redacted error")
			}
		})
	}
	for _, raw := range []string{`{}`, string(b[:len(b)-1]) + `,"unknown":"synthetic-secret"}`, string(b) + ` {}`, string(b) + strings.Repeat(" ", 65537)} {
		if err := os.WriteFile(p, []byte(raw), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := LoadConfig(p); err == nil || err.Error() != "invalid protected authentication configuration" {
			t.Fatal("invalid JSON shape/size accepted or leaked error")
		}
	}
	if _, err := LoadConfig(filepath.Join(t.TempDir(), "missing")); err == nil || err.Error() != "invalid protected authentication configuration" {
		t.Fatal("missing file did not fail closed")
	}
}
