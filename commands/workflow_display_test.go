package commands

import (
	"strings"
	"testing"
	"time"
)

func TestWorkflowRecentRunsShowTheLongestTitleAndBranchInFull(t *testing.T) {
	d, stdout, _ := testDeps(t)
	d.Now = func() time.Time { return time.Date(2026, 10, 30, 12, 0, 0, 0, time.UTC) }
	rows := []map[string]any{
		{"run_id": inspectionRun, "display_title": "Fix the login form", "head_branch": "feature/login", "event": "push", "created_at": "2026-10-30T11:00:00Z"},
		{"run_id": inspectionRun, "display_title": "Short", "head_branch": "main", "event": "push", "created_at": "2026-10-30T11:00:00Z"},
	}
	if err := renderWorkflowRecent(d, rows, "", ""); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Fix the login form", "feature/login"} {
		if !strings.Contains(stdout.String(), want) {
			t.Errorf("missing %q in:\n%s", want, stdout)
		}
	}
}
