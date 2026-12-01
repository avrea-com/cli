package client

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// SubmitAvreaCIRerun carries its durable key in the request body, as the API requires.
func (c *Client) SubmitAvreaCIRerun(ctx context.Context, path string, body map[string]any) (map[string]any, error) {
	content, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	return c.submitAvreaCIRequest(ctx, path, content)
}

// DispatchAvreaCIWorkflow outlasts the 45 seconds the API may hold an Avrea CI
// dispatch. A request that repeats key returns the first one's receipt.
func (c *Client) DispatchAvreaCIWorkflow(ctx context.Context, org, repo, workflow, ref, key string, inputs map[string]string) (map[string]any, error) {
	request := map[string]any{"workflow": workflow, "ref": ref, "invocation_key": key}
	if len(inputs) > 0 {
		request["inputs"] = inputs
	}
	content, err := json.Marshal(request)
	if err != nil {
		return nil, err
	}
	body, err := c.submitAvreaCIRequest(ctx, "/orgs/"+url.PathEscape(org)+"/repos/"+url.PathEscape(repo)+"/dispatch-workflow", content)
	if err != nil {
		return nil, err
	}
	fields, _ := body["data"].(map[string]any)
	return decodeRecord(fields)
}

// Repository addresses a repository on the routes that take either form: by
// ID within organization Org, or by Name (owner/repository) on Platform. A
// name selects at most one repository on its platform, so Org does not scope
// it.
type Repository struct {
	Org, ID, Name, Platform string
}

// path is the route suffix names under the repository, with the platform of
// a name.
func (r Repository) path(suffix string) string {
	if r.Name == "" {
		return "/orgs/" + url.PathEscape(r.Org) + "/repos/" + url.PathEscape(r.ID) + suffix
	}
	parts := strings.Split(r.Name, "/")
	for i, part := range parts {
		parts[i] = url.PathEscape(part)
	}
	query := url.Values{}
	if r.Platform != "" {
		query.Set("platform", r.Platform)
	}
	path := "/repos/" + strings.Join(parts, "/") + suffix
	if len(query) > 0 {
		path += "?" + query.Encode()
	}
	return path
}

// DirtyPushTargets asks where to push a snapshot commit before running a
// workflow at it. The response is not wrapped in a data envelope.
func (c *Client) DirtyPushTargets(ctx context.Context, repo Repository, commit string) (map[string]any, error) {
	fields, err := c.Do(ctx, http.MethodPost, repo.path("/mirror/dirty-push-targets"), map[string]any{"commit_sha": commit})
	if err != nil {
		return nil, err
	}
	return decodeRecord(fields)
}

// DispatchDirtyWorkflow runs an Avrea CI workflow at a pushed snapshot. Like
// DispatchAvreaCIWorkflow, it outlasts the time the API may hold the request,
// and a request that repeats the invocation key returns the first receipt.
func (c *Client) DispatchDirtyWorkflow(ctx context.Context, repo Repository, request map[string]any) (map[string]any, error) {
	content, err := json.Marshal(request)
	if err != nil {
		return nil, err
	}
	body, err := c.submitAvreaCIRequest(ctx, repo.path("/dirty-workflow-dispatches"), content)
	if err != nil {
		return nil, err
	}
	fields, _ := body["data"].(map[string]any)
	return decodeRecord(fields)
}

// WorkflowAdmission reads the receipt of an Avrea CI dispatch.
func (c *Client) WorkflowAdmission(ctx context.Context, repo Repository, admission string) (map[string]any, error) {
	body, err := c.Get(ctx, repo.AdmissionPath(admission), nil)
	if err != nil {
		return nil, err
	}
	fields, _ := body["data"].(map[string]any)
	return decodeRecord(fields)
}

// AdmissionPath is the API path of a dispatch receipt, for avr api.
func (r Repository) AdmissionPath(admission string) string {
	return r.path("/workflow-admissions/" + url.PathEscape(admission))
}

func (c *Client) submitAvreaCIRequest(ctx context.Context, path string, content []byte) (map[string]any, error) {
	transport := *c.HTTP
	transport.Timeout = 60 * time.Second
	scoped := *c
	scoped.HTTP = &transport
	headers := make(http.Header)
	headers.Set("Authorization", "Bearer "+c.Config.Token)
	data, err := scoped.request(ctx, http.MethodPost, path, rawRequestContent{data: content, contentType: "application/json", noTransportRetry: true}, headers, true)
	if err != nil {
		return nil, err
	}
	return decodeObject(data)
}
