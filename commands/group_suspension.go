package commands

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"github.com/avrea-com/cli/client"
	"github.com/avrea-com/cli/config"
	"github.com/avrea-com/cli/output"
	"github.com/spf13/cobra"
)

// groupRecordFields are the fields of a group the API returns from a write,
// which has no path.
var groupRecordFields = slices.DeleteFunc(slices.Clone(groupFields), func(field string) bool { return field == "path" })

var groupSuspendFields = append(slices.Clone(groupRecordFields), "group_path", "previous_state", "previous_suspension_reason")

var groupResumeFields = []string{"group_id", "group_path", "previous_state", "resumed"}

var groupSuspensionFields = []string{"suspension_id", "organization_id", "user_id", "scope_group_id", "reason", "suspended_by", "created_at"}

var groupSuspensionAddFields = append(slices.Clone(groupSuspensionFields), "group_id", "group_path", "member", "created")

var groupSuspensionClearFields = []string{"group_id", "group_path", "member", "user_id", "suspension_id", "cleared"}

// groupSuspensionPageLimit is the largest page GET .../principal-suspensions
// serves.
const groupSuspensionPageLimit = 250

// groupSuspended reports whether a group record is suspended itself.
func groupSuspended(record map[string]any) bool {
	return strings.EqualFold(fieldText(record, "state"), "suspended")
}

// groupReason is a --reason value as the API takes it: an empty one is none.
func groupReason(reason string) any {
	if reason == "" {
		return nil
	}
	return reason
}

// readGroupRecord reads the group's own record before a suspension write, so
// the result can say whether the write changed the group.
func readGroupRecord(ctx context.Context, api *client.Client, org string, group groupRef) (map[string]any, error) {
	record, err := api.DataRecord(ctx, http.MethodGet, groupRoute(org, group.id), nil)
	if err == nil && fieldText(record, "group_id") != group.id {
		err = errors.New("unexpected API response: the group read is not the one requested")
	}
	return record, err
}

// findHeldGroup is findGroup for a command that lists or lifts a suspension,
// which the API still does for one stored before groups became unavailable
// to the organization. The groups cannot be listed there, so only a group ID
// names the group, and the refusal of any other value says so.
func findHeldGroup(ctx context.Context, cfg config.Config, api *client.Client, org, value, label string) (groupRef, error) {
	group, err := findGroup(ctx, cfg, api, org, value, label)
	var exit *ExitError
	if errors.As(err, &exit) && strings.HasPrefix(exit.Message, groupsUnavailable) {
		hint := "A suspension stored earlier can still be listed and lifted by group ID (grp-...): " + avrCommand("org governance", org, "--json", "groups") + " shows the IDs."
		return group, &ExitError{exit.Code, insertTokenHint(errors.New(exit.Message), hint).Error()}
	}
	return group, err
}

