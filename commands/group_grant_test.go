package commands

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"testing"
)

const (
	grantsPath        = "/orgs/" + inspectionOrg + "/resource-grants"
	grantsBulk        = grantsPath + "/bulk"
	grantReposPath    = "/orgs/" + inspectionOrg + "/repos"
	grantInstallsPath = "/orgs/" + inspectionOrg + "/installations"
	grantVM           = "cvm-" + "019a0000000070008000000000000041"
	grantVMOther      = "cvm-" + "019a0000000070008000000000000042"
	grantRepoTools    = "rep-" + "019a0000000070008000000000000043"
	grantRepoDeploy   = "rep-" + "019a0000000070008000000000000044"
	grantRepoHosted   = "rep-" + "019a0000000070008000000000000045"
	grantRepoOld      = "rep-" + "019a0000000070008000000000000049"
	grantInstall      = "ins-" + "019a0000000070008000000000000046"
	grantInstallLab   = "ins-" + "019a0000000070008000000000000047"
	grantInstallTwin  = "ins-" + "019a0000000070008000000000000048"
	grantCheck        = "Check it with `avr group grant list " + groupPlatform + " --org " + inspectionOrg + "` before retrying. Raise --limit when the list says more remain."
)

func storedGrant(n int, group, kind string, id any, level string) map[string]any {
	return map[string]any{
		"grant_id": fmt.Sprintf("rgr-019a00000000700080000000000000%02d", n), "principal_type": "group", "group_id": group, "api_key_id": nil,
		"resource_type": kind, "resource_id": id, "access_level": level, "granted_by": memberMe,
		"created_at": "2026-11-01T10:00:00Z", "updated_at": "2026-11-02T10:00:00Z",
	}
}

// grantFixture is what the grant routes answer with.
type grantFixture struct {
	// held are the stored grants, which the listing serves two per page and
	// the bulk writer answers from, as the API does.
	held []map[string]any
	// answers replaces the writer's result for an object, by resource ID or
	// "" for every object: "omit", "twice", "other action", or a refusal code.
	answers map[string]string
	// handle can answer any request first.
	handle func(manageRequest) (manageReply, bool)
}

func (f grantFixture) api(t *testing.T) func(manageRequest) manageReply {
	t.Helper()
	paged := func(r manageRequest, rows []map[string]any, size int) manageReply {
		start := 0
		if cursor := r.query.Get("cursor"); cursor != "" {
			start = int(cursor[0] - '0')
		}
		end := min(start+size, len(rows))
		// An empty listing is an empty array, as the API answers.
		rows = append([]map[string]any{}, rows...)
		pagination := map[string]any{"next_cursor": nil}
		if end < len(rows) {
			pagination["next_cursor"] = string(rune('0' + end))
		}
		return manageReply{200, nil, manageJSON(t, map[string]any{"data": rows[start:end], "pagination": pagination})}
	}
	repositories := []map[string]any{
		{"repository_id": grantRepoDeploy, "name": "deploy", "full_name": inspectionOrg + "/deploy", "platform": "avrea"},
		{"repository_id": grantRepoOld, "name": "tools-old", "full_name": inspectionOrg + "/tools-old", "platform": "avrea"},
		{"repository_id": grantRepoTools, "name": "Tools", "full_name": inspectionOrg + "/Tools", "platform": "avrea"},
		{"repository_id": "rep-019a0000000070008000000000000051", "name": "web-client", "full_name": "aaa/web-client", "platform": "github"},
		{"repository_id": "rep-019a0000000070008000000000000052", "name": "web-ui", "full_name": "aaa/web-ui", "platform": "gitlab"},
		{"repository_id": grantRepoHosted, "name": "web", "full_name": "acme/web", "platform": "github"},
	}
	installations := []map[string]any{
		{"installation_id": grantInstall, "platform": "github", "target_name": "acme"},
		{"installation_id": grantInstallLab, "platform": "gitlab", "target_name": "twin"},
		{"installation_id": grantInstallTwin, "platform": "github", "target_name": "Twin"},
	}
	return governanceAPI(t, func(r manageRequest) (manageReply, bool) {
		if f.handle != nil {
			if reply, ok := f.handle(r); ok {
				return reply, true
			}
		}
		switch {
		case r.method == "GET" && r.path == grantsPath:
			rows := slices.Clone(f.held)
			if group := r.query.Get("group_id"); group != "" {
				rows = slices.DeleteFunc(rows, func(row map[string]any) bool { return "eq."+fieldText(row, "group_id") != group })
			} else {
				rows = slices.DeleteFunc(rows, func(row map[string]any) bool {
					return "eq."+fieldText(row, "resource_type") != r.query.Get("resource_type") || (row["resource_id"] != nil && "eq."+fieldText(row, "resource_id") != r.query.Get("resource_id"))
				})
			}
			return paged(r, rows, 2), true
		case r.method == "GET" && r.path == grantReposPath:
			rows := slices.DeleteFunc(slices.Clone(repositories), func(row map[string]any) bool {
				return (r.query.Get("platform") != "" && row["platform"] != r.query.Get("platform")) || !strings.Contains(strings.ToLower(fieldText(row, "full_name")), strings.ToLower(r.query.Get("q")))
			})
			return paged(r, rows, 2), true
		case r.method == "GET" && r.path == grantInstallsPath:
			return manageReply{200, nil, manageJSON(t, map[string]any{"data": installations, "pagination": map[string]any{"next_cursor": nil}})}, true
		case r.method == "POST" && r.path == grantsBulk:
			return f.write(t, r), true
		}
		return manageReply{}, false
	})
}

// write answers a bulk change from the held grants: an add replaces a level
// and a remove deletes one, each reporting the level it found.
func (f grantFixture) write(t *testing.T, r manageRequest) manageReply {
	t.Helper()
	results := []map[string]any{}
	for _, action := range []string{"add", "remove"} {
		items, _ := r.body[action].([]any)
		for _, raw := range items {
			item := raw.(map[string]any)
			result := map[string]any{"group_id": item["group_id"], "resource_type": item["resource_type"], "resource_id": item["resource_id"], "access_level": item["access_level"], "action": action, "status": "ok", "detail": nil, "previous_level": nil}
			for _, held := range f.held {
				if held["group_id"] == item["group_id"] && held["resource_type"] == item["resource_type"] && held["resource_id"] == item["resource_id"] {
					result["previous_level"] = held["access_level"]
				}
			}
			switch {
			case action == "add" && result["previous_level"] == item["access_level"]:
				result["status"], result["detail"], result["previous_level"] = "noop", "already_granted", nil
			case action == "remove" && result["previous_level"] == nil:
				result["status"], result["detail"] = "noop", "not_directly_granted"
			}
			switch answer := f.answers[fieldText(item, "resource_id")]; answer {
			case "":
			case "omit":
				continue
			case "twice":
				results = append(results, result)
			case "other action":
				result["action"] = "remove"
			default:
				result["status"], result["detail"], result["previous_level"] = "error", answer, nil
			}
			results = append(results, result)
		}
	}
	return manageReply{200, nil, manageJSON(t, map[string]any{"results": results})}
}

