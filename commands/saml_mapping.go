package commands

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/avrea-com/cli/client"
	"github.com/avrea-com/cli/config"
	"github.com/avrea-com/cli/output"
	"github.com/spf13/cobra"
)

var samlMappingFields = []string{"mapping_id", "idp_group", "group_id", "group_path", "idp_connection_id", "organization_id", "created_by", "created_at", "updated_at"}

var samlMappingAddFields = append(slices.Clone(samlMappingFields), "parent_id", "parent_path")

var samlMappingRemoveFields = append(slices.Clone(samlMappingFields), "removed")

var samlUnmappedFields = []string{"idp_group", "first_seen_at", "last_seen_at"}

// samlListPageLimit is the largest page the SAML group listings serve.
const samlListPageLimit = 250

var samlMappingPattern = lazyRegexp("^sgm-[0-9a-f]{32}$")

// The API's reasons for refusing a mapping that samlMappingConflict explains.
const (
	samlMappingExists  = "This IdP group is already mapped"
	samlTargetNotOwned = "The target must be a group owned by this organization's identity provider"
)

// What a 404 from the mapping routes can mean.
const (
	samlMappingsHidden = "SAML group mappings are not available with this credential, organization or server."
	samlUnmappedHidden = "Unmapped IdP groups are not available with this credential, organization or server."
)

func samlMappingsCommand(org string) string {
	return avrCommand("org saml mapping list", org)
}

func newSAMLMapping(d Dependencies) *cobra.Command {
	c := &cobra.Command{Use: "mapping", Aliases: []string{"mappings"}, Short: "List, add and remove SAML group mappings."}
	c.AddCommand(newSAMLMappingList(d), newSAMLMappingAdd(d), newSAMLMappingRemove(d))
	return c
}

// samlListing reads up to limit rows of a SAML group listing, or all of them
// for a limit of 0, following its cursors.
func samlListing(ctx context.Context, cfg config.Config, api *client.Client, path, noun string, limit int, notFound string) ([]map[string]any, bool, error) {
	return pagedList(ctx, cfg, api, path, noun, limit, samlListPageLimit, groupRefusal{action: "list " + noun + "s", notFound: notFound})
}

// samlMappingGroups returns the path of each group by ID. The mappings can be
// listed and removed where groups cannot be, as when groups are unavailable
// to the organization, so a group list that cannot be read leaves the groups
// named by ID, with a warning.
func samlMappingGroups(ctx context.Context, d Dependencies, cfg config.Config, api *client.Client, org string) map[string]string {
	rows, err := listGroups(ctx, cfg, api, org)
	if err != nil {
		reason, _, _ := strings.Cut(strings.TrimPrefix(err.Error(), "Error: "), "\n")
		_, _ = fmt.Fprintln(d.Err, "Warning: Groups are shown by ID only: their paths could not be read: "+reason)
		return nil
	}
	return groupPathsByID(rows)
}

// mappingGroup is the group a mapping row targets, with its path when paths
// holds it.
func mappingGroup(row map[string]any, paths map[string]string) groupRef {
	id := fieldText(row, "group_id")
	return groupRef{id: id, path: paths[id]}
}

func newSAMLMappingList(d Dependencies) *cobra.Command {
	var org string
	var limit int
	var o jsonOptions
	c := &cobra.Command{Use: "list", Short: "List the IdP groups mapped to Avrea groups.", Args: cobra.NoArgs}
	orgFlag(c, &org)
	c.Flags().IntVarP(&limit, "limit", "L", 100, "Maximum mappings.")
	o.flags(c)
	c.RunE = run(func(cmd *cobra.Command, _ []string) error {
		if limit < 1 {
			return &ExitError{2, "Error: --limit must be at least 1."}
		}
		if done, err := o.prepare(cmd, d, samlMappingFields); done || err != nil {
			return err
		}
		cfg, api, id, err := peopleContext(cmd.Context(), d, org, "SAML group mappings are")
		if err != nil {
			return err
		}
		rows, more, err := samlListing(cmd.Context(), cfg, api, samlBase(id)+"/group-mappings", "mapping", limit, samlMappingsHidden)
		if err != nil {
			return err
		}
		var paths map[string]string
		if len(rows) > 0 {
			paths = samlMappingGroups(cmd.Context(), d, cfg, api, id)
		}
		for _, row := range rows {
			row["group_path"] = mappingGroup(row, paths).pathValue()
		}
		if cmd.Flags().Changed("json") {
			err = o.list(cmd, d, rows, samlMappingFields)
		} else {
			err = renderSAMLMappings(d, rows, paths)
		}
		if err == nil && more {
			_, err = fmt.Fprintf(d.Err, "\nShowing the first %d mappings. Raise --limit to see more.\n", len(rows))
		}
		return err
	})
	return c
}

