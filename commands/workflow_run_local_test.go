package commands

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/avrea-com/cli/config"
)

const (
	localRepositoryFixture = "rep-fixture"
	localRefStamp          = "0000019a00000000"
	pushTokenA             = "push.token.alpha"
	pushTokenB             = "push.token.bravo"
)

// localRunServer is a fake API for runs against local state. It issues two
// push targets, answers the dispatch with conflicts first, then a receipt.
type localRunServer struct {
	*httptest.Server
	mu          sync.Mutex
	commit      string
	dispatches  []map[string]any
	conflicts   int32
	targetsCode int
	targetsBody string
}

func newLocalRunServer(t *testing.T) *localRunServer {
	t.Helper()
	s := &localRunServer{targetsCode: http.StatusOK}
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		defer s.mu.Unlock()
		switch {
		case strings.HasSuffix(r.URL.Path, "/repos/resolve"):
			id := map[string]string{"acme/web": localRepositoryFixture, "acme/other": "rep-other"}[r.URL.Query().Get("name")]
			_, _ = io.WriteString(w, `{"data":{"repository_id":"`+id+`"}}`)
		case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/repos/"+localRepositoryFixture+"/mirror/dirty-push-targets"):
			var request map[string]any
			_ = json.NewDecoder(r.Body).Decode(&request)
			s.commit, _ = request["commit_sha"].(string)
			w.WriteHeader(s.targetsCode)
			if s.targetsBody != "" {
				_, _ = io.WriteString(w, s.targetsBody)
				return
			}
			_, _ = io.WriteString(w, `{"ref":"refs/avrea/dirty/`+localRefStamp+`-`+s.commit+`","targets":[`+
				`{"url":"https://git-a.example.test/acme/web.git","token":"`+pushTokenA+`","expires_at":"2026-10-29T12:10:00Z"},`+
				`{"url":"https://git-b.example.test/acme/web.git","token":"`+pushTokenB+`","expires_at":"2026-10-29T12:10:00Z"}]}`)
		case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/repos/"+localRepositoryFixture+"/dirty-workflow-dispatches"):
			var request map[string]any
			_ = json.NewDecoder(r.Body).Decode(&request)
			s.dispatches = append(s.dispatches, request)
			if s.conflicts > 0 {
				s.conflicts--
				w.WriteHeader(http.StatusConflict)
				_, _ = io.WriteString(w, `{"detail":"The snapshot is not on every mirror yet; push it to every target and retry"}`)
				return
			}
			w.WriteHeader(http.StatusAccepted)
			response, _ := json.Marshal(map[string]any{"data": map[string]any{"workflow": request["workflow"], "ref": request["ref"], "commit_sha": request["commit_sha"], "admission_id": avreaAdmissionFixture, "run_id": nil}})
			_, _ = w.Write(response)
		case strings.HasSuffix(r.URL.Path, "/workflow-admissions/"+avreaAdmissionFixture):
			_, _ = io.WriteString(w, avreaAdmission("admitted", "", avreaRunFixture))
		case strings.HasSuffix(r.URL.Path, "/workflow-runs/"+avreaRunFixture):
			_, _ = io.WriteString(w, `{"data":{"run_id":"`+avreaRunFixture+`","status":"completed","conclusion":"success","jobs":[]}}`)
		default:
			_, _ = io.WriteString(w, `{"data":[]}`)
		}
	}))
	t.Cleanup(s.Close)
	return s
}

// recordedPush is one git invocation the command ran through RunTool.
type recordedPush struct {
	args []string
	env  []string
}

// localRunDeps runs the command in a checkout of acme/web. Pushes are
// recorded instead of reaching a mirror; refuse names the hosts that reject
// them.
func localRunDeps(t *testing.T, server *localRunServer, refuse ...string) (Dependencies, *bytes.Buffer, *bytes.Buffer, *[]recordedPush) {
	t.Helper()
	d, stdout, stderr := testDeps(t)
	d.LoadConfig = func() (config.Config, error) {
		return config.Config{Host: server.URL, Token: "avr_fixture", Org: inspectionOrg}, nil
	}
	d.GitRemote = func(context.Context) (string, error) { return "https://github.com/acme/web.git", nil }
	now := time.Date(2026, 10, 29, 12, 0, 0, 0, time.UTC)
	var clock sync.Mutex
	d.Now = func() time.Time { clock.Lock(); defer clock.Unlock(); return now }
	d.Wait = func(ctx context.Context, delay time.Duration) error {
		clock.Lock()
		now = now.Add(delay)
		clock.Unlock()
		return ctx.Err()
	}
	var pushes []recordedPush
	var recording sync.Mutex
	d.RunTool = func(_ context.Context, command ToolCommand) (ToolResult, error) {
		recording.Lock()
		pushes = append(pushes, recordedPush{slices.Clone(command.Args), slices.Clone(command.Env)})
		recording.Unlock()
		for _, host := range refuse {
			if slices.ContainsFunc(command.Args, func(arg string) bool { return strings.HasPrefix(arg, "https://"+host+"/") }) {
				return ToolResult{Code: 1, Stderr: "remote: ref refs/avrea/dirty/x already exists at another commit\nTo https://" + host + "/acme/web.git\n ! [remote rejected] (pre-receive hook declined)\nerror: failed to push some refs\n"}, nil
			}
		}
		return ToolResult{}, nil
	}
	return d, stdout, stderr, &pushes
}

