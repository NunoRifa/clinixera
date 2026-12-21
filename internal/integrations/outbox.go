package integrations

import (
	"clinixera/internal/platform/command"
	"context"
	"errors"
	"github.com/jackc/pgx/v5"
)

type Event struct{ ID, Kind, ResourceID string }

var ErrInvalidEvent = errors.New("invalid outbox event")
var ErrOutboxUnavailable = errors.New("outbox unavailable")

func AppendOutbox(ctx context.Context, tx pgx.Tx, scope command.Scope, key string, event Event) error {
	if tx == nil || !command.ValidScope(scope) || !command.ValidKey(key) || !command.ValidReference(event.ID) || !command.ValidReference(event.ResourceID) || !command.ValidKind(event.Kind) {
		return ErrInvalidEvent
	}
	_, err := tx.Exec(ctx, `INSERT INTO commands.outbox(id,facility_id,actor_id,command,request_key,kind,resource_id) VALUES($1::uuid,$2::uuid,$3::uuid,$4,$5,$6,$7::uuid)`, event.ID, scope.FacilityID, scope.ActorID, scope.Command, key, event.Kind, event.ResourceID)
	if err != nil {
		return ErrOutboxUnavailable
	}
	return nil
}
