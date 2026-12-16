package commands

import (
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const (
	manageVMA = "cvm-" + "019a0000000070008000000000000021"
	manageVMB = "cvm-" + "019a0000000070008000000000000022"
)

func manageVMGrant(id any, level string) map[string]any {
	grant := manageGrant("customer_vm", id)
	grant["access_level"] = level
	return grant
}

// checkVMCap fails unless body carries vm_cap exactly when set, with want.
func checkVMCap(t *testing.T, body map[string]any, want any, set bool) {
	t.Helper()
	if got, present := body["vm_cap"]; present != set || got != want {
		t.Fatalf("vm_cap %#v (present %v)", got, present)
	}
}

func TestServiceTokenCreateSendsVMAccess(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
		want map[string]any
	}{
		{"grants in flag order after rules", []string{"--repo", manageRepoA, "--vm", manageVMA + ":WRITE", "--firewall-rule", manageRuleA, "--vm", manageVMB, "--max-owned-vms", "5"},
			map[string]any{"vm_cap": float64(5), "grants": []any{manageGrant("repository", manageRepoA), manageGrant("egress_firewall_rule", manageRuleA), manageVMGrant(manageVMA, "write"), manageVMGrant(manageVMB, "read")}}},
		// A repeated grant at the same level is one grant.
		{"every VM after named ones", []string{"--vm", manageVMA + ":write", "--vm", manageVMA + ":write", "--all-vms", "read"},
			map[string]any{"grants": []any{manageVMGrant(manageVMA, "write"), manageVMGrant(nil, "read")}}},
		{"only the VM limit", []string{"--max-owned-vms", "3"}, map[string]any{"vm_cap": float64(3), "grants": []any{}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := newManageHarness(t, managePersonal, manageRoutes(t, nil))
			if code := h.run(t, append([]string{"service-token", "create", "--name", "ci", "--group", manageGroupID}, tc.args...)...); code != 0 {
				t.Fatal(code, h.stderr)
			}
			body := h.requests[len(h.requests)-1].body
			cap, set := tc.want["vm_cap"]
			checkVMCap(t, body, cap, set)
			if manageJSON(t, body["grants"]) != manageJSON(t, tc.want["grants"]) {
				t.Fatal(body["grants"])
			}
		})
	}
}

func TestServiceTokenVMOptionsRejectedBeforeRequests(t *testing.T) {
	tooMany := []string{"--all-vms", "read"}
	for i := range 100 {
		tooMany = append(tooMany, "--firewall-rule", fmt.Sprintf("efr-"+"019a0000000070008000%012x", i))
	}
	create := []string{"create", "--name", "ci", "--group", manageGroupID}
	replace := []string{"set-access", manageTokenID}
	for _, tc := range []struct {
		args []string
		want string
	}{
		{append(slices.Clone(create), "--vm", "vm-1"), "Invalid --vm value 'vm-1': expected a VM ID, cvm- followed by 32"},
		{append(slices.Clone(create), "--vm", manageVMA+":admin"), "VM grants take read or write. Use --vm " + manageVMA + ", --vm " + manageVMA + ":read or --vm " + manageVMA + ":write."},
		{append(slices.Clone(create), "--vm", ":write"), "Use --vm ID, --vm ID:read or --vm ID:write."},
		{append(slices.Clone(create), "--vm", manageVMA, "--vm", manageVMA+":write"), "--vm names " + manageVMA + " at both read and write"},
		{append(slices.Clone(create), "--all-vms", "admin"), "Invalid value for '--all-vms': 'admin' is not one of read, write"},
		{append(slices.Clone(create), "--all-vms", "read", "--vm", manageVMA), "--all-vms read already grants every VM at read; drop --vm " + manageVMA},
		{append(slices.Clone(create), "--all-vms", "write", "--vm", manageVMB+":write"), "--all-vms write already grants every VM at write"},
		{append(slices.Clone(create), "--max-owned-vms", "0"), "--max-owned-vms must be between 1 and 2147483647"},
		{append(slices.Clone(create), "--max-owned-vms", "2147483648"), "--max-owned-vms must be between 1 and 2147483647"},
		{append(slices.Clone(create), tooMany...), "at most 100 grants (got 101)"},
		{append(slices.Clone(create), "--no-vm-create", "--repo", manageRepoA), "unknown flag: --no-vm-create"},
		{append(slices.Clone(replace), "--max-owned-vms", "2", "--no-vm-create"), "--max-owned-vms and --no-vm-create are mutually exclusive"},
	} {
		h := newManageHarness(t, managePersonal, func(manageRequest) manageReply { t.Error("request sent"); return manageReply{599, nil, "{}"} })
		code := h.run(t, append([]string{"service-token"}, tc.args...)...)
		if code != 2 || len(h.requests) != 0 || !strings.Contains(h.stderr.String(), tc.want) {
			t.Fatal(tc.args, code, h.stderr)
		}
	}
}

// A token of the root group cannot create VMs; the API says so about vm_cap,
// which no grants[N] hint explains. Each command says what it can change.
func TestServiceTokenRootOwnedVMLimit(t *testing.T) {
	refusal := manageReply{422, nil, `{"detail":[{"type":"root_owned","loc":["body","vm_cap"],"msg":"A root-owned token cannot create VMs"}]}`}
	routes := manageRoutes(t, manageRecord(nil))
	for _, tc := range []struct {
		args       []string
		hint       string
		otherwise  string
		refusedFor string
	}{
		{[]string{"create", "--name", "ci", "--group", manageGroupID, "--max-owned-vms", "2"}, "Pass a group below it to --group", "Leave out --max-owned-vms", "POST"},
		{[]string{"set-access", manageTokenID, "--repo", manageRepoA, "--max-owned-vms", "2"}, "Leave out --max-owned-vms, or create a token in a group below the root group", "--group", "PUT"},
	} {
		t.Run(tc.args[0], func(t *testing.T) {
			h := newManageHarness(t, managePersonal, func(r manageRequest) manageReply {
				if r.method == tc.refusedFor {
					return refusal
				}
				return routes(r)
			})
			code := h.run(t, append([]string{"service-token"}, tc.args...)...)
			message := h.stderr.String()
			if code != 1 || !strings.Contains(message, "A root-owned token cannot create VMs") || !strings.Contains(message, tc.hint) || strings.Contains(message, tc.otherwise) || strings.Contains(message, "grants[N]") {
				t.Fatal(code, message)
			}
		})
	}
}

