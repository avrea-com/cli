package commands

import (
	"bytes"
	"cmp"
	"context"
	_ "embed"
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	mcpWorkflowDurationViewURI = "ui://avrea/workflow-duration/v1.html"
	// Enough for a busy workflow over a month; older runs are counted as left out.
	mcpMaxTrendRuns = 500
)

//go:embed mcp/workflow_duration.html
var mcpWorkflowDurationView string

type mcpTrendInput struct {
	Organization string `json:"organization,omitempty" jsonschema:"Organization slug or ID. Defaults to the one get_context reports."`
	Repository   string `json:"repository" jsonschema:"Repository as owner/name."`
	Workflow     string `json:"workflow" jsonschema:"Workflow name, for example CI."`
	Branch       string `json:"branch,omitempty" jsonschema:"Only runs on this branch. Recommended, because branches differ in what they run."`
	Days         int    `json:"days,omitempty" jsonschema:"How far back to look, 1 to 90. Default 14."`
}

type mcpTrendRun struct {
	RunID           string  `json:"run_id"`
	CreatedAt       string  `json:"created_at"`
	DurationSeconds float64 `json:"duration_seconds"`
	Conclusion      string  `json:"conclusion"`
	Title           string  `json:"title"`
}

type mcpTrendDay struct {
	Day           string  `json:"day" jsonschema:"UTC date."`
	Runs          int     `json:"runs"`
	Failures      int     `json:"failures"`
	Cancelled     int     `json:"cancelled"`
	MedianSeconds float64 `json:"median_seconds"`
}

type mcpTrendOutput struct {
	Repository    string        `json:"repository"`
	Workflow      string        `json:"workflow"`
	Branch        string        `json:"branch"`
	Days          int           `json:"days"`
	Since         string        `json:"since"`
	Until         string        `json:"until"`
	RunCount      int           `json:"run_count"`
	FailureRate   float64       `json:"failure_rate" jsonschema:"Share of runs that failed, 0 to 1. Cancelled runs do not count."`
	Cancelled     int           `json:"cancelled" jsonschema:"Runs that were cancelled, usually replaced by a newer run."`
	MedianSeconds float64       `json:"median_seconds"`
	P95Seconds    float64       `json:"p95_seconds"`
	RecentMedian  float64       `json:"recent_median_seconds" jsonschema:"Median of the newer half of the period."`
	EarlierMedian float64       `json:"earlier_median_seconds" jsonschema:"Median of the older half of the period."`
	RunsOmitted   bool          `json:"runs_omitted" jsonschema:"True when the period has more runs than were read; the oldest are missing."`
	Daily         []mcpTrendDay `json:"daily"`
	Runs          []mcpTrendRun `json:"runs"`
	RunURLPrefix  string        `json:"run_url_prefix" jsonschema:"Append a run_id for the run's page."`
}

// quantile reads a quantile from sorted values by the nearest-rank method.
func quantile(sorted []float64, q float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	return sorted[min(len(sorted)-1, int(q*float64(len(sorted))))]
}

// mcpWorkflowID returns the ID of the workflow with this name, if one of the
// runs belongs to it.
func mcpWorkflowID(runs []map[string]any, name string) string {
	for _, run := range runs {
		if strings.EqualFold(fieldText(run, "workflow_name"), name) {
			workflow, _ := run["workflow"].(map[string]any)
			return cmp.Or(fieldText(workflow, "workflow_id"), fieldText(run, "workflow_id"))
		}
	}
	return ""
}

