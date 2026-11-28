package commands

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"reflect"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// The connector relays the hosted Avrea MCP server to a local client over
// stdio. It adds what only a local process has: the stored credential, and
// defaults for tool arguments from the client's roots or the working
// directory, and from the CLI's configuration.

const mcpRemoteConnectTimeout = 30 * time.Second

// The SDK reports a request that the transport could not deliver, or that the
// server refused at the HTTP level, as a JSON-RPC error with this code. Any
// other JSON-RPC error is the remote's own answer.
const mcpCodeRejectedByTransport = -32005

// mcpHopMeta are the _meta keys the SDK sets per connection. They describe
// one hop, the local client's or the connector's, and are not relayed.
var mcpHopMeta = []string{
	mcp.MetaKeyProtocolVersion, mcp.MetaKeyClientInfo, mcp.MetaKeyServerInfo,
	mcp.MetaKeyClientCapabilities, mcp.MetaKeySubscriptionID,
	mcp.MetaKeyLogLevel, //nolint:staticcheck // Clients still send it during the deprecation window.
}

func mcpRelayMeta(meta mcp.Meta) mcp.Meta {
	if meta == nil {
		return nil
	}
	relayed := mcp.Meta{}
	for key, value := range meta {
		if !slices.Contains(mcpHopMeta, key) {
			relayed[key] = value
		}
	}
	return relayed
}

// mcpRemoteAnswer reports whether err is a JSON-RPC error the remote sent.
func mcpRemoteAnswer(err error) bool {
	var wire *jsonrpc.Error
	return errors.As(err, &wire) && wire.Code != mcpCodeRejectedByTransport
}

const mcpLocalContextSchema = `{
	"type": "object",
	"description": "Read by the local connector from its working directory and the avr configuration. Empty values are unknown.",
	"properties": {
		"repository": {"type": "string", "description": "owner/name from AVR_REPO or the working directory's origin remote."},
		"branch": {"type": "string", "description": "The checked-out branch. Empty on a detached HEAD."},
		"head_sha": {"type": "string", "description": "The checked-out commit."},
		"source": {"type": "string", "enum": ["roots", "working directory"], "description": "Where the checkout was found: the first client root that is a Git work tree, or else the connector's working directory."},
		"organization_default": {"type": "string", "description": "The default organization from avr config set org or AVR_ORG, as configured: a slug or an ID."}
	}
}`

type mcpLocalContext struct {
	Repository          string `json:"repository"`
	Branch              string `json:"branch"`
	HeadSHA             string `json:"head_sha"`
	Source              string `json:"source"`
	OrganizationDefault string `json:"organization_default"`
	// token is the credential the default was read with.
	token string
}

const mcpWarningsSchema = `{"type": "array", "items": {"type": "string"}, "description": "Problems the connector found with the local configuration."}`

const mcpDefaultReason = "the CLI default (avr config set org)"

// mcpOrgDefault is a default organization as read with one credential.
type mcpOrgDefault struct{ token, org string }

type mcpConnector struct {
	d        Dependencies
	endpoint string
	client   *mcp.Client
	http     *http.Client
	// head reads the branch and commit checked out in a directory; tests
	// replace it.
	head func(ctx context.Context, dir string) (branch, sha string)
	// sleep waits between polls of the remote for a push stream; tests
	// replace it.
	sleep func(context.Context, time.Duration) bool
	// unauthorized is the outcome of the latest response from the remote: true
	// after a 401, false after a success.
	unauthorized atomic.Bool
	// unreachable is the default organization that the latest get_context
	// result showed this credential does not reach. fill leaves it out.
	unreachable atomic.Pointer[mcpOrgDefault]

	mu      sync.Mutex
	session *mcp.ClientSession

	syncMu    sync.Mutex
	server    *mcp.Server
	tools     []string
	resources []string
	templates []string
	// events is whether the remote serves the events extension.
	events bool

	eventsMu sync.Mutex
	// eventFill holds, per event type the remote listed, which arguments the
	// connector fills.
	eventFill map[string]mcpFill

	// local is the local client's session, for reading its roots.
	local   atomic.Pointer[mcp.ServerSession]
	rootsMu sync.Mutex
	// roots is the checkout found from the local client's roots; nil until
	// read, and again after the roots change. rootsGen counts the changes.
	roots    *mcpWorkdir
	rootsGen int
}