func grantRows(t *testing.T, h *manageHarness) []map[string]any {
	t.Helper()
	var rows []map[string]any
	if err := json.Unmarshal(h.out.Bytes(), &rows); err != nil {
		t.Fatal(err, h.out)
	}
	return rows
}

// One command is one bulk request: names resolve first, across pages, and
// --yes needs no read of the group's grants.
func TestGroupGrantAddSendsOneBulkRequest(t *testing.T) {
	h := newManageHarness(t, managePersonal, grantFixture{}.api(t))
	code := h.run(t, "group", "grant", "add", "Acme/Platform",
		"--repo", "tools", "--repo", "deploy:write", "--vm", grantVM+":admin", "--all-vms", "read",
		"--installation", "ACME", "--firewall-rule", manageRuleA, "--all-firewall-rules", "--yes", "--json", "*")
	if code != 0 {
		t.Fatal(code, h.stderr)
	}
	posts := requestsTo(h, "POST", grantsBulk)
	if len(posts) != 1 || len(requestsTo(h, "GET", grantsPath)) != 0 {
		t.Fatal(h.operations())
	}
	grant := func(kind string, id any, level string) map[string]any {
		return map[string]any{"group_id": groupPlatform, "resource_type": kind, "resource_id": id, "access_level": level}
	}
	want := map[string]any{"add": []any{
		grant("repository", grantRepoTools, "read"), grant("repository", grantRepoDeploy, "write"),
		grant("customer_vm", grantVM, "admin"), grant("customer_vm", nil, "read"),
		grant("installation", grantInstall, "read"),
		grant("egress_firewall_rule", manageRuleA, "read"), grant("egress_firewall_rule", nil, "read"),
	}}
	if fmt.Sprint(posts[0].body) != fmt.Sprint(want) {
		t.Fatalf("body %v", posts[0].body)
	}
	// One listing of the repositories Avrea hosts serves every name, and the
	// name was on its second page.
	if lookups := requestsTo(h, "GET", grantReposPath); len(lookups) != 2 || lookups[0].query.Get("platform") != "avrea" || lookups[0].query.Has("q") {
		t.Fatal(h.operations())
	}
	rows := grantRows(t, h)
	first := map[string]any{
		"group_id": groupPlatform, "group_path": "Acme/Platform", "resource_type": "repository", "resource_id": grantRepoTools, "resource": "tools",
		"access_level": "read", "previous_level": nil, "action": "add", "status": "ok", "detail": nil, "outcome": "granted",
	}
	if len(rows) != 7 || fmt.Sprint(rows[0]) != fmt.Sprint(first) || rows[3]["resource_id"] != nil || rows[3]["resource"] != nil {
		t.Fatal(rows)
	}
}

// An add replaces the level the group holds, so the group's grants decide
// whether it asks: lowering, admin and type-wide grants do, a new or raised
// grant below admin does not.
func TestGroupGrantAddAsksWhenAccessDropsOrWidens(t *testing.T) {
	held := []map[string]any{
		storedGrant(1, groupPlatform, "customer_vm", grantVM, "write"),
		storedGrant(2, groupPlatform, "repository", grantRepoTools, "read"),
		// On the second page, and on another group's edge: neither may be missed
		// nor mistaken for this group's.
		storedGrant(3, groupPlatform, "customer_vm", nil, "admin"),
		storedGrant(4, groupData, "customer_vm", grantVMOther, "admin"),
		storedGrant(5, groupPlatform, "repository", nil, "read"),
	}
	for _, tt := range []struct {
		name string
		args []string
		asks string
	}{
		{"new grant", []string{"--vm", grantVMOther + ":write"}, ""},
		{"raise below admin", []string{"--repo", "tools:write"}, ""},
		{"unchanged", []string{"--vm", grantVM + ":write"}, ""},
		{"unchanged type-wide", []string{"--all-vms", "admin"}, ""},
		{"lower", []string{"--vm", grantVM + ":read"}, "VM " + grantVM + ": lower from write to read"},
		{"lower type-wide", []string{"--all-vms", "read"}, "every VM: lower from admin to read"},
		{"raise type-wide", []string{"--all-repos", "write"}, "every repository hosted by Avrea: raise from read to write"},
		{"raise to admin", []string{"--vm", grantVM + ":admin"}, "VM " + grantVM + ": raise from write to admin"},
		{"new admin", []string{"--vm", grantVMOther + ":admin"}, "VM " + grantVMOther + ": grant admin"},
		{"new type-wide", []string{"--all-firewall-rules"}, "every firewall rule: grant read"},
		{"one of several", []string{"--vm", grantVMOther + ":write", "--vm", grantVM + ":read"}, "VM " + grantVMOther + ": grant write"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			for _, answer := range []string{"", "y\n"} {
				h := newManageHarness(t, managePersonal, grantFixture{held: held}.api(t))
				h.d.In = strings.NewReader(answer)
				code := h.run(t, append([]string{"group", "grant", "add", "Acme/Platform"}, tt.args...)...)
				sent := len(requestsTo(h, "POST", grantsBulk))
				if want := tt.asks == "" || answer != ""; (want && sent != 1) || (!want && sent != 0) || (code == 0) != want {
					t.Fatal(answer, code, h.operations(), h.stderr)
				}
				if asked := strings.Contains(h.out.String(), "Apply them?"); asked != (tt.asks != "") || !strings.Contains(h.out.String(), tt.asks) {
					t.Fatal(h.out)
				}
				reads := requestsTo(h, "GET", grantsPath)
				if len(reads) != 2 || reads[0].query.Get("group_id") != "eq."+groupPlatform {
					t.Fatal(h.operations())
				}
				// Every page of the read takes the largest page, and the group
				// is found in one pass over the group listing.
				for _, read := range reads {
					if read.query.Get("limit") != strconv.Itoa(groupGrantPageLimit) {
						t.Fatal(read.query)
					}
				}
				if lookups, pages := groupLookups(h), (len(groupTree())+1)/2; lookups != pages {
					t.Fatal(lookups, pages, h.operations())
				}
			}
		})
	}
}