// mcpWorkflowTrend reads the completed runs of one workflow over a period and
// summarizes how long they took, so that a slowdown shows up as a number.
func (s *mcpState) mcpWorkflowTrend(ctx context.Context, in mcpTrendInput) (*mcp.CallToolResult, mcpTrendOutput, error) {
	result := mcpTrendOutput{Repository: in.Repository, Workflow: in.Workflow, Branch: in.Branch, Daily: []mcpTrendDay{}, Runs: []mcpTrendRun{}}
	result.Days = min(max(in.Days, 0), 90)
	if result.Days == 0 {
		result.Days = 14
	}
	var out, stderr bytes.Buffer
	d := mcpDeps(s.d, &out, &stderr)
	cfg, _, api, err := d.load()
	if err != nil {
		return nil, result, err
	}
	if err = authenticated(cfg); err != nil {
		return nil, result, err
	}
	orgID, err := resolveOrg(ctx, d, cfg, api, s.organization(ctx, in.Organization))
	if err != nil {
		return nil, result, err
	}
	repositoryID, err := resolveRepository(ctx, d, cfg, api, orgID, in.Repository, "")
	if err != nil {
		return nil, result, err
	}
	until := d.Now().UTC()
	since := until.AddDate(0, 0, -result.Days)
	result.Since, result.Until = since.Format(time.RFC3339), until.Format(time.RFC3339)
	query := url.Values{
		"limit": {"100"}, "order": {"created_at.desc"}, "statuses": {"completed"}, "include": {"workflow"},
		"repository_ids": {repositoryID}, "created_after": {result.Since},
	}
	if in.Branch != "" {
		query.Set("head_branches", in.Branch)
	}
	others := []string{}
	for read := 0; ; {
		page, err := api.Runs(ctx, orgID, query)
		if err != nil {
			return nil, result, apiError(cfg, err, "list workflow runs")
		}
		// The API filters by workflow ID, not name. Once a run names the
		// workflow, start over with the filter, so the other workflows'
		// runs are not paged through.
		if id := mcpWorkflowID(page.Items, in.Workflow); id != "" && query.Get("workflow_ids") == "" {
			query.Set("workflow_ids", id)
			query.Del("cursor")
			result.Runs, read = result.Runs[:0], 0
			continue
		}
		for _, run := range page.Items {
			name := fieldText(run, "workflow_name")
			if !strings.EqualFold(name, in.Workflow) {
				if name != "" && !slices.Contains(others, name) {
					others = append(others, name)
				}
				continue
			}
			result.Runs = append(result.Runs, mcpTrendRun{
				RunID: fieldText(run, "run_id"), CreatedAt: fieldText(run, "created_at"), DurationSeconds: metricNumber(run["duration_seconds"]),
				Conclusion: fieldText(run, "conclusion"), Title: fieldText(run, "display_title"),
			})
		}
		read += len(page.Items)
		if page.NextCursor == "" || len(page.Items) == 0 {
			break
		}
		if read >= mcpMaxTrendRuns {
			result.RunsOmitted = true
			break
		}
		query.Set("cursor", page.NextCursor)
	}
	if len(result.Runs) == 0 {
		slices.Sort(others)
		message := fmt.Sprintf("no completed runs of workflow %q in %s in the last %d days", in.Workflow, in.Repository, result.Days)
		if len(others) > 0 {
			message += "; workflows with runs: " + strings.Join(others, ", ")
		}
		return nil, result, fmt.Errorf("%s", message)
	}
	slices.Reverse(result.Runs) // Oldest first, as a chart reads.

	durations := func(runs []mcpTrendRun) []float64 {
		values := make([]float64, 0, len(runs))
		for _, run := range runs {
			values = append(values, run.DurationSeconds)
		}
		slices.Sort(values)
		return values
	}
	all := durations(result.Runs)
	result.RunCount, result.MedianSeconds, result.P95Seconds = len(all), quantile(all, 0.5), quantile(all, 0.95)
	middle := since.Add(until.Sub(since) / 2).Format(time.RFC3339)
	split, _ := slices.BinarySearchFunc(result.Runs, middle, func(run mcpTrendRun, at string) int { return strings.Compare(run.CreatedAt, at) })
	result.EarlierMedian, result.RecentMedian = quantile(durations(result.Runs[:split]), 0.5), quantile(durations(result.Runs[split:]), 0.5)
	failures := 0
	dayOf := func(run mcpTrendRun) string { return run.CreatedAt[:min(10, len(run.CreatedAt))] }
	for first := 0; first < len(result.Runs); {
		end := first + 1
		for end < len(result.Runs) && dayOf(result.Runs[end]) == dayOf(result.Runs[first]) {
			end++
		}
		chunk := result.Runs[first:end]
		// A cancelled run stops early, so it is left out of the day's median.
		finished := slices.DeleteFunc(slices.Clone(chunk), func(run mcpTrendRun) bool { return run.Conclusion == "cancelled" })
		day := mcpTrendDay{Day: dayOf(chunk[0]), Runs: len(chunk), MedianSeconds: quantile(durations(finished), 0.5)}
		for _, run := range chunk {
			switch run.Conclusion {
			case "failure", "timed_out", "startup_failure":
				day.Failures++
			case "cancelled":
				day.Cancelled++
			}
		}
		failures += day.Failures
		result.Cancelled += day.Cancelled
		result.Daily = append(result.Daily, day)
		first = end
	}
	result.FailureRate = float64(failures) / float64(len(result.Runs))
	if slug := orgSlug(ctx, cfg, api, orgID); slug != "" {
		result.RunURLPrefix = consoleURL(cfg.Host) + "/org/" + url.PathEscape(slug) + "/runs/"
	}

	scope := in.Workflow + " in " + in.Repository
	if in.Branch != "" {
		scope += " on " + in.Branch
	}
	text := []string{
		fmt.Sprintf("%s, last %d days: %d completed runs, %s failed, %d were cancelled.", scope, result.Days, result.RunCount, strconv.FormatFloat(result.FailureRate*100, 'f', 0, 64)+"%", result.Cancelled),
		fmt.Sprintf("Duration: median %s, 95th percentile %s.", formatDuration(result.MedianSeconds), formatDuration(result.P95Seconds)),
	}
	if result.EarlierMedian > 0 && result.RecentMedian > 0 {
		change := (result.RecentMedian - result.EarlierMedian) / result.EarlierMedian * 100
		text = append(text, fmt.Sprintf("Median in the newer half of the period %s, in the older half %s (%+.0f%%).",
			formatDuration(result.RecentMedian), formatDuration(result.EarlierMedian), change))
	}
	if result.RunsOmitted {
		text = append(text, fmt.Sprintf("Only the newest %d runs were read; older runs in the period are missing.", mcpMaxTrendRuns))
	}
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: strings.Join(text, "\n")}}}, result, nil
}

