package commands

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/avrea-com/cli/config"
	"github.com/google/jsonschema-go/jsonschema"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const mcpRemoteTestToken = "stored-secret-token"

// The remote's get_context schema forbids properties it does not declare.
const mcpRemoteContextSchema = `{"type":"object","properties":{"host":{"type":"string"},` +
	`"organizations":{"type":"array","items":{"type":"object","properties":{"id":{"type":"string"},"slug":{"type":"string"}},"required":["id"]}},` +
	`"organization":{"type":"string"},"organization_reason":{"type":"string"}},"required":["host"],"additionalProperties":false}`

// mcpFakeRemote stands in for the hosted Avrea MCP server.
type mcpFakeRemote struct {
	server *mcp.Server
	url    string
	reject atomic.Bool

	mu        sync.Mutex
	headers   []string
	arguments map[string][]map[string]any
	// context is what get_context returns, as structured content and as its
	// JSON text.
	context map[string]any
	// addMethods registers custom methods once the server exists.
	addMethods func(*mcp.Server)
}

func (f *mcpFakeRemote) record(name string, raw json.RawMessage) map[string]any {
	arguments := map[string]any{}
	_ = json.Unmarshal(raw, &arguments)
	f.mu.Lock()
	defer f.mu.Unlock()
	f.arguments[name] = append(f.arguments[name], arguments)
	return arguments
}

func (f *mcpFakeRemote) lastArguments(t *testing.T, name string) map[string]any {
	t.Helper()
	f.mu.Lock()
	defer f.mu.Unlock()
	calls := f.arguments[name]
	if len(calls) == 0 {
		t.Fatal("the remote received no call of", name)
	}
	return calls[len(calls)-1]
}

func mcpTestSchema(t *testing.T, text string) map[string]any {
	t.Helper()
	var schema map[string]any
	if err := json.Unmarshal([]byte(text), &schema); err != nil {
		t.Fatal(err)
	}
	return schema
}

func newMCPFakeRemote(t *testing.T) *mcpFakeRemote {
	t.Helper()
	return newMCPFakeRemoteWith(t, nil)
}

// newMCPFakeRemoteWith lets setup add to the server before it serves, for
// example the events extension, which is fixed when the server is created.
func newMCPFakeRemoteWith(t *testing.T, setup func(*mcpFakeRemote, *mcp.ServerOptions)) *mcpFakeRemote {
	t.Helper()
	f := &mcpFakeRemote{arguments: map[string][]map[string]any{}, context: map[string]any{"host": "https://api.example.test"}}
	options := &mcp.ServerOptions{Instructions: "Remote instructions, verbatim."}
	if setup != nil {
		setup(f, options)
	}
	f.server = mcp.NewServer(&mcp.Implementation{Name: "remote-avrea", Version: "9.9.9"}, options)
	if f.addMethods != nil {
		f.addMethods(f.server)
	}
	f.server.AddTool(&mcp.Tool{
		Name:        "list_runs",
		Description: "List runs.",
		InputSchema: mcpTestSchema(t, `{"type":"object","properties":{"organization":{"type":"string"},"repository":{"type":"string"},"branch":{"type":"string"},"head_sha":{"type":"string"}},"additionalProperties":false}`),
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, Title: "List workflow runs"},
		Meta:        mcp.Meta{"ui": map[string]any{"resourceUri": "ui://avrea/view.html"}},
	}, func(_ context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		arguments := f.record("list_runs", req.Params.Arguments)
		return &mcp.CallToolResult{
			Content:           []mcp.Content{&mcp.TextContent{Text: "2 runs"}},
			StructuredContent: map[string]any{"runs": []any{}, "arguments": arguments},
			Meta:              mcp.Meta{"view": "runs"},
		}, nil
	})
	f.server.AddTool(&mcp.Tool{
		Name:        "get_run",
		InputSchema: mcpTestSchema(t, `{"type":"object","properties":{"run":{"type":"string"}},"required":["run"]}`),
	}, func(_ context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		f.record("get_run", req.Params.Arguments)
		return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: "no such run"}}}, nil
	})
	f.server.AddTool(&mcp.Tool{
		Name:         "get_context",
		InputSchema:  mcpTestSchema(t, `{"type":"object"}`),
		OutputSchema: mcpTestSchema(t, mcpRemoteContextSchema),
	}, func(context.Context, *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		f.mu.Lock()
		text, err := json.Marshal(f.context)
		f.mu.Unlock()
		if err != nil {
			return nil, err
		}
		var structured map[string]any
		_ = json.Unmarshal(text, &structured)
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: string(text)}}, StructuredContent: structured}, nil
	})
	f.server.AddResource(&mcp.Resource{URI: "ui://avrea/view.html", Name: "view", MIMEType: "text/html;profile=mcp-app"},
		func(_ context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
			return &mcp.ReadResourceResult{Contents: []*mcp.ResourceContents{{
				URI: req.Params.URI, MIMEType: "text/html;profile=mcp-app", Text: "<p>view</p>",
				Meta: mcp.Meta{"ui": map[string]any{"prefersBorder": true}},
			}}}, nil
		})
	streamable := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return f.server }, nil)
	remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		f.headers = append(f.headers, r.Header.Get("Authorization"))
		f.mu.Unlock()
		if f.reject.Load() {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		streamable.ServeHTTP(w, r)
	}))
	t.Cleanup(remote.Close)
	f.url = remote.URL + "/mcp"
	return f
}

