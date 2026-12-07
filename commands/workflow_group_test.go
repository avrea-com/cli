package commands

import (
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net"
	"net/http"
	"slices"
	"strings"
	"testing"
)

const (
	workflowCI         = "wfl-" + "019a0000000070008000000000000041"
	workflowOther      = "wfl-" + "019a0000000070008000000000000042"
	workflowGroupRoute = "/orgs/" + inspectionOrg + "/workflows/" + workflowCI + "/attribution-context"
	repoWorkflows      = "/orgs/" + inspectionOrg + "/repos/" + manageRepoA + "/workflows"
)

// workflowAnswer is the API's record of workflow id charging group, nil for
// none.
func workflowAnswer(id string, group any) map[string]any {
	return map[string]any{
		"ci_provider": "github_actions", "workflow_id": id, "repository_id": manageRepoA, "repository_full_name": "acme/web",
		"name": "CI", "path": ".github/workflows/ci.yml", "state": "active", "dispatchable": true,
		"attribution_context_group_id": group, "created_at": "2026-11-01T10:00:00Z", "updated_at": "2026-11-01T10:00:00Z",
		"platform": "github", "platform_id": 77, "platform_workflow_id": 77,
	}
}

// workflowGroupAPI answers the group listing, the repository's workflows and
// the attribution write, which reply answers; by default the write answers
// with the workflow charging the group asked for.
func workflowGroupAPI(t *testing.T, reply func(manageRequest) manageReply) func(manageRequest) manageReply {
	t.Helper()
	return governanceAPI(t, func(r manageRequest) (manageReply, bool) {
		switch {
		case r.method == "GET" && r.path == repoWorkflows:
			rows := []any{map[string]any{"workflow_id": workflowCI, "name": "CI", "path": ".github/workflows/ci.yml", "platform_id": 77, "repository_full_name": "acme/web"}}
			return manageReply{200, nil, manageJSON(t, map[string]any{"data": rows, "pagination": map[string]any{"next_cursor": nil}})}, true
		case r.method == "PUT" && r.path == workflowGroupRoute:
			if reply != nil {
				return reply(r), true
			}
			return manageReply{200, nil, manageJSON(t, map[string]any{"data": workflowAnswer(workflowCI, r.body["group_id"])})}, true
		}
		return manageReply{}, false
	})
}

// A workflow named within a repository and a group named by path resolve
// before the write, which names both. Given IDs, nothing else is read.
func TestWorkflowGroupSetSendsTheResolvedGroup(t *testing.T) {
	for _, tt := range []struct {
		name  string
		args  []string
		reads []string
		line  string
	}{
		{"by name", []string{"ci.yml", "Acme/Platform", "--repo", manageRepoA}, []string{"GET " + repoWorkflows, "GET " + groupsPath, "GET " + groupsPath, "GET " + groupsPath},
			"Set the group of workflow CI in acme/web (" + workflowCI + ") to Acme/Platform (" + groupPlatform + "): its new jobs are charged to that group.\n"},
		{"by ID", []string{workflowCI, groupPlatform}, nil,
			"Set the group of workflow CI in acme/web (" + workflowCI + ") to " + groupPlatform + ": its new jobs are charged to that group.\n"},
	} {
		for _, terminal := range []bool{true, false} {
			t.Run(fmt.Sprint(tt.name, terminal), func(t *testing.T) {
				h := newManageHarness(t, managePersonal, workflowGroupAPI(t, nil))
				h.d.IsTerminal = func() bool { return terminal }
				if code := h.run(t, append([]string{"workflow", "group", "set"}, tt.args...)...); code != 0 {
					t.Fatal(code, h.stderr)
				}
				if want := append(slices.Clone(tt.reads), "PUT "+workflowGroupRoute); !slices.Equal(h.operations(), want) {
					t.Fatal(h.operations())
				}
				if body := h.requests[len(h.requests)-1].body; fmt.Sprint(body) != fmt.Sprint(map[string]any{"group_id": groupPlatform}) {
					t.Fatal(body)
				}
				if h.out.String() != tt.line || h.stderr.Len() != 0 {
					t.Fatalf("%q %q", h.out, h.stderr)
				}
			})
		}
	}
}