func TestGroupGrantPromptStaysOffMachineOutput(t *testing.T) {
	h := newManageHarness(t, managePersonal, grantFixture{}.api(t))
	h.d.In = strings.NewReader("y\n")
	if code := h.run(t, "group", "grant", "add", groupPlatform, "--all-vms", "write", "--json", "outcome"); code != 0 {
		t.Fatal(code, h.stderr)
	}
	if rows := grantRows(t, h); len(rows) != 1 || rows[0]["outcome"] != "granted" || !strings.Contains(h.stderr.String(), "every VM: grant write") {
		t.Fatal(rows, h.stderr)
	}
	// A group named by ID needs no group listing.
	if groupLookups(h) != 0 {
		t.Fatal(h.operations())
	}
	// With prompts disabled, a yes on stdin answers nothing.
	h = newManageHarness(t, managePersonal, grantFixture{}.api(t))
	h.d.In = strings.NewReader("y\n")
	h.d.Getenv = func(name string) string { return map[string]string{"AVR_PROMPT_DISABLED": "1"}[name] }
	if code := h.run(t, "group", "grant", "remove", groupPlatform, "--vm", grantVM); code != 1 || len(writes(h)) != 0 || !strings.Contains(h.stderr.String(), "but AVR_PROMPT_DISABLED is set") {
		t.Fatal(code, h.operations(), h.stderr)
	}
}

// Every item reports what the write did to it. An item the API refuses, or
// whose result cannot be trusted, fails the command.
func TestGroupGrantAddReportsEachResult(t *testing.T) {
	held := []map[string]any{
		storedGrant(1, groupPlatform, "customer_vm", grantVM, "write"),
		storedGrant(2, groupPlatform, "repository", grantRepoTools, "admin"),
		storedGrant(3, groupPlatform, "installation", grantInstall, "read"),
	}
	args := []string{"group", "grant", "add", "Acme/Platform", "--vm", grantVM + ":admin", "--repo", "tools", "--installation", "acme", "--vm", grantVMOther + ":read", "--firewall-rule", manageRuleA, "--firewall-rule", manageRuleB, "--repo", grantRepoDeploy, "--yes"}
	fixture := grantFixture{held: held, answers: map[string]string{manageRuleA: "level_not_allowed", manageRuleB: "omit", grantRepoDeploy: "twice"}}
	h := newManageHarness(t, managePersonal, fixture.api(t))
	if code := h.run(t, append(args, "--json", "resource_id,outcome,status,detail,previous_level")...); code != 1 {
		t.Fatal(code, h.stderr)
	}
	var got []string
	for _, row := range grantRows(t, h) {
		got = append(got, fmt.Sprint(row["resource_id"], " ", row["outcome"], " ", row["previous_level"]))
	}
	want := []string{
		grantRepoTools + " lowered admin", grantRepoDeploy + " unknown <nil>", grantVM + " raised write", grantVMOther + " granted <nil>",
		grantInstall + " unchanged <nil>", manageRuleA + " refused <nil>", manageRuleB + " unknown <nil>",
	}
	if !slices.Equal(got, want) {
		t.Fatalf("got  %v\nwant %v", got, want)
	}
	if want := "Error: Not every grant was changed: 3 changed, 1 already in place, 1 refused, 2 with an unknown outcome.\n  Hint: " + grantCheck; !strings.Contains(h.stderr.String(), want) {
		t.Fatal(h.stderr)
	}

	h = newManageHarness(t, managePersonal, fixture.api(t))
	h.d.IsTerminal = func() bool { return true }
	if code := h.run(t, args...); code != 1 {
		t.Fatal(code, h.stderr)
	}
	for _, want := range []string{
		"Group Acme/Platform (" + groupPlatform + ")",
		"repository tools (" + grantRepoTools + ")", "lowered from admin to read",
		"raised from write to admin", "granted read", "already read",
		"refused: this type of object does not take the level",
		"unknown: the API returned no result for this grant",
		"unknown: the API returned more than one result for this grant",
	} {
		if !strings.Contains(h.out.String(), want) {
			t.Fatalf("missing %q in\n%s", want, h.out)
		}
	}
}

// A removal always asks, sends no level, and says so when the group held no
// grant of its own: the access can still come from elsewhere.
func TestGroupGrantRemove(t *testing.T) {
	held := []map[string]any{
		storedGrant(1, groupPlatform, "customer_vm", grantVM, "write"),
		storedGrant(2, groupPlatform, "customer_vm", nil, "read"),
	}
	args := []string{"group", "grant", "remove", "Acme/Platform", "--vm", grantVM, "--all-vms", "--installation", grantInstall}
	for _, answer := range []string{"", "n\n", "y\n"} {
		h := newManageHarness(t, managePersonal, grantFixture{held: held}.api(t))
		h.d.In = strings.NewReader(answer)
		code := h.run(t, args...)
		if sent, want := len(writes(h)), answer == "y\n"; (want && sent != 1) || (!want && sent != 0) || (code == 0) != want {
			t.Fatal(answer, code, h.operations(), h.stderr)
		}
		for _, want := range []string{"Remove 3 grant(s) from group Acme/Platform (" + groupPlatform + "):", "  VM " + grantVM, "  every VM", "  installation " + grantInstall, "Remove them?"} {
			if !strings.Contains(h.out.String(), want) {
				t.Fatalf("missing %q in\n%s", want, h.out)
			}
		}
		// A removal names objects by ID without any lookup, so one whose
		// object is gone still works.
		if len(requestsTo(h, "GET", grantInstallsPath))+len(requestsTo(h, "GET", grantsPath)) != 0 {
			t.Fatal(h.operations())
		}
	}

	h := newManageHarness(t, managePersonal, grantFixture{held: held}.api(t))
	if code := h.run(t, append(args, "--yes", "--json", "resource_id,outcome,previous_level,access_level")...); code != 0 {
		t.Fatal(code, h.stderr)
	}
	edge := func(kind string, id any) map[string]any {
		return map[string]any{"group_id": groupPlatform, "resource_type": kind, "resource_id": id}
	}
	want := map[string]any{"remove": []any{edge("customer_vm", grantVM), edge("customer_vm", nil), edge("installation", grantInstall)}}
	if posts := requestsTo(h, "POST", grantsBulk); len(posts) != 1 || fmt.Sprint(posts[0].body) != fmt.Sprint(want) {
		t.Fatal(h.operations(), posts)
	}
	rows := grantRows(t, h)
	if len(rows) != 3 || rows[0]["outcome"] != "removed" || rows[0]["previous_level"] != "write" || rows[0]["access_level"] != nil || rows[2]["outcome"] != "not_granted" {
		t.Fatal(rows)
	}
	if !strings.Contains(h.stderr.String(), "1 of these the group did not hold itself.") {
		t.Fatal(h.stderr)
	}
}

