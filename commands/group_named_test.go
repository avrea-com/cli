package commands

import (
	"encoding/json"
	"regexp"
	"strings"
	"testing"
)

// namedGroupAPI answers the writes on the Platform group, a create below it
// and an edit that renames it to Builds.
func namedGroupAPI(t *testing.T) func(manageRequest) manageReply {
	t.Helper()
	return groupWriteAPI(t, []map[string]any{vcpuLimit(groupPlatform, 4, false)}, func(r manageRequest) (manageReply, bool) {
		switch {
		case r.method == "POST" && r.path == groupsPath:
			return manageReply{201, nil, manageJSON(t, map[string]any{"data": groupRecord("grp-"+"019a0000000070008000000000000027", groupPlatform, "Builds")})}, true
		case r.method == "PATCH" && r.path == platformRoute:
			return manageReply{200, nil, manageJSON(t, map[string]any{"data": groupRecord(groupPlatform, groupAcme, "Builds")})}, true
		}
		return manageReply{}, false
	})
}

// A write given a group name or path names the path and ID it resolved, in
// its human output and its full JSON record, also with --yes. Given an ID it
// shows the ID and lists no groups.
func TestGroupWritesNameTheResolvedGroup(t *testing.T) {
	for _, tt := range []struct {
		name        string
		args        func(group string) []string
		field, path string
		human       string // contains the resolved path next to the ID
	}{
		{"limit set", func(g string) []string { return []string{"group", "limit", "set", g, "--max-vcpu", "8", "--yes"} }, "group_path", "Acme/Platform", "group Acme/Platform (" + groupPlatform + ")"},
		{"limit clear", func(g string) []string { return []string{"group", "limit", "clear", g, "--yes"} }, "group_path", "Acme/Platform", "group Acme/Platform (" + groupPlatform + ")"},
		{"member add", func(g string) []string { return []string{"group", "member", "add", g, memberAda} }, "group_path", "Acme/Platform", "Group Acme/Platform (" + groupPlatform + ")"},
		{"member remove", func(g string) []string { return []string{"group", "member", "remove", g, memberAda, "--yes"} }, "group_path", "Acme/Platform", "Group Acme/Platform (" + groupPlatform + ")"},
		{"create", func(g string) []string { return []string{"group", "create", "Builds", "--parent", g} }, "parent_path", "Acme/Platform", "Acme/Platform"},
		// The new group's path is its parent's with its own name.
		{"create, the new group", func(g string) []string { return []string{"group", "create", "Builds", "--parent", g} }, "path", "Acme/Platform/Builds", "Acme/Platform/Builds"},
		// A rename changes the last part of the path and nothing above it.
		{"edit", func(g string) []string { return []string{"group", "edit", g, "--name", "Builds"} }, "path", "Acme/Builds", "Acme/Builds"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			record := func(h *manageHarness) map[string]any {
				t.Helper()
				var one map[string]any
				if err := json.Unmarshal(h.out.Bytes(), &one); err != nil {
					var many []map[string]any
					if err = json.Unmarshal(h.out.Bytes(), &many); err != nil || len(many) != 1 {
						t.Fatal(err, h.out)
					}
					one = many[0]
				}
				return one
			}
			for _, terminal := range []bool{true, false} {
				h := newManageHarness(t, managePersonal, namedGroupAPI(t))
				h.d.IsTerminal = func() bool { return terminal }
				// Piped, a member change names the group in each row, as a
				// grant change does, and in no note beside the table.
				piped := !terminal && strings.HasPrefix(tt.name, "member")
				want := tt.human
				if piped {
					want = "\n" + groupPlatform + "\tAcme/Platform\t" + memberAda + "\t"
				}
				if code := h.run(t, tt.args("platform")...); code != 0 || !strings.Contains(h.out.String(), want) {
					t.Fatal(terminal, code, h.out, h.stderr)
				}
				if piped && (!strings.HasPrefix(h.out.String(), "group_id\tgroup_path\tmember\tuser_id\tresult\n") || strings.Contains(h.stderr.String(), "Group ")) {
					t.Fatal(h.out, h.stderr)
				}
			}
			h := newManageHarness(t, managePersonal, namedGroupAPI(t))
			if code := h.run(t, append(tt.args("platform"), "--json", "*")...); code != 0 {
				t.Fatal(code, h.stderr)
			}
			if got := record(h); got[tt.field] != tt.path || (tt.field == "group_path" && got["group_id"] != groupPlatform) {
				t.Fatal(got)
			}
			// A field selection prints only the fields it names.
			h = newManageHarness(t, managePersonal, namedGroupAPI(t))
			if code := h.run(t, append(tt.args("platform"), "--json", "group_id")...); code != 0 || len(record(h)) != 1 || record(h)["group_id"] == nil {
				t.Fatal(code, h.out, h.stderr)
			}
			h = newManageHarness(t, managePersonal, namedGroupAPI(t))
			if code := h.run(t, append(tt.args(groupPlatform), "--json", "*")...); code != 0 || groupLookups(h) != 0 {
				t.Fatal(code, h.operations(), h.stderr)
			}
			if value, ok := record(h)[tt.field]; !ok || value != nil {
				t.Fatal(record(h))
			}
			h = newManageHarness(t, managePersonal, namedGroupAPI(t))
			h.d.IsTerminal = func() bool { return true }
			if code := h.run(t, tt.args(groupPlatform)...); code != 0 || groupLookups(h) != 0 || !strings.Contains(h.out.String(), groupPlatform) || strings.Contains(h.out.String(), "Acme/") {
				t.Fatal(code, h.operations(), h.out, h.stderr)
			}
		})
	}
}

