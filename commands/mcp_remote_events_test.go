package commands

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// mcpFakeEventsList is the remote's events/list result. Its events carry a
// title, which the connector does not know, to show that it passes through.
type mcpFakeEventsList struct {
	mcp.ResultBase
	ResultType string           `json:"resultType"`
	Events     []map[string]any `json:"events"`
}

// mcpFakeEvents is the poll-only events source of a fake remote. Its cursor
// is the number of events already delivered.
type mcpFakeEvents struct {
	mu       sync.Mutex
	log      []mcpEventOccurrence
	failures int
	polls    int
}

func (e *mcpFakeEvents) add(id string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.log = append(e.log, mcpEventOccurrence{EventID: id, Name: "run.completed", Timestamp: "2026-01-01T12:00:00Z", Data: map[string]any{"run_id": id}})
}

func (e *mcpFakeEvents) fail(times int) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.failures = times
}

func (e *mcpFakeEvents) pollCount() int {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.polls
}

func (e *mcpFakeEvents) poll(sub *mcpEventsSubscription) (*mcpEventsPollResult, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.polls++
	if e.failures > 0 {
		e.failures--
		return nil, &jsonrpc.Error{Code: jsonrpc.CodeInternalError, Message: "event source unavailable"}
	}
	result := &mcpEventsPollResult{ResultType: "complete", Events: []mcpEventOccurrence{}, NextPollMs: 2000}
	from := len(e.log)
	if sub.Cursor != nil {
		from, _ = strconv.Atoi(*sub.Cursor)
	}
	to := len(e.log)
	if sub.MaxEvents > 0 && from+sub.MaxEvents < to {
		to, result.HasMore = from+sub.MaxEvents, true
	}
	if sub.Cursor != nil {
		result.Events = append(result.Events, e.log[from:to]...)
	}
	result.Cursor = strconv.Itoa(to)
	return result, nil
}

// newMCPEventsRemote is a fake remote that advertises the events extension
// and serves run.completed, which takes organization and repository, and
// deploy.finished, which takes neither.
func newMCPEventsRemote(t *testing.T) (*mcpFakeRemote, *mcpFakeEvents) {
	t.Helper()
	events := &mcpFakeEvents{}
	remote := newMCPFakeRemoteWith(t, func(f *mcpFakeRemote, options *mcp.ServerOptions) {
		options.Capabilities = &mcp.ServerCapabilities{Tools: &mcp.ToolCapabilities{}, Resources: &mcp.ResourceCapabilities{}}
		options.Capabilities.AddExtension(mcpEventsExtension, nil)
		f.addMethods = func(server *mcp.Server) {
			list := func(context.Context, *mcp.ServerSession, *mcpEventsListParams) (*mcpFakeEventsList, error) {
				return &mcpFakeEventsList{ResultType: "complete", Events: []map[string]any{
					{"name": "run.completed", "title": "Run completed", "delivery": []any{"poll"}, "inputSchema": map[string]any{
						"type": "object", "properties": map[string]any{
							"organization": map[string]any{"type": "string"}, "repository": map[string]any{"type": "string"},
							"branch": map[string]any{"type": "string"},
						},
					}},
					{"name": "deploy.finished", "delivery": []any{"poll"}, "inputSchema": map[string]any{"type": "object"}},
				}}, nil
			}
			poll := func(_ context.Context, _ *mcp.ServerSession, sub *mcpEventsSubscription) (*mcpEventsPollResult, error) {
				raw, _ := json.Marshal(sub.Arguments)
				f.record("events/poll:"+sub.Name, raw)
				return events.poll(sub)
			}
			if err := mcp.AddReceivingCustomMethod(server, "events/list", list); err != nil {
				t.Fatal(err)
			}
			if err := mcp.AddReceivingCustomMethod(server, "events/poll", poll); err != nil {
				t.Fatal(err)
			}
		}
	})
	return remote, events
}

