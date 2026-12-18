package commands

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"
)

const (
	suspensionRoute  = platformRoute + "/suspension"
	suspensionsRoute = platformRoute + "/principal-suspensions"
	adaSuspension    = suspensionsRoute + "/" + memberAda
)

// suspendedPlatform is the Platform group as the API returns it, suspended
// with reason, or active when reason is "active".
func suspendedPlatform(reason any) map[string]any {
	record := groupRecord(groupPlatform, groupAcme, "Platform")
	if reason == "active" {
		record["state"] = "ACTIVE"
		return record
	}
	record["state"], record["suspension_reason"] = "SUSPENDED", reason
	return record
}

// groupSuspendAPI answers the Platform group's record as before, and a
// suspension as the API does: the group, suspended with the reason sent.
func groupSuspendAPI(t *testing.T, before map[string]any, handle func(manageRequest) (manageReply, bool)) func(manageRequest) manageReply {
	return governanceAPI(t, func(r manageRequest) (manageReply, bool) {
		if handle != nil {
			if reply, ok := handle(r); ok {
				return reply, true
			}
		}
		switch {
		case r.method == "GET" && r.path == platformRoute:
			return manageReply{200, nil, manageJSON(t, map[string]any{"data": before})}, true
		case r.method == "PUT" && r.path == suspensionRoute:
			return manageReply{200, nil, manageJSON(t, map[string]any{"data": suspendedPlatform(r.body["reason"])})}, true
		case r.method == "DELETE" && r.path == suspensionRoute:
			return manageReply{204, nil, ""}, true
		}
		return manageReply{}, false
	})
}

func TestGroupSuspendAsksThenSuspends(t *testing.T) {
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
		h := newManageHarness(t, managePersonal, groupSuspendAPI(t, suspendedPlatform("active"), nil))
		h.d.In = strings.NewReader(tt.input)
		code := h.run(t, append([]string{"group", "suspend", "Acme/Platform", "--reason", "cost review"}, tt.args...)...)
		puts := requestsTo(h, "PUT", suspensionRoute)
		if len(puts) != map[bool]int{true: 1, false: 0}[tt.sent] || (code == 0) != tt.sent {
			t.Fatal(tt, code, h.operations(), h.stderr)
		}
		if len(tt.args) == 0 && !strings.Contains(h.out.String(), "Suspend group Acme/Platform ("+groupPlatform+")? New work in it and the groups below it is blocked") {
			t.Fatal(h.out)
		}
		if tt.sent && (fmt.Sprint(puts[0].body) != fmt.Sprint(map[string]any{"reason": "cost review"}) || !strings.HasSuffix(h.out.String(), "Suspended group Acme/Platform ("+groupPlatform+").\nReason: cost review\n")) {
			t.Fatal(puts[0].body, h.out)
		}
	}
}

// Suspending a suspended group asks again, saying whether the reason given
// or none replaces the current one, sends the reason given and says what the
// API did with the reason: kept, replaced, or cleared when none is given.
func TestGroupSuspendSaysWhetherItWasAlreadySuspended(t *testing.T) {
	for _, tt := range []struct {
		before any
		args   []string
		reason any
		said   string
	}{
		{"cost review", []string{"--reason", "cost review"}, "cost review", "was already suspended.\nReason: cost review\n"},
		{"cost review", []string{"--reason", "audit"}, "audit", "was already suspended; its reason is now replaced.\nReason: audit\n"},
		{"cost review", nil, nil, "was already suspended; its reason is now cleared.\n"},
		{nil, nil, nil, "was already suspended.\n"},
		{nil, []string{"--reason", ""}, nil, "was already suspended.\n"},
	} {
		question := "Group Acme/Platform (" + groupPlatform + ") is already suspended. Suspend it again with no reason?"
		if tt.reason != nil {
			question = "Group Acme/Platform (" + groupPlatform + ") is already suspended. Suspend it again with the reason given?"
		}
		h := newManageHarness(t, managePersonal, groupSuspendAPI(t, suspendedPlatform(tt.before), nil))
		h.d.In = strings.NewReader("n\n")
		if code := h.run(t, append([]string{"group", "suspend", "platform"}, tt.args...)...); code == 0 || len(writes(h)) != 0 || !strings.Contains(h.out.String(), question) {
			t.Fatal(tt.args, code, h.operations(), h.out)
		}
		h = newManageHarness(t, managePersonal, groupSuspendAPI(t, suspendedPlatform(tt.before), nil))
		h.d.In = strings.NewReader("y\n")
		if code := h.run(t, append([]string{"group", "suspend", "platform"}, tt.args...)...); code != 0 {
			t.Fatal(tt.args, code, h.stderr)
		}
		puts := requestsTo(h, "PUT", suspensionRoute)
		if len(puts) != 1 || puts[0].body["reason"] != tt.reason {
			t.Fatal(tt.args, puts)
		}
		if want := "Group Acme/Platform (" + groupPlatform + ") " + tt.said; !strings.HasSuffix(h.out.String(), want) {
			t.Fatalf("%v: %q, want suffix %q", tt.args, h.out, want)
		}
	}
	h := newManageHarness(t, managePersonal, groupSuspendAPI(t, suspendedPlatform("cost review"), nil))
	if code := h.run(t, "group", "suspend", "platform", "--reason", "audit", "--yes", "--json", "*"); code != 0 {
		t.Fatal(code, h.stderr)
	}
	var record map[string]any
	if err := json.Unmarshal(h.out.Bytes(), &record); err != nil || record["previous_state"] != "SUSPENDED" || record["previous_suspension_reason"] != "cost review" || record["suspension_reason"] != "audit" || record["group_path"] != "Acme/Platform" || len(record) != len(groupSuspendFields) {
		t.Fatal(err, h.out)
	}
}