func renderSAMLMappings(d Dependencies, rows []map[string]any, paths map[string]string) error {
	if !d.IsTerminal() {
		headers := []string{"mapping_id", "idp_group", "group_id", "group_path", "created_at"}
		return output.Table(d.Out, headers, fieldCells(rows, headers), true)
	}
	if len(rows) == 0 {
		_, err := fmt.Fprintln(d.Out, "No mappings.")
		return err
	}
	cells := make([][]string, 0, len(rows))
	for _, row := range rows {
		cells = append(cells, []string{fieldText(row, "mapping_id"), fieldText(row, "idp_group"), mappingGroup(row, paths).display(), formatTimestamp(fieldText(row, "created_at"))})
	}
	return output.Grid(d.Out, []string{"Mapping ID", "IdP group", "Group", "Created"}, cells)
}

func newSAMLMappingAdd(d Dependencies) *cobra.Command {
	var org, group, newGroup, parent, label string
	var yes bool
	var o jsonOptions
	c := &cobra.Command{Use: "add IDP_GROUP", Short: "Map an IdP group to an Avrea group.", Args: positionalArguments("IDP_GROUP")}
	f := c.Flags()
	orgFlag(c, &org)
	f.StringVar(&group, "group", "", "A group SAML owns: a group name, path or ID (grp-...).")
	f.StringVar(&newGroup, "new-group", "", "Create a group SAML owns with this name.")
	f.StringVar(&parent, "parent", "", "The new group's parent: a group name, path or ID (grp-...).")
	f.StringVar(&label, "label", "", "A short label shown with the new group.")
	f.BoolVarP(&yes, "yes", "y", false, "Map without asking.")
	o.flags(c)
	c.RunE = run(func(cmd *cobra.Command, args []string) error {
		if done, err := o.prepare(cmd, d, samlMappingAddFields); done || err != nil {
			return err
		}
		idpGroup, name := args[0], strings.TrimSpace(newGroup)
		creating := f.Changed("new-group")
		switch {
		case creating == f.Changed("group"):
			return &ExitError{2, "Error: Pass --group GROUP for a group SAML owns, or --new-group NAME --parent GROUP to create one."}
		case !creating && (f.Changed("parent") || f.Changed("label")):
			return &ExitError{2, "Error: --parent and --label describe a new group; pass them with --new-group."}
		case creating && name == "":
			return &ExitError{2, "Error: Invalid value for '--new-group': a group needs a name."}
		case creating && !f.Changed("parent"):
			return &ExitError{2, "Error: Missing option '--parent'. Pass the new group's parent, such as --parent Organization for a group at the top of the tree."}
		}
		option, given := "--group", group
		if creating {
			option, given = "--parent", parent
		}
		value, err := groupReference(given, option)
		if err != nil {
			return err
		}
		cfg, api, id, err := peopleContext(cmd.Context(), d, org, "SAML group mappings are")
		if err != nil {
			return err
		}
		resolved, err := findGroup(cmd.Context(), cfg, api, id, value, option)
		if err != nil {
			return err
		}
		quoted := pythonQuote(output.CellText(idpGroup))
		body := map[string]any{"idp_group": idpGroup}
		prompt := "Map IdP group " + quoted + " to group " + output.CellText(resolved.display()) + "?"
		if creating {
			created := map[string]any{"display_name": name, "parent_id": resolved.id}
			if label != "" {
				created["label"] = label
			}
			body["new_group"] = created
			prompt = "Map IdP group " + quoted + " to a new group " + pythonQuote(output.CellText(name)) + " below " + output.CellText(resolved.display()) + "?"
		} else {
			body["group_id"] = resolved.id
		}
		prompt += " Your identity provider then decides who belongs to it: a member whose sign-in names the IdP group joins at that sign-in."
		if err = confirmChange(cmd, d, yes, "mapping an IdP group needs confirmation", "", prompt); err != nil {
			return err
		}
		record, err := api.DataRecord(cmd.Context(), http.MethodPost, samlBase(id)+"/group-mappings", body)
		switch {
		case err != nil:
		case !samlMappingPattern().MatchString(fieldText(record, "mapping_id")):
			err = errors.New("unexpected API response: the mapping has no valid mapping_id")
		case fieldText(record, "idp_group") != idpGroup:
			err = errors.New("unexpected API response: the mapping is for another IdP group")
		case creating && !serviceTokenGroupPattern().MatchString(fieldText(record, "group_id")):
			err = errors.New("unexpected API response: the mapping has no valid group_id")
		case !creating && fieldText(record, "group_id") != resolved.id:
			err = errors.New("unexpected API response: the mapping is for another group")
		}
		if err != nil {
			return peopleFailure(cfg, err, groupRefusal{
				action:   "map the IdP group",
				notFound: groupUnavailableHint("group", "Mapping IdP groups"),
				conflict: samlMappingConflict(err, id, creating),
				unknown:  checkBeforeRetry(samlMappingsCommand(id)) + " Mappings are listed oldest first: raise --limit when the list says more remain.",
			})
		}
		target, parentID, parentPath := resolved, any(nil), any(nil)
		if creating {
			target = groupRef{id: fieldText(record, "group_id")}
			if resolved.path != "" {
				target.path = resolved.path + "/" + name
			}
			parentID, parentPath = resolved.id, resolved.pathValue()
		}
		record["group_path"], record["parent_id"], record["parent_path"] = target.pathValue(), parentID, parentPath
		if cmd.Flags().Changed("json") {
			return o.record(cmd, d, record, samlMappingAddFields)
		}
		pairs := [][2]string{{"Mapping ID", fieldText(record, "mapping_id")}, {"IdP group", fieldText(record, "idp_group")}, {"Group", target.display()}}
		if creating {
			pairs = append(pairs, [2]string{"Parent", resolved.display()})
		}
		pairs = append(pairs, [2]string{"Created", formatTimestamp(fieldText(record, "created_at"))})
		if err = output.KeyValues(d.Out, pairs); err != nil {
			return err
		}
		_, err = fmt.Fprintln(d.Out, "\nMembers join the group at their next sign-in that names the IdP group.")
		return err
	})
	return c
}

