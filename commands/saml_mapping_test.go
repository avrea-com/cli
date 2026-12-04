package commands

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"testing"
)

const (
	samlMappingsPath = "/orgs/" + inspectionOrg + "/saml/group-mappings"
	samlUnmappedPath = "/orgs/" + inspectionOrg + "/saml/unmapped-groups"
	mappingCI        = "sgm-" + "019a0000000070008000000000000051"
	mappingData      = "sgm-" + "019a0000000070008000000000000052"
	mappingOps       = "sgm-" + "019a0000000070008000000000000053"
	mappingNew       = "sgm-" + "019a0000000070008000000000000054"
	groupCreated     = "grp-" + "019a0000000070008000000000000055"
	samlConnection   = "osc-" + "019a0000000070008000000000000056"
	mappingsCheck    = "Check it with `avr org saml mapping list --org " + inspectionOrg + "` before retrying. Mappings are listed oldest first: raise --limit when the list says more remain."
)

func mappingRow(id, idpGroup, group string) map[string]any {
	return map[string]any{"mapping_id": id, "organization_id": inspectionOrg, "idp_connection_id": samlConnection, "idp_group": idpGroup, "group_id": group,
		"created_by": memberMe, "created_at": "2026-11-20T10:00:00Z", "updated_at": "2026-11-20T10:00:00Z"}
}

func samlMappings() []map[string]any {
	return []map[string]any{mappingRow(mappingCI, "eng-ci", groupPlatCI), mappingRow(mappingData, "Data Team", groupData), mappingRow(mappingOps, "ops", groupPlatCI)}
}

// samlPages serves rows at most two per page, whatever the limit asks, so a
// walk follows cursors.
func samlPages(t *testing.T, r manageRequest, rows []map[string]any) manageReply {
	t.Helper()
	limit, err := strconv.Atoi(r.query.Get("limit"))
	if err != nil || limit < 1 || limit > 250 {
		t.Errorf("limit %q", r.query.Get("limit"))
	}
	start := 0
	if cursor := r.query.Get("cursor"); cursor != "" {
		start, _ = strconv.Atoi(cursor)
	}
	end := min(start+min(limit, 2), len(rows))
	pagination := map[string]any{"next_cursor": nil}
	if end < len(rows) {
		pagination["next_cursor"] = strconv.Itoa(end)
	}
	return manageReply{200, nil, manageJSON(t, map[string]any{"data": rows[start:end], "pagination": pagination})}
}

// samlAPI answers the mapping and unmapped listings, a create with the
// mapping it asks for, and a removal, beside what governanceAPI answers;
// handle goes first.
func samlAPI(t *testing.T, handle func(manageRequest) (manageReply, bool)) func(manageRequest) manageReply {
	t.Helper()
	return governanceAPI(t, func(r manageRequest) (manageReply, bool) {
		if handle != nil {
			if reply, ok := handle(r); ok {
				return reply, true
			}
		}
		switch {
		case r.method == "GET" && r.path == samlMappingsPath:
			return samlPages(t, r, samlMappings()), true
		case r.method == "GET" && r.path == samlUnmappedPath:
			return samlPages(t, r, []map[string]any{
				{"idp_group": "contractors", "first_seen_at": "2026-11-21T10:00:00Z", "last_seen_at": "2026-11-30T10:00:00Z"},
				{"idp_group": "Finance", "first_seen_at": "2026-11-20T10:00:00Z", "last_seen_at": "2026-11-29T10:00:00Z"},
				{"idp_group": "interns", "first_seen_at": "2026-11-19T10:00:00Z", "last_seen_at": "2026-11-19T10:00:00Z"},
			}), true
		case r.method == "POST" && r.path == samlMappingsPath:
			group := fieldText(r.body, "group_id")
			if r.body["new_group"] != nil {
				group = groupCreated
			}
			return manageReply{201, nil, manageJSON(t, map[string]any{"data": mappingRow(mappingNew, fieldText(r.body, "idp_group"), group)})}, true
		case r.method == "DELETE" && strings.HasPrefix(r.path, samlMappingsPath+"/"):
			return manageReply{204, nil, ""}, true
		}
		return manageReply{}, false
	})
}

