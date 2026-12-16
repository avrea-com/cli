package commands

import (
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"
)

const adminsBulk = platformRoute + "/admins/bulk"

// groupAdminCheck is the advice after an administrator change with an unknown
// outcome: it names the group by ID.
const groupAdminCheck = "Check it with `avr group admin list " + groupPlatform + " --org " + inspectionOrg + "` before retrying. The list cannot show the change for someone who also administers a group above, listed under that group either way, or for a deactivated or suspended person, who is not listed; repeating the change is safe."

// adminReply answers an administrator change with a result per member: ok
// unless results names a status and detail, or "omit" to leave the member out.
func adminReply(t *testing.T, r manageRequest, results map[string][2]any) manageReply {
	t.Helper()
	rows := []map[string]any{}
	for action, ids := range r.body {
		for _, id := range ids.([]any) {
			result, ok := results[id.(string)]
			if !ok {
				result = [2]any{"ok", nil}
			}
			if result[0] == "omit" {
				continue
			}
			rows = append(rows, map[string]any{"user_id": id, "action": action, "status": result[0], "detail": result[1]})
		}
	}
	return manageReply{200, nil, manageJSON(t, map[string]any{"results": rows})}
}

func groupAdminAPI(t *testing.T, results map[string][2]any) func(manageRequest) manageReply {
	return governanceAPI(t, func(r manageRequest) (manageReply, bool) {
		if r.method == "POST" && r.path == adminsBulk {
			return adminReply(t, r, results), true
		}
		return manageReply{}, false
	})
}

// Adding and removing administrators send one change to the administrators
// route and ask first, unlike adding members.
func TestGroupAdminChangesAskThenSendOneChange(t *testing.T) {
	for _, action := range []string{"add", "remove"} {
		for _, tt := range []struct {
			input string
			args  []string
			sent  bool
		}{
			{"", nil, false},
			{"n\n", nil, false},
			{"y\n", nil, true},
			{"", []string{"--yes"}, true},
		} {
			h := newManageHarness(t, managePersonal, groupAdminAPI(t, nil))
			h.d.In = strings.NewReader(tt.input)
			code := h.run(t, append([]string{"group", "admin", action, "Acme/Platform", "@me", "ada@example.test", memberAda}, tt.args...)...)
			bulk := requestsTo(h, "POST", adminsBulk)
			if len(bulk) != map[bool]int{true: 1, false: 0}[tt.sent] || (code == 0) != tt.sent || len(requestsTo(h, "POST", membersBulk)) != 0 {
				t.Fatal(action, tt, code, h.operations(), h.stderr)
			}
			if tt.sent && fmt.Sprint(bulk[0].body) != fmt.Sprint(map[string]any{action: []any{memberMe, memberAda}}) {
				t.Fatal(action, bulk[0].body)
			}
			preposition := map[string]string{"add": "Add 2 administrator(s) to", "remove": "Remove 2 administrator(s) from"}[action]
			if len(tt.args) == 0 && !strings.Contains(h.out.String(), preposition+" group Acme/Platform ("+groupPlatform+"):\n  "+memberMe+"\n  Ada ("+memberAda+")") {
				t.Fatal(action, h.out)
			}
		}
	}
}

// A batch read from standard input needs --yes before anything is read or
// sent, in both directions.
func TestGroupAdminStandardInputNeedsYes(t *testing.T) {
	for _, action := range []string{"add", "remove"} {
		h := newManageHarness(t, managePersonal, groupAdminAPI(t, nil))
		h.d.In = unreadInput{t}
		if code := h.run(t, "group", "admin", action, "Acme/Platform", "--file", "-"); code != 2 || len(h.requests) != 0 {
			t.Fatal(action, code, h.operations(), h.stderr)
		}
		gerund := map[string]string{"add": "Adding", "remove": "Removing"}[action]
		if !strings.Contains(h.stderr.String(), "Error: "+gerund+" administrators read from standard input needs --yes") {
			t.Fatal(action, h.stderr)
		}
		h = newManageHarness(t, managePersonal, groupAdminAPI(t, nil))
		h.d.In = strings.NewReader(memberAda + "\n" + memberBob + "\n")
		if code := h.run(t, "group", "admin", action, "Acme/Platform", "--file", "-", "--yes"); code != 0 {
			t.Fatal(action, code, h.stderr)
		}
		if bulk := requestsTo(h, "POST", adminsBulk); len(bulk) != 1 || fmt.Sprint(bulk[0].body) != fmt.Sprint(map[string]any{action: []any{memberAda, memberBob}}) {
			t.Fatal(action, h.operations())
		}
	}
}

