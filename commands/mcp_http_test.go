package commands

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/avrea-com/cli/config"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type bearerTransport struct{ token string }

func (b bearerTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	if b.token != "" {
		r.Header.Set("Authorization", "Bearer "+b.token)
	}
	return http.DefaultTransport.RoundTrip(r)
}

func TestMCPHTTPCallsTheAPIAsTheCaller(t *testing.T) {
	var mu sync.Mutex
	seen := []string{}
	// Each token belongs to one organization, named after it.
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		mu.Lock()
		seen = append(seen, token)
		mu.Unlock()
		if r.URL.Path != "/users/me/organizations" {
			http.NotFound(w, r)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": []any{map[string]any{"organization_id": mcpTestOrg, "slug": "org-of-" + token}}})
	}))
	t.Cleanup(api.Close)
	d, _, _ := testDeps(t)
	// The server's own login and default organization must not leak to callers.
	d.LoadConfig = func() (config.Config, error) {
		return config.Config{Host: api.URL, Token: "server-operator-token", Org: "operator-org"}, nil
	}
	handler, err := mcpHTTPHandler(d.defaults(), false)
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	request, err := http.NewRequestWithContext(t.Context(), http.MethodPost, server.URL, strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`))
	if err != nil {
		t.Fatal(err)
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	_ = response.Body.Close()
	if response.StatusCode != http.StatusUnauthorized || !strings.HasPrefix(response.Header.Get("WWW-Authenticate"), "Bearer") {
		t.Fatal("a request without a token must be refused, got", response.Status)
	}

	for _, token := range []string{"alice-token", "bob-token"} {
		session, err := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "0"}, nil).Connect(t.Context(),
			&mcp.StreamableClientTransport{Endpoint: server.URL, HTTPClient: &http.Client{Transport: bearerTransport{token}}, DisableStandaloneSSE: true}, nil)
		if err != nil {
			t.Fatal(err)
		}
		structured, result := mcpTestCall(t, session, "get_context", nil)
		_ = session.Close()
		if result.IsError || structured["organization"] != "org-of-"+token {
			t.Fatal(token, "got", mcpTestText(result))
		}
	}
	mu.Lock()
	defer mu.Unlock()
	if len(seen) != 2 || seen[0] != "alice-token" || seen[1] != "bob-token" {
		t.Fatal("the API must see each caller's own token once, saw", seen)
	}
}
