package commands

import (
	"bytes"
	"cmp"
	"context"
	"embed"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/avrea-com/cli/client"
	"github.com/avrea-com/cli/config"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Prototype: views that redraw what the console and the CLI show (logs, a
// run's page, checks, trends, status, cache, tests) inside an MCP Apps client.
// Each tool returns the data nearly as the API gives it, and a view script
// shapes it. The text result is a short summary, so that the model does not
// read what the user is looking at twice.

//go:embed mcp/views
var mcpViewFiles embed.FS

const (
	mcpViewLogLines = 4000
	mcpViewLogBytes = 700 << 10
	mcpViewJobs     = 60
)

type mcpSession struct {
	d     Dependencies
	cfg   config.Config
	api   *client.Client
	orgID string
	slug  string
}

func (s *mcpState) open(ctx context.Context, org string) (mcpSession, error) {
	var out, stderr bytes.Buffer
	session := mcpSession{d: mcpDeps(s.d, &out, &stderr)}
	var err error
	if session.cfg, _, session.api, err = session.d.load(); err != nil {
		return session, err
	}
	if err = authenticated(session.cfg); err != nil {
		return session, err
	}
	if session.orgID, err = resolveOrg(ctx, session.d, session.cfg, session.api, s.organization(ctx, org)); err != nil {
		return session, err
	}
	session.slug = orgSlug(ctx, session.cfg, session.api, session.orgID)
	return session, nil
}

// page returns the console address of a path in the organization.
func (o mcpSession) page(path string) string {
	if o.slug == "" {
		return ""
	}
	return consoleURL(o.cfg.Host) + "/org/" + url.PathEscape(o.slug) + path
}

// mcpViewSeen keeps the model from writing out what the view already draws.
const mcpViewSeen = "\nThe view is on the user's screen. Do not repeat its contents as a table or a list; say only what it does not show, in a sentence or two."

func mcpShown(format string, args ...any) *mcp.CallToolResult {
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: fmt.Sprintf(format, args...) + mcpViewSeen}}}
}

// dailyAggregates reads one row per day and job or workflow since a time.
func (o mcpSession) dailyAggregates(ctx context.Context, repositoryID string, since time.Time, workflows bool) (client.Page, error) {
	query := url.Values{"time_bucket": {"day"}, "created_after": {since.Format("2006-01-02T15:04:05.000000-07:00")}}
	if repositoryID != "" {
		query.Set("repository_ids", repositoryID)
	}
	if workflows {
		return o.api.WorkflowAggregates(ctx, o.orgID, query)
	}
	return o.api.JobAggregates(ctx, o.orgID, query)
}

func mcpFailures(row map[string]any) float64 {
	return metricNumber(row["failure_count"]) + metricNumber(row["timed_out_count"]) + metricNumber(row["startup_failure_count"])
}

func mcpPick(row map[string]any, keys ...string) map[string]any {
	picked := map[string]any{}
	for _, key := range keys {
		if value, ok := row[key]; ok && value != nil {
			picked[key] = value
		}
	}
	return picked
}

func mcpViewJob(job map[string]any) map[string]any {
	item := mcpPick(job, "job_id", "job_name", "state", "conclusion", "created_at", "started_at", "completed_at", "duration_seconds", "job_labels", "running_on_avrea")
	steps := []map[string]any{}
	for _, step := range objectList(job["steps"]) {
		steps = append(steps, mcpPick(step, "name", "number", "status", "conclusion", "started_at", "completed_at"))
	}
	item["steps"] = steps
	return item
}

type mcpViewRunsInput struct {
	Organization string   `json:"organization,omitempty" jsonschema:"Organization slug or ID. Defaults to the one get_context reports."`
	Repository   string   `json:"repository,omitempty" jsonschema:"Repository as owner/name."`
	Branch       string   `json:"branch,omitempty" jsonschema:"Only runs on this branch."`
	Status       []string `json:"status,omitempty" jsonschema:"Run states or conclusions to include, for example failure or in_progress."`
	Since        string   `json:"since,omitempty" jsonschema:"Relative time window such as 24h or 7d."`
	Limit        int      `json:"limit,omitempty" jsonschema:"Maximum runs, 1 to 100. Default 30."`
}