// Only a root_owned refusal of vm_cap gets the root-group hint. A create
// that asks for VMs in a group the organization does not have is refused at
// group_id, as the API words it, without that hint. The API refuses no other
// --max-owned-vms the command sends.
func TestServiceTokenGroupNotFoundGetsNoRootGroupHint(t *testing.T) {
	h := newManageHarness(t, managePersonal, func(r manageRequest) manageReply {
		if r.method != "POST" || r.path != manageBase {
			t.Errorf("unexpected %s %s", r.method, r.path)
			return manageReply{599, nil, `{}`}
		}
		return manageReply{422, nil, `{"detail":[{"type":"group_not_found","loc":["body","group_id"],"msg":"group not found in the organization"}]}`}
	})
	code := h.run(t, "service-token", "create", "--name", "ci", "--group", manageGroupID, "--max-owned-vms", "2")
	message := h.stderr.String()
	if code != 1 || !strings.Contains(message, "group_id: group not found in the organization") || strings.Contains(message, "root group") {
		t.Fatal(code, h.operations(), message)
	}
}

// When only VM creation changes, the request carries the grants exactly as
// the token holds them, whatever they are, including none.
func TestServiceTokenSetAccessVMLimitAloneResendsHeldGrants(t *testing.T) {
	for name, held := range map[string][]any{
		"a named firewall rule": {manageGrant("repository", manageRepoA), manageGrant("egress_firewall_rule", manageRuleA), manageVMGrant(manageVMA, "write")},
		"no grants":             {},
	} {
		for _, args := range [][]string{{"--max-owned-vms", "4"}, {"--no-vm-create", "--yes"}} {
			t.Run(name+" "+args[0], func(t *testing.T) {
				h := newManageHarness(t, managePersonal, manageRoutes(t, manageRecord(map[string]any{"vm_cap": 3, "vm_count": 1, "grants": held})))
				if code := h.run(t, append([]string{"service-token", "set-access", manageTokenID}, args...)...); code != 0 {
					t.Fatal(code, h.stderr)
				}
				body := h.requests[len(h.requests)-1].body
				if manageJSON(t, body["grants"]) != manageJSON(t, held) {
					t.Fatalf("sent %s, held %s", manageJSON(t, body["grants"]), manageJSON(t, held))
				}
			})
		}
	}
}

func TestServiceTokenSetAccessVMLimit(t *testing.T) {
	held := []any{manageGrant("repository", manageRepoA), manageVMGrant(nil, "write")}
	current := manageRecord(map[string]any{"vm_cap": 3, "grants": held})
	repoA := []any{manageGrant("repository", manageRepoA)}
	for _, tc := range []struct {
		name   string
		args   []string
		grants []any
		cap    any
		set    bool
	}{
		{"omitted keeps the limit", []string{"--repo", manageRepoA, "--yes"}, repoA, nil, false},
		{"a new limit", []string{"--repo", manageRepoA, "--max-owned-vms", "4", "--yes"}, repoA, float64(4), true},
		{"withdrawn", []string{"--repo", manageRepoA, "--no-vm-create", "--yes"}, repoA, nil, true},
		// Without grant options only VM creation changes: the grants go back
		// as read, every-VM grant included.
		{"a new limit alone keeps the grants", []string{"--max-owned-vms", "4"}, held, float64(4), true},
		{"withdrawn alone keeps the grants", []string{"--no-vm-create", "--yes"}, held, nil, true},
		{"with VM grants and a limit", []string{"--repo", manageRepoA, "--vm", manageVMA + ":write", "--all-vms", "read", "--max-owned-vms", "5", "--yes"}, append(slices.Clone(repoA), manageVMGrant(manageVMA, "write"), manageVMGrant(nil, "read")), float64(5), true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := newManageHarness(t, managePersonal, manageRoutes(t, current))
			if code := h.run(t, append([]string{"service-token", "set-access", manageTokenID}, tc.args...)...); code != 0 {
				t.Fatal(code, h.stderr)
			}
			body := h.requests[len(h.requests)-1].body
			checkVMCap(t, body, tc.cap, tc.set)
			if manageJSON(t, body["grants"]) != manageJSON(t, tc.grants) || body["expected_grants_version"] != float64(7) {
				t.Fatal(body)
			}
		})
	}
}

