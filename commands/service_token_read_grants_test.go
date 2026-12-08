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
	}{
		{"analytics alone", []string{"--analytics"}, []string{analyticsGrantJSON}},
		{"billing usage alone", []string{"--billing-usage"}, []string{billingUsageGrantJSON}},
		{"analytics with a repository", []string{"--repo", manageRepoA, "--analytics"}, []string{repoA, analyticsGrantJSON}},
		{"billing usage with a repository", []string{"--billing-usage", "--repo", manageRepoA}, []string{repoA, billingUsageGrantJSON}},
		{"both with resolved repositories", []string{"--billing-usage", "--analytics", "--repo", "acme/web", "--repo", manageRepoA}, []string{repoB, repoA, analyticsGrantJSON, billingUsageGrantJSON}},
		// A refusal names grants[N], and the hint maps N to the options in
		// this order whatever order they were given in.
		{"last, after every other kind", []string{"--billing-usage", "--all-vms", "read", "--analytics", "--vm", manageVMA + ":write", "--firewall-rule", manageRuleA, "--repo", manageRepoA}, []string{repoA, rule, vm, allVMs, analyticsGrantJSON, billingUsageGrantJSON}},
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
		})
	}
}

func TestServiceTokenAnalyticsAndBillingUsageValidation(t *testing.T) {
	create := []string{"create", "--name", "ci", "--group", manageGroupID}
	replace := []string{"set-access", manageTokenID}
	tooMany := []string{"--analytics", "--billing-usage"}
	for i := range 99 {
		tooMany = append(tooMany, "--firewall-rule", fmt.Sprintf("efr-"+"019a0000000070008000%012x", i))
	}
	for _, tc := range []struct {
		args []string
		want string
	}{
		{append(slices.Clone(replace), "--no-grants", "--analytics"), "--no-grants removes every grant; drop the grant options (--repo, --firewall-rule, --all-firewall-rules, --vm, --all-vms, --analytics and --billing-usage)."},
		{append(slices.Clone(replace), "--no-grants", "--billing-usage"), "--no-grants removes every grant; drop the grant options (--repo, --firewall-rule, --all-firewall-rules, --vm, --all-vms, --analytics and --billing-usage)."},
		{replace, "Pass grant options (--repo, --firewall-rule, --all-firewall-rules, --vm, --all-vms, --analytics or --billing-usage) to replace the token's grants"},
		// Each option is one grant toward the limit.
		{append(slices.Clone(create), tooMany...), "at most 100 grants (got 101)"},
		{append(slices.Clone(replace), tooMany...), "at most 100 grants (got 101)"},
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
	// as read: a held grant with a null resource_id stays null.
	for _, args := range [][]string{{"--max-owned-vms", "4"}, {"--no-vm-create", "--yes"}} {
		t.Run("VM creation alone keeps them "+args[0], func(t *testing.T) {
			current := manageRecord(map[string]any{"vm_cap": 3, "grants": held})
			h := newManageHarness(t, managePersonal, manageRoutes(t, current))
			if code := h.run(t, append([]string{"service-token", "set-access", manageTokenID}, args...)...); code != 0 {
				t.Fatal(code, h.stderr)
			}
			body := h.requests[len(h.requests)-1].body
			if got := manageJSON(t, body["grants"]); got != want {
				t.Fatalf("grants %s, want %s", got, want)
			}
		})
	}
	t.Run("repeating them removes nothing", func(t *testing.T) {
		h := newManageHarness(t, managePersonal, manageRoutes(t, manageRecord(map[string]any{"grants": held})))
		if code := h.run(t, "service-token", "set-access", manageTokenID, "--repo", manageRepoA, "--analytics", "--billing-usage"); code != 0 || !slices.Contains(h.operations(), put) {
			t.Fatal(code, h.operations(), h.stderr)
		}
	})
	t.Run("leaving them out lists them as removed", func(t *testing.T) {
		h := newManageHarness(t, managePersonal, manageRoutes(t, manageRecord(map[string]any{"grants": held})))
		code := h.run(t, "service-token", "set-access", manageTokenID, "--repo", manageRepoA)
		message := h.stderr.String()
		if code != 1 || slices.Contains(h.operations(), put) || strings.Count(message, "\n    ") != 2 {
			t.Fatal(code, h.operations(), message)
		}
		for _, want := range []string{"\n    analytics (granted repositories) at read\n", "\n    billing usage (organization) at read\n"} {
			if !strings.Contains(message, want) {
				t.Errorf("missing %q in %q", want, message)
			}
		}
	})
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
			// Only VM creation changes, so the refused grant is one the token holds.
			{"set-access held analytics", analyticsRefusal, []string{"set-access", manageTokenID, "--max-owned-vms", "4"}, "the grants the token holds"},
		} {
			t.Run(fmt.Sprintf("%d %s", status, tc.name), func(t *testing.T) {
				current := manageRecord(map[string]any{"grants": []any{manageGrant("repository", manageRepoA), manageGrant("analytics", nil)}})
				routes := manageRoutes(t, current)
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