type mcpConnectorTest struct {
	remote    *mcpFakeRemote
	connector *mcpConnector
	server    *mcp.Server
	client    *mcp.Client
	session   *mcp.ClientSession
	changed   chan struct{}
}

// mcpConnectorSetup varies newMCPConnectorTestWith. The zero value is a
// remote without events and a client with the SDK's default capabilities.
type mcpConnectorSetup struct {
	org    string
	remote *mcpFakeRemote
	// client adjusts the local client before it connects.
	client func(*mcp.ClientOptions)
	roots  []*mcp.Root //nolint:staticcheck // Roots are deprecated, but clients still send them.
	// protocolVersion is the version the client asks for; empty is the SDK's
	// latest.
	protocolVersion string
}

// newMCPConnectorTest starts the connector against a fake remote, with a
// stored credential, a default organization and a GitHub checkout, and
// connects a local client to it in memory.
func newMCPConnectorTest(t *testing.T) *mcpConnectorTest {
	t.Helper()
	return newMCPConnectorTestWithOrg(t, "acme")
}

func newMCPConnectorTestWithOrg(t *testing.T, org string) *mcpConnectorTest {
	t.Helper()
	return newMCPConnectorTestWith(t, mcpConnectorSetup{org: org})
}

func newMCPConnectorTestWith(t *testing.T, setup mcpConnectorSetup) *mcpConnectorTest {
	t.Helper()
	if setup.remote == nil {
		setup.remote = newMCPFakeRemote(t)
	}
	test := &mcpConnectorTest{remote: setup.remote, changed: make(chan struct{}, 16)}
	d, _, _ := testDeps(t)
	d.GitRemote = func(context.Context) (string, error) { return "git@github.com:acme/web.git", nil }
	d.LoadConfig = func() (config.Config, error) {
		return config.Config{Host: "https://api.example.test", Token: mcpRemoteTestToken, Org: setup.org}, nil
	}
	d.Now = func() time.Time { return time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC) }
	test.connector = newMCPConnector(d.defaults(), test.remote.url)
	test.connector.head = func(context.Context, string) (string, string) {
		return "feature/x", "0123456789abcdef0123456789abcdef01234567"
	}
	t.Cleanup(test.connector.close)
	server, err := test.connector.start(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	test.server = server
	serverSide, clientSide := mcp.NewInMemoryTransports()
	local, err := server.Connect(t.Context(), serverSide, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = local.Close() })
	options := &mcp.ClientOptions{
		ToolListChangedHandler: func(context.Context, *mcp.ToolListChangedRequest) {
			select {
			case test.changed <- struct{}{}:
			default:
			}
		},
	}
	if setup.client != nil {
		setup.client(options)
	}
	client := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "0"}, options)
	client.AddRoots(setup.roots...) //nolint:staticcheck // Roots are deprecated, but clients still send them.
	test.client = client
	test.session, err = client.Connect(t.Context(), clientSide, &mcp.ClientSessionOptions{ProtocolVersion: setup.protocolVersion})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = test.session.Close() })
	return test
}

func mcpToolsByName(t *testing.T, session *mcp.ClientSession) map[string]*mcp.Tool {
	t.Helper()
	tools := map[string]*mcp.Tool{}
	for tool, err := range session.Tools(t.Context(), nil) {
		if err != nil {
			t.Fatal(err)
		}
		tools[tool.Name] = tool
	}
	return tools
}

func mcpJSONOf(t *testing.T, value any) any {
	t.Helper()
	raw, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	var decoded any
	if err = json.Unmarshal(raw, &decoded); err != nil {
		t.Fatal(err)
	}
	return decoded
}