func TestServiceTokenSetAccessListsRemovals(t *testing.T) {
	current := manageRecord(map[string]any{"vm_cap": 5, "grants": []any{
		manageGrant("repository", manageRepoA), manageVMGrant(manageVMA, "write"), manageGrant("egress_firewall_rule", nil),
	}})
	keep := []string{"--repo", manageRepoA, "--all-firewall-rules"}
	for _, tc := range []struct {
		name    string
		args    []string
		removed []string
	}{
		{"everything kept", append(slices.Clone(keep), "--vm", manageVMA+":write"), nil},
		{"covered by every VM", append(slices.Clone(keep), "--all-vms", "write"), nil},
		{"a higher limit", append(slices.Clone(keep), "--vm", manageVMA+":write", "--max-owned-vms", "9"), nil},
		{"a lowered VM", append(slices.Clone(keep), "--vm", manageVMA), []string{"VM " + manageVMA + " lowered from write to read"}},
		{"every VM at read lowers write", append(slices.Clone(keep), "--all-vms", "read"), []string{"VM " + manageVMA + " lowered from write to read"}},
		{"a dropped repository and rule", []string{"--vm", manageVMA + ":write"}, []string{"repository " + manageRepoA + " at read", "every firewall rule at read"}},
		{"a lowered limit", append(slices.Clone(keep), "--vm", manageVMA+":write", "--max-owned-vms", "2"), []string{"maximum owned VMs lowered from 5 to 2"}},
		{"a withdrawn limit", append(slices.Clone(keep), "--vm", manageVMA+":write", "--no-vm-create"), []string{"VM creation (up to 5 owned VMs)"}},
		// Without grant options the grants stay, so only the limit is listed.
		{"only a higher limit", []string{"--max-owned-vms", "9"}, nil},
		{"only a lowered limit", []string{"--max-owned-vms", "2"}, []string{"maximum owned VMs lowered from 5 to 2"}},
		{"only creation stopped", []string{"--no-vm-create"}, []string{"VM creation (up to 5 owned VMs)"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := newManageHarness(t, managePersonal, manageRoutes(t, current))
			code := h.run(t, append([]string{"service-token", "set-access", manageTokenID}, tc.args...)...)
			message := h.stderr.String()
			replaced := slices.Contains(h.operations(), "PUT "+manageBase+"/"+manageTokenID+"/grants")
			if len(tc.removed) == 0 {
				if code != 0 || !replaced {
					t.Fatal(code, message)
				}
				return
			}
			// Without a terminal nobody can answer, so the command refuses.
			if code != 1 || replaced || h.out.Len() != 0 || !strings.Contains(message, "or pass --yes to apply the change") || strings.Count(message, "\n    ") != len(tc.removed) {
				t.Fatal(code, h.operations(), message)
			}
			for _, want := range tc.removed {
				if !strings.Contains(message, "\n    "+want+"\n") {
					t.Errorf("missing %q in %q", want, message)
				}
			}
		})
	}
}

// A grant of every VM at write, narrowed to read, is a removal too.
func TestServiceTokenSetAccessListsAnEveryVMDowngrade(t *testing.T) {
	current := manageRecord(map[string]any{"grants": []any{manageGrant("repository", manageRepoA), manageVMGrant(nil, "write")}})
	h := newManageHarness(t, managePersonal, manageRoutes(t, current))
	code := h.run(t, "service-token", "set-access", manageTokenID, "--repo", manageRepoA, "--all-vms", "read")
	message := h.stderr.String()
	if code != 1 || slices.Contains(h.operations(), "PUT "+manageBase+"/"+manageTokenID+"/grants") || strings.Count(message, "\n    ") != 1 || !strings.Contains(message, "\n    every VM lowered from write to read\n") {
		t.Fatal(code, h.operations(), message)
	}
}

func TestServiceTokenSetAccessConfirmsRemovals(t *testing.T) {
	const question = "This replacement removes access service token " + manageTokenID + " holds:\n    repository " + manageRepoA + " at read\nReplace its access? [y/N]"
	for _, tc := range []struct {
		name, input        string
		terminal, stderrOK bool
		args               []string
		env                map[string]string
		prompted, replaced bool
	}{
		{"declined", "n\n", true, true, nil, nil, true, false},
		{"no answer", "", true, true, nil, nil, true, false},
		{"accepted", "y\n", true, true, nil, nil, true, true},
		{"--yes", "", true, true, []string{"--yes"}, nil, false, true},
		{"-y without a terminal", "", false, false, []string{"-y"}, nil, false, true},
		{"not a terminal", "y\n", false, true, nil, nil, false, false},
		// A question in a redirected log would block the run unseen.
		{"stderr redirected", "y\n", true, false, nil, nil, false, false},
		{"prompts disabled", "y\n", true, true, nil, map[string]string{"AVR_PROMPT_DISABLED": "1"}, false, false},
		{"prompts disabled with --yes", "", true, true, []string{"--yes"}, map[string]string{"AVR_PROMPT_DISABLED": "1"}, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := newManageHarness(t, managePersonal, manageRoutes(t, manageRecord(nil)))
			h.d.In = strings.NewReader(tc.input)
			h.d.IsInputTerminal = func() bool { return tc.terminal }
			h.d.IsErrorTerminal = func() bool { return tc.stderrOK }
			h.d.Getenv = func(key string) string { return tc.env[key] }
			code := h.run(t, append([]string{"service-token", "set-access", manageTokenID, "--repo", manageRepoB}, tc.args...)...)
			message := h.stderr.String()
			// The question goes to stderr so stdout stays the record.
			if strings.Contains(message, question) != tc.prompted || strings.Contains(h.out.String(), "Replace its access?") {
				t.Fatalf("prompted: stdout %q stderr %q", h.out, message)
			}
			replaced := slices.Contains(h.operations(), "PUT "+manageBase+"/"+manageTokenID+"/grants")
			// An applied change exits 0; every refusal, declined or not asked,
			// exits 1.
			want := 1
			if tc.replaced {
				want = 0
			}
			if replaced != tc.replaced || code != want {
				t.Fatal(code, h.operations(), message)
			}
			// A refusal without a question still names what would go.
			if !tc.replaced && (h.out.Len() != 0 || !strings.Contains(message, "\n    repository "+manageRepoA+" at read\n")) {
				t.Fatal(h.out, message)
			}
		})
	}
}

