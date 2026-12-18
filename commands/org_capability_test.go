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
	capabilityBulk  = "/orgs/" + inspectionOrg + "/capability-grants/bulk"
	capabilityCheck = "Check it with `avr org members access "
	directGrants    = " --json governance --jq .governance.manual_root_capabilities --org " + inspectionOrg + "`"
)

// capabilityAPI answers the bulk capability route with a result per pair:
// ok unless answers names another status for "user_id capability", "omit" to
// leave the pair out or "other action" to answer for the opposite action.
// held_by_role and not_directly_granted answer a removal with that detail.
// Beside it, peopleAPI answers member lookups; handle goes first.
func capabilityAPI(t *testing.T, answers map[string]string, handle func(manageRequest) (manageReply, bool)) func(manageRequest) manageReply {
	t.Helper()
	return peopleAPI(t, func(r manageRequest) (manageReply, bool) {
		if handle != nil {
			if reply, ok := handle(r); ok {
				return reply, true
			}
		}
		if r.method != "POST" || r.path != capabilityBulk {
			return manageReply{}, false
		}
		results := []map[string]any{}
		for action, items := range r.body {
			for _, raw := range items.([]any) {
				item := raw.(map[string]any)
				result := map[string]any{"user_id": item["user_id"], "capability": item["capability"], "action": action, "status": "ok", "detail": nil}
				switch answer := answers[fmt.Sprint(item["user_id"], " ", item["capability"])]; answer {
				case "":
				case "omit":
					continue
				case "other action":
					result["action"] = "remove"
				case "held_by_role", "not_directly_granted":
					result["status"], result["detail"] = "noop", answer
				case "removed, role keeps it":
					result["detail"] = "held_by_role"
				case "already_granted":
					result["status"], result["detail"] = "noop", answer
				default:
					result["status"], result["detail"] = "error", answer
				}
				results = append(results, result)
			}
		}
		return manageReply{200, nil, manageJSON(t, map[string]any{"results": results})}, true
	})
}

// Every member gets every capability in one request, members resolved first.
func TestOrgCapabilityAddSendsEveryPair(t *testing.T) {
	h := newManageHarness(t, managePersonal, capabilityAPI(t, nil, nil))
	code := h.run(t, "org", "members", "capability", "add", "@me", "ada@example.test", "--capability", "manage_billing", "--capability", "manage_sso", "--capability", "manage_billing", "--yes")
	posts := requestsTo(h, "POST", capabilityBulk)
	if code != 0 || len(posts) != 1 || len(writes(h)) != 1 {
		t.Fatal(code, h.operations(), h.stderr)
	}
	want := `{"add":[{"capability":"manage_billing","user_id":"` + memberMe + `"},{"capability":"manage_sso","user_id":"` + memberMe + `"},{"capability":"manage_billing","user_id":"` + memberAda + `"},{"capability":"manage_sso","user_id":"` + memberAda + `"}]}`
	if got := manageJSON(t, posts[0].body); got != want {
		t.Fatal(got)
	}
	// Piped, the results are a table with a header.
	lines := strings.Split(strings.TrimSpace(h.out.String()), "\n")
	if len(lines) != 5 || !strings.HasPrefix(lines[0], "member") || !strings.Contains(lines[3], "ada@example.test") || !strings.Contains(lines[3], memberAda) || !strings.HasSuffix(lines[3], "granted") {
		t.Fatal(h.out)
	}
}

// jsonText is JSON output re-encoded compactly, keys sorted.
func jsonText(t *testing.T, data []byte) string {
	t.Helper()
	var value any
	if err := json.Unmarshal(data, &value); err != nil {
		t.Fatal(err, string(data))
	}
	return manageJSON(t, value)
}