// Each result says what happened. A removal that finds no direct
// administrator succeeds but says so, and notes authority inherited from a
// group above.
func TestGroupAdminResultsSayWhatHappened(t *testing.T) {
	for _, tt := range []struct {
		action  string
		results map[string][2]any
		want    []string
		code    int
		summary string
		members []string // Ada and Bob when empty
	}{
		{"add", map[string][2]any{memberAda: {"noop", "already_admin"}}, []string{memberAda + "\t" + memberAda + "\talready an administrator", memberBob + "\t" + memberBob + "\tadded"}, 0, "", nil},
		{"remove", map[string][2]any{memberAda: {"noop", "not_direct_admin"}, memberBob: {"noop", "inherited_admin"}}, []string{memberAda + "\t" + memberAda + "\tnot a direct administrator\n", memberBob + "\t" + memberBob + "\tnot a direct administrator; still an administrator through an ancestor group"}, 0, "", nil},
		{"remove", map[string][2]any{memberAda: {"ok", "inherited_admin"}}, []string{memberAda + "\t" + memberAda + "\tremoved; still an administrator through an ancestor group", memberBob + "\t" + memberBob + "\tremoved\n"}, 0, "", nil},
		{"add", map[string][2]any{memberBob: {"error", "not_active_org_member"}}, []string{memberBob + "\t" + memberBob + "\trefused: not an active member of the organization, or their account is suspended\n"}, 1, "Error: Not every administrator was changed: 1 changed, 1 refused.", nil},
		{"add", map[string][2]any{memberBob: {"error", "root_admin_protected"}}, []string{memberBob + "\t" + memberBob + "\trefused: an organization administrator, whom only an organization administrator can change\n"}, 1, "Error: Not every administrator was changed: 1 changed, 1 refused.", nil},
		// The API checks the caller's authority before the batch, so this
		// refusal comes only after the caller removes themselves in it.
		{"remove", map[string][2]any{memberBob: {"error", "outside_actor_subtree"}}, []string{memberMe + "\t" + memberMe + "\tremoved\n", memberBob + "\t" + memberBob + "\trefused: you do not administer this group\n"}, 1, "Error: Not every administrator was changed: 1 changed, 1 refused.", []string{memberMe, memberBob}},
		{"remove", map[string][2]any{memberBob: {"omit", nil}}, []string{"unknown: the API returned no result for this administrator"}, 1, "Error: Not every administrator was changed: 1 changed, 1 with an unknown outcome.\n  Hint: " + groupAdminCheck, nil},
	} {
		members := tt.members
		if members == nil {
			members = []string{memberAda, memberBob}
		}
		h := newManageHarness(t, managePersonal, groupAdminAPI(t, tt.results))
		if code := h.run(t, append([]string{"group", "admin", tt.action, "Acme/Platform", "--yes"}, members...)...); code != tt.code {
			t.Fatal(tt.action, tt.results, code, h.stderr)
		}
		if sent := requestsTo(h, "POST", adminsBulk); len(sent) != 1 || !reflect.DeepEqual(sent[0].body, map[string]any{tt.action: []any{members[0], members[1]}}) {
			t.Fatal(tt.action, h.operations(), sent)
		}
		for _, want := range tt.want {
			if !strings.Contains(h.out.String(), want) {
				t.Errorf("%s %v: missing %q in %s", tt.action, tt.results, want, h.out)
			}
		}
		if !strings.Contains(h.stderr.String(), tt.summary) || (tt.summary == "") != !strings.Contains(h.stderr.String(), "Error:") {
			t.Errorf("%s %v: %s", tt.action, tt.results, h.stderr)
		}
	}
}