// Given an ID, the group is read on its own and named by ID; no listing is
// read. A field selection prints only what it names.
func TestGroupSuspendByID(t *testing.T) {
	h := newManageHarness(t, managePersonal, groupSuspendAPI(t, suspendedPlatform("active"), nil))
	if code := h.run(t, "group", "suspend", groupPlatform, "--yes", "--json", "*"); code != 0 || groupLookups(h) != 0 {
		t.Fatal(code, h.operations(), h.stderr)
	}
	var record map[string]any
	if err := json.Unmarshal(h.out.Bytes(), &record); err != nil || record["group_path"] != nil || record["previous_state"] != "ACTIVE" || record["state"] != "SUSPENDED" {
		t.Fatal(err, h.out)
	}
	h = newManageHarness(t, managePersonal, groupSuspendAPI(t, suspendedPlatform("active"), nil))
	if code := h.run(t, "group", "suspend", groupPlatform, "--yes", "--json", "state"); code != 0 || !jsonEquals(h.out.Bytes(), map[string]any{"state": "SUSPENDED"}) {
		t.Fatal(code, h.out)
	}
	h = newManageHarness(t, managePersonal, groupSuspendAPI(t, suspendedPlatform("active"), nil))
	if code := h.run(t, "group", "suspend", groupPlatform, "--yes"); code != 0 || h.out.String() != "Suspended group "+groupPlatform+".\n" {
		t.Fatal(code, h.out)
	}
}

// jsonEquals reports whether data holds want as one JSON object.
func jsonEquals(data []byte, want map[string]any) bool {
	var got map[string]any
	return json.Unmarshal(data, &got) == nil && fmt.Sprint(got) == fmt.Sprint(want)
}

func TestGroupSuspendFailures(t *testing.T) {
	check := "The outcome is unknown. Check it with `avr group view " + groupPlatform + " --org " + inspectionOrg + "` before retrying."
	for _, tt := range []struct {
		name  string
		reply manageReply
		code  int
		want  []string
	}{
		{"lost answer", manageReply{502, nil, `{}`}, 1, []string{check}},
		{"another group", manageReply{200, nil, `{"data":{"group_id":"` + groupData + `","state":"SUSPENDED"}}`}, 1, []string{check}},
		{"still active", manageReply{200, nil, `{"data":{"group_id":"` + groupPlatform + `","state":"ACTIVE"}}`}, 1, []string{check}},
		{"feature off", manageReply{404, nil, `{"detail":"Not Found"}`}, 1, []string{"Nothing changed.", "Suspending groups may also be unavailable with this credential, organization or server. " + delegationNote}},
		{"root group", manageReply{409, nil, `{"detail":"The root group cannot be suspended"}`}, 1, []string{"The root group cannot be suspended", "Nothing changed."}},
		{"busy", manageReply{409, http.Header{"Retry-After": {"2"}}, `{"detail":"Management authorization is busy"}`}, 1, []string{"Nothing changed.", "safe to retry"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			h := newManageHarness(t, managePersonal, groupSuspendAPI(t, suspendedPlatform("active"), func(r manageRequest) (manageReply, bool) {
				return tt.reply, r.method == "PUT" && r.path == suspensionRoute
			}))
			if code := h.run(t, "group", "suspend", "Acme/Platform", "--yes"); code != tt.code || strings.Contains(h.out.String(), "Suspended") {
				t.Fatal(code, h.out, h.stderr)
			}
			for _, want := range tt.want {
				if !strings.Contains(h.stderr.String(), want) {
					t.Errorf("missing %q in %s", want, h.stderr)
				}
			}
		})
	}
}