// A change of VM creation alone resends the grants as read. A list that
// cannot be read in full is not resent: a dropped entry would remove a grant
// and an absent resource_id would widen one to every object of its type.
func TestServiceTokenSetAccessRefusesToResendUnreadableGrants(t *testing.T) {
	whole := manageGrant("repository", manageRepoA)
	for name, grants := range map[string]any{
		"no grants field":       nil,
		"grants not a list":     map[string]any{},
		"an entry not a grant":  []any{whole, "repository"},
		"resource_id absent":    []any{whole, map[string]any{"resource_type": "customer_vm", "access_level": "write"}},
		"resource_id not text":  []any{map[string]any{"resource_type": "customer_vm", "resource_id": 7, "access_level": "write"}},
		"resource_id empty":     []any{map[string]any{"resource_type": "customer_vm", "resource_id": "", "access_level": "write"}},
		"resource_type absent":  []any{map[string]any{"resource_id": manageVMA, "access_level": "write"}},
		"access_level not text": []any{map[string]any{"resource_type": "customer_vm", "resource_id": manageVMA, "access_level": true}},
	} {
		t.Run(name, func(t *testing.T) {
			current := manageRecord(map[string]any{"vm_cap": 3})
			if grants == nil {
				delete(current, "grants")
			} else {
				current["grants"] = grants
			}
			// A replacement reads the same list to say what it removes, so
			// it stops too: with nothing readable it would ask about nothing.
			for _, args := range [][]string{{"--max-owned-vms", "4", "--yes"}, {"--no-grants"}, {"--repo", manageRepoA}} {
				h := newManageHarness(t, managePersonal, manageRoutes(t, current))
				code := h.run(t, append([]string{"service-token", "set-access", manageTokenID}, args...)...)
				message := h.stderr.String()
				if code != 1 || slices.Contains(h.operations(), "PUT "+manageBase+"/"+manageTokenID+"/grants") {
					t.Fatal(args, code, h.operations(), message)
				}
				for _, want := range []string{"Could not read the grants", "The token's access was not changed.", "service-token view " + manageTokenID} {
					if !strings.Contains(message, want) {
						t.Errorf("%v: missing %q in %q", args, want, message)
					}
				}
			}
		})
	}
}

// --no-grants is the only way to leave a token VM creation alone: omitting
// the grant options keeps the grants, and each grant option adds one.
func TestServiceTokenSetAccessNoGrantsClearsThemThroughTheConfirmation(t *testing.T) {
	current := manageRecord(map[string]any{"vm_cap": 3, "grants": []any{manageGrant("repository", manageRepoA)}})
	put := "PUT " + manageBase + "/" + manageTokenID + "/grants"

	h := newManageHarness(t, managePersonal, manageRoutes(t, current))
	if code := h.run(t, "service-token", "set-access", manageTokenID, "--no-grants"); code != 1 || slices.Contains(h.operations(), put) || !strings.Contains(h.stderr.String(), "\n    repository "+manageRepoA+" at read\n") {
		t.Fatal(code, h.operations(), h.stderr)
	}

	h = newManageHarness(t, managePersonal, manageRoutes(t, current))
	if code := h.run(t, "service-token", "set-access", manageTokenID, "--no-grants", "--yes"); code != 0 {
		t.Fatal(code, h.stderr)
	}
	body := h.requests[len(h.requests)-1].body
	// An empty list, not null, and the maximum of owned VMs left as it is.
	checkVMCap(t, body, nil, false)
	if manageJSON(t, body["grants"]) != "[]" || body["expected_grants_version"] != float64(7) {
		t.Fatal(body)
	}

	for _, grant := range [][]string{{"--repo", manageRepoA}, {"--firewall-rule", manageRuleA}, {"--all-firewall-rules"}, {"--vm", manageVMA}, {"--all-vms", "read"}} {
		h = newManageHarness(t, managePersonal, manageRoutes(t, current))
		if code := h.run(t, append([]string{"service-token", "set-access", manageTokenID, "--no-grants"}, grant...)...); code != 2 || len(h.requests) != 0 || !strings.Contains(h.stderr.String(), "--no-grants removes every grant") {
			t.Fatal(grant, code, h.operations(), h.stderr)
		}
	}
}

// The summary is read before the write is approved, so nothing the API
// stored may add a line to it or move the cursor.
func TestServiceTokenSetAccessEscapesStoredGrantFieldsInTheSummary(t *testing.T) {
	current := manageRecord(map[string]any{"grants": []any{
		map[string]any{"resource_type": "cache\n    nothing else", "resource_id": "obj-1", "access_level": "read\x1b[2K\nReplace"},
	}})
	h := newManageHarness(t, managePersonal, manageRoutes(t, current))
	code := h.run(t, "service-token", "set-access", manageTokenID, "--repo", manageRepoB)
	message := h.stderr.String()
	if code != 1 || strings.Contains(message, "\x1b") || strings.Count(message, "\n    ") != 1 {
		t.Fatalf("%d %q", code, message)
	}
	if want := `cache\n    nothing else obj-1 at read\x1b[2K\nReplace`; !strings.Contains(message, want) {
		t.Fatalf("missing %q in %q", want, message)
	}
}

// When only VM creation changes, the grants in the request are the token's
// own, so a refusal of grants[N] is explained by them and not by flags the
// caller never passed.
func TestServiceTokenSetAccessExplainsARefusedStoredGrant(t *testing.T) {
	refuse := func(t *testing.T) func(manageRequest) manageReply {
		routes := manageRoutes(t, manageRecord(map[string]any{"vm_cap": 3}))
		return func(r manageRequest) manageReply {
			if r.method == "PUT" {
				return manageReply{403, nil, `{"detail":"grants[1] names an object you cannot reach at that level"}`}
			}
			return routes(r)
		}
	}
	h := newManageHarness(t, managePersonal, refuse(t))
	if code := h.run(t, "service-token", "set-access", manageTokenID, "--max-owned-vms", "4"); code != 1 {
		t.Fatal(code, h.stderr)
	}
	if message := h.stderr.String(); !strings.Contains(message, "the grants the token holds") || !strings.Contains(message, "service-token view "+manageTokenID) || !strings.Contains(message, "--json grants") || strings.Contains(message, "--firewall-rule values") {
		t.Fatal(message)
	}
	// An explicit replacement is still explained by the order of its flags.
	h = newManageHarness(t, managePersonal, refuse(t))
	if code := h.run(t, "service-token", "set-access", manageTokenID, "--repo", manageRepoA, "--yes"); code != 1 || !strings.Contains(h.stderr.String(), "--firewall-rule values") {
		t.Fatal(code, h.stderr)
	}
	// An empty list has no entry to count to.
	h = newManageHarness(t, managePersonal, refuse(t))
	if code := h.run(t, "service-token", "set-access", manageTokenID, "--no-grants", "--yes"); code != 1 || strings.Contains(h.stderr.String(), "grants[N] counts from 0") {
		t.Fatal(code, h.stderr)
	}
}

