package commands

import (
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/avrea-com/cli/config"
)

const (
	memberAdaRoute   = orgMembers + "/" + memberAda
	invitationsPath  = "/orgs/" + inspectionOrg + "/invitations"
	collaboratorPath = "/orgs/" + inspectionOrg + "/github-collaborators"
	receivedPath     = "/users/me/invitations"
	invitationA      = "oin-" + "019a0000000070008000000000000041"
	invitationB      = "oin-" + "019a0000000070008000000000000042"
	otherOrg         = "org-" + "019a0000000070008000000000000043"
	// The secret that answers an invitation, which no output may carry.
	invitationSecret = "fixture-invitation-secret"
	membersCheck     = "Check it with `avr org members --org " + inspectionOrg + "` before retrying. " + memberAda
	invitationsCheck = "Check it with `avr org invitation list --org " + inspectionOrg + "` before retrying."
)

func memberRow(id, name, role, state string) map[string]any {
	return map[string]any{"user_id": id, "name": name, "role": role, "state": state, "avatar_url": nil, "joined_at": "2026-11-01T10:00:00Z"}
}

func invitationRow(id, email, role, status string) map[string]any {
	return map[string]any{"invitation_id": id, "organization_id": inspectionOrg, "invited_email": email, "invited_github_username": nil, "inviter_user_id": memberMe,
		"role": role, "source": "direct", "status": status, "accepted_by_user_id": nil, "created_at": "2026-11-20T10:00:00Z", "expires_at": "2026-11-27T10:00:00Z"}
}

func received(id, organization, slug, name string) map[string]any {
	return map[string]any{"invitation_id": id, "organization_id": organization, "organization_name": name, "organization_slug": slug, "role": "user", "source": "direct",
		"inviter_user_id": memberBob, "invited_email": "me@example.test", "invited_github_username": nil, "token": invitationSecret, "created_at": "2026-11-20T10:00:00Z", "expires_at": "2026-11-27T10:00:00Z"}
}

func listReply(t *testing.T, rows []map[string]any) manageReply {
	t.Helper()
	return manageReply{200, nil, manageJSON(t, map[string]any{"data": append([]map[string]any{}, rows...), "pagination": map[string]any{"next_cursor": nil}})}
}

// peopleAPI answers the member list with Ada (user), Bob (admin) and an
// inactive member, and the lookup of Ada's address with the same row, beside
// what governanceAPI answers; handle goes first.
func peopleAPI(t *testing.T, handle func(manageRequest) (manageReply, bool)) func(manageRequest) manageReply {
	t.Helper()
	members := []map[string]any{memberRow(memberAda, "Ada", "user", "ACTIVE"), memberRow(memberBob, "Bob", "admin", "ACTIVE"), memberRow(memberMe, "Gone", "user", "INACTIVE")}
	return governanceAPI(t, func(r manageRequest) (manageReply, bool) {
		if handle != nil {
			if reply, ok := handle(r); ok {
				return reply, true
			}
		}
		switch {
		case r.method == "GET" && r.path == orgMembers:
			return listReply(t, members), true
		case r.method == "POST" && r.path == memberLookups && r.body["email"] == "ada@example.test":
			return listReply(t, members[:1]), true
		case r.method == "PATCH" && r.path == memberAdaRoute:
			return manageReply{200, nil, manageJSON(t, map[string]any{"data": memberRow(memberAda, "Ada", fieldText(r.body, "role"), "ACTIVE")})}, true
		case r.method == "DELETE" && r.path == memberAdaRoute:
			return manageReply{200, nil, `{"data":null}`}, true
		}
		return manageReply{}, false
	})
}

func TestOrgMembersEditAsksThenSendsTheRole(t *testing.T) {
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
		h := newManageHarness(t, managePersonal, peopleAPI(t, nil))
		h.d.In = strings.NewReader(tt.input)
		code := h.run(t, append([]string{"org", "members", "edit", "ada@example.test", "--role", "admin"}, tt.args...)...)
		sent := requestsTo(h, "PATCH", memberAdaRoute)
		if (tt.sent && len(sent) != 1) || (!tt.sent && len(writes(h)) != 0) || (code == 0) != tt.sent {
			t.Fatal(tt, code, h.operations(), h.stderr)
		}
		if tt.sent && (fmt.Sprint(sent[0].body) != "map[role:admin]" || !strings.Contains(h.out.String(), "Changed the role of Ada ("+memberAda+") from user to admin.")) {
			t.Fatal(sent[0].body, h.out)
		}
		if len(tt.args) == 0 && !strings.Contains(h.out.String(), "Change the role of Ada ("+memberAda+") from user to admin? [y/N]") {
			t.Fatal(h.out)
		}
	}
}

// A role already in place is a success without a write, and JSON keeps the
// question off standard output.
func TestOrgMembersEditReportsTheChange(t *testing.T) {
	h := newManageHarness(t, managePersonal, peopleAPI(t, nil))
	if code := h.run(t, "org", "members", "edit", memberBob, "--role", "admin"); code != 0 || len(writes(h)) != 0 || !strings.Contains(h.out.String(), "Bob ("+memberBob+") already has the role admin; nothing changed.") {
		t.Fatal(code, h.operations(), h.out, h.stderr)
	}
	h = newManageHarness(t, managePersonal, peopleAPI(t, nil))
	h.d.In = strings.NewReader("y\n")
	if code := h.run(t, "org", "members", "edit", memberAda, "--role", "billing_admin", "--json", "*"); code != 0 {
		t.Fatal(code, h.stderr)
	}
	var record map[string]any
	if err := json.Unmarshal(h.out.Bytes(), &record); err != nil {
		t.Fatal(err, h.out)
	}
	want := map[string]any{"user_id": memberAda, "name": "Ada", "role": "billing_admin", "previous_role": "user", "state": "ACTIVE", "joined_at": "2026-11-01T10:00:00Z", "changed": true}
	if fmt.Sprint(record) != fmt.Sprint(want) || !strings.Contains(h.stderr.String(), "from user to billing_admin?") {
		t.Fatal(record, h.stderr)
	}
}

func TestOrgMembersChangesRefuseBeforeAnyRequest(t *testing.T) {
	for _, tt := range []struct {
		args []string
		want string
	}{
		{[]string{"edit", "@me", "--role", "admin"}, "You cannot change your own role. Another administrator does that."},
		{[]string{"edit", "Ada", "--role", "admin"}, "never by display name"},
		{[]string{"edit", memberAda}, "Pass --role with the member's new role: user, billing_admin or admin."},
		{[]string{"edit", memberAda, "--role", "owner"}, "'owner' is not one of user, billing_admin, admin"},
		{[]string{"remove", "@me", "--yes"}, "You cannot remove yourself from the organization."},
		{[]string{"remove", "usr-short", "--yes"}, "is not a user ID"},
	} {
		h := newManageHarness(t, managePersonal, peopleAPI(t, nil))
		if code := h.run(t, append([]string{"org", "members"}, tt.args...)...); code != 2 || len(h.requests) != 0 || !strings.Contains(h.stderr.String(), tt.want) {
			t.Fatal(tt.args, code, h.operations(), h.stderr)
		}
	}
}

// A refused MEMBER offers @me only to a command that takes it: a change to a
// member never acts on the caller, while a group member change and an access
// explanation do.
func TestMemberRefusalsOfferOnlyTheFormsTheCommandTakes(t *testing.T) {
	for _, tt := range []struct {
		args []string
		want string
	}{
		{[]string{"org", "members", "edit", "Ada", "--role", "admin"}, "'Ada' is not a user ID or an email address."},
		{[]string{"org", "members", "remove", " ", "--yes"}, "expected a user ID (usr-...) or an email address."},
		{[]string{"group", "member", "add", "Acme/Platform", "Ada"}, "'Ada' is not a user ID, @me or an email address."},
		{[]string{"group", "member", "remove", "Acme/Platform", " ", "--yes"}, "expected a user ID (usr-...), @me or an email address."},
		{[]string{"org", "members", "access", " "}, "expected a user ID (usr-...), @me or an email address."},
	} {
		h := newManageHarness(t, managePersonal, peopleAPI(t, nil))
		if code := h.run(t, tt.args...); code != 2 || len(h.requests) != 0 || !strings.Contains(h.stderr.String(), tt.want) {
			t.Error(tt.args, code, h.operations(), h.stderr)
		}
	}
}