func TestMCPRemoteRelaysToolsResourcesAndInstructions(t *testing.T) {
	test := newMCPConnectorTest(t)
	if got := test.session.InitializeResult().Instructions; got != "Remote instructions, verbatim." {
		t.Fatalf("instructions must pass through unchanged, got %q", got)
	}
	local := mcpToolsByName(t, test.session)
	remoteSession, err := mcp.NewClient(&mcp.Implementation{Name: "direct", Version: "0"}, nil).Connect(t.Context(),
		&mcp.StreamableClientTransport{Endpoint: test.remote.url, DisableStandaloneSSE: true}, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = remoteSession.Close() })
	remote := mcpToolsByName(t, remoteSession)
	if len(local) != len(remote) {
		t.Fatalf("relayed %d tools, the remote has %d", len(local), len(remote))
	}
	for name, want := range remote {
		got := mcpJSONOf(t, local[name]).(map[string]any)
		expected := mcpJSONOf(t, want).(map[string]any)
		if name == "get_context" {
			delete(got, "outputSchema")
			delete(expected, "outputSchema")
		}
		if !reflect.DeepEqual(got, expected) {
			t.Errorf("tool %s changed in relay:\n got %v\nwant %v", name, got, expected)
		}
	}

	_, result := mcpTestCall(t, test.session, "list_runs", map[string]any{"repository": "acme/web"})
	if result.IsError || mcpTestText(result) != "2 runs" || result.Meta["view"] != "runs" {
		t.Fatalf("the result must pass through unchanged, got %+v", result)
	}
	_, failed := mcpTestCall(t, test.session, "get_run", map[string]any{"run": "1"})
	if !failed.IsError || mcpTestText(failed) != "no such run" {
		t.Fatalf("a remote tool error must pass through, got %+v", failed)
	}

	resources, err := test.session.ListResources(t.Context(), nil)
	if err != nil || len(resources.Resources) != 1 || resources.Resources[0].URI != "ui://avrea/view.html" {
		t.Fatalf("resources must be relayed, got %+v, %v", resources, err)
	}
	read, err := test.session.ReadResource(t.Context(), &mcp.ReadResourceParams{URI: "ui://avrea/view.html"})
	if err != nil {
		t.Fatal(err)
	}
	if len(read.Contents) != 1 || read.Contents[0].Text != "<p>view</p>" || read.Contents[0].MIMEType != "text/html;profile=mcp-app" ||
		!reflect.DeepEqual(read.Contents[0].Meta, mcp.Meta{"ui": map[string]any{"prefersBorder": true}}) {
		t.Fatalf("resource contents must pass through, got %+v", read.Contents)
	}

	test.remote.mu.Lock()
	defer test.remote.mu.Unlock()
	connector := 0
	for _, header := range test.remote.headers {
		switch header {
		case "Bearer " + mcpRemoteTestToken:
			connector++
		case "":
			// The direct comparison session above sends no credential.
		default:
			t.Errorf("unexpected Authorization header %q", header)
		}
	}
	if connector == 0 {
		t.Fatal("the stored credential must reach the remote as a bearer token")
	}
}

func TestMCPRemoteFillsDeclaredArguments(t *testing.T) {
	test := newMCPConnectorTest(t)

	mcpTestCall(t, test.session, "list_runs", nil)
	got := test.remote.lastArguments(t, "list_runs")
	if !reflect.DeepEqual(got, map[string]any{"repository": "acme/web", "organization": "acme"}) {
		t.Fatalf("omitted repository and organization must be filled, and branch and head_sha left out, got %v", got)
	}

	mcpTestCall(t, test.session, "list_runs", map[string]any{"repository": "other/app", "organization": "org-019a4770720070008000000000000002", "branch": "main"})
	got = test.remote.lastArguments(t, "list_runs")
	if !reflect.DeepEqual(got, map[string]any{"repository": "other/app", "organization": "org-019a4770720070008000000000000002", "branch": "main"}) {
		t.Fatalf("given values must not be replaced, got %v", got)
	}

	mcpTestCall(t, test.session, "get_run", map[string]any{"run": "42"})
	if got = test.remote.lastArguments(t, "get_run"); !reflect.DeepEqual(got, map[string]any{"run": "42"}) {
		t.Fatalf("a tool that declares neither must get its arguments unchanged, got %v", got)
	}
}