// A refusal before any write says nothing changed; an answer that is lost or
// unreadable says the outcome is unknown and how to check it by group ID.
func TestGroupGrantWriteFailures(t *testing.T) {
	for _, tt := range []struct {
		name  string
		reply manageReply
		code  int
		want  []string
		not   string
	}{
		{"hidden route", manageReply{404, nil, `{"detail":"Not Found"}`}, 1, []string{"Nothing changed. Changing group grants is not available with this credential, organization or server."}, "outcome is unknown"},
		{"busy", manageReply{409, http.Header{"Retry-After": {"2"}}, `{"detail":"A named object is busy; nothing was written, retry shortly"}`}, 1, []string{"Nothing changed. Another change holds the organization's grants or a named object; the request is safe to retry. Retry in 2s."}, "outcome is unknown"},
		{"too many", manageReply{422, nil, `{"detail":[{"type":"value_error","loc":["body"],"msg":"Value error, Provide between 1 and 250 items before deduplication"}]}`}, 1, []string{"Nothing changed.", "HTTP 422"}, "outcome is unknown"},
		{"recent sign-in", manageReply{403, http.Header{"X-Reauthentication-Required": {"true"}}, `{"detail":"Recent sign-in required"}`}, 4, []string{"Nothing changed.", "avr auth device-login"}, "outcome is unknown"},
		{"server error", manageReply{502, nil, `{}`}, 1, []string{"The outcome is unknown. " + grantCheck}, "Nothing changed"},
		{"unreadable answer", manageReply{200, nil, `{"results":"none"}`}, 1, []string{"The outcome is unknown. " + grantCheck}, "Nothing changed"},
		// A zero reply drops the connection after the API has the request.
		{"lost answer", manageReply{}, 1, []string{"Could not confirm the request to ", "The outcome is unknown. " + grantCheck}, "Nothing changed"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			for _, action := range []string{"add", "remove"} {
				value := grantVM
				if action == "add" {
					value += ":read"
				}
				h := newManageHarness(t, managePersonal, grantFixture{handle: func(r manageRequest) (manageReply, bool) {
					return tt.reply, r.method == "POST" && r.path == grantsBulk
				}}.api(t))
				if tt.reply.status == 0 {
					api := h.d.HTTP.Transport
					h.d.HTTP = &http.Client{Transport: watchTransportFunc(func(r *http.Request) (*http.Response, error) {
						response, err := api.RoundTrip(r)
						if err != nil || r.Method != "POST" || r.URL.Path != grantsBulk {
							return response, err
						}
						_ = response.Body.Close()
						return nil, &net.OpError{Op: "read", Net: "tcp", Err: io.ErrUnexpectedEOF}
					})}
				}
				if code := h.run(t, "group", "grant", action, "Acme/Platform", "--vm", value, "--yes"); code != tt.code || len(requestsTo(h, "POST", grantsBulk)) != 1 {
					t.Fatal(action, code, h.operations(), h.stderr)
				}
				for _, want := range tt.want {
					if !strings.Contains(h.stderr.String(), want) {
						t.Fatalf("%s: missing %q in\n%s", action, want, h.stderr)
					}
				}
				if strings.Contains(h.stderr.String(), tt.not) || h.out.Len() != 0 {
					t.Fatal(action, h.stderr, h.out)
				}
			}
		})
	}
}

// What no request could accept is refused before any request, with a group
// named by ID so that none is needed to tell.
func TestGroupGrantRefusesBadOptionsBeforeAnyRequest(t *testing.T) {
	for _, tt := range []struct {
		args []string
		code int
		want string
	}{
		{[]string{"add", groupPlatform}, 2, "Pass at least one of --repo, --all-repos, --vm, --all-vms, --installation, --all-installations, --firewall-rule or --all-firewall-rules."},
		{[]string{"add", groupPlatform, "--vm", grantVM}, 2, "a group's VM grant names its level. Use --vm " + grantVM + ":read, --vm " + grantVM + ":write or --vm " + grantVM + ":admin."},
		{[]string{"add", groupPlatform, "--vm", grantVM + ":owner"}, 2, "a level is read, write or admin."},
		{[]string{"add", groupPlatform, "--vm", "builder:read"}, 2, "expected a VM ID, cvm- followed by 32 lowercase hexadecimal characters."},
		{[]string{"add", groupPlatform, "--firewall-rule", "allow-all"}, 2, "expected a rule ID, efr- followed by 32 lowercase hexadecimal characters."},
		{[]string{"add", groupPlatform, "--repo", ":write"}, 2, "a level is read, write or admin."},
		{[]string{"add", groupPlatform, "--all-vms", "owner"}, 2, "'owner' is not one of read, write, admin"},
		{[]string{"add", groupPlatform, "--all-firewall-rules=false"}, 2, "Pass at least one of"},
		{[]string{"add", groupPlatform, "--vm", grantVM + ":read", "--vm", grantVM + ":write"}, 2, "VM " + grantVM + " is named at both read and write; pass it once at the level it needs."},
		{[]string{"add", groupPlatform, "--vm", grantVM + ":read", "--json", "nope"}, 1, "nope"},
		{[]string{"remove", groupPlatform, "--vm", grantVM + ":read"}, 2, "only an added grant takes a level."},
		{[]string{"remove", groupPlatform, "--installation", " "}, 2, "expected a name or an ID."},
		{[]string{"remove", groupPlatform}, 2, "Pass at least one of"},
		{[]string{"remove", " / ", "--all-vms"}, 2, "Invalid value for 'GROUP': expected a group ID (grp-...), a path, or a name or other end of a path only one group has."},
		{[]string{"list"}, 2, "Pass GROUP, or one object option"},
		{[]string{"list", groupPlatform, "--vm", grantVM}, 2, "Pass GROUP or one object option, not several"},
		{[]string{"list", "--vm", grantVM, "--repo", "tools"}, 2, "Pass GROUP or one object option, not several"},
		{[]string{"list", "--vm", "builder"}, 2, "expected a VM ID"},
		{[]string{"list", groupPlatform, "--limit", "0"}, 2, "--limit must be at least 1."},
	} {
		t.Run(strings.Join(tt.args, " "), func(t *testing.T) {
			h := newManageHarness(t, managePersonal, grantFixture{}.api(t))
			if code := h.run(t, append([]string{"group", "grant"}, tt.args...)...); code != tt.code || len(h.requests) != 0 {
				t.Fatal(code, h.operations(), h.stderr)
			}
			if !strings.Contains(h.stderr.String(), tt.want) {
				t.Fatalf("missing %q in\n%s", tt.want, h.stderr)
			}
		})
	}
}