func TestMCPRemoteForwardsEvents(t *testing.T) {
	remote, events := newMCPEventsRemote(t)
	test := newMCPConnectorTestWith(t, mcpConnectorSetup{org: "acme", remote: remote})
	if err := mcp.AddSendingCustomMethod[*mcpEventsListParams, *mcpFakeEventsList](test.client, "events/list"); err != nil {
		t.Fatal(err)
	}
	if err := mcp.AddSendingCustomMethod[*mcpEventsSubscription, *mcpEventsPollResult](test.client, "events/poll"); err != nil {
		t.Fatal(err)
	}
	if _, ok := test.session.InitializeResult().Capabilities.Extensions[mcpEventsExtension]; !ok {
		t.Fatal("the connector must advertise the remote's events extension")
	}

	listed, err := mcp.CallCustomMethod[*mcpEventsListParams, *mcpFakeEventsList](t.Context(), test.session, "events/list", &mcpEventsListParams{})
	if err != nil || len(listed.Events) != 2 {
		t.Fatal(err, listed)
	}
	run := listed.Events[0]
	if run["name"] != "run.completed" || run["title"] != "Run completed" || !reflect.DeepEqual(run["delivery"], []any{"poll", "push"}) {
		t.Fatalf("an event type must pass through with push added, since the connector serves it, got %v", run)
	}

	poll := func(name string, arguments map[string]any, cursor *string) *mcpEventsPollResult {
		t.Helper()
		result, err := mcp.CallCustomMethod[*mcpEventsSubscription, *mcpEventsPollResult](t.Context(), test.session, "events/poll",
			&mcpEventsSubscription{Name: name, Arguments: arguments, Cursor: cursor})
		if err != nil {
			t.Fatal(err)
		}
		return result
	}
	first := poll("run.completed", nil, nil)
	if got := test.remote.lastArguments(t, "events/poll:run.completed"); !reflect.DeepEqual(got, map[string]any{"repository": "acme/web", "organization": "acme"}) {
		t.Fatalf("omitted repository and organization must be filled, got %v", got)
	}
	events.add("run-a")
	events.add("run-b")
	second := poll("run.completed", map[string]any{"repository": "other/app", "branch": "main"}, &first.Cursor)
	if got := test.remote.lastArguments(t, "events/poll:run.completed"); !reflect.DeepEqual(got, map[string]any{"repository": "other/app", "branch": "main", "organization": "acme"}) {
		t.Fatalf("given values must not be replaced, got %v", got)
	}
	if second.Cursor != "2" || second.NextPollMs != 2000 || len(second.Events) != 2 || second.Events[1].EventID != "run-b" || second.Events[0].Cursor != nil {
		t.Fatalf("the poll result must pass through unchanged, got %+v", second)
	}

	poll("deploy.finished", nil, nil)
	if got := test.remote.lastArguments(t, "events/poll:deploy.finished"); len(got) != 0 {
		t.Fatalf("an event type that declares neither must get its arguments unchanged, got %v", got)
	}
}

func TestMCPRemoteFillsEventsWithoutListing(t *testing.T) {
	remote, _ := newMCPEventsRemote(t)
	test := newMCPConnectorTestWith(t, mcpConnectorSetup{org: "acme", remote: remote})
	if err := mcp.AddSendingCustomMethod[*mcpEventsSubscription, *mcpEventsPollResult](test.client, "events/poll"); err != nil {
		t.Fatal(err)
	}
	if _, err := mcp.CallCustomMethod[*mcpEventsSubscription, *mcpEventsPollResult](t.Context(), test.session, "events/poll",
		&mcpEventsSubscription{Name: "run.completed"}); err != nil {
		t.Fatal(err)
	}
	if got := test.remote.lastArguments(t, "events/poll:run.completed"); got["repository"] != "acme/web" {
		t.Fatalf("a client that polls without listing must still get filled arguments, got %v", got)
	}
}

func TestMCPRemoteWithoutEvents(t *testing.T) {
	test := newMCPConnectorTest(t)
	if _, ok := test.session.InitializeResult().Capabilities.Extensions[mcpEventsExtension]; ok {
		t.Fatal("the connector must not advertise events the remote does not serve")
	}
	if err := mcp.AddSendingCustomMethod[*mcpEventsSubscription, *mcpEventsPollResult](test.client, "events/poll"); err != nil {
		t.Fatal(err)
	}
	_, err := mcp.CallCustomMethod[*mcpEventsSubscription, *mcpEventsPollResult](t.Context(), test.session, "events/poll", &mcpEventsSubscription{Name: "run.completed"})
	var wire *jsonrpc.Error
	if !errors.As(err, &wire) || wire.Code != jsonrpc.CodeMethodNotFound {
		t.Fatal("events/poll must be unknown, got", err)
	}
}

