package client

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/avrea-com/cli/config"
)

// A write's success status reaches the caller with its record, and a refusal
// is the same HTTPError the other requests return.
func TestDataRecordStatusReturnsTheSuccessStatus(t *testing.T) {
	for _, tt := range []struct {
		status int
		body   string
		header http.Header
	}{
		{201, `{"data":{"user_id":"usr-1"}}`, nil},
		{200, `{"data":{"user_id":"usr-1"}}`, nil},
		{403, `{"detail":"Recent authentication required"}`, http.Header{"X-Reauthentication-Required": {"true"}}},
	} {
		var authorization string
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authorization = r.Header.Get("Authorization")
			for key, values := range tt.header {
				w.Header()[key] = values
			}
			w.WriteHeader(tt.status)
			_, _ = fmt.Fprint(w, tt.body)
		}))
		api := New(config.Config{Host: server.URL, Token: "secret"}, server.Client(), "avr-test")
		record, status, err := api.DataRecordStatus(t.Context(), http.MethodPut, "/orgs/org-1/things/1", map[string]any{"reason": nil})
		server.Close()
		if authorization != "Bearer secret" {
			t.Fatal(tt.status, authorization)
		}
		if tt.status >= 300 {
			var he *HTTPError
			if !errors.As(err, &he) || he.Status != tt.status || he.Detail != "Recent authentication required" || he.Reauthentication != "true" || record != nil || status != 0 {
				t.Fatal(tt.status, err, record, status)
			}
			continue
		}
		if err != nil || status != tt.status || record["user_id"] != "usr-1" {
			t.Fatal(tt.status, err, record, status)
		}
	}
}
