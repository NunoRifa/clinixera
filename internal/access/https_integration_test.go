//go:build integration

package access

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"clinixera/internal/testsupport/disposable"
	"github.com/jackc/pgx/v5"
)

func TestOIDCHTTPSTwoInstances(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	t.Setenv("SIMRS_TEST_DISPOSABLE", "1")
	db, err := disposable.Start(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cleanup, stop := context.WithTimeout(context.Background(), 15*time.Second)
		defer stop()
		if err := db.Close(cleanup); err != nil {
			t.Error(err)
		}
	})
	for _, name := range []string{"00001_access_audit.sql", "00002_sessions.sql", "00003_oidc_bff.sql"} {
		raw, err := os.ReadFile("../../migrations/" + name)
		if err != nil {
			t.Fatal(err)
		}
		if err := db.WithTx(ctx, func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, strings.Split(string(raw), "-- +goose Down")[0])
			return err
		}); err != nil {
			t.Fatal(err)
		}
	}
	issuer := newIssuerFixture(t)
	err = db.WithConn(ctx, func(owner *pgx.Conn) error {
		firstConn := connectAppRole(t, ctx, owner)
		secondConn, err := pgx.ConnectConfig(ctx, firstConn.Config())
		if err != nil {
			t.Fatal("second app-role connection failed")
		}
		t.Cleanup(func() {
			cleanup, stop := context.WithTimeout(context.Background(), time.Second)
			defer stop()
			if err := secondConn.Close(cleanup); err != nil {
				t.Error("second app-role close failed")
			}
		})
		var firstPID, secondPID int
		if err := firstConn.QueryRow(ctx, "SELECT pg_backend_pid()").Scan(&firstPID); err != nil {
			return err
		}
		if err := secondConn.QueryRow(ctx, "SELECT pg_backend_pid()").Scan(&secondPID); err != nil {
			return err
		}
		if firstPID == secondPID {
			t.Fatal("instances share one database connection")
		}
		muxes := []*http.ServeMux{http.NewServeMux(), http.NewServeMux()}
		servers := []*httptest.Server{httptest.NewTLSServer(muxes[0]), httptest.NewTLSServer(muxes[1])}
		for _, server := range servers {
			t.Cleanup(server.Close)
		}
		keys := sessionKeys(t)
		for i, conn := range []*pgx.Conn{firstConn, secondConn} {
			store, err := NewSessionStore(nil, keys, "key-1", time.Hour)
			if err != nil {
				return err
			}
			store.db = conn
			bff, err := NewBFF(ctx, OIDCConfig{Issuer: issuer.server.URL, Origin: servers[0].URL, ClientID: "c02-local-client"}, store, issuer.server.Client())
			if err != nil {
				return err
			}
			muxes[i].Handle("/", bff.Handler())
		}
		if _, err := owner.Exec(ctx, "INSERT INTO access.principals(issuer,subject,actor_id,facility_id,enabled) VALUES($1,'synthetic-verified-subject',$2::uuid,$3::uuid,true)", issuer.server.URL, actorID, facilityID); err != nil {
			return err
		}
		roots := x509.NewCertPool()
		for _, server := range append(servers, issuer.server) {
			roots.AddCert(server.Certificate())
		}
		transport := &http.Transport{TLSClientConfig: &tls.Config{RootCAs: roots, MinVersion: tls.VersionTLS12}}
		t.Cleanup(transport.CloseIdleConnections)
		jar, err := cookiejar.New(nil)
		if err != nil {
			return err
		}
		client := &http.Client{Transport: transport, Jar: jar, Timeout: 5 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
		request := func(method, target, csrf string) (*http.Response, []byte, error) {
			req, err := http.NewRequestWithContext(ctx, method, target, nil)
			if err != nil {
				return nil, nil, err
			}
			if method == "POST" {
				req.Header.Set("Origin", servers[0].URL)
				req.Header.Set("X-CSRF-Token", csrf)
			}
			res, err := client.Do(req)
			if err != nil {
				return nil, nil, err
			}
			defer res.Body.Close()
			body, err := io.ReadAll(io.LimitReader(res.Body, 65537))
			return res, body, err
		}
		login, _, err := request("GET", servers[0].URL+"/auth/login", "")
		if err != nil {
			return err
		}
		if login.StatusCode != 302 {
			t.Fatalf("network login status=%d", login.StatusCode)
		}
		assertCookie := func(res *http.Response, name string) {
			t.Helper()
			for _, c := range res.Cookies() {
				if c.Name == name {
					if !c.Secure || !c.HttpOnly || c.Path != "/" || c.Domain != "" || c.SameSite != http.SameSiteLaxMode || len(c.Value) != 43 {
						t.Fatal("unsafe network session/binding cookie")
					}
					return
				}
			}
			t.Fatal("expected network cookie absent")
		}
		assertCookie(login, "__Host-clinixera-login")
		authorize, _, err := request("GET", login.Header.Get("Location"), "")
		if err != nil {
			return err
		}
		if authorize.StatusCode != 302 {
			t.Fatal("fixture provider did not redirect")
		}
		callback, err := url.Parse(authorize.Header.Get("Location"))
		if err != nil {
			return err
		}
		if callback.Scheme+"://"+callback.Host != servers[0].URL {
			t.Fatal("unexpected callback origin")
		}
		type outcome struct {
			response *http.Response
			body     []byte
			err      error
		}
		// Freeze the same browser binding before either response can expire it in the jar.
		binding := jar.Cookies(callback)
		callbackClient := *client
		callbackClient.Jar = nil
		outcomes := make([]outcome, 2)
		start := make(chan struct{})
		var wg sync.WaitGroup
		for i := range servers {
			wg.Go(func() {
				<-start
				req, err := http.NewRequestWithContext(ctx, "GET", servers[i].URL+callback.RequestURI(), nil)
				if err != nil {
					outcomes[i].err = err
					return
				}
				for _, cookie := range binding {
					req.AddCookie(cookie)
				}
				res, err := callbackClient.Do(req)
				outcomes[i].response, outcomes[i].err = res, err
				if err != nil {
					return
				}
				defer res.Body.Close()
				outcomes[i].body, outcomes[i].err = io.ReadAll(io.LimitReader(res.Body, 65537))
			})
		}
		close(start)
		wg.Wait()
		success, denied := 0, 0
		for _, out := range outcomes {
			if out.err != nil {
				return out.err
			}
			switch out.response.StatusCode {
			case 302:
				success++
				assertCookie(out.response, "__Host-clinixera-session")
				jar.SetCookies(callback, out.response.Cookies())
				if out.response.Header.Get("Location") != "/" {
					t.Fatal("login destination changed")
				}
			case 400:
				denied++
				if len(out.response.Cookies()) != 0 || !strings.Contains(string(out.body), "invalid_login_state") {
					t.Fatal("losing callback returned session or wrong failure")
				}
			default:
				t.Fatalf("concurrent callback status=%d", out.response.StatusCode)
			}
		}
		if success != 1 || denied != 1 {
			t.Fatalf("callbacks success=%d denied=%d", success, denied)
		}
		count := func(query string, want int) {
			t.Helper()
			var got int
			if err := owner.QueryRow(ctx, query).Scan(&got); err != nil {
				t.Fatal(err)
			}
			if got != want {
				t.Fatalf("committed count=%d want%d", got, want)
			}
		}
		count("SELECT count(*) FROM access.sessions", 1)
		count("SELECT count(*) FROM audit.events WHERE action='auth.login'", 1)
		// Go1.27 cookiejar treats loopback HTTP as secure; use a non-loopback host for this check.
		secureURL, _ := url.Parse("https://synthetic.invalid/")
		plainURL, _ := url.Parse("http://synthetic.invalid/")
		secureJar, _ := cookiejar.New(nil)
		for _, out := range outcomes {
			if out.response.StatusCode == 302 {
				for _, cookie := range out.response.Cookies() {
					if cookie.Name == "__Host-clinixera-session" {
						secureJar.SetCookies(secureURL, []*http.Cookie{cookie})
					}
				}
			}
		}
		if len(secureJar.Cookies(secureURL)) != 1 || len(secureJar.Cookies(plainURL)) != 0 {
			t.Fatal("Secure cookie scheme boundary failed")
		}
		var csrf string
		for _, server := range servers {
			res, body, err := request("GET", server.URL+"/api/v1/session", "")
			if err != nil {
				return err
			}
			if res.TLS == nil || res.StatusCode != 200 || res.Header.Get("Cache-Control") != "no-store" || strings.Contains(string(body), "synthetic-provider") {
				t.Fatal("HTTPS session read failed or leaked token")
			}
			var dto struct {
				Actor string `json:"actorId"`
				CSRF  string `json:"csrfToken"`
			}
			if json.Unmarshal(body, &dto) != nil || dto.Actor != actorID || len(dto.CSRF) != 43 {
				t.Fatal("invalid cross-instance session")
			}
			if csrf != "" && csrf != dto.CSRF {
				t.Fatal("instances disagree on session CSRF")
			}
			csrf = dto.CSRF
		}
		count("SELECT count(*) FROM audit.events WHERE action='session.read'", 2)
		bad, _, err := request("POST", servers[1].URL+"/auth/logout", "invalid")
		if err != nil {
			return err
		}
		if bad.StatusCode != 403 || len(bad.Cookies()) != 0 {
			t.Fatal("invalid CSRF accepted")
		}
		count("SELECT count(*) FROM access.sessions WHERE revoked_at IS NULL", 1)
		logout, _, err := request("POST", servers[0].URL+"/auth/logout", csrf)
		if err != nil {
			return err
		}
		if logout.StatusCode != 204 {
			t.Fatalf("network logout status=%d", logout.StatusCode)
		}
		count("SELECT count(*) FROM audit.events WHERE action='auth.logout'", 1)
		// Keep the old opaque cookie to prove server revocation, not only jar deletion.
		var old *http.Cookie
		for _, out := range outcomes {
			for _, c := range out.response.Cookies() {
				if c.Name == "__Host-clinixera-session" {
					old = c
				}
			}
		}
		for _, server := range servers {
			oldClient := *client
			oldClient.Jar = nil
			req, err := http.NewRequestWithContext(ctx, "GET", server.URL+"/api/v1/session", nil)
			if err != nil {
				return err
			}
			req.AddCookie(old)
			res, err := oldClient.Do(req)
			if err != nil {
				return err
			}
			res.Body.Close()
			if res.StatusCode != 401 {
				t.Fatal("revoked session accepted by instance")
			}
		}
		replayRequest, err := http.NewRequestWithContext(ctx, "GET", servers[1].URL+callback.RequestURI(), nil)
		if err != nil {
			return err
		}
		for _, cookie := range binding {
			replayRequest.AddCookie(cookie)
		}
		replay, err := callbackClient.Do(replayRequest)
		if err != nil {
			return err
		}
		replayBody, readErr := io.ReadAll(io.LimitReader(replay.Body, 65537))
		replay.Body.Close()
		if readErr != nil {
			return readErr
		}
		if replay.StatusCode != 400 || !strings.Contains(string(replayBody), "invalid_login_state") || len(replay.Cookies()) != 0 {
			t.Fatal("consumed callback replay not rejected by state check")
		}
		count("SELECT count(*) FROM access.sessions", 1)
		count("SELECT count(*) FROM audit.events WHERE action='auth.login'", 1)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