// Someone who is not an active member the caller can see has no eligible
// match, and a state is named only when the API reports one.
func TestOrgMembersChangesNeedAnActiveMember(t *testing.T) {
	unlisted := "usr-" + "019a00000000700080000000000000ee"
	for _, action := range [][]string{{"edit", "--role", "admin"}, {"remove"}} {
		for id, want := range map[string]string{
			unlisted: "No active member you can see has the user ID " + unlisted,
			memberMe: memberMe + " is not an active member of the organization: the API reports the state INACTIVE.",
		} {
			h := newManageHarness(t, managePersonal, peopleAPI(t, nil))
			args := append([]string{"org", "members", action[0], id, "--yes"}, action[1:]...)
			if code := h.run(t, args...); code != 1 || len(writes(h)) != 0 || !strings.Contains(h.stderr.String(), want) {
				t.Fatal(args, code, h.operations(), h.stderr)
			}
		}
	}
}

func TestOrgMembersRemoveAsksFirst(t *testing.T) {
	for _, tt := range []struct {
		input string
		args  []string
		sent  bool
	}{
		{"", nil, false},
		{"n\n", nil, false},
		{"y\n", nil, true},
		{"", []string{"--yes", "--json", "*"}, true},
	} {
		h := newManageHarness(t, managePersonal, peopleAPI(t, nil))
		h.d.In = strings.NewReader(tt.input)
		code := h.run(t, append([]string{"org", "members", "remove", memberAda}, tt.args...)...)
		if sent := len(writes(h)); (tt.sent && (sent != 1 || len(requestsTo(h, "DELETE", memberAdaRoute)) != 1)) || (!tt.sent && sent != 0) || (code == 0) != tt.sent {
			t.Fatal(tt, code, h.operations(), h.stderr)
		}
		switch {
		case len(tt.args) > 0:
			var record map[string]any
			if err := json.Unmarshal(h.out.Bytes(), &record); err != nil || fmt.Sprint(record) != fmt.Sprint(map[string]any{"user_id": memberAda, "name": "Ada", "role": "user", "removed": true}) {
				t.Fatal(err, h.out)
			}
		case !strings.Contains(h.out.String(), "Remove Ada ("+memberAda+") from the organization? They lose their access to it"):
			t.Fatal(h.out)
		case tt.sent && !strings.Contains(h.out.String(), "Removed Ada ("+memberAda+") from the organization."):
			t.Fatal(h.out)
		}
	}
}