func mcpTestResolve(t *testing.T, schema any) *jsonschema.Resolved {
	t.Helper()
	raw, err := json.Marshal(schema)
	if err != nil {
		t.Fatal(err)
	}
	var parsed jsonschema.Schema
	if err = json.Unmarshal(raw, &parsed); err != nil {
		t.Fatal(err)
	}
	resolved, err := parsed.Resolve(nil)
	if err != nil {
		t.Fatal(err)
	}
	return resolved
}

func TestMCPRemoteAddsLocalContext(t *testing.T) {
	test := newMCPConnectorTest(t)
	resolved := mcpTestResolve(t, mcpToolsByName(t, test.session)["get_context"].OutputSchema)

	structured, result := mcpTestCall(t, test.session, "get_context", nil)
	if result.IsError {
		t.Fatal(mcpTestText(result))
	}
	if err := resolved.Validate(structured); err != nil {
		t.Fatalf("the augmented result must match the advertised output schema: %v", err)
	}
	want := map[string]any{"repository": "acme/web", "branch": "feature/x", "head_sha": "0123456789abcdef0123456789abcdef01234567", "source": "working directory", "organization_default": "acme"}
	if !reflect.DeepEqual(structured["local"], want) || structured["host"] != "https://api.example.test" {
		t.Fatalf("got %v", structured)
	}
	if text := mcpTestText(result); !strings.Contains(text, `"head_sha":"0123456789abcdef0123456789abcdef01234567"`) || !strings.HasPrefix(text, `{"host"`) {
		t.Fatalf("the local context must be appended to the remote text, got %q", text)
	}
	if mcpTestResolve(t, mcpTestSchema(t, mcpRemoteContextSchema)).Validate(structured) == nil {
		t.Fatal("the remote's own schema must reject the local property, or this test proves nothing")
	}
}

func TestMCPRemoteReconcilesDefaultOrganization(t *testing.T) {
	const (
		several = "the user belongs to several; pass organization to choose one"
		chosen  = "the CLI default (avr config set org)"
		acmeID  = "org-019a4770720070008000000000000001"
		betaID  = "org-019a4770720070008000000000000002"
		bareID  = "org-019a4770720070008000000000000003"
	)
	organizations := []any{
		map[string]any{"id": acmeID, "slug": "acme"},
		map[string]any{"id": betaID, "slug": "beta"},
		map[string]any{"id": bareID},
	}
	unreachable := `The CLI default organization "gamma" (avr config set org or AVR_ORG) is not one this credential reaches, ` +
		"so the connector does not pass it to tools. Pass organization, or change the default."
	undecided := map[string]any{"organizations": organizations, "organization": "", "organization_reason": several}
	with := func(base map[string]any, key string, value any) map[string]any {
		out := map[string]any{key: value}
		for k, v := range base {
			if k != key {
				out[k] = v
			}
		}
		return out
	}
	for _, tt := range []struct {
		name   string
		org    string
		remote map[string]any
		want   map[string]any
		// filled is the organization list_runs receives when the caller
		// omits it; nil when the connector leaves it out.
		filled any
	}{
		{"slug", "ACME", undecided, with(with(undecided, "organization", "acme"), "organization_reason", chosen), "ACME"},
		{"ID of an organization with a slug", betaID, undecided, with(with(undecided, "organization", "beta"), "organization_reason", chosen), betaID},
		{"ID of an organization without a slug", bareID, undecided, with(with(undecided, "organization", bareID), "organization_reason", chosen), bareID},
		{"no match", "gamma", undecided, with(undecided, "warnings", []any{unreachable}), nil},
		{
			"no match appends to the remote's warnings", "gamma",
			with(undecided, "warnings", []any{"from the remote"}),
			with(undecided, "warnings", []any{"from the remote", unreachable}), nil,
		},
		{
			"the remote already chose one", "beta",
			with(with(undecided, "organization", "acme"), "organization_reason", "it is the only one"),
			with(with(undecided, "organization", "acme"), "organization_reason", "it is the only one"), "beta",
		},
		{"no default set", "", undecided, undecided, nil},
		{
			// A scoped token cannot list the organization it is bound to.
			"the remote lists no organizations", acmeID,
			with(undecided, "organizations", []any{}), with(undecided, "organizations", []any{}), acmeID,
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			test := newMCPConnectorTestWithOrg(t, tt.org)
			test.remote.mu.Lock()
			test.remote.context = with(tt.remote, "host", "https://api.example.test")
			test.remote.mu.Unlock()
			resolved := mcpTestResolve(t, mcpToolsByName(t, test.session)["get_context"].OutputSchema)

			structured, result := mcpTestCall(t, test.session, "get_context", nil)
			if result.IsError {
				t.Fatal(mcpTestText(result))
			}
			if err := resolved.Validate(structured); err != nil {
				t.Fatalf("the result must match the advertised output schema: %v", err)
			}
			delete(structured, "local")
			if want := with(tt.want, "host", "https://api.example.test"); !reflect.DeepEqual(structured, want) {
				t.Fatalf("got  %v\nwant %v", structured, want)
			}
			text, ok := result.Content[0].(*mcp.TextContent)
			if !ok {
				t.Fatalf("the first content must be the remote's text, got %T", result.Content[0])
			}
			var fromText map[string]any
			if err := json.Unmarshal([]byte(text.Text), &fromText); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(fromText, structured) {
				t.Fatalf("the text must say what the structured result says:\n      text %v\nstructured %v", fromText, structured)
			}

			mcpTestCall(t, test.session, "list_runs", nil)
			if got := test.remote.lastArguments(t, "list_runs")["organization"]; got != tt.filled {
				t.Fatalf("list_runs got organization %v, want %v", got, tt.filled)
			}
		})
	}
}