func TestOrgCapabilityChangeOutput(t *testing.T) {
	answers := map[string]string{memberAda + " manage_sso": "already_granted"}
	h := newManageHarness(t, managePersonal, capabilityAPI(t, answers, nil))
	h.d.IsTerminal = func() bool { return true }
	if code := h.run(t, "org", "members", "capability", "add", "ada@example.test", "--capability", "manage_billing", "--capability", "manage_sso", "--yes"); code != 0 {
		t.Fatal(code, h.stderr)
	}
	for _, want := range []string{"Capability", "ada@example.test", memberAda, "manage_billing", "| granted", "already granted"} {
		if !strings.Contains(h.out.String(), want) {
			t.Fatalf("missing %q in %s", want, h.out)
		}
	}
	h = newManageHarness(t, managePersonal, capabilityAPI(t, answers, nil))
	if code := h.run(t, "org", "members", "capability", "add", "ada@example.test", "--capability", "manage_sso", "--yes", "--json", "*"); code != 0 {
		t.Fatal(code, h.stderr)
	}
	var rows []map[string]any
	if err := json.Unmarshal(h.out.Bytes(), &rows); err != nil {
		t.Fatal(err, h.out)
	}
	want := []map[string]any{{"member": "ada@example.test", "user_id": memberAda, "capability": "manage_sso", "action": "add", "status": "noop", "detail": "already_granted"}}
	if fmt.Sprint(rows) != fmt.Sprint(want) {
		t.Fatal(rows)
	}
	h = newManageHarness(t, managePersonal, capabilityAPI(t, nil, nil))
	if code := h.run(t, "org", "members", "capability", "add", memberAda, "--capability", "manage_sso", "--yes", "--json", "user_id,status"); code != 0 || jsonText(t, h.out.Bytes()) != `[{"status":"ok","user_id":"`+memberAda+`"}]` {
		t.Fatal(code, h.out, h.stderr)
	}
}

// Both directions ask, listing the members; standard input needs --yes before
// anything is read.
func TestOrgCapabilityChangeAsks(t *testing.T) {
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
			h := newManageHarness(t, managePersonal, capabilityAPI(t, nil, nil))
			h.d.In = strings.NewReader(tt.input)
			code := h.run(t, append([]string{"org", "members", "capability", action, "ada@example.test", "--capability", "manage_billing"}, tt.args...)...)
			if (code == 0) != tt.sent || len(writes(h)) != map[bool]int{true: 1, false: 0}[tt.sent] {
				t.Fatal(action, tt, code, h.operations(), h.stderr)
			}
			if len(tt.args) == 0 && !strings.Contains(h.out.String(), "manage_billing") || len(tt.args) == 0 && !strings.Contains(h.out.String(), "\n  Ada ("+memberAda+")\n") {
				t.Fatal(action, h.out)
			}
		}
		h := newManageHarness(t, managePersonal, capabilityAPI(t, nil, nil))
		h.d.In = unreadInput{t}
		if code := h.run(t, "org", "members", "capability", action, "--file", "-", "--capability", "manage_sso"); code != 2 || len(h.requests) != 0 || !strings.Contains(h.stderr.String(), "standard input needs --yes") {
			t.Fatal(action, code, h.operations(), h.stderr)
		}
		h = newManageHarness(t, managePersonal, capabilityAPI(t, nil, nil))
		h.d.In = strings.NewReader(memberAda + "\n# a comment\n")
		if code := h.run(t, "org", "members", "capability", action, "--file", "-", "--capability", "manage_sso", "--yes"); code != 0 || len(requestsTo(h, "POST", capabilityBulk)) != 1 {
			t.Fatal(action, code, h.operations(), h.stderr)
		}
	}
	// With JSON the question stays off standard output.
	h := newManageHarness(t, managePersonal, capabilityAPI(t, nil, nil))
	h.d.In = strings.NewReader("y\n")
	if code := h.run(t, "org", "members", "capability", "remove", memberAda, "--capability", "manage_sso", "--json", "status"); code != 0 || jsonText(t, h.out.Bytes()) != `[{"status":"ok"}]` || !strings.Contains(h.stderr.String(), "Remove them?") {
		t.Fatal(code, h.out, h.stderr)
	}
}

