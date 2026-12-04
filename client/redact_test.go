package client

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type captureLogger struct {
	lines []string
}

func (l *captureLogger) Printf(format string, args ...interface{}) {
	l.lines = append(l.lines, fmt.Sprintf(format, args...))
}

func TestRedactJSONBody(t *testing.T) {
	testcases := []struct {
		name     string
		body     string
		expected string
	}{
		{
			name:     "plain-string",
			body:     `"hunter2"`,
			expected: `"` + redacted + `"`,
		},
		{
			name:     "nested-and-arrays",
			body:     `{"name":"rsc","volume_passphrases":["a","b"],"remote":{"secret_key":"s","access_key":"ak"}}`,
			expected: `{"name":"rsc","remote":{"access_key":"ak","secret_key":"` + redacted + `"},"volume_passphrases":["` + redacted + `","` + redacted + `"]}`,
		},
		{
			name:     "props",
			body:     `{"override_props":{"DrbdOptions/Net/shared-secret":"x","DrbdOptions/Net/protocol":"C"}}`,
			expected: `{"override_props":{"DrbdOptions/Net/protocol":"C","DrbdOptions/Net/shared-secret":"` + redacted + `"}}`,
		},
		{
			name:     "large-numbers-kept",
			body:     `{"size_kib":18446744073709551615,"passphrase":"p"}`,
			expected: `{"passphrase":"` + redacted + `","size_kib":18446744073709551615}`,
		},
		{
			name:     "not-json",
			body:     `password=hunter2`,
			expected: `password=hunter2`,
		},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.expected, string(redactJSONBody([]byte(tc.body))))
		})
	}
}

func TestCurlLogIsRedacted(t *testing.T) {
	var received string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		received = string(b)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	u, err := url.Parse(srv.URL)
	require.NoError(t, err)

	logger := &captureLogger{}
	c, err := NewClient(BaseURL(u), Log(logger), BearerToken("tok3n"))
	require.NoError(t, err)

	err = c.Encryption.Create(context.Background(), Passphrase{NewPassphrase: "hunter2"})
	require.NoError(t, err)

	assert.Equal(t, `{"new_passphrase":"hunter2"}`, received)
	require.Len(t, logger.lines, 1)
	assert.NotContains(t, logger.lines[0], "hunter2")
	assert.NotContains(t, logger.lines[0], "tok3n")
	assert.Contains(t, logger.lines[0], redacted)
}
