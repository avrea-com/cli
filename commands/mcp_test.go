package commands

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/avrea-com/cli/config"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const mcpTestOrg = "org-019a4770720070008000000000000002"
const mcpTestRun = "run-019e5a2e474e71c297e452279d4bcdea"
const mcpTestJob = "job-019e5a2e474e71c297e452279d4bcdeb"

// mcpTestSession connects a real MCP client to the server over an in-memory
// transport, with the API replaced by handler.
func mcpTestSession(t *testing.T, handler http.HandlerFunc) *mcp.ClientSession {
	t.Helper()
	return mcpTestSessionWith(t, handler, true)
}

func mcpTestSessionWith(t *testing.T, handler http.HandlerFunc, experimental bool) *mcp.ClientSession {
	t.Helper()
	api := httptest.NewServer(handler)
	t.Cleanup(api.Close)
	d, _, _ := testDeps(t)
	d.Version = "test-version"
	d.GitRemote = func(context.Context) (string, error) { return "", nil }
	d.LoadConfig = func() (config.Config, error) {
		return config.Config{Host: api.URL, Token: "private-token", Org: mcpTestOrg}, nil
	}
	serverSide, clientSide := mcp.NewInMemoryTransports()
	mcpServer, _ := newMCPServer(d.defaults(), experimental)
	server, err := mcpServer.Connect(t.Context(), serverSide, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = server.Close() })
	session, err := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "0"}, nil).Connect(t.Context(), clientSide, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = session.Close() })
	return session
}

func mcpTestCall(t *testing.T, session *mcp.ClientSession, name string, arguments map[string]any) (map[string]any, *mcp.CallToolResult) {
	t.Helper()
	result, err := session.CallTool(t.Context(), &mcp.CallToolParams{Name: name, Arguments: arguments})
	if err != nil {
		t.Fatal(err)
	}
	structured, _ := result.StructuredContent.(map[string]any)
	return structured, result
}

func mcpTestText(result *mcp.CallToolResult) string {
	var text strings.Builder
	for _, content := range result.Content {
		if part, ok := content.(*mcp.TextContent); ok {
			text.WriteString(part.Text)
		}
	}
	return text.String()
}

func TestMCPToolsAreReadOnly(t *testing.T) {
	session := mcpTestSession(t, func(http.ResponseWriter, *http.Request) { t.Error("listing tools must not call the API") })
	listed, err := session.ListTools(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(listed.Tools) == 0 {
		t.Fatal("no tools")
	}
	for _, tool := range listed.Tools {
		if tool.Annotations == nil || !tool.Annotations.ReadOnlyHint || tool.Description == "" {
			t.Error(tool.Name, "must be described and marked read-only")
		}
	}
}

func TestMCPListRunsFiltersByCommit(t *testing.T) {
	var query string
	session := mcpTestSession(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.Header.Get("Authorization") != "Bearer private-token" {
			t.Error(r.Method, r.URL.Path)
		}
		query = r.URL.RawQuery
		_, _ = fmt.Fprint(w, `{"data":[
			{"run_id":"run-019e5a2e474e71c297e452279d4bcd01","head_sha":"aaaa1111","status":"completed","conclusion":"success"},
			{"run_id":"`+mcpTestRun+`","head_sha":"bbbb2222","status":"completed","conclusion":"failure"}],"pagination":{}}`)
	})
	result, raw := mcpTestCall(t, session, "list_runs", map[string]any{"branch": "feat/x", "status": []string{"failure"}})
	runs, _ := result["runs"].([]any)
	if raw.IsError || len(runs) != 2 || !strings.Contains(query, "feat%2Fx") || !strings.Contains(query, "failure") {
		t.Fatal(mcpTestText(raw), query)
	}

	result, raw = mcpTestCall(t, session, "list_runs", map[string]any{"head_sha": "bbbb"})
	runs, _ = result["runs"].([]any)
	if raw.IsError || len(runs) != 1 || runs[0].(map[string]any)["run_id"] != mcpTestRun {
		t.Fatal(mcpTestText(raw))
	}
}