func TestOrgCapabilityChangeRefusesBeforeAnyRequest(t *testing.T) {
	for _, tt := range []struct {
		args []string
		want string
	}{
		{[]string{"add", memberAda}, "Pass --capability with manage_billing, manage_ci_installations, manage_sso or manage_audit_exports"},
		{[]string{"add", memberAda, "--capability", "manage_api_keys"}, "'manage_api_keys' is not one of"},
		{[]string{"add", "--capability", "manage_sso"}, "Pass at least one MEMBER, or --file."},
		{[]string{"remove", "Ada", "--capability", "manage_sso"}, "never by display name"},
		{[]string{"add", memberAda, "--capability", "manage_sso", "--json", "nope"}, "nope"},
	} {
		h := newManageHarness(t, managePersonal, capabilityAPI(t, nil, nil))
		if code := h.run(t, append([]string{"org", "members", "capability"}, tt.args...)...); code == 0 || len(h.requests) != 0 || !strings.Contains(h.stderr.String(), tt.want) {
			t.Fatal(tt.args, code, h.operations(), h.stderr)
		}
	}
}

// Every pair's result is printed; a refusal or an untrusted result fails the
// command, and only an unknown outcome adds the check.
func TestOrgCapabilityBatchResults(t *testing.T) {
	for _, tt := range []struct {
		name    string
		answers map[string]string
		code    int
		out     []string
		err     string
	}{
		{"mixed", map[string]string{memberMe + " manage_sso": "capability_not_held", memberAda + " manage_sso": "already_granted"}, 1, []string{"refused: you can grant or remove only a capability you hold yourself", "already granted", "granted"}, "Error: Not every capability was changed: 2 changed, 1 already in place, 1 refused."},
		{"missing", map[string]string{memberAda + " manage_sso": "omit"}, 1, []string{"unknown: the API returned no result for this capability"}, capabilityCheck + "USER-ID" + directGrants + " before retrying. Run it for each member."},
		{"other action", map[string]string{memberAda + " manage_sso": "other action"}, 1, []string{"unknown: the API returned a result for another action"}, "with an unknown outcome"},
		{"unknown refusal", map[string]string{memberAda + " manage_sso": "new_reason"}, 1, []string{"refused: new_reason"}, "1 refused"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			h := newManageHarness(t, managePersonal, capabilityAPI(t, tt.answers, nil))
			code := h.run(t, "org", "members", "capability", "add", "@me", memberAda, "--capability", "manage_sso", "--capability", "manage_billing", "--yes")
			if code != tt.code || !strings.Contains(h.stderr.String(), tt.err) {
				t.Fatal(code, h.stderr)
			}
			for _, want := range tt.out {
				if !strings.Contains(h.out.String(), want) {
					t.Fatalf("missing %q in %s", want, h.out)
				}
			}
		})
	}
	// A result for a pair the request did not name is not success either.
	h := newManageHarness(t, managePersonal, capabilityAPI(t, nil, func(r manageRequest) (manageReply, bool) {
		if r.path != capabilityBulk {
			return manageReply{}, false
		}
		return manageReply{200, nil, manageJSON(t, map[string]any{"results": []map[string]any{
			{"user_id": memberAda, "capability": "manage_sso", "action": "add", "status": "ok", "detail": nil},
			{"user_id": memberBob, "capability": "manage_sso", "action": "add", "status": "ok", "detail": nil},
		}})}, true
	}))
	if code := h.run(t, "org", "members", "capability", "add", memberAda, "--capability", "manage_sso", "--yes"); code != 1 || !strings.Contains(h.stderr.String(), "The API answered for 1 capability(s) this command did not request.") || !strings.Contains(h.stderr.String(), capabilityCheck+memberAda+directGrants+" before retrying.") {
		t.Fatal(code, h.stderr)
	}
}

