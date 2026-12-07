package commands

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/avrea-com/cli/client"
	"github.com/avrea-com/cli/config"
)

func TestDiagnosticsConcurrentEvidenceAndGeneratedWindow(t *testing.T) {
	d, _, _ := testDeps(t)
	generated := time.Date(2026, 10, 29, 12, 0, 0, 123456000, time.UTC)
	d.Now = func() time.Time { return generated }
	d = d.defaults()
	var arrived atomic.Int32
	ready := make(chan struct{})
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if arrived.Add(1) == 3 {
			close(ready)
		}
		select {
		case <-ready:
		case <-r.Context().Done():
			return
		}
		if strings.HasSuffix(r.URL.Path, "/aggregate") {
			if r.URL.Query().Get("created_after") != "2026-09-29T12:00:00.123456Z" || r.URL.Query().Get("created_before") != "2026-10-29T12:00:00.123455Z" {
				t.Error(r.URL)
			}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": []any{}})
	}))
	defer server.Close()
	cfg := config.Config{Host: server.URL, Token: "avr_fixture"}
	report, err := buildRunDiagnostics(ctx, d, client.New(cfg, nil, "fixture"), inspectionOrg, map[string]any{
		"run_id": inspectionRun, "repository_id": "rep-019a0000000070008000000000000002",
		"platform_workflow_id": json.Number("42"), "status": "completed",
	})
	if err != nil {
		t.Fatal(err)
	}
	if arrived.Load() != 3 {
		t.Fatal(arrived.Load())
	}
	baseline := diagnosticObject(report["baseline"])
	if baseline["window_end"] != "2026-10-29T12:00:00.123456Z" || baseline["window_start"] != "2026-09-29T12:00:00.123456Z" {
		t.Fatal(baseline)
	}
	warnings := objectList(report["warnings"])
	if len(warnings) != 1 || warnings[0]["code"] != "baseline_target_time_missing" || report["complete"] != false {
		t.Fatal(warnings, report["complete"])
	}
}

func TestDiagnosticsCancellationIsNotAnIncompleteSuccess(t *testing.T) {
	d, _, stderr := testDeps(t)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/metrics") {
			cancel()
			<-r.Context().Done()
			return
		}
		response := map[string]any{"data": []any{}}
		if strings.HasSuffix(r.URL.Path, inspectionRun) {
			response["data"] = map[string]any{"run_id": inspectionRun, "created_at": "2026-01-01T00:00:00Z", "status": "completed"}
		}
		_ = json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()
	d.LoadConfig = func() (config.Config, error) {
		return config.Config{Host: server.URL, Token: "avr_fixture", Org: inspectionOrg}, nil
	}
	if code := Execute(ctx, []string{"run", "diagnose", inspectionRun, "--json"}, d); code != 130 {
		t.Fatal(code, stderr)
	}
}

func TestDiagnosticsTimingUsesCompletionSourceAndRejectsRegression(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 30, 0, time.UTC)
	timing, skew := diagnosticTiming("2026-01-01T00:00:01Z", "2026-01-01T00:00:05Z", "2026-01-01T00:00:03Z", "2026-01-01T00:00:10Z", now, true, "updated_at")
	if !skew || timing["queue_seconds"] != json.Number("4.0") || timing["execution_seconds"] != nil || timing["start_offset_seconds"] != nil || timing["execution_end_source"] != "updated_at" {
		t.Fatal(timing, skew)
	}
	timing, skew = diagnosticTiming(nil, "2026-01-01T00:00:05Z", nil, nil, now, false, "completed_at")
	if skew || timing["execution_seconds"] != json.Number("25.0") || timing["execution_end_source"] != "generated_at" {
		t.Fatal(timing, skew)
	}
}

