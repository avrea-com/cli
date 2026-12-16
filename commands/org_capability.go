package commands

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/avrea-com/cli/output"
	"github.com/spf13/cobra"
)

// organizationCapabilities are the capabilities a member can be granted
// directly, in the API's spelling.
var organizationCapabilities = []string{"manage_billing", "manage_ci_installations", "manage_sso", "manage_audit_exports"}

var capabilityResultFields = []string{"member", "user_id", "capability", "action", "status", "detail"}

// capabilityRefusals explains the API's reasons for refusing one capability.
var capabilityRefusals = map[string]string{
	"capability_not_held":   "you can grant or remove only a capability you hold yourself",
	"not_active_org_member": refusedInactiveMember,
}

// capabilityBatchLimit is the most member and capability pairs one bulk
// request may change.
const capabilityBatchLimit = 250

func newOrgMembersCapability(d Dependencies) *cobra.Command {
	c := &cobra.Command{Use: "capability", Aliases: []string{"capabilities"}, Short: "Grant and remove members' organization capabilities."}
	c.AddCommand(newOrgCapabilityChange(d, "add"), newOrgCapabilityChange(d, "remove"))
	return c
}

// newOrgCapabilityChange builds `org members capability add` and `remove`.
// Every member gets or loses every capability given, in one bulk request
// that the API answers with a result per pair.
func newOrgCapabilityChange(d Dependencies, action string) *cobra.Command {
	var org, file string
	var capabilities []string
	var yes bool
	var o jsonOptions
	short, gerund, approve := "Grant organization capabilities to members.", "Granting", "Grant without asking."
	if action == "remove" {
		short, gerund, approve = "Remove organization capabilities from members.", "Removing", "Remove without asking."
	}
	c := &cobra.Command{Use: action + " [MEMBER]...", Short: short}
	f := c.Flags()
	orgFlag(c, &org)
	f.StringArrayVar(&capabilities, "capability", nil, "A capability; repeat for more.")
	f.StringVar(&file, "file", "", "Read members from a file, one per line; - reads standard input.")
	f.BoolVarP(&yes, "yes", "y", false, approve)
	o.flags(c)
	c.RunE = run(func(cmd *cobra.Command, args []string) error {
		if done, err := o.prepare(cmd, d, capabilityResultFields); done || err != nil {
			return err
		}
		if len(capabilities) == 0 {
			return &ExitError{2, "Error: Pass --capability with " + joinOr(organizationCapabilities) + "; repeat it for more."}
		}
		wanted := distinct(capabilities)
		for _, capability := range wanted {
			if err := validateChoice("capability", capability, organizationCapabilities); err != nil {
				return err
			}
		}
		if file == "-" && !yes {
			return &ExitError{2, "Error: " + gerund + " capabilities for members read from standard input needs --yes: the confirmation prompt cannot read the same input."}
		}
		// One change takes no more members than pairs, which bounds the read.
		values, err := memberValues(cmd.Context(), d, args, file, capabilityBatchLimit)
		if err != nil {
			return err
		}
		if len(values) == 0 {
			return &ExitError{2, "Error: Pass at least one MEMBER, or --file."}
		}
		// User IDs name different people, so too many of them are refused
		// before any request; @me and an email may name one of them again,
		// so the people are counted once more when resolved.
		tooMany := func(people int) error {
			if pairs := people * len(wanted); pairs > capabilityBatchLimit {
				return &ExitError{2, fmt.Sprintf("Error: One change takes at most %d member and capability pairs; %d member(s) with %d capability(s) make %d.\n  Hint: Split the list and run the command once per part.", capabilityBatchLimit, people, len(wanted), pairs)}
			}
			return nil
		}
		ids := 0
		for _, value := range values {
			kind, err := classifyMember(value, "MEMBER", false, true)
			if err != nil {
				return err
			}
			if kind == memberID {
				ids++
			}
		}
		if err := tooMany(ids); err != nil {
			return err
		}
		cfg, api, id, err := peopleContext(cmd.Context(), d, org, "Organization capabilities are")
		if err != nil {
			return err
		}
		members, err := resolveMembers(cmd.Context(), &memberResolver{cfg: cfg, api: api, org: id, label: "MEMBER"}, values)
		if err != nil {
			return err
		}
		if err := tooMany(len(members)); err != nil {
			return err
		}
		listed := strings.Join(wanted, ", ")
		var preface strings.Builder
		question := "Grant them? A granted capability stays until it is removed, whatever the member's role."
		if action == "add" {
			fmt.Fprintf(&preface, "Grant %s to %d member(s):", listed, len(members))
		} else {
			fmt.Fprintf(&preface, "Remove %s from %d member(s):", listed, len(members))
			question = "Remove them? A capability the member's role gives stays until the role changes."
		}
		for _, member := range members {
			fmt.Fprintf(&preface, "\n  %s", output.CellText(member.display()))
		}
		if err = confirmChange(cmd, d, yes, strings.ToLower(gerund)+" organization capabilities needs confirmation", preface.String(), question); err != nil {
			return err
		}
		items := make([]map[string]any, 0, len(members)*len(wanted))
		for _, member := range members {
			for _, capability := range wanted {
				items = append(items, map[string]any{"user_id": member.userID, "capability": capability})
			}
		}
		// Only the member's direct grants tell whether this change applied:
		// the capabilities a role gives are listed beside them elsewhere.
		who := "USER-ID"
		if len(members) == 1 {
			who = members[0].userID
		}
		check := checkBeforeRetry(directCapabilities(id, who))
		if len(members) > 1 {
			check += " Run it for each member."
		}
		refusal := groupRefusal{
			action:   action + " organization capabilities",
			notFound: "Changing organization capabilities is not available with this credential, organization or server. " + delegationHint(id),
			unknown:  check,
		}
		response, err := api.Do(cmd.Context(), http.MethodPost, "/orgs/"+url.PathEscape(id)+"/capability-grants/bulk", map[string]any{action: items})
		if err != nil {
			return peopleFailure(cfg, err, refusal)
		}
		rows, extra, err := capabilityResults(action, members, wanted, response)
		if err != nil {
			return peopleFailure(cfg, err, refusal)
		}
		if cmd.Flags().Changed("json") {
			err = o.list(cmd, d, rows, capabilityResultFields)
		} else {
			err = renderCapabilityResults(d, rows)
		}
		summary := bulkSummary("capability", rows, extra, check)
		if err != nil {
			// The summary can be the only report that a capability did not
			// change, so an output failure must not hide it.
			if summary != "" {
				_, _ = fmt.Fprintln(d.Err, summary)
			}
			return err
		}
		if action == "remove" {
			kept := 0
			for _, row := range rows {
				if row["status"] == "noop" || row["detail"] == "held_by_role" {
					kept++
				}
			}
			if kept > 0 {
				if _, err = fmt.Fprintf(d.Err, "%d of these were not granted directly, or the member's role also gives them; a capability a role gives stays until the role changes. %s lists a member's direct grants.\n", kept, directCapabilities(id, "MEMBER")); err != nil {
					return err
				}
			}
		}
		if summary != "" {
			return &ExitError{1, summary}
		}
		return nil
	})
	return c
}