func TestSAMLMappingListNamesEachGroup(t *testing.T) {
	h := newManageHarness(t, managePersonal, samlAPI(t, nil))
	if code := h.run(t, "org", "saml", "mapping", "list"); code != 0 {
		t.Fatal(code, h.stderr)
	}
	// Every page is read, and the groups once.
	if len(requestsTo(h, "GET", samlMappingsPath)) != 2 || len(writes(h)) != 0 {
		t.Fatal(h.operations())
	}
	lines := strings.Split(strings.TrimSpace(h.out.String()), "\n")
	if len(lines) != 4 || lines[0] != "mapping_id\tidp_group\tgroup_id\tgroup_path\tcreated_at" || lines[2] != mappingData+"\tData Team\t"+groupData+"\tAcme/Data\t2026-11-20T10:00:00Z" {
		t.Fatalf("%q", lines)
	}
	h = newManageHarness(t, managePersonal, samlAPI(t, nil))
	h.d.IsTerminal = func() bool { return true }
	if code := h.run(t, "org", "saml", "mapping", "list"); code != 0 || !strings.Contains(h.out.String(), "Acme/Platform/CI ("+groupPlatCI+")") || !strings.Contains(h.out.String(), "IdP group") {
		t.Fatal(code, h.out, h.stderr)
	}
	h = newManageHarness(t, managePersonal, samlAPI(t, nil))
	if code := h.run(t, "org", "saml", "mapping", "list", "--json", "*"); code != 0 {
		t.Fatal(code, h.stderr)
	}
	var rows []map[string]any
	if err := json.Unmarshal(h.out.Bytes(), &rows); err != nil || len(rows) != 3 {
		t.Fatal(err, h.out)
	}
	want := mappingRow(mappingCI, "eng-ci", groupPlatCI)
	want["group_path"] = "Acme/Platform/CI"
	if fmt.Sprint(rows[0]) != fmt.Sprint(want) {
		t.Fatal(rows[0])
	}
	h = newManageHarness(t, managePersonal, samlAPI(t, nil))
	if code := h.run(t, "org", "saml", "mapping", "list", "-L", "1", "--json", "idp_group"); code != 0 || jsonText(t, h.out.Bytes()) != `[{"idp_group":"eng-ci"}]` || !strings.Contains(h.stderr.String(), "Showing the first 1 mappings. Raise --limit to see more.") {
		t.Fatal(code, h.out, h.stderr)
	}
	if got := requestsTo(h, "GET", samlMappingsPath); len(got) != 1 || got[0].query.Get("limit") != "1" {
		t.Fatal(got)
	}
}

// Mappings stay listable where groups are not; the groups are then named by
// ID, with a warning.
func TestSAMLMappingListWithoutGroupPaths(t *testing.T) {
	h := newManageHarness(t, managePersonal, samlAPI(t, func(r manageRequest) (manageReply, bool) {
		return manageReply{404, nil, `{"detail":"Not Found"}`}, r.path == groupsPath
	}))
	if code := h.run(t, "org", "saml", "mapping", "list", "--json", "mapping_id,group_id,group_path"); code != 0 {
		t.Fatal(code, h.stderr)
	}
	if !strings.Contains(h.stderr.String(), "Warning: Groups are shown by ID only: their paths could not be read: Groups are not available for this organization (HTTP 404).") {
		t.Fatal(h.stderr)
	}
	var rows []map[string]any
	if err := json.Unmarshal(h.out.Bytes(), &rows); err != nil || len(rows) != 3 || rows[0]["group_path"] != nil || rows[0]["group_id"] != groupPlatCI {
		t.Fatal(err, h.out)
	}
}

