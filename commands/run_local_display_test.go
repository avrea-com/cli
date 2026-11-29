package commands

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/avrea-com/cli/config"
)

const (
	localChangesRun      = "run-019a0000000070008000000000000011"
	localDetachedRun     = "run-019a0000000070008000000000000012"
	localPushedRun       = "run-019a0000000070008000000000000013"
	localChangesWorkflow = "wfl-019a0000000070008000000000000014"
	localChangesSHA      = "0123456789abcdef0123456789abcdef01234567"
	localPushedSHA       = "89abcdef0123456789abcdef0123456789abcdef"
	localRepositoryID    = "rep-019a0000000070008000000000000002"
)

// localChangesRuns are two runs of local changes, one taken from a branch and
// one from a detached checkout, and an ordinary run of a pushed branch. All
// three belong to a GitHub repository, so any branch or commit link they get
// points at github.com.
func localChangesRuns() []map[string]any {
	repository := map[string]any{"id": localRepositoryID, "full_name": "acme/widgets", "platform": "github"}
	workflow := map[string]any{"workflow_id": localChangesWorkflow, "name": "CI"}
	base := func(id, title string) map[string]any {
		return map[string]any{
			"run_id": id, "display_title": title, "status": "completed", "conclusion": "success",
			"created_at": "2026-10-30T11:00:00Z", "duration_seconds": 60, "repository": repository, "workflow": workflow,
		}
	}
	local := base(localChangesRun, "Local change")
	for k, v := range map[string]any{"ci_provider": "avrea_ci", "dirty": true, "event": "dirty_dispatch", "head_branch": nil, "head_sha": localChangesSHA, "source_branch": "feature/login", "simulated_event": "push"} {
		local[k] = v
	}
	detached := base(localDetachedRun, "Detached change")
	for k, v := range map[string]any{"ci_provider": "avrea_ci", "dirty": true, "event": "dirty_dispatch", "head_branch": nil, "head_sha": localChangesSHA, "source_branch": nil, "simulated_event": "pull_request"} {
		detached[k] = v
	}
	pushed := base(localPushedRun, "Pushed change")
	for k, v := range map[string]any{"ci_provider": "github_actions", "dirty": false, "event": "push", "head_branch": "main", "head_sha": localPushedSHA, "source_branch": "main", "simulated_event": nil} {
		pushed[k] = v
	}
	return []map[string]any{local, detached, pushed}
}

func localChangesDeps(t *testing.T, terminal bool) (Dependencies, func() string) {
	t.Helper()
	runs := localChangesRuns()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var data any = []any{}
		switch path := r.URL.Path; {
		case strings.HasSuffix(path, "/users/me/organizations"):
			data = []any{map[string]any{"organization_id": inspectionOrg, "slug": "acme"}}
		case strings.HasSuffix(path, "/workflow-runs/aggregate") && r.URL.Query().Get("workflow_ids") != "":
			data = []any{map[string]any{"workflow": map[string]any{"workflow_id": localChangesWorkflow, "name": "CI", "repository_full_name": "acme/widgets"}, "run_count": 3, "completed_count": 3}}
		case strings.HasSuffix(path, "/workflow-runs"):
			data = runs
		default:
			for _, run := range runs {
				if strings.HasSuffix(path, "/workflow-runs/"+run["run_id"].(string)) {
					data = run
				}
			}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": data})
	}))
	t.Cleanup(server.Close)
	d, stdout, stderr := testDeps(t)
	d.IsTerminal = func() bool { return terminal }
	d.GitRemote = func(context.Context) (string, error) { return "", nil }
	d.Now = func() time.Time { return time.Date(2026, 10, 30, 12, 0, 0, 0, time.UTC) }
	d.LoadConfig = func() (config.Config, error) {
		return config.Config{Host: server.URL, Token: "avr_fixture", Org: inspectionOrg}, nil
	}
	return d, func() string { return stdout.String() + stderr.String() }
}

func runLocalChangesCommand(t *testing.T, terminal bool, args ...string) string {
	t.Helper()
	d, output := localChangesDeps(t, terminal)
	if code := Execute(t.Context(), args, d); code != 0 {
		t.Fatal(code, output())
	}
	return output()
}

