package access

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"
	"unicode/utf8"
)

type apiSchema struct {
	Ref        string               `json:"$ref"`
	Type       string               `json:"type"`
	Required   []string             `json:"required"`
	Properties map[string]apiSchema `json:"properties"`
	Additional *bool                `json:"additionalProperties"`
	Items      *apiSchema           `json:"items"`
	Pattern    string               `json:"pattern"`
	MinLength  int                  `json:"minLength"`
	MaxLength  int                  `json:"maxLength"`
	Not        *struct {
		Const string `json:"const"`
	} `json:"not"`
}
type apiResponse struct {
	Ref     string `json:"$ref"`
	Content map[string]struct {
		Schema apiSchema `json:"schema"`
	} `json:"content"`
}
type apiContract struct {
	OpenAPI string `json:"openapi"`
	Paths   map[string]map[string]struct {
		Responses map[string]apiResponse `json:"responses"`
	} `json:"paths"`
	Components struct {
		Schemas   map[string]apiSchema   `json:"schemas"`
		Responses map[string]apiResponse `json:"responses"`
	} `json:"components"`
}

func readAPI(t *testing.T) apiContract {
	t.Helper()
	raw, e := os.ReadFile("../../contracts/openapi.yaml")
	if e != nil {
		t.Fatal(e)
	}
	var c apiContract
	if e = json.Unmarshal(raw, &c); e != nil {
		t.Fatal(e)
	}
	return c
}

// Only the schema vocabulary used by this contract; not a general OpenAPI validator.
func (c apiContract) validate(s apiSchema, v any) error {
	if s.Ref != "" {
		name := strings.TrimPrefix(s.Ref, "#/components/schemas/")
		r, ok := c.Components.Schemas[name]
		if !ok {
			return fmt.Errorf("unknown schema")
		}
		return c.validate(r, v)
	}
	switch s.Type {
	case "object":
		o, ok := v.(map[string]any)
		if !ok {
			return fmt.Errorf("object required")
		}
		for _, k := range s.Required {
			if _, ok := o[k]; !ok {
				return fmt.Errorf("missing field %s", k)
			}
		}
		for k, x := range o {
			p, ok := s.Properties[k]
			if !ok {
				if s.Additional != nil && !*s.Additional {
					return fmt.Errorf("extra field %s", k)
				}
				continue
			}
			if e := c.validate(p, x); e != nil {
				return e
			}
		}
	case "array":
		a, ok := v.([]any)
		if !ok || s.Items == nil {
			return fmt.Errorf("array required")
		}
		for _, x := range a {
			if e := c.validate(*s.Items, x); e != nil {
				return e
			}
		}
	case "string":
		x, ok := v.(string)
		if !ok {
			return fmt.Errorf("string required")
		}
		if utf8.RuneCountInString(x) < s.MinLength || s.MaxLength > 0 && utf8.RuneCountInString(x) > s.MaxLength {
			return fmt.Errorf("string length")
		}
		if s.Not != nil && x == s.Not.Const {
			return fmt.Errorf("excluded string")
		}
		if s.Pattern != "" && !regexp.MustCompile(s.Pattern).MatchString(x) {
			return fmt.Errorf("string pattern")
		}
	case "integer":
		if x, ok := v.(float64); !ok || x != float64(int(x)) {
			return fmt.Errorf("integer required")
		}
	default:
		return fmt.Errorf("unsupported schema type %s", s.Type)
	}
	return nil
}
func assertAPIResponse(t *testing.T, method, path string, w *httptest.ResponseRecorder) {
	t.Helper()
	c := readAPI(t)
	r, ok := c.Paths[path][method].Responses[fmt.Sprint(w.Code)]
	if !ok {
		t.Fatalf("response absent in contract: %s %s %d", method, path, w.Code)
	}
	if r.Ref != "" {
		var ok bool
		r, ok = c.Components.Responses[strings.TrimPrefix(r.Ref, "#/components/responses/")]
		if !ok {
			t.Fatal("unknown response reference")
		}
	}
	if w.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("session cache policy")
	}
	if e := requiredBody(r, w.Body.Bytes()); e != nil {
		t.Fatal(e)
	}
	if w.Body.Len() == 0 {
		return
	}
	media := strings.Split(w.Header().Get("Content-Type"), ";")[0]
	schema, ok := r.Content[media]
	if !ok {
		t.Fatalf("undocumented content type %s", media)
	}
	var v any
	if e := json.Unmarshal(w.Body.Bytes(), &v); e != nil {
		t.Fatal(e)
	}
	if e := c.validate(schema.Schema, v); e != nil {
		t.Fatal(e)
	}
}
func requiredBody(r apiResponse, body []byte) error {
	if len(r.Content) > 0 && len(body) == 0 {
		return fmt.Errorf("documented response body missing")
	}
	return nil
}
func TestContractRequiresSessionBody(t *testing.T) {
	c := readAPI(t)
	r := c.Paths["/api/v1/session"]["get"].Responses["200"]
	if requiredBody(r, nil) == nil {
		t.Fatal("empty session200 accepted")
	}
	if e := requiredBody(apiResponse{}, nil); e != nil {
		t.Fatal("bodyless204 rejected")
	}
}

func TestContractUnicodePermission(t *testing.T) {
	c := readAPI(t)
	grant := map[string]any{"permission": strings.Repeat("é", 128), "unitId": unitID, "patientId": patientID}
	if e := c.validate(apiSchema{Ref: "#/components/schemas/Grant"}, grant); e != nil {
		t.Fatal(e)
	}
	grant["permission"] = strings.Repeat("é", 129)
	if c.validate(apiSchema{Ref: "#/components/schemas/Grant"}, grant) == nil {
		t.Fatal("excess permission accepted")
	}
}

func TestSessionOpenAPIContract(t *testing.T) {
	c := readAPI(t)
	for _, path := range []string{"/auth/login", "/auth/callback", "/api/v1/session", "/auth/logout"} {
		if len(c.Paths[path]) == 0 {
			t.Fatalf("contract missing %s", path)
		}
	}
	b := &BFF{}
	for _, tc := range []struct{ method, path string }{{"GET", "/api/v1/session"}, {"POST", "/auth/logout"}, {"GET", "/auth/callback"}} {
		w := httptest.NewRecorder()
		b.Handler().ServeHTTP(w, httptest.NewRequest(tc.method, tc.path, nil))
		assertAPIResponse(t, strings.ToLower(tc.method), tc.path, w)
	}
	session := map[string]any{"actorId": actorID, "facilityId": facilityID, "grants": []any{}, "csrfToken": strings.Repeat("A", 43)}
	if e := c.validate(apiSchema{Ref: "#/components/schemas/Session"}, session); e != nil {
		t.Fatal(e)
	}
	session["accessToken"] = "synthetic-not-allowed"
	if c.validate(apiSchema{Ref: "#/components/schemas/Session"}, session) == nil {
		t.Fatal("contract permits provider tokens")
	}
}