// A removal that finds no direct grant succeeds and says so; one whose role
// still gives the capability says that too.
func TestOrgCapabilityRemoveReportsWhatStays(t *testing.T) {
	answers := map[string]string{memberAda + " manage_billing": "not_directly_granted", memberAda + " manage_sso": "held_by_role", memberAda + " manage_audit_exports": "removed, role keeps it"}
	h := newManageHarness(t, managePersonal, capabilityAPI(t, answers, nil))
	code := h.run(t, "org", "members", "capability", "remove", memberAda, "--capability", "manage_billing", "--capability", "manage_sso", "--capability", "manage_audit_exports", "--capability", "manage_ci_installations", "--yes")
	if code != 0 {
		t.Fatal(code, h.stderr)
	}
	for _, want := range []string{"manage_billing\tnot granted directly\n", "manage_sso\tnot granted directly; their role still gives it\n", "manage_audit_exports\tremoved; their role still gives it\n", "manage_ci_installations\tremoved\n"} {
		if !strings.Contains(h.out.String(), want) {
			t.Fatalf("missing %q in %q", want, h.out)
		}
	}
	if !strings.Contains(h.stderr.String(), "3 of these were not granted directly, or the member's role also gives them") || !strings.Contains(h.stderr.String(), "`avr org members access MEMBER"+directGrants+" lists a member's direct grants.") {
		t.Fatal(h.stderr)
	}
}

// A refusal says nothing changed; a lost or unreadable answer says the
// outcome is unknown and how to check it.
func TestOrgCapabilityWriteFailures(t *testing.T) {
	check := capabilityCheck + memberAda + directGrants + " before retrying."
	for _, tt := range []struct {
		name  string
		reply manageReply
		code  int
		want  []string
		not   string
	}{
		{"unavailable", manageReply{404, nil, `{"detail":"Capability delegation is unavailable"}`}, 1, []string{"Nothing changed.", "Changing organization capabilities is not available with this credential, organization or server. " + delegationNote}, "unknown"},
		{"sign in again", manageReply{403, http.Header{"X-Reauthentication-Required": {"true"}}, `{"detail":"Recent authentication required"}`}, 4, []string{"recent sign-in to add organization capabilities", "Nothing changed."}, "unknown"},
		{"not an administrator", manageReply{403, nil, `{"detail":"Active root administrator with the requested capabilities required"}`}, 1, []string{"Active root administrator", "Nothing changed."}, "unknown"},
		{"busy", manageReply{409, http.Header{"Retry-After": {"2"}}, `{"detail":"Management authorization is busy; retry the request"}`}, 1, []string{"Nothing changed.", "Member management is busy; the request is safe to retry. Retry in 2s."}, "unknown"},
		{"too many", manageReply{422, nil, `{"detail":"too many items"}`}, 1, []string{"too many items", "Nothing changed."}, "unknown"},
		{"lost", manageReply{502, nil, `{}`}, 1, []string{"The outcome is unknown. " + check}, "Nothing changed"},
		{"unreadable", manageReply{200, nil, `not json`}, 1, []string{"The outcome is unknown. " + check}, "Nothing changed"},
		{"no results", manageReply{200, nil, `{}`}, 1, []string{"expected results", "The outcome is unknown. " + check}, "Nothing changed"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			h := newManageHarness(t, managePersonal, capabilityAPI(t, nil, func(r manageRequest) (manageReply, bool) {
				return tt.reply, r.path == capabilityBulk
			}))
			code := h.run(t, "org", "members", "capability", "add", memberAda, "--capability", "manage_sso", "--yes")
			if code != tt.code || len(writes(h)) != 1 || strings.Contains(h.out.String()+h.stderr.String(), tt.not) {
				t.Fatal(code, h.operations(), h.out, h.stderr)
			}
			for _, want := range tt.want {
				if !strings.Contains(h.stderr.String(), want) {
					t.Fatalf("missing %q in %s", want, h.stderr)
				}
			}
		})
	}
}

// The API decides whether a token may change capabilities; avr warns first.
func TestOrgCapabilityWarnsBeforeSendingAToken(t *testing.T) {
	h := newManageHarness(t, serviceTokenFixture, capabilityAPI(t, nil, nil))
	if code := h.run(t, "org", "members", "capability", "add", memberAda, "--capability", "manage_sso", "--yes"); code != 0 || len(requestsTo(h, "POST", capabilityBulk)) != 1 {
		t.Fatal(code, h.operations(), h.stderr)
	}
	if warning := "Warning: Organization capabilities are managed with a signed-in account; the API may refuse this service token.\n"; !strings.HasPrefix(h.stderr.String(), warning) {
		t.Fatal(h.stderr)
	}
}