func TestGroupResumeAsksThenResumes(t *testing.T) {
	for _, tt := range []struct {
		input string
		args  []string
		sent  bool
	}{
		{"", nil, false},
		{"y\n", nil, true},
		{"", []string{"--yes"}, true},
	} {
		h := newManageHarness(t, managePersonal, groupSuspendAPI(t, suspendedPlatform("cost review"), nil))
		h.d.In = strings.NewReader(tt.input)
		code := h.run(t, append([]string{"group", "resume", "Acme/Platform"}, tt.args...)...)
		if len(requestsTo(h, "DELETE", suspensionRoute)) != map[bool]int{true: 1, false: 0}[tt.sent] || (code == 0) != tt.sent {
			t.Fatal(tt, code, h.operations(), h.stderr)
		}
		if tt.sent && !strings.HasSuffix(h.out.String(), "Resumed group Acme/Platform ("+groupPlatform+").\n") {
			t.Fatal(h.out)
		}
	}
	h := newManageHarness(t, managePersonal, groupSuspendAPI(t, suspendedPlatform(nil), nil))
	if code := h.run(t, "group", "resume", groupPlatform, "--yes", "--json", "*"); code != 0 || groupLookups(h) != 0 || !jsonEquals(h.out.Bytes(), map[string]any{"group_id": groupPlatform, "group_path": nil, "previous_state": "SUSPENDED", "resumed": true}) {
		t.Fatal(code, h.operations(), h.out)
	}
}

// A group that is not suspended is left alone, without asking.
func TestGroupResumeLeavesAnActiveGroupAlone(t *testing.T) {
	h := newManageHarness(t, managePersonal, groupSuspendAPI(t, suspendedPlatform("active"), nil))
	h.d.In = unreadInput{t}
	if code := h.run(t, "group", "resume", "Acme/Platform"); code != 0 || len(requestsTo(h, "DELETE", suspensionRoute)) != 0 {
		t.Fatal(code, h.operations(), h.stderr)
	}
	if h.out.String() != "Group Acme/Platform ("+groupPlatform+") is not suspended; nothing changed.\n" {
		t.Fatal(h.out)
	}
	h = newManageHarness(t, managePersonal, groupSuspendAPI(t, suspendedPlatform("active"), nil))
	if code := h.run(t, "group", "resume", "Acme/Platform", "--json", "*"); code != 0 || !jsonEquals(h.out.Bytes(), map[string]any{"group_id": groupPlatform, "group_path": "Acme/Platform", "previous_state": "ACTIVE", "resumed": false}) {
		t.Fatal(code, h.out)
	}
}

// Where the group cannot be read, the resume is still asked and sent: a
// suspension stored before groups became unavailable can be lifted, and the
// API decides.
func TestGroupResumeWhenTheGroupCannotBeRead(t *testing.T) {
	for _, tt := range []struct {
		reply manageReply
		code  int
		want  string
	}{
		{manageReply{204, nil, ""}, 0, "Resumed group " + groupPlatform + "."},
		{manageReply{404, nil, `{"detail":"Not Found"}`}, 1, "Resuming groups may also be unavailable with this credential, organization or server."},
		{manageReply{403, http.Header{"X-Reauthentication-Required": {"true"}}, `{"detail":"Recent authentication required"}`}, 4, "needs a recent sign-in to resume the group"},
		// group view cannot read the group either; the governance read can.
		{manageReply{502, nil, `{}`}, 1, "The outcome is unknown. Check it with `avr org governance --json groups --jq '.groups[] | select(.group_id == \"" + groupPlatform + "\") | .state' --org " + inspectionOrg + "` before retrying."},
	} {
		h := newManageHarness(t, managePersonal, groupSuspendAPI(t, nil, func(r manageRequest) (manageReply, bool) {
			switch {
			case r.method == "GET" && r.path == platformRoute:
				return manageReply{404, nil, `{"detail":"Not Found"}`}, true
			case r.method == "DELETE" && r.path == suspensionRoute:
				return tt.reply, true
			}
			return manageReply{}, false
		}))
		h.d.In = strings.NewReader("y\n")
		if code := h.run(t, "group", "resume", groupPlatform); code != tt.code || !strings.Contains(h.out.String()+h.stderr.String(), tt.want) || strings.Contains(h.stderr.String(), "needs delegation") || len(requestsTo(h, "DELETE", suspensionRoute)) != 1 {
			t.Fatal(tt.reply.status, code, h.operations(), h.out, h.stderr)
		}
	}
	// Any other refusal to read the group stops before the write.
	h := newManageHarness(t, managePersonal, groupSuspendAPI(t, nil, func(r manageRequest) (manageReply, bool) {
		return manageReply{403, nil, `{"detail":"Forbidden"}`}, r.method == "GET" && r.path == platformRoute
	}))
	if code := h.run(t, "group", "resume", groupPlatform, "--yes"); code != 1 || len(requestsTo(h, "DELETE", suspensionRoute)) != 0 {
		t.Fatal(code, h.operations(), h.stderr)
	}
}

// suspensionRow is a member suspension as the API lists it.
func suspensionRow(user, reason string) map[string]any {
	return map[string]any{"suspension_id": "psp-" + user[len("usr-"):], "organization_id": inspectionOrg, "user_id": user, "scope_group_id": groupPlatform, "reason": reason, "suspended_by": memberMe, "created_at": "2026-11-01T10:00:00Z"}
}

