package commands

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// The API's wire form of the two grants that name no object: resource_id is
// an explicit null and the level is always read.
const (
	analyticsGrantJSON    = `{"access_level":"read","resource_id":null,"resource_type":"analytics"}`
	billingUsageGrantJSON = `{"access_level":"read","resource_id":null,"resource_type":"billing_usage"}`
)

const analyticsWithoutRepositories = "this selection grants none, so the token reads no analytics"

// manageRuleOptions is count distinct --firewall-rule options, to fill a
// selection up to the grant limit.
func manageRuleOptions(count int) []string {
	var options []string
	for i := range count {
		options = append(options, "--firewall-rule", fmt.Sprintf("efr-"+"019a0000000070008000%012x", i))
	}
	return options
}

func TestServiceTokenCreateSendsAnalyticsAndBillingUsageGrants(t *testing.T) {
	repoA := manageJSON(t, manageGrant("repository", manageRepoA))
	repoB := manageJSON(t, manageGrant("repository", manageRepoB))
	rule := manageJSON(t, manageGrant("egress_firewall_rule", manageRuleA))
	vm := manageJSON(t, manageVMGrant(manageVMA, "write"))
	allVMs := manageJSON(t, manageVMGrant(nil, "read"))
	for _, tc := range []struct {
		name string
		args []string
		want []string
		// The API accepts analytics on a token without repositories, which
		// reads nothing; the command says so on standard error.
		warns bool
	}{
		{"analytics alone", []string{"--analytics"}, []string{analyticsGrantJSON}, true},
		{"billing usage alone", []string{"--billing-usage"}, []string{billingUsageGrantJSON}, false},
		{"analytics with other grants but no repository", []string{"--analytics", "--all-vms", "read"}, []string{allVMs, analyticsGrantJSON}, true},
		{"analytics with a repository", []string{"--repo", manageRepoA, "--analytics"}, []string{repoA, analyticsGrantJSON}, false},
		{"billing usage with a repository", []string{"--billing-usage", "--repo", manageRepoA}, []string{repoA, billingUsageGrantJSON}, false},
		{"both with resolved repositories", []string{"--billing-usage", "--analytics", "--repo", "acme/web", "--repo", manageRepoA}, []string{repoB, repoA, analyticsGrantJSON, billingUsageGrantJSON}, false},
		// A refusal names grants[N], and the hint maps N to the options in
		// this order whatever order they were given in.
		{"last, after every other kind", []string{"--billing-usage", "--all-vms", "read", "--analytics", "--vm", manageVMA + ":write", "--firewall-rule", manageRuleA, "--repo", manageRepoA}, []string{repoA, rule, vm, allVMs, analyticsGrantJSON, billingUsageGrantJSON}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := newManageHarness(t, managePersonal, manageRoutes(t, nil))
			if code := h.run(t, append([]string{"service-token", "create", "--name", "ci", "--group", manageGroupID}, tc.args...)...); code != 0 {
				t.Fatal(code, h.stderr)
			}
			last := h.requests[len(h.requests)-1]
			if last.method != "POST" || last.path != manageBase {
				t.Fatal(h.operations())
			}
			if got, want := manageJSON(t, last.body["grants"]), "["+strings.Join(tc.want, ",")+"]"; got != want {
				t.Fatalf("grants %s, want %s", got, want)
			}
			checkVMCap(t, last.body, nil, false)
			if warned := strings.Contains(h.stderr.String(), analyticsWithoutRepositories); warned != tc.warns {
				t.Errorf("warned %v, want %v: %s", warned, tc.warns, h.stderr)
			}
		})
	}
}

// A repository given by its name and its ID makes one grant, so the limit
// counts the repositories as resolved: the API's 100 are reachable, and two
// repositories in the same place are one too many, refused before the write.
func TestServiceTokenGrantLimitCountsResolvedRepositories(t *testing.T) {
	args := append([]string{"service-token", "create", "--name", "ci", "--group", manageGroupID, "--analytics", "--billing-usage", "--repo", "acme/web"}, manageRuleOptions(97)...)
	h := newManageHarness(t, managePersonal, manageRoutes(t, nil))
	if code := h.run(t, append(slices.Clone(args), "--repo", manageRepoB)...); code != 0 {
		t.Fatal(code, h.stderr)
	}
	last := h.requests[len(h.requests)-1]
	if grants, _ := last.body["grants"].([]any); last.method != "POST" || last.path != manageBase || len(grants) != 100 {
		t.Fatal(h.operations(), len(grants))
	}
	h = newManageHarness(t, managePersonal, manageRoutes(t, nil))
	code := h.run(t, append(slices.Clone(args), "--repo", manageRepoA)...)
	if code != 2 || slices.Contains(h.operations(), "POST "+manageBase) || !strings.Contains(h.stderr.String(), "at most 100 grants (got 101)") {
		t.Fatal(code, h.operations(), h.stderr)
	}
}