func TestLocalRunFlagRules(t *testing.T) {
	for _, test := range []struct {
		args    []string
		message string
	}{
		{[]string{"--local-head", "--local-changes"}, "--local-head and --local-changes cannot be used together."},
		{[]string{"--include-untracked"}, "--include-untracked requires --local-changes."},
		{[]string{"--local-head", "--include-untracked"}, "--include-untracked requires --local-changes."},
		{[]string{"--local-changes", "--allow-untracked-secrets"}, "--allow-untracked-secrets requires --include-untracked."},
		{[]string{"--local-changes", "--allow-large-untracked"}, "--allow-large-untracked requires --include-untracked."},
		{[]string{"--local-head", "--ref", "main"}, "--ref cannot be combined with --local-head or --local-changes."},
		{[]string{"--local-changes", "--include-untracked", "--ref", "main"}, "--ref cannot be combined"},
		{[]string{"--event", "push"}, "--event requires --local-head or --local-changes."},
		{[]string{"--ref", "main", "--event", "push"}, "--event requires --local-head or --local-changes."},
		{[]string{"--local-head", "--event", "schedule"}, "Invalid value for '--event': 'schedule' is not one of"},
	} {
		d, _, stderr := testDeps(t)
		if code := Execute(t.Context(), append([]string{"workflow", "run", "ci.yml"}, test.args...), d); code != 2 || !strings.Contains(stderr.String(), test.message) {
			t.Errorf("%v: code %d stderr %q", test.args, code, stderr)
		}
	}
	// No short forms exist for the new flags.
	d, _, _ := testDeps(t)
	if code := Execute(t.Context(), []string{"workflow", "run", "ci.yml", "-l"}, d); code != 2 {
		t.Fatal(code)
	}
}

func TestLocalRunPushesToEveryMirrorThenDispatches(t *testing.T) {
	dir := snapshotRepository(t)
	t.Chdir(dir)
	server := newLocalRunServer(t)
	server.conflicts = 1
	d, stdout, stderr, pushes := localRunDeps(t, server)
	code := Execute(t.Context(), []string{"workflow", "run", "ci.yml", "--local-changes", "-f", "count=2", "--watch", "--exit-status"}, d)
	if code != 0 {
		t.Fatalf("code %d out %q stderr %q", code, stdout, stderr)
	}
	ref := "refs/avrea/dirty/" + localRefStamp + "-" + server.commit
	if len(*pushes) != 2 {
		t.Fatalf("pushes %v", *pushes)
	}
	for _, push := range *pushes {
		target := "https://git-a.example.test/acme/web.git"
		token := pushTokenA
		if slices.Contains(push.args, "https://git-b.example.test/acme/web.git") {
			target, token = "https://git-b.example.test/acme/web.git", pushTokenB
		}
		joined := strings.Join(push.args, " ")
		if !slices.Contains(push.args, target) || !slices.Contains(push.args, server.commit+":"+ref) || !slices.Contains(push.args, "--no-verify") {
			t.Fatalf("push %q", joined)
		}
		// The token reaches git only in the environment, as a header for its own mirror.
		if strings.Contains(joined, pushTokenA) || strings.Contains(joined, pushTokenB) || !slices.Contains(push.env, gitAuthorizationVariable+"=Authorization: Bearer "+token) {
			t.Fatalf("push %q", joined)
		}
		if !slices.Contains(push.args, "--config-env=http."+target+".extraHeader="+gitAuthorizationVariable) {
			t.Fatalf("push %q", joined)
		}
	}
	for _, text := range []string{stdout.String(), stderr.String()} {
		if strings.Contains(text, pushTokenA) || strings.Contains(text, pushTokenB) {
			t.Fatalf("token in output %q", text)
		}
	}
	// The first dispatch met a mirror that had not seen the snapshot yet, and
	// the retry repeated it exactly.
	if len(server.dispatches) != 2 || !jsonEqual(server.dispatches[0], server.dispatches[1]) {
		t.Fatalf("dispatches %v", server.dispatches)
	}
	body := server.dispatches[1]
	inputs, _ := body["inputs"].(map[string]any)
	if body["workflow"] != ".avrea/workflows/ci.yml" || body["ref"] != ref || body["commit_sha"] != server.commit || body["source_branch"] != "main" ||
		len(inputs) != 1 || inputs["count"] != "2" || body["invocation_key"] == nil {
		t.Fatalf("body %v", body)
	}
	if _, ok := body["event"]; ok {
		t.Fatalf("body %v", body)
	}
	if !strings.Contains(stderr.String(), "2 untracked files not included (use --include-untracked):\n  nested/untracked.txt\n  untracked.txt\n") {
		t.Fatalf("stderr %q", stderr)
	}
	if !strings.Contains(stdout.String(), "Triggered .avrea/workflows/ci.yml at snapshot "+server.commit[:12]) || !strings.Contains(stdout.String(), avreaRunFixture) {
		t.Fatalf("out %q", stdout)
	}
}