// The terminal shows the resolved group above a grid; a pipe keeps the table
// on standard output and names the group on standard error. JSON holds the
// group's path, or null when the group was given by ID, which reads no group
// listing.
func TestGroupAdminChangeOutput(t *testing.T) {
	h := newManageHarness(t, managePersonal, groupAdminAPI(t, nil))
	h.d.IsTerminal = func() bool { return true }
	if code := h.run(t, "group", "admin", "add", "platform", memberAda, "--yes"); code != 0 || !strings.HasPrefix(h.out.String(), "Group Acme/Platform ("+groupPlatform+")\n") || !strings.Contains(h.out.String(), "Result") {
		t.Fatal(code, h.out, h.stderr)
	}
	h = newManageHarness(t, managePersonal, groupAdminAPI(t, nil))
	if code := h.run(t, "group", "admin", "add", "platform", memberAda, "--yes"); code != 0 || h.out.String() != "member\tuser_id\tresult\n"+memberAda+"\t"+memberAda+"\tadded\n" || !strings.Contains(h.stderr.String(), "Group Acme/Platform ("+groupPlatform+")") {
		t.Fatal(code, h.out, h.stderr)
	}
	for _, tt := range []struct {
		group, fields string
		want          map[string]any
	}{
		{"platform", "*", map[string]any{"group_id": groupPlatform, "group_path": "Acme/Platform", "member": memberAda, "user_id": memberAda, "action": "add", "status": "ok", "detail": nil}},
		{groupPlatform, "*", map[string]any{"group_id": groupPlatform, "group_path": nil, "member": memberAda, "user_id": memberAda, "action": "add", "status": "ok", "detail": nil}},
		{"platform", "user_id,status", map[string]any{"user_id": memberAda, "status": "ok"}},
	} {
		h = newManageHarness(t, managePersonal, groupAdminAPI(t, nil))
		if code := h.run(t, "group", "admin", "add", tt.group, memberAda, "--yes", "--json", tt.fields); code != 0 {
			t.Fatal(tt.group, code, h.stderr)
		}
		var rows []map[string]any
		if err := json.Unmarshal(h.out.Bytes(), &rows); err != nil || len(rows) != 1 || fmt.Sprint(rows[0]) != fmt.Sprint(tt.want) {
			t.Fatal(tt.group, err, h.out)
		}
		if lookups := groupLookups(h); (tt.group == groupPlatform) != (lookups == 0) {
			t.Fatal(tt.group, h.operations())
		}
	}
}

// Administrator batches leave the item limit to the API: a larger batch is
// sent whole, and the API's refusal says nothing changed.
func TestGroupAdminBatchLimitIsTheAPIs(t *testing.T) {
	many := make([]string, groupMemberBatchLimit+1)
	for i := range many {
		many[i] = fmt.Sprintf("usr-%032x", i)
	}
	h := newManageHarness(t, managePersonal, governanceAPI(t, func(r manageRequest) (manageReply, bool) {
		return manageReply{422, nil, `{"detail":[{"loc":["body","add"],"msg":"List should have at most 250 items after validation, not 251","type":"too_long"}]}`}, r.path == adminsBulk
	}))
	h.d.In = strings.NewReader(strings.Join(many, "\n"))
	if code := h.run(t, "group", "admin", "add", groupPlatform, "--file", "-", "--yes"); code != 1 {
		t.Fatal(code, h.stderr)
	}
	if bulk := requestsTo(h, "POST", adminsBulk); len(bulk) != 1 || len(bulk[0].body["add"].([]any)) != len(many) {
		t.Fatal(h.operations())
	}
	if got := h.stderr.String(); !strings.Contains(got, "(HTTP 422)") || !strings.Contains(got, "at most 250 items") || !strings.Contains(got, "Nothing changed.") {
		t.Fatal(got)
	}
}

// Refusals before or around the write: a lost answer leaves the outcome
// unknown with the check by group ID; a hidden route reads as unavailable or
// hidden; an old sign-in keeps its exit status.
func TestGroupAdminChangeFailures(t *testing.T) {
	for _, tt := range []struct {
		name  string
		reply manageReply
		code  int
		want  []string
	}{
		{"lost answer", manageReply{502, nil, `{}`}, 1, []string{"The outcome is unknown. " + groupAdminCheck}},
		{"unreadable answer", manageReply{200, nil, `{"results":"done"}`}, 1, []string{"The outcome is unknown. " + groupAdminCheck}},
		{"feature off", manageReply{404, nil, `{"detail":"Not Found"}`}, 1, []string{"Nothing changed.", "Changing group administrators may also be unavailable with this credential, organization or server. " + delegationNote}},
		{"sign in again", manageReply{403, http.Header{"X-Reauthentication-Required": {"true"}}, `{"detail":"Recent authentication required"}`}, 4, []string{"needs a recent sign-in to remove group administrators", "Nothing changed."}},
		{"root group", manageReply{409, nil, `{"detail":"Root administrators are managed through organization membership"}`}, 1, []string{"Root administrators are managed through organization membership", "Nothing changed."}},
		{"result for someone else", manageReply{200, nil, `{"results":[{"user_id":"` + memberAda + `","action":"remove","status":"ok","detail":null},{"user_id":"` + memberMe + `","action":"remove","status":"ok","detail":null}]}`}, 1, []string{"The API answered for 1 administrator(s) this command did not request.", groupAdminCheck}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			h := newManageHarness(t, managePersonal, governanceAPI(t, func(r manageRequest) (manageReply, bool) {
				return tt.reply, r.path == adminsBulk
			}))
			if code := h.run(t, "group", "admin", "remove", "Acme/Platform", memberAda, "--yes"); code != tt.code {
				t.Fatal(code, h.stderr)
			}
			for _, want := range tt.want {
				if !strings.Contains(h.stderr.String(), want) {
					t.Errorf("missing %q in %s", want, h.stderr)
				}
			}
		})
	}
}