func newGroupSuspend(d Dependencies) *cobra.Command {
	var org, reason string
	var yes bool
	var o jsonOptions
	c := &cobra.Command{Use: "suspend GROUP", Short: "Suspend a group and the groups below it.", Args: positionalArguments("GROUP")}
	f := c.Flags()
	orgFlag(c, &org)
	f.StringVar(&reason, "reason", "", "Why the group is suspended, shown to those who may lift it.")
	f.BoolVarP(&yes, "yes", "y", false, "Suspend without asking.")
	o.flags(c)
	c.RunE = run(func(cmd *cobra.Command, args []string) error {
		value, err := groupReference(args[0], "GROUP")
		if err != nil {
			return err
		}
		if done, err := o.prepare(cmd, d, groupSuspendFields); done || err != nil {
			return err
		}
		cfg, api, id, err := personContext(cmd.Context(), d, org, "Suspending groups", "suspend groups")
		if err != nil {
			return err
		}
		group, err := findGroup(cmd.Context(), cfg, api, id, value, "GROUP")
		if err != nil {
			return err
		}
		// The group's state decides the question and what the result says:
		// suspending a suspended group replaces its reason, or changes nothing
		// when the reason is the same.
		before, err := readGroupRecord(cmd.Context(), api, id, group)
		if err != nil {
			return groupFailure(cfg, err, groupRefusal{action: "read the group", notFound: groupHiddenHint})
		}
		already := groupSuspended(before)
		name := output.CellText(group.display())
		question := "Suspend group " + name + "? New work in it and the groups below it is blocked until it is resumed. Running jobs finish."
		if already {
			question = "Group " + name + " is already suspended. Suspend it again with the reason given?"
			if reason == "" {
				question = "Group " + name + " is already suspended. Suspend it again with no reason?"
			}
		}
		if err = confirmChange(cmd, d, yes, "suspending a group needs confirmation", "", question); err != nil {
			return err
		}
		record, err := api.DataRecord(cmd.Context(), http.MethodPut, groupRoute(id, group.id, "suspension"), map[string]any{"reason": groupReason(reason)})
		if err == nil && (fieldText(record, "group_id") != group.id || !groupSuspended(record)) {
			// An answer that is not this group, suspended, cannot say the
			// suspension applied.
			err = errors.New("unexpected API response: the suspended group is not in the answer")
		}
		if err != nil {
			return groupFailure(cfg, err, groupRefusal{
				action:   "suspend the group",
				notFound: groupUnavailableHint("group", "Suspending groups") + " " + delegationHint(id),
				unknown:  checkBeforeRetry(groupCommand("view", group.id, id)),
			})
		}
		record["group_path"], record["previous_state"], record["previous_suspension_reason"] = group.pathValue(), before["state"], before["suspension_reason"]
		if cmd.Flags().Changed("json") {
			return o.record(cmd, d, record, groupSuspendFields)
		}
		said := "Suspended group " + name + "."
		switch {
		case !already:
		case before["suspension_reason"] == record["suspension_reason"]:
			said = "Group " + name + " was already suspended."
		case record["suspension_reason"] == nil:
			said = "Group " + name + " was already suspended; its reason is now cleared."
		default:
			said = "Group " + name + " was already suspended; its reason is now replaced."
		}
		if record["suspension_reason"] != nil {
			said += "\nReason: " + output.CellText(fieldText(record, "suspension_reason"))
		}
		_, err = fmt.Fprintln(d.Out, said)
		return err
	})
	return c
}

func newGroupResume(d Dependencies) *cobra.Command {
	var org string
	var yes bool
	var o jsonOptions
	c := &cobra.Command{Use: "resume GROUP", Short: "Lift a group's suspension.", Args: positionalArguments("GROUP")}
	orgFlag(c, &org)
	c.Flags().BoolVarP(&yes, "yes", "y", false, "Resume without asking.")
	o.flags(c)
	c.RunE = run(func(cmd *cobra.Command, args []string) error {
		value, err := groupReference(args[0], "GROUP")
		if err != nil {
			return err
		}
		if done, err := o.prepare(cmd, d, groupResumeFields); done || err != nil {
			return err
		}
		cfg, api, id, err := personContext(cmd.Context(), d, org, "Resuming groups", "resume groups")
		if err != nil {
			return err
		}
		group, err := findHeldGroup(cmd.Context(), cfg, api, id, value, "GROUP")
		if err != nil {
			return err
		}
		// A group that is not suspended is left alone. Where groups are not
		// available the group cannot be read, yet a suspension stored before
		// may still be lifted, so the resume is asked and sent anyway and the
		// API decides.
		before, err := readGroupRecord(cmd.Context(), api, id, group)
		var he *client.HTTPError
		switch {
		case errors.As(err, &he) && he.Status == 404 && !reauthenticationRequired(he):
			before = nil
		case err != nil:
			return groupFailure(cfg, err, groupRefusal{action: "read the group", notFound: groupHiddenHint})
		}
		name := output.CellText(group.display())
		record := map[string]any{"group_id": group.id, "group_path": group.pathValue(), "previous_state": before["state"], "resumed": false}
		if before == nil || groupSuspended(before) {
			if err = confirmChange(cmd, d, yes, "resuming a group needs confirmation", "", "Resume group "+name+"?"); err != nil {
				return err
			}
			if _, err = api.Do(cmd.Context(), http.MethodDelete, groupRoute(id, group.id, "suspension"), nil); err != nil {
				// The governance read answers where the group itself cannot
				// be read, as when the resume was sent without reading it.
				state := avrCommand("org governance", id, "--json", "groups", "--jq", `.groups[] | select(.group_id == "`+group.id+`") | .state`)
				return groupFailure(cfg, err, groupRefusal{
					action:   "resume the group",
					notFound: groupUnavailableHint("group", "Resuming groups"),
					unknown:  checkBeforeRetry(state),
				})
			}
			record["resumed"] = true
		}
		if cmd.Flags().Changed("json") {
			return o.record(cmd, d, record, groupResumeFields)
		}
		said := "Resumed group " + name + "."
		if record["resumed"] == false {
			said = "Group " + name + " is not suspended; nothing changed."
		}
		_, err = fmt.Fprintln(d.Out, said)
		return err
	})
	return c
}