func TestServiceTokenAnalyticsAndBillingUsageValidation(t *testing.T) {
	create := []string{"create", "--name", "ci", "--group", manageGroupID}
	replace := []string{"set-access", manageTokenID}
	tooMany := append([]string{"--analytics", "--billing-usage"}, manageRuleOptions(99)...)
	// More repositories than fit are refused without a lookup per name; the
	// names differ, so they cannot be one repository.
	var tooManyNames, tooManyIDs []string
	for i := range 101 {
		tooManyNames = append(tooManyNames, "--repo", fmt.Sprintf("acme/repo-%d", i))
		tooManyIDs = append(tooManyIDs, "--repo", fmt.Sprintf("rep-"+"019a0000000070008000%012x", i))
	}
	for _, tc := range []struct {
		args []string
		want string
	}{
		{append(slices.Clone(replace), "--no-grants", "--analytics"), "--no-grants removes every grant; drop the grant options (--repo, --firewall-rule, --all-firewall-rules, --vm, --all-vms, --analytics, --billing-usage)."},
		{append(slices.Clone(replace), "--no-grants", "--billing-usage"), "--no-grants removes every grant; drop the grant options (--repo, --firewall-rule, --all-firewall-rules, --vm, --all-vms, --analytics, --billing-usage)."},
		{replace, "Pass grant options (--repo, --firewall-rule, --all-firewall-rules, --vm, --all-vms, --analytics or --billing-usage) to replace the token's grants"},
		// Each option is one grant toward the limit.
		{append(slices.Clone(create), tooMany...), "at most 100 grants (got 101)"},
		{append(slices.Clone(replace), tooMany...), "at most 100 grants (got 101)"},
		{append(slices.Clone(create), tooManyNames...), "at most 100 grants (got 101)"},
		{append(slices.Clone(replace), tooManyIDs...), "at most 100 grants (got 101)"},
	} {
		h := newManageHarness(t, managePersonal, func(manageRequest) manageReply { t.Error("request sent"); return manageReply{599, nil, "{}"} })
		code := h.run(t, append([]string{"service-token"}, tc.args...)...)
		if code != 2 || len(h.requests) != 0 || !strings.Contains(h.stderr.String(), tc.want) {
			t.Fatal(tc.args, code, h.stderr)
		}
	}
}