// The API refuses every edit of the root group, so renaming it reports the
// refusal, says nothing changed and prints no group record.
func TestGroupEditOfTheRootGroupIsRefused(t *testing.T) {
	const refused = "The root group is managed through the organization screens"
	for _, args := range [][]string{{"acme"}, {groupAcme}, {"acme", "--json", "*"}} {
		h := newManageHarness(t, managePersonal, governanceAPI(t, func(r manageRequest) (manageReply, bool) {
			return manageReply{409, nil, manageJSON(t, map[string]any{"detail": refused})}, r.method == "PATCH" && r.path == groupsPath+"/"+groupAcme
		}))
		h.d.IsTerminal = func() bool { return true }
		code := h.run(t, append(append([]string{"group", "edit"}, args...), "--name", "Corp")...)
		if code != 1 || len(requestsTo(h, "PATCH", groupsPath+"/"+groupAcme)) != 1 || h.out.Len() != 0 || !strings.Contains(h.stderr.String(), "(HTTP 409): "+refused+"\n  Hint: Nothing changed.") {
			t.Fatal(args, code, h.operations(), h.out, h.stderr)
		}
	}
}

// The group that owns a new service token is named by path when --group gave
// a name, and a field selection still prints only what it names.
func TestServiceTokenCreateNamesTheResolvedGroup(t *testing.T) {
	create := func(group string, args ...string) *manageHarness {
		t.Helper()
		pages := groupPages(t, groupTree())
		h := newManageHarness(t, managePersonal, func(r manageRequest) manageReply {
			if r.method == "POST" && r.path == manageBase {
				return manageReply{201, nil, manageJSON(t, manageRecord(map[string]any{"token": manageSecret, "group_id": r.body["group_id"]}))}
			}
			return pages(r)
		})
		h.d.IsTerminal = func() bool { return true }
		if code := h.run(t, append([]string{"service-token", "create", "--name", "ci", "--group", group, "--repo", manageRepoA}, args...)...); code != 0 {
			t.Fatal(group, args, code, h.stderr)
		}
		return h
	}
	record := func(h *manageHarness) map[string]any {
		t.Helper()
		var got map[string]any
		if err := json.Unmarshal(h.out.Bytes(), &got); err != nil {
			t.Fatal(err, h.out)
		}
		return got
	}
	if h := create("platform/ci"); !strings.Contains(h.out.String()+h.stderr.String(), "Acme/Platform/CI ("+groupPlatCI+")") {
		t.Fatal(h.out, h.stderr)
	}
	if got := record(create("platform/ci", "--json", "*")); got["group_path"] != "Acme/Platform/CI" || got["group_id"] != groupPlatCI || got["token"] != manageSecret {
		t.Fatal(got)
	}
	if got := record(create("platform/ci", "--json", "token")); len(got) != 1 || got["token"] != manageSecret {
		t.Fatal(got)
	}
	h := create(groupPlatCI, "--json", "*")
	if got := record(h); got["group_path"] != nil || got["group_id"] != groupPlatCI || groupLookups(h) != 0 {
		t.Fatal(got, h.operations())
	}
}

// A token the API reports under another group is not named by the path of
// the group that was asked for.
func TestServiceTokenCreateDoesNotNameAnotherOwner(t *testing.T) {
	pages := groupPages(t, groupTree())
	h := newManageHarness(t, managePersonal, func(r manageRequest) manageReply {
		if r.method == "POST" && r.path == manageBase {
			return manageReply{201, nil, manageJSON(t, manageRecord(map[string]any{"token": manageSecret, "group_id": groupData}))}
		}
		return pages(r)
	})
	h.d.IsTerminal = func() bool { return true }
	if code := h.run(t, "service-token", "create", "--name", "ci", "--group", "platform/ci", "--repo", manageRepoA, "--json", "*"); code != 0 {
		t.Fatal(code, h.stderr)
	}
	var got map[string]any
	if err := json.Unmarshal(h.out.Bytes(), &got); err != nil {
		t.Fatal(err, h.out)
	}
	if path, ok := got["group_path"]; !ok || path != nil || got["group_id"] != groupData || got["token"] != manageSecret {
		t.Fatal(got)
	}
}

// An edit names the group by its path afterwards. A label change renames
// nothing, so the path stays as it was.
func TestGroupEditKeepsThePathWhenOnlyTheLabelChanges(t *testing.T) {
	// The answer keeps the label the edit sent, for both outputs.
	api := governanceAPI(t, func(r manageRequest) (manageReply, bool) {
		if r.method != "PATCH" || r.path != groupsPath+"/"+groupPlatform {
			return manageReply{}, false
		}
		record := groupRecord(groupPlatform, groupAcme, "Platform")
		record["label"] = r.body["label"]
		return manageReply{200, nil, manageJSON(t, map[string]any{"data": record})}, true
	})
	h := newManageHarness(t, managePersonal, api)
	if code := h.run(t, "group", "edit", "platform", "--label", "infra", "--json", "*"); code != 0 {
		t.Fatal(code, h.stderr)
	}
	var got map[string]any
	if err := json.Unmarshal(h.out.Bytes(), &got); err != nil {
		t.Fatal(err, h.out)
	}
	if got["path"] != "Acme/Platform" || got["group_id"] != groupPlatform || got["display_name"] != "Platform" || got["label"] != "infra" {
		t.Fatal(got)
	}
	h = newManageHarness(t, managePersonal, api)
	h.d.IsTerminal = func() bool { return true }
	// The name is shown as well, so the path is read from its own line.
	pathLine := regexp.MustCompile(`(?m)^Path:?\s+Acme/Platform\s*$`)
	if code := h.run(t, "group", "edit", "platform", "--label", "infra"); code != 0 || !pathLine.MatchString(h.out.String()) {
		t.Fatal(code, h.out, h.stderr)
	}
}