// groupSuspensionsAPI lists the Platform group's member suspensions one per
// page, and answers a member suspension as the API does: 201 for a new one,
// 200 for one already in place.
func groupSuspensionsAPI(t *testing.T, rows []map[string]any, handle func(manageRequest) (manageReply, bool)) func(manageRequest) manageReply {
	return governanceAPI(t, func(r manageRequest) (manageReply, bool) {
		if handle != nil {
			if reply, ok := handle(r); ok {
				return reply, true
			}
		}
		switch {
		case r.method == "GET" && r.path == suspensionsRoute:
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
		case r.method == "PUT" && strings.HasPrefix(r.path, suspensionsRoute+"/"):
			user := strings.TrimPrefix(r.path, suspensionsRoute+"/")
			status := 201
			for _, row := range rows {
				if row["user_id"] == user {
					status = 200
				}
			}
			row := suspensionRow(user, "")
			row["reason"] = r.body["reason"]
			return manageReply{status, nil, manageJSON(t, map[string]any{"data": row})}, true
		case r.method == "DELETE" && strings.HasPrefix(r.path, suspensionsRoute+"/"):
			return manageReply{204, nil, ""}, true
		}
		return manageReply{}, false
	})
}

func TestGroupSuspensionListFollowsPagesUpToTheLimit(t *testing.T) {
	rows := []map[string]any{suspensionRow(memberAda, "leaked token"), suspensionRow(memberBob, "")}
	h := newManageHarness(t, managePersonal, groupSuspensionsAPI(t, rows, nil))
	if code := h.run(t, "group", "suspension", "list", "Acme/Platform"); code != 0 {
		t.Fatal(code, h.stderr)
	}
	lists := requestsTo(h, "GET", suspensionsRoute)
	if len(lists) != 2 || lists[0].query.Get("limit") != "100" || lists[1].query.Get("cursor") != "1" {
		t.Fatal(lists)
	}
	want := "suspension_id\tuser_id\treason\tsuspended_by\tcreated_at\n" +
		fieldText(rows[0], "suspension_id") + "\t" + memberAda + "\tleaked token\t" + memberMe + "\t2026-11-01T10:00:00Z\n" +
		fieldText(rows[1], "suspension_id") + "\t" + memberBob + "\t\t" + memberMe + "\t2026-11-01T10:00:00Z\n"
	if h.out.String() != want {
		t.Fatalf("%q", h.out)
	}
	h = newManageHarness(t, managePersonal, groupSuspensionsAPI(t, rows, nil))
	h.d.IsTerminal = func() bool { return true }
	if code := h.run(t, "group", "suspension", "list", groupPlatform, "-L", "1"); code != 0 || groupLookups(h) != 0 || len(requestsTo(h, "GET", suspensionsRoute)) != 1 {
		t.Fatal(code, h.operations(), h.stderr)
	}
	if !containsInOrder(h.out.String(), []string{"User ID", "Reason", "Suspended by", "Since", memberAda, "leaked token"}) || strings.Contains(h.out.String(), memberBob) || !strings.Contains(h.stderr.String(), "Showing the first 1 suspensions.") {
		t.Fatal(h.out, h.stderr)
	}
	h = newManageHarness(t, managePersonal, groupSuspensionsAPI(t, rows, nil))
	if code := h.run(t, "group", "suspension", "list", "platform", "--json", "*"); code != 0 {
		t.Fatal(code, h.stderr)
	}
	var got []map[string]any
	if err := json.Unmarshal(h.out.Bytes(), &got); err != nil || len(got) != 2 || fmt.Sprint(got[0]) != fmt.Sprint(rows[0]) {
		t.Fatal(err, h.out)
	}
	h = newManageHarness(t, managePersonal, groupSuspensionsAPI(t, nil, nil))
	h.d.IsTerminal = func() bool { return true }
	if code := h.run(t, "group", "suspension", "list", "platform"); code != 0 || h.out.String() != "No suspended members.\n" {
		t.Fatal(code, h.out)
	}
	h = newManageHarness(t, managePersonal, groupSuspensionsAPI(t, nil, func(r manageRequest) (manageReply, bool) {
		return manageReply{404, nil, `{"detail":"Suspension management is unavailable"}`}, r.path == suspensionsRoute
	}))
	if code := h.run(t, "group", "suspension", "list", "platform"); code != 1 || !strings.Contains(h.stderr.String(), "Member suspensions may also be unavailable with this credential, organization or server.") || strings.Contains(h.stderr.String(), "Nothing changed") {
		t.Fatal(code, h.stderr)
	}
}

