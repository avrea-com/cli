package commands

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
)

// Output that the API filed one step late: the failed step "test" holds only
// its command, and its error sits under the step after it.
var mcpShiftedLog = []map[string]any{
	{"line_number": 1, "step_name": "build", "level": "info", "content": "compiling"},
	{"line_number": 2, "step_name": "test", "level": "info", "content": "Run pytest"},
	{"line_number": 3, "step_name": "upload", "level": "info", "content": "FAILED test_login"},
	{"line_number": 4, "step_name": "upload", "level": "info", "content": "Process completed with exit code 1."},
	{"line_number": 5, "step_name": "cleanup", "level": "info", "content": "Cleaning up"},
}

func TestMCPJobLogsKeepTheStepAfterAFailedOneAndPageBack(t *testing.T) {
	var searches []map[string]any
	session := mcpTestSession(t, mcpTestLogAPI(t, mcpShiftedLog, &searches))

	result, raw := mcpTestCall(t, session, "get_job_logs", map[string]any{"job": mcpTestJob})
	if raw.IsError || result["log"] != "Run pytest\nFAILED test_login\nProcess completed with exit code 1." || result["first_line"] != float64(1) {
		t.Fatal(mcpTestText(raw), result)
	}

	// A truncated result says where it starts, and that pages back.
	result, _ = mcpTestCall(t, session, "get_job_logs", map[string]any{"job": mcpTestJob, "tail_lines": 1})
	if result["log"] != "Process completed with exit code 1." || result["truncated"] != true || result["first_line"] != float64(3) {
		t.Fatal(result)
	}
	result, _ = mcpTestCall(t, session, "get_job_logs", map[string]any{"job": mcpTestJob, "tail_lines": 1, "before_line": 3})
	if result["log"] != "FAILED test_login" || result["first_line"] != float64(2) || result["truncated"] != true {
		t.Fatal(result)
	}
	result, _ = mcpTestCall(t, session, "get_job_logs", map[string]any{"job": mcpTestJob, "before_line": 2})
	if result["log"] != "Run pytest" || result["truncated"] != false {
		t.Fatal(result)
	}

	result, _ = mcpTestCall(t, session, "get_job_logs", map[string]any{"job": mcpTestJob, "all_steps": true, "contains": "failed"})
	if result["log"] != "FAILED test_login" || result["total_lines"] != float64(1) {
		t.Fatal(result)
	}

	_, raw = mcpTestCall(t, session, "get_job_logs", map[string]any{"job": mcpTestJob, "step": "all"})
	if text := mcpTestText(raw); !raw.IsError || !strings.Contains(text, "build; test") {
		t.Fatal("an unknown step must be refused with the step names, got", text)
	}
}

func TestMCPInvalidArgumentsNameTheAcceptedOnes(t *testing.T) {
	session := mcpTestSession(t, func(http.ResponseWriter, *http.Request) {
		t.Error("an invalid call must not reach the API")
	})
	_, raw := mcpTestCall(t, session, "get_job_logs", map[string]any{"job": mcpTestJob, "tail": 5})
	text := mcpTestText(raw)
	if !raw.IsError || !strings.Contains(text, `"tail"`) || !strings.Contains(text, "job (required)") || !strings.Contains(text, "tail_lines") {
		t.Fatal(text)
	}
}

func TestMCPListRunsTakeOneStatusAndNameTheRepositoriesThatExist(t *testing.T) {
	var statuses []string
	session := mcpTestSession(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.Contains(r.URL.Path, "resolve") && r.URL.Query().Get("name") == "acme/gone":
			w.WriteHeader(http.StatusNotFound)
			_, _ = fmt.Fprint(w, `{"detail":{"other_orgs":[{"slug":"elsewhere","organization_id":"org-019d72120c197ce895392f76978e0007"}]}}`)
		case strings.Contains(r.URL.Path, "resolve"):
			_, _ = fmt.Fprint(w, `{"data":{"repository_id":"rep-019da080d8c177ad8339d3896fc0a386","full_name":"acme/web"}}`)
		case strings.Contains(r.URL.Path, "workflow-runs"):
			if strings.Contains(r.URL.RawQuery, "failure") {
				statuses = append(statuses, r.URL.RawQuery)
			}
			_, _ = fmt.Fprint(w, `{"data":[]}`)
		default:
			_, _ = fmt.Fprint(w, `{"data":[{"full_name":"acme/web","repository_id":"rep-019da080d8c177ad8339d3896fc0a386"}]}`)
		}
	})
	_, raw := mcpTestCall(t, session, "list_runs", map[string]any{"repository": "acme/web", "status": "failure"})
	if raw.IsError || len(statuses) == 0 {
		t.Fatal("one status given as text must be accepted: ", mcpTestText(raw), statuses)
	}
	_, raw = mcpTestCall(t, session, "list_runs", map[string]any{"repository": "acme/gone"})
	text := mcpTestText(raw)
	if !raw.IsError || !strings.Contains(text, "Repositories in this organization: acme/web.") || !strings.Contains(text, "elsewhere") ||
		!strings.Contains(text, "organization argument") || strings.Contains(text, "--org") || strings.Contains(text, "Aborted") {
		t.Fatal(text)
	}
}