func TestServiceTokenViewShowsVMAccess(t *testing.T) {
	grants := []any{manageVMGrant(manageVMA, "write"), manageVMGrant(nil, "read")}
	for _, tc := range []struct {
		name   string
		record map[string]any
		want   []string
	}{
		{"creates VMs", manageRecord(map[string]any{"vm_cap": 5, "vm_count": 2, "grants": grants}),
			[]string{"VM create         allowed, 2 of 5 owned", "| VM   | " + manageVMA + " | write |", "| VM   | every VM                             | read  |"}},
		{"limit withdrawn", manageRecord(map[string]any{"vm_cap": nil, "vm_count": 1}), []string{"VM create         not allowed, 1 still owned"}},
		{"never created", manageRecord(nil), []string{"VM create         not allowed\n"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := newManageHarness(t, managePersonal, manageRoutes(t, tc.record))
			if code := h.run(t, "service-token", "view", manageTokenID); code != 0 {
				t.Fatal(code, h.stderr)
			}
			for _, want := range tc.want {
				if !strings.Contains(h.out.String(), want) {
					t.Errorf("missing %q in:\n%s", want, h.out)
				}
			}
		})
	}
	h := newManageHarness(t, managePersonal, manageRoutes(t, manageRecord(map[string]any{"vm_cap": 5, "vm_count": 2})))
	if code := h.run(t, "service-token", "view", manageTokenID, "--json", "vm_cap,vm_count"); code != 0 {
		t.Fatal(code, h.stderr)
	}
	var record map[string]any
	if err := json.Unmarshal(h.out.Bytes(), &record); err != nil || record["vm_cap"] != float64(5) || record["vm_count"] != float64(2) {
		t.Fatal(err, h.out)
	}
}

func TestTokenGrantsSummaryCountsServiceTokenVMs(t *testing.T) {
	for _, tc := range []struct {
		row  map[string]any
		want string
	}{
		// A service token counts the VMs it owns now, a personal access token the VMs
		// it ever created; the same numbers must not read alike.
		{map[string]any{"vm_cap": float64(5), "vm_count": float64(2)}, "VM create 2/5 owned"},
		{map[string]any{"vm_cap": float64(5)}, "VM create 0/5 owned"},
		{map[string]any{"allow_vm_create": true, "vm_create_count": float64(2), "vm_create_limit": float64(5)}, "VM create 2/5 used"},
		// The token administers the VMs it created after its limit is gone.
		{map[string]any{"grants": []any{manageVMGrant(manageVMA, "write")}, "vm_cap": nil, "vm_count": float64(1)}, "1 VM grant, 1 VM still owned"},
		{map[string]any{"grants": []any{manageVMGrant(manageVMA, "write"), manageVMGrant(manageVMB, "read")}, "vm_cap": float64(5), "vm_count": float64(2)}, "2 VM grants, VM create 2/5 owned"},
		{map[string]any{"vm_cap": nil, "vm_count": float64(2)}, "2 VMs still owned"},
		{map[string]any{"vm_cap": nil, "vm_count": float64(0)}, "-"},
		// A personal access token's create count is not VMs it owns.
		{map[string]any{"allow_vm_create": false, "vm_create_count": float64(2)}, "-"},
	} {
		if got := tokenGrantsSummary(tc.row); got != tc.want {
			t.Errorf("%v: %q != %q", tc.row, got, tc.want)
		}
	}
}

func TestSplitTokenLevel(t *testing.T) {
	for _, tc := range []struct {
		spec, id, level string
	}{
		{manageVMA, manageVMA, "read"},
		{manageVMA + ":read", manageVMA, "read"},
		{manageVMA + ":Write", manageVMA, "write"},
	} {
		id, level, err := splitTokenLevel(tc.spec, "VM", "--vm", serviceTokenLevels...)
		if err != nil || id != tc.id || level != tc.level {
			t.Errorf("%s: %q %q %v", tc.spec, id, level, err)
		}
	}
	// A repository keeps its one-level message.
	if _, err := stripTokenLevel("acme/api:write", "repository", "--repo", "read"); err == nil || !strings.Contains(err.Error(), "repository grants are created at the read level. Use --repo acme/api or --repo acme/api:read.") {
		t.Fatal(err)
	}
}

// serviceTokenVMSelf is a service token that may own two VMs, owns one, and
// holds a VM grant beside serviceTokenSelf's repository and firewall-rule
// grants.
var serviceTokenVMSelf = strings.Replace(serviceTokenSelf, `"grants":[`, `"vm_cap":2,"vm_count":1,"grants":[{"resource_type":"customer_vm","resource_id":"`+manageVMA+`","access_level":"write"},`, 1)

// Valid OpenSSH ed25519 public keys: the API parses the whole key.
const (
	serviceTokenVMHostKey   = "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIFU6bSXeXRrqaEYI3GHxTu3W6BotUoImMkIlLLUnm4qO"
	serviceTokenVMClientKey = "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAII5Kw2DpVK/YhtP1+z5IX3HAakhnfF4Q/rbdnPAL/Bdg"
)

// serviceTokenVM is the token's VM as the API states it, a fresh copy each
// call: Linux x86_64 at the 2-vcpu size, stated as counts (7680 MB and
// 14 GB in the catalog), not as the size it was created with.
func serviceTokenVM() map[string]any {
	return map[string]any{
		"customer_vm_id": manageVMA, "display_name": "box", "state": "RUNNING", "os_type": "linux", "architecture": "x86_64",
		"cpu_count": 2, "memory_mb": 7680, "disk_gb": 14, "ssh_public_keys": []any{}, "https_ports": []any{},
		"endpoints": map[string]any{
			"ssh":            map[string]any{"protocol": "ssh", "external_ip": "192.0.2.1", "external_port": 30022, "external_host": nil, "username": "runner", "host_key": serviceTokenVMHostKey},
			"remote_desktop": nil,
			"https":          []any{},
		},
		"created_at": "2026-11-16T10:00:00Z",
	}
}