func TestAPIContractCapability(t *testing.T) {
	document := loadContractDocument(t)
	const org = "/orgs/{org_id}"
	for _, tc := range []struct {
		args       string
		operations []string
	}{
		{"org members capability add " + memberAda + " --capability manage_sso --yes", []string{"POST " + org + "/capability-grants/bulk"}},
		{"org members capability remove @me ada@example.test --capability manage_billing --yes", []string{"GET /users/me", "POST " + org + "/member-lookups", "POST " + org + "/capability-grants/bulk"}},
	} {
		t.Run(tc.args, func(t *testing.T) {
			api := capabilityAPI(t, nil, nil)
			h, operations := contractHarness(t, document, api)
			if code := h.run(t, strings.Fields(tc.args)...); code != 0 || !slices.Equal(*operations, tc.operations) {
				t.Fatalf("code=%d operations=%v: %s", code, *operations, h.stderr)
			}
		})
	}
}

// More pairs than one change takes are refused before any lookup or prompt.
func TestOrgCapabilityChangeRefusesTooManyPairs(t *testing.T) {
	args := []string{"org", "members", "capability", "add", "--capability", "manage_sso", "--capability", "manage_billing", "--yes"}
	for i := range 126 {
		args = append(args, fmt.Sprintf("usr-%032x", i+1))
	}
	h := newManageHarness(t, managePersonal, capabilityAPI(t, nil, nil))
	want := "One change takes at most 250 member and capability pairs; 126 member(s) with 2 capability(s) make 252."
	if code := h.run(t, args...); code != 2 || len(h.requests) != 0 || !strings.Contains(h.stderr.String(), want) {
		t.Fatal(code, h.operations(), h.stderr)
	}
	// 125 members with the same two capabilities fit.
	h = newManageHarness(t, managePersonal, capabilityAPI(t, nil, nil))
	if code := h.run(t, args[:len(args)-1]...); code != 0 || len(requestsTo(h, "POST", capabilityBulk)) != 1 {
		t.Fatal(code, h.operations(), h.stderr)
	}
}

// A suspended account is refused a grant but loses a capability like any
// member, so only a refused grant names suspension.
func TestOrgCapabilityRefusalOfAnInactiveMember(t *testing.T) {
	for action, want := range map[string]string{
		"add":    "refused: not an active member of the organization, or their account is suspended\n",
		"remove": "refused: not an active member of the organization\n",
	} {
		h := newManageHarness(t, managePersonal, capabilityAPI(t, map[string]string{memberAda + " manage_sso": "not_active_org_member"}, nil))
		if code := h.run(t, "org", "members", "capability", action, memberAda, "--capability", "manage_sso", "--yes"); code != 1 || !strings.Contains(h.out.String(), want) {
			t.Fatal(action, code, h.out, h.stderr)
		}
	}
}

// A member named twice, as by ID and @me, counts once toward the limit.
func TestOrgCapabilityCountsAMemberNamedTwiceOnce(t *testing.T) {
	args := []string{"org", "members", "capability", "add", "--capability", "manage_sso", "--capability", "manage_billing", "--yes", memberMe, "@me"}
	for i := range 124 {
		args = append(args, fmt.Sprintf("usr-%032x", i+1))
	}
	h := newManageHarness(t, managePersonal, capabilityAPI(t, nil, nil))
	if code := h.run(t, args...); code != 0 {
		t.Fatal(code, h.stderr)
	}
	posts := requestsTo(h, "POST", capabilityBulk)
	if len(posts) != 1 || len(posts[0].body["add"].([]any)) != 250 {
		t.Fatal(h.operations())
	}
	// One more person is refused once the members are resolved, before the
	// write.
	h = newManageHarness(t, managePersonal, capabilityAPI(t, nil, nil))
	want := "One change takes at most 250 member and capability pairs; 126 member(s) with 2 capability(s) make 252."
	if code := h.run(t, append(args, "ada@example.test")...); code != 2 || len(writes(h)) != 0 || !strings.Contains(h.stderr.String(), want) {
		t.Fatal(code, h.operations(), h.stderr)
	}
}