func TestSAMLListsUnavailable(t *testing.T) {
	for _, tt := range []struct {
		args []string
		path string
		want string
	}{
		{[]string{"mapping", "list"}, samlMappingsPath, "SAML group mappings are not available with this credential, organization or server."},
		{[]string{"unmapped-groups"}, samlUnmappedPath, "Unmapped IdP groups are not available with this credential, organization or server."},
	} {
		h := newManageHarness(t, managePersonal, samlAPI(t, func(r manageRequest) (manageReply, bool) {
			return manageReply{404, nil, `{"detail":"Not Found"}`}, r.path == tt.path
		}))
		if code := h.run(t, append([]string{"org", "saml"}, tt.args...)...); code != 1 || !strings.Contains(h.stderr.String(), tt.want) || strings.Contains(h.stderr.String(), "Nothing changed") {
			t.Fatal(tt.args, code, h.stderr)
		}
	}
}

func TestSAMLUnmappedGroups(t *testing.T) {
	h := newManageHarness(t, managePersonal, samlAPI(t, nil))
	if code := h.run(t, "org", "saml", "unmapped-groups"); code != 0 {
		t.Fatal(code, h.stderr)
	}
	if got := requestsTo(h, "GET", samlUnmappedPath); len(got) != 2 || got[0].query.Get("order") != "" || len(h.requests) != 2 {
		t.Fatal(h.operations())
	}
	if lines := strings.Split(strings.TrimSpace(h.out.String()), "\n"); len(lines) != 4 || lines[0] != "idp_group\tfirst_seen_at\tlast_seen_at" || !strings.HasPrefix(lines[3], "interns\t") {
		t.Fatalf("%q", lines)
	}
	h = newManageHarness(t, managePersonal, samlAPI(t, nil))
	h.d.IsTerminal = func() bool { return true }
	if code := h.run(t, "org", "saml", "unmapped-groups", "-L", "2"); code != 0 || !strings.Contains(h.out.String(), "First seen") || !strings.Contains(h.out.String(), "Finance") || strings.Contains(h.out.String(), "interns") || !strings.Contains(h.stderr.String(), "Showing the first 2 IdP groups.") {
		t.Fatal(code, h.out, h.stderr)
	}
	h = newManageHarness(t, managePersonal, samlAPI(t, nil))
	if code := h.run(t, "org", "saml", "unmapped-groups", "--json", "idp_group", "-L", "1"); code != 0 || jsonText(t, h.out.Bytes()) != `[{"idp_group":"contractors"}]` {
		t.Fatal(code, h.out, h.stderr)
	}
}

// A mapping to an existing group names it as resolved: by path and ID, or
// by ID alone without reading the groups.
func TestSAMLMappingAddToAGroup(t *testing.T) {
	h := newManageHarness(t, managePersonal, samlAPI(t, nil))
	if code := h.run(t, "org", "saml", "mapping", "add", "eng-ci", "--group", "platform/ci", "--yes"); code != 0 {
		t.Fatal(code, h.stderr)
	}
	posts := requestsTo(h, "POST", samlMappingsPath)
	if len(posts) != 1 || manageJSON(t, posts[0].body) != `{"group_id":"`+groupPlatCI+`","idp_group":"eng-ci"}` {
		t.Fatal(h.operations(), posts)
	}
	for _, want := range []string{"Mapping ID", mappingNew, "Acme/Platform/CI (" + groupPlatCI + ")", "Members join the group at their next sign-in"} {
		if !strings.Contains(h.out.String(), want) {
			t.Fatalf("missing %q in %s", want, h.out)
		}
	}
	h = newManageHarness(t, managePersonal, samlAPI(t, nil))
	if code := h.run(t, "org", "saml", "mapping", "add", "eng-ci", "--group", "platform/ci", "--yes", "--json", "*"); code != 0 {
		t.Fatal(code, h.stderr)
	}
	var record map[string]any
	if err := json.Unmarshal(h.out.Bytes(), &record); err != nil || record["group_path"] != "Acme/Platform/CI" || record["group_id"] != groupPlatCI || record["parent_id"] != nil || record["parent_path"] != nil || record["mapping_id"] != mappingNew {
		t.Fatal(err, h.out)
	}
	h = newManageHarness(t, managePersonal, samlAPI(t, nil))
	if code := h.run(t, "org", "saml", "mapping", "add", "eng-ci", "--group", groupPlatCI, "--yes", "--json", "group_id,group_path"); code != 0 || groupLookups(h) != 0 || jsonText(t, h.out.Bytes()) != `{"group_id":"`+groupPlatCI+`","group_path":null}` {
		t.Fatal(code, h.operations(), h.out, h.stderr)
	}
}