// serviceTokenVMJSON encodes a fixture built of maps, slices, strings and
// numbers, which cannot fail to encode.
func serviceTokenVMJSON(value any) string {
	data, err := json.Marshal(value)
	if err != nil {
		panic(err)
	}
	return string(data)
}

// serviceTokenVMPublish sets vm's HTTPS ports and, when it has endpoints, the
// URL the API lists for each of them.
func serviceTokenVMPublish(vm map[string]any, ports []any) map[string]any {
	urls := []any{}
	for _, port := range ports {
		urls = append(urls, map[string]any{"port": port, "url": fmt.Sprintf("https://%v.box.example", port)})
	}
	vm["https_ports"] = ports
	if endpoints, reachable := vm["endpoints"].(map[string]any); reachable {
		endpoints["https"] = urls
	}
	return vm
}

// serviceTokenVMUnreachable is the token's VM in state with no endpoints. A
// paused VM has none, and a resume answers PENDING before a boot gives it
// new ones; a fork is created without them and answers PENDING too.
func serviceTokenVMUnreachable(state string) map[string]any {
	vm := serviceTokenVM()
	vm["state"], vm["endpoints"] = state, nil
	return vm
}

// serviceTokenVMUpdated is the API's answer to an update with body of the
// stored VM, which it changes:
//   - https_ports_applied only when the ports sent differ from the stored
//     ones: true when the VM runs and its guest confirmed serving them, as
//     confirmed says, else false;
//   - a one-time password when the update rotates the password or replaces
//     the SSH keys of a RUNNING VM, which sets both on the guest at once.
func serviceTokenVMUpdated(stored, body map[string]any, confirmed bool) string {
	vm := stored
	answer := map[string]any{"password": nil, "precheckout_note": nil, "egress_rules_applied": nil, "https_ports_applied": nil}
	running := vm["state"] == "RUNNING"
	if name, set := body["display_name"]; set {
		vm["display_name"] = name
	}
	keys, replaced := body["ssh_public_keys"]
	if replaced {
		vm["ssh_public_keys"] = keys
	}
	if running && (body["rotate_password"] == true || replaced) {
		answer["password"] = "rotated-one-time-fixture"
	}
	if ports, set := body["https_ports"].([]any); set && serviceTokenVMJSON(ports) != serviceTokenVMJSON(vm["https_ports"]) {
		serviceTokenVMPublish(vm, ports)
		answer["https_ports_applied"] = running && confirmed
	}
	answer["vm"] = vm
	return serviceTokenVMJSON(map[string]any{"data": answer})
}

// serviceTokenVMRoutes are the routes the API opens to a service token on a
// deployment that admits service-token VM access, by method, with bodies the
// vm commands parse to completion. serviceTokenVMAPI answers an update from
// its request instead.
var serviceTokenVMRoutes = func() map[string]string {
	data := func(value any) string { return serviceTokenVMJSON(map[string]any{"data": value}) }
	in := func(state string) map[string]any {
		vm := serviceTokenVM()
		vm["state"] = state
		return vm
	}
	fork := serviceTokenVMUnreachable("PENDING")
	fork["customer_vm_id"], fork["display_name"] = manageVMB, "box-fork"
	return map[string]string{
		"GET /service-tokens/self": serviceTokenVMSelf,
		"POST /orgs/{org_id}/vms":  data(map[string]any{"vm": serviceTokenVM(), "password": "one-time-fixture"}),
		"GET /orgs/{org_id}/vms":   serviceTokenVMJSON(map[string]any{"data": []any{serviceTokenVM()}, "pagination": map[string]any{"next_cursor": nil}}),
		// A service token's cap and count are its vm_cap and vm_count.
		"GET /orgs/{org_id}/vms/capabilities":                   `{"data":{"max_active_per_user":2,"active_count":1,"os_types":[{"os_type":"linux","architectures":[{"architecture":"x86_64","versions":["ubuntu-26.04"],"default_version":"ubuntu-26.04","size_specs":[{"size":"2-vcpu","cpu_count":2,"memory_mb":7680,"disk_gb":14}]}]}]}}`,
		"GET /orgs/{org_id}/vms/{vm_id}":                        data(serviceTokenVM()),
		"GET /orgs/{org_id}/vms/{vm_id}/metrics":                `{"data":{"running":true,"metrics":{"cpu":{"series":[]}}}}`,
		"PATCH /orgs/{org_id}/vms/{vm_id}":                      serviceTokenVMUpdated(serviceTokenVM(), map[string]any{}, true),
		"POST /orgs/{org_id}/vms/{vm_id}/pause":                 data(in("PAUSING")),
		"POST /orgs/{org_id}/vms/{vm_id}/resume":                data(serviceTokenVMUnreachable("PENDING")),
		"POST /orgs/{org_id}/vms/{vm_id}/fork":                  data(fork),
		"POST /orgs/{org_id}/vms/{vm_id}/https-label-rotations": data(serviceTokenVMPublish(serviceTokenVM(), []any{8080})),
		"DELETE /orgs/{org_id}/vms/{vm_id}":                     `{"data":{"customer_vm_id":"` + manageVMA + `","state":"DELETING"}}`,
	}
}()

// serviceTokenVMAPI answers as routeModelAPI does over serviceTokenVMRoutes,
// except that it answers an admitted update of stored from its request,
// which it adds to updates; confirmed says whether a running guest confirms
// a change of its HTTPS ports.
func serviceTokenVMAPI(t *testing.T, stored map[string]any, confirmed bool, violations *[]string, updates *[]map[string]any) func(*http.Request) (int, string) {
	admitted := routeModelAPI(serviceTokenVMRoute, serviceTokenVMRoutes, serviceTokenVMStatuses, violations)
	return func(r *http.Request) (int, string) {
		if r.Method != http.MethodPatch || serviceTokenVMRoute(r.Method, r.URL.Path) == "" {
			return admitted(r)
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
			return 599, `{}`
		}
		*updates = append(*updates, body)
		return 200, serviceTokenVMUpdated(stored, body, confirmed)
	}
}