func (s *mcpState) viewRuns(ctx context.Context, in mcpViewRunsInput) (*mcp.CallToolResult, map[string]any, error) {
	args := []string{"run", "list", "--json", mcpRunFields, "--limit", strconv.Itoa(mcpLimit(in.Limit, 30, 100))}
	for _, filter := range [][2]string{{"--repo", in.Repository}, {"--branch", in.Branch}, {"--since", in.Since}} {
		if filter[1] != "" {
			args = append(args, filter[0], filter[1])
		}
	}
	for _, status := range in.Status {
		args = append(args, "--status", status)
	}
	result, err := mcpJSON(ctx, s.d, "runs", s.withOrg(ctx, args, in.Organization)...)
	if err != nil {
		return nil, result, err
	}
	if session, err := s.open(ctx, in.Organization); err == nil {
		result["run_url_prefix"] = session.page("/runs/")
	}
	runs, _ := result["runs"].([]any)
	failed := 0
	for _, run := range runs {
		if record, _ := run.(map[string]any); fieldText(record, "conclusion") == "failure" {
			failed++
		}
	}
	return mcpShown("The user sees a table of the newest %d runs; %d of them failed. Use list_runs to read them yourself.", len(runs), failed), result, nil
}

func (s *mcpState) viewRun(ctx context.Context, in mcpRunInput) (*mcp.CallToolResult, map[string]any, error) {
	session, err := s.open(ctx, in.Organization)
	if err != nil {
		return nil, nil, err
	}
	ref, orgID, err := referenceAndOrg(ctx, session.d, session.cfg, session.api, in.Run, session.orgID)
	if err != nil {
		return nil, nil, err
	}
	record, err := resolveRun(ctx, session.cfg, session.api, orgID, ref, []string{"jobs", "workflow"}, "get workflow run")
	if err != nil {
		return nil, nil, err
	}
	result := mcpPick(record, "run_id", "workflow_name", "display_title", "event", "head_branch", "head_sha", "status", "conclusion",
		"created_at", "started_at", "updated_at", "duration_seconds", "run_number", "run_attempt", "pull_request", "triggering_actor")
	repository, _ := record["repository"].(map[string]any)
	result["repository"], result["organization"] = fieldText(repository, "full_name"), orgID
	if slug := orgSlug(ctx, session.cfg, session.api, orgID); slug != "" {
		base := consoleURL(session.cfg.Host) + "/org/" + url.PathEscape(slug)
		result["url"], result["job_url_prefix"] = base+"/runs/"+url.PathEscape(fieldText(record, "run_id")), base+"/jobs/"
	}
	jobs, failed := []map[string]any{}, []string{}
	for _, job := range objectList(record["jobs"]) {
		if len(jobs) == mcpViewJobs {
			break
		}
		jobs = append(jobs, mcpViewJob(job))
		if fieldText(job, "conclusion") == "failure" {
			failed = append(failed, fieldText(job, "job_name"))
		}
	}
	result["jobs"] = jobs
	text := fmt.Sprintf("The user sees the page of %s run %s (%s) with its %d jobs and their steps.", fieldText(record, "workflow_name"),
		fieldText(record, "run_id"), cmp.Or(fieldText(record, "conclusion"), fieldText(record, "status")), len(jobs))
	if len(failed) > 0 {
		text += " Failed jobs: " + strings.Join(failed, "; ") + "."
	}
	return mcpShown("%s", text), result, nil
}

type mcpViewChecksInput struct {
	Organization string `json:"organization,omitempty" jsonschema:"Organization slug or ID. Defaults to the one get_context reports."`
	Repository   string `json:"repository" jsonschema:"Repository as owner/name."`
	Branch       string `json:"branch,omitempty" jsonschema:"Branch whose newest commit to show. Give branch or head_sha."`
	HeadSHA      string `json:"head_sha,omitempty" jsonschema:"Commit to show, a full SHA or a unique prefix."`
}

