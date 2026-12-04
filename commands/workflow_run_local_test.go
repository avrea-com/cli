package commands

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"runtime"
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
// push targets under a ref stamped with the request count, refuses the next
// requests with the queued statuses, then answers with a receipt.
type localRunServer struct {
	*httptest.Server
	mu               sync.Mutex
	commit           string
	targetRequests   int
	targetRefusals   []int
	targetsCode      int
	targetsBody      string
	expiresAt        string
	dispatches       []map[string]any
	dispatchRefusals []int
	// targetsRefusalCode and dispatchRefusalCode, when set, are the code every
	// queued refusal of that request carries; unset, refusals carry none, as
	// from an API that sends no codes.
	targetsRefusalCode, dispatchRefusalCode string
	// watched, when set, runs when the watch first reads the admission.
	watched func()
	// repeatRefusal answers every dispatch after the queue with its last status.
	repeatRefusal bool
	// dispatchRetryAfter is the Retry-After header of every dispatch refusal.
	dispatchRetryAfter string
	// dispatched, when set, runs as each dispatch request arrives.
	dispatched func()
	// targetsOrganization, when set, replaces the organization fields of the
	// push targets, which otherwise name inspectionOrg with slug acme.
	targetsOrganization string
	// paths are the paths of every request, as sent.
	paths []string
	// idRoutesOnly answers the routes that take a repository name with 404, as
	// an API without them does.
	idRoutesOnly bool
	// resolves counts repository name lookups, and named the requests to the
	// routes that take a repository name.
	resolves int
	named    []string
}

// localRunName is the name of localRepositoryFixture.
const localRunName = "acme/web"

// refusalDetails words each refusal as the API does, by status or by code.
var refusalDetails = map[string]string{
	"targets 409":            "The repository's Git mirror is still syncing; retry shortly",
	"dispatch 409":           "A push target does not have the snapshot; push it to every target and retry",
	"dispatch 422":           "The snapshot has expired; run the command again",
	"dispatch 503":           "Could not verify the snapshot; please retry",
	"mirror_off":             "Git mirroring is not enabled for this repository",
	"mirror_syncing":         "The repository's Git mirror is still syncing; retry shortly",
	"snapshot_missing":       "A push target does not have the snapshot; push it to every target and retry",
	"workflows_disabled":     "Avrea CI workflows are not enabled for this repository",
	"idempotency_key_reused": "Invocation key was already used for a different dispatch",
}

// refuse answers a refusal of request with status, carrying code unless it is empty.
func refuse(w http.ResponseWriter, request string, status int, code string) {
	w.WriteHeader(status)
	fields := map[string]string{"detail": refusalDetails[fmt.Sprint(request, " ", status)]}
	if code != "" {
		fields["detail"], fields["code"] = refusalDetails[code], code
	}
	body, _ := json.Marshal(fields)
	_, _ = w.Write(body)
}