// adminRow is an administrator as GET .../admins answers.
func adminRow(id, name, granting string, inherited bool) map[string]any {
	return map[string]any{"user_id": id, "name": name, "avatar_url": nil, "granting_group_id": granting, "inherited": inherited}
}

// groupAdminListAPI serves the Platform group's administrators one per page.
func groupAdminListAPI(t *testing.T, rows []map[string]any) func(manageRequest) manageReply {
	return governanceAPI(t, func(r manageRequest) (manageReply, bool) {
		if r.method != "GET" || r.path != platformRoute+"/admins" {
			return manageReply{}, false
		}
		start := 0
		if cursor := r.query.Get("cursor"); cursor != "" {
			start = int(cursor[0] - '0')
		}
		end := min(start+1, len(rows))
		next := any(nil)
		if end < len(rows) {
			next = string(rune('0' + end))
		}
		page := append([]map[string]any{}, rows[start:end]...)
		return manageReply{200, nil, manageJSON(t, map[string]any{"data": page, "pagination": map[string]any{"next_cursor": next}})}, true
	})
}

// A page of administrators without its pagination cursor is refused rather
// than read as the whole list.
func TestGroupAdminListRefusesAPageWithoutCursor(t *testing.T) {
	h := newManageHarness(t, managePersonal, governanceAPI(t, func(r manageRequest) (manageReply, bool) {
		return manageReply{200, nil, `{"data":[]}`}, r.method == "GET" && r.path == platformRoute+"/admins"
	}))
	if code := h.run(t, "group", "admin", "list", groupPlatform); code != 1 || !strings.Contains(h.stderr.String(), "no valid pagination cursor") {
		t.Fatal(code, h.out, h.stderr)
	}
}

// The listing names each granting group by path and ID and marks inherited
// rows, reading the group listing once whether the group is given by path or
// by ID, and following the administrators' pages.
func TestGroupAdminListNamesTheGrantingGroups(t *testing.T) {
	rows := []map[string]any{adminRow(memberMe, "Me", groupAcme, true), adminRow(memberAda, "Ada", groupPlatform, false), adminRow(memberBob, "Bob", groupDeleted, true)}
	for _, group := range []string{"platform", groupPlatform} {
		h := newManageHarness(t, managePersonal, groupAdminListAPI(t, rows))
		h.d.IsTerminal = func() bool { return true }
		if code := h.run(t, "group", "admin", "list", group); code != 0 {
			t.Fatal(group, code, h.stderr)
		}
		// The tree's six groups come two to a page.
		if groupLookups(h) != 3 || len(requestsTo(h, "GET", platformRoute+"/admins")) != 3 {
			t.Fatal(group, h.operations())
		}
		lines := strings.Split(h.out.String(), "\n")
		for _, want := range [][]string{{"User ID", "Granted by", "Inherited"}, {memberMe, "Acme (" + groupAcme + ")", "yes"}, {memberAda, "Acme/Platform (" + groupPlatform + ")", "no"}, {memberBob, groupDeleted, "yes"}} {
			if !slices.ContainsFunc(lines, func(line string) bool { return containsInOrder(line, want) }) {
				t.Errorf("%s: no line with %q in %s", group, want, h.out)
			}
		}
	}
	h := newManageHarness(t, managePersonal, groupAdminListAPI(t, rows))
	if code := h.run(t, "group", "admin", "list", "platform"); code != 0 {
		t.Fatal(code, h.stderr)
	}
	want := "user_id\tname\tgranting_group_id\tgranting_group_path\tinherited\n" +
		memberMe + "\tMe\t" + groupAcme + "\tAcme\ttrue\n" +
		memberAda + "\tAda\t" + groupPlatform + "\tAcme/Platform\tfalse\n" +
		memberBob + "\tBob\t" + groupDeleted + "\t\ttrue\n"
	if h.out.String() != want {
		t.Fatalf("%q", h.out)
	}
	h = newManageHarness(t, managePersonal, groupAdminListAPI(t, rows))
	if code := h.run(t, "group", "admin", "list", "platform", "--json", "*"); code != 0 {
		t.Fatal(code, h.stderr)
	}
	var got []map[string]any
	if err := json.Unmarshal(h.out.Bytes(), &got); err != nil || len(got) != 3 || got[0]["granting_group_path"] != "Acme" || got[1]["granting_group_path"] != "Acme/Platform" || got[2]["granting_group_path"] != nil || got[0]["inherited"] != true || len(got[0]) != len(groupAdminFields) {
		t.Fatal(err, h.out)
	}
	h = newManageHarness(t, managePersonal, groupAdminListAPI(t, rows))
	if code := h.run(t, "group", "admin", "list", "platform", "--json", "user_id"); code != 0 {
		t.Fatal(code, h.stderr)
	}
	var selected []map[string]any
	if err := json.Unmarshal(h.out.Bytes(), &selected); err != nil || len(selected) != 3 || fmt.Sprint(selected[2]) != fmt.Sprint(map[string]any{"user_id": memberBob}) {
		t.Fatal(err, h.out)
	}
	h = newManageHarness(t, managePersonal, groupAdminListAPI(t, nil))
	h.d.IsTerminal = func() bool { return true }
	if code := h.run(t, "group", "admin", "list", "platform"); code != 0 || h.out.String() != "No administrators.\n" {
		t.Fatal(code, h.out)
	}
}