// addCharts registers the tools that come with a view, and the views.
func (s *mcpState) addCharts(server *mcp.Server) {
	view := mcp.Meta{"ui": map[string]any{"prefersBorder": true}}
	for uri, page := range map[string]string{
		mcpJobMetricsViewURI: mcpJobMetricsView, mcpRunMetricsViewURI: mcpRunMetricsView, mcpWorkflowDurationViewURI: mcpWorkflowDurationView,
	} {
		server.AddResource(&mcp.Resource{URI: uri, Name: strings.TrimPrefix(uri, "ui://avrea/"), MIMEType: mcpAppMIMEType, Meta: view},
			func(context.Context, *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
				return &mcp.ReadResourceResult{Contents: []*mcp.ResourceContents{{URI: uri, MIMEType: mcpAppMIMEType, Text: page, Meta: view}}}, nil
			})
	}
	// "ui/resourceUri" is the key older MCP Apps clients read.
	meta := func(uri string) mcp.Meta {
		return mcp.Meta{"ui": map[string]any{"resourceUri": uri}, "ui/resourceUri": uri}
	}
	readOnly := func(title string) *mcp.ToolAnnotations { return &mcp.ToolAnnotations{ReadOnlyHint: true, Title: title} }
	mcpAddTool(s, server, &mcp.Tool{
		Name: "chart_job_metrics",
		Description: "Chart a job's runner CPU, memory and other resource use over time. " +
			"Clients that cannot draw the chart get the averages and peaks as text.",
		Annotations: readOnly("Chart job metrics"), Meta: meta(mcpJobMetricsViewURI),
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in mcpMetricsChartInput) (*mcp.CallToolResult, mcpMetricsChartOutput, error) {
		return mcpJobMetricsChart(ctx, s.d, s.organization(ctx, in.Organization), in)
	})
	mcpAddTool(s, server, &mcp.Tool{
		Name: "chart_run_metrics",
		Description: "Chart runner metrics of every job of one run on a shared time axis, to see which jobs were short of resources and when. " +
			"CPU and memory by default; disk space, load, disk I/O, disk operations and network on request. " +
			"Clients that cannot draw the chart get each job's averages and peaks as text.",
		Annotations: readOnly("Chart run metrics"), Meta: meta(mcpRunMetricsViewURI),
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in mcpRunMetricsInput) (*mcp.CallToolResult, mcpRunMetricsOutput, error) {
		return s.mcpRunMetrics(ctx, in)
	})
	mcpAddTool(s, server, &mcp.Tool{
		Name: "chart_workflow_duration",
		Description: "Chart how long one workflow's runs took over the last days, to see whether it got slower or less reliable and when. " +
			"Clients that cannot draw the chart get the median, 95th percentile, failure rate and the change as text.",
		Annotations: readOnly("Chart workflow duration"), Meta: meta(mcpWorkflowDurationViewURI),
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in mcpTrendInput) (*mcp.CallToolResult, mcpTrendOutput, error) {
		return s.mcpWorkflowTrend(ctx, in)
	})
}
