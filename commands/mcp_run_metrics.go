package commands

import (
	"bytes"
	"cmp"
	"context"
	_ "embed"
	"fmt"
	"math"
	"net/url"
	"slices"
	"strings"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	mcpRunMetricsViewURI = "ui://avrea/run-metrics/v1.html"
	// Jobs charted for one run. The longest are kept, since they decide how
	// long the run takes.
	mcpMaxRunMetricJobs = 40
	// Points for all jobs and metrics together, so that a run with many jobs
	// is not a larger result than a run with few.
	mcpRunMetricPoints   = 2400
	mcpRunMetricRequests = 12
	// Jobs named in the text result; the rest are in the structured result.
	mcpRunMetricTextJobs = 15
)

//go:embed mcp/run_metrics.html
var mcpRunMetricsView string

type mcpRunMetricsInput struct {
	Organization string   `json:"organization,omitempty" jsonschema:"Organization slug or ID. Defaults to the one get_context reports."`
	Run          string   `json:"run" jsonschema:"Avrea run ID, GitHub run ID, or GitHub Actions run URL."`
	Sources      []string `json:"sources,omitempty" jsonschema:"Metrics to chart: cpu, memory, filesystem, load, disk-io, disk-ops, network. Default cpu and memory."`
}

type mcpRunMetricsJob struct {
	JobID           string            `json:"job_id"`
	Name            string            `json:"name"`
	Conclusion      string            `json:"conclusion"`
	DurationSeconds float64           `json:"duration_seconds"`
	Runner          string            `json:"runner"`
	Series          []mcpMetricSeries `json:"series" jsonschema:"One per metric, in the order asked for. Points are [seconds since the run's first sample, value]."`
}

type mcpRunMetricsOutput struct {
	RunID           string             `json:"run_id"`
	Repository      string             `json:"repository"`
	Workflow        string             `json:"workflow"`
	Title           string             `json:"title"`
	Conclusion      string             `json:"conclusion"`
	DurationSeconds float64            `json:"duration_seconds"`
	URL             string             `json:"url"`
	JobURLPrefix    string             `json:"job_url_prefix" jsonschema:"Append a job_id for the job's page."`
	Sources         []string           `json:"sources"`
	Jobs            []mcpRunMetricsJob `json:"jobs" jsonschema:"Jobs that have samples, longest first."`
	JobsWithout     int                `json:"jobs_without_samples" jsonschema:"Jobs with no samples: they ran on GitHub-hosted runners, or this Avrea host has no runner execution for them."`
	JobsOmitted     int                `json:"jobs_omitted" jsonschema:"Jobs left out because the run has more than the limit; the shortest are omitted."`
}

// mcpRoundMetric keeps three significant digits, which is more than a chart
// shows and keeps the result small.
func mcpRoundMetric(value float64) float64 {
	if value == 0 {
		return 0
	}
	scale := math.Pow(10, 2-math.Floor(math.Log10(math.Abs(value))))
	return math.Round(value*scale) / scale
}