func TestMCPChartRunMetricsPutJobsOnOneTimeAxis(t *testing.T) {
	const long, short, hosted = "job-019e5a2e474e71c297e452279d4bcd01", "job-019e5a2e474e71c297e452279d4bcd02", "job-019e5a2e474e71c297e452279d4bcd03"
	session := mcpTestSession(t, func(w http.ResponseWriter, r *http.Request) {
		// The short job starts 30 seconds after the long one.
		start := 100
		if strings.Contains(r.URL.Path, short) {
			start = 130
		}
		switch {
		case strings.Contains(r.URL.Path, hosted) && strings.Contains(r.URL.Path, "/metrics/"):
			w.WriteHeader(http.StatusNotFound)
			_, _ = fmt.Fprint(w, `{"detail":"No execution found for job"}`)
		case strings.HasSuffix(r.URL.Path, "/metrics/cpu"):
			_, _ = fmt.Fprintf(w, `{"series":[{"labels":{"cpu":"cpu0","state":"idle"},"values":[[%d,0.75],[%d,0.25]]}]}`, start, start+10)
		case strings.HasSuffix(r.URL.Path, "/metrics/memory"):
			_, _ = fmt.Fprintf(w, `{"series":[{"labels":{"state":"used"},"values":[[%d,1073741824],[%d,2147483648]]}]}`, start, start+10)
		case strings.Contains(r.URL.Path, "/workflow-runs/"):
			job := func(id, name string, seconds int) map[string]any {
				return map[string]any{"job_id": id, "job_name": name, "conclusion": "success", "duration_seconds": seconds, "job_labels": []string{"avrea-ubuntu-24.04-2-vcpu"}}
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{
				"run_id": mcpTestRun, "status": "completed", "conclusion": "success", "workflow_name": "CI", "duration_seconds": 60,
				"repository": map[string]any{"full_name": "acme/web"},
				"jobs":       []any{job(short, "lint", 10), job(hosted, "docs", 20), job(long, "build", 40)},
			}})
		default:
			_, _ = fmt.Fprint(w, `{"data":[]}`)
		}
	})
	result, raw := mcpTestCall(t, session, "chart_run_metrics", map[string]any{"run": mcpTestRun})
	if raw.IsError {
		t.Fatal(mcpTestText(raw))
	}
	jobs, _ := result["jobs"].([]any)
	if len(jobs) != 2 || result["jobs_without_samples"] != float64(1) {
		t.Fatal(result)
	}
	series := func(job any, n int) map[string]any {
		return job.(map[string]any)["series"].([]any)[n].(map[string]any)
	}
	build, lint := jobs[0].(map[string]any), jobs[1].(map[string]any)
	if build["name"] != "build" || fmt.Sprint(series(build, 0)["points"]) != "[[0 0.25] [10 0.75]]" {
		t.Error("the longest job comes first and starts the axis:", build)
	}
	cpu, memory := series(lint, 0), series(lint, 1)
	if lint["name"] != "lint" || fmt.Sprint(cpu["points"]) != "[[30 0.25] [40 0.75]]" || cpu["peak"] != 0.75 || cpu["unit"] != "ratio" ||
		memory["peak"] != 2.15e9 || memory["capacity"] != float64(8<<30) {
		t.Error(lint)
	}
	if text := mcpTestText(raw); !strings.Contains(text, "build (success, 40s): cpu average 50%, peak 75%; memory average") || !strings.Contains(text, "1 jobs have no samples") {
		t.Error(text)
	}

	// Any metric the API has can be charted, in the order asked for.
	result, raw = mcpTestCall(t, session, "chart_run_metrics", map[string]any{"run": mcpTestRun, "sources": []string{"memory", "cpu"}})
	if raw.IsError || fmt.Sprint(result["sources"]) != "[memory cpu]" || series(result["jobs"].([]any)[0], 0)["source"] != "memory" {
		t.Error(mcpTestText(raw), result["sources"])
	}
	if _, raw = mcpTestCall(t, session, "chart_run_metrics", map[string]any{"run": mcpTestRun, "sources": "gpu"}); !raw.IsError {
		t.Error("an unknown source must be rejected")
	}
}