func TestMCPJobLogsReturnBoundedTail(t *testing.T) {
	session := mcpTestSession(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			_, _ = fmt.Fprintf(w, `{"data":{"job_id":%q}}`, mcpTestJob)
			return
		}
		entries := []map[string]any{}
		for line := 1; line <= 30; line++ {
			entries = append(entries, map[string]any{"line_number": line, "content": fmt.Sprintf("line %02d", line)})
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"results": entries, "has_more": false})
	})
	result, raw := mcpTestCall(t, session, "get_job_logs", map[string]any{"job": mcpTestJob, "all_steps": true, "tail_lines": 5})
	log, _ := result["log"].(string)
	if raw.IsError || result["truncated"] != true || result["lines"] != float64(5) || !strings.Contains(log, "line 30") || strings.Contains(log, "line 01") {
		t.Fatal(mcpTestText(raw), result)
	}
}

// mcpTestLogAPI serves a job whose build step passed and whose test step
// failed, with the given log entries, and records the log search requests.
func mcpTestLogAPI(t *testing.T, entries []map[string]any, searches *[]map[string]any) http.HandlerFunc {
	t.Helper()
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"job_id": mcpTestJob, "started_at": "2026-01-01T00:00:00Z", "steps": []map[string]any{
				{"name": "build", "conclusion": "success"}, {"name": "test", "conclusion": "failure"},
			}}})
			return
		}
		var search map[string]any
		if err := json.NewDecoder(r.Body).Decode(&search); err != nil {
			t.Error(err)
		}
		*searches = append(*searches, search)
		_ = json.NewEncoder(w).Encode(map[string]any{"results": entries, "has_more": false})
	}
}

func TestMCPJobLogsFilterBySteps(t *testing.T) {
	entries := []map[string]any{
		{"line_number": 1, "step_name": "build", "level": "info", "content": "compiling"},
		{"line_number": 2, "step_name": "build", "level": "error", "content": "deprecated flag"},
		{"line_number": 3, "step_name": "test", "level": "error", "content": "assertion failed"},
	}
	var searches []map[string]any
	session := mcpTestSession(t, mcpTestLogAPI(t, entries, &searches))

	// By default only the failed step is returned, and only log lines count.
	result, raw := mcpTestCall(t, session, "get_job_logs", map[string]any{"job": mcpTestJob})
	if raw.IsError || result["log"] != "assertion failed" || result["total_lines"] != float64(1) || fmt.Sprint(result["steps"]) != "[test]" {
		t.Fatal(mcpTestText(raw), result)
	}

	// A named step is returned even though it passed, and level reaches the API.
	result, raw = mcpTestCall(t, session, "get_job_logs", map[string]any{"job": mcpTestJob, "step": "build", "level": "ERROR"})
	log, _ := result["log"].(string)
	if raw.IsError || !strings.Contains(log, "deprecated flag") || strings.Contains(log, "assertion failed") || searches[len(searches)-1]["level"] != "error" {
		t.Fatal(mcpTestText(raw), result, searches)
	}

	_, raw = mcpTestCall(t, session, "get_job_logs", map[string]any{"job": mcpTestJob, "level": "loud"})
	if !raw.IsError {
		t.Fatal("an unknown level must be rejected")
	}
}

func TestMCPJobLogsCutOneOversizedLine(t *testing.T) {
	entries := []map[string]any{{"line_number": 1, "step_name": "test", "content": strings.Repeat("x", mcpMaxLogBytes+5000)}}
	var searches []map[string]any
	session := mcpTestSession(t, mcpTestLogAPI(t, entries, &searches))
	result, raw := mcpTestCall(t, session, "get_job_logs", map[string]any{"job": mcpTestJob})
	log, _ := result["log"].(string)
	if raw.IsError || len(log) != mcpMaxLogBytes || result["lines"] != float64(1) || result["truncated"] != true {
		t.Fatal(mcpTestText(raw), len(log), result["lines"], result["truncated"])
	}
}

