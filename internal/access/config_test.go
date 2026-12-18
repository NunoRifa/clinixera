package access

import (
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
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
	for _, raw := range []string{`{}`, string(b[:len(b)-1]) + `,"unknown":"secret"}`, `{"issuer":"http://issuer.invalid"}`} {
		if e = os.WriteFile(p, []byte(raw), 0600); e != nil {
			t.Fatal(e)
		}
		if _, e = LoadConfig(p); e == nil {
			t.Fatal("invalid config accepted")
		}
	}
}