// mcpTestSleeper replaces the connector's wait between polls: each wait
// reports its delay and returns when the test ticks, or reports the stream
// stopping when its context ends.
type mcpTestSleeper struct {
	delays  chan time.Duration
	ticks   chan struct{}
	stopped chan struct{}
}

func newMCPTestSleeper(c *mcpConnector) *mcpTestSleeper {
	s := &mcpTestSleeper{delays: make(chan time.Duration), ticks: make(chan struct{}), stopped: make(chan struct{}, 4)}
	c.sleep = func(ctx context.Context, delay time.Duration) bool {
		select {
		case s.delays <- delay:
		case <-ctx.Done():
			s.stopped <- struct{}{}
			return false
		}
		select {
		case <-s.ticks:
			return true
		case <-ctx.Done():
			s.stopped <- struct{}{}
			return false
		}
	}
	return s
}

// tick expects a wait of delay and ends it.
func (s *mcpTestSleeper) tick(t *testing.T, delay time.Duration) {
	t.Helper()
	select {
	case got := <-s.delays:
		if got != delay {
			t.Fatalf("waited %v before polling, want %v", got, delay)
		}
	case <-t.Context().Done():
		t.Fatal("the stream stopped polling")
	}
	s.ticks <- struct{}{}
}

func (s *mcpTestSleeper) waitStopped(t *testing.T) {
	t.Helper()
	select {
	case <-s.stopped:
	case <-t.Context().Done():
		t.Fatal("the stream did not stop")
	}
}

// mcpRawClient is a client end that reads and writes JSON-RPC messages as is.
type mcpRawClient struct {
	t    *testing.T
	conn mcp.Connection
}

func (c *mcpRawClient) send(id any, method string, params map[string]any) {
	c.t.Helper()
	raw, _ := json.Marshal(params)
	request := &jsonrpc.Request{Method: method, Params: raw}
	if id != nil {
		request.ID, _ = jsonrpc.MakeID(id)
	}
	if err := c.conn.Write(c.t.Context(), request); err != nil {
		c.t.Fatal(err)
	}
}

// next returns the method and params of the next message from the server.
func (c *mcpRawClient) next() (string, map[string]any) {
	c.t.Helper()
	message, err := c.conn.Read(c.t.Context())
	if err != nil {
		c.t.Fatal(err)
	}
	request, ok := message.(*jsonrpc.Request)
	if !ok {
		return "response", nil
	}
	var params map[string]any
	_ = json.Unmarshal(request.Params, &params)
	return request.Method, params
}

// streamConnection connects a raw client to the connector's local server
// through the event transport, as serveMCPRemote does over stdio.
func (test *mcpConnectorTest) streamConnection(t *testing.T) *mcpRawClient {
	t.Helper()
	serverSide, clientSide := mcp.NewInMemoryTransports()
	session, err := test.server.Connect(t.Context(), &mcpEventTransport{Transport: serverSide, source: test.connector.eventSource()}, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = session.Close() })
	conn, err := clientSide.Connect(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return &mcpRawClient{t: t, conn: conn}
}