func newGroupSuspension(d Dependencies) *cobra.Command {
	c := &cobra.Command{Use: "suspension", Aliases: []string{"suspensions"}, Short: "List, add and clear member suspensions in a group."}
	c.AddCommand(newGroupSuspensionList(d), newGroupSuspensionAdd(d), newGroupSuspensionClear(d))
	return c
}

// groupSuspensionsHint explains a 404 from the member suspension routes.
var groupSuspensionsHint = groupUnavailableHint("group or member", "Member suspensions")

// listGroupSuspensions reads up to limit of the member suspensions scoped to
// group, all of them for a limit of 0, and whether more remain.
func listGroupSuspensions(ctx context.Context, cfg config.Config, api *client.Client, org string, group groupRef, limit int) ([]map[string]any, bool, error) {
	return pagedList(ctx, cfg, api, groupRoute(org, group.id, "principal-suspensions"), "suspension", limit, groupSuspensionPageLimit,
		groupRefusal{action: "list the group's member suspensions", notFound: groupSuspensionsHint})
}

func newGroupSuspensionList(d Dependencies) *cobra.Command {
	var org string
	var limit int
	var o jsonOptions
	c := &cobra.Command{Use: "list GROUP", Short: "List the members suspended in a group.", Args: positionalArguments("GROUP")}
	orgFlag(c, &org)
	c.Flags().IntVarP(&limit, "limit", "L", 100, "Maximum suspensions.")
	o.flags(c)
	c.RunE = run(func(cmd *cobra.Command, args []string) error {
		value, err := groupReference(args[0], "GROUP")
		if err != nil {
			return err
		}
		if limit < 1 {
			return &ExitError{2, "Error: --limit must be at least 1."}
		}
		if done, err := o.prepare(cmd, d, groupSuspensionFields); done || err != nil {
			return err
		}
		cfg, api, id, err := personContext(cmd.Context(), d, org, "Listing member suspensions", "list member suspensions")
		if err != nil {
			return err
		}
		group, err := findHeldGroup(cmd.Context(), cfg, api, id, value, "GROUP")
		if err != nil {
			return err
		}
		rows, more, err := listGroupSuspensions(cmd.Context(), cfg, api, id, group, limit)
		if err != nil {
			return err
		}
		if cmd.Flags().Changed("json") {
			err = o.list(cmd, d, rows, groupSuspensionFields)
		} else {
			err = renderGroupSuspensions(d, rows)
		}
		if err == nil && more {
			_, err = fmt.Fprintf(d.Err, "\nShowing the first %d suspensions. Raise --limit to see more.\n", len(rows))
		}
		return err
	})
	return c
}