// A repository on a code host cannot take a group grant, and a name several
// installations share needs the ID. Neither reaches the writer.
func TestGroupGrantResolvesNamesBeforeTheWrite(t *testing.T) {
	for _, tt := range []struct {
		args []string
		want []string
	}{
		{[]string{"add", "Acme/Platform", "--repo", "acme/web"}, []string{"'acme/web' names acme/web, which a code host holds. A group grant takes only repositories hosted by Avrea"}},
		{[]string{"add", "Acme/Platform", "--repo", "missing"}, []string{"no repository hosted by Avrea is named 'missing', or it is hidden from you.", "avr repo list --org " + inspectionOrg}},
		{[]string{"remove", "Acme/Platform", "--repo", "rep-old", "--yes"}, []string{"A repository ID is rep- followed by 32 lowercase hexadecimal characters.", "To remove a grant on one that is gone, pass its ID (rep-...)"}},
		{[]string{"add", "Acme/Platform", "--installation", "twin"}, []string{"'twin' names 2 installations:", grantInstallLab + "  (gitlab, twin)", grantInstallTwin + "  (github, Twin)", "Pass the installation ID."}},
		{[]string{"add", "Acme/Platform", "--installation", "nobody"}, []string{"no installation is named 'nobody', or it is hidden from you.", "Run `avr org install list` to see installations, and pass the ID of one in organization " + inspectionOrg + "."}},
		{[]string{"add", "Acme/Platform", "--repo", "tools", "--repo", grantRepoTools + ":write"}, []string{"repository " + grantRepoTools + " is named at both read and write"}},
		{[]string{"list", "--repo", "acme/web"}, []string{"which a code host holds"}},
	} {
		t.Run(strings.Join(tt.args, " "), func(t *testing.T) {
			h := newManageHarness(t, managePersonal, grantFixture{}.api(t))
			if code := h.run(t, append([]string{"group", "grant"}, tt.args...)...); code != 2 || len(writes(h)) != 0 || len(requestsTo(h, "GET", grantsPath)) != 0 {
				t.Fatal(code, h.operations(), h.stderr)
			}
			for _, want := range tt.want {
				if !strings.Contains(h.stderr.String(), want) {
					t.Fatalf("missing %q in\n%s", want, h.stderr)
				}
			}
		})
	}
	// Two names of one object are one grant.
	h := newManageHarness(t, managePersonal, grantFixture{}.api(t))
	if code := h.run(t, "group", "grant", "add", "Acme/Platform", "--repo", "tools", "--repo", grantRepoTools, "--repo", inspectionOrg+"/TOOLS", "--yes"); code != 0 {
		t.Fatal(code, h.stderr)
	}
	if posts := requestsTo(h, "POST", grantsBulk); len(posts) != 1 || len(posts[0].body["add"].([]any)) != 1 {
		t.Fatal(posts)
	}
}

func TestGroupGrantListByGroup(t *testing.T) {
	held := []map[string]any{
		storedGrant(1, groupPlatform, "customer_vm", grantVM, "write"),
		storedGrant(2, groupPlatform, "repository", nil, "read"),
		storedGrant(3, groupPlatform, "installation", grantInstall, "read"),
		storedGrant(4, groupData, "customer_vm", grantVM, "admin"),
	}
	h := newManageHarness(t, managePersonal, grantFixture{held: held}.api(t))
	if code := h.run(t, "group", "grant", "list", "Acme/Platform", "--json", "grant_id,group_path,resource_id,access_level"); code != 0 {
		t.Fatal(code, h.stderr)
	}
	rows := grantRows(t, h)
	if len(rows) != 3 || rows[0]["group_path"] != "Acme/Platform" || rows[1]["resource_id"] != nil || rows[2]["resource_id"] != grantInstall {
		t.Fatal(rows)
	}
	reads := requestsTo(h, "GET", grantsPath)
	if len(reads) != 2 || reads[0].query.Get("group_id") != "eq."+groupPlatform || reads[0].query.Get("limit") != "100" || reads[1].query.Get("limit") != "98" || h.stderr.Len() != 0 {
		t.Fatal(reads, h.stderr)
	}

	h = newManageHarness(t, managePersonal, grantFixture{held: held}.api(t))
	if code := h.run(t, "group", "grant", "list", groupPlatform, "--limit", "2"); code != 0 {
		t.Fatal(code, h.stderr)
	}
	if lines := strings.Split(strings.TrimSpace(h.out.String()), "\n"); len(lines) != 3 || !strings.Contains(h.stderr.String(), "Showing the first 2 grants. Raise --limit to see more.") {
		t.Fatal(h.out, h.stderr)
	}

	h = newManageHarness(t, managePersonal, grantFixture{held: held}.api(t))
	h.d.IsTerminal = func() bool { return true }
	if code := h.run(t, "group", "grant", "list", "Acme/Platform"); code != 0 {
		t.Fatal(code, h.stderr)
	}
	for _, want := range []string{"Acme/Platform (" + groupPlatform + ")", "every repository hosted by Avrea", "installation", grantInstall, "write"} {
		if !strings.Contains(h.out.String(), want) {
			t.Fatalf("missing %q in\n%s", want, h.out)
		}
	}

	// A group the caller cannot see answers like one that does not exist.
	h = newManageHarness(t, managePersonal, grantFixture{handle: func(r manageRequest) (manageReply, bool) {
		return manageReply{404, nil, `{"detail":"Not Found"}`}, r.path == grantsPath
	}}.api(t))
	if code := h.run(t, "group", "grant", "list", groupDeleted); code != 1 || !strings.Contains(h.stderr.String(), groupHiddenHint) {
		t.Fatal(code, h.stderr)
	}
}

// The grants on an object are its own and the type-wide ones, of several
// groups and of tokens, which the listing names.
func TestGroupGrantListByObject(t *testing.T) {
	token := storedGrant(5, "", "customer_vm", grantVM, "read")
	token["principal_type"], token["group_id"], token["api_key_id"] = "api_key", nil, manageTokenID
	held := []map[string]any{
		storedGrant(1, groupPlatform, "customer_vm", grantVM, "write"),
		storedGrant(2, groupData, "customer_vm", nil, "read"),
		storedGrant(3, groupData, "customer_vm", grantVMOther, "admin"),
		storedGrant(4, groupData, "repository", grantRepoTools, "admin"),
		token,
	}
	h := newManageHarness(t, managePersonal, grantFixture{held: held}.api(t))
	h.d.IsTerminal = func() bool { return true }
	if code := h.run(t, "group", "grant", "list", "--vm", grantVM); code != 0 {
		t.Fatal(code, h.stderr)
	}
	reads := requestsTo(h, "GET", grantsPath)
	if len(reads) != 2 || reads[0].query.Get("resource_type") != "eq.customer_vm" || reads[0].query.Get("resource_id") != "eq."+grantVM || reads[0].query.Has("group_id") {
		t.Fatal(reads)
	}
	for _, want := range []string{"Acme/Platform (" + groupPlatform + ")", "Acme/Data (" + groupData + ")", "every VM", "token " + manageTokenID} {
		if !strings.Contains(h.out.String(), want) {
			t.Fatalf("missing %q in\n%s", want, h.out)
		}
	}
	if strings.Contains(h.out.String(), grantVMOther) {
		t.Fatal(h.out)
	}

	h = newManageHarness(t, managePersonal, grantFixture{held: held}.api(t))
	if code := h.run(t, "group", "grant", "list", "--repo", "tools", "--json", "group_id,group_path,access_level"); code != 0 {
		t.Fatal(code, h.stderr)
	}
	if rows := grantRows(t, h); len(rows) != 1 || rows[0]["group_path"] != "Acme/Data" || rows[0]["access_level"] != "admin" {
		t.Fatal(rows)
	}

	h = newManageHarness(t, managePersonal, grantFixture{handle: func(r manageRequest) (manageReply, bool) {
		return manageReply{404, nil, `{"detail":"Not Found"}`}, r.path == grantsPath
	}}.api(t))
	if code := h.run(t, "group", "grant", "list", "--vm", grantVM); code != 1 || !strings.Contains(h.stderr.String(), "The object may not exist, or no grant you can see applies to it. Grants may also be unavailable") {
		t.Fatal(code, h.stderr)
	}
}