func TestDiagnosticsAvreaCIRunUsesWorkflowIDBaseline(t *testing.T) {
	d, stdout, stderr := testDeps(t)
	const workflow = "wfl-019a0000000070008000000000000003"
	var aggregate atomic.Value
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := map[string]any{"data": []any{}}
		switch {
		case strings.HasSuffix(r.URL.Path, inspectionRun):
			response["data"] = map[string]any{
				"run_id": inspectionRun, "ci_provider": "avrea_ci", "created_at": "2026-01-01T00:00:00Z", "status": "completed",
				"repository_id": "rep-019a0000000070008000000000000002", "platform_workflow_id": nil,
				"workflow": map[string]any{"workflow_id": workflow, "platform_id": nil},
			}
		case strings.HasSuffix(r.URL.Path, "/aggregate"):
			aggregate.Store(r.URL.Query())
			response["data"] = []any{map[string]any{"success_count": 4, "success_median_duration_seconds": 60.0, "success_p95_duration_seconds": 90.0}}
		}
		_ = json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()
	d.LoadConfig = func() (config.Config, error) {
		return config.Config{Host: server.URL, Token: "avr_fixture", Org: inspectionOrg}, nil
	}
	if code := Execute(t.Context(), []string{"run", "diagnose", inspectionRun, "--json"}, d); code != 0 {
		t.Fatal(code, stderr)
	}
	query, _ := aggregate.Load().(url.Values)
	if query.Get("workflow_ids") != workflow || query.Has("workflow_platform_ids") {
		t.Fatal(query)
	}
	var report map[string]any
	if err := json.Unmarshal(stdout.Bytes(), &report); err != nil {
		t.Fatal(err)
	}
	baseline := diagnosticObject(report["baseline"])
	if baseline["status"] != "complete" || baseline["sample_count"] != float64(4) || report["complete"] != true {
		t.Fatal(baseline, report["warnings"])
	}
}

func diagnosticsJobsServer(t *testing.T, jobs []any) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := map[string]any{"data": []any{}}
		switch {
		case strings.HasSuffix(r.URL.Path, inspectionRun):
			response["data"] = map[string]any{"run_id": inspectionRun, "created_at": "2026-01-01T00:00:00Z", "status": "in_progress"}
		case strings.HasSuffix(r.URL.Path, "/jobs"):
			response["data"] = jobs
		}
		_ = json.NewEncoder(w).Encode(response)
	}))
}

func diagnosticsStepServer(t *testing.T) *httptest.Server {
	t.Helper()
	step := func(name, status string, conclusion any) map[string]any {
		return map[string]any{"name": name, "status": status, "conclusion": conclusion}
	}
	passed := func(name string, seconds int) map[string]any {
		s := step(name, "completed", "success")
		s["started_at"], s["completed_at"] = "2026-01-01T00:00:00Z", time.Date(2026, 1, 1, 0, 0, seconds, 0, time.UTC).Format(time.RFC3339)
		return s
	}
	return diagnosticsJobsServer(t, []any{
		map[string]any{
			"job_id": inspectionJob, "job_name": "build", "state": "completed", "conclusion": "failure", "running_on_avrea": false,
			"steps": []any{
				step("Set up job", "completed", "success"),
				step("Lint", "completed", "skipped"),
				step("Compile", "completed", "failure"),
				step("Upload", "completed", "cancelled"),
			},
		},
		map[string]any{
			"job_id": "job-019a0000000070008000000000000006", "job_name": "test", "state": "in_progress", "conclusion": nil, "running_on_avrea": false,
			"steps": []any{
				step("Set up job", "completed", "success"),
				step("Run tests", "in_progress", nil),
				step("Report", "queued", nil),
			},
		},
		map[string]any{
			"job_id": "job-019a0000000070008000000000000007", "job_name": "package", "state": "completed", "conclusion": "success", "running_on_avrea": false,
			"started_at": "2026-01-01T00:00:00Z", "completed_at": "2026-01-01T00:06:40Z",
			"steps": []any{
				passed("Checkout", 2),
				passed("Restore cache", 40),
				passed("Build", 300),
				passed("Sign", 1),
				passed("Upload", 20),
			},
		},
		map[string]any{
			"job_id": "job-019a0000000070008000000000000008", "job_name": "shards", "state": "completed", "conclusion": "success", "running_on_avrea": false,
			"started_at": "2026-01-01T00:00:00Z", "completed_at": "2026-01-01T00:01:40Z",
			"steps": []any{
				passed("Shard 1", 20),
				passed("Shard 2", 30),
				passed("Shard 3", 25),
				passed("Shard 4", 15),
			},
		},
	})
}

