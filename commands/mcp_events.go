package commands

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Prototype of the MCP Events extension, poll and push delivery.
// https://github.com/modelcontextprotocol/ext-events/blob/main/specification/beta/events/events.mdx
//
// The event source is a stand-in: there is no event feed in the API yet, so
// run.completed is derived by listing recent runs and comparing updated_at
// with the cursor. It misses a run that completes after 100 newer runs were
// created, and reports truncated when it cannot tell.

const (
	mcpEventsExtension     = "io.modelcontextprotocol/events"
	mcpSubscriptionIDKey   = "io.modelcontextprotocol/subscriptionId"
	mcpEventRunCompleted   = "run.completed"
	mcpEventsPollMs        = 5000
	mcpEventsHeartbeatMs   = 30000
	mcpEventsDefaultEvents = 50
	mcpEventsRunPage       = 100

	// NotFound, one of the error codes the extension allocates.
	mcpCodeNotFound = -32023
)

type mcpEventType struct {
	Name          string         `json:"name"`
	Description   string         `json:"description"`
	Delivery      []string       `json:"delivery"`
	InputSchema   map[string]any `json:"inputSchema"`
	PayloadSchema map[string]any `json:"payloadSchema"`
}

type mcpEventOccurrence struct {
	EventID   string         `json:"eventId"`
	Name      string         `json:"name"`
	Timestamp string         `json:"timestamp"`
	Data      map[string]any `json:"data"`
	// Cursor is the position after this event. Push carries it per event; poll
	// carries one for the whole response.
	Cursor *string  `json:"cursor,omitempty"`
	Meta   mcp.Meta `json:"_meta,omitempty"`
}

type mcpEventsListParams struct {
	mcp.ParamsBase
	Cursor string `json:"cursor,omitempty"`
}

type mcpEventsListResult struct {
	mcp.ResultBase
	ResultType string         `json:"resultType"`
	Events     []mcpEventType `json:"events"`
}

type mcpEventsSubscription struct {
	mcp.ParamsBase
	Name        string         `json:"name"`
	Arguments   map[string]any `json:"arguments,omitempty"`
	Cursor      *string        `json:"cursor,omitempty"`
	MaxAgeMs    int64          `json:"maxAgeMs,omitempty"`
	MaxEvents   int            `json:"maxEvents,omitempty"`
	HeartbeatMs int64          `json:"heartbeatMs,omitempty"`
}

type mcpEventsPollResult struct {
	mcp.ResultBase
	ResultType string               `json:"resultType"`
	Events     []mcpEventOccurrence `json:"events"`
	Cursor     string               `json:"cursor"`
	Truncated  bool                 `json:"truncated"`
	HasMore    bool                 `json:"hasMore"`
	NextPollMs int                  `json:"nextPollMs"`
}

// mcpRunCursor is a position in the stand-in source: the newest updated_at
// already delivered, and the events delivered at exactly that time.
type mcpRunCursor struct {
	Time time.Time `json:"t"`
	Seen []string  `json:"seen,omitempty"`
}

func (c mcpRunCursor) encode() string {
	data, _ := json.Marshal(c)
	return base64.RawURLEncoding.EncodeToString(data)
}

func mcpEventError(code int64, message string, data map[string]any) error {
	raw, _ := json.Marshal(data)
	return &jsonrpc.Error{Code: code, Message: message, Data: raw}
}

func mcpEventTypes() []mcpEventType {
	text := map[string]any{"type": "string"}
	return []mcpEventType{{
		Name:        mcpEventRunCompleted,
		Description: "A workflow run finished. The payload identifies the run; call diagnose_run for why it failed.",
		Delivery:    []string{"poll", "push"},
		InputSchema: map[string]any{"type": "object", "additionalProperties": false, "properties": map[string]any{
			"organization": map[string]any{"type": "string", "description": "Organization slug or ID. Defaults to the one get_context reports."},
			"repository":   map[string]any{"type": "string", "description": "Only runs in this repository, as owner/name."},
			"branch":       map[string]any{"type": "string", "description": "Only runs on this branch."},
			"workflow":     map[string]any{"type": "string", "description": "Only runs of the workflow with this name."},
			"conclusion":   map[string]any{"type": "array", "items": text, "description": "Only these conclusions, for example failure."},
		}},
		PayloadSchema: map[string]any{"type": "object", "properties": map[string]any{
			"run_id": text, "attempt": map[string]any{"type": "integer"}, "repository": text, "workflow": text, "branch": text,
			"head_sha": text, "conclusion": text, "duration_seconds": map[string]any{"type": "number"},
		}},
	}}
}

// mcpEventFilter is the validated arguments of a run.completed subscription.
type mcpEventFilter struct {
	organization, repository, branch, workflow string
	conclusions                                []string
}

