package client

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strings"
)

// sensitiveKeyParts are matched case-insensitively against JSON object keys. This includes property maps, so
// that e.g. "DrbdOptions/Net/shared-secret" is also redacted.
var sensitiveKeyParts = []string{"passphrase", "password", "secret"}

var sensitiveHeaders = []string{"Authorization", "Cookie", "Proxy-Authorization"}

func isSensitiveKey(key string) bool {
	key = strings.ToLower(key)
	for _, part := range sensitiveKeyParts {
		if strings.Contains(key, part) {
			return true
		}
	}
	return false
}

const redacted = "<redacted>"

func redactAll(v any) any {
	switch t := v.(type) {
	case string:
		return redacted
	case []any:
		for i := range t {
			t[i] = redactAll(t[i])
		}
		return t
	case map[string]any:
		for k := range t {
			t[k] = redactAll(t[k])
		}
		return t
	default:
		return v
	}
}

func redactSensitiveKeys(v any) any {
	switch t := v.(type) {
	case []any:
		for i := range t {
			t[i] = redactSensitiveKeys(t[i])
		}
		return t
	case map[string]any:
		for k := range t {
			if isSensitiveKey(k) {
				t[k] = redactAll(t[k])
			} else {
				t[k] = redactSensitiveKeys(t[k])
			}
		}
		return t
	default:
		return v
	}
}

// redactJSONBody returns body with all sensitive values replaced. A top-level JSON string, as used when
// entering the encryption passphrase, is always redacted. Bodies that are not JSON are returned unchanged.
func redactJSONBody(body []byte) []byte {
	var parsed any
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.UseNumber()
	if err := decoder.Decode(&parsed); err != nil {
		return body
	}

	if _, ok := parsed.(string); ok {
		parsed = redacted
	} else {
		parsed = redactSensitiveKeys(parsed)
	}

	var out bytes.Buffer
	encoder := json.NewEncoder(&out)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(parsed); err != nil {
		return body
	}
	return bytes.TrimSuffix(out.Bytes(), []byte("\n"))
}

// redactedRequest returns a copy of req that is safe to log. The original request, including its body, is
// left untouched.
func redactedRequest(req *http.Request) (*http.Request, error) {
	logReq := req.Clone(req.Context())

	for _, h := range sensitiveHeaders {
		if logReq.Header.Get(h) != "" {
			logReq.Header.Set(h, redacted)
		}
	}

	if req.Body == nil || req.Body == http.NoBody {
		return logReq, nil
	}

	var body []byte
	if req.GetBody != nil {
		rc, err := req.GetBody()
		if err != nil {
			return nil, err
		}
		defer rc.Close() //nolint:errcheck
		body, err = io.ReadAll(rc)
		if err != nil {
			return nil, err
		}
	} else {
		var err error
		body, err = io.ReadAll(req.Body)
		if err != nil {
			return nil, err
		}
		req.Body = io.NopCloser(bytes.NewReader(body))
	}

	logReq.Body = io.NopCloser(bytes.NewReader(redactJSONBody(body)))
	logReq.GetBody = nil
	return logReq, nil
}