func newLocalRunServer(t *testing.T) *localRunServer {
	t.Helper()
	s := &localRunServer{targetsCode: http.StatusOK, expiresAt: "2026-10-29T12:10:00Z"}
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		defer s.mu.Unlock()
		s.paths = append(s.paths, r.URL.Path)
		// A route that takes the repository's name answers as the one that
		// takes its ID, for a name on GitHub, the platform a name defaults to.
		if strings.HasPrefix(r.URL.Path, "/repos/") {
			s.named = append(s.named, r.Method+" "+r.URL.String())
			rest, known := strings.CutPrefix(r.URL.Path, "/repos/"+localRunName+"/")
			query := r.URL.Query()
			switch {
			case s.idRoutesOnly || !known:
				w.WriteHeader(http.StatusNotFound)
				_, _ = io.WriteString(w, `{"detail":"Not Found"}`)
				return
			case query.Has("platform") && query.Get("platform") != "github":
				w.WriteHeader(http.StatusNotFound)
				_, _ = io.WriteString(w, `{"detail":"Repository `+localRunName+` not found"}`)
				return
			}
			r.URL.Path = "/orgs/" + inspectionOrg + "/repos/" + localRepositoryFixture + "/" + rest
		}
		switch {
		case strings.HasSuffix(r.URL.Path, "/repos/resolve"):
			s.resolves++
			id, ok := map[string]string{localRunName: localRepositoryFixture, "acme/other": "rep-other"}[r.URL.Query().Get("name")]
			if !ok {
				w.WriteHeader(http.StatusNotFound)
				_, _ = io.WriteString(w, `{"detail":"Repository not found"}`)
				return
			}
			_, _ = io.WriteString(w, `{"data":{"repository_id":"`+id+`"}}`)
		case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/repos/"+localRepositoryFixture+"/mirror/dirty-push-targets"):
			var request map[string]any
			_ = json.NewDecoder(r.Body).Decode(&request)
			s.commit, _ = request["commit_sha"].(string)
			stamp := fmt.Sprintf("%016x", 0x19a00000000+s.targetRequests)
			s.targetRequests++
			if len(s.targetRefusals) > 0 {
				status := s.targetRefusals[0]
				s.targetRefusals = s.targetRefusals[1:]
				refuse(w, "targets", status, s.targetsRefusalCode)
				return
			}
			w.WriteHeader(s.targetsCode)
			if s.targetsBody != "" {
				_, _ = io.WriteString(w, s.targetsBody)
				return
			}
			organization := `"organization_id":"` + inspectionOrg + `","organization_slug":"acme",`
			if s.targetsOrganization != "" {
				organization = s.targetsOrganization
			}
			_, _ = io.WriteString(w, `{`+organization+`"ref":"refs/avrea/dirty/`+stamp+`-`+s.commit+`","targets":[`+
				`{"url":"https://git-a.example.test/acme/web.git","token":"`+pushTokenA+`","expires_at":"`+s.expiresAt+`"},`+
				`{"url":"https://git-b.example.test/acme/web.git","token":"`+pushTokenB+`","expires_at":"`+s.expiresAt+`"}]}`)
		case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/repos/"+localRepositoryFixture+"/dirty-workflow-dispatches"):
			var request map[string]any
			_ = json.NewDecoder(r.Body).Decode(&request)
			s.dispatches = append(s.dispatches, request)
			if s.dispatched != nil {
				s.dispatched()
			}
			if len(s.dispatchRefusals) > 0 {
				status := s.dispatchRefusals[0]
				if len(s.dispatchRefusals) > 1 || !s.repeatRefusal {
					s.dispatchRefusals = s.dispatchRefusals[1:]
				}
				if s.dispatchRetryAfter != "" {
					w.Header().Set("Retry-After", s.dispatchRetryAfter)
				}
				refuse(w, "dispatch", status, s.dispatchRefusalCode)
				return
			}
			w.WriteHeader(http.StatusAccepted)
			response, _ := json.Marshal(map[string]any{"data": map[string]any{"workflow": request["workflow"], "ref": request["ref"], "commit_sha": request["commit_sha"], "admission_id": avreaAdmissionFixture, "run_id": nil}})
			_, _ = w.Write(response)
		case strings.HasSuffix(r.URL.Path, "/repos/"+localRepositoryFixture+"/workflows"):
			_, _ = io.WriteString(w, `{"data":[{"workflow_id":"`+avreaWorkflowFixture+`","ci_provider":"avrea_ci","name":"Build","path":".avrea/workflows/build.yml"}]}`)
		case strings.HasSuffix(r.URL.Path, "/workflow-admissions/"+avreaAdmissionFixture):
			if s.watched != nil {
				s.watched()
				s.watched = nil
			}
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
		{[]string{"--local-head", "--idempotency-key", "01a1ceed-1fce-7d61-9363-8d36606b6971"}, "--idempotency-key cannot be combined with --local-head or --local-changes"},
		{[]string{"--local-changes", "--idempotency-key", "01a1ceed-1fce-7d61-9363-8d36606b6971"}, "--idempotency-key cannot be combined"},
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
	server.dispatchRefusals = []int{http.StatusConflict}
	d, stdout, stderr, pushes := localRunDeps(t, server)
	code := Execute(t.Context(), []string{"workflow", "run", "ci.yml", "--local-changes", "-f", "count=2", "--watch", "--exit-status"}, d)
	if code != 0 {
		t.Fatalf("code %d out %q stderr %q", code, stdout, stderr)
	}
	ref := "refs/avrea/dirty/" + localRefStamp + "-" + server.commit
	// A mirror answered the first dispatch without the snapshot, so it was
	// pushed to both mirrors again, with the same credentials.
	if len(*pushes) != 4 || server.targetRequests != 1 || !strings.Contains(stderr.String(), "pushing it again") {
		t.Fatalf("pushes %v target requests %d", *pushes, server.targetRequests)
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
	// The dispatch after the second push repeated the first exactly.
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
		!jsonEqual(snapshot["included_untracked"], []string{"nested/untracked.txt", "untracked.txt"}) || !jsonEqual(snapshot["skipped_untracked"], []string{}) ||
		!jsonEqual(snapshot["nested_repositories"], []string{}) {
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
	server.dispatchRefusals, server.repeatRefusal = []int{http.StatusConflict}, true
	d, _, stderr, pushes := localRunDeps(t, server)
	code := Execute(t.Context(), []string{"workflow", "run", "ci.yml", "--local-head"}, d)
	// The first push and two more, each to both mirrors, each followed by a dispatch.
	if code != exitRunRefused || len(server.dispatches) != 3 || len(*pushes) != 6 ||
		!strings.Contains(stderr.String(), refusalDetails["dispatch 409"]) || !strings.Contains(stderr.String(), "avr repo mirror status") {
		t.Fatalf("code %d dispatches %d pushes %d stderr %q", code, len(server.dispatches), len(*pushes), stderr)
	}
}

func TestLocalRunPushesAgainForAMissingSnapshot(t *testing.T) {
	dir := snapshotRepository(t)
	t.Chdir(dir)
	server := newLocalRunServer(t)
	server.dispatchRefusals, server.dispatchRefusalCode = []int{http.StatusConflict}, "snapshot_missing"
	d, _, stderr, pushes := localRunDeps(t, server)
	code := Execute(t.Context(), []string{"workflow", "run", "ci.yml", "--local-head", "--no-watch"}, d)
	if code != 0 || len(server.dispatches) != 2 || len(*pushes) != 4 || !strings.Contains(stderr.String(), "pushing it again") {
		t.Fatalf("code %d dispatches %d pushes %d stderr %q", code, len(server.dispatches), len(*pushes), stderr)
	}
}

func TestLocalRunFailsAtOnceOnADispatchPushingAgainCannotChange(t *testing.T) {
	dir := snapshotRepository(t)
	t.Chdir(dir)
	for _, test := range []struct{ code, hint string }{
		{"workflows_disabled", ""},
		{"idempotency_key_reused", "run the command again to start a new run"},
	} {
		server := newLocalRunServer(t)
		server.dispatchRefusals, server.repeatRefusal, server.dispatchRefusalCode = []int{http.StatusConflict}, true, test.code
		d, _, stderr, pushes := localRunDeps(t, server)
		start := d.Now()
		code := Execute(t.Context(), []string{"workflow", "run", "ci.yml", "--local-head"}, d)
		// One push to both mirrors and one dispatch, with no wait and none of the missing-snapshot advice.
		if code != exitRunRefused || len(server.dispatches) != 1 || len(*pushes) != 2 || d.Now() != start ||
			!strings.Contains(stderr.String(), refusalDetails[test.code]) || strings.Contains(stderr.String(), "pushing it again") ||
			strings.Contains(stderr.String(), "avr repo mirror status") || (test.hint == "") == strings.Contains(stderr.String(), "Hint:") ||
			!strings.Contains(stderr.String(), test.hint) {
			t.Fatalf("%s: code %d dispatches %d pushes %d stderr %q", test.code, code, len(server.dispatches), len(*pushes), stderr)
		}
		// As for any API error, a hint comes before the line naming the host.
		if hint, api := strings.Index(stderr.String(), "Hint:"), strings.Index(stderr.String(), "\n  API:"); test.hint != "" && (api < 0 || hint > api) {
			t.Fatalf("%s: hint after the API line: %q", test.code, stderr)
		}
	}
}

func TestLocalRunPushesToNewTargetsOnceTheCredentialsExpire(t *testing.T) {
	dir := snapshotRepository(t)
	t.Chdir(dir)
	server := newLocalRunServer(t)
	// The credentials are within a minute of expiring when the push is repeated.
	server.expiresAt = "2026-10-29T12:00:30Z"
	server.dispatchRefusals = []int{http.StatusConflict}
	d, _, stderr, pushes := localRunDeps(t, server)
	code := Execute(t.Context(), []string{"workflow", "run", "ci.yml", "--local-head", "--no-watch"}, d)
	if code != 0 || server.targetRequests != 2 || len(*pushes) != 4 || len(server.dispatches) != 2 {
		t.Fatalf("code %d target requests %d pushes %d dispatches %d stderr %q", code, server.targetRequests, len(*pushes), len(server.dispatches), stderr)
	}
	first, second := server.dispatches[0], server.dispatches[1]
	fresh := "refs/avrea/dirty/0000019a00000001-" + server.commit
	if first["ref"] != "refs/avrea/dirty/"+localRefStamp+"-"+server.commit || second["ref"] != fresh || first["invocation_key"] != second["invocation_key"] {
		t.Fatalf("dispatches %v", server.dispatches)
	}
	for _, push := range (*pushes)[2:] {
		if !slices.Contains(push.args, server.commit+":"+fresh) {
			t.Fatalf("push %q", push.args)
		}
	}
}

func TestLocalRunRetriesAnUnconfirmedDispatchWithoutPushingAgain(t *testing.T) {
	dir := snapshotRepository(t)
	t.Chdir(dir)
	server := newLocalRunServer(t)
	server.dispatchRefusals = []int{http.StatusServiceUnavailable, http.StatusServiceUnavailable}
	d, _, stderr, pushes := localRunDeps(t, server)
	code := Execute(t.Context(), []string{"workflow", "run", "ci.yml", "--local-head", "--no-watch"}, d)
	if code != 0 || len(*pushes) != 2 || server.targetRequests != 1 || len(server.dispatches) != 3 {
		t.Fatalf("code %d pushes %d dispatches %d stderr %q", code, len(*pushes), len(server.dispatches), stderr)
	}
	for _, retry := range server.dispatches[1:] {
		if !jsonEqual(server.dispatches[0], retry) {
			t.Fatalf("dispatches %v", server.dispatches)
		}
	}
	// The retry names why, and the backoff starts at half a second.
	for _, line := range []string{
		"Avrea could not confirm the dispatch yet (" + refusalDetails["dispatch 503"] + "). Retrying in 500ms...",
		"Avrea could not confirm the dispatch yet (" + refusalDetails["dispatch 503"] + "). Retrying in 1s...",
	} {
		if !strings.Contains(stderr.String(), line) {
			t.Fatalf("missing %q in stderr %q", line, stderr)
		}
	}
}

func TestLocalRunDispatchRetryHonorsRetryAfter(t *testing.T) {
	for _, test := range []struct {
		header string
		wait   time.Duration
	}{
		{"3", 3 * time.Second},
		// A longer request is capped, and a malformed one falls back to the backoff.
		{"120", 10 * time.Second},
		{"soon", 500 * time.Millisecond},
	} {
		t.Run(test.header, func(t *testing.T) {
			t.Chdir(snapshotRepository(t))
			server := newLocalRunServer(t)
			server.dispatchRefusals, server.dispatchRetryAfter = []int{http.StatusServiceUnavailable}, test.header
			d, _, stderr, _ := localRunDeps(t, server)
			start := d.Now()
			code := Execute(t.Context(), []string{"workflow", "run", "ci.yml", "--local-head", "--no-watch"}, d)
			if code != 0 || len(server.dispatches) != 2 {
				t.Fatalf("code %d dispatches %d stderr %q", code, len(server.dispatches), stderr)
			}
			if waited := d.Now().Sub(start); waited != test.wait {
				t.Fatalf("waited %s, want %s", waited, test.wait)
			}
		})
	}
}

func TestLocalRunStopsRetryingADispatchAvreaCannotConfirm(t *testing.T) {
	dir := snapshotRepository(t)
	t.Chdir(dir)
	server := newLocalRunServer(t)
	server.dispatchRefusals, server.repeatRefusal = []int{http.StatusServiceUnavailable}, true
	d, _, stderr, pushes := localRunDeps(t, server)
	start := d.Now()
	code := Execute(t.Context(), []string{"workflow", "run", "ci.yml", "--local-head"}, d)
	if code == 0 || code == exitRunRefused || len(*pushes) != 2 || len(server.dispatches) != 8 || !strings.Contains(stderr.String(), refusalDetails["dispatch 503"]) {
		t.Fatalf("code %d pushes %d dispatches %d stderr %q", code, len(*pushes), len(server.dispatches), stderr)
	}
	// Backoff of 0.5, 1, 2, 4, 8 and 8 seconds, then the 6.5 seconds left of
	// the 30 after the first refusal.
	if waited := d.Now().Sub(start); waited != 30*time.Second {
		t.Fatalf("waited %s", waited)
	}
}

// A short Retry-After does not shorten the time a dispatch is retried for:
// each wait is at least the backoff.
func TestLocalRunDispatchRetriesAsLongWithAShortRetryAfter(t *testing.T) {
	t.Chdir(snapshotRepository(t))
	server := newLocalRunServer(t)
	server.dispatchRefusals, server.repeatRefusal, server.dispatchRetryAfter = []int{http.StatusServiceUnavailable}, true, "1"
	d, _, stderr, _ := localRunDeps(t, server)
	start := d.Now()
	code := Execute(t.Context(), []string{"workflow", "run", "ci.yml", "--local-head"}, d)
	// Waits of 1, 1, 2, 4, 8, 8 and the 6 seconds left.
	if waited := d.Now().Sub(start); code == 0 || len(server.dispatches) != 8 || waited != 30*time.Second {
		t.Fatalf("code %d dispatches %d waited %s stderr %q", code, len(server.dispatches), waited, stderr)
	}
}

// A Retry-After longer than the time left ends the retries instead of
// repeating the dispatch sooner than Avrea asked.
func TestLocalRunDispatchStopsWhenRetryAfterOutlastsTheRetries(t *testing.T) {
	t.Chdir(snapshotRepository(t))
	server := newLocalRunServer(t)
	server.dispatchRefusals, server.repeatRefusal, server.dispatchRetryAfter = []int{http.StatusServiceUnavailable}, true, "5"
	d, _, stderr, _ := localRunDeps(t, server)
	start := d.Now()
	code := Execute(t.Context(), []string{"workflow", "run", "ci.yml", "--local-head"}, d)
	// Waits of 5, 5, 5, 5 and 8 seconds; at 28 seconds, 2 are left of the 30.
	if waited := d.Now().Sub(start); code == 0 || len(server.dispatches) != 6 || waited != 28*time.Second {
		t.Fatalf("code %d dispatches %d waited %s stderr %q", code, len(server.dispatches), waited, stderr)
	}
}

// The time a dispatch is retried for counts the time Avrea takes to answer,
// so slow refusals end the retries after fewer attempts.
func TestLocalRunDispatchRetriesCountTheTimeAvreaTakesToAnswer(t *testing.T) {
	t.Chdir(snapshotRepository(t))
	server := newLocalRunServer(t)
	server.dispatchRefusals, server.repeatRefusal = []int{http.StatusServiceUnavailable}, true
	d, _, stderr, _ := localRunDeps(t, server)
	server.dispatched = func() { _ = d.Wait(t.Context(), 45*time.Second) }
	start := d.Now()
	code := Execute(t.Context(), []string{"workflow", "run", "ci.yml", "--local-head"}, d)
	// The first refusal, half a second, and a second refusal past the 30 seconds.
	if waited := d.Now().Sub(start); code == 0 || len(server.dispatches) != 2 || waited != 90500*time.Millisecond {
		t.Fatalf("code %d dispatches %d waited %s stderr %q", code, len(server.dispatches), waited, stderr)
	}
}

func TestLocalRunFailsOnAnInvalidDispatch(t *testing.T) {
	dir := snapshotRepository(t)
	t.Chdir(dir)
	server := newLocalRunServer(t)
	server.dispatchRefusals, server.repeatRefusal = []int{http.StatusUnprocessableEntity}, true
	d, _, stderr, pushes := localRunDeps(t, server)
	code := Execute(t.Context(), []string{"workflow", "run", "ci.yml", "--local-head"}, d)
	if code != exitRunRefused || len(*pushes) != 2 || len(server.dispatches) != 1 || !strings.Contains(stderr.String(), refusalDetails["dispatch 422"]) {
		t.Fatalf("code %d pushes %d dispatches %d stderr %q", code, len(*pushes), len(server.dispatches), stderr)
	}
}

func TestLocalRunWaitsForASyncingMirror(t *testing.T) {
	dir := snapshotRepository(t)
	t.Chdir(dir)
	server := newLocalRunServer(t)
	server.targetRefusals = []int{http.StatusConflict, http.StatusConflict}
	d, _, stderr, pushes := localRunDeps(t, server)
	code := Execute(t.Context(), []string{"workflow", "run", "ci.yml", "--local-head", "--no-watch"}, d)
	if code != 0 || server.targetRequests != 3 || len(*pushes) != 2 || len(server.dispatches) != 1 {
		t.Fatalf("code %d target requests %d stderr %q", code, server.targetRequests, stderr)
	}
	// The ref is the one issued by the request that succeeded.
	if server.dispatches[0]["ref"] != "refs/avrea/dirty/0000019a00000002-"+server.commit {
		t.Fatalf("dispatch %v", server.dispatches[0])
	}
	for _, wait := range []string{"Asking again in 5s", "Asking again in 10s"} {
		if !strings.Contains(stderr.String(), refusalDetails["targets 409"]+". "+wait) {
			t.Fatalf("stderr %q", stderr)
		}
	}
}

func TestLocalRunWaitsForAMirrorTheAPISaysIsSyncing(t *testing.T) {
	dir := snapshotRepository(t)
	t.Chdir(dir)
	server := newLocalRunServer(t)
	server.targetRefusals, server.targetsRefusalCode = []int{http.StatusConflict}, "mirror_syncing"
	d, _, stderr, pushes := localRunDeps(t, server)
	code := Execute(t.Context(), []string{"workflow", "run", "ci.yml", "--local-head", "--no-watch"}, d)
	if code != 0 || server.targetRequests != 2 || len(*pushes) != 2 || len(server.dispatches) != 1 ||
		!strings.Contains(stderr.String(), refusalDetails["mirror_syncing"]+". Asking again in 5s") {
		t.Fatalf("code %d target requests %d stderr %q", code, server.targetRequests, stderr)
	}
}

func TestLocalRunFailsAtOnceWithoutMirroring(t *testing.T) {
	dir := snapshotRepository(t)
	t.Chdir(dir)
	server := newLocalRunServer(t)
	server.targetRefusals, server.targetsRefusalCode = []int{http.StatusConflict}, "mirror_off"
	d, _, stderr, pushes := localRunDeps(t, server)
	start := d.Now()
	code := Execute(t.Context(), []string{"workflow", "run", "ci.yml", "--local-head"}, d)
	if code != exitRunRefused || server.targetRequests != 1 || len(*pushes) != 0 || len(server.dispatches) != 0 || d.Now() != start ||
		!strings.Contains(stderr.String(), refusalDetails["mirror_off"]) || strings.Contains(stderr.String(), "Asking again") ||
		!strings.Contains(stderr.String(), "mirroring must be enabled") {
		t.Fatalf("code %d target requests %d stderr %q", code, server.targetRequests, stderr)
	}
}

func TestLocalRunGivesUpWaitingForTheMirrors(t *testing.T) {
	dir := snapshotRepository(t)
	t.Chdir(dir)
	server := newLocalRunServer(t)
	server.targetsCode, server.targetsBody = http.StatusConflict, `{"detail":"Git mirroring is not enabled for this repository"}`
	d, _, stderr, pushes := localRunDeps(t, server)
	start := d.Now()
	code := Execute(t.Context(), []string{"workflow", "run", "ci.yml", "--local-head"}, d)
	// Asked at 0, 5, 15, 30, 45 and 60 seconds.
	if code != exitRunRefused || len(*pushes) != 0 || server.targetRequests != 6 || d.Now().Sub(start) != time.Minute ||
		!strings.Contains(stderr.String(), "Git mirroring is not enabled for this repository") || !strings.Contains(stderr.String(), "avr repo mirror status") {
		t.Fatalf("code %d target requests %d stderr %q", code, server.targetRequests, stderr)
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

func TestLocalRunRemovesTheSnapshotBeforeWatching(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the temporary directory comes from TMPDIR")
	}
	t.Chdir(snapshotRepository(t))
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	server := newLocalRunServer(t)
	var during []string
	watched := false
	server.watched = func() {
		watched = true
		during, _ = filepath.Glob(filepath.Join(tmp, "avr-snapshot-*"))
	}
	d, _, stderr, pushes := localRunDeps(t, server)
	if code := Execute(t.Context(), []string{"workflow", "run", "ci.yml", "--local-changes", "--watch"}, d); code != 0 || len(*pushes) != 2 {
		t.Fatalf("code %d pushes %d stderr %q", code, len(*pushes), stderr)
	}
	if !watched || len(during) != 0 {
		t.Fatalf("watched %v, snapshot directories while watching: %v", watched, during)
	}
}

func TestARefusedPushCredentialIsNamedAsSuch(t *testing.T) {
	got := pushRefusal(ToolResult{Code: 128, Stderr: "fatal: could not read Username for 'https://git-a.example.test': terminal prompts disabled\n"}, pushTokenA)
	if got != "    The mirror refused the push credential. Run the command again for a new one." {
		t.Fatal(got)
	}
	if got := pushRefusal(ToolResult{Code: 1, Stderr: "error: failed to push some refs\n"}, pushTokenA); got != "    error: failed to push some refs" {
		t.Fatal(got)
	}
}

// A run at local state addresses a GitHub repository by name, so it needs no
// lookup of the repository's ID.
func TestLocalRunAddressesTheRepositoryByName(t *testing.T) {
	t.Chdir(snapshotRepository(t))
	server := newLocalRunServer(t)
	d, _, stderr, pushes := localRunDeps(t, server)
	if code := Execute(t.Context(), []string{"workflow", "run", "ci.yml", "--local-head", "--watch"}, d); code != 0 || len(*pushes) != 2 {
		t.Fatalf("code %d stderr %q", code, stderr)
	}
	// The name alone selects the repository: no organization is sent.
	query := "?platform=github"
	want := []string{
		"POST /repos/acme/web/mirror/dirty-push-targets" + query,
		"POST /repos/acme/web/dirty-workflow-dispatches" + query,
		"GET /repos/acme/web/workflow-admissions/" + avreaAdmissionFixture + query,
	}
	if server.resolves != 0 || !slices.Equal(server.named, want) {
		t.Fatalf("resolves %d named %q", server.resolves, server.named)
	}
}

// --repo naming the checkout's repository needs no lookup either, and the
// printed command reads the receipt by name too.
func TestLocalRunAddressesANamedRepositoryByName(t *testing.T) {
	t.Chdir(snapshotRepository(t))
	server := newLocalRunServer(t)
	d, _, stderr, _ := localRunDeps(t, server)
	if code := Execute(t.Context(), []string{"workflow", "run", "ci.yml", "--local-head", "--no-watch", "--repo", "ACME/web"}, d); code != 0 {
		t.Fatalf("code %d stderr %q", code, stderr)
	}
	if server.resolves != 0 || len(server.named) != 2 || !strings.Contains(stderr.String(), "avr api '/repos/acme/web/workflow-admissions/") {
		t.Fatalf("resolves %d named %q stderr %q", server.resolves, server.named, stderr)
	}
}

// An API without the named routes answers the first with 404; the run then
// looks the repository up and uses the routes that take its ID.
func TestLocalRunFallsBackToTheRepositoryIDWithoutNamedRoutes(t *testing.T) {
	t.Chdir(snapshotRepository(t))
	server := newLocalRunServer(t)
	server.idRoutesOnly = true
	d, _, stderr, pushes := localRunDeps(t, server)
	if code := Execute(t.Context(), []string{"workflow", "run", "ci.yml", "--local-head", "--watch"}, d); code != 0 || len(*pushes) != 2 || len(server.dispatches) != 1 {
		t.Fatalf("code %d stderr %q", code, stderr)
	}
	if server.resolves != 1 || len(server.named) != 1 || !strings.HasPrefix(server.named[0], "POST /repos/acme/web/mirror/dirty-push-targets?") {
		t.Fatalf("resolves %d named %q", server.resolves, server.named)
	}
}

// A remote the named routes do not cover, on GitLab or behind an SSH host
// alias, is looked up once and addressed by its ID.
func TestLocalRunLooksUpARepositoryWhoseRemoteIsNotOnGitHub(t *testing.T) {
	// An SSH alias whose real host ssh cannot name is not known to be GitHub.
	for _, remote := range []string{"https://gitlab.com/acme/web.git", "git@github.com-work:acme/web.git"} {
		t.Run(remote, func(t *testing.T) {
			t.Chdir(snapshotRepository(t))
			server := newLocalRunServer(t)
			d, _, stderr, pushes := localRunDeps(t, server)
			d.GitRemote = func(context.Context) (string, error) { return remote, nil }
			d.RunTool = withSSHConfig(d.RunTool, &sshConfigTool{err: errors.New("no ssh")})
			code := Execute(t.Context(), []string{"workflow", "run", "ci.yml", "--local-head", "--no-watch"}, d)
			if code != 0 || server.resolves != 1 || len(server.named) != 0 || len(*pushes) != 2 || len(server.dispatches) != 1 {
				t.Fatalf("code %d resolves %d named %q stderr %q", code, server.resolves, server.named, stderr)
			}
		})
	}
}

// A repository the API does not have is reported by the lookup.
func TestLocalRunReportsAnUnknownRepository(t *testing.T) {
	t.Chdir(snapshotRepository(t))
	server := newLocalRunServer(t)
	d, _, stderr, pushes := localRunDeps(t, server)
	d.GitRemote = func(context.Context) (string, error) { return "https://github.com/acme/missing.git", nil }
	code := Execute(t.Context(), []string{"workflow", "run", "ci.yml", "--local-head", "--no-watch"}, d)
	if code == 0 || server.resolves != 1 || len(*pushes) != 0 || !strings.Contains(stderr.String(), "acme/missing") {
		t.Fatalf("code %d resolves %d stderr %q", code, server.resolves, stderr)
	}
}

// Workflows are listed by repository ID, so a workflow named by its display
// name needs the lookup, and the run then uses the routes that take the ID.
func TestLocalRunLooksUpTheRepositoryToFindAWorkflowByName(t *testing.T) {
	t.Chdir(snapshotRepository(t))
	server := newLocalRunServer(t)
	d, _, stderr, _ := localRunDeps(t, server)
	code := Execute(t.Context(), []string{"workflow", "run", "Build", "--local-head", "--no-watch"}, d)
	if code != 0 || server.resolves != 1 || len(server.named) != 0 || len(server.dispatches) != 1 || server.dispatches[0]["workflow"] != avreaWorkflowFixture {
		t.Fatalf("code %d resolves %d named %q stderr %q", code, server.resolves, server.named, stderr)
	}
}

// localRunOtherOrg is an organization the checkout's repository is not in.
const localRunOtherOrg = "org-019a0000000070008000000000000009"

// The run is in the organization of the checkout's repository, which the push
// targets name. --org may name it, by ID or slug, and the configured
// organization does not matter: the command asks for no organization, and
// watches the run and links to it in the repository's.
func TestLocalRunIsInTheOrganizationOfTheRepository(t *testing.T) {
	for _, test := range []struct {
		name, configured string
		args             []string
	}{
		{"configured", inspectionOrg, nil},
		{"another configured", localRunOtherOrg, nil},
		{"none configured", "", nil},
		{"--org ID", localRunOtherOrg, []string{"--org", inspectionOrg}},
		{"--org slug", localRunOtherOrg, []string{"--org", "Acme"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Chdir(snapshotRepository(t))
			server := newLocalRunServer(t)
			d, stdout, stderr, pushes := localRunDeps(t, server)
			d.LoadConfig = func() (config.Config, error) {
				return config.Config{Host: server.URL, Token: "avr_fixture", Org: test.configured}, nil
			}
			code := Execute(t.Context(), append([]string{"workflow", "run", "ci.yml", "--local-head"}, test.args...), d)
			if code != 0 || len(*pushes) != 2 || !strings.Contains(stdout.String(), "/org/acme/runs/"+avreaRunFixture) {
				t.Fatalf("code %d pushes %d out %q stderr %q", code, len(*pushes), stdout, stderr)
			}
			if !slices.Contains(server.paths, "/orgs/"+inspectionOrg+"/workflow-runs/"+avreaRunFixture) || slices.Contains(server.paths, "/users/me/organizations") {
				t.Fatalf("paths %q", server.paths)
			}
		})
	}
}

// --org naming another organization than the repository's stops the run
// before anything is pushed.
func TestLocalRunRefusesAnotherOrganizationThanTheRepositorys(t *testing.T) {
	for _, org := range []string{localRunOtherOrg, "acme-labs"} {
		t.Run(org, func(t *testing.T) {
			t.Chdir(snapshotRepository(t))
			server := newLocalRunServer(t)
			d, _, stderr, pushes := localRunDeps(t, server)
			code := Execute(t.Context(), []string{"workflow", "run", "ci.yml", "--local-head", "--org", org}, d)
			if code != 1 || len(*pushes) != 0 || len(server.dispatches) != 0 ||
				!strings.Contains(stderr.String(), "is in organization acme, not "+org) || !strings.Contains(stderr.String(), "--org acme") {
				t.Fatalf("code %d pushes %d dispatches %d stderr %q", code, len(*pushes), len(server.dispatches), stderr)
			}
		})
	}
}

func TestLocalRunRejectsPushTargetsThatNameNoOrganization(t *testing.T) {
	for _, organization := range []string{"", `"organization_id":"acme","organization_slug":"acme",`, `"organization_id":"` + inspectionOrg + `","organization_slug":"",`} {
		t.Run(organization, func(t *testing.T) {
			t.Chdir(snapshotRepository(t))
			server := newLocalRunServer(t)
			server.targetsOrganization = organization + `"unused":0,`
			d, _, stderr, pushes := localRunDeps(t, server)
			code := Execute(t.Context(), []string{"workflow", "run", "ci.yml", "--local-head"}, d)
			if code != 1 || len(*pushes) != 0 || !strings.Contains(stderr.String(), "invalid push targets") {
				t.Fatalf("code %d pushes %d stderr %q", code, len(*pushes), stderr)
			}
		})
	}
}

// withSSHConfig sends ssh calls and Git's SSH command lookup to tool and any
// other to run.
func withSSHConfig(run func(context.Context, ToolCommand) (ToolResult, error), tool *sshConfigTool) func(context.Context, ToolCommand) (ToolResult, error) {
	return func(ctx context.Context, command ToolCommand) (ToolResult, error) {
		if command.Args[0] == "ssh" || slices.Equal(command.Args, []string{"git", "config", "--get", "core.sshCommand"}) {
			return tool.run(ctx, command)
		}
		return run(ctx, command)
	}
}

// An SSH alias of github.com is GitHub, so the run addresses it by name.
func TestLocalRunAddressesARepositoryBehindAnSSHAliasByName(t *testing.T) {
	t.Chdir(snapshotRepository(t))
	server := newLocalRunServer(t)
	d, _, stderr, pushes := localRunDeps(t, server)
	d.GitRemote = func(context.Context) (string, error) { return "git@github.com-work:acme/web.git", nil }
	tool := &sshConfigTool{hostnames: map[string]string{"git@github.com-work": "github.com"}}
	d.RunTool = withSSHConfig(d.RunTool, tool)
	code := Execute(t.Context(), []string{"workflow", "run", "ci.yml", "--local-head", "--no-watch"}, d)
	if code != 0 || server.resolves != 0 || len(server.named) != 2 || len(*pushes) != 2 || len(tool.calls) != 1 {
		t.Fatalf("code %d resolves %d named %q ssh %q stderr %q", code, server.resolves, server.named, tool.calls, stderr)
	}
}

// When Git reaches the remote through another SSH command, the alias may
// lead elsewhere than the default SSH configuration says. The run then looks
// the repository up in the organization instead of trusting either platform.
func TestLocalRunLooksUpARepositoryWhenGitOverridesSSH(t *testing.T) {
	t.Chdir(snapshotRepository(t))
	server := newLocalRunServer(t)
	d, _, stderr, pushes := localRunDeps(t, server)
	d.GitRemote = func(context.Context) (string, error) { return "git@work:acme/web.git", nil }
	d.Getenv = func(key string) string {
		if key == "GIT_SSH_COMMAND" {
			return "ssh -F work_config"
		}
		return ""
	}
	tool := &sshConfigTool{hostnames: map[string]string{"git@work": "github.com"}}
	d.RunTool = withSSHConfig(d.RunTool, tool)
	code := Execute(t.Context(), []string{"workflow", "run", "ci.yml", "--local-head", "--no-watch"}, d)
	if code != 0 || server.resolves != 1 || len(server.named) != 0 || len(*pushes) != 2 || len(tool.calls) != 0 {
		t.Fatalf("code %d resolves %d named %q ssh %q stderr %q", code, server.resolves, server.named, tool.calls, stderr)
	}
}
