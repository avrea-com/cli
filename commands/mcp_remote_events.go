package commands

import (
	"context"
	"encoding/json"
	"slices"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// The connector relays the remote's events/list and events/poll, and serves
// push delivery (events/stream) itself by polling the remote, which can be
// stateless and so offer poll only.

const (
	// Bounds on the interval the remote asks for between polls.
	mcpRemotePollMin = time.Second
	mcpRemotePollMax = time.Minute
	// After failed polls the interval doubles from the default up to this.
	mcpRemoteBackoffMax = 5 * time.Minute
	// Bounds the events/list pages read to learn an event type's arguments.
	mcpRemoteEventPages = 10
)

// mcpRawParams and mcpRawResult carry events requests and results through
// the connector with the fields it does not read intact.
type mcpRawParams struct {
	mcp.ParamsBase
	fields map[string]json.RawMessage
}

func (p *mcpRawParams) UnmarshalJSON(data []byte) (err error) {
	p.fields, err = mcpSplitMeta(data, &p.Meta)
	return err
}

func (p *mcpRawParams) MarshalJSON() ([]byte, error) { return mcpJoinMeta(p.fields, p.Meta) }

type mcpRawResult struct {
	mcp.ResultBase
	fields map[string]json.RawMessage
}

func (r *mcpRawResult) UnmarshalJSON(data []byte) (err error) {
	r.fields, err = mcpSplitMeta(data, &r.Meta)
	return err
}

func (r *mcpRawResult) MarshalJSON() ([]byte, error) { return mcpJoinMeta(r.fields, r.Meta) }

func mcpSplitMeta(data []byte, meta *mcp.Meta) (map[string]json.RawMessage, error) {
	fields := map[string]json.RawMessage{}
	if err := json.Unmarshal(data, &fields); err != nil {
		return nil, err
	}
	if raw, ok := fields["_meta"]; ok {
		delete(fields, "_meta")
		if err := json.Unmarshal(raw, meta); err != nil {
			return nil, err
		}
	}
	return fields, nil
}

func mcpJoinMeta(fields map[string]json.RawMessage, meta mcp.Meta) ([]byte, error) {
	out := make(map[string]any, len(fields)+1)
	for key, value := range fields {
		out[key] = value
	}
	if len(meta) > 0 {
		out["_meta"] = meta
	}
	return json.Marshal(out)
}

func (c *mcpConnector) addEvents(server *mcp.Server) error {
	if err := mcp.AddReceivingCustomMethod(server, "events/list",
		func(ctx context.Context, _ *mcp.ServerSession, params *mcpRawParams) (*mcpRawResult, error) {
			result, err := c.call(ctx, "events/list", params)
			if err != nil {
				return nil, err
			}
			_, err = c.learnEvents(result)
			return result, err
		}); err != nil {
		return err
	}
	return mcp.AddReceivingCustomMethod(server, "events/poll",
		func(ctx context.Context, session *mcp.ServerSession, params *mcpRawParams) (*mcpRawResult, error) {
			if err := c.fillEvent(ctx, c.workdir(ctx, session), params); err != nil {
				return nil, err
			}
			return c.call(ctx, "events/poll", params)
		})
}

// call sends one events request to the remote.
func (c *mcpConnector) call(ctx context.Context, method string, params *mcpRawParams) (*mcpRawResult, error) {
	fields := map[string]json.RawMessage{}
	if params != nil && params.fields != nil {
		fields = params.fields
	}
	out := &mcpRawParams{fields: fields}
	if params != nil {
		out.Meta = mcpRelayMeta(params.Meta)
	}
	var result *mcpRawResult
	err := c.do(ctx, func(session *mcp.ClientSession) error {
		var err error
		result, err = mcp.CallCustomMethod[*mcpRawParams, *mcpRawResult](ctx, session, method, out)
		return err
	})
	if err != nil {
		return nil, c.failure(ctx, err)
	}
	return result, nil
}

// learnEvents records which arguments each listed event type takes, and adds
// push delivery to the types the remote delivers by poll, since the
// connector serves push from poll. It returns the page's next cursor.
func (c *mcpConnector) learnEvents(result *mcpRawResult) (string, error) {
	var events []map[string]any
	if raw, ok := result.fields["events"]; ok {
		if err := json.Unmarshal(raw, &events); err != nil {
			return "", err
		}
	}
	c.eventsMu.Lock()
	for _, event := range events {
		name, _ := event["name"].(string)
		var schema struct {
			Properties map[string]json.RawMessage `json:"properties"`
		}
		raw, _ := json.Marshal(event["inputSchema"])
		_ = json.Unmarshal(raw, &schema)
		c.eventFill[name] = mcpFillFor(schema.Properties)
		delivery, _ := event["delivery"].([]any)
		if slices.Contains(delivery, any("poll")) && !slices.Contains(delivery, any("push")) {
			event["delivery"] = append(delivery, "push")
		}
	}
	c.eventsMu.Unlock()
	if events != nil {
		raw, err := json.Marshal(events)
		if err != nil {
			return "", err
		}
		result.fields["events"] = raw
	}
	var next string
	_ = json.Unmarshal(result.fields["nextCursor"], &next)
	return next, nil
}

// eventArguments returns which arguments to fill for an event type, listing
// the remote's types when the local client subscribes without listing first.
func (c *mcpConnector) eventArguments(ctx context.Context, name string) mcpFill {
	lookup := func() (mcpFill, bool) {
		c.eventsMu.Lock()
		defer c.eventsMu.Unlock()
		fill, ok := c.eventFill[name]
		return fill, ok
	}
	if fill, ok := lookup(); ok {
		return fill
	}
	params := &mcpRawParams{fields: map[string]json.RawMessage{}}
	for range mcpRemoteEventPages {
		result, err := c.call(ctx, "events/list", params)
		if err != nil {
			return mcpFill{}
		}
		next, err := c.learnEvents(result)
		if fill, ok := lookup(); ok || err != nil || next == "" {
			return fill
		}
		params.fields["cursor"], _ = json.Marshal(next)
	}
	return mcpFill{}
}

// fillEvent fills a subscription's arguments the way fill does a tool's.
func (c *mcpConnector) fillEvent(ctx context.Context, wd mcpWorkdir, params *mcpRawParams) error {
	if params.fields == nil {
		params.fields = map[string]json.RawMessage{}
	}
	var name string
	_ = json.Unmarshal(params.fields["name"], &name)
	if name == "" {
		return nil // The remote refuses it.
	}
	arguments, err := c.fill(ctx, wd, params.fields["arguments"], c.eventArguments(ctx, name))
	if err != nil {
		return err
	}
	if len(arguments) > 0 {
		params.fields["arguments"] = arguments
	}
	return nil
}

func (c *mcpConnector) eventSource() mcpEventSource {
	return mcpEventSource{
		poll: c.pollRemote,
		wait: func(ctx context.Context, failures, nextPollMs int) bool {
			return c.sleep(ctx, mcpRemotePollDelay(failures, nextPollMs))
		},
		now: c.d.Now,
	}
}

// pollRemote is one look at the remote for a push stream.
func (c *mcpConnector) pollRemote(ctx context.Context, sub mcpEventsSubscription) (*mcpEventsPollResult, error) {
	start := sub.Cursor
	sub.Meta, sub.HeartbeatMs = nil, 0
	raw, err := json.Marshal(sub)
	if err != nil {
		return nil, err
	}
	params := &mcpRawParams{}
	if err = json.Unmarshal(raw, params); err != nil {
		return nil, err
	}
	if err = c.fillEvent(ctx, c.workdir(ctx, nil), params); err != nil {
		return nil, err
	}
	answer, err := c.call(ctx, "events/poll", params)
	if err != nil {
		return nil, err
	}
	if raw, err = answer.MarshalJSON(); err != nil {
		return nil, err
	}
	var result mcpEventsPollResult
	if err = json.Unmarshal(raw, &result); err != nil {
		return nil, err
	}
	// A poll has one cursor, after its last event. An earlier event gets the
	// cursor the poll started from: resuming there delivers it again, under
	// the same event ID, instead of skipping the events after it.
	for i := range result.Events {
		if result.Events[i].Cursor != nil {
			continue
		}
		position := result.Cursor
		if i < len(result.Events)-1 && start != nil {
			position = *start
		}
		result.Events[i].Cursor = &position
	}
	return &result, nil
}

// mcpRemotePollDelay is the wait before the next poll of the remote: the
// interval it asked for, within bounds, or after failures a backoff that
// doubles from the default interval.
func mcpRemotePollDelay(failures, nextPollMs int) time.Duration {
	base := time.Duration(mcpEventsPollMs) * time.Millisecond
	if failures > 0 {
		return min(base<<min(failures-1, 10), mcpRemoteBackoffMax)
	}
	if nextPollMs <= 0 {
		return base
	}
	return min(max(time.Duration(nextPollMs)*time.Millisecond, mcpRemotePollMin), mcpRemotePollMax)
}

func mcpSleep(ctx context.Context, delay time.Duration) bool {
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-timer.C:
		return true
	case <-ctx.Done():
		return false
	}
}
