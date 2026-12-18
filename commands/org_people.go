package commands

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/avrea-com/cli/client"
	"github.com/avrea-com/cli/config"
	"github.com/avrea-com/cli/output"
	"github.com/spf13/cobra"
)

// organizationRoles are the roles a member or an invitation takes, lowest
// first. The API decides which one a caller may give.
var organizationRoles = []string{"user", "billing_admin", "admin"}

var memberEditFields = []string{"user_id", "name", "role", "previous_role", "state", "joined_at", "changed"}

var memberRemoveFields = []string{"user_id", "name", "role", "removed"}

// warnAccountCredential warns before the first request of a command meant
// for a signed-in account. The API decides whether a personal access token or
// service token may make it, so one is warned about rather than refused.
func warnAccountCredential(d Dependencies, cfg config.Config, subject string) error {
	if !config.IsOrgBound(cfg.Token) {
		return nil
	}
	_, err := fmt.Fprintf(d.Err, "Warning: %s managed with a signed-in account; the API may refuse this %s.\n", subject, config.Kind(cfg.Token))
	return err
}

// peopleContext resolves the organization for a command that manages its
// people; subject completes warnAccountCredential's message.
func peopleContext(ctx context.Context, d Dependencies, org, subject string) (config.Config, *client.Client, string, error) {
	return orgContext(ctx, d, org, func(cfg config.Config) error { return warnAccountCredential(d, cfg, subject) })
}

func orgMembersCommand(org string) string {
	return "`avr org members --org " + shellQuotePython(org) + "`"
}

// memberCheck says how to learn the outcome of a change to one member. The
// member list shows user IDs and no addresses, so it names the member by ID.
func memberCheck(org, userID, expect string) string {
	return checkBeforeRetry(orgMembersCommand(org)) + " " + output.CellText(userID) + " " + expect
}

// memberToChange names the member a write acts on. A write takes a user ID
// or a verified email and never a display name, which members set themselves.
// It refuses @me here; the API refuses the caller named by user ID or email.
func memberToChange(value, selfRefusal string) error {
	kind, err := classifyMember(value, "MEMBER", false, false)
	if err != nil {
		return err
	}
	if kind == memberSelf {
		return &ExitError{2, "Error: " + selfRefusal + " Another administrator does that."}
	}
	return nil
}

// activeMember resolves MEMBER and reads its row from the member list, so a
// write names the person it resolved and knows their current role. A target
// that is not an active member the caller can see has no eligible match; a
// state is named only when the API reports one.
func activeMember(ctx context.Context, cfg config.Config, api *client.Client, org, value string) (memberRef, map[string]any, error) {
	resolver := &memberResolver{cfg: cfg, api: api, org: org, label: "MEMBER"}
	member, err := resolver.resolve(ctx, value, false)
	if err != nil {
		return member, nil, err
	}
	// The email lookup already answered with the member's row; a user ID is
	// found in the member list, which the API serves whole.
	row := resolver.verified[member.userID]
	if row == nil {
		rows, err := listOrganizationMembers(ctx, cfg, api, org)
		if err != nil {
			return member, nil, err
		}
		i := slices.IndexFunc(rows, func(row map[string]any) bool { return fieldText(row, "user_id") == member.userID })
		if i < 0 {
			return member, nil, &ExitError{1, "Error: No active member you can see has the user ID " + member.userID + ".\n  Hint: Run " + orgMembersCommand(org) + " to see members."}
		}
		row = rows[i]
	}
	state := fieldText(row, "state")
	if state == "" || fieldText(row, "role") == "" {
		return member, nil, errors.New("unexpected API response: the member has no state or role")
	}
	if !strings.EqualFold(state, "active") {
		return member, nil, &ExitError{1, "Error: " + member.userID + " is not an active member of the organization: the API reports the state " + output.CellText(state) + "."}
	}
	member.name = fieldText(row, "name")
	return member, row, nil
}