// viewChecks gathers the newest run of every workflow for one commit, with
// jobs, the way a pull request lists its checks.
func (s *mcpState) viewChecks(ctx context.Context, in mcpViewChecksInput) (*mcp.CallToolResult, map[string]any, error) {
	session, err := s.open(ctx, in.Organization)
	if err != nil {
		return nil, nil, err
	}
	repositoryID, err := resolveRepository(ctx, session.d, session.cfg, session.api, session.orgID, in.Repository, "")
	if err != nil {
		return nil, nil, err
	}
	query := url.Values{"limit": {"100"}, "order": {"created_at.desc"}, "repository_ids": {repositoryID}}
	if in.Branch != "" {
		query.Set("head_branches", in.Branch)
	}
	page, err := session.api.Runs(ctx, session.orgID, query)
	if err != nil {
		return nil, nil, apiError(session.cfg, err, "list workflow runs")
	}
	sha := in.HeadSHA
	var runs []map[string]any
	seen := map[string]bool{}
	for _, run := range page.Items {
		if sha == "" {
			sha = fieldText(run, "head_sha")
		}
		if name := fieldText(run, "workflow_name"); strings.HasPrefix(fieldText(run, "head_sha"), sha) && !seen[name] {
			seen[name] = true
			runs = append(runs, run)
		}
	}
	if len(runs) == 0 {
		return nil, nil, fmt.Errorf("no runs for that commit among the newest 100 of %s", in.Repository)
	}
	result := map[string]any{
		"repository": in.Repository, "head_sha": fieldText(runs[0], "head_sha"), "branch": fieldText(runs[0], "head_branch"),
		"title": fieldText(runs[0], "display_title"), "run_url_prefix": session.page("/runs/"), "job_url_prefix": session.page("/jobs/"),
	}
	checks := make([]map[string]any, len(runs))
	var wait sync.WaitGroup
	for i, run := range runs {
		checks[i] = mcpPick(run, "run_id", "workflow_name", "event", "status", "conclusion", "created_at", "duration_seconds")
		wait.Go(func() {
			full, err := session.api.RunByReference(ctx, session.orgID, fieldText(run, "run_id"), false, url.Values{"include": {"jobs"}})
			jobs := []map[string]any{}
			if err == nil {
				for _, job := range objectList(full["jobs"]) {
					jobs = append(jobs, mcpPick(job, "job_id", "job_name", "state", "conclusion", "duration_seconds"))
				}
			}
			checks[i]["jobs"] = jobs
		})
	}
	wait.Wait()
	result["runs"] = checks
	counts := map[string]int{}
	for _, check := range checks {
		for _, job := range check["jobs"].([]map[string]any) {
			counts[cmp.Or(fieldText(job, "conclusion"), fieldText(job, "state"))]++
		}
	}
	parts := []string{}
	for _, state := range slices.Sorted(func(yield func(string) bool) {
		for state := range counts {
			if !yield(state) {
				return
			}
		}
	}) {
		parts = append(parts, fmt.Sprintf("%d %s", counts[state], state))
	}
	return mcpShown("The user sees the checks of commit %.7s in %s: %d workflows; jobs: %s.", fieldText(runs[0], "head_sha"), in.Repository, len(checks), strings.Join(parts, ", ")), result, nil
}

type mcpViewMarker struct {
	At    string `json:"at" jsonschema:"When it happened, as a date or RFC 3339 time."`
	Label string `json:"label" jsonschema:"A few words, for example the pull request that merged."`
}

type mcpViewTrendsInput struct {
	Organization string          `json:"organization,omitempty" jsonschema:"Organization slug or ID. Defaults to the one get_context reports."`
	Repository   string          `json:"repository" jsonschema:"Repository as owner/name."`
	By           string          `json:"by,omitempty" jsonschema:"One chart per job (default) or per workflow."`
	Days         int             `json:"days,omitempty" jsonschema:"How far back to look, 2 to 90. Default 30."`
	Limit        int             `json:"limit,omitempty" jsonschema:"How many charts, 1 to 30: the jobs or workflows with the most total run time. Default 12."`
	Markers      []mcpViewMarker `json:"markers,omitempty" jsonschema:"Events to mark on every chart, such as merges, deploys or runner changes, to compare against changes in duration."`
}