// mcpFill is which arguments the connector fills when the caller omits them.
type mcpFill struct{ repository, organization bool }

// mcpRemoteEndpoint checks the remote URL and adds the experimental switch.
// The stored credential goes to this URL, so plain HTTP is only accepted to
// this machine.
func mcpRemoteEndpoint(raw string, experimental bool) (string, error) {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return "", fmt.Errorf("the remote MCP URL %q is not an absolute URL", raw)
	}
	switch u.Scheme {
	case "https":
	case "http":
		host := u.Hostname()
		if ip := net.ParseIP(host); host != "localhost" && (ip == nil || !ip.IsLoopback()) {
			return "", fmt.Errorf("the remote MCP URL must use https unless it is on this machine, got %s", u.Redacted())
		}
	default:
		return "", fmt.Errorf("the remote MCP URL must use https, got %s", u.Redacted())
	}
	if experimental {
		query := u.Query()
		query.Set("experimental", "1")
		u.RawQuery = query.Encode()
	}
	return u.String(), nil
}

type mcpBearerTransport struct {
	base http.RoundTripper
	c    *mcpConnector
}

// RoundTrip reads the credential on every request, so signing in again takes
// effect without restarting the client.
func (t mcpBearerTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	quiet := t.c.d
	quiet.Err = io.Discard
	if cfg, _, err := quiet.configuration(); err == nil && cfg.Token != "" {
		r = r.Clone(r.Context())
		r.Header.Set("Authorization", "Bearer "+cfg.Token)
	}
	response, err := t.base.RoundTrip(r)
	if err == nil {
		switch {
		case response.StatusCode == http.StatusUnauthorized:
			t.c.unauthorized.Store(true)
		case response.StatusCode < 300:
			t.c.unauthorized.Store(false)
		}
	}
	return response, err
}

func newMCPConnector(d Dependencies, endpoint string) *mcpConnector {
	c := &mcpConnector{d: d, endpoint: endpoint, head: gitHead, sleep: mcpSleep, eventFill: map[string]mcpFill{}}
	base := http.DefaultTransport
	if d.HTTP != nil && d.HTTP.Transport != nil {
		base = d.HTTP.Transport
	}
	// No overall timeout: the stream for server notifications stays open.
	c.http = &http.Client{Transport: mcpBearerTransport{base: base, c: c}}
	c.client = mcp.NewClient(&mcp.Implementation{Name: "avr", Version: d.Version}, &mcp.ClientOptions{
		// The session runs its handlers one at a time; listing outside them
		// keeps the session's other incoming messages moving.
		ToolListChangedHandler: func(ctx context.Context, req *mcp.ToolListChangedRequest) {
			go c.refresh(context.WithoutCancel(ctx), req.Session)
		},
		ResourceListChangedHandler: func(ctx context.Context, req *mcp.ResourceListChangedRequest) {
			go c.refresh(context.WithoutCancel(ctx), req.Session)
		},
	})
	for _, method := range []string{"events/list", "events/poll"} {
		if err := mcp.AddSendingCustomMethod[*mcpRawParams, *mcpRawResult](c.client, method); err != nil {
			panic(err) // Only when a method name collides with the SDK's own.
		}
	}
	return c
}