// Group administrators are a group command: a token is refused before any
// request.
func TestGroupAdminCommandsRefuseTokens(t *testing.T) {
	for _, args := range [][]string{
		{"group", "admin", "list", groupPlatform},
		{"group", "admin", "add", groupPlatform, memberAda, "--yes"},
		{"group", "admin", "remove", groupPlatform, memberAda, "--yes"},
	} {
		for _, token := range []string{"avs_fixture_scoped", serviceTokenFixture} {
			h := newManageHarness(t, token, governanceAPI(t, nil))
			if code := h.run(t, args...); code != 4 || len(h.requests) != 0 || !strings.Contains(h.stderr.String(), "needs a signed-in account") {
				t.Fatal(args, token, code, h.operations(), h.stderr)
			}
		}
	}
}

// Each administrator command reaches only operations the schema defines, in
// order, with the query parameters it documents.
func TestAPIContractGroupAdmins(t *testing.T) {
	document := loadContractDocument(t)
	const org = "/orgs/{org_id}"
	const group = org + "/groups/{group_id}"
	listing := []string{"GET " + org + "/groups", "GET " + org + "/groups", "GET " + org + "/groups"}
	for _, tc := range []struct {
		args       []string
		operations []string
	}{
		{[]string{"group", "admin", "list", groupPlatform}, append(slices.Clone(listing), "GET "+group+"/admins")},
		{[]string{"group", "admin", "add", "Acme/Platform", "@me", "ada@example.test", "--yes"}, append(slices.Clone(listing), "GET /users/me", "POST "+org+"/member-lookups", "POST "+group+"/admins/bulk")},
		{[]string{"group", "admin", "remove", groupPlatform, memberAda, "--yes"}, []string{"POST " + group + "/admins/bulk"}},
	} {
		t.Run(strings.Join(tc.args, " "), func(t *testing.T) {
			// The API answers every administrator in one page.
			api := groupAdminListAPI(t, []map[string]any{adminRow(memberMe, "Me", groupAcme, true)})
			h, operations := contractHarness(t, document, func(r manageRequest) manageReply {
				if r.path == adminsBulk {
					return adminReply(t, r, nil)
				}
				return api(r)
			})
			if code := h.run(t, tc.args...); code != 0 || !slices.Equal(*operations, tc.operations) {
				t.Fatalf("code=%d operations=%v: %s", code, *operations, h.stderr)
			}
		})
	}
}

// containsInOrder reports whether line holds each part, in order.
func containsInOrder(line string, parts []string) bool {
	for _, part := range parts {
		i := strings.Index(line, part)
		if i < 0 {
			return false
		}
		line = line[i+len(part):]
	}
	return true
}