func TestDiagnosticsReportOmitsStepsThatDoNotExplainTheRun(t *testing.T) {
	d, stdout, stderr := testDeps(t)
	server := diagnosticsStepServer(t)
	defer server.Close()
	d.LoadConfig = func() (config.Config, error) {
		return config.Config{Host: server.URL, Token: "avr_fixture", Org: inspectionOrg}, nil
	}
	if code := Execute(t.Context(), []string{"run", "diagnose", inspectionRun, "--json"}, d); code != 0 {
		t.Fatal(code, stderr)
	}
	var report map[string]any
	if err := json.Unmarshal(stdout.Bytes(), &report); err != nil {
		t.Fatal(err)
	}
	if bounds := diagnosticObject(report["bounds"]); bounds["max_slow_steps"] != float64(3) || bounds["slow_step_share"] != 0.1 {
		t.Fatal(bounds)
	}
	jobs := objectList(report["jobs"])
	if len(jobs) != 4 {
		t.Fatal(jobs)
	}
	for i, want := range []struct {
		names   []string
		omitted float64
	}{{[]string{"Compile", "Upload"}, 2}, {[]string{"Run tests"}, 2}, {[]string{"Restore cache", "Build"}, 3}, {[]string{"Shard 1", "Shard 2", "Shard 3"}, 1}} {
		names := []string{}
		for _, entry := range objectList(jobs[i]["steps"]) {
			names = append(names, fieldText(diagnosticObject(entry["step"]), "name"))
		}
		if strings.Join(names, ",") != strings.Join(want.names, ",") || jobs[i]["steps_omitted"] != want.omitted || jobs[i]["steps_truncated"] != false {
			t.Fatal(i, names, jobs[i]["steps_omitted"], jobs[i]["steps_truncated"])
		}
	}
}

func TestDiagnosticsTextNamesOnlyFailedSteps(t *testing.T) {
	d, stdout, stderr := testDeps(t)
	server := diagnosticsStepServer(t)
	defer server.Close()
	d.LoadConfig = func() (config.Config, error) {
		return config.Config{Host: server.URL, Token: "avr_fixture", Org: inspectionOrg}, nil
	}
	if code := Execute(t.Context(), []string{"run", "diagnose", inspectionRun}, d); code != 0 {
		t.Fatal(code, stderr)
	}
	out := stdout.String()
	for _, want := range []string{"Failed step: Compile", "Failed step: Upload", "Slow step: Restore cache", "Slow step: Build", "Slow step: Shard 2"} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q in:\n%s", want, out)
		}
	}
	for _, unwanted := range []string{"Set up job", "Lint", "Run tests", "Report", "Checkout", "Sign", "Slow step: Upload", "Shard 4"} {
		if strings.Contains(out, unwanted) {
			t.Fatalf("unexpected %q in:\n%s", unwanted, out)
		}
	}
}

func TestDiagnosticsCountsOmittedStepsPastTheStepBound(t *testing.T) {
	d, stdout, stderr := testDeps(t)
	steps := []any{}
	for range diagnosticMaxSteps + 1 {
		steps = append(steps, map[string]any{"name": "Cancelled", "status": "completed", "conclusion": "cancelled"})
	}
	steps = append(steps, map[string]any{"name": "Cleanup", "status": "completed", "conclusion": "skipped"})
	server := diagnosticsJobsServer(t, []any{map[string]any{
		"job_id": inspectionJob, "job_name": "build", "state": "completed", "conclusion": "cancelled", "running_on_avrea": false, "steps": steps,
	}})
	defer server.Close()
	d.LoadConfig = func() (config.Config, error) {
		return config.Config{Host: server.URL, Token: "avr_fixture", Org: inspectionOrg}, nil
	}
	if code := Execute(t.Context(), []string{"run", "diagnose", inspectionRun, "--json"}, d); code != 0 {
		t.Fatal(code, stderr)
	}
	var report map[string]any
	if err := json.Unmarshal(stdout.Bytes(), &report); err != nil {
		t.Fatal(err)
	}
	job := objectList(report["jobs"])[0]
	if len(objectList(job["steps"])) != diagnosticMaxSteps || job["steps_truncated"] != true || job["steps_omitted"] != float64(1) {
		t.Fatal(len(objectList(job["steps"])), job["steps_truncated"], job["steps_omitted"])
	}
}