// The API decides whether a token may manage grants: avr warns before the
// first request and reports the API's answer.
func TestGroupGrantWarnsBeforeSendingAToken(t *testing.T) {
	for _, token := range []string{"avs_fixture_scoped", "avt_fixture_service"} {
		var h *manageHarness
		warned := false
		h = newManageHarness(t, token, func(r manageRequest) manageReply {
			warned = strings.Contains(h.stderr.String(), "Warning: group grants are managed with a signed-in account; the API may refuse this ")
			return manageReply{403, nil, `{"detail":"This route is not open to tokens"}`}
		})
		if code := h.run(t, "group", "grant", "list", groupPlatform); code != 1 || len(h.requests) != 1 || !warned {
			t.Fatal(token, code, h.operations(), h.stderr)
		}
		if !strings.Contains(h.stderr.String(), "This route is not open to tokens") {
			t.Fatal(h.stderr)
		}
	}
}

// A piped result keeps the API's reason, and a result for another group
// answers for no grant of this request.
func TestGroupGrantPipedResultsKeepTheReason(t *testing.T) {
	h := newManageHarness(t, managePersonal, grantFixture{answers: map[string]string{grantVM: "access_not_held"}, handle: func(r manageRequest) (manageReply, bool) {
		if r.method != "POST" || r.path != grantsBulk || len(r.body["add"].([]any)) != 1 || r.body["add"].([]any)[0].(map[string]any)["resource_id"] != grantVMOther {
			return manageReply{}, false
		}
		result := map[string]any{"group_id": groupData, "resource_type": "customer_vm", "resource_id": grantVMOther, "access_level": "read", "action": "add", "status": "ok", "detail": nil, "previous_level": nil}
		return manageReply{200, nil, manageJSON(t, map[string]any{"results": []any{result}})}, true
	}}.api(t))
	if code := h.run(t, "group", "grant", "add", groupPlatform, "--vm", grantVM+":read", "--yes"); code != 1 || !strings.Contains(h.out.String(), "refused: access_not_held") {
		t.Fatal(code, h.out, h.stderr)
	}
	h.out.Reset()
	if code := h.run(t, "group", "grant", "add", groupPlatform, "--vm", grantVMOther+":read", "--yes"); code != 1 || !strings.Contains(h.out.String(), "unknown: the API returned no result for this grant") {
		t.Fatal(code, h.out, h.stderr)
	}
}

// Group paths cost a listing of every group, so the grants on an object read
// them only where a path is shown.
func TestGroupGrantListByObjectReadsGroupsOnlyForPaths(t *testing.T) {
	held := []map[string]any{storedGrant(1, groupPlatform, "customer_vm", grantVM, "write")}
	for _, tt := range []struct {
		args     []string
		terminal bool
		listed   bool
	}{
		{nil, false, false},
		{nil, true, true},
		{[]string{"--json", "group_id,access_level"}, true, false},
		{[]string{"--json", "group_path"}, false, true},
		{[]string{"--json", "*"}, false, true},
	} {
		h := newManageHarness(t, managePersonal, grantFixture{held: held}.api(t))
		h.d.IsTerminal = func() bool { return tt.terminal }
		if code := h.run(t, append([]string{"group", "grant", "list", "--vm", grantVM}, tt.args...)...); code != 0 || (groupLookups(h) > 0) != tt.listed {
			t.Fatal(tt, code, h.operations(), h.stderr)
		}
	}
}

// A receipt that does not confirm the request is not a success: one at
// another level, for another action or with a status avr does not know, or
// one for a grant the command did not ask for. Each names the check by
// group ID.
func TestGroupGrantDistrustsReceiptsThatDoNotMatch(t *testing.T) {
	for _, tt := range []struct {
		name    string
		results func(asked map[string]any) []any
		outcome string
		want    string
	}{
		{"another level", func(asked map[string]any) []any { asked["access_level"] = "admin"; return []any{asked} }, "unknown", "the API answered for another level: admin"},
		{"another action", func(asked map[string]any) []any { asked["action"] = "remove"; return []any{asked} }, "unknown", "the API returned a result for another action"},
		{"an unknown status", func(asked map[string]any) []any { asked["status"] = "pending"; return []any{asked} }, "unknown", "the API returned a status this version of avr does not know: pending"},
		{"an extra grant", func(asked map[string]any) []any {
			return []any{asked, map[string]any{"group_id": groupPlatform, "resource_type": "customer_vm", "resource_id": nil, "access_level": "admin", "action": "add", "status": "ok", "detail": nil, "previous_level": nil}}
		}, "granted", "The API answered for 1 grant(s) this command did not request."},
	} {
		t.Run(tt.name, func(t *testing.T) {
			h := newManageHarness(t, managePersonal, grantFixture{handle: func(r manageRequest) (manageReply, bool) {
				if r.method != "POST" || r.path != grantsBulk {
					return manageReply{}, false
				}
				asked := r.body["add"].([]any)[0].(map[string]any)
				asked["action"], asked["status"], asked["detail"], asked["previous_level"] = "add", "ok", nil, nil
				return manageReply{200, nil, manageJSON(t, map[string]any{"results": tt.results(asked)})}, true
			}}.api(t))
			if code := h.run(t, "group", "grant", "add", groupPlatform, "--vm", grantVM+":read", "--yes", "--json", "outcome,detail"); code != 1 || !strings.Contains(h.stderr.String(), "Hint: "+grantCheck) {
				t.Fatal(code, h.out, h.stderr)
			}
			rows := grantRows(t, h)
			if len(rows) != 1 || rows[0]["outcome"] != tt.outcome || !strings.Contains(fieldText(rows[0], "detail")+h.stderr.String(), tt.want) {
				t.Fatal(rows, h.stderr)
			}
		})
	}
}

