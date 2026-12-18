package access

import (
	"clinixera/internal/audit"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"time"
)

// Resolvers are trusted server-side dependencies. They must not treat request identity fields as authentication.
type ReadDependencies struct {
	Resolve  func(context.Context) (Principal, error)
	Resource func(*http.Request) (Resource, error)
	Record   func(context.Context, audit.Entry) error
}

func correlationID() (string, error) {
	var b [16]byte
	if _, e := rand.Read(b[:]); e != nil {
		return "", e
	}
	b[6] = (b[6] & 15) | 64
	b[8] = (b[8] & 63) | 128
	s := hex.EncodeToString(b[:])
	return s[:8] + "-" + s[8:12] + "-" + s[12:16] + "-" + s[16:20] + "-" + s[20:], nil
}
func problem(w http.ResponseWriter, status int, code, cid string) {
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(struct {
		Status        int    `json:"status"`
		Code          string `json:"code"`
		CorrelationID string `json:"correlationId"`
	}{status, code, cid})
}

// SensitiveRead does not install an identity bypass or create application routes.
// The trusted audit recorder must confirm its commit before the handler is invoked.
func SensitiveRead(d ReadDependencies, action string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		cid, err := correlationID()
		if err != nil {
			problem(w, 503, "dependency_unavailable", "")
			return
		}
		if r.Method != "GET" {
			w.Header().Set("Allow", "GET")
			problem(w, 405, "method_not_allowed", cid)
			return
		}
		if !audit.ReadAction(action) {
			problem(w, 503, "invalid_read_configuration", cid)
			return
		}
		if d.Resolve == nil {
			problem(w, 401, "unauthenticated", cid)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		p, err := d.Resolve(ctx)
		if err != nil {
			problem(w, 503, "session_unavailable", cid)
			return
		}
		if !validID(p.ActorID) || !validID(p.FacilityID) {
			problem(w, 401, "unauthenticated", cid)
			return
		}
		if d.Resource == nil || d.Record == nil || next == nil {
			problem(w, 503, "dependency_unavailable", cid)
			return
		}
		resource, err := d.Resource(r.WithContext(ctx))
		if err != nil {
			problem(w, 503, "resource_unavailable", cid)
			return
		}
		if status := Authorize(p, action, resource); status != 0 {
			code := "forbidden"
			if status == 404 {
				code = "not_found"
			}
			problem(w, status, code, cid)
			return
		}
		entry := audit.Entry{ActorID: p.ActorID, FacilityID: p.FacilityID, UnitID: resource.UnitID, ResourceID: resource.ID, CorrelationID: cid, Action: action}
		if err = d.Record(ctx, entry); err != nil {
			problem(w, 503, "read_audit_unavailable", cid)
			return
		}
		if ctx.Err() != nil {
			problem(w, 503, "dependency_unavailable", cid)
			return
		}
		next.ServeHTTP(w, r)
	})
}
