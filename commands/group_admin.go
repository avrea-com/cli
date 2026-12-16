package commands

import (
	"fmt"
	"net/url"

	"github.com/avrea-com/cli/client"
	"github.com/avrea-com/cli/output"
	"github.com/spf13/cobra"
)

var groupAdminFields = []string{"user_id", "name", "avatar_url", "granting_group_id", "granting_group_path", "inherited"}

// groupAdminRoster changes a group's direct administrators. Both directions
// ask first, and the API alone limits how many one change takes.
var groupAdminRoster = groupRoster{
	command: "admin", route: "admins", noun: "administrator", plural: "administrators",
	asks:     map[string]bool{"add": true, "remove": true},
	notFound: groupUnavailableHint("group", "Changing group administrators"), delegated: true,
	present: "already an administrator", absent: "not a direct administrator",
	inherited: "still an administrator through an ancestor group",
	refusals: map[string]string{
		"outside_actor_subtree": "you do not administer this group",
		"root_admin_protected":  refusedRootAdmin,
		// Only on add: deactivation and suspension never block a removal.
		"not_active_org_member": refusedInactiveMember + ", or their account is suspended",
	},
	// The list names each person once, by the topmost group that grants the
	// role, and leaves out one whose account or membership is not active.
	checkLimit: "The list cannot show the change for someone who also administers a group above, listed under that group either way, or for a deactivated or suspended person, who is not listed; repeating the change is safe.",
}

func newGroupAdmin(d Dependencies) *cobra.Command {
	c := &cobra.Command{Use: "admin", Aliases: []string{"admins"}, Short: "List, add and remove a group's administrators."}
	c.AddCommand(newGroupAdminList(d), newGroupRosterChange(d, groupAdminRoster, "add"), newGroupRosterChange(d, groupAdminRoster, "remove"))
	return c
}

func newGroupAdminList(d Dependencies) *cobra.Command {
	var org string
	var o jsonOptions
	c := &cobra.Command{Use: "list GROUP", Short: "List a group's administrators, direct and inherited.", Args: positionalArguments("GROUP")}
	orgFlag(c, &org)
	o.flags(c)
	c.RunE = run(func(cmd *cobra.Command, args []string) error {
		value, err := groupReference(args[0], "GROUP")
		if err != nil {
			return err
		}
		if done, err := o.prepare(cmd, d, groupAdminFields); done || err != nil {
			return err
		}
		cfg, api, id, err := personContext(cmd.Context(), d, org, "Listing group administrators", "list group administrators")
		if err != nil {
			return err
		}
		// Each row is named by the path of the group that grants it, so the
		// listing is read once, also for a group given by ID.
		groups, err := listGroups(cmd.Context(), cfg, api, id)
		if err != nil {
			return err
		}
		group, err := matchGroup(groups, value, "GROUP", id)
		if err != nil {
			return err
		}
		rows, _, err := walkPages("administrator", 0, func(cursor string, _ int) (client.Page, error) {
			query := url.Values{}
			if cursor != "" {
				query.Set("cursor", cursor)
			}
			page, err := api.StrictDataList(cmd.Context(), groupRoute(id, group.id, "admins"), query)
			if err != nil {
				return page, groupFailure(cfg, err, groupRefusal{action: "list the group's administrators", notFound: groupUnavailableHint("group", "Listing group administrators")})
			}
			return page, nil
		})
		if err != nil {
			return err
		}
		paths := groupPathsByID(groups)
		for _, row := range rows {
			row["granting_group_path"] = nil
			if path := paths[fieldText(row, "granting_group_id")]; path != "" {
				row["granting_group_path"] = path
			}
		}
		if cmd.Flags().Changed("json") {
			return o.list(cmd, d, rows, groupAdminFields)
		}
		return renderGroupAdmins(d, rows)
	})
	return c
}

func renderGroupAdmins(d Dependencies, rows []map[string]any) error {
	if !d.IsTerminal() {
		headers := []string{"user_id", "name", "granting_group_id", "granting_group_path", "inherited"}
		return output.Table(d.Out, headers, fieldCells(rows, headers), true)
	}
	if len(rows) == 0 {
		_, err := fmt.Fprintln(d.Out, "No administrators.")
		return err
	}
	cells := make([][]string, 0, len(rows))
	for _, row := range rows {
		granting := groupRef{id: fieldText(row, "granting_group_id"), path: fieldText(row, "granting_group_path")}
		inherited := "no"
		if row["inherited"] == true {
			inherited = "yes"
		}
		cells = append(cells, []string{fieldText(row, "user_id"), fieldText(row, "name"), granting.display(), inherited})
	}
	return output.Grid(d.Out, []string{"User ID", "Name", "Granted by", "Inherited"}, cells)
}