// A mapping to a new group creates it below the parent, which the result
// names beside the new group.
func TestSAMLMappingAddToANewGroup(t *testing.T) {
	h := newManageHarness(t, managePersonal, samlAPI(t, nil))
	if code := h.run(t, "org", "saml", "mapping", "add", "Data Team", "--new-group", " Analysts ", "--parent", "Acme/Data", "--label", "idp", "--yes"); code != 0 {
		t.Fatal(code, h.stderr)
	}
	posts := requestsTo(h, "POST", samlMappingsPath)
	if len(posts) != 1 || manageJSON(t, posts[0].body) != `{"idp_group":"Data Team","new_group":{"display_name":"Analysts","label":"idp","parent_id":"`+groupData+`"}}` {
		t.Fatal(posts)
	}
	if !strings.Contains(h.out.String(), "Acme/Data/Analysts ("+groupCreated+")") || !strings.Contains(h.out.String(), "Acme/Data ("+groupData+")") {
		t.Fatal(h.out)
	}
	h = newManageHarness(t, managePersonal, samlAPI(t, nil))
	if code := h.run(t, "org", "saml", "mapping", "add", "Data Team", "--new-group", "Analysts", "--parent", groupData, "--yes", "--json", "group_id,group_path,parent_id,parent_path"); code != 0 {
		t.Fatal(code, h.stderr)
	}
	if got := jsonText(t, h.out.Bytes()); got != `{"group_id":"`+groupCreated+`","group_path":null,"parent_id":"`+groupData+`","parent_path":null}` || groupLookups(h) != 0 {
		t.Fatal(got, h.operations())
	}
	if body := requestsTo(h, "POST", samlMappingsPath)[0].body; manageJSON(t, body["new_group"]) != `{"display_name":"Analysts","parent_id":"`+groupData+`"}` {
		t.Fatal(body)
	}
}

func TestSAMLMappingAddAsks(t *testing.T) {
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
		h := newManageHarness(t, managePersonal, samlAPI(t, nil))
		h.d.In = strings.NewReader(tt.input)
		code := h.run(t, append([]string{"org", "saml", "mapping", "add", "eng-ci", "--group", "Platform/CI"}, tt.args...)...)
		if (code == 0) != tt.sent || len(writes(h)) != map[bool]int{true: 1, false: 0}[tt.sent] {
			t.Fatal(tt, code, h.operations(), h.stderr)
		}
		if len(tt.args) == 0 && !strings.Contains(h.out.String(), "Map IdP group 'eng-ci' to group Acme/Platform/CI ("+groupPlatCI+")? Your identity provider then decides who belongs to it") {
			t.Fatal(h.out)
		}
	}
	h := newManageHarness(t, managePersonal, samlAPI(t, nil))
	if code := h.run(t, "org", "saml", "mapping", "add", "eng-ci", "--new-group", "CI", "--parent", "Acme"); code == 0 || len(writes(h)) != 0 || !strings.Contains(h.out.String(), "Map IdP group 'eng-ci' to a new group 'CI' below Acme ("+groupAcme+")?") {
		t.Fatal(code, h.out)
	}
}

func TestSAMLMappingAddRefusesBeforeAnyRequest(t *testing.T) {
	for _, tt := range []struct {
		args []string
		want string
	}{
		{[]string{"eng"}, "Pass --group GROUP for a group SAML owns, or --new-group NAME --parent GROUP"},
		{[]string{"eng", "--group", "CI", "--new-group", "CI"}, "Pass --group GROUP"},
		{[]string{"eng", "--group", "CI", "--parent", "Acme"}, "--parent and --label describe a new group"},
		{[]string{"eng", "--new-group", "CI"}, "Missing option '--parent'"},
		{[]string{"eng", "--new-group", " ", "--parent", "Acme"}, "a group needs a name"},
		{[]string{"eng", "--group", " / "}, "Invalid value for '--group'"},
		{[]string{"eng", "--group", "CI", "--json", "nope"}, "nope"},
	} {
		h := newManageHarness(t, managePersonal, samlAPI(t, nil))
		if code := h.run(t, append([]string{"org", "saml", "mapping", "add"}, tt.args...)...); code == 0 || len(h.requests) != 0 || !strings.Contains(h.stderr.String(), tt.want) {
			t.Fatal(tt.args, code, h.operations(), h.stderr)
		}
	}
}