// start connects to the remote and returns the local server that relays it.
func (c *mcpConnector) start(ctx context.Context) (*mcp.Server, error) {
	session, err := c.current(ctx)
	if err != nil {
		return nil, c.failure(ctx, err)
	}
	remote := session.InitializeResult()
	info := &mcp.Implementation{Name: "avrea", Version: c.d.Version}
	options := &mcp.ServerOptions{
		Capabilities: &mcp.ServerCapabilities{},
		InitializedHandler: func(_ context.Context, req *mcp.InitializedRequest) {
			c.local.Store(req.Session)
		},
		RootsListChangedHandler: func(context.Context, *mcp.RootsListChangedRequest) { //nolint:staticcheck // Roots are deprecated, but clients still send them.
			c.rootsChanged()
		},
	}
	if remote != nil {
		if remote.ServerInfo != nil {
			info = remote.ServerInfo
		}
		options.Instructions = remote.Instructions
		if caps := remote.Capabilities; caps != nil {
			options.Capabilities.Experimental, options.Capabilities.Extensions = caps.Experimental, caps.Extensions
			_, c.events = caps.Extensions[mcpEventsExtension]
			if caps.Tools != nil {
				options.Capabilities.Tools = &mcp.ToolCapabilities{ListChanged: true}
			}
			if caps.Resources != nil {
				options.Capabilities.Resources = &mcp.ResourceCapabilities{ListChanged: true}
			}
		}
	}
	c.syncMu.Lock()
	c.server = mcp.NewServer(info, options)
	c.syncMu.Unlock()
	if c.events {
		if err = c.addEvents(c.server); err != nil {
			return nil, err
		}
	}
	if err = c.sync(ctx, session); err != nil {
		return nil, c.failure(ctx, err)
	}
	return c.server, nil
}

func (c *mcpConnector) close() {
	c.mu.Lock()
	session := c.session
	c.session = nil
	c.mu.Unlock()
	if session != nil {
		_ = session.Close()
	}
}

// current returns the session to the remote, connecting when there is none.
func (c *mcpConnector) current(ctx context.Context) (*mcp.ClientSession, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.session != nil {
		return c.session, nil
	}
	connectCtx, cancel := context.WithTimeout(ctx, mcpRemoteConnectTimeout)
	defer cancel()
	session, err := c.client.Connect(connectCtx, &mcp.StreamableClientTransport{Endpoint: c.endpoint, HTTPClient: c.http}, nil)
	if err != nil {
		return nil, err
	}
	c.session = session
	return session, nil
}

// do runs op on the remote session. When the session is gone (the remote
// restarted, or it failed the session after a rejected request), the request
// was not processed, so do reconnects once and runs op again.
func (c *mcpConnector) do(ctx context.Context, op func(*mcp.ClientSession) error) error {
	session, err := c.current(ctx)
	if err != nil {
		return err
	}
	err = op(session)
	if !errors.Is(err, mcp.ErrConnectionClosed) && !errors.Is(err, mcp.ErrSessionMissing) {
		return err
	}
	c.mu.Lock()
	if c.session == session {
		c.session = nil
	}
	c.mu.Unlock()
	_ = session.Close()
	if session, err = c.current(ctx); err != nil {
		return err
	}
	// The tools may have changed while the remote was away.
	go c.refresh(context.WithoutCancel(ctx), session)
	return op(session)
}

// failure turns a transport failure into a message for the user. A JSON-RPC
// error from the remote is the remote's answer and passes through as is.
func (c *mcpConnector) failure(ctx context.Context, err error) error {
	switch {
	case ctx.Err() != nil:
		return ctx.Err()
	case c.unauthorized.Load():
		return fmt.Errorf("the hosted Avrea MCP server at %s rejected the Avrea credential (HTTP 401). "+
			"Sign in with `avr auth login`, then retry. If AVR_TOKEN is set, it takes precedence over a new sign-in", c.redacted())
	case mcpRemoteAnswer(err):
		return err
	default:
		return fmt.Errorf("could not reach the hosted Avrea MCP server at %s: %w. "+
			"Check the URL given with --remote or AVR_MCP_URL, and that the server is running", c.redacted(), err)
	}
}

func (c *mcpConnector) redacted() string {
	if u, err := url.Parse(c.endpoint); err == nil {
		return u.Redacted()
	}
	return c.endpoint
}

