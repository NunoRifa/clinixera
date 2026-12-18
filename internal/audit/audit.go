package audit

import (
	"context"
	"errors"
	"regexp"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Entry deliberately excludes payloads, raw filters, tokens and free-form text.
type Entry struct{ ActorID, FacilityID, UnitID, ResourceID, CorrelationID, Action string }

var idPattern = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

func validID(s string) bool {
	return idPattern.MatchString(s) && s != "00000000-0000-0000-0000-000000000000"
}
func (e Entry) validate() error {
	for _, id := range []string{e.ActorID, e.FacilityID, e.ResourceID, e.CorrelationID} {
		if !validID(id) {
			return errors.New("invalid audit reference")
		}
	}
	if e.UnitID != "" && !validID(e.UnitID) {
		return errors.New("invalid audit unit")
	}
	if !slices.Contains([]string{"patients.read", "patients.search", "clinical.notes.read", "medication.dispense.approve", "reports.export", "auth.login", "auth.logout", "session.read"}, e.Action) {
		return errors.New("invalid audit action")
	}
	return nil
}

// Append participates in the caller's business transaction and never commits it.
func Append(ctx context.Context, tx pgx.Tx, e Entry) error {
	if err := e.validate(); err != nil {
		return err
	}
	if tx == nil {
		return errors.New("audit transaction unavailable")
	}
	var unit any
	if e.UnitID != "" {
		unit = e.UnitID
	}
	_, err := tx.Exec(ctx, `INSERT INTO audit.events(actor_id,facility_id,unit_id,resource_id,correlation_id,action) VALUES($1::uuid,$2::uuid,$3::uuid,$4::uuid,$5::uuid,$6)`, e.ActorID, e.FacilityID, unit, e.ResourceID, e.CorrelationID, e.Action)
	if err != nil {
		return errors.New("audit persistence failed")
	}
	return nil
}

// RecordRead commits its own durable transaction before a caller releases data.
// It must be called only for authorized reads, never from inside a mutation transaction.
func RecordRead(ctx context.Context, pool *pgxpool.Pool, e Entry) error {
	if pool == nil {
		return errors.New("read audit unavailable")
	}
	return recordRead(ctx, pool.Begin, e)
}

// ReadAction is an explicit allowlist; mutation actions may use Append but not read entry points.
func ReadAction(action string) bool {
	return slices.Contains([]string{"patients.read", "patients.search", "clinical.notes.read", "reports.export", "session.read"}, action)
}

func recordRead(ctx context.Context, begin func(context.Context) (pgx.Tx, error), e Entry) error {
	if !ReadAction(e.Action) {
		return errors.New("action is not a sensitive read")
	}
	if err := e.validate(); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	tx, err := begin(ctx)
	if err != nil {
		return errors.New("read audit unavailable")
	}
	defer func() {
		cleanup, stop := context.WithTimeout(context.Background(), time.Second)
		defer stop()
		_ = tx.Rollback(cleanup)
	}()
	if _, err = tx.Exec(ctx, "SET LOCAL synchronous_commit = on"); err != nil {
		return errors.New("read audit unavailable")
	}
	if err = Append(ctx, tx, e); err != nil {
		return err
	}
	if err = tx.Commit(ctx); err != nil {
		return errors.New("read audit commit not confirmed")
	}
	return nil
}