func TestServiceTokenSetAccessAnalyticsAndBillingUsage(t *testing.T) {
	repoA := manageGrant("repository", manageRepoA)
	held := []any{repoA, manageGrant("analytics", nil), manageGrant("billing_usage", nil)}
	put := "PUT " + manageBase + "/" + manageTokenID + "/grants"
	want := "[" + manageJSON(t, repoA) + "," + analyticsGrantJSON + "," + billingUsageGrantJSON + "]"
	t.Run("the options replace the selection", func(t *testing.T) {
		current := manageRecord(map[string]any{"grants": []any{repoA, manageVMGrant(manageVMA, "write")}})
		h := newManageHarness(t, managePersonal, manageRoutes(t, current))
		if code := h.run(t, "service-token", "set-access", manageTokenID, "--repo", manageRepoA, "--analytics", "--billing-usage", "--yes"); code != 0 {
			t.Fatal(code, h.stderr)
		}
		body := h.requests[len(h.requests)-1].body
		if got := manageJSON(t, body["grants"]); got != want || body["expected_grants_version"] != float64(7) {
			t.Fatalf("grants %s, want %s; body %v", got, want, body)
		}
	})
	// Without grant options only VM creation changes, and the grants go back
	// as read: a held grant with a null resource_id stays null, and the
	// order is the token's, here unlike the one the options make.
	for _, args := range [][]string{{"--max-owned-vms", "4"}, {"--no-vm-create", "--yes"}} {
		t.Run("VM creation alone keeps them "+args[0], func(t *testing.T) {
			current := manageRecord(map[string]any{"vm_cap": 3, "grants": []any{manageGrant("analytics", nil), manageGrant("billing_usage", nil), repoA}})
			h := newManageHarness(t, managePersonal, manageRoutes(t, current))
			if code := h.run(t, append([]string{"service-token", "set-access", manageTokenID}, args...)...); code != 0 {
				t.Fatal(code, h.stderr)
			}
			body := h.requests[len(h.requests)-1].body
			if got, want := manageJSON(t, body["grants"]), "["+analyticsGrantJSON+","+billingUsageGrantJSON+","+manageJSON(t, repoA)+"]"; got != want {
				t.Fatalf("grants %s, want %s", got, want)
			}
		})
	}
	t.Run("analytics without a repository warns", func(t *testing.T) {
		h := newManageHarness(t, managePersonal, manageRoutes(t, manageRecord(nil)))
		if code := h.run(t, "service-token", "set-access", manageTokenID, "--analytics", "--yes"); code != 0 || !strings.Contains(h.stderr.String(), analyticsWithoutRepositories) {
			t.Fatal(code, h.stderr)
		}
		if got := manageJSON(t, h.requests[len(h.requests)-1].body["grants"]); got != "["+analyticsGrantJSON+"]" {
			t.Fatal(got)
		}
	})
	t.Run("repeating them removes nothing", func(t *testing.T) {
		h := newManageHarness(t, managePersonal, manageRoutes(t, manageRecord(map[string]any{"grants": held})))
		if code := h.run(t, "service-token", "set-access", manageTokenID, "--repo", manageRepoA, "--analytics", "--billing-usage"); code != 0 || !slices.Contains(h.operations(), put) {
			t.Fatal(code, h.operations(), h.stderr)
		}
	})
	// The summary is shown before the write is approved. One read grant is
	// left out at a time, so each line is tied to its grant; a grant this
	// version cannot describe still appears under the name the API gave it,
	// and a level it cannot rank counts as lowered.
	for _, tc := range []struct {
		name    string
		held    []any
		args    []string
		removed string
	}{
		{"analytics left out", held, []string{"--billing-usage"}, "\n    analytics (granted repositories) at read\n"},
		{"billing usage left out", held, []string{"--analytics"}, "\n    billing usage (organization) at read\n"},
		{"an unknown type without an object", []any{repoA, manageGrant("audit_log", nil)}, nil, "\n    audit_log at read\n"},
		{"an analytics grant naming an object", []any{repoA, manageGrant("analytics", manageRepoB)}, nil, "\n    analytics " + manageRepoB + " at read\n"},
		{"an unknown level", []any{repoA, manageVMGrant(manageVMA, "admin")}, []string{"--vm", manageVMA + ":write"}, "\n    VM " + manageVMA + " lowered from admin to write\n"},
	} {
		t.Run("the removal summary names "+tc.name, func(t *testing.T) {
			h := newManageHarness(t, managePersonal, manageRoutes(t, manageRecord(map[string]any{"grants": tc.held})))
			code := h.run(t, append([]string{"service-token", "set-access", manageTokenID, "--repo", manageRepoA}, tc.args...)...)
			message := h.stderr.String()
			if code != 1 || slices.Contains(h.operations(), put) || strings.Count(message, "\n    ") != 1 || !strings.Contains(message, tc.removed) {
				t.Fatal(code, h.operations(), message)
			}
		})
	}
}