func TestGroupSuspensionAddAsksThenSuspends(t *testing.T) {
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
		h := newManageHarness(t, managePersonal, groupSuspensionsAPI(t, nil, nil))
		h.d.In = strings.NewReader(tt.input)
		code := h.run(t, append([]string{"group", "suspension", "add", "Acme/Platform", "ada@example.test", "--reason", "leaked token"}, tt.args...)...)
		puts := requestsTo(h, "PUT", adaSuspension)
		if len(puts) != map[bool]int{true: 1, false: 0}[tt.sent] || (code == 0) != tt.sent {
			t.Fatal(tt, code, h.operations(), h.stderr)
		}
		if len(tt.args) == 0 && !strings.Contains(h.out.String(), "Suspend member Ada ("+memberAda+") in group Acme/Platform ("+groupPlatform+")? ") {
			t.Fatal(h.out)
		}
		if tt.sent && (fmt.Sprint(puts[0].body) != fmt.Sprint(map[string]any{"reason": "leaked token"}) || !strings.HasSuffix(h.out.String(), "Suspended member Ada ("+memberAda+") in group Acme/Platform ("+groupPlatform+").\nReason: leaked token\n")) {
			t.Fatal(puts, h.out)
		}
	}
}

// 201 is a new suspension and 200 one already in place, which now has the
// reason given or none.
func TestGroupSuspensionAddSaysWhetherItWasAlreadySuspended(t *testing.T) {
	held := []map[string]any{suspensionRow(memberAda, "old")}
	for _, tt := range []struct {
		rows []map[string]any
		args []string
		said string
		new  bool
	}{
		{nil, nil, "Suspended member " + memberAda + " in group " + groupPlatform + ".\n", true},
		{held, []string{"--reason", "new"}, "Member " + memberAda + " was already suspended in group " + groupPlatform + "; the suspension now has the reason given.\nReason: new\n", false},
		{held, nil, "Member " + memberAda + " was already suspended in group " + groupPlatform + "; the suspension now has no reason.\n", false},
	} {
		h := newManageHarness(t, managePersonal, groupSuspensionsAPI(t, tt.rows, nil))
		if code := h.run(t, append([]string{"group", "suspension", "add", groupPlatform, memberAda, "--yes"}, tt.args...)...); code != 0 || h.out.String() != tt.said || groupLookups(h) != 0 {
			t.Fatalf("%v: %d %q %v", tt.args, code, h.out, h.operations())
		}
		h = newManageHarness(t, managePersonal, groupSuspensionsAPI(t, tt.rows, nil))
		if code := h.run(t, append([]string{"group", "suspension", "add", "platform", memberAda, "--yes", "--json", "*"}, tt.args...)...); code != 0 {
			t.Fatal(code, h.stderr)
		}
		var record map[string]any
		if err := json.Unmarshal(h.out.Bytes(), &record); err != nil || record["created"] != tt.new || record["group_id"] != groupPlatform || record["scope_group_id"] != groupPlatform || record["group_path"] != "Acme/Platform" || record["member"] != memberAda || record["user_id"] != memberAda || len(record) != 11 {
			t.Fatal(err, h.out)
		}
	}
}

func TestGroupSuspensionAddFailures(t *testing.T) {
	check := "The outcome is unknown. Check it with `avr group suspension list " + groupPlatform + " --org " + inspectionOrg + "` before retrying."
	other := suspensionRow(memberBob, "")
	for _, tt := range []struct {
		name  string
		reply manageReply
		code  int
		want  []string
	}{
		{"lost answer", manageReply{504, nil, `{}`}, 1, []string{check}},
		{"another member", manageReply{201, nil, manageJSON(t, map[string]any{"data": other})}, 1, []string{check}},
		{"unexpected status", manageReply{202, nil, manageJSON(t, map[string]any{"data": suspensionRow(memberAda, "")})}, 1, []string{check}},
		{"root administrator", manageReply{403, nil, `{"detail":"Only a root admin may change another root admin's suspension"}`}, 1, []string{"Only a root admin may change another root admin's suspension", "Nothing changed."}},
		{"yourself", manageReply{409, nil, `{"detail":"A member cannot suspend themselves"}`}, 1, []string{"A member cannot suspend themselves", "Nothing changed."}},
		{"feature off", manageReply{404, nil, `{"detail":"Not Found"}`}, 1, []string{"Nothing changed.", "Member suspensions may also be unavailable with this credential, organization or server. " + delegationNote}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			h := newManageHarness(t, managePersonal, groupSuspensionsAPI(t, nil, func(r manageRequest) (manageReply, bool) {
				return tt.reply, r.method == "PUT" && r.path == adaSuspension
			}))
			if code := h.run(t, "group", "suspension", "add", "Acme/Platform", memberAda, "--yes"); code != tt.code || strings.Contains(h.out.String(), "uspended") || strings.Contains(h.stderr.String(), "avr org list") {
				t.Fatal(code, h.out, h.stderr)
			}
			for _, want := range tt.want {
				if !strings.Contains(h.stderr.String(), want) {
					t.Errorf("missing %q in %s", want, h.stderr)
				}
			}
		})
	}
}

