package commands

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/avrea-com/cli/config"
	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// mcpEventFixture is a fake runs API whose runs and clock a test changes.
type mcpEventFixture struct {
	mu   sync.Mutex
	runs []map[string]any
	now  time.Time
}

func (f *mcpEventFixture) complete(id, conclusion string, at time.Time) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.runs = append(f.runs, map[string]any{
		"run_id": id, "run_attempt": 1, "status": "completed", "conclusion": conclusion, "updated_at": at.Format(time.RFC3339),
		"head_branch": "main", "workflow_name": "CI", "repository": map[string]any{"full_name": "acme/web"},
	})
}

func (f *mcpEventFixture) advance(by time.Duration) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.now = f.now.Add(by)
}

// mcpEventServer starts a server with events enabled over an in-memory
// transport and returns the client end of it.
func mcpEventServer(t *testing.T) (*mcpEventFixture, *mcpState, mcp.Transport) {
	t.Helper()
	fixture := &mcpEventFixture{now: time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)}
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fixture.mu.Lock()
		defer fixture.mu.Unlock()
		_ = json.NewEncoder(w).Encode(map[string]any{"data": fixture.runs, "pagination": map[string]any{}})
	}))
	t.Cleanup(api.Close)
	d, _, _ := testDeps(t)
	d.GitRemote = func(context.Context) (string, error) { return "", nil }
	d.LoadConfig = func() (config.Config, error) {
		return config.Config{Host: api.URL, Token: "private-token", Org: mcpTestOrg}, nil
	}
	d.Now = func() time.Time {
		fixture.mu.Lock()
		defer fixture.mu.Unlock()
		return fixture.now
	}
	server, state := newMCPServer(d.defaults(), true)
	state.pollTick = make(chan struct{})
	serverSide, clientSide := mcp.NewInMemoryTransports()
	session, err := server.Connect(t.Context(), &mcpEventTransport{Transport: serverSide, source: state.eventSource()}, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = session.Close() })
	return fixture, state, clientSide
}

func TestMCPEventsPollResumesFromCursor(t *testing.T) {
	fixture, _, transport := mcpEventServer(t)
	start := fixture.now
	fixture.complete("run-old", "failure", start.Add(-time.Minute))

	client := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "0"}, nil)
	for _, method := range []string{"events/list", "events/poll"} {
		var err error
		if method == "events/list" {
			err = mcp.AddSendingCustomMethod[*mcpEventsListParams, *mcpEventsListResult](client, method)
		} else {
			err = mcp.AddSendingCustomMethod[*mcpEventsSubscription, *mcpEventsPollResult](client, method)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	session, err := client.Connect(t.Context(), transport, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = session.Close() })
	if _, ok := session.InitializeResult().Capabilities.Extensions[mcpEventsExtension]; !ok {
		t.Error("the server must advertise the events extension")
	}
	listed, err := mcp.CallCustomMethod[*mcpEventsListParams, *mcpEventsListResult](t.Context(), session, "events/list", &mcpEventsListParams{})
	if err != nil || len(listed.Events) != 1 || listed.Events[0].Name != "run.completed" {
		t.Fatal(err, listed)
	}
	poll := func(cursor *string, arguments map[string]any) *mcpEventsPollResult {
		t.Helper()
		result, err := mcp.CallCustomMethod[*mcpEventsSubscription, *mcpEventsPollResult](t.Context(), session, "events/poll",
			&mcpEventsSubscription{Name: "run.completed", Arguments: arguments, Cursor: cursor})
		if err != nil {
			t.Fatal(err)
		}
		return result
	}

	// A first poll starts from now: the run that already completed is not an event.
	first := poll(nil, nil)
	if len(first.Events) != 0 || first.Cursor == "" || first.NextPollMs < 1000 {
		t.Fatal(first)
	}
	fixture.complete("run-a", "success", start.Add(time.Minute))
	fixture.complete("run-b", "failure", start.Add(time.Minute))
	second := poll(&first.Cursor, nil)
	if len(second.Events) != 2 || second.Events[0].EventID != "run-a:1" || second.Events[1].Data["conclusion"] != "failure" || second.Events[0].Cursor != nil {
		t.Fatal(second.Events)
	}
	if again := poll(&second.Cursor, nil); len(again.Events) != 0 || again.Truncated {
		t.Fatal("the new cursor must not repeat events", again.Events)
	}
	// A client that crashed before saving the cursor gets the same event IDs again.
	if replay := poll(&first.Cursor, nil); len(replay.Events) != 2 || replay.Events[1].EventID != "run-b:1" {
		t.Fatal(replay.Events)
	}
	if failed := poll(&first.Cursor, map[string]any{"conclusion": []any{"failure"}}); len(failed.Events) != 1 || failed.Events[0].EventID != "run-b:1" {
		t.Fatal(failed.Events)
	}

	_, err = mcp.CallCustomMethod[*mcpEventsSubscription, *mcpEventsPollResult](t.Context(), session, "events/poll", &mcpEventsSubscription{Name: "deploy.finished"})
	var wire *jsonrpc.Error
	if !errors.As(err, &wire) || wire.Code != mcpCodeNotFound {
		t.Fatal("an unknown event name must be NotFound, got", err)
	}
}

