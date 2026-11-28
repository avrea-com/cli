package commands

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
)

func TestMCPSizeMatchesWhatTheViewsPrint(t *testing.T) {
	// The views' bytes(): binary units, one decimal below 100, whole above.
	for value, want := range map[float64]string{
		0:                       "0 B",
		1023:                    "1023 B",
		1024:                    "1.0 KiB",
		99.94 * 1024 * 1024:     "99.9 MiB",
		172 * 1024 * 1024:       "172 MiB",
		25 * 1024 * 1024 * 1024: "25.0 GiB",
		3 << 50:                 "3072 TiB",
	} {
		if got := mcpSize(value); got != want {
			t.Errorf("mcpSize(%v) = %q, want %q", value, got, want)
		}
	}
}

func TestMCPGetRunKeepsWhatAnAgentNeeds(t *testing.T) {
	session := mcpTestSession(t, func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.URL.Path, "/workflow-runs/") {
			_, _ = fmt.Fprint(w, `{"data":[]}`)
			return
		}
		// A record as the API returns it: mostly fields an agent has no use for.
		_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{
			"run_id": mcpTestRun, "run_attempt": 2, "status": "completed", "conclusion": "failure", "workflow_name": "CI",
			"head_branch": "main", "head_sha": "abc123", "duration_seconds": 90, "repository": map[string]any{"full_name": "acme/web", "padding": strings.Repeat("x", 4000)},
			"raw_payload": strings.Repeat("y", 20000),
			"jobs": []any{
				map[string]any{"job_id": mcpTestJob, "job_name": "test", "state": "completed", "conclusion": "failure", "running_on_avrea": true,
					"job_labels": []any{"avrea-ubuntu-24.04-2-vcpu"}, "raw": strings.Repeat("z", 20000),
					"steps": []any{
						map[string]any{"name": "Checkout", "conclusion": "success"},
						map[string]any{"name": "Unit tests", "conclusion": "failure"},
						map[string]any{"name": "Upload", "conclusion": "skipped"},
					}},
				map[string]any{"job_id": "job-2", "job_name": "lint", "state": "completed", "conclusion": "success"},
			},
		}})
	})
	result, raw := mcpTestCall(t, session, "get_run", map[string]any{"run": mcpTestRun})
	if raw.IsError {
		t.Fatal(mcpTestText(raw))
	}
	jobs, _ := result["jobs"].([]any)
	if result["conclusion"] != "failure" || result["repository"] != "acme/web" || result["attempt"] != float64(2) || len(jobs) != 2 {
		t.Fatal(result)
	}
	failed, _ := jobs[0].(map[string]any)["failed_steps"].([]any)
	if len(failed) != 1 || failed[0] != "Unit tests" || jobs[0].(map[string]any)["on_avrea"] != true {
		t.Fatal("the failed job must name its failed step only, got", jobs[0])
	}
	if encoded, _ := json.Marshal(result); len(encoded) > 2000 {
		t.Fatal("the result carries API fields it should have dropped:", len(encoded), "bytes")
	}
}

func TestMCPChartWorkflowDurationSummarizesThePeriod(t *testing.T) {
	session := mcpTestSessionWith(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/workflow-runs"):
			if r.URL.Query().Get("statuses") != "completed" || r.URL.Query().Get("created_after") == "" {
				t.Error("the tool must ask for completed runs in the period, asked", r.URL.RawQuery)
			}
			// Newest first, as the API orders them. One run belongs to another workflow.
			_, _ = fmt.Fprint(w, `{"data":[
				{"run_id":"run-4","workflow_name":"CI","created_at":"2026-01-03T10:00:00Z","duration_seconds":400,"conclusion":"failure"},
				{"run_id":"run-3","workflow_name":"CI","created_at":"2026-01-03T09:00:00Z","duration_seconds":300,"conclusion":"success"},
				{"run_id":"run-x","workflow_name":"Release","created_at":"2026-01-02T09:00:00Z","duration_seconds":9000,"conclusion":"success"},
				{"run_id":"run-2","workflow_name":"CI","created_at":"2026-01-01T11:00:00Z","duration_seconds":100,"conclusion":"success"},
				{"run_id":"run-1","workflow_name":"CI","created_at":"2026-01-01T10:00:00Z","duration_seconds":200,"conclusion":"success"}]}`)
		case strings.Contains(r.URL.Path, "/repos"):
			_, _ = fmt.Fprint(w, `{"data":{"repository_id":"rep-019a4770720070008000000000000004","full_name":"acme/web"}}`)
		default:
			_, _ = fmt.Fprint(w, `{"data":[]}`)
		}
	}, true)
	result, raw := mcpTestCall(t, session, "chart_workflow_duration", map[string]any{"repository": "acme/web", "workflow": "ci"})
	if raw.IsError {
		t.Fatal(mcpTestText(raw))
	}
	runs, _ := result["runs"].([]any)
	daily, _ := result["daily"].([]any)
	if result["run_count"] != float64(4) || result["failure_rate"] != 0.25 || len(runs) != 4 || runs[0].(map[string]any)["run_id"] != "run-1" {
		t.Fatal(result)
	}
	if len(daily) != 2 || daily[1].(map[string]any)["failures"] != float64(1) || daily[0].(map[string]any)["median_seconds"] != float64(200) {
		t.Fatal(daily)
	}
	// The model gets the summary, not the points.
	if text := mcpTestText(raw); !strings.Contains(text, "4 completed runs") || !strings.Contains(text, "25%") || strings.Contains(text, "run-1") {
		t.Fatal(text)
	}

	_, raw = mcpTestCall(t, session, "chart_workflow_duration", map[string]any{"repository": "acme/web", "workflow": "Deploy"})
	if text := mcpTestText(raw); !raw.IsError || !strings.Contains(text, "CI, Release") {
		t.Fatal("an unknown workflow must name the ones that have runs, got", text)
	}
}
