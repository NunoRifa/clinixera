package access

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"os"
	"strings"
	"time"
)

type RuntimeConfig struct {
	OIDC      OIDCConfig
	Keys      map[string][]byte
	ActiveKey string
	Lifetime  time.Duration
}

// LoadConfig reads a protected operator-supplied file, never a repository fixture.
// File ownership/mount permissions remain the operator's responsibility.
func LoadConfig(path string) (RuntimeConfig, error) {
	fail := errors.New("invalid protected authentication configuration")
	f, e := os.Open(path)
	if e != nil {
		return RuntimeConfig{}, fail
	}
	defer f.Close()
	data, e := io.ReadAll(io.LimitReader(f, 65537))
	if e != nil || len(data) > 65536 {
		return RuntimeConfig{}, fail
	}
	var raw struct {
		Issuer         string            `json:"issuer"`
		Origin         string            `json:"origin"`
		ClientID       string            `json:"clientId"`
		ClientSecret   string            `json:"clientSecret"`
		Keys           map[string]string `json:"keys"`
		ActiveKey      string            `json:"activeKey"`
		SessionSeconds int64             `json:"sessionSeconds"`
	}
	dec := json.NewDecoder(strings.NewReader(string(data)))
	dec.DisallowUnknownFields()
	if dec.Decode(&raw) != nil || dec.Decode(new(any)) != io.EOF {
		return RuntimeConfig{}, fail
	}
	if !httpsURL(raw.Issuer, false) || !httpsURL(raw.Origin, true) || raw.ClientID == "" || len(raw.ClientID) > 255 || raw.ClientSecret == "" || len(raw.ClientSecret) > 8192 || len(raw.Keys) == 0 || len(raw.Keys) > 8 {
		return RuntimeConfig{}, fail
	}
	keys := map[string][]byte{}
	for id, text := range raw.Keys {
		k, e := base64.StdEncoding.Strict().DecodeString(text)
		if e != nil || len(k) != 32 {
			return RuntimeConfig{}, fail
		}
		keys[id] = k
	}
	lifetime := time.Duration(raw.SessionSeconds) * time.Second
	if raw.SessionSeconds < 1 || raw.SessionSeconds > 86400 {
		return RuntimeConfig{}, fail
	}
	if _, e = NewSessionStore(nil, keys, raw.ActiveKey, lifetime); e != nil {
		return RuntimeConfig{}, fail
	}
	return RuntimeConfig{OIDCConfig{raw.Issuer, raw.Origin, raw.ClientID, raw.ClientSecret}, keys, raw.ActiveKey, lifetime}, nil
}