func renderGroupSuspensions(d Dependencies, rows []map[string]any) error {
	if !d.IsTerminal() {
		headers := []string{"suspension_id", "user_id", "reason", "suspended_by", "created_at"}
		return output.Table(d.Out, headers, fieldCells(rows, headers), true)
	}
	if len(rows) == 0 {
		_, err := fmt.Fprintln(d.Out, "No suspended members.")
		return err
	}
	cells := make([][]string, 0, len(rows))
	for _, row := range rows {
		cells = append(cells, []string{fieldText(row, "user_id"), fieldText(row, "reason"), fieldText(row, "suspended_by"), formatTimestamp(fieldText(row, "created_at"))})
	}
	return output.Grid(d.Out, []string{"User ID", "Reason", "Suspended by", "Since"}, cells)
}

// groupSuspensionTarget is the group and member a member suspension change
// names, resolved in the organization org.
type groupSuspensionTarget struct {
	cfg    config.Config
	api    *client.Client
	org    string
	group  groupRef
	member memberRef
}

// resolveSuspensionTarget resolves GROUP and MEMBER, refusing a MEMBER no
// request could resolve, or @me with selfRefusal, before any request. find
// resolves the group.
func resolveSuspensionTarget(cmd *cobra.Command, d Dependencies, org string, args []string, subject, action, selfRefusal string, find func(context.Context, config.Config, *client.Client, string, string, string) (groupRef, error)) (groupSuspensionTarget, error) {
	value, err := groupReference(args[0], "GROUP")
	if err != nil {
		return groupSuspensionTarget{}, err
	}
	if err = memberToChange(args[1], selfRefusal); err != nil {
		return groupSuspensionTarget{}, err
	}
	t := groupSuspensionTarget{}
	if t.cfg, t.api, t.org, err = personContext(cmd.Context(), d, org, subject, action); err != nil {
		return t, err
	}
	if t.group, err = find(cmd.Context(), t.cfg, t.api, t.org, value, "GROUP"); err != nil {
		return t, err
	}
	resolver := &memberResolver{cfg: t.cfg, api: t.api, org: t.org, label: "MEMBER"}
	t.member, err = resolver.resolve(cmd.Context(), args[1], false)
	return t, err
}

// route is the API path of the member's suspension in the group.
func (t groupSuspensionTarget) route() string {
	return groupRoute(t.org, t.group.id, "principal-suspensions", t.member.userID)
}

// check advises checking a change of unknown outcome by the group's ID.
func (t groupSuspensionTarget) check() string {
	return checkBeforeRetry(groupCommand("suspension list", t.group.id, t.org))
}

// place names the group in human output.
func (t groupSuspensionTarget) place() string {
	return "in group " + output.CellText(t.group.display())
}

// who names the member in human output.
func (t groupSuspensionTarget) who() string {
	return "member " + output.CellText(t.member.display())
}