// Clearing sends an explicit null: the API refuses a body without the field.
func TestWorkflowGroupClearSendsNull(t *testing.T) {
	h := newManageHarness(t, managePersonal, workflowGroupAPI(t, nil))
	if code := h.run(t, "workflow", "group", "clear", "CI", "--repo", manageRepoA); code != 0 {
		t.Fatal(code, h.stderr)
	}
	if !slices.Equal(h.operations(), []string{"GET " + repoWorkflows, "PUT " + workflowGroupRoute}) {
		t.Fatal(h.operations())
	}
	if value, ok := h.requests[1].body["group_id"]; !ok || value != nil || len(h.requests[1].body) != 1 {
		t.Fatal(h.requests[1].body)
	}
	want := "Cleared the group of workflow CI in acme/web (" + workflowCI + "): its new jobs are charged by the group membership of the person who triggers them.\n"
	if h.out.String() != want {
		t.Fatalf("%q", h.out)
	}
}

func TestWorkflowGroupJSON(t *testing.T) {
	full := func(group, path any) map[string]any {
		return map[string]any{"workflow_id": workflowCI, "name": "CI", "path": ".github/workflows/ci.yml", "repository": "acme/web", "repository_id": manageRepoA, "group_id": group, "group_path": path}
	}
	for _, tt := range []struct {
		args []string
		want map[string]any
	}{
		{[]string{"set", workflowCI, "Platform", "--json", "*"}, full(groupPlatform, "Acme/Platform")},
		{[]string{"set", workflowCI, groupPlatform, "--json", "*"}, full(groupPlatform, nil)},
		{[]string{"clear", workflowCI, "--json", "*"}, full(nil, nil)},
		{[]string{"set", workflowCI, "Platform", "--json", "workflow_id,group_path"}, map[string]any{"workflow_id": workflowCI, "group_path": "Acme/Platform"}},
	} {
		h := newManageHarness(t, managePersonal, workflowGroupAPI(t, nil))
		if code := h.run(t, append([]string{"workflow", "group"}, tt.args...)...); code != 0 {
			t.Fatal(tt.args, code, h.stderr)
		}
		var record map[string]any
		if err := json.Unmarshal(h.out.Bytes(), &record); err != nil || !maps.Equal(record, tt.want) {
			t.Fatal(tt.args, err, h.out)
		}
	}
}

// Arguments and --json are checked before any request.
func TestWorkflowGroupValidatesBeforeSending(t *testing.T) {
	for _, tt := range []struct {
		args []string
		code int
		want string
	}{
		{[]string{"set", workflowCI, " / "}, 2, "Invalid value for 'GROUP'"},
		{[]string{"set", workflowCI}, 2, "Missing argument 'GROUP'"},
		{[]string{"clear", workflowCI, groupPlatform}, 2, "unexpected extra argument"},
		{[]string{"clear", workflowCI, "--json", "group"}, 1, "group"},
		{[]string{"set", workflowCI, groupPlatform, "--jq", ".group_id"}, 2, "--jq requires --json"},
	} {
		h := newManageHarness(t, managePersonal, workflowGroupAPI(t, nil))
		if code := h.run(t, append([]string{"workflow", "group"}, tt.args...)...); code != tt.code || len(h.requests) != 0 || !strings.Contains(h.stderr.String(), tt.want) {
			t.Fatal(tt.args, code, h.operations(), h.stderr)
		}
	}
}

// The API decides whether a personal access token may change a workflow: the
// command warns and sends.
func TestWorkflowGroupWarnsATokenAndSends(t *testing.T) {
	h := newManageHarness(t, "avs_fixture_private", workflowGroupAPI(t, nil))
	if code := h.run(t, "workflow", "group", "clear", workflowCI); code != 0 || len(requestsTo(h, "PUT", workflowGroupRoute)) != 1 {
		t.Fatal(code, h.operations(), h.stderr)
	}
	if !strings.Contains(h.stderr.String(), "Warning: A workflow's group is managed with a signed-in account; the API may refuse this personal access token.") {
		t.Fatal(h.stderr)
	}
}

