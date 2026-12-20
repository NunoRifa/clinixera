//go:build integration && browserintegration

package access

import (
	"bufio"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"clinixera/internal/testsupport/disposable"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func browserCertificate(t *testing.T) (tls.Certificate, string) {
	t.Helper()
	key, e := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if e != nil {
		t.Fatal(e)
	}
	template := &x509.Certificate{SerialNumber: big.NewInt(time.Now().UnixNano()), Subject: pkix.Name{CommonName: "C02 ephemeral browser fixture"}, NotBefore: time.Now().Add(-time.Minute), NotAfter: time.Now().Add(time.Hour), IPAddresses: []net.IP{net.ParseIP("127.0.0.1")}, KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}, BasicConstraintsValid: true}
	der, e := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if e != nil {
		t.Fatal(e)
	}
	leaf, e := x509.ParseCertificate(der)
	if e != nil {
		t.Fatal(e)
	}
	hash := sha256.Sum256(leaf.RawSubjectPublicKeyInfo)
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key, Leaf: leaf}, base64.StdEncoding.EncodeToString(hash[:])
}

func TestOIDCBrowserHTTPS(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	t.Setenv("SIMRS_TEST_DISPOSABLE", "1")
	root, e := filepath.Abs("../..")
	if e != nil {
		t.Fatal(e)
	}
	if _, e = os.Stat(filepath.Join(root, "web", "dist", "index.html")); e != nil {
		t.Fatal("build web/dist before browser integration")
	}
	db, e := disposable.Start(ctx)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() {
		c, stop := context.WithTimeout(context.Background(), 15*time.Second)
		defer stop()
		if e := db.Close(c); e != nil {
			t.Error(e)
		}
	})
	for _, name := range []string{"00001_access_audit.sql", "00002_sessions.sql", "00003_oidc_bff.sql"} {
		raw, e := os.ReadFile(filepath.Join(root, "migrations", name))
		if e != nil {
			t.Fatal(e)
		}
		if e = db.WithTx(ctx, func(tx pgx.Tx) error { _, e := tx.Exec(ctx, strings.Split(string(raw), "-- +goose Down")[0]); return e }); e != nil {
			t.Fatal(e)
		}
	}
	cert, spki := browserCertificate(t)
	issuer := issuerWithCertificate(t, &cert)
	e = db.WithConn(ctx, func(owner *pgx.Conn) error {
		appConn := connectAppRole(t, ctx, owner)
		var selected atomic.Int32
		var hits [2]atomic.Int32
		var proxies [2]*httputil.ReverseProxy
		files := http.FileServer(http.Dir(filepath.Join(root, "web", "dist")))
		gateway := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if strings.HasPrefix(r.URL.Path, "/auth/") || r.URL.Path == "/api/v1/session" {
				i := selected.Load()
				hits[i].Add(1)
				proxies[i].ServeHTTP(w, r)
				return
			}
			if r.URL.Path == "/session" {
				r = r.Clone(r.Context())
				r.URL.Path = "/"
			}
			files.ServeHTTP(w, r)
		}))
		gateway.TLS = &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS12}
		gateway.Config.ErrorLog = log.New(io.Discard, "", 0)
		gateway.StartTLS()
		t.Cleanup(gateway.Close)
		keys := sessionKeys(t)
		for i := range proxies {
			cfg, e := pgxpool.ParseConfig("")
			if e != nil {
				return e
			}
			cfg.ConnConfig = appConn.Config()
			cfg.MaxConns = 2
			cfg.MinConns = 0
			pool, e := pgxpool.NewWithConfig(ctx, cfg)
			if e != nil {
				return e
			}
			t.Cleanup(pool.Close)
			if e = pool.Ping(ctx); e != nil {
				return fmt.Errorf("restricted browser pool unavailable")
			}
			store, e := NewSessionStore(pool, keys, "key-1", time.Hour)
			if e != nil {
				return e
			}
			bff, e := NewBFF(ctx, OIDCConfig{Issuer: issuer.server.URL, Origin: gateway.URL, ClientID: "c02-local-client"}, store, issuer.server.Client())
			if e != nil {
				return e
			}
			server := httptest.NewTLSServer(bff.Handler())
			t.Cleanup(server.Close)
			target, _ := url.Parse(server.URL)
			proxy := httputil.NewSingleHostReverseProxy(target)
			transport := server.Client().Transport.(*http.Transport).Clone()
			t.Cleanup(transport.CloseIdleConnections)
			proxy.Transport = transport
			proxy.ErrorLog = log.New(io.Discard, "", 0)
			proxy.ErrorHandler = func(w http.ResponseWriter, _ *http.Request, _ error) { http.Error(w, "fixture unavailable", 503) }
			proxies[i] = proxy
		}
		if _, e := owner.Exec(ctx, "INSERT INTO access.principals(issuer,subject,actor_id,facility_id,enabled) VALUES($1,'synthetic-verified-subject',$2::uuid,$3::uuid,true)", issuer.server.URL, actorID, facilityID); e != nil {
			return e
		}
		cmd := exec.CommandContext(ctx, "node", filepath.Join(root, "web", "e2e", "oidc-browser.mjs"))
		cmd.Dir = root
		cmd.Stderr = io.Discard
		input, e := cmd.StdinPipe()
		if e != nil {
			return e
		}
		output, e := cmd.StdoutPipe()
		if e != nil {
			return e
		}
		if e = cmd.Start(); e != nil {
			return fmt.Errorf("browser process could not start")
		}
		defer func() {
			input.Close()
			if cmd.ProcessState == nil {
				_ = cmd.Process.Kill()
				_ = cmd.Wait()
			}
		}()
		encoder := json.NewEncoder(input)
		if e = encoder.Encode(map[string]string{"baseURL": gateway.URL, "issuerURL": issuer.server.URL, "spki": spki}); e != nil {
			return e
		}
		scanner := bufio.NewScanner(output)
		scanner.Buffer(make([]byte, 1024), 4096)
		done := false
		for scanner.Scan() {
			var request struct {
				Action string `json:"action"`
			}
			if json.Unmarshal(scanner.Bytes(), &request) != nil {
				return fmt.Errorf("invalid browser protocol")
			}
			switch request.Action {
			case "first":
				selected.Store(0)
			case "second":
				selected.Store(1)
			case "audit-off":
				_, e = owner.Exec(ctx, "ALTER TABLE audit.events ADD CONSTRAINT browser_audit_outage CHECK(action<>'session.read') NOT VALID")
			case "audit-on":
				_, e = owner.Exec(ctx, "ALTER TABLE audit.events DROP CONSTRAINT browser_audit_outage")
			case "revoke":
				_, e = owner.Exec(ctx, "UPDATE access.sessions SET revoked_at=clock_timestamp() WHERE revoked_at IS NULL")
			case "done":
				done = true
			case "failed:startup", "failed:anonymous", "failed:verified-login", "failed:shared-session", "failed:csrf-denied", "failed:audit-failure", "failed:revocation", "failed:fresh-login", "failed:logout-other-instance", "failed:old-cookie-replay":
				return fmt.Errorf("browser assertion failed at %s", strings.TrimPrefix(request.Action, "failed:"))
			default:
				return fmt.Errorf("unexpected browser action")
			}
			if e != nil {
				return fmt.Errorf("browser fixture command failed")
			}
			if e = encoder.Encode(map[string]bool{"ok": true}); e != nil {
				return e
			}
		}
		input.Close()
		if e = scanner.Err(); e != nil {
			return fmt.Errorf("browser protocol read failed")
		}
		if e = cmd.Wait(); e != nil {
			return fmt.Errorf("browser process failed")
		}
		if !done || hits[0].Load() == 0 || hits[1].Load() == 0 {
			return fmt.Errorf("browser did not exercise both instances")
		}
		var logins, logouts, active int
		if e = owner.QueryRow(ctx, "SELECT count(*) FILTER(WHERE action='auth.login'),count(*) FILTER(WHERE action='auth.logout') FROM audit.events").Scan(&logins, &logouts); e != nil {
			return e
		}
		if e = owner.QueryRow(ctx, "SELECT count(*) FROM access.sessions WHERE revoked_at IS NULL").Scan(&active); e != nil {
			return e
		}
		if logins != 2 || logouts != 1 || active != 0 {
			return fmt.Errorf("browser committed counts login=%d logout=%d active=%d", logins, logouts, active)
		}
		t.Log("browser HTTPS: verified login2/logout1, two instances, CSRF/audit failure/revocation/privacy checks passed")
		return nil
	})
	if e != nil {
		t.Fatal(e)
	}
}