func TestServiceTokenAnalyticsAndBillingUsageRendering(t *testing.T) {
	grants := []any{manageGrant("repository", manageRepoA), manageGrant("analytics", nil), manageGrant("billing_usage", nil)}
	record := manageRecord(map[string]any{"grants": grants})
	t.Run("view", func(t *testing.T) {
		h := newManageHarness(t, managePersonal, manageRoutes(t, record))
		if code := h.run(t, "service-token", "view", manageTokenID); code != 0 {
			t.Fatal(code, h.stderr)
		}
		text := strings.Join(strings.Fields(h.out.String()), " ")
		for _, want := range []string{"| analytics | granted repositories | read |", "| billing usage | organization | read |"} {
			if !strings.Contains(text, want) {
				t.Errorf("missing %q in\n%s", want, h.out)
			}
		}
		if strings.Contains(text, "every") {
			t.Errorf("a grant without an object reads as a wildcard:\n%s", h.out)
		}
	})
	page := manageJSON(t, map[string]any{"data": []any{record}})
	for _, terminal := range []bool{true, false} {
		t.Run(fmt.Sprintf("list terminal=%v", terminal), func(t *testing.T) {
			h := newManageHarness(t, managePersonal, func(manageRequest) manageReply { return manageReply{200, nil, page} })
			h.d.IsTerminal = func() bool { return terminal }
			if code := h.run(t, "service-token", "list"); code != 0 {
				t.Fatal(code, h.stderr)
			}
			if !strings.Contains(h.out.String(), "1 repo, analytics, billing usage") {
				t.Fatal(h.out)
			}
		})
	}
	t.Run("auth status", func(t *testing.T) {
		self := strings.Replace(serviceTokenSelf, `"grants":[`, `"grants":[`+analyticsGrantJSON+`,`+billingUsageGrantJSON+`,`, 1)
		h := newServiceTokenHarness(t, "", serviceTokenRoutes(self))
		if code := h.run(t, "auth", "status"); code != 0 || !strings.Contains(h.out.String(), "Grants        1 repo, all firewall rules, analytics, billing usage\n") {
			t.Fatal(code, h.out, h.stderr)
		}
	})
	for _, tc := range []struct {
		grants []any
		want   string
	}{
		{[]any{manageGrant("analytics", nil)}, "analytics"},
		{[]any{manageGrant("billing_usage", nil)}, "billing usage"},
	} {
		if got := tokenGrantsSummary(map[string]any{"grants": tc.grants}); got != tc.want {
			t.Errorf("%v: %q != %q", tc.grants, got, tc.want)
		}
	}
}

// A grant of a type this version does not know still shows, under its type
// name, where the token's grants are summarised.
func TestServiceTokenUnknownGrantTypeIsSummarised(t *testing.T) {
	const unknown = `{"access_level":"read","resource_id":null,"resource_type":"audit_log"}`
	grants := []any{manageGrant("repository", manageRepoA), manageGrant("audit_log", nil)}
	page := manageJSON(t, map[string]any{"data": []any{manageRecord(map[string]any{"grants": grants})}})
	for _, terminal := range []bool{true, false} {
		t.Run(fmt.Sprintf("list terminal=%v", terminal), func(t *testing.T) {
			h := newManageHarness(t, managePersonal, func(manageRequest) manageReply { return manageReply{200, nil, page} })
			h.d.IsTerminal = func() bool { return terminal }
			if code := h.run(t, "service-token", "list"); code != 0 {
				t.Fatal(code, h.stderr)
			}
			if !strings.Contains(h.out.String(), "1 repo, 1 audit_log") {
				t.Fatal(h.out)
			}
		})
	}
	t.Run("auth status", func(t *testing.T) {
		self := strings.Replace(serviceTokenSelf, `"grants":[`, `"grants":[`+unknown+`,`, 1)
		h := newServiceTokenHarness(t, "", serviceTokenRoutes(self))
		if code := h.run(t, "auth", "status"); code != 0 || !strings.Contains(h.out.String(), "Grants        1 repo, all firewall rules, 1 audit_log\n") {
			t.Fatal(code, h.out, h.stderr)
		}
	})
	for _, tc := range []struct {
		grants []any
		want   string
	}{
		{[]any{manageGrant("audit_log", nil)}, "1 audit_log"},
		// Each unknown type is counted on its own, in the order the API lists it.
		{[]any{manageGrant("secrets", "sec-1"), manageGrant("audit_log", nil), manageGrant("secrets", "sec-2")}, "2 secrets, 1 audit_log"},
	} {
		if got := tokenGrantsSummary(map[string]any{"grants": tc.grants}); got != tc.want {
			t.Errorf("%v: %q != %q", tc.grants, got, tc.want)
		}
	}
}