func newGroupSuspensionAdd(d Dependencies) *cobra.Command {
	var org, reason string
	var yes bool
	var o jsonOptions
	c := &cobra.Command{Use: "add GROUP MEMBER", Short: "Suspend a member in a group and the groups below it.", Args: positionalArguments("GROUP", "MEMBER")}
	f := c.Flags()
	orgFlag(c, &org)
	f.StringVar(&reason, "reason", "", "Why the member is suspended, shown to those who may clear it.")
	f.BoolVarP(&yes, "yes", "y", false, "Suspend without asking.")
	o.flags(c)
	c.RunE = run(func(cmd *cobra.Command, args []string) error {
		// Output options are checked before the arguments are resolved.
		if done, err := o.prepare(cmd, d, groupSuspensionAddFields); done || err != nil {
			return err
		}
		t, err := resolveSuspensionTarget(cmd, d, org, args, "Suspending members", "suspend members", "You cannot suspend yourself.", findGroup)
		if err != nil {
			return err
		}
		if err = confirmChange(cmd, d, yes, "suspending a member needs confirmation", "", "Suspend "+t.who()+" "+t.place()+"? Their new work and management changes there and in the groups below are blocked until the suspension is cleared. Running jobs finish."); err != nil {
			return err
		}
		record, status, err := t.api.DataRecordStatus(cmd.Context(), http.MethodPut, t.route(), map[string]any{"reason": groupReason(reason)})
		if err == nil && (fieldText(record, "user_id") != t.member.userID || fieldText(record, "scope_group_id") != t.group.id || (status != http.StatusCreated && status != http.StatusOK)) {
			// An answer for another member or group, or with a status that
			// does not say whether the suspension is new, cannot say it
			// applied.
			err = errors.New("unexpected API response: the suspension is not in the answer")
		}
		if err != nil {
			return groupFailure(t.cfg, err, groupRefusal{action: "suspend the member", notFound: groupSuspensionsHint + " " + delegationHint(t.org), unknown: t.check()})
		}
		created := status == http.StatusCreated
		record["group_id"], record["group_path"], record["member"], record["created"] = t.group.id, t.group.pathValue(), t.member.input, created
		if cmd.Flags().Changed("json") {
			return o.record(cmd, d, record, groupSuspensionAddFields)
		}
		// The API sets the reason given on a suspension already in place,
		// clearing it when none is given.
		said := "Suspended " + t.who() + " " + t.place() + "."
		switch {
		case created:
		case record["reason"] == nil:
			said = "Member " + output.CellText(t.member.display()) + " was already suspended " + t.place() + "; the suspension now has no reason."
		default:
			said = "Member " + output.CellText(t.member.display()) + " was already suspended " + t.place() + "; the suspension now has the reason given."
		}
		if record["reason"] != nil {
			said += "\nReason: " + output.CellText(fieldText(record, "reason"))
		}
		_, err = fmt.Fprintln(d.Out, said)
		return err
	})
	return c
}

func newGroupSuspensionClear(d Dependencies) *cobra.Command {
	var org string
	var yes bool
	var o jsonOptions
	c := &cobra.Command{Use: "clear GROUP MEMBER", Short: "Clear a member's suspension in a group.", Args: positionalArguments("GROUP", "MEMBER")}
	orgFlag(c, &org)
	c.Flags().BoolVarP(&yes, "yes", "y", false, "Clear without asking.")
	o.flags(c)
	c.RunE = run(func(cmd *cobra.Command, args []string) error {
		if done, err := o.prepare(cmd, d, groupSuspensionClearFields); done || err != nil {
			return err
		}
		t, err := resolveSuspensionTarget(cmd, d, org, args, "Clearing member suspensions", "clear member suspensions", "You cannot clear your own suspension.", findHeldGroup)
		if err != nil {
			return err
		}
		// The API answers a clear the same whether or not the member was
		// suspended, so the group's suspensions are read first; a member who
		// is not suspended is left alone.
		rows, _, err := listGroupSuspensions(cmd.Context(), t.cfg, t.api, t.org, t.group, 0)
		if err != nil {
			return err
		}
		record := map[string]any{"group_id": t.group.id, "group_path": t.group.pathValue(), "member": t.member.input, "user_id": t.member.userID, "suspension_id": nil, "cleared": false}
		if i := slices.IndexFunc(rows, func(row map[string]any) bool { return fieldText(row, "user_id") == t.member.userID }); i >= 0 {
			record["suspension_id"] = rows[i]["suspension_id"]
			if err = confirmChange(cmd, d, yes, "clearing a member suspension needs confirmation", "", "Clear the suspension of "+t.who()+" "+t.place()+"?"); err != nil {
				return err
			}
			if _, err = t.api.Do(cmd.Context(), http.MethodDelete, t.route(), nil); err != nil {
				return groupFailure(t.cfg, err, groupRefusal{action: "clear the member's suspension", notFound: groupSuspensionsHint, unknown: t.check()})
			}
			record["cleared"] = true
		}
		if cmd.Flags().Changed("json") {
			return o.record(cmd, d, record, groupSuspensionClearFields)
		}
		said := "Cleared the suspension of " + t.who() + " " + t.place() + "."
		if record["cleared"] == false {
			said = "Member " + output.CellText(t.member.display()) + " is not suspended " + t.place() + "; nothing changed."
		}
		_, err = fmt.Fprintln(d.Out, said)
		return err
	})
	return c
}