func mcpParseEventFilter(sub mcpEventsSubscription) (mcpEventFilter, error) {
	var filter mcpEventFilter
	if sub.Name != mcpEventRunCompleted {
		return filter, mcpEventError(mcpCodeNotFound, "NotFound", map[string]any{"kind": "event"})
	}
	invalid := func(key string) error {
		return mcpEventError(jsonrpc.CodeInvalidParams, "InvalidParams", map[string]any{"argument": key})
	}
	for key, value := range sub.Arguments {
		text, isText := value.(string)
		switch key {
		case "organization":
			filter.organization = text
		case "repository":
			filter.repository = text
		case "branch":
			filter.branch = text
		case "workflow":
			filter.workflow = text
		case "conclusion":
			items, ok := value.([]any)
			if !ok {
				return filter, invalid(key)
			}
			for _, item := range items {
				conclusion, ok := item.(string)
				if !ok {
					return filter, invalid(key)
				}
				filter.conclusions = append(filter.conclusions, conclusion)
			}
			continue
		default:
			return filter, invalid(key)
		}
		if !isText {
			return filter, invalid(key)
		}
	}
	return filter, nil
}

func (f mcpEventFilter) matches(run map[string]any) bool {
	repository, _ := run["repository"].(map[string]any)
	return (f.repository == "" || strings.EqualFold(fieldText(repository, "full_name"), f.repository)) &&
		(f.branch == "" || fieldText(run, "head_branch") == f.branch) &&
		(f.workflow == "" || fieldText(run, "workflow_name") == f.workflow) &&
		(len(f.conclusions) == 0 || slices.Contains(f.conclusions, fieldText(run, "conclusion")))
}

// pollEvents answers one events/poll: the runs that completed after the
// cursor, oldest first, each with the cursor that follows it.
func (s *mcpState) pollEvents(ctx context.Context, sub mcpEventsSubscription) (*mcpEventsPollResult, error) {
	filter, err := mcpParseEventFilter(sub)
	if err != nil {
		return nil, err
	}
	var out, stderr bytes.Buffer
	d := mcpDeps(s.d, &out, &stderr)
	cfg, _, api, err := d.load()
	if err != nil {
		return nil, err
	}
	if err = authenticated(cfg); err != nil {
		return nil, err
	}
	orgID, err := resolveOrg(ctx, d, cfg, api, s.organization(ctx, filter.organization))
	if err != nil {
		return nil, err
	}
	page, err := api.Runs(ctx, orgID, url.Values{"limit": {fmt.Sprint(mcpEventsRunPage)}, "order": {"created_at.desc"}})
	if err != nil {
		return nil, apiError(cfg, err, "list workflow runs")
	}
	type completed struct {
		at  time.Time
		id  string
		run map[string]any
	}
	var runs []completed
	for _, run := range page.Items {
		at, err := time.Parse(time.RFC3339, fieldText(run, "updated_at"))
		if err != nil || fieldText(run, "status") != "completed" {
			continue
		}
		runs = append(runs, completed{at, fieldText(run, "run_id") + ":" + fieldText(run, "run_attempt"), run})
	}
	sort.SliceStable(runs, func(i, j int) bool { return runs[i].at.Before(runs[j].at) })

	result := &mcpEventsPollResult{ResultType: "complete", Events: []mcpEventOccurrence{}, NextPollMs: mcpEventsPollMs}
	var cursor mcpRunCursor
	if sub.Cursor == nil || *sub.Cursor == "" {
		// Start from now: everything already completed counts as delivered. The
		// newest change seen is the position, so the local clock does not matter.
		cursor.Time = d.Now().UTC()
		if len(runs) > 0 {
			cursor.Time = runs[len(runs)-1].at
		}
		for _, run := range runs {
			if run.at.Equal(cursor.Time) {
				cursor.Seen = append(cursor.Seen, run.id)
			}
		}
		result.Cursor = cursor.encode()
		return result, nil
	}
	data, err := base64.RawURLEncoding.DecodeString(*sub.Cursor)
	if err == nil {
		err = json.Unmarshal(data, &cursor)
	}
	if err != nil || cursor.Time.IsZero() {
		return nil, mcpEventError(jsonrpc.CodeInvalidParams, "InvalidParams", map[string]any{"argument": "cursor"})
	}
	if floor := d.Now().Add(-time.Duration(sub.MaxAgeMs) * time.Millisecond); sub.MaxAgeMs > 0 && floor.After(cursor.Time) {
		cursor, result.Truncated = mcpRunCursor{Time: floor.UTC()}, true
	}
	// A full page that is all newer than the cursor may hide older changes.
	if len(page.Items) == mcpEventsRunPage && len(runs) > 0 && runs[0].at.After(cursor.Time) {
		result.Truncated = true
	}
	limit := sub.MaxEvents
	if limit < 1 {
		limit = mcpEventsDefaultEvents
	}
	for _, run := range runs {
		if run.at.Before(cursor.Time) || (run.at.Equal(cursor.Time) && slices.Contains(cursor.Seen, run.id)) {
			continue
		}
		if len(result.Events) == limit {
			result.HasMore = true
			break
		}
		if run.at.After(cursor.Time) {
			cursor = mcpRunCursor{Time: run.at}
		}
		cursor.Seen = append(cursor.Seen, run.id)
		if !filter.matches(run.run) {
			continue
		}
		repository, _ := run.run["repository"].(map[string]any)
		position := cursor.encode()
		result.Events = append(result.Events, mcpEventOccurrence{
			EventID: run.id, Name: mcpEventRunCompleted, Timestamp: run.at.Format(time.RFC3339), Cursor: &position,
			Data: map[string]any{
				"run_id": fieldText(run.run, "run_id"), "attempt": int(metricNumber(run.run["run_attempt"])),
				"repository": fieldText(repository, "full_name"), "workflow": fieldText(run.run, "workflow_name"),
				"branch": fieldText(run.run, "head_branch"), "head_sha": fieldText(run.run, "head_sha"),
				"conclusion": fieldText(run.run, "conclusion"), "duration_seconds": metricNumber(run.run["duration_seconds"]),
			},
		})
	}
	result.Cursor = cursor.encode()
	return result, nil
}