// An API that predates analytics and billing usage refuses them as it refuses
// any value of resource_type it does not list, in a validation error located
// at the grant. The command shows each located error and maps grants[N] to
// the options, and writes once.
func TestServiceTokenOlderAPIRefusesUnknownGrantTypes(t *testing.T) {
	const expected = "'customer_vm', 'egress_firewall_rule' or 'repository'"
	known := []string{"customer_vm", "egress_firewall_rule", "repository"}
	create, replace := "POST "+manageBase, "PUT "+manageBase+"/"+manageTokenID+"/grants"
	for _, tc := range []struct {
		name     string
		args     []string
		write    string
		messages []string
	}{
		{"create analytics", []string{"create", "--name", "ci", "--group", manageGroupID, "--repo", manageRepoA, "--analytics"},
			create, []string{"grants[1].resource_type: Input should be " + expected}},
		{"create billing usage", []string{"create", "--name", "ci", "--group", manageGroupID, "--billing-usage"},
			create, []string{"grants[0].resource_type: Input should be " + expected}},
		{"set-access both", []string{"set-access", manageTokenID, "--repo", manageRepoA, "--analytics", "--billing-usage"},
			replace, []string{"grants[1].resource_type: Input should be " + expected + "; grants[2].resource_type: Input should be " + expected}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			routes := manageRoutes(t, manageRecord(nil))
			// The older API validates the request it gets: each grant of a
			// type it does not list is refused at its own index, and a
			// request without one is accepted.
			h := newManageHarness(t, managePersonal, func(r manageRequest) manageReply {
				if operation := r.method + " " + r.path; operation != create && operation != replace {
					return routes(r)
				}
				var refused []any
				for index, grant := range objectList(r.body["grants"]) {
					if kind := fieldText(grant, "resource_type"); !slices.Contains(known, kind) {
						refused = append(refused, map[string]any{"type": "literal_error", "loc": []any{"body", "grants", index, "resource_type"}, "msg": "Input should be " + expected, "input": kind, "ctx": map[string]any{"expected": expected}})
					}
				}
				if len(refused) == 0 {
					return routes(r)
				}
				return manageReply{422, nil, manageJSON(t, map[string]any{"detail": refused})}
			})
			code := h.run(t, append([]string{"service-token"}, tc.args...)...)
			message := h.stderr.String()
			if code != 1 || h.out.Len() != 0 || !slices.Equal(writes(h), []string{tc.write}) || !strings.Contains(message, "then --analytics and --billing-usage last") {
				t.Fatal(code, h.operations(), message)
			}
			for _, want := range tc.messages {
				if !strings.Contains(message, want) {
					t.Errorf("missing %q in %q", want, message)
				}
			}
		})
	}
}

// The API names the refused grant by its index; the message reaches the user
// with the hint that maps grants[N] to the options or to the held grants.
func TestServiceTokenAnalyticsAndBillingUsageRefusals(t *testing.T) {
	const (
		analyticsRefusal = "grants[1] needs your read access to every repository the token selects"
		billingRefusal   = "grants[0] needs billing management in the organization"
	)
	for _, status := range []int{403, 422} {
		for _, tc := range []struct {
			name, detail string
			args         []string
			hint         string
		}{
			{"create analytics", analyticsRefusal, []string{"create", "--name", "ci", "--group", manageGroupID, "--repo", manageRepoA, "--analytics"}, "then --analytics and --billing-usage last"},
			{"create billing usage", billingRefusal, []string{"create", "--name", "ci", "--group", manageGroupID, "--billing-usage"}, "then --analytics and --billing-usage last"},
			{"set-access billing usage", billingRefusal, []string{"set-access", manageTokenID, "--billing-usage", "--yes"}, "then --analytics and --billing-usage last"},
			// The token holds the repository; adding analytics is what asks.
			{"set-access analytics", analyticsRefusal, []string{"set-access", manageTokenID, "--repo", manageRepoA, "--analytics"}, "then --analytics and --billing-usage last"},
		} {
			t.Run(fmt.Sprintf("%d %s", status, tc.name), func(t *testing.T) {
				routes := manageRoutes(t, manageRecord(nil))
				h := newManageHarness(t, managePersonal, func(r manageRequest) manageReply {
					if r.method == "GET" {
						return routes(r)
					}
					return manageReply{status, nil, manageJSON(t, map[string]any{"detail": tc.detail})}
				})
				code := h.run(t, append([]string{"service-token"}, tc.args...)...)
				message := h.stderr.String()
				if code != 1 || h.out.Len() != 0 || !strings.Contains(message, tc.detail) || !strings.Contains(message, tc.hint) {
					t.Fatal(code, h.operations(), message)
				}
			})
		}
	}
}
