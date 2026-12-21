package integrations

import (
	"context"
	"errors"
	"testing"

	"clinixera/internal/platform/command"
)

func TestOutboxRequiresTransaction(t *testing.T) {
	scope := command.Scope{FacilityID: "10000000-0000-4000-8000-000000000001", ActorID: "20000000-0000-4000-8000-000000000001", Command: "synthetic.update"}
	event := Event{ID: "30000000-0000-4000-8000-000000000001", Kind: "synthetic.changed", ResourceID: "40000000-0000-4000-8000-000000000001"}
	if err := AppendOutbox(context.Background(), nil, scope, "key", event); !errors.Is(err, ErrInvalidEvent) {
		t.Fatal("outbox accepted missing transaction", err)
	}
}