// An answer the listing cannot read stops an add before the write: an empty
// reading would let it lower a grant without asking.
func TestGroupGrantAddStopsWhenTheGrantsCannotBeRead(t *testing.T) {
	levelless := storedGrant(1, groupPlatform, "customer_vm", grantVM, "write")
	delete(levelless, "access_level")
	for _, body := range []string{`{}`, `{"data":null}`, manageJSON(t, map[string]any{"data": []any{levelless}, "pagination": map[string]any{"next_cursor": nil}})} {
		h := newManageHarness(t, managePersonal, grantFixture{handle: func(r manageRequest) (manageReply, bool) {
			return manageReply{200, nil, body}, r.method == "GET" && r.path == grantsPath
		}}.api(t))
		if code := h.run(t, "group", "grant", "add", groupPlatform, "--vm", grantVM+":read"); code != 1 || len(writes(h)) != 0 || !strings.Contains(h.stderr.String(), "unexpected API response") {
			t.Fatal(body, code, h.operations(), h.stderr)
		}
	}
}

// One repository name is searched for; token grants alone need no group paths.
func TestGroupGrantKeepsLookupsSmall(t *testing.T) {
	h := newManageHarness(t, managePersonal, grantFixture{}.api(t))
	if code := h.run(t, "group", "grant", "add", groupPlatform, "--repo", "Deploy", "--repo", "deploy", "--yes"); code != 0 {
		t.Fatal(code, h.stderr)
	}
	if lookups := requestsTo(h, "GET", grantReposPath); len(lookups) != 1 || lookups[0].query.Get("q") != "deploy" || lookups[0].query.Get("platform") != "avrea" {
		t.Fatal(h.operations())
	}
	token := storedGrant(1, "", "customer_vm", grantVM, "read")
	token["principal_type"], token["group_id"], token["api_key_id"] = "api_key", nil, manageTokenID
	h = newManageHarness(t, managePersonal, grantFixture{held: []map[string]any{token}}.api(t))
	h.d.IsTerminal = func() bool { return true }
	if code := h.run(t, "group", "grant", "list", "--vm", grantVM); code != 0 || groupLookups(h) != 0 || !strings.Contains(h.out.String(), "token "+manageTokenID) {
		t.Fatal(code, h.operations(), h.out, h.stderr)
	}
}

// A level after an option that takes none is explained, not only rejected.
func TestGroupGrantExplainsAStrayLevel(t *testing.T) {
	for action, args := range map[string][]string{"remove": {"--all-vms", "read"}, "add": {"--all-firewall-rules", "read"}} {
		h := newManageHarness(t, managePersonal, grantFixture{}.api(t))
		if code := h.run(t, append([]string{"group", "grant", action, groupPlatform}, args...)...); code != 2 || len(h.requests) != 0 || !strings.Contains(h.stderr.String(), "Got unexpected extra argument (read)\n  Hint: ") || !strings.Contains(h.stderr.String(), "takes no level") {
			t.Fatal(action, code, h.operations(), h.stderr)
		}
	}
}

func TestGroupGrantRejectsIncompletePagesAndEdges(t *testing.T) {
	for _, fault := range []string{"no pagination", "missing cursor", "empty cursor", "missing object", "empty object", "wrong group", "wrong principal"} {
		t.Run(fault, func(t *testing.T) {
			grant := storedGrant(1, groupPlatform, "customer_vm", grantVM, "admin")
			page := map[string]any{"data": []any{grant}, "pagination": map[string]any{"next_cursor": nil}}
			switch fault {
			case "no pagination":
				delete(page, "pagination")
			case "missing cursor":
				page["pagination"] = map[string]any{}
			case "empty cursor":
				page["pagination"] = map[string]any{"next_cursor": ""}
			case "missing object":
				delete(grant, "resource_id")
			case "empty object":
				grant["resource_id"] = ""
			case "wrong group":
				grant["group_id"] = groupData
			case "wrong principal":
				grant["principal_type"] = "api_key"
			}
			h := newManageHarness(t, managePersonal, grantFixture{handle: func(r manageRequest) (manageReply, bool) {
				return manageReply{200, nil, manageJSON(t, page)}, r.method == "GET" && r.path == grantsPath
			}}.api(t))
			if code := h.run(t, "group", "grant", "add", groupPlatform, "--vm", grantVM+":read"); code != 1 || len(writes(h)) != 0 || !strings.Contains(h.stderr.String(), "unexpected API response") {
				t.Fatal(code, h.operations(), h.stderr)
			}
		})
	}
}

func TestGroupGrantWildcardReceiptNeedsExplicitNulls(t *testing.T) {
	for _, missing := range []string{"access_level", "resource_id", "previous_level"} {
		t.Run(missing, func(t *testing.T) {
			h := newManageHarness(t, managePersonal, grantFixture{handle: func(r manageRequest) (manageReply, bool) {
				if r.path != grantsBulk {
					return manageReply{}, false
				}
				result := map[string]any{"group_id": groupPlatform, "resource_type": "customer_vm", "resource_id": nil, "access_level": nil, "previous_level": "read", "action": "remove", "status": "ok", "detail": nil}
				delete(result, missing)
				return manageReply{200, nil, manageJSON(t, map[string]any{"results": []any{result}})}, true
			}}.api(t))
			if code := h.run(t, "group", "grant", "remove", groupPlatform, "--all-vms", "--yes", "--json", "outcome"); code != 1 || grantRows(t, h)[0]["outcome"] != "unknown" {
				t.Fatal(code, h.out, h.stderr)
			}
		})
	}
}

func TestGroupGrantReportsExtraAlongsideRefusal(t *testing.T) {
	h := newManageHarness(t, managePersonal, grantFixture{handle: func(r manageRequest) (manageReply, bool) {
		if r.path != grantsBulk {
			return manageReply{}, false
		}
		item := r.body["add"].([]any)[0].(map[string]any)
		item["action"], item["status"], item["detail"], item["previous_level"] = "add", "error", "access_not_held", nil
		extra := map[string]any{"group_id": groupData, "resource_type": "customer_vm", "resource_id": grantVM, "action": "add", "status": "ok", "access_level": "admin", "previous_level": nil, "detail": nil}
		return manageReply{200, nil, manageJSON(t, map[string]any{"results": []any{item, extra}})}, true
	}}.api(t))
	if code := h.run(t, "group", "grant", "add", groupPlatform, "--vm", grantVM+":read", "--yes"); code != 1 || !strings.Contains(h.stderr.String(), "1 refused") || !strings.Contains(h.stderr.String(), "did not request") || !strings.Contains(h.stderr.String(), grantCheck) {
		t.Fatal(code, h.out, h.stderr)
	}
}