// A refusal says nothing changed. An answer that is lost, unreadable, or for
// another workflow or group leaves the outcome unknown and gives the command
// that finds it out, naming both by ID.
func TestWorkflowGroupWriteFailures(t *testing.T) {
	setCheck := "The outcome is unknown. Rerun `avr workflow group set " + workflowCI + " " + groupPlatform + " --org " + inspectionOrg + "` to apply it: repeating the change is safe."
	clearCheck := "The outcome is unknown. Rerun `avr workflow group clear " + workflowCI + " --org " + inspectionOrg + "` to apply it: repeating the change is safe."
	answer := func(id string, group any) manageReply {
		return manageReply{200, nil, manageJSON(t, map[string]any{"data": workflowAnswer(id, group)})}
	}
	unattributed := workflowAnswer(workflowCI, nil)
	delete(unattributed, "attribution_context_group_id")
	for _, tt := range []struct {
		name  string
		clear bool
		reply manageReply
		code  int
		want  string
		not   string
	}{
		{"hidden", false, manageReply{404, nil, `{"detail":"Not Found"}`}, 1, "Nothing changed. The workflow or the group may not exist, or may be hidden from you; only GitHub Actions workflows in repositories you can read take a group. Setting a workflow's group may also not be available with this credential, organization or server.", "outcome is unknown"},
		{"suspended", false, manageReply{409, nil, `{"detail":"Group or an ancestor is suspended"}`}, 1, "(HTTP 409): Group or an ancestor is suspended\n  Hint: Nothing changed.", "outcome is unknown"},
		{"not an administrator", false, manageReply{403, nil, `{"detail":"Organization admin access required"}`}, 1, "Nothing changed.", "outcome is unknown"},
		{"server error", false, manageReply{502, nil, `{}`}, 1, setCheck, "Nothing changed"},
		{"unreadable answer", false, manageReply{200, nil, `{"data":[]}`}, 1, setCheck, "Nothing changed"},
		{"another workflow", false, answer(workflowOther, groupPlatform), 1, setCheck, "Nothing changed"},
		{"another group", false, answer(workflowCI, groupAcme), 1, setCheck, "Nothing changed"},
		{"no group", false, answer(workflowCI, nil), 1, setCheck, "Nothing changed"},
		{"no group field", false, manageReply{200, nil, manageJSON(t, map[string]any{"data": unattributed})}, 1, setCheck, "Nothing changed"},
		{"clear answered with a group", true, answer(workflowCI, groupPlatform), 1, clearCheck, "Nothing changed"},
		{"clear without the group field", true, manageReply{200, nil, manageJSON(t, map[string]any{"data": unattributed})}, 1, clearCheck, "Nothing changed"},
		// A zero reply drops the connection after the API has the request.
		{"lost answer", false, manageReply{}, 1, setCheck, "Nothing changed"},
		{"clear lost", true, manageReply{}, 1, clearCheck, "Nothing changed"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			h := newManageHarness(t, managePersonal, workflowGroupAPI(t, func(manageRequest) manageReply { return tt.reply }))
			if tt.reply.status == 0 {
				api := h.d.HTTP.Transport
				h.d.HTTP = &http.Client{Transport: watchTransportFunc(func(r *http.Request) (*http.Response, error) {
					response, err := api.RoundTrip(r)
					if err != nil || r.Method != "PUT" {
						return response, err
					}
					_ = response.Body.Close()
					return nil, &net.OpError{Op: "read", Net: "tcp", Err: io.ErrUnexpectedEOF}
				})}
			}
			args := []string{"workflow", "group", "set", workflowCI, "Acme/Platform"}
			if tt.clear {
				args = []string{"workflow", "group", "clear", workflowCI}
			}
			if code := h.run(t, args...); code != tt.code || len(requestsTo(h, "PUT", workflowGroupRoute)) != 1 {
				t.Fatal(code, h.operations(), h.stderr)
			}
			if !strings.Contains(h.stderr.String(), tt.want) || strings.Contains(h.stderr.String(), tt.not) || h.out.Len() != 0 {
				t.Fatalf("%s\nstdout: %s", h.stderr, h.out)
			}
		})
	}
}