// A refusal says nothing changed; an answer that was lost, unreadable or for
// another member says the outcome is unknown and how to check it.
func TestOrgMembersWriteFailures(t *testing.T) {
	// An answer that is the confirmed record with one field changed, so each
	// row fails only on the field it changes.
	answer := func(id, role string) manageReply {
		return manageReply{200, nil, manageJSON(t, map[string]any{"data": memberRow(id, "Ada", role, "ACTIVE")})}
	}
	for _, tt := range []struct {
		name  string
		args  []string
		reply manageReply
		code  int
		want  []string
		not   string
	}{
		{"last admin", []string{"edit", memberAda, "--role", "admin"}, manageReply{400, nil, `{"detail":"Cannot demote the last eligible admin"}`}, 1, []string{"Cannot demote the last eligible admin", "Nothing changed."}, "unknown"},
		{"sign in again", []string{"edit", memberAda, "--role", "admin"}, manageReply{403, http.Header{"X-Reauthentication-Required": {"true"}}, `{"detail":"Recent authentication required"}`}, 4, []string{"recent sign-in to change the member's role", "Nothing changed."}, "unknown"},
		{"edit target disappeared", []string{"edit", memberAda, "--role", "admin"}, manageReply{404, nil, `{"detail":"Member not found"}`}, 1, []string{"The outcome is unknown.", membersCheck}, "Nothing changed."},

		{"edit lost", []string{"edit", memberAda, "--role", "admin"}, manageReply{502, nil, `{}`}, 1, []string{"The outcome is unknown. " + membersCheck}, "Nothing changed"},
		{"edit other role", []string{"edit", memberAda, "--role", "admin"}, answer(memberAda, "user"), 1, []string{"The API answered for another member or role", "The outcome is unknown. " + membersCheck}, "Nothing changed"},
		{"edit other member", []string{"edit", memberAda, "--role", "admin"}, answer(memberBob, "admin"), 1, []string{"The API answered for another member or role", "The outcome is unknown. " + membersCheck}, "Nothing changed"},
		{"remove gone", []string{"remove", memberAda}, manageReply{404, nil, `{"detail":"Member not found"}`}, 1, []string{"Nothing changed.", "The member may already be removed, or may be hidden from you."}, "unknown"},
		{"edit busy", []string{"edit", memberAda, "--role", "admin"}, manageReply{409, http.Header{"Retry-After": {"2"}}, `{"detail":"Management is busy; retry the request"}`}, 1, []string{"Nothing changed.", "Member management is busy; the request is safe to retry. Retry in 2s."}, "holds the group"},
		{"remove busy", []string{"remove", memberAda}, manageReply{409, http.Header{"Retry-After": {"2"}}, `{"detail":"Management is busy; retry the request"}`}, 1, []string{"Nothing changed.", "Member management is busy; the request is safe to retry."}, "holds the group"},
		{"remove lost", []string{"remove", memberAda}, manageReply{502, nil, `{}`}, 1, []string{"The outcome is unknown. " + membersCheck + " is no longer listed once removed."}, "Nothing changed"},
		{"remove unconfirmed", []string{"remove", memberAda}, manageReply{200, nil, `{}`}, 1, []string{"The API did not confirm the removal", "The outcome is unknown. " + membersCheck}, "Removed"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			h := newManageHarness(t, managePersonal, peopleAPI(t, func(r manageRequest) (manageReply, bool) {
				return tt.reply, r.path == memberAdaRoute
			}))
			code := h.run(t, append(append([]string{"org", "members"}, tt.args...), "--yes")...)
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

// A member named by address is checked by user ID after a change of unknown
// outcome: the member list shows no addresses.
func TestOrgMemberChangeOfUnknownOutcomeNamesTheUserID(t *testing.T) {
	for _, tt := range []struct {
		args   []string
		expect string
	}{
		{[]string{"edit", "ada@example.test", "--role", "admin"}, " has the role admin once the change is made."},
		{[]string{"remove", "ada@example.test"}, " is no longer listed once removed."},
	} {
		h := newManageHarness(t, managePersonal, peopleAPI(t, func(r manageRequest) (manageReply, bool) {
			return manageReply{502, nil, `{}`}, r.path == memberAdaRoute
		}))
		if code := h.run(t, append(append([]string{"org", "members"}, tt.args...), "--yes")...); code != 1 || !strings.Contains(h.stderr.String(), membersCheck+tt.expect) {
			t.Fatal(tt.args, code, h.stderr)
		}
	}
}

// The API decides whether a token may manage people; avr warns first.
func TestOrgPeopleCommandsWarnBeforeSendingAToken(t *testing.T) {
	var h *manageHarness
	var before string
	h = newManageHarness(t, serviceTokenFixture, func(r manageRequest) manageReply {
		if len(h.requests) == 1 {
			before = h.stderr.String()
		}
		// The API answers a read a service token may not make as if the
		// route were absent.
		return manageReply{404, nil, `{"detail":"Not Found"}`}
	})
	if code := h.run(t, "org", "invitation", "list", "--org", inspectionOrg); code == 0 || len(h.requests) == 0 {
		t.Fatal(code, h.operations(), h.stderr)
	}
	if warning := "Warning: invitations are managed with a signed-in account; the API may refuse this service token.\n"; before != warning {
		t.Fatalf("standard error before the first request: %q", before)
	}
}

// invitationAPI answers the invitation routes: the listing, a create that
// echoes its request, revoke and resend of invitationA, and collaborators.
func invitationAPI(t *testing.T, handle func(manageRequest) (manageReply, bool)) func(manageRequest) manageReply {
	t.Helper()
	listed := []map[string]any{invitationRow(invitationA, "ada@example.test", "user", "PENDING"), invitationRow(invitationB, "old@example.test", "admin", "ACCEPTED")}
	return governanceAPI(t, func(r manageRequest) (manageReply, bool) {
		if handle != nil {
			if reply, ok := handle(r); ok {
				return reply, true
			}
		}
		record := func(row map[string]any) (manageReply, bool) {
			return manageReply{200, nil, manageJSON(t, map[string]any{"data": row})}, true
		}
		switch {
		case r.method == "GET" && r.path == invitationsPath:
			return listReply(t, listed), true
		case r.method == "POST" && r.path == invitationsPath:
			row := invitationRow(invitationA, "", fieldText(r.body, "role"), "PENDING")
			row["invited_email"], row["invited_github_username"] = r.body["email"], r.body["github_username"]
			return record(row)
		case r.method == "DELETE" && r.path == invitationsPath+"/"+invitationA:
			return record(invitationRow(invitationA, "ada@example.test", "user", "REVOKED"))
		case r.method == "POST" && r.path == invitationsPath+"/"+invitationA+"/resend":
			return record(invitationRow(invitationA, "ada@example.test", "user", "PENDING"))
		}
		return manageReply{}, false
	})
}

func TestOrgInvitationCreateSendsTheInvitee(t *testing.T) {
	for _, tt := range []struct {
		args []string
		body map[string]any
		want string
	}{
		{[]string{"--email", " ada@example.test "}, map[string]any{"email": "ada@example.test", "role": "user"}, "Invited ada@example.test as user. Invitation " + invitationA + " expires "},
		{[]string{"--github-username", "@octocat", "--role", "billing_admin", "--yes"}, map[string]any{"github_username": "octocat", "role": "billing_admin"}, "Invited @octocat as billing_admin."},
		{[]string{"--github-username", "octocat", "--github-user-id", "583231", "--role", "admin", "--yes"}, map[string]any{"github_username": "octocat", "github_user_id": "583231", "role": "admin"}, "Invited @octocat as admin."},
	} {
		h := newManageHarness(t, managePersonal, invitationAPI(t, nil))
		if code := h.run(t, append([]string{"org", "invitation", "create"}, tt.args...)...); code != 0 {
			t.Fatal(tt.args, code, h.stderr)
		}
		// The body is compared with its JSON types: a GitHub account ID is a
		// string, which a number that prints the same is not.
		if sent := requestsTo(h, "POST", invitationsPath); len(writes(h)) != 1 || len(sent) != 1 || !reflect.DeepEqual(sent[0].body, tt.body) || !strings.Contains(h.out.String(), tt.want) {
			t.Fatal(tt.args, h.operations(), h.out)
		}
	}
}

// A status is read without regard to case everywhere, so an answer in
// another case does not turn a written invitation or a recorded decline into
// an unknown outcome.
func TestOrgInvitationWritesReadTheStatusInAnyCase(t *testing.T) {
	created := newManageHarness(t, managePersonal, invitationAPI(t, func(r manageRequest) (manageReply, bool) {
		row := invitationRow(invitationA, "ada@example.test", "user", "pending")
		return manageReply{200, nil, manageJSON(t, map[string]any{"data": row})}, r.method == "POST" && r.path == invitationsPath
	}))
	if code := created.run(t, "org", "invitation", "create", "--email", "ada@example.test"); code != 0 || !strings.Contains(created.out.String(), "Invited ada@example.test as user.") {
		t.Fatal(code, created.out, created.stderr)
	}
	rows := []map[string]any{received(invitationA, otherOrg, "acme", "Acme")}
	reply := manageJSON(t, map[string]any{"data": map[string]any{"invitation_id": invitationA, "organization_id": otherOrg, "status": "declined"}})
	declined := newInviteeHarness(t, receivedAPI(t, rows, func(r manageRequest) (manageReply, bool) {
		return manageReply{200, nil, reply}, r.method == "POST"
	}))
	if code := declined.run(t, "org", "invitation", "decline", "acme", "--yes"); code != 0 || strings.Contains(declined.stderr.String(), "unknown") {
		t.Fatal(code, declined.out, declined.stderr)
	}
}

// Every role above user is asked about before the invitation is sent, as a
// change of a member's role is; a user invitation is sent without asking.
func TestOrgInvitationCreateAsksBeforeInvitingAboveUser(t *testing.T) {
	for role, question := range map[string]string{
		"admin":         "Invite ada@example.test as an administrator? A new member gets full control of the organization. [y/N]",
		"billing_admin": "Invite ada@example.test as a billing administrator? A new member can manage the organization's billing, invoices and payment methods. [y/N]",
	} {
		for input, sent := range map[string]bool{"": false, "n\n": false, "y\n": true} {
			h := newManageHarness(t, managePersonal, invitationAPI(t, nil))
			h.d.In = strings.NewReader(input)
			code := h.run(t, "org", "invitation", "create", "--email", "ada@example.test", "--role", role)
			if n := len(writes(h)); (sent && n != 1) || (!sent && n != 0) || (code == 0) != sent || !strings.Contains(h.out.String(), question) {
				t.Error(role, input, code, h.operations(), h.out, h.stderr)
			}
		}
	}
	h := newManageHarness(t, managePersonal, invitationAPI(t, nil))
	if code := h.run(t, "org", "invitation", "create", "--email", "ada@example.test"); code != 0 || len(writes(h)) != 1 || strings.Contains(h.out.String(), "[y/N]") {
		t.Error(code, h.operations(), h.out, h.stderr)
	}
}

func TestOrgInvitationCommandsRefuseBeforeAnyRequest(t *testing.T) {
	for _, tt := range []struct {
		args []string
		want string
	}{
		{[]string{"create"}, "Pass one of --email or --github-username"},
		{[]string{"create", "--email", "a@example.test", "--github-username", "octocat"}, "Pass one of --email or --github-username"},
		{[]string{"create", "--email", "a@example.test", "--github-user-id", "5"}, "--github-user-id goes with --github-username."},
		{[]string{"create", "--github-username", "octocat", "--github-user-id", "octo"}, "is not a GitHub account ID"},
		{[]string{"create", "--email", "not an address"}, "is not an email address"},
		{[]string{"create", "--email", "a@example.test", "--role", "owner"}, "'owner' is not one of user, billing_admin, admin"},
		{[]string{"revoke", "ada@example.test", "--yes"}, "is not an invitation ID"},
		{[]string{"resend", "oin-short"}, "is not an invitation ID"},
		{[]string{"list", "--status", "expired"}, "'expired' is not one of pending, accepted, revoked, declined"},
		{[]string{"collaborators", "--order", "name"}, "'name' is not one of login.asc, repository_count.desc"},
		{[]string{"collaborators", "--limit", "0"}, "--limit must be at least 1."},
		{[]string{"collaborators", "--search", strings.Repeat("a", 65)}, "expected 1 to 64 characters"},
	} {
		h := newManageHarness(t, managePersonal, invitationAPI(t, nil))
		if code := h.run(t, append([]string{"org", "invitation"}, tt.args...)...); code != 2 || len(h.requests) != 0 || !strings.Contains(h.stderr.String(), tt.want) {
			t.Fatal(tt.args, code, h.operations(), h.stderr)
		}
	}
}

func TestOrgInvitationWriteFailures(t *testing.T) {
	// A mismatched answer is the record the write expects with one field
	// changed, so each row fails only on the field it changes.
	changed := func(row map[string]any, key string, value any) manageReply {
		row[key] = value
		return manageReply{200, nil, manageJSON(t, map[string]any{"data": row})}
	}
	byEmail := func(status string) map[string]any {
		return invitationRow(invitationA, "ada@example.test", "user", status)
	}
	byLogin := func() map[string]any {
		row := invitationRow(invitationA, "", "user", "PENDING")
		row["invited_email"], row["invited_github_username"] = nil, "octocat"
		return row
	}
	for _, tt := range []struct {
		name  string
		args  []string
		reply manageReply
		code  int
		want  []string
		not   string
	}{
		{"already invited", []string{"create", "--email", "ada@example.test"}, manageReply{409, nil, `{"detail":"An invitation for this email is already pending"}`}, 1, []string{"An invitation for this email is already pending", "Nothing changed."}, "unknown"},
		{"no such account", []string{"create", "--github-username", "nobody"}, manageReply{422, nil, `{"detail":"No GitHub user found with that username"}`}, 1, []string{"No GitHub user found with that username", "Nothing changed."}, "unknown"},
		{"create lost", []string{"create", "--email", "ada@example.test"}, manageReply{502, nil, `{}`}, 1, []string{"The outcome is unknown. " + invitationsCheck}, "Nothing changed"},
		{"github busy", []string{"create", "--github-username", "octocat"}, manageReply{503, http.Header{"Retry-After": {"30"}}, `{"detail":"GitHub is rate-limiting requests; please retry shortly"}`}, 1, []string{"GitHub is rate-limiting requests", "Nothing changed."}, "unknown"},
		{"create other role", []string{"create", "--email", "ada@example.test"}, changed(byEmail("PENDING"), "role", "admin"), 1, []string{"The API answered with another invitation than the one requested", "The outcome is unknown. " + invitationsCheck}, "Invited"},
		{"create other organization", []string{"create", "--email", "ada@example.test"}, changed(byEmail("PENDING"), "organization_id", otherOrg), 1, []string{"The API answered with another invitation than the one requested", "The outcome is unknown. " + invitationsCheck}, "Invited"},
		{"create other address", []string{"create", "--email", "ada@example.test"}, changed(byEmail("PENDING"), "invited_email", "bob@example.test"), 1, []string{"The API answered with another invitation than the one requested", "The outcome is unknown. " + invitationsCheck}, "Invited"},
		{"create revoked", []string{"create", "--email", "ada@example.test"}, changed(byEmail("PENDING"), "status", "REVOKED"), 1, []string{"The API answered with another invitation than the one requested", "The outcome is unknown. " + invitationsCheck}, "Invited"},
		{"create wrong login", []string{"create", "--github-username", "octocat"}, changed(byLogin(), "invited_github_username", "other"), 1, []string{"The API answered with another invitation than the one requested", "The outcome is unknown. " + invitationsCheck}, "Invited"},
		// An invitation by account ID may answer with a renamed login, never with none.
		{"create by account ID without login", []string{"create", "--github-username", "octocat", "--github-user-id", "583231"}, changed(byLogin(), "invited_github_username", nil), 1, []string{"The API answered with another invitation than the one requested", "The outcome is unknown. " + invitationsCheck}, "Invited"},
		{"revoke still pending", []string{"revoke", invitationA, "--yes"}, changed(byEmail("REVOKED"), "status", "PENDING"), 1, []string{"The API answered for another invitation or status", "The outcome is unknown. " + invitationsCheck}, "Revoked"},
		{"revoke other organization", []string{"revoke", invitationA, "--yes"}, changed(byEmail("REVOKED"), "organization_id", otherOrg), 1, []string{"The API answered for another invitation or status", "The outcome is unknown. " + invitationsCheck}, "Revoked"},

		{"create unreadable", []string{"create", "--email", "ada@example.test"}, manageReply{200, nil, `{"data":{}}`}, 1, []string{"The API answered without an invitation", "The outcome is unknown. " + invitationsCheck}, "Nothing changed"},
		{"revoke answered", []string{"revoke", invitationA, "--yes"}, manageReply{404, nil, `{"detail":"Invitation not found or not pending"}`}, 1, []string{"Nothing changed.", "The invitation may not exist, or is no longer pending."}, "unknown"},
		{"resend wrong org", []string{"resend", invitationA}, changed(byEmail("PENDING"), "organization_id", otherOrg), 1, []string{"The API answered for another invitation or status", "The outcome is unknown. " + invitationsCheck}, "Reinvited"},
		{"resend other", []string{"resend", invitationA}, changed(byEmail("PENDING"), "invitation_id", invitationB), 1, []string{"The API answered for another invitation or status", "The outcome is unknown. " + invitationsCheck}, "Reinvited"},
		{"resend revoked", []string{"resend", invitationA}, changed(byEmail("PENDING"), "status", "REVOKED"), 1, []string{"The API answered for another invitation or status", "The outcome is unknown. " + invitationsCheck}, "Reinvited"},

		{"revoke other", []string{"revoke", invitationA, "--yes"}, changed(byEmail("REVOKED"), "invitation_id", invitationB), 1, []string{"The API answered for another invitation or status", "The outcome is unknown. " + invitationsCheck}, "Nothing changed"},
		{"resend member", []string{"resend", invitationA}, manageReply{409, nil, `{"detail":"This person is already a member"}`}, 1, []string{"This person is already a member", "Nothing changed."}, "unknown"},
		{"revoke busy", []string{"revoke", invitationA, "--yes"}, manageReply{409, http.Header{"Retry-After": {"2"}}, `{"detail":"Management is busy; retry the request"}`}, 1, []string{"Nothing changed.", "Member management is busy; the request is safe to retry. Retry in 2s."}, "holds the group"},
		{"resend lost", []string{"resend", invitationA}, manageReply{502, nil, `{}`}, 1, []string{"The outcome is unknown. " + invitationsCheck}, "Nothing changed"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			h := newManageHarness(t, managePersonal, invitationAPI(t, func(r manageRequest) (manageReply, bool) {
				return tt.reply, r.method != "GET"
			}))
			code := h.run(t, append([]string{"org", "invitation"}, tt.args...)...)
			if code != tt.code || len(writes(h)) != 1 || strings.Contains(h.out.String()+h.stderr.String(), tt.not) {
				t.Fatal(code, h.operations(), h.stderr)
			}
			for _, want := range tt.want {
				if !strings.Contains(h.stderr.String(), want) {
					t.Fatalf("missing %q in %s", want, h.stderr)
				}
			}
		})
	}
}

func TestOrgInvitationListFiltersByStatus(t *testing.T) {
	h := newManageHarness(t, managePersonal, invitationAPI(t, nil))
	h.d.IsTerminal = func() bool { return true }
	if code := h.run(t, "org", "invitation", "list"); code != 0 || !strings.Contains(h.out.String(), "| "+invitationA) || !strings.Contains(h.out.String(), invitationB) || !strings.Contains(h.out.String(), "accepted") {
		t.Fatal(code, h.out, h.stderr)
	}
	// Off a terminal the list is tab-separated rows of the API's fields.
	h = newManageHarness(t, managePersonal, invitationAPI(t, nil))
	piped := "invitation_id\tinvited_email\tinvited_github_username\trole\tstatus\texpires_at\n" +
		invitationA + "\tada@example.test\t\tuser\tPENDING\t2026-11-27T10:00:00Z\n" +
		invitationB + "\told@example.test\t\tadmin\tACCEPTED\t2026-11-27T10:00:00Z\n"
	// A listing that fits on one page is read once.
	if code := h.run(t, "org", "invitation", "list"); code != 0 || h.out.String() != piped || !slices.Equal(h.operations(), []string{"GET " + invitationsPath}) {
		t.Fatal(code, h.operations(), h.out, h.stderr)
	}
	// With nothing to list, the rows are the header alone.
	h = newManageHarness(t, managePersonal, invitationAPI(t, nil))
	if code := h.run(t, "org", "invitation", "list", "--status", "revoked"); code != 0 || h.out.String() != "invitation_id\tinvited_email\tinvited_github_username\trole\tstatus\texpires_at\n" {
		t.Fatal(code, h.out, h.stderr)
	}
	h = newInviteeHarness(t, receivedAPI(t, nil, nil))
	if code := h.run(t, "org", "invitation", "received"); code != 0 || h.out.String() != "invitation_id\torganization_id\torganization_name\torganization_slug\trole\texpires_at\n" {
		t.Fatal(code, h.out, h.stderr)
	}
	h = newManageHarness(t, managePersonal, invitationAPI(t, nil))
	if code := h.run(t, "org", "invitation", "list", "--status", "pending", "--json", "invitation_id,status"); code != 0 {
		t.Fatal(code, h.stderr)
	}
	var rows []map[string]any
	if err := json.Unmarshal(h.out.Bytes(), &rows); err != nil || fmt.Sprint(rows) != fmt.Sprint([]map[string]any{{"invitation_id": invitationA, "status": "PENDING"}}) {
		t.Fatal(err, h.out)
	}
}

// revoke names whom the invitation is for before asking, and with --yes
// sends only the revocation, which the API refuses for an invitation that is
// not pending.
func TestOrgInvitationRevokeAsksAndResendDoesNot(t *testing.T) {
	for input, sent := range map[string]bool{"": false, "y\n": true} {
		h := newManageHarness(t, managePersonal, invitationAPI(t, nil))
		h.d.In = strings.NewReader(input)
		code := h.run(t, "org", "invitation", "revoke", invitationA)
		if n := len(writes(h)); (sent && (n != 1 || !strings.Contains(h.out.String(), "Revoked invitation "+invitationA+" for ada@example.test."))) || (!sent && n != 0) || (code == 0) != sent {
			t.Fatal(input, code, h.operations(), h.out, h.stderr)
		}
		if !strings.Contains(h.out.String(), "Revoke the invitation of ada@example.test as user ("+invitationA+")? The person can no longer accept it. [y/N]") {
			t.Fatal(input, h.out)
		}
	}
	h := newManageHarness(t, managePersonal, invitationAPI(t, nil))
	if code := h.run(t, "org", "invitation", "revoke", invitationA, "--yes"); code != 0 || fmt.Sprint(h.operations()) != "[DELETE "+invitationsPath+"/"+invitationA+"]" {
		t.Fatal(code, h.operations(), h.stderr)
	}
	h = newManageHarness(t, managePersonal, invitationAPI(t, nil))
	if code := h.run(t, "org", "invitation", "resend", invitationA); code != 0 || fmt.Sprint(writes(h)) != "[POST "+invitationsPath+"/"+invitationA+"/resend]" || !strings.Contains(h.out.String(), "Reinvited ada@example.test as user.") {
		t.Fatal(code, h.operations(), h.out, h.stderr)
	}
}

// An invitation that is unknown or no longer pending is refused before the
// question, so nobody is asked about a revocation that cannot happen.
func TestOrgInvitationRevokeRefusesWhatIsNotPending(t *testing.T) {
	unknown := "oin-" + "019a00000000700080000000000000ee"
	for invitation, want := range map[string]string{
		invitationB: "Error: Invitation " + invitationB + " is accepted, not pending, so there is nothing to revoke.",
		unknown:     "Error: The organization has no invitation " + unknown + ".\n  Hint: Run `avr org invitation list --org " + inspectionOrg + "` to see its invitations.",
	} {
		h := newManageHarness(t, managePersonal, invitationAPI(t, nil))
		h.d.In = strings.NewReader("y\n")
		if code := h.run(t, "org", "invitation", "revoke", invitation); code != 1 || len(writes(h)) != 0 || strings.Contains(h.out.String(), "[y/N]") || !strings.Contains(h.stderr.String(), want) {
			t.Error(invitation, code, h.operations(), h.out, h.stderr)
		}
	}
}

// The collaborator listing follows pages up to the limit and says on
// standard error what keeps it from being complete.
func TestOrgInvitationCollaboratorsFollowsPages(t *testing.T) {
	collaborator := func(login string) map[string]any {
		return map[string]any{"login": login, "github_user_id": "583231", "highest_permission": "write", "repository_count": 3, "pending_invitation_id": nil, "avatar_url": "https://example.test/a.png"}
	}
	api := func(linked bool) func(manageRequest) manageReply {
		return governanceAPI(t, func(r manageRequest) (manageReply, bool) {
			if r.method != "GET" || r.path != collaboratorPath {
				return manageReply{}, false
			}
			rows, next := []map[string]any{collaborator("octocat"), collaborator("octodog")}, any("page-2")
			if r.query.Get("cursor") == "page-2" {
				rows, next = []map[string]any{collaborator("octofox")}, nil
			}
			if !linked {
				rows, next = []map[string]any{}, nil
			}
			return manageReply{200, nil, manageJSON(t, map[string]any{"data": rows, "pagination": map[string]any{"next_cursor": next},
				"completeness": map[string]any{"viewer_github_linked": linked, "unsynced_repository_count": 4}})}, true
		})
	}
	h := newManageHarness(t, managePersonal, api(true))
	if code := h.run(t, "org", "invitation", "collaborators", "--search", "octo", "--order", "repository_count.desc", "--json", "login"); code != 0 {
		t.Fatal(code, h.stderr)
	}
	sent := requestsTo(h, "GET", collaboratorPath)
	if len(sent) != 2 || sent[0].query.Get("order") != "repository_count.desc" || sent[0].query.Get("search") != "octo" || sent[0].query.Get("limit") != "50" || sent[1].query.Get("limit") != "48" {
		t.Fatal(h.operations(), sent)
	}
	if out := strings.Join(strings.Fields(h.out.String()), ""); out != `[{"login":"octocat"},{"login":"octodog"},{"login":"octofox"}]` || !strings.Contains(h.stderr.String(), "4 repositories have not been read from GitHub yet") {
		t.Fatal(out, h.stderr)
	}
	h = newManageHarness(t, managePersonal, api(true))
	if code := h.run(t, "org", "invitation", "collaborators", "-L", "2"); code != 0 || len(requestsTo(h, "GET", collaboratorPath)) != 1 || !strings.Contains(h.stderr.String(), "Showing the first 2 collaborators. Raise --limit to see more.") {
		t.Fatal(code, h.operations(), h.stderr)
	}
	if h.out.String() != "login\tgithub_user_id\thighest_permission\trepository_count\tpending_invitation_id\noctocat\t583231\twrite\t3\t\noctodog\t583231\twrite\t3\t\n" {
		t.Fatal(h.out)
	}
	h = newManageHarness(t, managePersonal, api(false))
	if code := h.run(t, "org", "invitation", "collaborators"); code != 0 || h.out.String() != "login\tgithub_user_id\thighest_permission\trepository_count\tpending_invitation_id\n" || !strings.Contains(h.stderr.String(), "No GitHub account is linked to your Avrea account") {
		t.Fatal(code, h.out, h.stderr)
	}
	h = newManageHarness(t, managePersonal, api(false))
	h.d.IsTerminal = func() bool { return true }
	if code := h.run(t, "org", "invitation", "collaborators"); code != 0 || !strings.Contains(h.out.String(), "No collaborators found.") || !strings.Contains(h.stderr.String(), "No GitHub account is linked to your Avrea account") {
		t.Fatal(code, h.out, h.stderr)
	}
}

// The collaborator listing serves at most 200 rows a page, so a larger
// --limit is read in pages of at most 200 and stops once it has enough.
func TestOrgInvitationCollaboratorsAsksForAtMostTheLargestPage(t *testing.T) {
	h := newManageHarness(t, managePersonal, governanceAPI(t, func(r manageRequest) (manageReply, bool) {
		if r.method != "GET" || r.path != collaboratorPath {
			return manageReply{}, false
		}
		// The API refuses a limit outside 1 to 200 and answers a full page
		// with a cursor, as more collaborators remain.
		limit, err := strconv.Atoi(r.query.Get("limit"))
		if err != nil || limit < 1 || limit > 200 {
			return manageReply{422, nil, `{"detail":[{"loc":["query","limit"],"msg":"Input should be less than or equal to 200","type":"less_than_equal"}]}`}, true
		}
		page, next := 1, "page-2"
		if r.query.Get("cursor") == "page-2" {
			page, next = 2, "page-3"
		}
		rows := make([]map[string]any, limit)
		for i := range rows {
			rows[i] = map[string]any{"login": fmt.Sprintf("user-%d-%d", page, i), "github_user_id": strconv.Itoa(1000*page + i), "highest_permission": "write", "repository_count": 1, "pending_invitation_id": nil, "avatar_url": "https://avatars.githubusercontent.com/u/" + strconv.Itoa(1000*page+i)}
		}
		return manageReply{200, nil, manageJSON(t, map[string]any{"data": rows, "pagination": map[string]any{"next_cursor": next},
			"completeness": map[string]any{"viewer_github_linked": true, "unsynced_repository_count": 0}})}, true
	}))
	if code := h.run(t, "org", "invitation", "collaborators", "-L", "201", "--json", "login"); code != 0 {
		t.Fatal(code, h.stderr)
	}
	sent := requestsTo(h, "GET", collaboratorPath)
	if len(sent) != 2 || sent[0].query.Get("limit") != "200" || sent[0].query.Has("cursor") || sent[1].query.Get("limit") != "1" || sent[1].query.Get("cursor") != "page-2" {
		t.Fatal(h.operations(), sent)
	}
	var rows []map[string]any
	if err := json.Unmarshal(h.out.Bytes(), &rows); err != nil || len(rows) != 201 || !strings.Contains(h.stderr.String(), "Showing the first 201 collaborators. Raise --limit to see more.") {
		t.Fatal(err, len(rows), h.stderr)
	}
}

// receivedAPI answers the caller's own invitations, and accept and decline of
// a listed invitation as the API does: with the record of the invitation the
// route names when the request carries that invitation's secret, and with the
// endpoint's 404 for any other secret.
func receivedAPI(t *testing.T, rows []map[string]any, handle func(manageRequest) (manageReply, bool)) func(manageRequest) manageReply {
	t.Helper()
	refusals := map[string]string{"accept": "Invitation not found, expired, or already accepted", "decline": "Invitation not found or already processed"}
	return func(r manageRequest) manageReply {
		if handle != nil {
			if reply, ok := handle(r); ok {
				return reply
			}
		}
		if r.method == "GET" && r.path == receivedPath {
			return manageReply{200, nil, manageJSON(t, map[string]any{"data": rows})}
		}
		rest, _ := strings.CutPrefix(r.path, receivedPath+"/")
		id, action, _ := strings.Cut(rest, "/")
		i := slices.IndexFunc(rows, func(row map[string]any) bool { return row["invitation_id"] == id })
		if refusal, ok := refusals[action]; r.method == "POST" && ok && i >= 0 {
			row := rows[i]
			if r.body["token"] != row["token"] {
				return manageReply{404, nil, manageJSON(t, map[string]any{"detail": refusal})}
			}
			data := map[string]any{"invitation_id": id, "organization_id": row["organization_id"], "status": "DECLINED"}
			if action == "accept" {
				data = map[string]any{"organization_id": row["organization_id"], "name": row["organization_name"], "slug": row["organization_slug"],
					"role": row["role"], "invitation_role": row["role"], "organization_runners_enabled": true}
			}
			return manageReply{200, nil, manageJSON(t, map[string]any{"data": data})}
		}
		t.Errorf("unexpected request %s %s", r.method, r.path)
		return manageReply{599, nil, "{}"}
	}
}

// newInviteeHarness signs in an account that has no organization yet.
func newInviteeHarness(t *testing.T, handler func(manageRequest) manageReply) *manageHarness {
	t.Helper()
	h := newManageHarness(t, managePersonal, handler)
	h.d.LoadConfig = func() (config.Config, error) {
		return config.Config{Host: serviceTokenHost, Token: managePersonal}, nil
	}
	return h
}

// Invitee commands need no organization, and the secret that answers an
// invitation reaches the API and nothing else.
func TestOrgInvitationAnswersWithoutAnOrganization(t *testing.T) {
	rows := []map[string]any{received(invitationA, otherOrg, "acme", "Acme")}
	h := newInviteeHarness(t, receivedAPI(t, rows, nil))
	h.d.IsTerminal = func() bool { return true }
	if code := h.run(t, "org", "invitation", "received"); code != 0 || !strings.Contains(h.out.String(), "| Acme (acme)") {
		t.Fatal(code, h.out, h.stderr)
	}
	// With --json the whole of standard output is the record or list, with
	// every field the command documents and no secret.
	listed := map[string]any{"invitation_id": invitationA, "organization_id": otherOrg, "organization_name": "Acme", "organization_slug": "acme", "role": "user", "source": "direct",
		"inviter_user_id": memberBob, "invited_email": "me@example.test", "invited_github_username": nil, "created_at": "2026-11-20T10:00:00Z", "expires_at": "2026-11-27T10:00:00Z"}
	for _, tt := range []struct {
		args []string
		want string
		json any
	}{
		{[]string{"received"}, "invitation_id\torganization_id\torganization_name\torganization_slug\trole\texpires_at\n" + invitationA + "\t" + otherOrg + "\tAcme\tacme\tuser\t2026-11-27T10:00:00Z\n", nil},
		{[]string{"received", "--json", "*"}, "", []any{listed}},
		{[]string{"accept", "acme"}, "Joined Acme (acme) as user.\nRun `avr config set org acme` to make it your default organization.", nil},
		{[]string{"accept", invitationA, "--json", "*"}, "", map[string]any{"invitation_id": invitationA, "organization_id": otherOrg, "name": "Acme", "slug": "acme", "role": "user", "invitation_role": "user"}},
		{[]string{"decline", "ACME", "--yes"}, "Declined the invitation to Acme (acme).", nil},
		{[]string{"decline", otherOrg, "--yes", "--json", "*"}, "", map[string]any{"invitation_id": invitationA, "organization_id": otherOrg, "status": "DECLINED"}},
	} {
		h := newInviteeHarness(t, receivedAPI(t, rows, nil))
		if code := h.run(t, append([]string{"org", "invitation"}, tt.args...)...); code != 0 || !strings.Contains(h.out.String(), tt.want) {
			t.Fatal(tt.args, code, h.out, h.stderr)
		}
		if tt.json != nil {
			var got any
			if err := json.Unmarshal(h.out.Bytes(), &got); err != nil || !reflect.DeepEqual(got, tt.json) {
				t.Fatal(tt.args, err, h.out)
			}
		}
		if shown := h.out.String() + h.stderr.String(); strings.Contains(shown, invitationSecret) || strings.Contains(shown, "token") {
			t.Fatal(tt.args, shown)
		}
		if answers := slices.DeleteFunc(h.operations(), func(op string) bool { return op == "GET "+receivedPath }); tt.args[0] != "received" && len(answers) != 1 {
			t.Fatal(tt.args, h.operations())
		}
	}
}

func TestOrgInvitationAnswerNamesOneInvitation(t *testing.T) {
	rows := []map[string]any{received(invitationA, otherOrg, "acme", "Acme Inc"), received(invitationB, otherOrg, "acme", "Acme Inc")}
	for value, want := range map[string]string{
		"acme": "the value given names 2 invitations:\n    " + invitationA + "  Acme Inc (acme)\n    " + invitationB + "  Acme Inc (acme)\n  Hint: Pass the invitation ID.",
		// The organization's name, which its creator chooses, names nothing.
		"Acme Inc": "No pending invitation for you matches the value given.",
		"globex":   "No pending invitation for you matches the value given. It may have expired, been revoked or been answered already.\n  Hint: Run `avr org invitation received`",
	} {
		h := newInviteeHarness(t, receivedAPI(t, rows, nil))
		if code := h.run(t, "org", "invitation", "accept", value); code != 1 || len(writes(h)) != 0 || !strings.Contains(h.stderr.String(), want) {
			t.Fatal(value, code, h.operations(), h.stderr)
		}
	}
}

// The question, and what follows any answer to it, never shows the secret
// that answers the invitation; with --json the question goes to standard
// error.
func TestOrgInvitationDeclineAsksFirst(t *testing.T) {
	rows := []map[string]any{received(invitationA, otherOrg, "acme", "Acme")}
	for _, args := range [][]string{nil, {"--json", "*"}} {
		for input, sent := range map[string]bool{"": false, "n\n": false, "y\n": true} {
			h := newInviteeHarness(t, receivedAPI(t, rows, nil))
			h.d.In = strings.NewReader(input)
			asked := h.out
			if args != nil {
				asked = h.stderr
			}
			code := h.run(t, append([]string{"org", "invitation", "decline", "acme"}, args...)...)
			if n := len(writes(h)); (sent && n != 1) || (!sent && n != 0) || (code == 0) != sent || !strings.Contains(asked.String(), "Decline the invitation to Acme (acme)? Only a new invitation replaces it.") {
				t.Fatal(args, input, code, h.operations(), h.out, h.stderr)
			}
			if strings.Contains(h.out.String()+h.stderr.String(), invitationSecret) {
				t.Fatal(args, input, h.out, h.stderr)
			}
		}
	}
}

func TestOrgInvitationAnswerFailures(t *testing.T) {
	rows := []map[string]any{received(invitationA, otherOrg, "acme", "Acme")}
	for _, tt := range []struct {
		name  string
		args  []string
		reply manageReply
		want  []string
		not   string
	}{
		{"expired", []string{"accept", "acme"}, manageReply{404, nil, `{"detail":"Invitation not found, expired, or already accepted"}`}, []string{"Nothing changed.", "The invitation may have expired, been revoked or been answered already."}, "unknown"},
		// The API withdraws an invitation it refuses this way.
		{"sent before removal", []string{"accept", "acme"}, manageReply{409, nil, `{"detail":"The invitation predates your removal; ask an administrator for a new invitation"}`}, []string{"The invitation predates your removal", "The invitation no longer stands; ask an administrator of the organization for a new one."}, "Nothing changed"},
		// A refusal that names a retry time leaves the invitation standing.
		{"busy", []string{"accept", "acme"}, manageReply{409, http.Header{"Retry-After": {"5"}}, `{"detail":"Busy"}`}, []string{"Nothing changed.", "Member management is busy; the request is safe to retry. Retry in 5s."}, "no longer stands"},
		// A reason that repeats the secret does not carry it to the terminal.
		{"echoed secret", []string{"accept", "acme"}, manageReply{422, nil, `{"detail":"bad token ` + invitationSecret + `"}`}, []string{"bad token [hidden]", "Nothing changed."}, "unknown"},
		{"accept lost", []string{"accept", "acme"}, manageReply{502, nil, `{}`}, []string{"The outcome is unknown.", "`avr org list`", "`avr org invitation received`"}, "Nothing changed"},
		{"decline other invitation", []string{"decline", "acme", "--yes"}, manageReply{200, nil, `{"data":{"invitation_id":"` + invitationB + `","organization_id":"` + otherOrg + `","status":"DECLINED"}}`}, []string{"The API answered for another invitation", "The outcome is unknown."}, "Declined"},
		{"accept other organization", []string{"accept", "acme"}, manageReply{200, nil, `{"data":{"organization_id":"` + inspectionOrg + `","name":"Other","slug":"other","role":"user","invitation_role":"user"}}`}, []string{"The API answered for another invitation", "The outcome is unknown."}, "Joined"},
		{"decline still pending", []string{"decline", "acme", "--yes"}, manageReply{200, nil, manageJSON(t, map[string]any{"data": map[string]any{"invitation_id": invitationA, "organization_id": otherOrg, "status": "PENDING"}})}, []string{"The outcome is unknown."}, "Declined"},
		{"decline missing id", []string{"decline", "acme", "--yes"}, manageReply{200, nil, manageJSON(t, map[string]any{"data": map[string]any{"organization_id": otherOrg, "status": "DECLINED"}})}, []string{"The outcome is unknown."}, "Declined"},
		{"accept missing roles", []string{"accept", "acme"}, manageReply{200, nil, manageJSON(t, map[string]any{"data": map[string]any{"organization_id": otherOrg}})}, []string{"The outcome is unknown."}, "Joined"},
		{"membership disappeared after accept", []string{"accept", "acme"}, manageReply{404, nil, `{"detail":"Membership not found"}`}, []string{"The outcome is unknown.", "avr org list"}, "Nothing changed"},

		{"decline lost", []string{"decline", "acme", "--yes"}, manageReply{502, nil, `{}`}, []string{"The outcome is unknown. Check it with `avr org invitation received` before retrying. An answered invitation is no longer listed."}, "Nothing changed"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			h := newInviteeHarness(t, receivedAPI(t, rows, func(r manageRequest) (manageReply, bool) { return tt.reply, r.method == "POST" }))
			shown := func() string { return h.out.String() + h.stderr.String() }
			if code := h.run(t, append([]string{"org", "invitation"}, tt.args...)...); code != 1 || len(writes(h)) != 1 || strings.Contains(shown(), tt.not) || strings.Contains(shown(), invitationSecret) {
				t.Fatal(code, h.operations(), shown())
			}
			for _, want := range tt.want {
				if !strings.Contains(h.stderr.String(), want) {
					t.Fatalf("missing %q in %s", want, h.stderr)
				}
			}
		})
	}
}

// Each invitation is answered with the secret the listing gives for it, not
// with another listed invitation's, whichever place it has in the listing.
func TestOrgInvitationAnswerSendsThatInvitationsSecret(t *testing.T) {
	const otherSecret = "other-invitation-secret"
	acme, globex := received(invitationA, otherOrg, "acme", "Acme"), received(invitationB, inspectionOrg, "globex", "Globex")
	globex["token"] = otherSecret
	secrets := map[string]string{invitationA: invitationSecret, invitationB: otherSecret}
	for _, rows := range [][]map[string]any{{acme, globex}, {globex, acme}} {
		for id, slug := range map[string]string{invitationA: "acme", invitationB: "globex"} {
			for _, args := range [][]string{{"accept", slug}, {"decline", slug, "--yes"}} {
				h := newInviteeHarness(t, receivedAPI(t, rows, nil))
				if code := h.run(t, append([]string{"org", "invitation"}, args...)...); code != 0 {
					t.Fatal(fieldText(rows[0], "organization_slug"), args, code, h.operations(), h.stderr)
				}
				sent := requestsTo(h, "POST", receivedPath+"/"+id+"/"+args[0])
				if len(writes(h)) != 1 || len(sent) != 1 || !reflect.DeepEqual(sent[0].body, map[string]any{"token": secrets[id]}) {
					t.Fatal(fieldText(rows[0], "organization_slug"), args, h.operations(), sent)
				}
			}
		}
	}
}

// An invitation the listing gives no secret for cannot be answered, and is
// not sent without one.
func TestOrgInvitationAnswerNeedsTheSecret(t *testing.T) {
	row := received(invitationA, otherOrg, "acme", "Acme")
	delete(row, "token")
	h := newInviteeHarness(t, receivedAPI(t, []map[string]any{row}, nil))
	if code := h.run(t, "org", "invitation", "accept", "acme"); code != 1 || len(writes(h)) != 0 || !strings.Contains(h.stderr.String(), "the invitation to Acme (acme) cannot be answered") {
		t.Fatal(code, h.operations(), h.stderr)
	}
}

// A change to a member reads the member list first and an answer to an
// invitation reads the caller's invitations, so the single-request contract
// probe stops before their writes. This follows each chain to its write.
func TestAPIContractPeopleRequestChains(t *testing.T) {
	document := loadContractDocument(t)
	const org = "/orgs/{org_id}"
	rows := []map[string]any{received(invitationA, otherOrg, "acme", "Acme")}
	for _, tc := range []struct {
		args       string
		api        func(manageRequest) manageReply
		operations []string
	}{
		{"org members edit ada@example.test --role admin --yes", peopleAPI(t, nil), []string{"POST " + org + "/member-lookups", "PATCH " + org + "/members/{user_id}"}},
		{"org members remove " + memberAda + " --yes", peopleAPI(t, nil), []string{"GET " + org + "/members", "DELETE " + org + "/members/{user_id}"}},
		{"org invitation accept acme", receivedAPI(t, rows, nil), []string{"GET /users/me/invitations", "POST /users/me/invitations/{invitation_id}/accept"}},
		{"org invitation decline acme --yes", receivedAPI(t, rows, nil), []string{"GET /users/me/invitations", "POST /users/me/invitations/{invitation_id}/decline"}},
	} {
		t.Run(tc.args, func(t *testing.T) {
			var operations []string
			h := newManageHarness(t, managePersonal, func(r manageRequest) manageReply {
				probe, err := http.NewRequestWithContext(t.Context(), r.method, serviceTokenHost+r.path+"?"+r.query.Encode(), nil)
				if err != nil {
					t.Fatal(err)
				}
				operation, err := document.checkRequest(probe)
				if err != nil {
					t.Error(err)
				}
				operations = append(operations, operation)
				return tc.api(r)
			})
			if code := h.run(t, strings.Fields(tc.args)...); code != 0 || !slices.Equal(operations, tc.operations) {
				t.Fatal(code, operations, h.stderr)
			}
		})
	}
}

// An administrator invitation is confirmed for the account the ID names.
func TestOrgInvitationCreateNamesTheGitHubAccountItAsksAbout(t *testing.T) {
	h := newManageHarness(t, managePersonal, invitationAPI(t, nil))
	if code := h.run(t, "org", "invitation", "create", "--github-username", "octocat", "--github-user-id", "583231", "--role", "admin"); code == 0 || len(writes(h)) != 0 || !strings.Contains(h.out.String(), "Invite @octocat (GitHub account 583231) as an administrator?") {
		t.Fatal(code, h.operations(), h.out, h.stderr)
	}
}

// A value shaped like an invitation ID names only that invitation, even when
// an organization took the same text as its slug, and a pasted secret is not
// repeated.
func TestOrgInvitationAnswerReadsAnIDAsAnID(t *testing.T) {
	rows := []map[string]any{received(invitationA, otherOrg, invitationB, "Lookalike")}
	h := newInviteeHarness(t, receivedAPI(t, rows, nil))
	if code := h.run(t, "org", "invitation", "accept", invitationB); code != 1 || len(writes(h)) != 0 || !strings.Contains(h.stderr.String(), "No pending invitation for you matches the value given") {
		t.Fatal(code, h.operations(), h.stderr)
	}
	h = newInviteeHarness(t, receivedAPI(t, rows, nil))
	if code := h.run(t, "org", "invitation", "accept", invitationSecret); code != 1 || len(writes(h)) != 0 || strings.Contains(h.stderr.String(), invitationSecret) || !strings.Contains(h.stderr.String(), "matches the value given") {
		t.Fatal(code, h.operations(), h.stderr)
	}
}

// A value shaped like an organization ID names only that organization's
// invitation, never one from an organization that took the ID as its slug.
func TestOrgInvitationAnswerReadsAnOrganizationIDAsAnID(t *testing.T) {
	lookalike := received(invitationB, inspectionOrg, otherOrg, "Lookalike")
	h := newInviteeHarness(t, receivedAPI(t, []map[string]any{lookalike}, nil))
	if code := h.run(t, "org", "invitation", "accept", otherOrg); code != 1 || len(writes(h)) != 0 || !strings.Contains(h.stderr.String(), "No pending invitation for you matches the value given") {
		t.Fatal(code, h.operations(), h.stderr)
	}
	h = newInviteeHarness(t, receivedAPI(t, []map[string]any{received(invitationA, otherOrg, "acme", "Acme"), lookalike}, nil))
	if code := h.run(t, "org", "invitation", "accept", otherOrg); code != 0 || fmt.Sprint(writes(h)) != "[POST "+receivedPath+"/"+invitationA+"/accept]" || !strings.Contains(h.out.String(), "Joined Acme (acme)") {
		t.Fatal(code, h.operations(), h.stderr)
	}
}

// An ID in another letter case is not an ID, and must not fall through to
// an organization that took the ID as its slug.
func TestOrgInvitationAnswerRefusesAnIDInAnotherCase(t *testing.T) {
	for _, row := range []map[string]any{
		received(invitationA, otherOrg, invitationB, "Lookalike"),
		received(invitationB, inspectionOrg, otherOrg, "Lookalike"),
	} {
		value := strings.ToUpper(fieldText(row, "organization_slug"))
		for _, verb := range [][]string{{"accept", value}, {"decline", value, "--yes"}} {
			h := newInviteeHarness(t, receivedAPI(t, []map[string]any{row}, nil))
			if code := h.run(t, append([]string{"org", "invitation"}, verb...)...); code != 2 || len(writes(h)) != 0 || !strings.Contains(h.stderr.String(), "IDs are lowercase") || strings.Contains(h.stderr.String(), value) {
				t.Fatal(verb, code, h.operations(), h.stderr)
			}
		}
	}
	// A slug that is no ID still matches in any case.
	h := newInviteeHarness(t, receivedAPI(t, []map[string]any{received(invitationA, otherOrg, "acme", "Acme")}, nil))
	if code := h.run(t, "org", "invitation", "accept", "ACME"); code != 0 || fmt.Sprint(writes(h)) != "[POST "+receivedPath+"/"+invitationA+"/accept]" {
		t.Fatal(code, h.operations(), h.stderr)
	}
}

// A reader that stops early, such as head, ends a listing without an error.
func TestListingsEndQuietlyWhenTheReaderCloses(t *testing.T) {
	collaborators := governanceAPI(t, func(r manageRequest) (manageReply, bool) {
		if r.method != "GET" || r.path != collaboratorPath {
			return manageReply{}, false
		}
		row := map[string]any{"login": "octocat", "github_user_id": "583231", "highest_permission": "write", "repository_count": 3, "pending_invitation_id": nil}
		return manageReply{200, nil, manageJSON(t, map[string]any{"data": []map[string]any{row}, "pagination": map[string]any{"next_cursor": nil},
			"completeness": map[string]any{"viewer_github_linked": true, "unsynced_repository_count": 0}})}, true
	})
	held := []map[string]any{storedGrant(1, groupPlatform, "repository", nil, "read")}
	for _, c := range []struct {
		h    *manageHarness
		args []string
	}{
		{newManageHarness(t, managePersonal, invitationAPI(t, nil)), []string{"org", "invitation", "list"}},
		{newManageHarness(t, managePersonal, collaborators), []string{"org", "invitation", "collaborators"}},
		{newInviteeHarness(t, receivedAPI(t, []map[string]any{received(invitationA, otherOrg, "acme", "Acme")}, nil)), []string{"org", "invitation", "received"}},
		{newManageHarness(t, managePersonal, grantFixture{held: held}.api(t)), []string{"group", "grant", "list", "Acme/Platform"}},
	} {
		c.h.d.Out = apiClosedOutput{}
		if code := c.h.run(t, c.args...); code != 0 || c.h.stderr.Len() != 0 {
			t.Fatal(c.args, code, c.h.stderr)
		}
	}
}

// A user ID is found in the member list; a verified email needs no list.
// Either is read once before the one write.
func TestOrgMembersChangeReadsTheListOnlyForAUserID(t *testing.T) {
	for _, tt := range []struct {
		value, read string
	}{
		{memberAda, "GET " + orgMembers},
		{"ada@example.test", "POST " + memberLookups},
	} {
		for _, change := range []struct {
			args  []string
			write string
			want  string
		}{
			{[]string{"edit", tt.value, "--role", "admin", "--yes"}, "PATCH " + memberAdaRoute, "Changed the role of Ada (" + memberAda + ") from user to admin."},
			{[]string{"remove", tt.value, "--yes"}, "DELETE " + memberAdaRoute, "Removed Ada (" + memberAda + ")"},
		} {
			h := newManageHarness(t, managePersonal, peopleAPI(t, nil))
			if code := h.run(t, append([]string{"org", "members"}, change.args...)...); code != 0 || !slices.Equal(h.operations(), []string{tt.read, change.write}) || !strings.Contains(h.out.String(), change.want) {
				t.Fatal(change.args, code, h.operations(), h.out, h.stderr)
			}
		}
	}
}

func TestInvitationArgumentsDoNotEchoUnlistedSecrets(t *testing.T) {
	const pasted = "unlisted-invitation-secret"
	for _, args := range [][]string{{"accept", pasted}, {"decline", invitationA, pasted}, {"resend", pasted}, {"revoke", pasted}, {"received", pasted}} {
		h := newInviteeHarness(t, receivedAPI(t, []map[string]any{}, nil))
		if code := h.run(t, append([]string{"org", "invitation"}, args...)...); code == 0 || strings.Contains(h.out.String()+h.stderr.String(), pasted) {
			t.Errorf("%s echoed an argument or succeeded", args[0])
		}
	}
}

func TestOrgMemberChangeRequiresReportedState(t *testing.T) {
	row := memberRow(memberAda, "Ada", "admin", "ACTIVE")
	delete(row, "state")
	h := newManageHarness(t, managePersonal, peopleAPI(t, func(r manageRequest) (manageReply, bool) {
		return listReply(t, []map[string]any{row}), r.path == orgMembers
	}))
	if code := h.run(t, "org", "members", "remove", memberAda, "--yes"); code != 1 || len(writes(h)) != 0 || !strings.Contains(h.stderr.String(), "unexpected API response") {
		t.Fatal(code, h.operations(), h.stderr)
	}
}

// The membership's role can differ from the invitation's: for an existing
// member, and for a new one whose other pending invitation offered more. The
// answer does not say which, so the message reports both roles and no cause.
func TestOrgInvitationAcceptReportsMembershipRole(t *testing.T) {
	rows := []map[string]any{received(invitationA, otherOrg, "acme", "Acme")}
	record := map[string]any{"organization_id": otherOrg, "name": "Acme", "slug": "acme", "role": "billing_admin", "invitation_role": "user"}
	h := newInviteeHarness(t, receivedAPI(t, rows, func(r manageRequest) (manageReply, bool) {
		return manageReply{200, nil, manageJSON(t, map[string]any{"data": record})}, r.method == "POST"
	}))
	if code := h.run(t, "org", "invitation", "accept", invitationA); code != 0 || !strings.Contains(h.out.String(), "Joined Acme (acme) as billing_admin. The invitation named the role user.\n") || strings.Contains(h.out.String(), "already a member") {
		t.Fatal(code, h.out, h.stderr)
	}
}

func TestOrgInvitationCreateAllowsRenamedAccountByID(t *testing.T) {
	record := invitationRow(invitationA, "", "user", "PENDING")
	record["invited_github_username"] = "new-login"
	h := newManageHarness(t, managePersonal, invitationAPI(t, func(r manageRequest) (manageReply, bool) {
		return manageReply{200, nil, manageJSON(t, map[string]any{"data": record})}, r.method == "POST"
	}))
	if code := h.run(t, "org", "invitation", "create", "--github-username", "old-login", "--github-user-id", "583231"); code != 0 || !strings.Contains(h.out.String(), "Invited @new-login") {
		t.Fatal(code, h.out, h.stderr)
	}
}