// addEvents registers events/list and events/poll. The SDK has no Events
// support, but it accepts handlers for methods it does not know.
func (s *mcpState) addEvents(server *mcp.Server) error {
	if err := mcp.AddReceivingCustomMethod(server, "events/list",
		func(context.Context, *mcp.ServerSession, *mcpEventsListParams) (*mcpEventsListResult, error) {
			return &mcpEventsListResult{ResultType: "complete", Events: mcpEventTypes()}, nil
		}); err != nil {
		return err
	}
	return mcp.AddReceivingCustomMethod(server, "events/poll",
		func(ctx context.Context, _ *mcp.ServerSession, sub *mcpEventsSubscription) (*mcpEventsPollResult, error) {
			result, err := s.pollEvents(ctx, *sub)
			if err != nil {
				return nil, err
			}
			for i := range result.Events {
				result.Events[i].Cursor = nil
			}
			return result, nil
		})
}

// mcpEventSource is what a push stream reads from: the local stand-in, or in
// connector mode the remote server's events/poll.
type mcpEventSource struct {
	poll func(context.Context, mcpEventsSubscription) (*mcpEventsPollResult, error)
	// wait blocks until the next poll is due. failures counts the polls that
	// failed in a row, and nextPollMs is what the last successful one asked
	// for. It reports false when ctx ends.
	wait func(ctx context.Context, failures, nextPollMs int) bool
	now  func() time.Time
}

func (s *mcpState) eventSource() mcpEventSource {
	return mcpEventSource{
		poll: s.pollEvents,
		wait: func(ctx context.Context, _, _ int) bool { return s.waitForPoll(ctx) },
		now:  s.d.Now,
	}
}

// mcpEventTransport serves events/stream beside the SDK. The SDK cannot send
// a notification it does not define, and a handler cannot see its request ID,
// so stream requests are taken off the connection before the SDK reads them
// and answered by writing to the connection directly.
type mcpEventTransport struct {
	mcp.Transport
	source mcpEventSource
}

func (t *mcpEventTransport) Connect(ctx context.Context) (mcp.Connection, error) {
	conn, err := t.Transport.Connect(ctx)
	if err != nil {
		return nil, err
	}
	base, stop := context.WithCancel(context.WithoutCancel(ctx))
	return &mcpEventConn{Connection: conn, source: t.source, base: base, stop: stop, streams: map[any]context.CancelFunc{}}, nil
}

type mcpEventConn struct {
	mcp.Connection
	source mcpEventSource
	base   context.Context
	stop   context.CancelFunc

	mu      sync.Mutex
	streams map[any]context.CancelFunc
}

func (c *mcpEventConn) Read(ctx context.Context) (jsonrpc.Message, error) {
	for {
		message, err := c.Connection.Read(ctx)
		if err != nil {
			return message, err
		}
		request, ok := message.(*jsonrpc.Request)
		if !ok {
			return message, nil
		}
		switch {
		case request.Method == "events/stream" && request.ID.IsValid():
			streamCtx, cancel := context.WithCancel(c.base)
			c.mu.Lock()
			c.streams[request.ID.Raw()] = cancel
			c.mu.Unlock()
			go c.stream(streamCtx, request) //nolint:contextcheck // A stream outlives the Read call that started it.
		case request.Method == "notifications/cancelled":
			var params struct {
				RequestID any `json:"requestId"`
			}
			_ = json.Unmarshal(request.Params, &params)
			id, _ := jsonrpc.MakeID(params.RequestID)
			c.mu.Lock()
			cancel, ok := c.streams[id.Raw()]
			delete(c.streams, id.Raw())
			c.mu.Unlock()
			if !ok {
				return message, nil
			}
			cancel()
		default:
			return message, nil
		}
	}
}