// Each workflow group command reaches only operations the schema defines, in
// order.
func TestAPIContractWorkflowGroup(t *testing.T) {
	document := loadContractDocument(t)
	const org = "/orgs/{org_id}"
	put := "PUT " + org + "/workflows/{workflow_id}/attribution-context"
	listing := "GET " + org + "/groups"
	for _, tc := range []struct {
		args       string
		operations []string
	}{
		{"workflow group set ci.yml Acme/Platform --repo " + manageRepoA, []string{"GET " + org + "/repos/{repo_id}/workflows", listing, listing, listing, put}},
		{"workflow group set " + workflowCI + " " + groupPlatform, []string{put}},
		{"workflow group clear " + workflowCI, []string{put}},
	} {
		t.Run(tc.args, func(t *testing.T) {
			api := workflowGroupAPI(t, nil)
			h, operations := contractHarness(t, document, api)
			if code := h.run(t, strings.Fields(tc.args)...); code != 0 || !slices.Equal(*operations, tc.operations) {
				t.Fatal(code, *operations, h.stderr)
			}
		})
	}
}

// groupInUse answers a deletion of the Platform group with blockers.
func groupInUse(t *testing.T, blockers ...map[string]any) func(manageRequest) manageReply {
	t.Helper()
	refusal := manageReply{409, nil, manageJSON(t, map[string]any{"code": "group_in_use", "detail": "The group is in use", "blockers": blockers, "hidden_blocker_count": 0})}
	api := workflowGroupAPI(t, nil)
	return func(r manageRequest) manageReply {
		if r.method == "DELETE" && r.path == platformRoute {
			return refusal
		}
		return api(r)
	}
}

// The command a deletion refusal names for a workflow clears that workflow's
// group, run as printed.
func TestGroupDeleteWorkflowHintClearsTheWorkflow(t *testing.T) {
	h := newManageHarness(t, managePersonal, groupInUse(t, map[string]any{"type": "workflow", "workflow_id": workflowCI, "repository_id": manageRepoA}))
	if code := h.run(t, "group", "delete", "Acme/Platform", "--yes"); code != 1 {
		t.Fatal(code, h.stderr)
	}
	_, hint, found := strings.Cut(h.stderr.String(), "can clear that with `avr ")
	command, _, closed := strings.Cut(hint, "`")
	if !found || !closed {
		t.Fatal(h.stderr)
	}
	h.stderr.Reset()
	if code := h.run(t, strings.Fields(command)...); code != 0 {
		t.Fatal(command, code, h.stderr)
	}
	puts := requestsTo(h, "PUT", workflowGroupRoute)
	if len(puts) != 1 {
		t.Fatal(command, h.operations())
	}
	if value, ok := puts[0].body["group_id"]; !ok || value != nil {
		t.Fatal(command, puts[0].body)
	}
}

// The hints name commands, never the console or a raw API call, and quote
// what the API reported so a pasted command runs on that value alone.
func TestGroupDeleteHintsQuoteWhatTheAPINamed(t *testing.T) {
	h := newManageHarness(t, managePersonal, groupInUse(t,
		map[string]any{"type": "suspension", "suspension_id": "sus-1", "user_id": "usr-1 $(id)"},
		map[string]any{"type": "workflow", "workflow_id": "wfl-1;id", "repository_id": manageRepoA},
	))
	if code := h.run(t, "group", "delete", groupPlatform, "--yes"); code != 1 || groupLookups(h) != 0 {
		t.Fatal(code, h.operations(), h.stderr)
	}
	message := h.stderr.String()
	for _, want := range []string{
		"a suspension of member usr-1 $(id): clear it with `avr group suspension clear " + groupPlatform + " 'usr-1 $(id)' --org " + inspectionOrg + "`",
		"workflow wfl-1;id of repository " + manageRepoA + " charges its jobs to this group: an organization administrator with access to the repository can clear that with `avr workflow group clear 'wfl-1;id' --org " + inspectionOrg + "`",
	} {
		if !strings.Contains(message, want) {
			t.Errorf("missing %q in %s", want, message)
		}
	}
	if strings.Contains(message, "console") || strings.Contains(message, "avr api") {
		t.Fatal(message)
	}
}

