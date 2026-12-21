package command

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"path"
	"regexp"
	"strings"
	"unicode/utf8"
)

var ErrPreconditionRequired = errors.New("precondition required")
var ErrPreconditionFailed = errors.New("precondition failed")
var routePattern = regexp.MustCompile(`^/[A-Za-z0-9_/-]+$`)

type Request struct{ fingerprint, originIfMatch string }

func NewRequest(method, route, version string, body []byte, ifMatch string) (Request, error) {
	if method != "POST" && method != "PUT" && method != "PATCH" && method != "DELETE" {
		return Request{}, ErrInvalid
	}
	if len(route) > 2048 || !routePattern.MatchString(route) || path.Clean(route) != route || strings.Contains(route, "//") || !keyIDPattern.MatchString(version) || len(ifMatch) > 256 || strings.ContainsAny(ifMatch, "\r\n") || len(body) > 65536 || !utf8.Valid(body) || !json.Valid(body) || !validSurrogates(body) {
		return Request{}, ErrInvalid
	}
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.UseNumber()
	value, err := jsonValue(decoder, 0)
	if err != nil {
		return Request{}, ErrInvalid
	}
	if _, ok := value.(map[string]any); !ok {
		return Request{}, ErrInvalid
	}
	if _, err = decoder.Token(); err != io.EOF {
		return Request{}, ErrInvalid
	}
	canonical, err := json.Marshal(value)
	if err != nil {
		return Request{}, ErrInvalid
	}
	framed, _ := json.Marshal([]string{method, route, version, string(canonical)})
	sum := sha256.Sum256(framed)
	return Request{fingerprint: hex.EncodeToString(sum[:]), originIfMatch: ifMatch}, nil
}
func jsonValue(d *json.Decoder, depth int) (any, error) {
	if depth > 32 {
		return nil, ErrInvalid
	}
	token, err := d.Token()
	if err != nil {
		return nil, err
	}
	delim, ok := token.(json.Delim)
	if !ok {
		return token, nil
	}
	switch delim {
	case '{':
		object := map[string]any{}
		for d.More() {
			key, err := d.Token()
			if err != nil {
				return nil, err
			}
			name, ok := key.(string)
			if !ok {
				return nil, ErrInvalid
			}
			if _, duplicate := object[name]; duplicate {
				return nil, ErrInvalid
			}
			value, err := jsonValue(d, depth+1)
			if err != nil {
				return nil, err
			}
			object[name] = value
		}
		end, err := d.Token()
		if err != nil || end != json.Delim('}') {
			return nil, ErrInvalid
		}
		return object, nil
	case '[':
		array := []any{}
		for d.More() {
			value, err := jsonValue(d, depth+1)
			if err != nil {
				return nil, err
			}
			array = append(array, value)
		}
		end, err := d.Token()
		if err != nil || end != json.Delim(']') {
			return nil, ErrInvalid
		}
		return array, nil
	default:
		return nil, ErrInvalid
	}
}

// encoding/json replaces unpaired surrogate escapes; reject them before decoding to avoid aliasing inputs.
func validSurrogates(body []byte) bool {
	for i := 0; i < len(body); i++ {
		if body[i] != '\\' {
			continue
		}
		i++
		if i >= len(body) {
			return false
		}
		if body[i] != 'u' {
			continue
		}
		if i+4 >= len(body) {
			return false
		}
		raw, err := hex.DecodeString(string(body[i+1 : i+5]))
		if err != nil {
			return false
		}
		unit := binary.BigEndian.Uint16(raw)
		i += 4
		if unit >= 0xdc00 && unit <= 0xdfff {
			return false
		}
		if unit >= 0xd800 && unit <= 0xdbff {
			if i+6 >= len(body) || body[i+1] != '\\' || body[i+2] != 'u' {
				return false
			}
			raw, err = hex.DecodeString(string(body[i+3 : i+7]))
			if err != nil {
				return false
			}
			low := binary.BigEndian.Uint16(raw)
			if low < 0xdc00 || low > 0xdfff {
				return false
			}
			i += 6
		}
	}
	return true
}
func ETag(version int64) (string, error) {
	if version <= 0 {
		return "", ErrInvalid
	}
	var raw [8]byte
	binary.BigEndian.PutUint64(raw[:], uint64(version))
	return `"` + base64.RawURLEncoding.EncodeToString(raw[:]) + `"`, nil
}
func (r Request) CheckVersion(current int64) error {
	tag, err := ETag(current)
	if err != nil {
		return err
	}
	if r.originIfMatch == "" {
		return ErrPreconditionRequired
	}
	if r.originIfMatch != tag {
		return ErrPreconditionFailed
	}
	return nil
}
