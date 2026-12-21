package command

import (
	"errors"
	"strings"
	"testing"
)

func TestRequestCanonicalIdentity(t *testing.T) {
	a, e := NewRequest("POST", "/api/v1/synthetic/1", "v1", []byte(`{"b":2,"a":"x"}`), `"old"`)
	if e != nil {
		t.Fatal(e)
	}
	b, e := NewRequest("POST", "/api/v1/synthetic/1", "v1", []byte(" { \"a\": \"\\u0078\", \"b\":2 } "), `"new"`)
	if e != nil {
		t.Fatal(e)
	}
	if a.fingerprint == "" || a.fingerprint != b.fingerprint {
		t.Fatal("equivalent JSON/IfMatch excluded identity mismatch")
	}
	for _, tc := range []struct{ method, path, version, body string }{{"PATCH", "/api/v1/synthetic/1", "v1", `{"a":"x","b":2}`}, {"POST", "/api/v1/synthetic/2", "v1", `{"a":"x","b":2}`}, {"POST", "/api/v1/synthetic/1", "v2", `{"a":"x","b":2}`}, {"POST", "/api/v1/synthetic/1", "v1", `{"a":"x","b":2.0}`}} {
		other, e := NewRequest(tc.method, tc.path, tc.version, []byte(tc.body), "")
		if e != nil || other.fingerprint == a.fingerprint {
			t.Fatal("different request identity not bound", e)
		}
	}
}
func TestRequestRejectsAmbiguity(t *testing.T) {
	for _, body := range []string{`{"a":1,"a":2}`, `{"a":1,"\u0061":2}`, `{"x":"\ud800"}`, `{"x":"\udc00"}`, `{} {}`, `[]`, `null`, strings.Repeat(`{"x":`, 34) + `{}` + strings.Repeat(`}`, 34), string([]byte{'{', '"', 'x', '"', ':', '"', 0xff, '"', '}'})} {
		if _, e := NewRequest("POST", "/api/v1/x", "v1", []byte(body), ""); !errors.Is(e, ErrInvalid) {
			t.Fatal("ambiguous JSON accepted", body)
		}
	}
	for _, path := range []string{"/x/../y", "/x//y", "/x/", "/x?foo=1", "/x%2fy", "https://invalid/x", "/x\\y"} {
		if _, e := NewRequest("POST", path, "v1", []byte(`{}`), ""); !errors.Is(e, ErrInvalid) {
			t.Fatal("non-normalized route accepted", path)
		}
	}
}
func TestRequestPreservesExactValues(t *testing.T) {
	for _, body := range []string{`{"unicode":"\ud83d\ude00"}`, `{"literal":"\\ud800"}`, `{"large":9007199254740993123456789,"exact":"0001.2300"}`, `{"array":[null,false,true,1e1000]}`} {
		if _, err := NewRequest("POST", "/api/v1/x", "v1", []byte(body), ""); err != nil {
			t.Fatal("valid exact JSON rejected", body, err)
		}
	}
}

func TestVersionPreconditions(t *testing.T) {
	tag, e := ETag(1)
	if e != nil || tag != `"AAAAAAAAAAE"` {
		t.Fatal("version encoding", tag, e)
	}
	for _, tc := range []struct {
		header  string
		version int64
		want    error
	}{{"", 1, ErrPreconditionRequired}, {tag, 1, nil}, {tag, 2, ErrPreconditionFailed}, {`W/` + tag, 1, ErrPreconditionFailed}, {"*", 1, ErrPreconditionFailed}, {tag + "," + tag, 1, ErrPreconditionFailed}, {`"bad"`, 1, ErrPreconditionFailed}} {
		r, e := NewRequest("PATCH", "/api/v1/x", "v1", []byte(`{}`), tc.header)
		if e != nil {
			t.Fatal(e)
		}
		if e = r.CheckVersion(tc.version); !errors.Is(e, tc.want) {
			t.Fatalf("header%q got%v want%v", tc.header, e, tc.want)
		}
	}
	if _, e = ETag(0); !errors.Is(e, ErrInvalid) {
		t.Fatal("invalid version accepted")
	}
}
