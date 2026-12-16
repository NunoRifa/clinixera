package disposable

import (
	"context"
	"testing"
)

func TestStartRejectsWithoutAuthorization(t *testing.T) {
	t.Setenv("SIMRS_TEST_DISPOSABLE", "")
	if _, err := Start(context.Background()); err == nil {
		t.Fatal("missing flag accepted")
	}
}
func TestRejectsDockerEnvironmentOverrides(t *testing.T) {
	t.Setenv("DOCKER_HOST", "tcp://192.0.2.1:2375")
	if err := localEngine(context.Background()); err == nil {
		t.Fatal("remote engine override accepted")
	}
}

func TestDisposableGuard(t *testing.T) {
	valid := evidence{id: "container-id", expectedID: "container-id", runID: "c01-0123456789abcdef0123456789abcdef", label: "c01-0123456789abcdef0123456789abcdef", running: true, host: "127.0.0.1", port: 54321, allowed: []string{"127.0.0.1:54321"}}
	if err := validate(valid); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"id", "label", "stopped", "remote", "port", "allowlist", "run"} {
		t.Run(name, func(t *testing.T) {
			v := valid
			switch name {
			case "id":
				v.id = "different"
			case "label":
				v.label = "other"
			case "stopped":
				v.running = false
			case "remote":
				v.host = "192.0.2.1"
			case "port":
				v.port = 0
			case "allowlist":
				v.allowed = nil
			case "run":
				v.runID = ""
			}
			if validate(v) == nil {
				t.Fatal("unsafe target accepted")
			}
		})
	}
}