// A change does not guess between a workflow whose display name the
// identifier is and another whose file it names: only a read takes the
// display name. The path or the ID names one of them.
func TestWorkflowGroupRefusesANameThatIsAnotherWorkflowsFile(t *testing.T) {
	otherRoute := "/orgs/" + inspectionOrg + "/workflows/" + workflowOther + "/attribution-context"
	api := func(t *testing.T) func(manageRequest) manageReply {
		return governanceAPI(t, func(r manageRequest) (manageReply, bool) {
			switch {
			case r.method == "GET" && r.path == repoWorkflows:
				rows := []any{
					map[string]any{"workflow_id": workflowCI, "name": "CI", "path": ".github/workflows/ci.yml", "repository_full_name": "acme/web"},
					map[string]any{"workflow_id": workflowOther, "name": "ci.yml", "path": ".github/workflows/nightly.yml", "repository_full_name": "acme/web"},
				}
				return manageReply{200, nil, manageJSON(t, map[string]any{"data": rows, "pagination": map[string]any{"next_cursor": nil}})}, true
			case r.method == "PUT" && (r.path == workflowGroupRoute || r.path == otherRoute):
				id := workflowCI
				if r.path == otherRoute {
					id = workflowOther
				}
				return manageReply{200, nil, manageJSON(t, map[string]any{"data": workflowAnswer(id, r.body["group_id"])})}, true
			}
			return manageReply{}, false
		})
	}
	for _, verb := range [][]string{{"set", "ci.yml", groupPlatform}, {"clear", "ci.yml"}} {
		h := newManageHarness(t, managePersonal, api(t))
		code := h.run(t, append(append([]string{"workflow", "group"}, verb...), "--repo", manageRepoA)...)
		if code != 1 || len(writes(h)) != 0 || !strings.Contains(h.stderr.String(), "Ambiguous workflow 'ci.yml'. Matches: ci.yml, CI.") {
			t.Fatal(verb, code, h.operations(), h.stderr)
		}
	}
	// The whole path names the file's workflow, and a name only one has
	// names that one.
	for identifier, route := range map[string]string{".github/workflows/ci.yml": workflowGroupRoute, "nightly": otherRoute, "CI": workflowGroupRoute} {
		h := newManageHarness(t, managePersonal, api(t))
		if code := h.run(t, "workflow", "group", "clear", identifier, "--repo", manageRepoA); code != 0 || fmt.Sprint(writes(h)) != "[PUT "+route+"]" {
			t.Fatal(identifier, code, h.operations(), h.stderr)
		}
	}
}