// directCapabilities is the command that lists the capabilities granted to
// the member directly, apart from those their role gives.
func directCapabilities(org, member string) string {
	return avrCommand("org members access", org, member, "--json", "governance", "--jq", ".governance.manual_root_capabilities")
}

// capabilityResults pairs each requested member and capability with the
// API's result for it. A pair whose result bulkResult cannot trust is
// reported as unknown, never as success; extra counts results for pairs the
// request did not name.
func capabilityResults(action string, members []memberRef, capabilities []string, response map[string]any) ([]map[string]any, int, error) {
	byPair, err := bulkResultsBy(response, func(result map[string]any) string {
		return fieldText(result, "user_id") + "\x00" + fieldText(result, "capability")
	})
	if err != nil {
		return nil, 0, err
	}
	var rows []map[string]any
	for _, member := range members {
		for _, capability := range capabilities {
			row := map[string]any{"member": member.input, "user_id": member.userID, "capability": capability, "action": action, "status": "unknown", "detail": nil}
			key := member.userID + "\x00" + capability
			if result, problem := bulkResult(byPair[key], action, "capability"); result == nil {
				row["detail"] = problem
			} else {
				row["status"], row["detail"] = result["status"], result["detail"]
			}
			delete(byPair, key)
			rows = append(rows, row)
		}
	}
	extra := 0
	for _, results := range byPair {
		extra += len(results)
	}
	return rows, extra, nil
}

// capabilityOutcome says what one pair did. A change already in place counts
// as success, so a rerun is safe.
func capabilityOutcome(row map[string]any) string {
	action, status, detail := fieldText(row, "action"), fieldText(row, "status"), fieldText(row, "detail")
	role := ""
	if detail == "held_by_role" {
		role = "; their role still gives it"
	}
	switch {
	case status == "ok" && action == "add":
		return "granted"
	case status == "noop" && action == "add":
		return "already granted"
	case status == "ok" && action == "remove":
		return "removed" + role
	case status == "noop" && action == "remove":
		return "not granted directly" + role
	case status == "error":
		if reason, ok := capabilityRefusals[detail]; ok {
			// A suspended account takes no new capability, but loses one
			// like any member.
			if detail == "not_active_org_member" && action == "add" {
				reason += ", or their account is suspended"
			}
			detail = reason
		}
		return "refused: " + detail
	}
	return status + ": " + detail
}

func renderCapabilityResults(d Dependencies, rows []map[string]any) error {
	cells := make([][]string, 0, len(rows))
	for _, row := range rows {
		cells = append(cells, []string{fieldText(row, "member"), fieldText(row, "user_id"), fieldText(row, "capability"), capabilityOutcome(row)})
	}
	if !d.IsTerminal() {
		return output.Table(d.Out, []string{"member", "user_id", "capability", "result"}, cells, true)
	}
	return output.Grid(d.Out, []string{"Member", "User ID", "Capability", "Result"}, cells)
}