// samlMappingConflict explains a 409 a mapping create answered without
// Retry-After. An earlier attempt whose answer was lost may have made the
// mapping: a rerun then finds the IdP group mapped or, with --new-group, the
// name taken by the group that attempt created.
func samlMappingConflict(err error, org string, creating bool) string {
	var he *client.HTTPError
	if !errors.As(err, &he) {
		return ""
	}
	switch {
	case he.Detail == samlMappingExists:
		return "The IdP group already has a mapping, perhaps from an earlier attempt of yours: " + samlMappingsCommand(org) + " shows it."
	case he.Detail == groupNameTaken && creating:
		return "If an earlier attempt of yours made this mapping, " + samlMappingsCommand(org) + " shows it; otherwise choose another name."
	case he.Detail == samlTargetNotOwned:
		return "Only a group that a mapping already fills can take another: map the IdP group to a new group with --new-group NAME --parent GROUP."
	}
	return ""
}

func newSAMLMappingRemove(d Dependencies) *cobra.Command {
	var org string
	var yes bool
	var o jsonOptions
	c := &cobra.Command{Use: "remove MAPPING", Short: "Remove a SAML group mapping.", Args: positionalArguments("MAPPING")}
	orgFlag(c, &org)
	c.Flags().BoolVarP(&yes, "yes", "y", false, "Remove without asking.")
	o.flags(c)
	c.RunE = run(func(cmd *cobra.Command, args []string) error {
		value := args[0]
		if value == "" {
			return &ExitError{2, "Error: Invalid value for 'MAPPING': expected a mapping ID (sgm-...) or an IdP group."}
		}
		if done, err := o.prepare(cmd, d, samlMappingRemoveFields); done || err != nil {
			return err
		}
		cfg, api, id, err := peopleContext(cmd.Context(), d, org, "SAML group mappings are")
		if err != nil {
			return err
		}
		rows, _, err := samlListing(cmd.Context(), cfg, api, samlBase(id)+"/group-mappings", "mapping", 0, samlMappingsHidden)
		if err != nil {
			return err
		}
		// An IdP group has one mapping in an organization, and its value
		// matches exactly, as the identity provider sends it. A value shaped
		// like a mapping ID names that mapping; an IdP group spelled that way
		// is found when no mapping has the ID.
		match := func(key string) int {
			return slices.IndexFunc(rows, func(row map[string]any) bool { return fieldText(row, key) == value })
		}
		i := -1
		if samlMappingPattern().MatchString(value) {
			i = match("mapping_id")
		}
		if i < 0 {
			i = match("idp_group")
		}
		if i < 0 {
			return &ExitError{2, "Error: Invalid value for 'MAPPING': no mapping has the ID or IdP group " + pythonQuote(output.CellText(value)) + ".\n  Hint: Run " + samlMappingsCommand(id) + " to see mappings. An IdP group matches exactly, case included."}
		}
		record := maps.Clone(rows[i])
		mapping := fieldText(record, "mapping_id")
		group := mappingGroup(record, samlMappingGroups(cmd.Context(), d, cfg, api, id))
		what := "the mapping of IdP group " + pythonQuote(output.CellText(fieldText(record, "idp_group"))) + " to group " + output.CellText(group.display())
		prompt := "Remove " + what + " (" + output.CellText(mapping) + ")? Members lose the membership it gave at once, unless another mapping of the group also gives it. If it is the group's last mapping, the group becomes an ordinary Avrea group without members from sign-in."
		if err = confirmChange(cmd, d, yes, "removing a SAML group mapping needs confirmation", "", prompt); err != nil {
			return err
		}
		if _, err = api.Do(cmd.Context(), http.MethodDelete, samlBase(id)+"/group-mappings/"+url.PathEscape(mapping), nil); err != nil {
			return peopleFailure(cfg, err, groupRefusal{
				action:   "remove the SAML group mapping",
				notFound: "The mapping may already be removed: " + samlMappingsCommand(id) + " shows the current mappings.",
				// A rerun reads every mapping, where the list shows the
				// first 100.
				unknown: "Rerun " + avrCommand("org saml mapping remove", id, mapping) + ": it removes the mapping if it is still there, and finds no mapping with the ID once it is gone.",
			})
		}
		record["group_path"], record["removed"] = group.pathValue(), true
		if cmd.Flags().Changed("json") {
			return o.record(cmd, d, record, samlMappingRemoveFields)
		}
		_, err = fmt.Fprintln(d.Out, "Removed "+what+".")
		return err
	})
	return c
}