// A member named by display name, or no member at all, is refused before
// any request.
func TestGroupSuspensionChangesRefuseBeforeAnyRequest(t *testing.T) {
	for _, args := range [][]string{
		{"add", "Acme/Platform", "Ada", "--yes"},
		{"clear", "Acme/Platform", "Ada", "--yes"},
		{"add", "Acme/Platform"},
		{"clear", "Acme/Platform", memberAda, "extra"},
	} {
		h := newManageHarness(t, managePersonal, groupSuspensionsAPI(t, nil, nil))
		if code := h.run(t, append([]string{"group", "suspension"}, args...)...); code != 2 || len(h.requests) != 0 {
			t.Fatal(args, code, h.operations(), h.stderr)
		}
	}
}

func TestGroupSuspensionClearAsksThenClears(t *testing.T) {
	// The member's suspension is on the second page.
	rows := []map[string]any{suspensionRow(memberBob, ""), suspensionRow(memberAda, "leaked token")}
	for _, tt := range []struct {
		input string
		args  []string
		sent  bool
	}{
		{"", nil, false},
		{"y\n", nil, true},
		{"", []string{"--yes"}, true},
	} {
		h := newManageHarness(t, managePersonal, groupSuspensionsAPI(t, rows, nil))
		h.d.In = strings.NewReader(tt.input)
		code := h.run(t, append([]string{"group", "suspension", "clear", "Acme/Platform", "ada@example.test"}, tt.args...)...)
		if len(requestsTo(h, "DELETE", adaSuspension)) != map[bool]int{true: 1, false: 0}[tt.sent] || (code == 0) != tt.sent || len(requestsTo(h, "GET", suspensionsRoute)) != 2 {
			t.Fatal(tt, code, h.operations(), h.stderr)
		}
		if lists := requestsTo(h, "GET", suspensionsRoute); lists[0].query.Get("limit") != "250" {
			t.Fatal(lists[0].query)
		}
		if tt.sent && !strings.HasSuffix(h.out.String(), "Cleared the suspension of member Ada ("+memberAda+") in group Acme/Platform ("+groupPlatform+").\n") {
			t.Fatal(h.out)
		}
	}
	h := newManageHarness(t, managePersonal, groupSuspensionsAPI(t, rows, nil))
	if code := h.run(t, "group", "suspension", "clear", groupPlatform, memberAda, "--yes", "--json", "*"); code != 0 || groupLookups(h) != 0 {
		t.Fatal(code, h.operations(), h.stderr)
	}
	want := map[string]any{"group_id": groupPlatform, "group_path": nil, "member": memberAda, "user_id": memberAda, "suspension_id": rows[1]["suspension_id"], "cleared": true}
	if !jsonEquals(h.out.Bytes(), want) {
		t.Fatal(h.out)
	}
}

// A member who is not suspended in the group is left alone, without asking.
func TestGroupSuspensionClearLeavesAnUnsuspendedMemberAlone(t *testing.T) {
	h := newManageHarness(t, managePersonal, groupSuspensionsAPI(t, []map[string]any{suspensionRow(memberBob, "")}, nil))
	h.d.In = unreadInput{t}
	if code := h.run(t, "group", "suspension", "clear", "Acme/Platform", memberAda); code != 0 || len(writes(h)) != 0 {
		t.Fatal(code, h.operations(), h.stderr)
	}
	if h.out.String() != "Member "+memberAda+" is not suspended in group Acme/Platform ("+groupPlatform+"); nothing changed.\n" {
		t.Fatal(h.out)
	}
	h = newManageHarness(t, managePersonal, groupSuspensionsAPI(t, nil, nil))
	if code := h.run(t, "group", "suspension", "clear", "Acme/Platform", memberAda, "--json", "cleared,suspension_id"); code != 0 || !jsonEquals(h.out.Bytes(), map[string]any{"cleared": false, "suspension_id": nil}) {
		t.Fatal(code, h.out)
	}
}

func TestGroupSuspensionClearFailures(t *testing.T) {
	check := "The outcome is unknown. Check it with `avr group suspension list " + groupPlatform + " --org " + inspectionOrg + "` before retrying."
	for _, tt := range []struct {
		name  string
		reply manageReply
		code  int
		want  []string
	}{
		{"lost answer", manageReply{502, nil, `{}`}, 1, []string{check}},
		{"sign in again", manageReply{403, http.Header{"X-Reauthentication-Required": {"true"}}, `{"detail":"Recent authentication required"}`}, 4, []string{"needs a recent sign-in to clear the member's suspension", "Nothing changed."}},
		{"feature off", manageReply{404, nil, `{"detail":"Not Found"}`}, 1, []string{"Nothing changed.", "Member suspensions may also be unavailable"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			h := newManageHarness(t, managePersonal, groupSuspensionsAPI(t, []map[string]any{suspensionRow(memberAda, "")}, func(r manageRequest) (manageReply, bool) {
				return tt.reply, r.method == "DELETE" && r.path == adaSuspension
			}))
			// Clearing a hold works with delegation off, so its 404 does
			// not blame delegation.
			if code := h.run(t, "group", "suspension", "clear", "Acme/Platform", memberAda, "--yes"); code != tt.code || h.out.Len() != 0 || strings.Contains(h.stderr.String(), "needs delegation") {
				t.Fatal(code, h.out, h.stderr)
			}
			for _, want := range tt.want {
				if !strings.Contains(h.stderr.String(), want) {
					t.Errorf("missing %q in %s", want, h.stderr)
				}
			}
		})
	}
}