// Only a GitHub Actions workflow takes a group, so a file both providers
// have names the GitHub one, and the lookup asks for that provider alone.
func TestWorkflowGroupResolvesAmongGitHubActionsWorkflows(t *testing.T) {
	otherRoute := "/orgs/" + inspectionOrg + "/workflows/" + workflowOther + "/attribution-context"
	api := governanceAPI(t, func(r manageRequest) (manageReply, bool) {
		switch {
		case r.method == "GET" && r.path == repoWorkflows:
			rows := []any{
				map[string]any{"ci_provider": "github_actions", "workflow_id": workflowCI, "name": "Platform", "path": ".github/workflows/actions-platform.yml", "repository_full_name": "acme/web"},
				map[string]any{"ci_provider": "github_actions", "workflow_id": workflowOther, "name": "Nightly", "path": ".github/workflows/wfl-nightly.yml", "repository_full_name": "acme/web"},
			}
			if r.query.Get("ci_provider") != "github_actions" {
				rows = append(rows,
					map[string]any{"ci_provider": "avrea_ci", "workflow_id": "wfl-019a0000000070008000000000000049", "name": "Platform", "path": ".avrea/workflows/actions-platform.yml", "repository_full_name": "acme/web"},
					map[string]any{"ci_provider": "avrea_ci", "workflow_id": "wfl-019a000000007000800000000000004a", "name": "Deploy", "path": ".avrea/workflows/deploy.yml", "repository_full_name": "acme/web"})
			}
			return manageReply{200, nil, manageJSON(t, map[string]any{"data": rows, "pagination": map[string]any{"next_cursor": nil}})}, true
		case r.method == "PUT" && (r.path == workflowGroupRoute || r.path == otherRoute):
			id := workflowCI
			if r.path == otherRoute {
				id = workflowOther
			}
			return manageReply{200, nil, manageJSON(t, map[string]any{"data": workflowAnswer(id, r.body["group_id"])})}, true
		}
		return manageReply{}, false
	})
	for _, verb := range [][]string{{"set", "actions-platform.yml", groupPlatform}, {"clear", "actions-platform.yml"}, {"clear", "Platform"}} {
		h := newManageHarness(t, managePersonal, api)
		code := h.run(t, append(append([]string{"workflow", "group"}, verb...), "--repo", manageRepoA)...)
		if code != 0 || fmt.Sprint(writes(h)) != "[PUT "+workflowGroupRoute+"]" {
			t.Fatal(verb, code, h.operations(), h.stderr)
		}
	}
	// A file name that starts like a workflow ID is still a file name.
	h := newManageHarness(t, managePersonal, api)
	if code := h.run(t, "workflow", "group", "clear", "wfl-nightly.yml", "--repo", manageRepoA); code != 0 || fmt.Sprint(writes(h)) != "[PUT "+otherRoute+"]" {
		t.Fatal(code, h.operations(), h.stderr)
	}
	// A workflow only another provider has is not found, in one lookup of
	// GitHub Actions workflows, and the refusal says which were searched.
	h = newManageHarness(t, managePersonal, api)
	code := h.run(t, "workflow", "group", "clear", "Deploy", "--repo", manageRepoA)
	lookups := requestsTo(h, "GET", repoWorkflows)
	if code != 1 || len(writes(h)) != 0 || len(lookups) != 1 || lookups[0].query.Get("ci_provider") != "github_actions" ||
		!strings.Contains(h.stderr.String(), "not found among the repository's github_actions workflows") {
		t.Fatal(code, h.operations(), h.stderr)
	}
}

// A workflow ID in another letter case is not an ID, and must not fall
// through to a workflow that has the ID as its name.
func TestWorkflowGroupRefusesAnIDInAnotherCase(t *testing.T) {
	otherRoute := "/orgs/" + inspectionOrg + "/workflows/" + workflowOther + "/attribution-context"
	api := governanceAPI(t, func(r manageRequest) (manageReply, bool) {
		switch {
		case r.method == "GET" && r.path == repoWorkflows:
			rows := []any{
				map[string]any{"ci_provider": "github_actions", "workflow_id": workflowCI, "name": "CI", "path": ".github/workflows/ci.yml", "repository_full_name": "acme/web"},
				map[string]any{"ci_provider": "github_actions", "workflow_id": workflowOther, "name": workflowCI, "path": ".github/workflows/lookalike.yml", "repository_full_name": "acme/web"},
			}
			return manageReply{200, nil, manageJSON(t, map[string]any{"data": rows, "pagination": map[string]any{"next_cursor": nil}})}, true
		case r.method == "PUT" && (r.path == workflowGroupRoute || r.path == otherRoute):
			return manageReply{200, nil, manageJSON(t, map[string]any{"data": workflowAnswer(workflowOther, r.body["group_id"])})}, true
		}
		return manageReply{}, false
	})
	value := "wfl-" + strings.ToUpper(strings.TrimPrefix(workflowCI, "wfl-"))
	for _, verb := range [][]string{{"set", value, groupPlatform}, {"clear", value}} {
		h := newManageHarness(t, managePersonal, api)
		code := h.run(t, append(append([]string{"workflow", "group"}, verb...), "--repo", manageRepoA)...)
		if code != 2 || len(writes(h)) != 0 || !strings.Contains(h.stderr.String(), "IDs are lowercase") {
			t.Fatal(verb, code, h.operations(), h.stderr)
		}
	}
}