func TestMCPChartJobMetrics(t *testing.T) {
	session := mcpTestSession(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/metrics/cpu"):
			// One CPU that is 75% idle and then 25% idle.
			_, _ = fmt.Fprint(w, `{"series":[{"labels":{"cpu":"cpu0","state":"idle"},"values":[[100,0.75],[110,0.25]]}]}`)
		case strings.HasSuffix(r.URL.Path, "/metrics/memory"):
			_, _ = fmt.Fprint(w, `{"series":[{"labels":{"state":"used"},"values":[[100,1073741824],[110,2147483648]]},{"labels":{"state":"free"},"values":[[100,5],[110,5]]}]}`)
		case strings.Contains(r.URL.Path, "/jobs/"):
			_, _ = fmt.Fprintf(w, `{"data":{"job_id":%q,"job_name":"build","conclusion":"success","duration_seconds":10,"job_labels":["avrea-ubuntu-24.04-2-vcpu"]}}`, mcpTestJob)
		default:
			_, _ = fmt.Fprint(w, `{"data":[]}`)
		}
	})
	result, raw := mcpTestCall(t, session, "chart_job_metrics", map[string]any{"job": mcpTestJob})
	if raw.IsError {
		t.Fatal(mcpTestText(raw))
	}
	series, _ := result["series"].([]any)
	if len(series) != 2 {
		t.Fatal(result)
	}
	cpu, memory := series[0].(map[string]any), series[1].(map[string]any)
	if cpu["source"] != "cpu" || cpu["unit"] != "ratio" || cpu["peak"] != 0.75 || cpu["average"] != 0.5 || fmt.Sprint(cpu["points"]) != "[[100 0.25] [110 0.75]]" {
		t.Error(cpu)
	}
	if memory["unit"] != "bytes" || memory["peak"] != float64(2<<30) || memory["capacity"] != float64(8<<30) {
		t.Error(memory)
	}
	// Clients that cannot draw the chart read the same figures as text.
	if text := mcpTestText(raw); !strings.Contains(text, "cpu: average 50%, peak 75%, last 75%") || strings.Contains(text, "points") {
		t.Error(text)
	}

	_, raw = mcpTestCall(t, session, "chart_job_metrics", map[string]any{"job": mcpTestJob, "sources": []string{"gpu"}})
	if !raw.IsError {
		t.Error("an unknown source must be rejected")
	}
}

func TestMCPChartViewIsServedOnlyWhenExperimental(t *testing.T) {
	fail := func(http.ResponseWriter, *http.Request) { t.Error("the view must not call the API") }
	session := mcpTestSession(t, fail)
	listed, err := session.ListTools(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	uri, cacheURI := "", ""
	for _, tool := range listed.Tools {
		if ui, ok := tool.Meta["ui"].(map[string]any); ok && tool.Name == "chart_job_metrics" {
			uri, _ = ui["resourceUri"].(string)
		} else if ok && tool.Name == "show_cache" {
			cacheURI, _ = ui["resourceUri"].(string)
		}
	}
	read, err := session.ReadResource(t.Context(), &mcp.ReadResourceParams{URI: uri})
	if err != nil {
		t.Fatal(uri, err)
	}
	if view := read.Contents[0]; view.MIMEType != "text/html;profile=mcp-app" || !strings.Contains(view.Text, "ui/initialize") {
		t.Error(view.MIMEType)
	}
	// A view page carries its font (a WOFF2 file starts "wOF2", "d09GMg" in
	// base64) and asks the host for no outside domains.
	cache, err := session.ReadResource(t.Context(), &mcp.ReadResourceParams{URI: cacheURI})
	if err != nil {
		t.Fatal(cacheURI, err)
	}
	if view := cache.Contents[0]; !strings.Contains(view.Text, "data:font/woff2;base64,d09GMg") || strings.Contains(view.Text, "https://") {
		t.Error("the view must embed its font and load nothing from outside")
	}
	if ui, _ := cache.Contents[0].Meta["ui"].(map[string]any); ui["csp"] != nil {
		t.Error("the view must not ask for outside domains, got", ui["csp"])
	}

	stable := mcpTestSessionWith(t, fail, false)
	listed, err = stable.ListTools(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, tool := range listed.Tools {
		if tool.Name == "chart_job_metrics" {
			t.Error("chart_job_metrics must need --experimental")
		}
	}
	if _, err = stable.ReadResource(t.Context(), &mcp.ReadResourceParams{URI: uri}); err == nil {
		t.Error("the chart view must need --experimental")
	}
}

func TestMCPReportsCommandFailureAsToolError(t *testing.T) {
	session := mcpTestSession(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = fmt.Fprint(w, `{"detail":"Not authenticated"}`)
	})
	_, raw := mcpTestCall(t, session, "get_run", map[string]any{"run": mcpTestRun})
	text := mcpTestText(raw)
	if !raw.IsError || !strings.Contains(text, "rejected your credentials") || !strings.Contains(text, "avr auth device-login") || strings.Contains(text, "private-token") {
		t.Fatal(raw.IsError, text)
	}

	// A missing required argument is rejected before any command runs.
	missing, err := session.CallTool(t.Context(), &mcp.CallToolParams{Name: "diagnose_run", Arguments: map[string]any{}})
	if err == nil && !missing.IsError {
		t.Fatal("diagnose_run without a run must be rejected")
	}
}