// @me names the caller. The API refuses a member suspended in the group
// before it reads the group's suspensions, so clearing your own fails on that
// read: nothing is asked, deleted or reported as cleared.
func TestGroupSuspensionClearOfYourselfStopsAtTheRead(t *testing.T) {
	h := newManageHarness(t, managePersonal, groupSuspensionsAPI(t, nil, func(r manageRequest) (manageReply, bool) {
		return manageReply{403, nil, `{"detail":"Your access in this scope is inactive or suspended"}`}, r.method == "GET" && r.path == suspensionsRoute
	}))
	code := h.run(t, "group", "suspension", "clear", "Acme/Platform", memberMe, "--yes")
	if code != 1 || h.out.Len() != 0 || !strings.Contains(h.stderr.String(), "Your access in this scope is inactive or suspended") {
		t.Fatal(code, h.out, h.stderr)
	}
	if len(requestsTo(h, "GET", suspensionsRoute)) != 1 || len(requestsTo(h, "DELETE", suspensionsRoute+"/"+memberMe)) != 0 {
		t.Fatal(h.operations())
	}
}

// The API refuses a member who suspends themselves or clears their own
// suspension, so @me is refused before any request, and a MEMBER no request
// could resolve is refused without offering @me.
func TestGroupSuspensionRefusesYourselfBeforeAnyRequest(t *testing.T) {
	for _, tc := range []struct {
		args []string
		says string
	}{
		{[]string{"group", "suspension", "add", "Acme/Platform", "@me", "--yes"}, "Error: You cannot suspend yourself. Another administrator does that."},
		{[]string{"group", "suspension", "clear", "Acme/Platform", "@me", "--yes"}, "Error: You cannot clear your own suspension. Another administrator does that."},
		{[]string{"group", "suspension", "add", "Acme/Platform", "Ada", "--yes"}, "'Ada' is not a user ID or an email address."},
		{[]string{"group", "suspension", "clear", "Acme/Platform", " ", "--yes"}, "expected a user ID (usr-...) or an email address."},
	} {
		h := newManageHarness(t, managePersonal, func(manageRequest) manageReply { t.Error("request sent"); return manageReply{599, nil, "{}"} })
		if code := h.run(t, tc.args...); code != 2 || !strings.Contains(h.stderr.String(), tc.says) {
			t.Error(tc.args, code, h.stderr)
		}
	}
}

// The API refuses a member who suspends themselves or clears their own
// suspension, so no suspension help offers @me and each says what is refused.
func TestGroupSuspensionHelpDoesNotOfferYourself(t *testing.T) {
	for _, tc := range []struct {
		args []string
		says string
	}{
		{[]string{"group", "suspension", "--help"}, "You cannot suspend yourself or clear your own suspension."},
		{[]string{"group", "suspension", "add", "--help"}, "You cannot suspend yourself."},
		{[]string{"group", "suspension", "clear", "--help"}, "You cannot clear your own suspension."},
	} {
		h := newManageHarness(t, managePersonal, func(manageRequest) manageReply { t.Error("request sent"); return manageReply{599, nil, "{}"} })
		if code := h.run(t, tc.args...); code != 0 || strings.Contains(h.out.String(), "@me") || !strings.Contains(strings.Join(strings.Fields(h.out.String()), " "), tc.says) {
			t.Error(tc.args, code, h.out, h.stderr)
		}
	}
}

// A prompt goes to standard error with --json, so standard output holds only
// the record.
func TestGroupSuspensionPromptsStayOffJSON(t *testing.T) {
	for _, args := range [][]string{
		{"suspend", "Acme/Platform", "--json", "group_id"},
		{"resume", "Acme/Platform", "--json", "group_id"},
		{"suspension", "add", "Acme/Platform", memberAda, "--json", "group_path"},
		{"suspension", "clear", "Acme/Platform", memberAda, "--json", "group_path"},
	} {
		before := suspendedPlatform("active")
		if args[0] == "resume" {
			before = suspendedPlatform(nil)
		}
		suspensions := groupSuspensionsAPI(t, []map[string]any{suspensionRow(memberAda, "")}, nil)
		h := newManageHarness(t, managePersonal, groupSuspendAPI(t, before, func(r manageRequest) (manageReply, bool) {
			if strings.HasPrefix(r.path, suspensionsRoute) {
				return suspensions(r), true
			}
			return manageReply{}, false
		}))
		h.d.In = strings.NewReader("y\n")
		if code := h.run(t, append([]string{"group"}, args...)...); code != 0 || !json.Valid(h.out.Bytes()) || !strings.Contains(h.stderr.String(), "[y/N]") {
			t.Fatal(args, code, h.out, h.stderr)
		}
	}
}