// viewTrends reads daily duration aggregates of a repository's jobs or
// workflows, for small multiples on one time axis.
func (s *mcpState) viewTrends(ctx context.Context, in mcpViewTrendsInput) (*mcp.CallToolResult, map[string]any, error) {
	session, err := s.open(ctx, in.Organization)
	if err != nil {
		return nil, nil, err
	}
	repositoryID, err := resolveRepository(ctx, session.d, session.cfg, session.api, session.orgID, in.Repository, "")
	if err != nil {
		return nil, nil, err
	}
	days := mcpLimit(in.Days, 30, 90)
	until := session.d.Now().UTC()
	since := until.AddDate(0, 0, -days).Truncate(24 * time.Hour)
	byWorkflow := in.By == "workflow"
	page, err := session.dailyAggregates(ctx, repositoryID, since, byWorkflow)
	if err != nil {
		return nil, nil, apiError(session.cfg, err, "get duration aggregates")
	}
	type series struct {
		name          string
		total, runs   float64
		points        [][4]float64
		first, second []float64
	}
	byName := map[string]*series{}
	middle := since.Add(until.Sub(since) / 2)
	for _, row := range page.Items {
		entity, _ := row[map[bool]string{true: "workflow", false: "job"}[byWorkflow]].(map[string]any)
		name, median := fieldText(entity, "name"), metricNumber(row["median_duration_seconds"])
		at, err := parseAPITimestamp(fieldText(row, "start_datetime"))
		// A median of zero is a job that was skipped that day.
		if name == "" || err != nil || median == 0 {
			continue
		}
		item := byName[name]
		if item == nil {
			item = &series{name: name}
			byName[name] = item
		}
		item.total += metricNumber(row["total_duration_seconds"])
		item.runs += metricNumber(row["count"])
		item.points = append(item.points, [4]float64{float64(at.Unix()), median, metricNumber(row["count"]), mcpFailures(row)})
		if at.Before(middle) {
			item.first = append(item.first, median)
		} else {
			item.second = append(item.second, median)
		}
	}
	all := make([]*series, 0, len(byName))
	for _, item := range byName {
		all = append(all, item)
	}
	slices.SortFunc(all, func(a, b *series) int { return cmp.Or(cmp.Compare(b.total, a.total), cmp.Compare(a.name, b.name)) })
	limit := mcpLimit(in.Limit, 12, 30)
	shown, text := []map[string]any{}, []string{}
	for i, item := range all {
		if i == limit {
			break
		}
		slices.SortFunc(item.points, func(a, b [4]float64) int { return cmp.Compare(a[0], b[0]) })
		slices.Sort(item.first)
		slices.Sort(item.second)
		earlier, recent := quantile(item.first, 0.5), quantile(item.second, 0.5)
		shown = append(shown, map[string]any{"name": item.name, "runs": item.runs, "total_seconds": item.total, "earlier_median_seconds": earlier, "recent_median_seconds": recent, "points": item.points})
		line := fmt.Sprintf("%s: %.0f runs, daily median %s in the newer half", item.name, item.runs, formatDuration(recent))
		if earlier > 0 && recent > 0 {
			line += fmt.Sprintf(", %s in the older half (%+.0f%%)", formatDuration(earlier), (recent-earlier)/earlier*100)
		}
		text = append(text, line+".")
	}
	if len(shown) == 0 {
		return nil, nil, fmt.Errorf("no completed runs in %s in the last %d days", in.Repository, days)
	}
	result := map[string]any{
		"repository": in.Repository, "by": map[bool]string{true: "workflow", false: "job"}[byWorkflow], "days": days,
		"since": since.Format(time.RFC3339), "until": until.Format(time.RFC3339), "series": shown, "omitted": max(0, len(all)-limit), "markers": in.Markers,
	}
	if in.Markers == nil {
		result["markers"] = []mcpViewMarker{}
	}
	head := fmt.Sprintf("Daily median duration per %s in %s over %d days, the %d with the most run time:", result["by"], in.Repository, days, len(shown))
	return mcpShown("%s\n%s", head, strings.Join(text, "\n")), result, nil
}

type mcpViewStatusInput struct {
	Organization string `json:"organization,omitempty" jsonschema:"Organization slug or ID. Defaults to the one get_context reports."`
	Repository   string `json:"repository,omitempty" jsonschema:"Repository as owner/name. Without it the whole organization."`
	Since        string `json:"since,omitempty" jsonschema:"Time window such as 24h, 7d or 30d. Default 7d."`
}