func jsonEqual(a, b any) bool {
	left, _ := json.Marshal(a)
	right, _ := json.Marshal(b)
	return bytes.Equal(left, right)
}

func TestLocalRunStopsBeforeDispatchWhenAPushFails(t *testing.T) {
	dir := snapshotRepository(t)
	t.Chdir(dir)
	server := newLocalRunServer(t)
	d, stdout, stderr, pushes := localRunDeps(t, server, "git-b.example.test")
	code := Execute(t.Context(), []string{"workflow", "run", "ci.yml", "--local-head"}, d)
	if code != exitPushFailed || len(*pushes) != 2 || len(server.dispatches) != 0 {
		t.Fatalf("code %d pushes %d dispatches %v stderr %q", code, len(*pushes), server.dispatches, stderr)
	}
	if !strings.Contains(stderr.String(), "git-b.example.test:") || !strings.Contains(stderr.String(), "[remote rejected] (pre-receive hook declined)") ||
		strings.Contains(stderr.String(), "git-a.example.test:") {
		t.Fatalf("stderr %q", stderr)
	}
	if strings.Contains(stdout.String()+stderr.String(), pushTokenB) {
		t.Fatal("token in output")
	}
}

func TestLocalRunOnADetachedHeadSendsNoBranch(t *testing.T) {
	dir := snapshotRepository(t)
	gitIn(t, dir, "checkout", "-q", "--detach")
	t.Chdir(dir)
	server := newLocalRunServer(t)
	d, _, stderr, _ := localRunDeps(t, server)
	code := Execute(t.Context(), []string{"workflow", "run", "ci.yml", "--local-head", "--event", "push", "--no-watch"}, d)
	if code != 0 || len(server.dispatches) != 1 {
		t.Fatalf("code %d stderr %q", code, stderr)
	}
	if body := server.dispatches[0]; body["event"] != "push" || body["source_branch"] != nil {
		t.Fatalf("body %v", body)
	}
	if _, ok := server.dispatches[0]["source_branch"]; ok {
		t.Fatalf("body %v", server.dispatches[0])
	}
}

func TestLocalRunStreamsTheSnapshotAsJSON(t *testing.T) {
	dir := snapshotRepository(t)
	t.Chdir(dir)
	server := newLocalRunServer(t)
	d, stdout, stderr, _ := localRunDeps(t, server)
	code := Execute(t.Context(), []string{"workflow", "run", "ci.yml", "--local-changes", "--include-untracked", "--ndjson"}, d)
	if code != 0 {
		t.Fatalf("code %d stderr %q", code, stderr)
	}
	var events []map[string]any
	for line := range strings.SplitSeq(strings.TrimSpace(stdout.String()), "\n") {
		var event map[string]any
		if err := json.Unmarshal([]byte(line), &event); err != nil {
			t.Fatalf("not JSON: %q", line)
		}
		events = append(events, event)
	}
	if len(events) < 3 || events[0]["event"] != "snapshot" || events[1]["event"] != "dispatched" {
		t.Fatalf("events %v", events)
	}
	snapshot := events[0]
	if snapshot["level"] != "untracked" || snapshot["commit_sha"] != server.commit || snapshot["source_branch"] != "main" ||
		!jsonEqual(snapshot["included_untracked"], []string{"nested/untracked.txt", "untracked.txt"}) || !jsonEqual(snapshot["skipped_untracked"], []string{}) {
		t.Fatalf("snapshot %v", snapshot)
	}
	if events[1]["admission_id"] != avreaAdmissionFixture || events[1]["commit_sha"] != server.commit {
		t.Fatalf("dispatched %v", events[1])
	}
	if last := events[len(events)-1]; last["run_id"] != avreaRunFixture {
		t.Fatalf("last %v", last)
	}
	if !strings.Contains(stderr.String(), "Including 2 untracked files:\n  nested/untracked.txt\n  untracked.txt\n") {
		t.Fatalf("stderr %q", stderr)
	}
}