func TestMCPRemoteToolListChanges(t *testing.T) {
	test := newMCPConnectorTest(t)
	test.remote.server.AddTool(&mcp.Tool{Name: "show_cache", InputSchema: mcpTestSchema(t, `{"type":"object"}`)},
		func(context.Context, *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: "cache"}}}, nil
		})
	test.remote.server.RemoveTools("get_run")
	for {
		<-test.changed
		tools := mcpToolsByName(t, test.session)
		if tools["show_cache"] != nil && tools["get_run"] == nil {
			break
		}
	}
	if _, result := mcpTestCall(t, test.session, "show_cache", nil); mcpTestText(result) != "cache" {
		t.Fatalf("a tool added later must be callable, got %+v", result)
	}
}

func TestMCPRemoteRejectedCredentialIsAToolError(t *testing.T) {
	test := newMCPConnectorTest(t)
	test.remote.reject.Store(true)
	_, result := mcpTestCall(t, test.session, "list_runs", nil)
	text := mcpTestText(result)
	if !result.IsError || !strings.Contains(text, "HTTP 401") || !strings.Contains(text, "avr auth login") {
		t.Fatalf("a rejected credential must be a tool error with a hint, got %+v", result)
	}
	if strings.Contains(text, mcpRemoteTestToken) {
		t.Fatal("the error must not contain the credential")
	}

	test.remote.reject.Store(false)
	if _, result = mcpTestCall(t, test.session, "list_runs", nil); result.IsError {
		t.Fatalf("the next call after signing in must reconnect, got %q", mcpTestText(result))
	}
}

func TestMCPRemoteUnreachable(t *testing.T) {
	remote := httptest.NewServer(http.NotFoundHandler())
	endpoint := remote.URL + "/mcp"
	remote.Close()
	d, _, _ := testDeps(t)
	d.LoadConfig = func() (config.Config, error) { return config.Config{Token: mcpRemoteTestToken}, nil }
	c := newMCPConnector(d.defaults(), endpoint)
	_, err := c.start(t.Context())
	if err == nil || !strings.Contains(err.Error(), "could not reach the hosted Avrea MCP server") || !strings.Contains(err.Error(), "AVR_MCP_URL") {
		t.Fatalf("got %v", err)
	}
	if strings.Contains(err.Error(), mcpRemoteTestToken) {
		t.Fatal("the error must not contain the credential")
	}
}

func TestMCPRemoteEndpoint(t *testing.T) {
	for _, tt := range []struct {
		raw          string
		experimental bool
		want         string
	}{
		{"https://mcp.example.test/mcp", false, "https://mcp.example.test/mcp"},
		{"https://mcp.example.test/mcp?a=b", true, "https://mcp.example.test/mcp?a=b&experimental=1"},
		{"http://localhost:8787/mcp", false, "http://localhost:8787/mcp"},
		{"http://127.0.0.1:8787/mcp", false, "http://127.0.0.1:8787/mcp"},
		{"http://[::1]:8787/mcp", false, "http://[::1]:8787/mcp"},
		{"http://mcp.example.test/mcp", false, ""},
		{"ftp://mcp.example.test/mcp", false, ""},
		{"mcp.example.test/mcp", false, ""},
	} {
		got, err := mcpRemoteEndpoint(tt.raw, tt.experimental)
		if got != tt.want || (err == nil) != (tt.want != "") {
			t.Errorf("%s: got %q, %v", tt.raw, got, err)
		}
	}
}