func TestMCPTestResultsReportADisabledRepository(t *testing.T) {
	session := mcpTestSession(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = fmt.Fprint(w, `{"detail":"Repository Tests are not enabled"}`)
	})
	result, raw := mcpTestCall(t, session, "get_test_results", map[string]any{"job": mcpTestJob})
	if raw.IsError || result["available"] != false || !strings.Contains(fmt.Sprint(result["reason"]), "not enabled") {
		t.Fatal(mcpTestText(raw), result)
	}
	_, raw = mcpTestCall(t, session, "get_test_results", map[string]any{})
	if !raw.IsError {
		t.Fatal("a call without run or job must be refused")
	}
}

func TestMCPDiagnoseRunShowsFailedJobsWithTheirLogTail(t *testing.T) {
	steps := []map[string]any{
		{"name": "build", "conclusion": "success", "number": 1}, {"name": "test", "conclusion": "failure", "number": 2},
		{"name": "upload", "conclusion": "skipped", "number": 3}, {"name": "cleanup", "conclusion": "success", "number": 4},
	}
	failed := map[string]any{"job_id": mcpTestJob, "job_name": "unit", "state": "completed", "conclusion": "failure", "duration_seconds": 40,
		"job_labels": []string{"ubuntu-latest"}, "steps": steps, "padding": strings.Repeat("x", 30000)}
	passed := map[string]any{"job_id": "job-019e5a2e474e71c297e452279d4bcdec", "job_name": "lint", "state": "completed", "conclusion": "success",
		"duration_seconds": 5, "steps": steps[:1]}
	session := mcpTestSession(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost:
			_ = json.NewEncoder(w).Encode(map[string]any{"results": mcpShiftedLog, "has_more": false})
		case strings.HasSuffix(r.URL.Path, "/jobs"):
			_ = json.NewEncoder(w).Encode(map[string]any{"data": []any{failed, passed}})
		case strings.Contains(r.URL.Path, "/workflow-runs/"):
			_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{
				"run_id": mcpTestRun, "status": "completed", "conclusion": "failure", "workflow_name": "CI", "head_branch": "main",
				"duration_seconds": 45, "created_at": "2026-01-01T00:00:00Z", "repository": map[string]any{"full_name": "acme/web"},
				"jobs": []any{failed, passed},
			}})
		case strings.Contains(r.URL.Path, mcpTestJob):
			_ = json.NewEncoder(w).Encode(map[string]any{"data": failed})
		case strings.Contains(r.URL.Path, "/jobs/"):
			_ = json.NewEncoder(w).Encode(map[string]any{"data": passed})
		default:
			_, _ = fmt.Fprint(w, `{"data":[]}`)
		}
	})
	result, raw := mcpTestCall(t, session, "diagnose_run", map[string]any{"run": mcpTestRun})
	if raw.IsError {
		t.Fatal(mcpTestText(raw))
	}
	failedJobs, _ := result["failed_jobs"].([]any)
	others, _ := result["other_jobs"].([]any)
	if result["conclusion"] != "failure" || result["repository"] != "acme/web" || len(failedJobs) != 1 || len(others) != 1 {
		t.Fatal(result)
	}
	job, _ := failedJobs[0].(map[string]any)
	tail, _ := job["log_tail"].(string)
	if job["name"] != "unit" || fmt.Sprint(job["failed_steps"]) != "[test]" || !strings.Contains(tail, "FAILED test_login") || strings.Contains(tail, "compiling") {
		t.Fatal(job)
	}
	if other, _ := others[0].(map[string]any); other["name"] != "lint" || other["log_tail"] != nil {
		t.Fatal(others)
	}
	if encoded, _ := json.Marshal(result); len(encoded) > 3000 {
		t.Fatal("the diagnosis carries API fields it should have dropped:", len(encoded), "bytes")
	}
}