func (s *mcpState) viewStatus(ctx context.Context, in mcpViewStatusInput) (*mcp.CallToolResult, map[string]any, error) {
	args := []string{"status", "--json", "--since", cmp.Or(in.Since, "7d")}
	if in.Repository != "" {
		args = append(args, "--repo", in.Repository)
	}
	status, err := mcpJSON(ctx, s.d, "", s.withOrg(ctx, args, in.Organization)...)
	if err != nil {
		return nil, nil, err
	}
	result := mcpPick(status, "org", "since", "cache")
	result["repository"] = in.Repository
	// The totals do not say when a job last ran, and a renamed or removed job
	// stays in them for the whole period. The daily rows do.
	lastRun := map[bool]map[string]string{false: {}, true: {}}
	session, sessionErr := s.open(ctx, in.Organization)
	if cutoff, err := sinceTimestamp(cmp.Or(in.Since, "7d"), s.d.Now()); err == nil && sessionErr == nil {
		since, _ := time.Parse(time.RFC3339Nano, cutoff)
		now := session.d.Now().UTC()
		result["stale_before"] = now.Add(-max(72*time.Hour, now.Sub(since)/4)).Format(time.RFC3339)
		repositoryID := ""
		if in.Repository != "" {
			repositoryID, _ = resolveRepository(ctx, session.d, session.cfg, session.api, session.orgID, in.Repository, "")
		}
		var wait sync.WaitGroup
		var lock sync.Mutex
		for _, workflows := range []bool{false, true} {
			wait.Go(func() {
				page, err := session.dailyAggregates(ctx, repositoryID, since.UTC(), workflows)
				if err != nil {
					return
				}
				lock.Lock()
				defer lock.Unlock()
				for _, row := range page.Items {
					entity, _ := row[map[bool]string{true: "workflow", false: "job"}[workflows]].(map[string]any)
					name, at := fieldText(entity, "name"), fieldText(row, "start_datetime")
					if metricNumber(row["count"]) > metricNumber(row["skipped_count"]) && at > lastRun[workflows][name] {
						lastRun[workflows][name] = at
					}
				}
			})
		}
		wait.Wait()
	}
	for _, key := range []string{"slowest_jobs", "slowest_workflows", "jobs_slowing_down", "workflows_slowing_down"} {
		rows := []map[string]any{}
		for _, row := range objectList(status[key]) {
			item := mcpPick(row, "count", "success_count", "cancelled_count", "median_duration_seconds", "p95_duration_seconds", "total_duration_seconds", "_delta_pct", "_prev_median", "_cur_median")
			for _, entity := range []string{"job", "workflow"} {
				if record, ok := row[entity].(map[string]any); ok {
					item["name"] = fieldText(record, "name")
				}
			}
			item["failure_count"] = mcpFailures(row)
			if at := lastRun[strings.Contains(key, "workflow")][fieldText(item, "name")]; at != "" {
				item["last_run"] = at
			}
			rows = append(rows, item)
		}
		result[key] = rows
	}
	runs := []map[string]any{}
	for _, run := range objectList(status["runs"]) {
		runs = append(runs, mcpPick(run, "run_id", "workflow_name", "display_title", "head_branch", "status", "conclusion", "created_at", "duration_seconds"))
	}
	result["runs"] = runs
	if sessionErr == nil {
		result["run_url_prefix"] = session.page("/runs/")
	}
	return mcpShown("The user sees a status board for %s over %s: %d recent runs, the slowest jobs and workflows, what is slowing down, and cache use.",
		cmp.Or(in.Repository, fieldText(status, "org")), fieldText(status, "since"), len(runs)), result, nil
}

type mcpViewCacheInput struct {
	Organization string `json:"organization,omitempty" jsonschema:"Organization slug or ID. Defaults to the one get_context reports."`
	Repository   string `json:"repository" jsonschema:"Repository as owner/name."`
}

func (s *mcpState) viewCache(ctx context.Context, in mcpViewCacheInput) (*mcp.CallToolResult, map[string]any, error) {
	usage, err := mcpJSON(ctx, s.d, "", s.withOrg(ctx, []string{"cache", "usage", "--repo", in.Repository, "--json", "*"}, in.Organization)...)
	if err != nil {
		return nil, nil, err
	}
	result, err := mcpJSON(ctx, s.d, "entries", s.withOrg(ctx, []string{"cache", "list", "--repo", in.Repository, "--json", "*", "--limit", "500"}, in.Organization)...)
	if err != nil {
		return nil, nil, err
	}
	// Sizes as the view prints them, so that the model quotes the user's
	// numbers instead of converting the byte counts its own way.
	usage["total_size"], usage["quota"] = mcpSize(metricNumber(usage["total_size_bytes"])), mcpSize(metricNumber(usage["quota_bytes"]))
	result["usage"], result["repository"] = usage, in.Repository
	entries, _ := result["entries"].([]any)
	for _, entry := range entries {
		if entry, ok := entry.(map[string]any); ok {
			entry["size"] = mcpSize(metricNumber(entry["size_bytes"]))
		}
	}
	return mcpShown("The user sees the build cache of %s: %s of %s used, and a table of %d entries. Sizes are binary units; quote them as given.", in.Repository,
		usage["total_size"], usage["quota"], len(entries)), result, nil
}