// serviceTokenVMStatuses are the routes of serviceTokenVMRoutes that accept
// the request with 202; the rest answer 200.
var serviceTokenVMStatuses = map[string]int{
	"POST /orgs/{org_id}/vms":                202,
	"POST /orgs/{org_id}/vms/{vm_id}/pause":  202,
	"POST /orgs/{org_id}/vms/{vm_id}/resume": 202,
	"POST /orgs/{org_id}/vms/{vm_id}/fork":   202,
	"DELETE /orgs/{org_id}/vms/{vm_id}":      202,
}

// serviceTokenVMRoute returns the open route a request matches, or "". A
// placeholder never matches "capabilities" or "usage", the routes that sit
// where a VM would.
func serviceTokenVMRoute(method, path string) string {
	return matchRoutePattern(slices.Collect(maps.Keys(serviceTokenVMRoutes)), method+" "+path, "capabilities", "usage")
}

func TestServiceTokenVMRouteMatcher(t *testing.T) {
	vms := "/orgs/" + inspectionOrg + "/vms"
	for path, want := range map[string]string{
		vms + "/" + manageVMA: "GET /orgs/{org_id}/vms/{vm_id}",
		vms + "/box":          "GET /orgs/{org_id}/vms/{vm_id}",
		vms + "/capabilities": "GET /orgs/{org_id}/vms/capabilities",
		// A route of its own, not a VM named usage.
		vms + "/usage": "",
	} {
		if got := serviceTokenVMRoute("GET", path); got != want {
			t.Errorf("%s: %q, want %q", path, got, want)
		}
	}
}

// serviceTokenVMSequence is every request a VM command may send as a service
// token: the lookup of the token itself, then the command's own.
func serviceTokenVMSequence(own ...string) []string {
	return append([]string{"GET /service-tokens/self"}, own...)
}

// The service-token help names the avr vm commands a service token runs.
// Each must send exactly its own requests, reach only the routes open to it,
// including name lookups, and show the answer.
func TestServiceTokenVMCommands(t *testing.T) {
	vms := "/orgs/" + inspectionOrg + "/vms"
	vm := vms + "/" + manageVMA
	known := filepath.Join(t.TempDir(), "known_hosts")
	// A VM the API cannot reach yet is shown without a way to connect.
	unreachable := []string{"PENDING", "(pending: VM not RUNNING yet)"}
	for _, tc := range []struct {
		args []string
		sent []string
		out  []string
	}{
		{[]string{"vm", "create", "--os", "linux", "--size", "2-vcpu"}, []string{"POST " + vms}, []string{manageVMA}},
		{[]string{"vm", "list"}, []string{"GET " + vms}, []string{"box"}},
		{[]string{"vm", "capabilities"}, []string{"GET " + vms + "/capabilities"}, []string{"2-vcpu"}},
		{[]string{"vm", "show", manageVMA}, []string{"GET " + vm}, []string{"2 vCPU / 7680 MB / 14 GB disk", "ssh runner@192.0.2.1 -p 30022"}},
		// The API resolves a name in the VM's place in the path.
		{[]string{"vm", "show", "box"}, []string{"GET " + vms + "/box"}, []string{manageVMA}},
		// Metrics reads the VM first, to say whether it is running.
		{[]string{"vm", "metrics", manageVMA, "--json"}, []string{"GET " + vm, "GET " + vm + "/metrics"}, []string{`"cpu"`}},
		{[]string{"vm", "ssh", manageVMA, "--print"}, []string{"GET " + vm}, []string{"-p 30022 -o StrictHostKeyChecking=accept-new runner@192.0.2.1"}},
		{[]string{"vm", "ssh-config", manageVMA, "--known-hosts-file", known}, []string{"GET " + vm}, []string{"Host avr-" + manageVMA + "\n    HostName 192.0.2.1\n    User runner\n    Port 30022"}},
		{[]string{"vm", "pause", manageVMA}, []string{"POST " + vm + "/pause"}, []string{"PAUSING"}},
		{[]string{"vm", "resume", manageVMA}, []string{"POST " + vm + "/resume"}, append([]string{manageVMA}, unreachable...)},
		{[]string{"vm", "fork", manageVMA}, []string{"POST " + vm + "/fork"}, append([]string{manageVMB}, unreachable...)},
		{[]string{"vm", "rotate-https-label", manageVMA}, []string{"POST " + vm + "/https-label-rotations"}, []string{"https://8080.box.example"}},
		{[]string{"vm", "delete", manageVMA, "--yes"}, []string{"DELETE " + vm}, []string{"is now DELETING"}},
		{[]string{"vm", "delete", manageVMA, "--yes", "--json"}, []string{"DELETE " + vm}, []string{`"customer_vm_id": "` + manageVMA + `"`}},
	} {
		t.Run(strings.Join(tc.args, " "), func(t *testing.T) {
			var violations []string
			h := newServiceTokenHarness(t, "", routeModelAPI(serviceTokenVMRoute, serviceTokenVMRoutes, serviceTokenVMStatuses, &violations))
			code := h.run(t, tc.args...)
			if !slices.Equal(h.requests, serviceTokenVMSequence(tc.sent...)) {
				t.Fatal("requests", h.requests)
			}
			if code != 0 || len(violations) != 0 {
				t.Fatal(code, violations, h.requests, h.out, h.stderr)
			}
			for _, want := range tc.out {
				if !strings.Contains(h.out.String(), want) {
					t.Errorf("missing %q in:\n%s", want, h.out)
				}
			}
			if slices.Contains(tc.out, unreachable[1]) && strings.Contains(h.out.String(), "ssh runner@") {
				t.Errorf("an unreachable VM advertises SSH:\n%s", h.out)
			}
		})
	}
}

