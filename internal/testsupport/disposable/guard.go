// Package disposable owns isolated PostgreSQL fixtures for integration tests.
// It is never imported by the application runtime.
package disposable

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const image = "docker.io/library/postgres@sha256:3fb624f672a1cb628d0bdc0f533cffad31345421eedf16ab1f85ed1ea0d07d2e"

type evidence struct {
	id, expectedID, runID, label, host string
	running                            bool
	port                               int
	allowed                            []string
}

func validate(e evidence) error {
	if e.id == "" || e.id != e.expectedID || len(e.runID) != 36 || !strings.HasPrefix(e.runID, "c01-") || e.label != e.runID || !e.running || e.host != "127.0.0.1" || e.port < 1 || e.port > 65535 {
		return errors.New("target is not an owned disposable database")
	}
	if _, err := hex.DecodeString(strings.TrimPrefix(e.runID, "c01-")); err != nil {
		return errors.New("invalid run identity")
	}
	endpoint := net.JoinHostPort(e.host, strconv.Itoa(e.port))
	for _, allowed := range e.allowed {
		if endpoint == allowed {
			return nil
		}
	}
	return errors.New("database endpoint is not allowlisted")
}

type containerInfo struct {
	ID              string `json:"Id"`
	State           struct{ Running bool }
	Config          struct{ Labels map[string]string }
	NetworkSettings struct {
		Ports map[string][]struct{ HostIP, HostPort string }
	}
}

// Database contains ownership evidence created by Start, not client-supplied DSNs.
// A marker or environment flag alone never creates a usable fixture.
type Database struct {
	id, runID, name, endpoint string
	pool                      *pgxpool.Pool
}

func docker(ctx context.Context, input string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, "docker", args...)
	if input != "" {
		cmd.Stdin = strings.NewReader(input)
	}
	// Do not include command output, credentials, or SQL in propagated errors.
	output, err := cmd.Output()
	if err != nil {
		return nil, errors.New("disposable Docker operation failed")
	}
	return output, nil
}

func localEngine(ctx context.Context) error {
	for _, key := range []string{"DOCKER_HOST", "DOCKER_CONTEXT"} {
		if os.Getenv(key) != "" {
			return errors.New("Docker environment overrides are not accepted for database fixtures")
		}
	}
	out, err := docker(ctx, "", "context", "inspect", "--format", "{{.Endpoints.docker.Host}}")
	if err != nil {
		return err
	}
	endpoint := strings.TrimSpace(string(out))
	if !strings.HasPrefix(endpoint, "unix:///") && !strings.HasPrefix(endpoint, "npipe:///") {
		return errors.New("database fixtures require a local Docker engine")
	}
	return nil
}

func (d *Database) inspect(ctx context.Context) (containerInfo, error) {
	var info []containerInfo
	out, err := docker(ctx, "", "inspect", d.id)
	if err != nil {
		return containerInfo{}, err
	}
	if json.Unmarshal(out, &info) != nil || len(info) != 1 {
		return containerInfo{}, errors.New("invalid container ownership response")
	}
	c := info[0]
	if c.ID != d.id || c.Config.Labels["clinixera.test.run"] != d.runID {
		return containerInfo{}, errors.New("container ownership changed")
	}
	return c, nil
}

// Start provisions a new container only when the disposable flag is explicit.
// The test image must already exist locally; it is never pulled implicitly.
func Start(ctx context.Context) (_ *Database, result error) {
	if os.Getenv("SIMRS_TEST_DISPOSABLE") != "1" {
		return nil, errors.New("SIMRS_TEST_DISPOSABLE=1 is required")
	}
	if err := localEngine(ctx); err != nil {
		return nil, err
	}
	var random [16]byte
	if _, err := rand.Read(random[:]); err != nil {
		return nil, err
	}
	token := hex.EncodeToString(random[:])
	d := &Database{runID: "c01-" + token, name: "c01_" + token}
	password := token + token
	env, err := os.CreateTemp("", "clinixera-disposable-*.env")
	if err != nil {
		return nil, err
	}
	defer os.Remove(env.Name())
	if err = env.Chmod(0600); err != nil {
		env.Close()
		return nil, err
	}
	if _, err = fmt.Fprintf(env, "POSTGRES_PASSWORD=%s\nPOSTGRES_DB=%s\n", password, d.name); err != nil {
		env.Close()
		return nil, err
	}
	if err = env.Close(); err != nil {
		return nil, err
	}
	defer func() {
		if result != nil {
			cleanup, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			defer cancel()
			if err := d.Close(cleanup); err != nil {
				result = errors.Join(result, err)
			}
		}
	}()
	out, err := docker(ctx, "", "run", "-d", "--name", d.runID, "--pull=never", "--memory", "512m", "--cpus", "1", "--label", "clinixera.test.run="+d.runID, "--env-file", env.Name(), "--publish", "127.0.0.1::5432", "--tmpfs", "/var/lib/postgresql", image)
	if err != nil {
		return nil, err
	}
	d.id = strings.TrimSpace(string(out))
	c, err := d.inspect(ctx)
	if err != nil {
		return nil, err
	}
	ports := c.NetworkSettings.Ports["5432/tcp"]
	if len(ports) != 1 || ports[0].HostIP != "127.0.0.1" {
		return nil, errors.New("disposable database is not bound to loopback")
	}
	port, err := strconv.Atoi(ports[0].HostPort)
	if err != nil {
		return nil, err
	}
	d.endpoint = net.JoinHostPort("127.0.0.1", strconv.Itoa(port))
	if err = validate(evidence{c.ID, d.id, d.runID, c.Config.Labels["clinixera.test.run"], "127.0.0.1", c.State.Running, port, []string{d.endpoint}}); err != nil {
		return nil, err
	}
	// Credentials are not accepted from the caller or inherited PG environment.
	cfg, err := pgxpool.ParseConfig("host=127.0.0.1 user=postgres dbname=" + d.name + " sslmode=disable")
	if err != nil {
		return nil, errors.New("invalid disposable pool configuration")
	}
	cfg.ConnConfig.Password = password
	cfg.ConnConfig.Port = uint16(port)
	cfg.ConnConfig.ConnectTimeout = time.Second
	cfg.ConnConfig.Fallbacks = nil
	cfg.MaxConns = 2
	cfg.MinConns = 0
	d.pool, err = pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, errors.New("disposable pool initialization failed")
	}
	ready, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	tick := time.NewTicker(100 * time.Millisecond)
	defer tick.Stop()
	for {
		if err = d.pool.Ping(ready); err == nil {
			break
		}
		select {
		case <-ready.Done():
			return nil, errors.New("disposable PostgreSQL did not become ready")
		case <-tick.C:
		}
	}
	// Bootstrap is allowed only on the exact new container inspected above.
	if _, err = d.inspect(ctx); err != nil {
		return nil, err
	}
	sql := "CREATE TABLE public.clinixera_test_identity(run_id text NOT NULL); INSERT INTO public.clinixera_test_identity VALUES ('" + d.runID + "');"
	if _, err = docker(ctx, sql, "exec", "-i", d.id, "psql", "-v", "ON_ERROR_STOP=1", "-U", "postgres", "-d", d.name); err != nil {
		return nil, err
	}
	if err = d.Verify(ctx, []string{d.endpoint}); err != nil {
		return nil, err
	}
	return d, nil
}