// mcpSize formats a byte count in binary units the way the views' bytes()
// does: one decimal below 100, whole numbers above.
func mcpSize(value float64) string {
	units := []string{"B", "KiB", "MiB", "GiB", "TiB"}
	i := 0
	for value >= 1024 && i < len(units)-1 {
		value /= 1024
		i++
	}
	if i > 0 && value < 100 {
		return strconv.FormatFloat(value, 'f', 1, 64) + " " + units[i]
	}
	return strconv.FormatFloat(math.Round(value), 'f', 0, 64) + " " + units[i]
}

func (s *mcpState) viewTests(ctx context.Context, in mcpTestsInput) (*mcp.CallToolResult, map[string]any, error) {
	if in.Run == "" && in.Job == "" {
		return nil, nil, fmt.Errorf("give run, job, or both")
	}
	args := []string{"tests", "list", cmp.Or(in.Run, in.Job), "--json", "*", "--limit", strconv.Itoa(mcpLimit(in.Limit, 200, 200))}
	if in.Run != "" && in.Job != "" {
		args = append(args, "--job", in.Job)
	}
	for _, status := range in.Status {
		args = append(args, "--status", status)
	}
	result, err := mcpJSON(ctx, s.d, "", s.withOrg(ctx, args, in.Organization)...)
	if err != nil {
		return nil, nil, err
	}
	counts, _ := result["counts"].(map[string]any)
	return mcpShown("The user sees the test results of job %s: %v passed, %v failed, %v errored, %v skipped. Use get_test_results to read the failures yourself.",
		fieldText(result, "job_id"), counts["passed"], counts["failed"], counts["errored"], counts["skipped"]), result, nil
}

type mcpViewLogsInput struct {
	Organization string `json:"organization,omitempty" jsonschema:"Organization slug or ID. Defaults to the one get_context reports."`
	Job          string `json:"job" jsonschema:"Avrea job ID, from get_run or diagnose_run."`
	Step         string `json:"step,omitempty" jsonschema:"Only this step, by exact name."`
}

// viewJobLogs returns the end of a job's log as lines with their step and
// level, for a viewer that searches and filters without another request.
func (s *mcpState) viewJobLogs(ctx context.Context, in mcpViewLogsInput) (*mcp.CallToolResult, map[string]any, error) {
	session, err := s.open(ctx, in.Organization)
	if err != nil {
		return nil, nil, err
	}
	job, err := session.api.Job(ctx, session.orgID, in.Job, url.Values{"include": {"steps"}})
	if err != nil {
		return nil, nil, apiError(session.cfg, err, "get job")
	}
	entries, err := fetchJobLogs(ctx, session.api, in.Job, logOptions{step: in.Step})
	if err != nil {
		return nil, nil, apiError(session.cfg, err, "fetch logs")
	}
	steps, index, failed := []map[string]any{}, map[string]int{}, []string{}
	for _, step := range objectList(job["steps"]) {
		index[fieldText(step, "name")] = len(steps)
		steps = append(steps, mcpPick(step, "name", "number", "conclusion", "started_at", "completed_at"))
		if stepFailed(step) {
			failed = append(failed, fieldText(step, "name"))
		}
	}
	first, size := len(entries), 0
	for first > 0 && len(entries)-first < mcpViewLogLines && size < mcpViewLogBytes {
		first--
		size += len(fieldText(entries[first], "content")) + 24
	}
	lines := make([][4]any, 0, len(entries)-first)
	for _, entry := range entries[first:] {
		name := fieldText(entry, "step_name")
		at, ok := index[name]
		if !ok {
			at = len(steps)
			index[name] = at
			steps = append(steps, map[string]any{"name": cmp.Or(name, "(no step)")})
		}
		_, clock, _ := strings.Cut(fieldText(entry, "timestamp"), "T")
		lines = append(lines, [4]any{at, fieldText(entry, "level"), clock[:min(8, len(clock))], fieldText(entry, "content")})
	}
	result := mcpPick(job, "job_id", "job_name", "state", "conclusion", "duration_seconds")
	result["organization"], result["url"] = session.orgID, session.page("/jobs/"+url.PathEscape(in.Job))
	result["steps"], result["lines"], result["total_lines"], result["first_line"] = steps, lines, len(entries), first+1
	text := fmt.Sprintf("The user sees a searchable viewer with the last %d of %d log lines of job %s (%s).", len(lines), len(entries),
		fieldText(job, "job_name"), cmp.Or(fieldText(job, "conclusion"), fieldText(job, "state")))
	if len(failed) > 0 {
		text += " Failed steps: " + strings.Join(failed, "; ") + "."
	}
	return mcpShown("%s Use get_job_logs to read lines yourself.", text), result, nil
}