// refresh syncs after a list change notification or a reconnect.
func (c *mcpConnector) refresh(ctx context.Context, session *mcp.ClientSession) {
	ctx, cancel := context.WithTimeout(ctx, mcpRemoteConnectTimeout)
	defer cancel()
	if err := c.sync(ctx, session); err != nil {
		_, _ = fmt.Fprintln(c.d.Err, "avr mcp: could not refresh the remote tools:", c.failure(ctx, err))
	}
}

// sync makes the local server's tools, resources and resource templates match
// the remote's.
func (c *mcpConnector) sync(ctx context.Context, session *mcp.ClientSession) error {
	c.syncMu.Lock()
	defer c.syncMu.Unlock()
	if c.server == nil {
		return nil // start syncs once the server exists.
	}
	var caps *mcp.ServerCapabilities
	if remote := session.InitializeResult(); remote != nil {
		caps = remote.Capabilities
	}
	if caps != nil && caps.Tools != nil {
		var tools []*mcp.Tool
		for tool, err := range session.Tools(ctx, nil) {
			if err != nil {
				return err
			}
			tools = append(tools, tool)
		}
		names := []string{}
		for _, tool := range tools {
			if c.addTool(tool) {
				names = append(names, tool.Name)
			}
		}
		c.server.RemoveTools(mcpMissing(c.tools, names)...)
		c.tools = names
	}
	if caps == nil || caps.Resources == nil {
		return nil
	}
	uris := []string{}
	for resource, err := range session.Resources(ctx, nil) {
		if err != nil {
			return err
		}
		c.server.AddResource(resource, c.readResource)
		uris = append(uris, resource.URI)
	}
	c.server.RemoveResources(mcpMissing(c.resources, uris)...)
	c.resources = uris
	templates := []string{}
	for template, err := range session.ResourceTemplates(ctx, nil) {
		if err != nil {
			return err
		}
		c.server.AddResourceTemplate(template, c.readResource)
		templates = append(templates, template.URITemplate)
	}
	c.server.RemoveResourceTemplates(mcpMissing(c.templates, templates)...)
	c.templates = templates
	return nil
}

func mcpMissing(before, after []string) []string {
	var gone []string
	for _, name := range before {
		if !slices.Contains(after, name) {
			gone = append(gone, name)
		}
	}
	return gone
}

// addTool registers a remote tool under its own name, schemas and metadata.
// It reports false for a tool the local server cannot carry.
func (c *mcpConnector) addTool(remote *mcp.Tool) bool {
	var input struct {
		Type       string                     `json:"type"`
		Properties map[string]json.RawMessage `json:"properties"`
	}
	if raw, err := json.Marshal(remote.InputSchema); err != nil || json.Unmarshal(raw, &input) != nil || input.Type != "object" {
		_, _ = fmt.Fprintf(c.d.Err, "avr mcp: skipping remote tool %q: its input schema is not an object schema\n", remote.Name)
		return false
	}
	fill := mcpFillFor(input.Properties)
	isContext := remote.Name == "get_context"
	tool := *remote
	if isContext {
		tool.OutputSchema = mcpWithLocalContext(remote.OutputSchema)
	}
	c.server.AddTool(&tool, func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		wd := c.workdir(ctx, req.Session)
		arguments, err := c.fill(ctx, wd, req.Params.Arguments, fill)
		if err != nil {
			return nil, err
		}
		params := &mcp.CallToolParams{
			Meta: mcpRelayMeta(req.Params.Meta), Name: req.Params.Name, Arguments: arguments,
			InputResponses: req.Params.InputResponses, RequestState: req.Params.RequestState,
		}
		var result *mcp.CallToolResult
		err = c.do(ctx, func(session *mcp.ClientSession) error {
			var callErr error
			result, callErr = session.CallTool(ctx, params)
			return callErr
		})
		if err != nil {
			if err = c.failure(ctx, err); mcpRemoteAnswer(err) || ctx.Err() != nil {
				return nil, err
			}
			return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: err.Error()}}}, nil
		}
		if isContext && !result.IsError {
			c.addLocalContext(ctx, wd, result)
		}
		return result, nil
	})
	return true
}