// No group grant applies to a repository a code host holds, but a token's
// can: listing by its name says so and gives the ID that lists them.
func TestGroupGrantListPointsACodeHostRepositoryToItsID(t *testing.T) {
	token := storedGrant(1, "", "repository", grantRepoHosted, "read")
	token["principal_type"], token["group_id"], token["api_key_id"] = "api_key", nil, manageTokenID
	fixture := grantFixture{held: []map[string]any{token}}
	h := newManageHarness(t, managePersonal, fixture.api(t))
	if code := h.run(t, "group", "grant", "list", "--repo", "acme/web"); code != 2 || len(requestsTo(h, "GET", grantsPath)) != 0 {
		t.Fatal(code, h.operations(), h.stderr)
	}
	if want := "'acme/web' names acme/web, which a code host holds, so no group grant applies to it.\n  Hint: To list the grants on it, such as a token's, pass its ID: --repo " + grantRepoHosted; !strings.Contains(h.stderr.String(), want) {
		t.Fatalf("missing %q in\n%s", want, h.stderr)
	}

	h = newManageHarness(t, managePersonal, fixture.api(t))
	if code := h.run(t, "group", "grant", "list", "--repo", grantRepoHosted, "--json", "api_key_id,resource_id"); code != 0 {
		t.Fatal(code, h.stderr)
	}
	if rows := grantRows(t, h); len(rows) != 1 || rows[0]["api_key_id"] != manageTokenID || rows[0]["resource_id"] != grantRepoHosted {
		t.Fatal(rows)
	}
}

// A name no hosted repository has is looked up once more on every platform,
// to explain the miss, and that lookup reads one page however many
// repositories contain the name.
func TestGroupGrantExplainsAMissFromOnePage(t *testing.T) {
	h := newManageHarness(t, managePersonal, grantFixture{}.api(t))
	if code := h.run(t, "group", "grant", "add", groupPlatform, "--repo", "web", "--yes"); code != 2 || len(writes(h)) != 0 {
		t.Fatal(code, h.operations(), h.stderr)
	}
	lookups := requestsTo(h, "GET", grantReposPath)
	if len(lookups) != 2 || lookups[0].query.Get("platform") != "avrea" || lookups[1].query.Has("platform") || lookups[1].query.Get("q") != "web" {
		t.Fatal(h.operations())
	}
	if !strings.Contains(h.stderr.String(), "no repository hosted by Avrea is named 'web'") {
		t.Fatal(h.stderr)
	}
}

// An installation listing without its rows or its final cursor is not
// read as a complete list: it would turn into a false "no installation".
func TestGroupGrantRefusesAnIncompleteInstallationListing(t *testing.T) {
	installation := `{"installation_id":"` + grantInstallTwin + `","platform":"github","target_name":"Twin"}`
	for _, body := range []string{`{}`, `{"data":null,"pagination":{"next_cursor":null}}`, `{"data":[` + installation + `]}`, `{"data":[` + installation + `],"pagination":{}}`} {
		h := newManageHarness(t, managePersonal, grantFixture{handle: func(r manageRequest) (manageReply, bool) {
			return manageReply{200, nil, body}, r.method == "GET" && r.path == grantInstallsPath
		}}.api(t))
		if code := h.run(t, "group", "grant", "add", groupPlatform, "--installation", "acme", "--yes"); code != 1 || len(writes(h)) != 0 || !strings.Contains(h.stderr.String(), "unexpected API response") {
			t.Fatal(body, code, h.operations(), h.stderr)
		}
	}
}

// A type-wide level reads like a level after a colon, in any case.
func TestGroupGrantTypeWideLevelIgnoresCase(t *testing.T) {
	h := newManageHarness(t, managePersonal, grantFixture{}.api(t))
	if code := h.run(t, "group", "grant", "add", groupPlatform, "--vm", grantVM+":WRITE", "--all-vms", "WRITE", "--yes"); code != 0 {
		t.Fatal(code, h.stderr)
	}
	want := map[string]any{"add": []any{
		map[string]any{"group_id": groupPlatform, "resource_type": "customer_vm", "resource_id": grantVM, "access_level": "write"},
		map[string]any{"group_id": groupPlatform, "resource_type": "customer_vm", "resource_id": nil, "access_level": "write"},
	}}
	if posts := requestsTo(h, "POST", grantsBulk); len(posts) != 1 || fmt.Sprint(posts[0].body) != fmt.Sprint(want) {
		t.Fatal(h.operations())
	}
}

func TestGroupGrantStrayObjectLevel(t *testing.T) {
	h := newManageHarness(t, managePersonal, grantFixture{}.api(t))
	code := h.run(t, "group", "grant", "add", groupPlatform, "--repo", "tools", "write")
	if code != 2 || len(h.requests) != 0 || !strings.Contains(h.stderr.String(), "after a colon") {
		t.Fatal(code, h.operations(), h.stderr)
	}
}

// Completion offers the levels the API takes for a type, in any case, as the
// parser reads them.
func TestGroupGrantAddCompletesTheLevelsATypeTakes(t *testing.T) {
	for _, tt := range []struct {
		option, typed string
		want          []string
	}{
		{"--all-installations", "", []string{"read"}},
		{"--all-repos", "", []string{"read", "write", "admin"}},
		{"--all-vms", "W", []string{"write"}},
	} {
		got, err := completeCommand(NewRoot(Dependencies{}), []string{"group", "grant", "add", groupPlatform, tt.option}, tt.typed)
		if err != nil {
			t.Fatal(err)
		}
		values := []string{}
		for _, item := range got {
			values = append(values, item.value)
		}
		if !slices.Equal(values, tt.want) {
			t.Fatal(tt.option, tt.typed, values)
		}
	}
}

// Off a terminal a change names the group by ID and by the path it resolved.
func TestGroupGrantChangePipedNamesTheGroupPath(t *testing.T) {
	for _, verb := range []string{"add", "remove"} {
		value := grantVM
		if verb == "add" {
			value += ":write"
		}
		h := newManageHarness(t, managePersonal, grantFixture{}.api(t))
		if code := h.run(t, "group", "grant", verb, "Acme/Platform", "--vm", value, "--yes"); code != 0 {
			t.Fatal(verb, code, h.stderr)
		}
		lines := strings.Split(strings.TrimSpace(h.out.String()), "\n")
		if len(lines) != 2 || lines[0] != "group_id\tgroup_path\tresource_type\tresource_id\taccess_level\tresult" || !strings.HasPrefix(lines[1], groupPlatform+"\tAcme/Platform\tcustomer_vm\t"+grantVM+"\t") {
			t.Fatal(verb, h.out)
		}
	}
}