func (s *mcpState) viewSizing(ctx context.Context, in mcpRunInput) (*mcp.CallToolResult, mcpRunMetricsOutput, error) {
	shown, result, err := s.mcpRunMetrics(ctx, mcpRunMetricsInput{Organization: in.Organization, Run: in.Run, Sources: []string{"cpu", "memory"}})
	for _, job := range result.Jobs {
		for n := range job.Series {
			job.Series[n].Points = [][2]float64{}
		}
	}
	return shown, result, err
}

// mcpViewTool registers a tool that has a view, and keeps its handler so that
// the view can load the same data itself through load_view_data. A client that
// passes the view only the result's text (Claude Code's terminal polyfill)
// still gets a full view, and a later version can leave the data out of what
// the model reads.
func mcpViewTool[In, Out any](s *mcpState, server *mcp.Server, tool *mcp.Tool, handler mcp.ToolHandlerFor[In, Out]) {
	mcpAddTool(s, server, tool, handler)
	s.viewData[tool.Name] = func(ctx context.Context, arguments json.RawMessage) (any, error) {
		var in In
		if len(arguments) > 0 {
			if err := json.Unmarshal(mcpWrapSingleValues(arguments, s.lists[tool.Name]), &in); err != nil {
				return nil, fmt.Errorf("arguments for %s: %w", tool.Name, err)
			}
		}
		_, out, err := handler(ctx, &mcp.CallToolRequest{}, in)
		return out, err
	}
}

type mcpViewDataInput struct {
	Tool      string         `json:"tool" jsonschema:"The view's tool."`
	Arguments map[string]any `json:"arguments,omitempty" jsonschema:"The arguments that tool was called with."`
}

