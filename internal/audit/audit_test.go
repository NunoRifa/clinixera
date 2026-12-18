package audit

import (
	"context"
	"github.com/jackc/pgx/v5"
	"testing"
)

func testEntry() Entry {
	return Entry{ActorID: "10000000-0000-4000-8000-000000000001", FacilityID: "20000000-0000-4000-8000-000000000001", UnitID: "30000000-0000-4000-8000-000000000001", ResourceID: "40000000-0000-4000-8000-000000000001", CorrelationID: "50000000-0000-4000-8000-000000000001", Action: "patients.read"}
}
func TestReadAuditRejectsMutationBeforeBegin(t *testing.T) {
	e := testEntry()
	e.Action = "medication.dispense.approve"
	called := false
	err := recordRead(context.Background(), func(context.Context) (pgx.Tx, error) { called = true; return nil, nil }, e)
	if err == nil || called {
		t.Fatal("mutation entered read transaction")
	}
}

func TestAuditRejectsInvalidEntry(t *testing.T) {
	valid := testEntry()
	if err := valid.validate(); err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{"actor", "facility", "resource", "action", "correlation", "unit"} {
		t.Run(field, func(t *testing.T) {
			e := valid
			switch field {
			case "actor":
				e.ActorID = ""
			case "facility":
				e.FacilityID = "patient name"
			case "resource":
				e.ResourceID = "token=secret"
			case "action":
				e.Action = "arbitrary patient payload"
			case "correlation":
				e.CorrelationID = ""
			case "unit":
				e.UnitID = "not-an-id"
			}
			if e.validate() == nil {
				t.Fatal("invalid audit event accepted")
			}
		})
	}
}