func (c *mcpEventConn) Close() error {
	c.stop()
	return c.Connection.Close()
}

func (c *mcpEventConn) notify(ctx context.Context, id jsonrpc.ID, method string, params map[string]any) error {
	params["_meta"] = map[string]any{mcpSubscriptionIDKey: id.Raw()}
	raw, err := json.Marshal(params)
	if err != nil {
		return err
	}
	return c.Write(ctx, &jsonrpc.Request{Method: method, Params: raw})
}

// stream runs one push subscription until the client cancels it or
// disconnects. A cancelled stream gets no final response, as the
// specification expects on stdio.
func (c *mcpEventConn) stream(ctx context.Context, request *jsonrpc.Request) {
	defer func() {
		c.mu.Lock()
		delete(c.streams, request.ID.Raw())
		c.mu.Unlock()
	}()
	var sub mcpEventsSubscription
	err := json.Unmarshal(request.Params, &sub)
	if err != nil {
		err = mcpEventError(jsonrpc.CodeInvalidParams, "InvalidParams", nil)
	}
	var first *mcpEventsPollResult
	if err == nil {
		first, err = c.source.poll(ctx, sub)
	}
	if err != nil {
		_ = c.Write(ctx, &jsonrpc.Response{ID: request.ID, Error: mcpWireError(err)})
		return
	}
	heartbeat := time.Duration(max(sub.HeartbeatMs, mcpEventsHeartbeatMs)) * time.Millisecond
	now := c.source.now
	last := now()
	resumed := sub.Cursor != nil && *sub.Cursor != ""
	cursor := first.Cursor
	if resumed {
		// The client resumes from its own cursor; events after it follow.
		cursor = *sub.Cursor
	}
	if c.notify(ctx, request.ID, "notifications/events/active", map[string]any{
		"cursor": cursor, "truncated": first.Truncated, "heartbeatMs": heartbeat.Milliseconds(),
	}) != nil {
		return
	}
	// deliver sends one poll's events and, when it had none for a heartbeat
	// interval, a heartbeat. It reports whether to poll again without waiting.
	deliver := func(result *mcpEventsPollResult) (more, ok bool) {
		for _, event := range result.Events {
			data, _ := json.Marshal(event)
			var params map[string]any
			_ = json.Unmarshal(data, &params)
			// Taken before the write, so the heartbeat interval counts from a
			// point the client cannot overtake by reading the event.
			last = now()
			if c.notify(ctx, request.ID, "notifications/events/event", params) != nil {
				return false, false
			}
		}
		cursor = result.Cursor
		if len(result.Events) == 0 && now().Sub(last) >= heartbeat {
			last = now()
			if c.notify(ctx, request.ID, "notifications/events/heartbeat", map[string]any{"cursor": cursor}) != nil {
				return false, false
			}
		}
		// A page without events cannot advance, so it never skips the wait.
		return result.HasMore && len(result.Events) > 0, true
	}
	more, failures, nextPollMs := false, 0, first.NextPollMs
	var ok bool
	if resumed {
		// Otherwise the first poll only fixed the starting position.
		if more, ok = deliver(first); !ok {
			return
		}
	}
	for {
		if !more && !c.source.wait(ctx, failures, nextPollMs) {
			return
		}
		sub.Cursor = &cursor
		result, err := c.source.poll(ctx, sub)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			failures, more = failures+1, false
			wire := mcpWireError(err)
			last = now()
			_ = c.notify(ctx, request.ID, "notifications/events/error", map[string]any{"error": map[string]any{"code": wire.Code, "message": wire.Message}})
			continue
		}
		failures, nextPollMs = 0, result.NextPollMs
		if more, ok = deliver(result); !ok {
			return
		}
	}
}

// waitForPoll blocks until the next look at the source is due.
func (s *mcpState) waitForPoll(ctx context.Context) bool {
	if s.pollTick != nil {
		select {
		case <-s.pollTick:
			return true
		case <-ctx.Done():
			return false
		}
	}
	return mcpSleep(ctx, mcpEventsPollMs*time.Millisecond)
}

func mcpWireError(err error) *jsonrpc.Error {
	var wire *jsonrpc.Error
	if errors.As(err, &wire) {
		return wire
	}
	return &jsonrpc.Error{Code: jsonrpc.CodeInternalError, Message: err.Error()}
}