func newOrgMembersEdit(d Dependencies) *cobra.Command {
	var org, role string
	var yes bool
	var o jsonOptions
	c := &cobra.Command{Use: "edit MEMBER", Short: "Change a member's role in the organization.", Args: positionalArguments("MEMBER")}
	orgFlag(c, &org)
	c.Flags().StringVar(&role, "role", "", "The member's new role.")
	c.Flags().BoolVarP(&yes, "yes", "y", false, "Change the role without asking.")
	o.flags(c)
	c.RunE = run(func(cmd *cobra.Command, args []string) error {
		if done, err := o.prepare(cmd, d, memberEditFields); done || err != nil {
			return err
		}
		if err := memberToChange(args[0], "You cannot change your own role."); err != nil {
			return err
		}
		if !cmd.Flags().Changed("role") {
			return &ExitError{2, "Error: Pass --role with the member's new role: " + joinOr(organizationRoles) + "."}
		}
		if err := validateChoice("role", role, organizationRoles); err != nil {
			return err
		}
		cfg, api, id, err := peopleContext(cmd.Context(), d, org, "members are")
		if err != nil {
			return err
		}
		member, row, err := activeMember(cmd.Context(), cfg, api, id, args[0])
		if err != nil {
			return err
		}
		who := output.CellText(member.display())
		previous := fieldText(row, "role")
		check := memberCheck(id, member.userID, "has the role "+role+" once the change is made.")
		record := map[string]any{"user_id": member.userID, "name": row["name"], "role": row["role"], "previous_role": row["role"], "state": row["state"], "joined_at": row["joined_at"], "changed": false}
		if previous != role {
			// Every change raises or lowers what the member may do.
			if err = confirmChange(cmd, d, yes, "changing a member's role needs confirmation", "", "Change the role of "+who+" from "+output.CellText(previous)+" to "+role+"?"); err != nil {
				return err
			}
			changed, err := api.DataRecord(cmd.Context(), http.MethodPatch, "/orgs/"+url.PathEscape(id)+"/members/"+url.PathEscape(member.userID), map[string]any{"role": role})
			if err != nil {
				var he *client.HTTPError
				if errors.As(err, &he) && he.Status == 404 && he.Detail == "Member not found" {
					// The same error can come from reading the user after the role update.
					return unknownAnswer("The API could not confirm the member's role", check)
				}
				return peopleFailure(cfg, err, groupRefusal{
					action:   "change the member's role",
					notFound: "The member may no longer be active in the organization, or may be hidden from you.",
					unknown:  check,
				})
			}
			if fieldText(changed, "user_id") != member.userID || fieldText(changed, "role") != role {
				return unknownAnswer("The API answered for another member or role than the one requested", check)
			}
			record["role"], record["state"], record["changed"] = changed["role"], changed["state"], true
		}
		if cmd.Flags().Changed("json") {
			return o.record(cmd, d, record, memberEditFields)
		}
		if record["changed"] == false {
			_, err = fmt.Fprintln(d.Out, who+" already has the role "+role+"; nothing changed.")
			return err
		}
		_, err = fmt.Fprintln(d.Out, "Changed the role of "+who+" from "+output.CellText(previous)+" to "+role+".")
		return err
	})
	return c
}

func newOrgMembersRemove(d Dependencies) *cobra.Command {
	var org string
	var yes bool
	var o jsonOptions
	c := &cobra.Command{Use: "remove MEMBER", Short: "Remove a member from the organization.", Args: positionalArguments("MEMBER")}
	orgFlag(c, &org)
	c.Flags().BoolVarP(&yes, "yes", "y", false, "Remove without asking.")
	o.flags(c)
	c.RunE = run(func(cmd *cobra.Command, args []string) error {
		if done, err := o.prepare(cmd, d, memberRemoveFields); done || err != nil {
			return err
		}
		if err := memberToChange(args[0], "You cannot remove yourself from the organization."); err != nil {
			return err
		}
		cfg, api, id, err := peopleContext(cmd.Context(), d, org, "members are")
		if err != nil {
			return err
		}
		member, row, err := activeMember(cmd.Context(), cfg, api, id, args[0])
		if err != nil {
			return err
		}
		who := output.CellText(member.display())
		if err = confirmChange(cmd, d, yes, "removing a member needs confirmation", "", "Remove "+who+" from the organization? They lose their access to it, and only an invitation brings them back."); err != nil {
			return err
		}
		check := memberCheck(id, member.userID, "is no longer listed once removed.")
		answer, err := api.Do(cmd.Context(), http.MethodDelete, "/orgs/"+url.PathEscape(id)+"/members/"+url.PathEscape(member.userID), nil)
		if err != nil {
			return peopleFailure(cfg, err, groupRefusal{
				action:   "remove the member",
				notFound: "The member may already be removed, or may be hidden from you.",
				unknown:  check,
			})
		}
		// The API confirms a removal with an empty data field.
		if data, ok := answer["data"]; !ok || data != nil {
			return unknownAnswer("The API did not confirm the removal", check)
		}
		record := map[string]any{"user_id": member.userID, "name": row["name"], "role": row["role"], "removed": true}
		if cmd.Flags().Changed("json") {
			return o.record(cmd, d, record, memberRemoveFields)
		}
		_, err = fmt.Fprintln(d.Out, "Removed "+who+" from the organization.")
		return err
	})
	return c
}

// peopleFailure explains a failed member or invitation request as
// groupFailure does a group's, with busy advice that names no group.
func peopleFailure(cfg config.Config, err error, r groupRefusal) error {
	r.busy = "Member management is busy; the request is safe to retry."
	return groupFailure(cfg, err, r)
}

// unknownAnswer reports a write whose answer does not name what the command
// asked for: the write may have happened, so the outcome is unknown.
func unknownAnswer(what, check string) error {
	return &ExitError{1, "Error: " + what + ".\n  Hint: The outcome is unknown. " + check}
}