// Suspension commands are group commands: a token is refused before any
// request.
func TestGroupSuspensionCommandsRefuseTokens(t *testing.T) {
	for _, args := range [][]string{
		{"group", "suspend", groupPlatform, "--yes"},
		{"group", "resume", groupPlatform, "--yes"},
		{"group", "suspension", "list", groupPlatform},
		{"group", "suspension", "add", groupPlatform, memberAda, "--yes"},
		{"group", "suspension", "clear", groupPlatform, memberAda, "--yes"},
	} {
		for _, token := range []string{"avs_fixture_scoped", serviceTokenFixture} {
			h := newManageHarness(t, token, governanceAPI(t, nil))
			if code := h.run(t, args...); code != 4 || len(h.requests) != 0 || !strings.Contains(h.stderr.String(), "needs a signed-in account") {
				t.Fatal(args, token, code, h.operations(), h.stderr)
			}
		}
	}
}

// Each suspension command reaches only operations the schema defines, in
// order, with the query parameters it documents.
func TestAPIContractGroupSuspensions(t *testing.T) {
	document := loadContractDocument(t)
	const org = "/orgs/{org_id}"
	const group = org + "/groups/{group_id}"
	listing := []string{"GET " + org + "/groups", "GET " + org + "/groups", "GET " + org + "/groups"}
	for _, tc := range []struct {
		args       []string
		before     map[string]any
		operations []string
	}{
		{[]string{"group", "suspend", "Acme/Platform", "--reason", "x", "--yes"}, suspendedPlatform("active"), append(slices.Clone(listing), "GET "+group, "PUT "+group+"/suspension")},
		{[]string{"group", "resume", groupPlatform, "--yes"}, suspendedPlatform(nil), []string{"GET " + group, "DELETE " + group + "/suspension"}},
		{[]string{"group", "suspension", "list", groupPlatform, "-L", "2"}, nil, []string{"GET " + group + "/principal-suspensions"}},
		{[]string{"group", "suspension", "add", groupPlatform, "ada@example.test", "--yes"}, nil, []string{"POST " + org + "/member-lookups", "PUT " + group + "/principal-suspensions/{user_id}"}},
		{[]string{"group", "suspension", "clear", groupPlatform, memberAda, "--yes"}, nil, []string{"GET " + group + "/principal-suspensions", "DELETE " + group + "/principal-suspensions/{user_id}"}},
	} {
		t.Run(strings.Join(tc.args, " "), func(t *testing.T) {
			// The API answers a group's suspensions in one page here.
			suspensions := groupSuspensionsAPI(t, []map[string]any{suspensionRow(memberAda, "")}, nil)
			api := groupSuspendAPI(t, tc.before, func(r manageRequest) (manageReply, bool) {
				if strings.HasPrefix(r.path, suspensionsRoute) {
					return suspensions(r), true
				}
				return manageReply{}, false
			})
			h, operations := contractHarness(t, document, api)
			if code := h.run(t, tc.args...); code != 0 || !slices.Equal(*operations, tc.operations) {
				t.Fatalf("code=%d operations=%v: %s", code, *operations, h.stderr)
			}
		})
	}
}

// Where groups are unavailable to the organization they cannot be listed, so
// a group named by path is not found; the commands that still list or lift a
// stored suspension say that a group ID works, and the others do not.
func TestStoredSuspensionCommandsPointAtTheGroupID(t *testing.T) {
	hint := "Hint: A suspension stored earlier can still be listed and lifted by group ID (grp-...): `avr org governance --json groups --org " + inspectionOrg + "` shows the IDs."
	for _, tt := range []struct {
		args   []string
		hinted bool
	}{
		{[]string{"group", "resume", "Acme/Platform", "--yes"}, true},
		{[]string{"group", "suspension", "list", "Acme/Platform"}, true},
		{[]string{"group", "suspension", "clear", "Acme/Platform", memberAda, "--yes"}, true},
		{[]string{"group", "suspension", "add", "Acme/Platform", memberAda, "--yes"}, false},
		{[]string{"group", "suspend", "Acme/Platform", "--yes"}, false},
	} {
		h := newManageHarness(t, managePersonal, func(r manageRequest) manageReply {
			return manageReply{404, nil, `{"detail":"Not Found"}`}
		})
		code := h.run(t, tt.args...)
		message := h.stderr.String()
		if code != 1 || len(writes(h)) != 0 || !strings.Contains(message, "Groups are not available for this organization (HTTP 404)") || strings.Contains(message, hint) != tt.hinted {
			t.Fatal(tt.args, code, h.operations(), message)
		}
	}
}