func (c *mcpConnector) readResource(ctx context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
	var result *mcp.ReadResourceResult
	err := c.do(ctx, func(session *mcp.ClientSession) error {
		var err error
		result, err = session.ReadResource(ctx, &mcp.ReadResourceParams{Meta: mcpRelayMeta(req.Params.Meta), URI: req.Params.URI})
		return err
	})
	if err != nil {
		return nil, c.failure(ctx, err)
	}
	return result, nil
}

func mcpFillFor(properties map[string]json.RawMessage) mcpFill {
	_, repository := properties["repository"]
	_, organization := properties["organization"]
	return mcpFill{repository: repository, organization: organization}
}

// fill adds the checkout's repository and the default organization to
// arguments the caller left out. It never sets branch or commit: those would
// silently narrow a question such as "recent runs".
func (c *mcpConnector) fill(ctx context.Context, wd mcpWorkdir, raw json.RawMessage, fill mcpFill) (json.RawMessage, error) {
	repository, organization := fill.repository, fill.organization
	if !repository && !organization {
		return raw, nil
	}
	arguments := map[string]any{}
	if len(raw) > 0 && string(raw) != "null" {
		if err := json.Unmarshal(raw, &arguments); err != nil {
			return nil, &jsonrpc.Error{Code: jsonrpc.CodeInvalidParams, Message: "arguments must be a JSON object"}
		}
	}
	omitted := func(key string) bool { value, ok := arguments[key]; return !ok || value == nil }
	repository, organization = repository && omitted("repository"), organization && omitted("organization")
	if !repository && !organization {
		return raw, nil
	}
	local := c.localContext(ctx, wd, false)
	changed := false
	if repository && local.Repository != "" {
		arguments["repository"], changed = local.Repository, true
	}
	if organization && local.OrganizationDefault != "" && !c.isUnreachable(local) {
		arguments["organization"], changed = local.OrganizationDefault, true
	}
	if !changed {
		return raw, nil
	}
	return json.Marshal(arguments)
}

// localContext reads the checkout at wd and the configuration. withHead also
// reads the checked-out branch and commit.
func (c *mcpConnector) localContext(ctx context.Context, wd mcpWorkdir, withHead bool) mcpLocalContext {
	local := mcpLocalContext{Source: wd.source}
	quiet := c.d
	quiet.Err = io.Discard
	cfg, _, err := quiet.configuration()
	if err != nil {
		return local
	}
	local.OrganizationDefault, local.token = cfg.Org, cfg.Token
	d := c.d
	if dir := wd.dir; dir != "" {
		d.GitRemote = func(ctx context.Context) (string, error) { return gitOriginIn(ctx, dir) }
	}
	local.Repository, _, _, _ = workingRepository(ctx, d, cfg)
	if withHead {
		local.Branch, local.HeadSHA = c.head(ctx, wd.dir)
	}
	return local
}

func (c *mcpConnector) addLocalContext(ctx context.Context, wd mcpWorkdir, result *mcp.CallToolResult) {
	local := c.localContext(ctx, wd, true)
	if structured, ok := result.StructuredContent.(map[string]any); ok {
		before, _ := json.Marshal(structured)
		if c.applyOrganizationDefault(structured, local) {
			// The remote's text is its structured result as JSON; keep it so.
			after, _ := json.Marshal(structured)
			for i, content := range result.Content {
				if text, ok := content.(*mcp.TextContent); ok && mcpSameJSON(text.Text, before) {
					replaced := *text
					replaced.Text = string(after)
					result.Content[i] = &replaced
				}
			}
		}
		structured["local"] = local
	}
	text, _ := json.Marshal(local)
	result.Content = append(result.Content, &mcp.TextContent{Text: "Local context read by the connector: " + string(text)})
}