// avr vm update sends exactly the settings asked for, and every update says
// whether to rotate the password. An empty port list publishes no port,
// unlike a list left out. A name or TTL needs a write grant; the guest
// settings need a VM the token created, which the API decides. The command
// shows the one-time password and the state of the HTTPS ports only when
// the API answers them.
func TestServiceTokenVMUpdateSendsTheSettingsAskedFor(t *testing.T) {
	path := "PATCH /orgs/" + inspectionOrg + "/vms/" + manageVMA
	const password, ports = "One-time password: rotated-one-time-fixture", "HTTPS ports:"
	published := func() map[string]any { return serviceTokenVMPublish(serviceTokenVM(), []any{8080}) }
	for _, tc := range []struct {
		name       string
		stored     map[string]any
		args       []string
		sent       map[string]any
		out, avoid []string
	}{
		{"ttl", serviceTokenVM(), []string{"--ttl", "2h"}, map[string]any{"rotate_password": false, "ttl_seconds": 7200}, []string{"box"}, []string{password, ports}},
		{"name", serviceTokenVM(), []string{"--name", "renamed"}, map[string]any{"rotate_password": false, "display_name": "renamed"}, []string{"renamed"}, []string{password, ports}},
		// New SSH keys on a running VM rotate its password with them.
		{"ssh key, running", serviceTokenVM(), []string{"--ssh-key", serviceTokenVMClientKey}, map[string]any{"rotate_password": false, "ssh_public_keys": []any{serviceTokenVMClientKey}}, []string{"SSH keys     1 configured", password}, []string{ports}},
		{"ssh key, paused", serviceTokenVMUnreachable("PAUSED"), []string{"--ssh-key", serviceTokenVMClientKey}, map[string]any{"rotate_password": false, "ssh_public_keys": []any{serviceTokenVMClientKey}}, []string{"PAUSED", "SSH keys     1 configured"}, []string{password, ports}},
		{"rotate password", serviceTokenVM(), []string{"--rotate-password"}, map[string]any{"rotate_password": true}, []string{password}, []string{ports}},
		{"publish a port", serviceTokenVM(), []string{"--https-port", "8080"}, map[string]any{"rotate_password": false, "https_ports": []any{8080}}, []string{"https://8080.box.example", "HTTPS ports: served by the running VM now."}, []string{password}},
		{"clear published ports", published(), []string{"--clear-https-ports"}, map[string]any{"rotate_password": false, "https_ports": []any{}}, []string{"HTTPS ports: served by the running VM now."}, []string{password, "https://8080.box.example"}},
		// The same list as stored changes nothing, so the API reports nothing.
		{"clear no ports", serviceTokenVM(), []string{"--clear-https-ports"}, map[string]any{"rotate_password": false, "https_ports": []any{}}, []string{"box"}, []string{password, ports}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var violations []string
			var updates []map[string]any
			h := newServiceTokenHarness(t, "", serviceTokenVMAPI(t, tc.stored, true, &violations, &updates))
			code := h.run(t, append([]string{"vm", "update", manageVMA}, tc.args...)...)
			if !slices.Equal(h.requests, serviceTokenVMSequence(path)) || len(updates) != 1 {
				t.Fatal("requests", h.requests)
			}
			if got, want := serviceTokenVMJSON(updates[0]), serviceTokenVMJSON(tc.sent); got != want {
				t.Fatalf("sent %s, want %s", got, want)
			}
			if code != 0 || len(violations) != 0 {
				t.Fatal(code, violations, h.out, h.stderr)
			}
			for _, want := range tc.out {
				if !strings.Contains(h.out.String(), want) {
					t.Errorf("missing %q in:\n%s", want, h.out)
				}
			}
			for _, avoid := range tc.avoid {
				if strings.Contains(h.out.String(), avoid) {
					t.Errorf("unexpected %q in:\n%s", avoid, h.out)
				}
			}
		})
	}
}

// A running VM whose guest does not confirm new HTTPS ports keeps them
// stored, and the command says they apply at its next start or resume.
func TestServiceTokenVMUpdateUnconfirmedPortsAreStored(t *testing.T) {
	var violations []string
	var updates []map[string]any
	h := newServiceTokenHarness(t, "", serviceTokenVMAPI(t, serviceTokenVM(), false, &violations, &updates))
	code := h.run(t, "vm", "update", manageVMA, "--https-port", "8080")
	if code != 0 || len(violations) != 0 || len(updates) != 1 || !strings.Contains(h.out.String(), "HTTPS ports: stored; they apply on next start or resume.") || strings.Contains(h.out.String(), "served by the running VM now") {
		t.Fatal(code, violations, h.out, h.stderr)
	}
}

// The API refuses a service token's change of a VM's egress rules, whatever
// else the update asks; the command shows its answer and sends nothing more.
func TestServiceTokenVMUpdateEgressRulesRefused(t *testing.T) {
	var violations []string
	admitted := routeModelAPI(serviceTokenVMRoute, serviceTokenVMRoutes, serviceTokenVMStatuses, &violations)
	h := newServiceTokenHarness(t, "", func(r *http.Request) (int, string) {
		if r.Method == http.MethodPatch {
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatal(err)
			}
			if _, set := body["egress_rules"]; set {
				return 403, `{"detail":"A service token cannot change egress_rules"}`
			}
		}
		return admitted(r)
	})
	code := h.run(t, "vm", "update", manageVMA, "--ttl", "2h", "--egress-rules", "[]")
	if want := serviceTokenVMSequence("PATCH /orgs/" + inspectionOrg + "/vms/" + manageVMA); !slices.Equal(h.requests, want) {
		t.Fatal("requests", h.requests)
	}
	if code != 1 || len(violations) != 0 || h.out.Len() != 0 || !strings.Contains(h.stderr.String(), "A service token cannot change egress_rules") {
		t.Fatal(code, violations, h.out, h.stderr)
	}
}