// requireLocalChangesShown checks a display of every fixture run: the runs of
// local changes show their source branch, or (detached), and their simulated
// event, and get no GitHub branch or commit link, while the pushed run keeps
// its branch link.
func requireLocalChangesShown(t *testing.T, got string, links bool) {
	t.Helper()
	for _, want := range []string{"feature/login", "push (local changes)", "(detached)", "pull_request (local changes)"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
	for _, unwanted := range []string{"dirty_dispatch", "github.com/acme/widgets/tree/feature", "github.com/acme/widgets/commit/" + localChangesSHA} {
		if strings.Contains(got, unwanted) {
			t.Errorf("unexpected %q in:\n%s", unwanted, got)
		}
	}
	if links != strings.Contains(got, "https://github.com/acme/widgets/tree/main") {
		t.Errorf("pushed run branch link present = %v, want %v:\n%s", !links, links, got)
	}
}

func TestRunListShowsRunsOfLocalChanges(t *testing.T) {
	for _, terminal := range []bool{false, true} {
		got := runLocalChangesCommand(t, terminal, "run", "list")
		requireLocalChangesShown(t, got, terminal)
	}
}

func TestRunListJSONOffersLocalChangesFields(t *testing.T) {
	got := runLocalChangesCommand(t, false, "run", "list", "--json", "run_id,dirty,source_branch,simulated_event")
	var rows []map[string]any
	if err := json.Unmarshal([]byte(got), &rows); err != nil {
		t.Fatal(err, got)
	}
	if len(rows) != 3 || rows[0]["dirty"] != true || rows[0]["source_branch"] != "feature/login" || rows[0]["simulated_event"] != "push" ||
		rows[1]["source_branch"] != nil || rows[2]["dirty"] != false {
		t.Fatal(rows)
	}
}

func TestStatusShowsRunsOfLocalChanges(t *testing.T) {
	d, output := localChangesDeps(t, true)
	if code := Execute(t.Context(), []string{"status"}, d); code != 0 {
		t.Fatal(code, output())
	}
	requireLocalChangesShown(t, output(), true)
}

func TestWorkflowViewShowsRunsOfLocalChanges(t *testing.T) {
	got := runLocalChangesCommand(t, true, "workflow", "view", localChangesWorkflow)
	requireLocalChangesShown(t, got, true)
}

func TestRunViewRecentRunsShowLocalChangesBranch(t *testing.T) {
	got := runLocalChangesCommand(t, true, "run", "view")
	if !strings.Contains(got, "-- feature/login --") || !strings.Contains(got, "-- (detached) --") || !strings.Contains(got, "-- main --") {
		t.Fatal(got)
	}
}

func TestRunViewShowsARunOfLocalChanges(t *testing.T) {
	for _, tt := range []struct{ run, branch, event string }{
		{localChangesRun, "feature/login", "push (local changes)"},
		{localDetachedRun, "(detached)", "pull_request (local changes)"},
	} {
		for _, terminal := range []bool{false, true} {
			got := runLocalChangesCommand(t, terminal, "run", "view", tt.run)
			// A link would wrap the value in an OSC 8 sequence right after
			// the label, so the plain value there proves there is none.
			for _, want := range []string{"Branch      " + tt.branch + "\n", "Event       " + tt.event + "\n", "Commit      " + localChangesSHA[:8] + "\n"} {
				if !strings.Contains(got, want) {
					t.Errorf("%s terminal=%v: missing %q in:\n%s", tt.run, terminal, want, got)
				}
			}
			if strings.Contains(got, "github.com") || strings.Contains(got, "dirty_dispatch") {
				t.Errorf("%s terminal=%v: unexpected GitHub link or raw event:\n%s", tt.run, terminal, got)
			}
		}
	}
}

func TestRunViewLinksAPushedRunsBranchAndCommit(t *testing.T) {
	got := runLocalChangesCommand(t, true, "run", "view", localPushedRun)
	for _, want := range []string{"https://github.com/acme/widgets/tree/main", "https://github.com/acme/widgets/commit/" + localPushedSHA, "Event       push\n"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
}

func TestARunOfLocalChangesWithoutASimulatedEventHasNoLeadingSpace(t *testing.T) {
	for run, want := range map[string]string{
		"pull_request": "pull_request (local changes)",
		"":             "(local changes)",
	} {
		got := runDisplayRef(map[string]any{"dirty": true, "source_branch": "feature/login", "simulated_event": run}).event
		if got != want {
			t.Errorf("%q: %q", run, got)
		}
	}
	if got := runDisplayRef(map[string]any{"dirty": true}).event; got != "(local changes)" {
		t.Errorf("absent: %q", got)
	}
}