// applyOrganizationDefault reconciles the remote's get_context result with
// the CLI default organization, which the connector fills into tool calls.
// When the remote chose none, a default it lists becomes the organization. A
// default it does not list gets a warning, and fill stops passing it. An empty
// organizations list (a scoped token cannot list its own) proves nothing. It
// reports whether it changed the result.
func (c *mcpConnector) applyOrganizationDefault(structured map[string]any, local mcpLocalContext) bool {
	key := mcpOrgDefault{token: local.token, org: local.OrganizationDefault}
	organizations, _ := structured["organizations"].([]any)
	if key.org == "" || len(organizations) == 0 {
		c.unreachable.Store(nil)
		return false
	}
	for _, entry := range organizations {
		org, _ := entry.(map[string]any)
		id, _ := org["id"].(string)
		slug, _ := org["slug"].(string)
		if (id == "" || id != key.org) && (slug == "" || !strings.EqualFold(slug, key.org)) {
			continue
		}
		c.unreachable.Store(nil)
		if chosen, _ := structured["organization"].(string); chosen != "" {
			return false
		}
		if slug == "" {
			slug = id
		}
		structured["organization"], structured["organization_reason"] = slug, mcpDefaultReason
		return true
	}
	c.unreachable.Store(&key)
	warnings, _ := structured["warnings"].([]any)
	structured["warnings"] = append(warnings, fmt.Sprintf("The CLI default organization %q (avr config set org or AVR_ORG) "+
		"is not one this credential reaches, so the connector does not pass it to tools. Pass organization, or change the default.", key.org))
	return true
}

func (c *mcpConnector) isUnreachable(local mcpLocalContext) bool {
	unreachable := c.unreachable.Load()
	return unreachable != nil && *unreachable == mcpOrgDefault{token: local.token, org: local.OrganizationDefault}
}

// mcpSameJSON reports whether text is the JSON document want.
func mcpSameJSON(text string, want []byte) bool {
	var got, expected any
	if json.Unmarshal([]byte(text), &got) != nil || json.Unmarshal(want, &expected) != nil {
		return false
	}
	return reflect.DeepEqual(got, expected)
}

// mcpWithLocalContext declares the local object, and the warnings the
// connector may add, in an output schema, so a client that validates
// structured output accepts the augmented result.
func mcpWithLocalContext(schema any) any {
	if schema == nil {
		return nil
	}
	var object map[string]any
	if raw, err := json.Marshal(schema); err != nil || json.Unmarshal(raw, &object) != nil || object == nil {
		return schema
	}
	properties, _ := object["properties"].(map[string]any)
	if properties == nil {
		properties = map[string]any{}
		object["properties"] = properties
	}
	var local map[string]any
	_ = json.Unmarshal([]byte(mcpLocalContextSchema), &local)
	properties["local"] = local
	if _, declared := properties["warnings"]; !declared {
		var warnings map[string]any
		_ = json.Unmarshal([]byte(mcpWarningsSchema), &warnings)
		properties["warnings"] = warnings
	}
	return object
}

// gitHead returns the branch and commit checked out at dir (the working
// directory when empty), or empty values outside a checkout. A detached HEAD
// has no branch.
func gitHead(ctx context.Context, dir string) (branch, sha string) {
	data, err := gitOutput(ctx, dir, "rev-parse", "HEAD", "--abbrev-ref", "HEAD")
	if err != nil {
		return "", ""
	}
	lines := strings.Fields(string(data))
	if len(lines) != 2 {
		return "", ""
	}
	if lines[1] != "HEAD" {
		branch = lines[1]
	}
	return branch, lines[0]
}

// serveMCPRemote relays the remote server to one client over stdio.
func serveMCPRemote(ctx context.Context, d Dependencies, remote string, experimental bool) error {
	endpoint, err := mcpRemoteEndpoint(remote, experimental)
	if err != nil {
		return &ExitError{2, "Error: " + err.Error()}
	}
	c := newMCPConnector(d, endpoint)
	defer c.close()
	server, err := c.start(ctx)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return &ExitError{1, "Error: " + err.Error() + "."}
	}
	var transport mcp.Transport = &mcp.StdioTransport{}
	if c.events {
		transport = &mcpEventTransport{Transport: transport, source: c.eventSource()}
	}
	return server.Run(ctx, transport)
}