func TestMCPEventsStreamDeliversUntilCancelled(t *testing.T) {
	fixture, state, transport := mcpEventServer(t)
	start := fixture.now
	conn, err := transport.Connect(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	send := func(id any, method string, params map[string]any) {
		t.Helper()
		raw, _ := json.Marshal(params)
		request := &jsonrpc.Request{Method: method, Params: raw}
		if id != nil {
			request.ID, _ = jsonrpc.MakeID(id)
		}
		if err := conn.Write(t.Context(), request); err != nil {
			t.Fatal(err)
		}
	}
	// next returns the method and params of the next message from the server.
	next := func() (string, map[string]any) {
		t.Helper()
		message, err := conn.Read(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		request, ok := message.(*jsonrpc.Request)
		if !ok {
			return "response", nil
		}
		var params map[string]any
		_ = json.Unmarshal(request.Params, &params)
		return request.Method, params
	}
	tick := func() {
		t.Helper()
		select {
		case state.pollTick <- struct{}{}:
		case <-t.Context().Done():
			t.Fatal("the stream stopped polling")
		}
	}

	send(float64(7), "events/stream", map[string]any{"name": "run.completed", "arguments": map[string]any{"repository": "acme/web"}})
	method, params := next()
	meta, _ := params["_meta"].(map[string]any)
	if method != "notifications/events/active" || meta[mcpSubscriptionIDKey] != float64(7) || params["heartbeatMs"] != float64(mcpEventsHeartbeatMs) || params["cursor"] == "" {
		t.Fatal(method, params)
	}

	fixture.complete("run-a", "failure", start.Add(time.Minute))
	tick()
	method, params = next()
	meta, _ = params["_meta"].(map[string]any)
	if method != "notifications/events/event" || params["eventId"] != "run-a:1" || params["cursor"] == nil || meta[mcpSubscriptionIDKey] != float64(7) {
		t.Fatal(method, params)
	}

	// With nothing to deliver for a heartbeat interval, the cursor still moves.
	// Regression: the stream used to read the clock after writing the event, so
	// this advance could land first and the heartbeat never came.
	fixture.advance(mcpEventsHeartbeatMs * time.Millisecond)
	tick()
	if method, params = next(); method != "notifications/events/heartbeat" || params["cursor"] == nil {
		t.Fatal(method, params)
	}

	// After cancellation the next message is the answer to an ordinary request,
	// not an event for a run that completed later.
	send(nil, "notifications/cancelled", map[string]any{"requestId": 7})
	fixture.complete("run-b", "failure", start.Add(2*time.Minute))
	send(float64(8), "tools/list", map[string]any{})
	if method, _ = next(); method != "response" {
		t.Fatal("a cancelled stream delivered", method)
	}

	send(float64(9), "events/stream", map[string]any{"name": "deploy.finished"})
	message, err := conn.Read(t.Context())
	response, _ := message.(*jsonrpc.Response)
	var wire *jsonrpc.Error
	if err != nil || response == nil || !errors.As(response.Error, &wire) || wire.Code != mcpCodeNotFound {
		t.Fatal("an unknown event name must be refused without opening a stream", err, message)
	}
}
