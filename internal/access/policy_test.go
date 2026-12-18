package access

import "testing"

const actorID = "10000000-0000-4000-8000-000000000001"
const facilityID = "20000000-0000-4000-8000-000000000001"
const unitID = "30000000-0000-4000-8000-000000000001"
const patientID = "40000000-0000-4000-8000-000000000001"

func fixture() (Principal, Resource) {
	return Principal{ActorID: actorID, FacilityID: facilityID, Grants: []Grant{{"patients.read", unitID, patientID}}}, Resource{FacilityID: facilityID, UnitID: unitID, PatientID: patientID, ID: patientID}
}
func TestGrantTuplesCannotBeCombined(t *testing.T) {
	p, r := fixture()
	u2 := "30000000-0000-4000-8000-000000000002"
	p2 := "40000000-0000-4000-8000-000000000002"
	p.Grants = []Grant{{"patients.read", unitID, patientID}, {"reports.export", u2, p2}}
	r.UnitID = u2
	r.PatientID = p2
	if Authorize(p, "patients.read", r) == 0 {
		t.Fatal("invented permission/scope tuple")
	}
	p.Grants = []Grant{{"patients.read", unitID, patientID}, {"patients.read", u2, p2}}
	r.UnitID = unitID
	if Authorize(p, "patients.read", r) == 0 {
		t.Fatal("invented unit/patient tuple")
	}
	r.PatientID = patientID
	if Authorize(p, "patients.read", r) != 0 {
		t.Fatal("exact granted tuple denied")
	}
}

func TestAnonymous401(t *testing.T) {
	_, r := fixture()
	if got := Authorize(Principal{}, "patients.read", r); got != 401 {
		t.Fatal(got)
	}
}
func TestCrossFacilityHidden(t *testing.T) {
	p, r := fixture()
	r.FacilityID = "20000000-0000-4000-8000-000000000002"
	if got := Authorize(p, "patients.read", r); got != 404 {
		t.Fatal(got)
	}
}
func TestMissingPermission403(t *testing.T) {
	p, r := fixture()
	p.Grants = nil
	if got := Authorize(p, "patients.read", r); got != 403 {
		t.Fatal(got)
	}
}
func TestPatientAndUnitScope(t *testing.T) {
	p, r := fixture()
	if got := Authorize(p, "patients.read", r); got != 0 {
		t.Fatal(got)
	}
	p.Grants[0].PatientID = ""
	if got := Authorize(p, "patients.read", r); got != 404 {
		t.Fatal(got)
	}
	p, r = fixture()
	p.Grants[0].UnitID = ""
	if got := Authorize(p, "patients.read", r); got != 404 {
		t.Fatal(got)
	}
}
func TestMissingResourceScopeDenied(t *testing.T) {
	p, r := fixture()
	p.Grants[0].UnitID = ""
	p.Grants[0].PatientID = ""
	r.UnitID = ""
	r.PatientID = ""
	if got := Authorize(p, "patients.read", r); got != 404 {
		t.Fatalf("missing resource scope allowed: %d", got)
	}
	p, r = fixture()
	r.UnitID = ""
	if got := Authorize(p, "patients.read", r); got != 404 {
		t.Fatalf("missing unit allowed: %d", got)
	}
	p, r = fixture()
	r.PatientID = ""
	if got := Authorize(p, "patients.read", r); got != 404 {
		t.Fatalf("missing patient allowed: %d", got)
	}
}

func TestAdminHasNoImplicitGrant(t *testing.T) {
	p, r := fixture()
	p.Grants = []Grant{{"admin", unitID, patientID}, {"masterdata.manage", unitID, patientID}}
	if got := Authorize(p, "patients.read", r); got != 403 {
		t.Fatal(got)
	}
}
