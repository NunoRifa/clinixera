package access

type Grant struct {
	Permission string `json:"permission"`
	UnitID     string `json:"unitId"`
	PatientID  string `json:"patientId"`
}

type Principal struct {
	ActorID, FacilityID string
	Grants              []Grant
}

type Resource struct{ FacilityID, UnitID, PatientID, ID string }

func validID(s string) bool {
	if len(s) != 36 || s == "00000000-0000-0000-0000-000000000000" {
		return false
	}
	for i, c := range s {
		if i == 8 || i == 13 || i == 18 || i == 23 {
			if c != '-' {
				return false
			}
		} else if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f') {
			return false
		}
	}
	return true
}

// Authorize returns zero only for an explicit permission and matching server scope.
// Principal and Resource must come from trusted session/resource resolvers, never request DTOs.
func Authorize(p Principal, permission string, r Resource) int {
	if !validID(p.ActorID) || !validID(p.FacilityID) {
		return 401
	}
	if !validID(r.FacilityID) || !validID(r.ID) || p.FacilityID != r.FacilityID {
		return 404
	}
	if !validID(r.UnitID) || !validID(r.PatientID) {
		return 404
	}
	hasPermission := false
	for _, grant := range p.Grants {
		if permission != "" && grant.Permission == permission {
			hasPermission = true
			if grant.UnitID == r.UnitID && grant.PatientID == r.PatientID {
				return 0
			}
		}
	}
	if !hasPermission {
		return 403
	}
	return 404
}