// A refusal says nothing changed and, for a rerun, that the mapping may
// already exist; a lost answer or one for another object is an unknown
// outcome checked with the mapping list.
func TestSAMLMappingAddFailures(t *testing.T) {
	created := func(idpGroup, group string) manageReply {
		return manageReply{201, nil, manageJSON(t, map[string]any{"data": mappingRow(mappingNew, idpGroup, group)})}
	}
	for _, tt := range []struct {
		name  string
		args  []string
		reply manageReply
		code  int
		want  []string
		not   string
	}{
		{"already mapped", nil, manageReply{409, nil, `{"detail":"This IdP group is already mapped"}`}, 1, []string{"Nothing changed.", "The IdP group already has a mapping, perhaps from an earlier attempt of yours: `avr org saml mapping list --org " + inspectionOrg + "` shows it."}, "unknown"},
		{"name taken", []string{"--new-group", "CI", "--parent", "Acme/Platform"}, manageReply{409, nil, `{"detail":"A live sibling group already has this name"}`}, 1, []string{"Nothing changed.", "If an earlier attempt of yours made this mapping, `avr org saml mapping list"}, "unknown"},
		{"not owned", nil, manageReply{409, nil, `{"detail":"The target must be a group owned by this organization's identity provider"}`}, 1, []string{"Nothing changed.", "--new-group NAME --parent GROUP"}, "unknown"},
		{"busy", nil, manageReply{409, http.Header{"Retry-After": {"3"}}, `{"detail":"Management authorization is busy; retry the request"}`}, 1, []string{"Nothing changed.", "Member management is busy; the request is safe to retry. Retry in 3s."}, "unknown"},
		{"sign in again", nil, manageReply{403, http.Header{"X-Reauthentication-Required": {"true"}}, `{"detail":"Sign in again to continue"}`}, 4, []string{"recent sign-in to map the IdP group", "Nothing changed.", "avr auth device-login"}, "unknown"},
		{"unavailable", nil, manageReply{404, nil, `{"detail":"Group not found"}`}, 1, []string{"Nothing changed.", "The group may not exist, or may be hidden from you. Mapping IdP groups may also be unavailable with this credential, organization or server."}, "unknown"},
		{"lost", nil, manageReply{502, nil, `{}`}, 1, []string{"may have taken effect", "The outcome is unknown. " + mappingsCheck}, "Nothing changed"},
		{"unreadable", nil, manageReply{201, nil, `not json`}, 1, []string{"The outcome is unknown. " + mappingsCheck}, "Nothing changed"},
		{"another group", nil, created("eng-ci", groupData), 1, []string{"the mapping is for another group", "The outcome is unknown. " + mappingsCheck}, "Nothing changed"},
		{"another IdP group", nil, created("eng-cd", groupPlatCI), 1, []string{"the mapping is for another IdP group", "The outcome is unknown. " + mappingsCheck}, "Nothing changed"},
		{"new group without an ID", []string{"--new-group", "Builds", "--parent", "Acme"}, created("eng-ci", ""), 1, []string{"the mapping has no valid group_id", "The outcome is unknown. " + mappingsCheck}, "Nothing changed"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			h := newManageHarness(t, managePersonal, samlAPI(t, func(r manageRequest) (manageReply, bool) {
				return tt.reply, r.method == "POST" && r.path == samlMappingsPath
			}))
			args := tt.args
			if args == nil {
				args = []string{"--group", "Platform/CI"}
			}
			code := h.run(t, append([]string{"org", "saml", "mapping", "add", "eng-ci", "--yes"}, args...)...)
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

// A mapping is found through the list by its ID or its exact IdP group, and
// the removal names both and the group.
func TestSAMLMappingRemove(t *testing.T) {
	for _, value := range []string{"Data Team", mappingData} {
		h := newManageHarness(t, managePersonal, samlAPI(t, nil))
		if code := h.run(t, "org", "saml", "mapping", "remove", value, "--yes"); code != 0 {
			t.Fatal(value, code, h.stderr)
		}
		if got := writes(h); fmt.Sprint(got) != "[DELETE "+samlMappingsPath+"/"+mappingData+"]" {
			t.Fatal(value, h.operations())
		}
		if !strings.Contains(h.out.String(), "Removed the mapping of IdP group 'Data Team' to group Acme/Data ("+groupData+").") {
			t.Fatal(h.out)
		}
	}
	h := newManageHarness(t, managePersonal, samlAPI(t, nil))
	if code := h.run(t, "org", "saml", "mapping", "remove", "ops", "--yes", "--json", "*"); code != 0 {
		t.Fatal(code, h.stderr)
	}
	want := mappingRow(mappingOps, "ops", groupPlatCI)
	want["group_path"], want["removed"] = "Acme/Platform/CI", true
	var record map[string]any
	if err := json.Unmarshal(h.out.Bytes(), &record); err != nil || fmt.Sprint(record) != fmt.Sprint(want) {
		t.Fatal(err, h.out)
	}
	// The question says what the members lose.
	h = newManageHarness(t, managePersonal, samlAPI(t, nil))
	h.d.In = strings.NewReader("n\n")
	if code := h.run(t, "org", "saml", "mapping", "remove", "eng-ci"); code == 0 || len(writes(h)) != 0 || !strings.Contains(h.out.String(), "Remove the mapping of IdP group 'eng-ci' to group Acme/Platform/CI ("+groupPlatCI+") ("+mappingCI+")? Members lose the membership it gave at once") {
		t.Fatal(code, h.operations(), h.out)
	}
	// An IdP group spelled like a mapping ID is found when no mapping has
	// that ID.
	idShaped, mappingIDShaped := "sgm-"+strings.Repeat("a", 32), "sgm-"+strings.Repeat("b", 32)
	h = newManageHarness(t, managePersonal, samlAPI(t, func(r manageRequest) (manageReply, bool) {
		if r.method != "GET" || r.path != samlMappingsPath {
			return manageReply{}, false
		}
		return samlPages(t, r, append(samlMappings(), mappingRow(mappingIDShaped, idShaped, groupData))), true
	}))
	if code := h.run(t, "org", "saml", "mapping", "remove", idShaped, "--yes"); code != 0 || fmt.Sprint(writes(h)) != "[DELETE "+samlMappingsPath+"/"+mappingIDShaped+"]" {
		t.Fatal(code, h.operations(), h.stderr)
	}
	// An IdP group matches exactly.
	for _, value := range []string{"data team", "sgm-" + strings.Repeat("0", 32)} {
		h = newManageHarness(t, managePersonal, samlAPI(t, nil))
		if code := h.run(t, "org", "saml", "mapping", "remove", value, "--yes"); code != 2 || len(writes(h)) != 0 || !strings.Contains(h.stderr.String(), "no mapping has the ID or IdP group") {
			t.Fatal(value, code, h.operations(), h.stderr)
		}
	}
}

func TestSAMLMappingRemoveFailures(t *testing.T) {
	for _, tt := range []struct {
		name  string
		reply manageReply
		want  []string
		not   string
	}{
		{"gone", manageReply{404, nil, `{"detail":"Mapping not found"}`}, []string{"Nothing changed.", "The mapping may already be removed: `avr org saml mapping list --org " + inspectionOrg + "` shows the current mappings."}, "unknown"},
		{"busy", manageReply{409, nil, `{"detail":"SAML group mappings are busy; retry shortly"}`}, []string{"Nothing changed.", "retry shortly"}, "unknown"},
		{"lost", manageReply{502, nil, `{}`}, []string{"The outcome is unknown. Rerun `avr org saml mapping remove " + mappingCI + " --org " + inspectionOrg + "`: it removes the mapping if it is still there, and finds no mapping with the ID once it is gone."}, "Nothing changed"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			h := newManageHarness(t, managePersonal, samlAPI(t, func(r manageRequest) (manageReply, bool) {
				return tt.reply, r.method == "DELETE"
			}))
			if code := h.run(t, "org", "saml", "mapping", "remove", mappingCI, "--yes"); code != 1 || len(writes(h)) != 1 || strings.Contains(h.stderr.String(), tt.not) {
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

// The API decides whether a token may manage mappings; avr warns first.
func TestSAMLMappingWarnsBeforeSendingAToken(t *testing.T) {
	h := newManageHarness(t, serviceTokenFixture, samlAPI(t, nil))
	if code := h.run(t, "org", "saml", "mapping", "list"); code != 0 || len(requestsTo(h, "GET", samlMappingsPath)) == 0 {
		t.Fatal(code, h.operations(), h.stderr)
	}
	if warning := "Warning: SAML group mappings are managed with a signed-in account; the API may refuse this service token.\n"; !strings.HasPrefix(h.stderr.String(), warning) {
		t.Fatal(h.stderr)
	}
}

func TestAPIContractSAMLMapping(t *testing.T) {
	document := loadContractDocument(t)
	const saml = "/orgs/{org_id}/saml"
	listing := []string{"GET /orgs/{org_id}/groups", "GET /orgs/{org_id}/groups", "GET /orgs/{org_id}/groups"}
	for _, tc := range []struct {
		args       []string
		operations []string
	}{
		{[]string{"org", "saml", "mapping", "list", "-L", "2"}, append([]string{"GET " + saml + "/group-mappings"}, listing...)},
		{[]string{"org", "saml", "mapping", "add", "eng", "--group", groupPlatCI, "--yes"}, []string{"POST " + saml + "/group-mappings"}},
		{[]string{"org", "saml", "mapping", "add", "eng", "--new-group", "Eng", "--parent", groupAcme, "--yes"}, []string{"POST " + saml + "/group-mappings"}},
		{[]string{"org", "saml", "mapping", "remove", mappingCI, "--yes"}, append(append([]string{"GET " + saml + "/group-mappings", "GET " + saml + "/group-mappings"}, listing...), "DELETE "+saml+"/group-mappings/{mapping_id}")},
		{[]string{"org", "saml", "unmapped-groups", "-L", "1"}, []string{"GET " + saml + "/unmapped-groups"}},
	} {
		t.Run(strings.Join(tc.args, " "), func(t *testing.T) {
			api := samlAPI(t, nil)
			h, operations := contractHarness(t, document, api)
			if code := h.run(t, tc.args...); code != 0 || !slices.Equal(*operations, tc.operations) {
				t.Fatalf("code=%d operations=%v: %s", code, *operations, h.stderr)
			}
		})
	}
}

// A mapping is still removed where the groups cannot be listed, as when
// groups are unavailable to the organization: its group is named by ID, with
// a warning.
func TestSAMLMappingRemoveWithoutGroupPaths(t *testing.T) {
	h := newManageHarness(t, managePersonal, samlAPI(t, func(r manageRequest) (manageReply, bool) {
		return manageReply{404, nil, `{"detail":"Not Found"}`}, r.path == groupsPath
	}))
	if code := h.run(t, "org", "saml", "mapping", "remove", "Data Team", "--yes"); code != 0 {
		t.Fatal(code, h.stderr)
	}
	if got := writes(h); fmt.Sprint(got) != "[DELETE "+samlMappingsPath+"/"+mappingData+"]" {
		t.Fatal(h.operations())
	}
	if !strings.Contains(h.stderr.String(), "Warning: Groups are shown by ID only: their paths could not be read") {
		t.Fatal(h.stderr)
	}
	if !strings.Contains(h.out.String(), "Removed the mapping of IdP group 'Data Team' to group "+groupData+".") {
		t.Fatal(h.out)
	}
}
