package access

import (
	"context"
	"net/http"
	"testing"
)

func TestOIDCRejectsUnsafeConfiguration(t *testing.T) {
	for _, cfg := range []OIDCConfig{{Issuer: "http://issuer.invalid", Origin: "https://app.invalid", ClientID: "test"}, {Issuer: "https://issuer.invalid", Origin: "https://app.invalid/path", ClientID: "test"}, {Issuer: "https://issuer.invalid", Origin: "https://app.invalid", ClientID: ""}} {
		if _, err := NewBFF(context.Background(), cfg, nil, &http.Client{}); err == nil {
			t.Fatal("unsafe config accepted")
		}
	}
}