// mcpRunMetrics reads the runner metrics of every job of a run, on one time
// axis, to show which jobs were short of resources and when.
func (s *mcpState) mcpRunMetrics(ctx context.Context, in mcpRunMetricsInput) (*mcp.CallToolResult, mcpRunMetricsOutput, error) {
	result := mcpRunMetricsOutput{Jobs: []mcpRunMetricsJob{}, Sources: []string{}}
	for _, source := range in.Sources {
		if !slices.Contains(metricSources, source) {
			return nil, result, fmt.Errorf("sources must be from: %s", strings.Join(metricSources, ", "))
		}
		if !slices.Contains(result.Sources, source) {
			result.Sources = append(result.Sources, source)
		}
	}
	if len(result.Sources) == 0 {
		result.Sources = []string{"cpu", "memory"}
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
	ref, orgID, err := referenceAndOrg(ctx, d, cfg, api, in.Run, s.organization(ctx, in.Organization))
	if err != nil {
		return nil, result, err
	}
	record, err := resolveRun(ctx, cfg, api, orgID, ref, []string{"jobs", "workflow"}, "get workflow run")
	if err != nil {
		return nil, result, err
	}
	repository, _ := record["repository"].(map[string]any)
	result.RunID, result.Repository = fieldText(record, "run_id"), fieldText(repository, "full_name")
	result.Workflow, result.Title = fieldText(record, "workflow_name"), fieldText(record, "display_title")
	result.Conclusion = cmp.Or(fieldText(record, "conclusion"), fieldText(record, "status"))
	result.DurationSeconds = metricNumber(record["duration_seconds"])
	if slug := orgSlug(ctx, cfg, api, orgID); slug != "" {
		base := consoleURL(cfg.Host) + "/org/" + url.PathEscape(slug)
		result.URL, result.JobURLPrefix = base+"/runs/"+url.PathEscape(result.RunID), base+"/jobs/"
	}

	jobs := objectList(record["jobs"])
	slices.SortStableFunc(jobs, func(a, b map[string]any) int {
		return cmp.Compare(metricNumber(b["duration_seconds"]), metricNumber(a["duration_seconds"]))
	})
	if len(jobs) > mcpMaxRunMetricJobs {
		result.JobsOmitted, jobs = len(jobs)-mcpMaxRunMetricJobs, jobs[:mcpMaxRunMetricJobs]
	}
	limit := max(12, mcpRunMetricPoints/max(1, len(jobs)*len(result.Sources)))
	// The API serves one metric of one job per request, so every job and
	// metric is its own request, a bounded number at a time. The first metric
	// goes first: a job without a runner execution has none of the others.
	fetched := make([][]map[string]any, len(jobs))
	failures := make([][]error, len(jobs))
	slots := make(chan struct{}, mcpRunMetricRequests)
	fetch := func(first bool) {
		var wait sync.WaitGroup
		for i, job := range jobs {
			if first {
				fetched[i], failures[i] = make([]map[string]any, len(result.Sources)), make([]error, len(result.Sources))
			} else if failures[i][0] != nil || fieldText(fetched[i][0], "_error") == "no execution" {
				continue
			}
			for n, source := range result.Sources {
				if first != (n == 0) {
					continue
				}
				wait.Go(func() {
					slots <- struct{}{}
					defer func() { <-slots }()
					metrics, err := fetchMetrics(ctx, api, orgID, fieldText(job, "job_id"), []string{source}, url.Values{})
					fetched[i][n], failures[i][n] = metrics[source], err
				})
			}
		}
		wait.Wait()
	}
	fetch(true)
	fetch(false)
	formats := make([]func(float64) string, len(result.Sources))
	origin := math.Inf(1)
	for i, job := range jobs {
		_, ram, runner := runnerSpecs(job)
		item := mcpRunMetricsJob{
			JobID: fieldText(job, "job_id"), Name: fieldText(job, "job_name"), Conclusion: cmp.Or(fieldText(job, "conclusion"), fieldText(job, "state")),
			DurationSeconds: metricNumber(job["duration_seconds"]), Runner: runner,
		}
		sampled := false
		for n, source := range result.Sources {
			if failures[i][n] != nil {
				return nil, result, apiError(cfg, failures[i][n], "get metrics")
			}
			series, format, err := mcpSeriesOf(source, fetched[i][n], ram, limit)
			if err != nil {
				return nil, result, err
			}
			if len(series.Points) > 0 {
				// A rate's unit comes with the samples, so keep the writer
				// of a series that has them.
				sampled, origin, formats[n] = true, min(origin, series.Points[0][0]), format
			}
			item.Series = append(item.Series, series)
		}
		if !sampled {
			result.JobsWithout++
			continue
		}
		result.Jobs = append(result.Jobs, item)
	}
	for _, job := range result.Jobs {
		for n := range job.Series {
			series := &job.Series[n]
			series.Average, series.Peak, series.Last = mcpRoundMetric(series.Average), mcpRoundMetric(series.Peak), mcpRoundMetric(series.Last)
			for i := range series.Points {
				series.Points[i] = [2]float64{series.Points[i][0] - origin, mcpRoundMetric(series.Points[i][1])}
			}
		}
	}

	text := []string{fmt.Sprintf("Runner metrics (%s) for the %d jobs of %s run %s (%s, %s) that have samples.", strings.Join(result.Sources, ", "),
		len(result.Jobs), result.Workflow, result.RunID, result.Conclusion, formatDuration(result.DurationSeconds))}
	if len(result.Jobs) == 0 {
		text[0] = fmt.Sprintf("No job of %s run %s (%s, %s) has runner metric samples.",
			result.Workflow, result.RunID, result.Conclusion, formatDuration(result.DurationSeconds))
	}
	for i, job := range result.Jobs {
		if i == mcpRunMetricTextJobs {
			text = append(text, fmt.Sprintf("%d shorter jobs are in the structured result.", len(result.Jobs)-i))
			break
		}
		parts := []string{}
		for n, series := range job.Series {
			if len(series.Points) == 0 {
				parts = append(parts, series.Source+" no samples")
				continue
			}
			part := fmt.Sprintf("%s average %s, peak %s", series.Source, formats[n](series.Average), formats[n](series.Peak))
			if series.Capacity > 0 {
				part += " of " + formats[n](series.Capacity)
			}
			parts = append(parts, part)
		}
		text = append(text, fmt.Sprintf("%s (%s, %s): %s.", job.Name, job.Conclusion, formatDuration(job.DurationSeconds), strings.Join(parts, "; ")))
	}
	if result.JobsWithout > 0 {
		text = append(text, fmt.Sprintf("%d jobs have no samples: they ran on GitHub-hosted runners, or this Avrea host has no runner execution for them.", result.JobsWithout))
	}
	if result.JobsOmitted > 0 {
		text = append(text, fmt.Sprintf("%d of the shortest jobs were left out.", result.JobsOmitted))
	}
	if result.URL != "" {
		text = append(text, "Run page: "+result.URL)
	}
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: strings.Join(text, "\n")}}}, result, nil
}