// addViews registers the view pages and the tools that show them.
func (s *mcpState) addViews(server *mcp.Server) {
	shell, err := mcpViewFiles.ReadFile("mcp/views/shell.html")
	if err != nil {
		panic(err)
	}
	// The headline font travels inside the page, so the view reaches no other
	// server and draws the same when the host blocks outside requests.
	font, err := mcpViewFiles.ReadFile("mcp/views/sorts-mill-goudy.woff2")
	if err != nil {
		panic(err)
	}
	shell = bytes.Replace(shell, []byte("/*FONT*/"), []byte(base64.StdEncoding.EncodeToString(font)), 1)
	options := mcp.Meta{"ui": map[string]any{"prefersBorder": true}}
	view := func(name, tool string) mcp.Meta {
		script, err := mcpViewFiles.ReadFile("mcp/views/" + name + ".js")
		if err != nil {
			panic(err)
		}
		uri := "ui://avrea/" + name + "/v1.html"
		page := strings.Replace(string(shell), "/*VIEW*/", "const TOOL = "+strconv.Quote(tool)+";\n"+string(script), 1)
		server.AddResource(&mcp.Resource{URI: uri, Name: name, MIMEType: mcpAppMIMEType, Meta: options},
			func(context.Context, *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
				return &mcp.ReadResourceResult{Contents: []*mcp.ResourceContents{{URI: uri, MIMEType: mcpAppMIMEType, Text: page, Meta: options}}}, nil
			})
		return mcp.Meta{"ui": map[string]any{"resourceUri": uri}, "ui/resourceUri": uri}
	}
	readOnly := func(title string) *mcp.ToolAnnotations { return &mcp.ToolAnnotations{ReadOnlyHint: true, Title: title} }
	mcpAddTool(s, server, &mcp.Tool{
		Name:        "load_view_data",
		Description: "Only for Avrea's views, which call it to load what they draw. Do not call it yourself; call the show_ or chart_ tool instead.",
		Annotations: readOnly("Load a view's data"),
		Meta:        mcp.Meta{"ui": map[string]any{"visibility": []string{"app"}}},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in mcpViewDataInput) (*mcp.CallToolResult, any, error) {
		load, ok := s.viewData[in.Tool]
		if !ok {
			return nil, nil, fmt.Errorf("no view for tool %q", in.Tool)
		}
		if in.Arguments == nil {
			in.Arguments = map[string]any{}
		}
		arguments, err := json.Marshal(in.Arguments)
		if err != nil {
			return nil, nil, err
		}
		data, err := load(ctx, arguments)
		if err != nil {
			return nil, nil, err
		}
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: "Loaded."}}, StructuredContent: data}, nil, nil
	})

	mcpViewTool(s, server, &mcp.Tool{
		Name:        "show_runs",
		Description: "Show the user a table of recent workflow runs that they can filter and search, as the console's run list does.",
		Annotations: readOnly("Show workflow runs"), Meta: view("runs", "show_runs"),
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in mcpViewRunsInput) (*mcp.CallToolResult, map[string]any, error) {
		return s.viewRuns(ctx, in)
	})
	mcpViewTool(s, server, &mcp.Tool{
		Name: "show_run",
		Description: "Show the user one workflow run as a page: its jobs, each job's steps with durations, a timeline of queueing and running, " +
			"and step logs on demand.",
		Annotations: readOnly("Show a workflow run"), Meta: view("run", "show_run"),
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in mcpRunInput) (*mcp.CallToolResult, map[string]any, error) {
		return s.viewRun(ctx, in)
	})
	mcpViewTool(s, server, &mcp.Tool{
		Name:        "show_checks",
		Description: "Show the user the checks of one commit: every workflow that ran for it and the state of each job, as a pull request lists them.",
		Annotations: readOnly("Show a commit's checks"), Meta: view("checks", "show_checks"),
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in mcpViewChecksInput) (*mcp.CallToolResult, map[string]any, error) {
		return s.viewChecks(ctx, in)
	})
	mcpViewTool(s, server, &mcp.Tool{
		Name: "chart_duration_trends",
		Description: "Chart the daily median duration of a repository's jobs or workflows as small charts on one time axis, " +
			"to see which got slower and when. Pass markers for merges, deploys or runner changes to line them up with the changes.",
		Annotations: readOnly("Chart duration trends"), Meta: view("trends", "chart_duration_trends"),
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in mcpViewTrendsInput) (*mcp.CallToolResult, map[string]any, error) {
		return s.viewTrends(ctx, in)
	})
	mcpViewTool(s, server, &mcp.Tool{
		Name:        "show_status",
		Description: "Show the user a status board for a repository or the organization: recent runs, slowest jobs and workflows, what is slowing down, and cache use.",
		Annotations: readOnly("Show CI status"), Meta: view("status", "show_status"),
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in mcpViewStatusInput) (*mcp.CallToolResult, map[string]any, error) {
		return s.viewStatus(ctx, in)
	})
	mcpViewTool(s, server, &mcp.Tool{
		Name:        "show_cache",
		Description: "Show the user a repository's build cache: use against the quota, size by cache type, and a table of entries to sort and search.",
		Annotations: readOnly("Show the build cache"), Meta: view("cache", "show_cache"),
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in mcpViewCacheInput) (*mcp.CallToolResult, map[string]any, error) {
		return s.viewCache(ctx, in)
	})
	mcpViewTool(s, server, &mcp.Tool{
		Name:        "show_test_results",
		Description: "Show the user the tests one job reported: counts by outcome, failures with their messages, and the slowest tests, with search.",
		Annotations: readOnly("Show test results"), Meta: view("tests", "show_test_results"),
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in mcpTestsInput) (*mcp.CallToolResult, map[string]any, error) {
		return s.viewTests(ctx, in)
	})
	mcpViewTool(s, server, &mcp.Tool{
		Name:        "show_job_logs",
		Description: "Show the user a job's log in a scrollable viewer with search, a step list and level filters. To read log lines yourself use get_job_logs.",
		Annotations: readOnly("Show job logs"), Meta: view("logs", "show_job_logs"),
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in mcpViewLogsInput) (*mcp.CallToolResult, map[string]any, error) {
		return s.viewJobLogs(ctx, in)
	})
	mcpViewTool(s, server, &mcp.Tool{
		Name:        "show_runner_sizing",
		Description: "Show the user how much of its runner each job of a run used: average and peak CPU and memory against the runner's size, to right-size runners.",
		Annotations: readOnly("Show runner sizing"), Meta: view("sizing", "show_runner_sizing"),
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in mcpRunInput) (*mcp.CallToolResult, mcpRunMetricsOutput, error) {
		return s.viewSizing(ctx, in)
	})
}