func newSAMLUnmappedGroups(d Dependencies) *cobra.Command {
	var org string
	var limit int
	var o jsonOptions
	c := &cobra.Command{Use: "unmapped-groups", Short: "List IdP groups seen at sign-in that no mapping names.", Args: cobra.NoArgs}
	orgFlag(c, &org)
	c.Flags().IntVarP(&limit, "limit", "L", 100, "Maximum IdP groups.")
	o.flags(c)
	c.RunE = run(func(cmd *cobra.Command, _ []string) error {
		if limit < 1 {
			return &ExitError{2, "Error: --limit must be at least 1."}
		}
		if done, err := o.prepare(cmd, d, samlUnmappedFields); done || err != nil {
			return err
		}
		cfg, api, id, err := peopleContext(cmd.Context(), d, org, "SAML group mappings are")
		if err != nil {
			return err
		}
		rows, more, err := samlListing(cmd.Context(), cfg, api, samlBase(id)+"/unmapped-groups", "IdP group", limit, samlUnmappedHidden)
		if err != nil {
			return err
		}
		if cmd.Flags().Changed("json") {
			err = o.list(cmd, d, rows, samlUnmappedFields)
		} else {
			err = renderUnmappedGroups(d, rows)
		}
		if err == nil && more {
			_, err = fmt.Fprintf(d.Err, "\nShowing the first %d IdP groups. Raise --limit to see more.\n", len(rows))
		}
		return err
	})
	return c
}

func renderUnmappedGroups(d Dependencies, rows []map[string]any) error {
	if !d.IsTerminal() {
		return output.Table(d.Out, samlUnmappedFields, fieldCells(rows, samlUnmappedFields), true)
	}
	if len(rows) == 0 {
		_, err := fmt.Fprintln(d.Out, "No unmapped IdP groups.")
		return err
	}
	cells := make([][]string, 0, len(rows))
	for _, row := range rows {
		cells = append(cells, []string{fieldText(row, "idp_group"), formatTimestamp(fieldText(row, "first_seen_at")), formatTimestamp(fieldText(row, "last_seen_at"))})
	}
	return output.Grid(d.Out, []string{"IdP group", "First seen", "Last seen"}, cells)
}