// Verify rechecks engine ownership and the actual pool/database marker before writes.
func (d *Database) Verify(ctx context.Context, allowlist []string) error {
	if os.Getenv("SIMRS_TEST_DISPOSABLE") != "1" || d == nil || d.pool == nil {
		return errors.New("disposable database authorization missing")
	}
	if err := localEngine(ctx); err != nil {
		return err
	}
	c, err := d.inspect(ctx)
	if err != nil {
		return err
	}
	ports := c.NetworkSettings.Ports["5432/tcp"]
	if len(ports) != 1 {
		return errors.New("invalid disposable port binding")
	}
	port, err := strconv.Atoi(ports[0].HostPort)
	if err != nil {
		return err
	}
	if err = validate(evidence{c.ID, d.id, d.runID, c.Config.Labels["clinixera.test.run"], ports[0].HostIP, c.State.Running, port, allowlist}); err != nil {
		return err
	}
	cfg := d.pool.Config().ConnConfig
	if net.JoinHostPort(cfg.Host, strconv.Itoa(int(cfg.Port))) != d.endpoint || cfg.Database != d.name {
		return errors.New("pool target differs from owned container")
	}
	var name, marker string
	if err = d.pool.QueryRow(ctx, "SELECT current_database(),run_id FROM public.clinixera_test_identity").Scan(&name, &marker); err != nil || name != d.name || marker != d.runID {
		return errors.New("disposable database marker does not match")
	}
	return nil
}

// WithConn verifies ownership before lending a connection for tests that own their transaction lifecycle.
// Callbacks must not retain the connection or mutate the fixture identity.
func (d *Database) WithConn(ctx context.Context, action func(*pgx.Conn) error) error {
	if err := d.Verify(ctx, []string{d.endpoint}); err != nil {
		return err
	}
	conn, err := d.pool.Acquire(ctx)
	if err != nil {
		return errors.New("disposable connection unavailable")
	}
	defer conn.Release()
	return action(conn.Conn())
}

// WithTx verifies ownership before starting a rollback-protected write callback.
func (d *Database) WithTx(ctx context.Context, action func(pgx.Tx) error) error {
	if err := d.Verify(ctx, []string{d.endpoint}); err != nil {
		return err
	}
	tx, err := d.pool.Begin(ctx)
	if err != nil {
		return errors.New("disposable transaction could not start")
	}
	defer func() {
		cleanup, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		_ = tx.Rollback(cleanup)
	}()
	if err = action(tx); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// Close removes only the exact container whose identity and run label still match.
func (d *Database) Close(ctx context.Context) error {
	if d.pool != nil {
		d.pool.Close()
	}
	if err := localEngine(ctx); err != nil {
		return err
	}
	if d.id == "" {
		if d.runID == "" {
			return errors.New("cleanup ownership identity missing")
		}
		out, err := docker(ctx, "", "ps", "-aq", "--no-trunc", "--filter", "name=^/"+d.runID+"$", "--filter", "label=clinixera.test.run="+d.runID)
		if err != nil {
			return err
		}
		ids := strings.Fields(string(out))
		if len(ids) == 0 {
			return nil
		}
		if len(ids) != 1 {
			return errors.New("ambiguous cleanup ownership")
		}
		d.id = ids[0]
	}
	if _, err := d.inspect(ctx); err != nil {
		return err
	}
	_, err := docker(ctx, "", "rm", "-f", "-v", d.id)
	return err
}