func TestLocalRunExplainsARefusedSnapshot(t *testing.T) {
	dir := snapshotRepository(t)
	t.Chdir(dir)
	for _, test := range []struct {
		status        int
		detail, words string
	}{
		{http.StatusNotFound, "Repository not found or not accessible", "must be available to the organization"},
		{http.StatusConflict, "The repository's Git mirror is still syncing; retry shortly", "avr repo mirror status"},
		{http.StatusForbidden, "Write access to the repository is required", "Write access"},
	} {
		server := newLocalRunServer(t)
		server.targetsCode, server.targetsBody = test.status, `{"detail":"`+test.detail+`"}`
		d, _, stderr, pushes := localRunDeps(t, server)
		code := Execute(t.Context(), []string{"workflow", "run", "ci.yml", "--local-changes"}, d)
		if code != exitRunRefused || len(*pushes) != 0 || !strings.Contains(stderr.String(), test.detail) || !strings.Contains(stderr.String(), test.words) {
			t.Fatalf("%d: code %d stderr %q", test.status, code, stderr)
		}
	}
}

func TestLocalRunGivesUpOnAPersistentConflict(t *testing.T) {
	dir := snapshotRepository(t)
	t.Chdir(dir)
	server := newLocalRunServer(t)
	server.conflicts = 100
	d, _, stderr, _ := localRunDeps(t, server)
	code := Execute(t.Context(), []string{"workflow", "run", "ci.yml", "--local-head"}, d)
	if code != exitRunRefused || len(server.dispatches) != 4 || !strings.Contains(stderr.String(), "retry shortly") {
		t.Fatalf("code %d dispatches %d stderr %q", code, len(server.dispatches), stderr)
	}
}

func TestLocalRunRequiresACheckoutOfTheRepository(t *testing.T) {
	dir := snapshotRepository(t)
	t.Chdir(dir)
	server := newLocalRunServer(t)
	d, _, stderr, pushes := localRunDeps(t, server)
	d.GitRemote = func(context.Context) (string, error) { return "https://github.com/acme/other.git", nil }
	code := Execute(t.Context(), []string{"workflow", "run", "ci.yml", "--local-head", "--repo", localRepositoryFixture}, d)
	if code != 1 || len(*pushes) != 0 || server.commit != "" || !strings.Contains(stderr.String(), "This checkout is acme/other, not "+localRepositoryFixture) {
		t.Fatalf("code %d stderr %q", code, stderr)
	}
	// Outside a working tree the snapshot fails before any push target is requested.
	t.Chdir(t.TempDir())
	d, _, stderr, _ = localRunDeps(t, server)
	if code := Execute(t.Context(), []string{"workflow", "run", "ci.yml", "--local-head"}, d); code != exitSnapshotFailed || server.commit != "" || !strings.Contains(stderr.String(), "Git working tree") {
		t.Fatalf("code %d stderr %q", code, stderr)
	}
}

func TestLocalRunRefusesAWorkflowMissingFromTheSnapshot(t *testing.T) {
	dir := snapshotRepository(t)
	t.Chdir(dir)
	server := newLocalRunServer(t)
	d, _, stderr, pushes := localRunDeps(t, server)
	code := Execute(t.Context(), []string{"workflow", "run", "deploy.yml", "--local-changes"}, d)
	if code != 1 || len(*pushes) != 0 || !strings.Contains(stderr.String(), ".avrea/workflows/deploy.yml is not in the snapshot") {
		t.Fatalf("code %d stderr %q", code, stderr)
	}
}

func TestLocalRunNeedsASignedInAccount(t *testing.T) {
	dir := snapshotRepository(t)
	t.Chdir(dir)
	server := newLocalRunServer(t)
	d, _, stderr, _ := localRunDeps(t, server)
	d.LoadConfig = func() (config.Config, error) {
		return config.Config{Host: server.URL, Token: "avs_fixture_service", Org: inspectionOrg}, nil
	}
	if code := Execute(t.Context(), []string{"workflow", "run", "ci.yml", "--local-head"}, d); code != 4 || !strings.Contains(stderr.String(), "needs a signed-in account") {
		t.Fatalf("code %d stderr %q", code, stderr)
	}
}