func TestMCPRemotePushesEventsFromPolls(t *testing.T) {
	remote, events := newMCPEventsRemote(t)
	test := newMCPConnectorTestWith(t, mcpConnectorSetup{org: "acme", remote: remote})
	sleeper := newMCPTestSleeper(test.connector)
	client := test.streamConnection(t)
	const pollInterval = 2 * time.Second // The fake remote's nextPollMs.

	client.send(float64(7), "events/stream", map[string]any{"name": "run.completed"})
	method, params := client.next()
	meta, _ := params["_meta"].(map[string]any)
	if method != "notifications/events/active" || params["cursor"] != "0" || meta[mcpSubscriptionIDKey] != float64(7) {
		t.Fatal(method, params)
	}
	if got := test.remote.lastArguments(t, "events/poll:run.completed"); !reflect.DeepEqual(got, map[string]any{"repository": "acme/web", "organization": "acme"}) {
		t.Fatalf("the stream's polls must fill arguments like events/poll, got %v", got)
	}

	// Two events from one poll: the remote gives one cursor, after the last.
	events.add("run-a")
	events.add("run-b")
	sleeper.tick(t, pollInterval)
	for _, want := range []struct{ id, cursor string }{{"run-a", "0"}, {"run-b", "2"}} {
		method, params = client.next()
		meta, _ = params["_meta"].(map[string]any)
		if method != "notifications/events/event" || params["eventId"] != want.id || params["cursor"] != want.cursor || meta[mcpSubscriptionIDKey] != float64(7) {
			t.Fatalf("want event %s with cursor %s, got %s %v", want.id, want.cursor, method, params)
		}
	}

	// Failed polls are reported and back off; a success restores the interval.
	events.fail(2)
	sleeper.tick(t, pollInterval)
	if method, params = client.next(); method != "notifications/events/error" || strings.Contains(mcpTestJSON(t, params), mcpRemoteTestToken) {
		t.Fatal(method, params)
	}
	sleeper.tick(t, time.Duration(mcpEventsPollMs)*time.Millisecond)
	if method, _ = client.next(); method != "notifications/events/error" {
		t.Fatal(method)
	}
	events.add("run-c")
	sleeper.tick(t, 2*time.Duration(mcpEventsPollMs)*time.Millisecond)
	if method, params = client.next(); method != "notifications/events/event" || params["eventId"] != "run-c" || params["cursor"] != "3" {
		t.Fatal(method, params)
	}
	polls := events.pollCount()

	// Unsubscribing stops the polling.
	client.send(nil, "notifications/cancelled", map[string]any{"requestId": 7})
	sleeper.waitStopped(t)
	client.send(float64(8), "ping", map[string]any{})
	if method, _ = client.next(); method != "response" {
		t.Fatal("a cancelled stream delivered", method)
	}
	if got := events.pollCount(); got != polls {
		t.Fatalf("a cancelled stream polled %d more times", got-polls)
	}

	// So does disconnecting.
	client.send(float64(9), "events/stream", map[string]any{"name": "run.completed"})
	if method, _ = client.next(); method != "notifications/events/active" {
		t.Fatal(method)
	}
	if err := client.conn.Close(); err != nil {
		t.Fatal(err)
	}
	sleeper.waitStopped(t)
}

func TestMCPRemotePushResumesFromCursor(t *testing.T) {
	remote, events := newMCPEventsRemote(t)
	test := newMCPConnectorTestWith(t, mcpConnectorSetup{org: "acme", remote: remote})
	newMCPTestSleeper(test.connector)
	client := test.streamConnection(t)
	events.add("run-a")
	events.add("run-b")

	client.send(float64(1), "events/stream", map[string]any{"name": "run.completed", "cursor": "1"})
	if method, params := client.next(); method != "notifications/events/active" || params["cursor"] != "1" {
		t.Fatal(method, params)
	}
	if method, params := client.next(); method != "notifications/events/event" || params["eventId"] != "run-b" || params["cursor"] != "2" {
		t.Fatal("a stream that resumes must deliver what followed the cursor first, got", method, params)
	}
}

func TestMCPRemotePollDelay(t *testing.T) {
	base := time.Duration(mcpEventsPollMs) * time.Millisecond
	for _, tt := range []struct {
		failures, nextPollMs int
		want                 time.Duration
	}{
		{0, 0, base},
		{0, 2000, 2 * time.Second},
		{0, 10, mcpRemotePollMin},
		{0, 3_600_000, mcpRemotePollMax},
		{1, 2000, base},
		{2, 2000, 2 * base},
		{3, 0, 4 * base},
		{7, 0, mcpRemoteBackoffMax},
		{1000, 0, mcpRemoteBackoffMax},
	} {
		if got := mcpRemotePollDelay(tt.failures, tt.nextPollMs); got != tt.want {
			t.Errorf("failures %d, nextPollMs %d: got %v, want %v", tt.failures, tt.nextPollMs, got, tt.want)
		}
	}
}

func mcpTestJSON(t *testing.T, value any) string {
	t.Helper()
	raw, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}
