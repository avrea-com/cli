package commands

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/avrea-com/cli/client"
	"github.com/avrea-com/cli/config"
	"github.com/avrea-com/cli/output"
	"github.com/spf13/cobra"
)

var groupGrantFields = []string{"grant_id", "principal_type", "group_id", "group_path", "api_key_id", "resource_type", "resource_id", "access_level", "granted_by", "created_at", "updated_at"}

var groupGrantResultFields = []string{"group_id", "group_path", "resource_type", "resource_id", "resource", "access_level", "previous_level", "action", "status", "detail", "outcome"}

// groupGrantLevels is the API's access ladder, lowest first. The API decides
// which of them each object type takes; groupGrantType.levels only says so in
// help and completion.
var groupGrantLevels = []string{"read", "write", "admin"}

// groupGrantPageLimit is the largest page GET .../resource-grants serves.
const groupGrantPageLimit = 1000

// repositorySearchLimit is the longest text the repository listing searches for.
const repositorySearchLimit = 200

var installationIDPattern = lazyRegexp("^ins-[0-9a-f]{32}$")

// groupGrantType is an object type a group can hold a grant on, and the
// options that name one object of it and every object of it.
type groupGrantType struct {
	// prefix starts the type's IDs.
	kind, flag, all, prefix string
	// levelRequired makes a value name its level: the released token commands
	// disagree on what a bare VM ID grants.
	levelRequired bool
	// levelless marks a released type-wide option that takes no level and
	// grants read.
	levelless bool
	// levels are the levels the API takes for the type, as help and
	// completion offer them. The parser accepts the whole ladder and leaves
	// the refusal to the API.
	levels []string
}

var groupGrantTypes = []groupGrantType{
	{kind: "repository", flag: "repo", all: "all-repos", prefix: "rep-", levels: groupGrantLevels},
	{kind: "customer_vm", flag: "vm", all: "all-vms", prefix: "cvm-", levelRequired: true, levels: groupGrantLevels},
	{kind: "installation", flag: "installation", all: "all-installations", prefix: "ins-", levels: groupGrantLevels[:1]},
	{kind: "egress_firewall_rule", flag: "firewall-rule", all: "all-firewall-rules", prefix: "efr-", levelless: true, levels: groupGrantLevels[:1]},
}

// groupGrantOptionNames lists the grant options as an error names them.
func groupGrantOptionNames() string {
	var names []string
	for _, t := range groupGrantTypes {
		names = append(names, "--"+t.flag, "--"+t.all)
	}
	return joinOr(names)
}

// groupGrantOptions are the grant options of add and remove, one entry per
// groupGrantTypes entry. A removal names objects without a level, and its
// type-wide options are switches.
type groupGrantOptions struct {
	remove  bool
	objects [][]string
	levels  []string
	wide    []bool
}

func (g *groupGrantOptions) flags(c *cobra.Command) {
	f := c.Flags()
	g.objects, g.levels, g.wide = make([][]string, len(groupGrantTypes)), make([]string, len(groupGrantTypes)), make([]bool, len(groupGrantTypes))
	for i, t := range groupGrantTypes {
		_, noun := groupGrantNouns(t.kind)
		object := "Grant on one " + noun + ", repeatable."
		every := "Grant on every " + noun + ", including later ones."
		if g.remove {
			object = "Remove the grant on one " + noun + ", repeatable."
			every = "Remove the grant on every " + noun + "; grants on single ones stay."
		}
		if t.flag == "repo" {
			f.StringArrayVarP(&g.objects[i], t.flag, "R", nil, object)
		} else {
			f.StringArrayVar(&g.objects[i], t.flag, nil, object)
		}
		if g.remove || t.levelless {
			f.BoolVar(&g.wide[i], t.all, false, every)
		} else {
			f.StringVar(&g.levels[i], t.all, "", every)
		}
	}
}

// groupGrantNouns names an object type for people: the type as a table shows
// it, and one object of it in a sentence.
func groupGrantNouns(kind string) (label, noun string) {
	label, _ = serviceTokenGrantLabel(map[string]any{"resource_type": kind})
	switch kind {
	case "repository":
		return label, "repository hosted by Avrea"
	case "egress_firewall_rule":
		return label, "organization egress firewall rule"
	}
	return label, label
}

// groupGrantItem is one grant a command adds or removes. spec is the object
// as the caller named it, and id what that resolved to; both are empty for
// every object of the type. level is empty for a removal.
type groupGrantItem struct {
	kind, spec, id, level string
	wide                  bool
}

func (i groupGrantItem) edge() string { return i.kind + "\x00" + i.id }

// record is the item's row in the request body.
func (i groupGrantItem) record(group string) map[string]any {
	row := map[string]any{"group_id": group, "resource_type": i.kind, "resource_id": nil}
	if !i.wide {
		row["resource_id"] = i.id
	}
	if i.level != "" {
		row["access_level"] = i.level
	}
	return row
}

// object names what the item is on, for people.
func (i groupGrantItem) object() string {
	label, resource := groupGrantLabel(i.record(""))
	switch {
	case i.wide:
		return resource
	case i.spec != i.id:
		return label + " " + output.CellText(i.spec) + " (" + resource + ")"
	}
	return label + " " + resource
}

// A group's repository grant covers only repositories hosted by Avrea.
func groupGrantLabel(row map[string]any) (string, string) {
	if row["resource_type"] == "repository" && row["resource_id"] == nil && row["principal_type"] != "api_key" {
		return "repository", "every repository hosted by Avrea"
	}
	return serviceTokenGrantLabel(row)
}

// splitGrantLevel separates a grant value from its :level suffix. Without one
// the grant is at read, unless the type requires the level.
func splitGrantLevel(spec string, t groupGrantType) (string, string, error) {
	target, level, given := spec, groupGrantLevels[0], false
	// Only the last colon starts a level: no object name or ID holds one.
	if index := strings.LastIndex(spec, ":"); index >= 0 {
		target, level, given = spec[:index], strings.ToLower(strings.TrimSpace(spec[index+1:])), true
	}
	target = strings.TrimSpace(target)
	if target != "" && slices.Contains(groupGrantLevels, level) && (given || !t.levelRequired) {
		return target, level, nil
	}
	flag := "--" + t.flag
	example := output.CellText(cmp.Or(target, "ID"))
	var uses []string
	for _, l := range groupGrantLevels {
		uses = append(uses, flag+" "+example+":"+l)
	}
	reason := "a level is " + joinOr(groupGrantLevels)
	if t.levelRequired && !given {
		_, noun := groupGrantNouns(t.kind)
		reason = "a group's " + noun + " grant names its level"
	}
	return "", "", &ExitError{2, fmt.Sprintf("Error: Invalid %s value %s: %s. Use %s.", flag, pythonQuote(output.CellText(spec)), reason, joinOr(uses))}
}

// objectItem reads one object value before any request: its level, unless
// the value is for a removal or a listing, which take none, and its ID when
// the type has no names.
func (t groupGrantType) objectItem(spec string, levels bool) (groupGrantItem, error) {
	flag := "--" + t.flag
	item := groupGrantItem{kind: t.kind, spec: strings.TrimSpace(spec)}
	switch {
	case levels:
		var err error
		if item.spec, item.level, err = splitGrantLevel(spec, t); err != nil {
			return item, err
		}
	case strings.Contains(spec, ":"):
		return item, &ExitError{2, fmt.Sprintf("Error: Invalid %s value %s: only an added grant takes a level.", flag, pythonQuote(output.CellText(spec)))}
	case item.spec == "":
		return item, &ExitError{2, "Error: Invalid " + flag + " value '': expected a name or an ID."}
	}
	switch t.kind {
	case "customer_vm":
		if !serviceTokenVMPattern().MatchString(item.spec) {
			return item, serviceTokenIDError(flag, spec, "VM", "cvm-")
		}
	case "egress_firewall_rule":
		if !serviceTokenRulePattern().MatchString(item.spec) {
			return item, serviceTokenIDError(flag, spec, "rule", "efr-")
		}
	}
	return item, nil
}

// items reads the grant options before any request.
func (g groupGrantOptions) items(cmd *cobra.Command) ([]groupGrantItem, error) {
	var items []groupGrantItem
	for i, t := range groupGrantTypes {
		for _, spec := range g.objects[i] {
			item, err := t.objectItem(spec, !g.remove)
			if err != nil {
				return nil, err
			}
			items = append(items, item)
		}
		if !cmd.Flags().Changed(t.all) {
			continue
		}
		item := groupGrantItem{kind: t.kind, wide: true}
		switch {
		case g.remove || t.levelless:
			// A switch set to false asks for nothing.
			if !g.wide[i] {
				continue
			}
			if !g.remove {
				item.level = groupGrantLevels[0]
			}
		default:
			// Read as a level after a colon is.
			item.level = strings.ToLower(strings.TrimSpace(g.levels[i]))
			if err := validateChoice(t.all, item.level, groupGrantLevels); err != nil {
				return nil, err
			}
		}
		items = append(items, item)
	}
	if len(items) == 0 {
		return nil, &ExitError{2, "Error: Pass at least one of " + groupGrantOptionNames() + "."}
	}
	return items, nil
}

// groupGrantResolver turns the names of repositories and installations into
// IDs; the other types are named by ID only.
type groupGrantResolver struct {
	cfg    config.Config
	api    *client.Client
	org    string
	remove bool
	// list resolves the object of a listing, which also shows tokens' grants.
	list bool
	// search is the one repository name a command gives, which the listing
	// then searches for instead of returning every repository.
	search        string
	repositories  []map[string]any
	installations []map[string]any
}

// resolve gives every item its ID and folds repeats of one object into one
// item. One object at two levels is refused.
func (r *groupGrantResolver) resolve(ctx context.Context, items []groupGrantItem) ([]groupGrantItem, error) {
	var names []string
	for _, item := range items {
		if item.kind == "repository" && !item.wide && !repositoryIDPattern().MatchString(item.spec) {
			names = append(names, strings.ToLower(item.spec))
		}
	}
	if names = distinct(names); len(names) == 1 && len(names[0]) <= repositorySearchLimit {
		r.search = names[0]
	}
	var resolved []groupGrantItem
	for _, item := range items {
		var err error
		switch {
		case item.wide:
		case item.kind == "repository":
			item.id, err = r.repository(ctx, item.spec)
		case item.kind == "installation":
			item.id, err = r.installation(ctx, item.spec)
		default:
			item.id = item.spec
		}
		if err != nil {
			return nil, err
		}
		// Only a type-wide item has no ID, so the edge tells it apart.
		i := slices.IndexFunc(resolved, func(other groupGrantItem) bool { return other.edge() == item.edge() })
		switch {
		case i < 0:
			resolved = append(resolved, item)
		case resolved[i].level != item.level:
			return nil, &ExitError{2, fmt.Sprintf("Error: %s is named at both %s and %s; pass it once at the level it needs.", item.object(), resolved[i].level, item.level)}
		}
	}
	return resolved, nil
}

// goneHint tells a removal how to name an object that no longer has a name.
func (r *groupGrantResolver) goneHint(prefix string) string {
	if !r.remove {
		return ""
	}
	return " To remove a grant on one that is gone, pass its ID (" + prefix + "...), which `avr group grant list GROUP` shows."
}

// repository resolves a repository hosted by Avrea, the only kind a group
// grant takes: access to any other repository follows its code host.
func (r *groupGrantResolver) repository(ctx context.Context, value string) (string, error) {
	if repositoryIDPattern().MatchString(value) {
		return value, nil
	}
	named := func(row map[string]any) bool {
		return strings.EqualFold(fieldText(row, "name"), value) || repositoryFullNamed(row, value)
	}
	if r.repositories == nil {
		// One listing serves every name of the command, so a batch of names
		// costs no request per name. A single name is searched for instead.
		r.repositories = []map[string]any{}
		query := url.Values{"platform": {"avrea"}, "limit": {strconv.Itoa(groupGrantPageLimit)}}
		if r.search != "" {
			query.Set("q", r.search)
		}
		for page, err := range repositoryPages(ctx, r.api, r.org, query) {
			if err != nil {
				return "", apiError(r.cfg, err, "list the repositories hosted by Avrea")
			}
			r.repositories = append(r.repositories, page.Items...)
		}
	}
	// Names of repositories hosted by Avrea are unique in the organization
	// without case, so the first match is the only one.
	for _, row := range r.repositories {
		if named(row) && repositoryIDPattern().MatchString(fieldText(row, "repository_id")) {
			return fieldText(row, "repository_id"), nil
		}
	}
	quoted := pythonQuote(output.CellText(value))
	if len(value) <= repositorySearchLimit {
		// A miss is explained when a repository on a code host has the name.
		// One page of the search decides: the command fails either way, and
		// a short name can match a page of other repositories after another.
		page, err := r.api.Repositories(ctx, r.org, url.Values{"q": {value}, "limit": {strconv.Itoa(groupGrantPageLimit)}})
		if err != nil {
			return "", apiError(r.cfg, err, "look up the repository")
		}
		for _, row := range page.Items {
			if !named(row) || fieldText(row, "platform") == "avrea" {
				continue
			}
			message := "Error: Invalid value for '--repo': " + quoted + " names " + output.CellText(fieldText(row, "full_name")) + ", which a code host holds"
			if r.list {
				// A token's grant can name it. The ID is given rather than
				// used: a name can match repositories on several code hosts.
				return "", &ExitError{2, message + ", so no group grant applies to it.\n  Hint: To list the grants on it, such as a token's, pass its ID: --repo " + output.CellText(fieldText(row, "repository_id"))}
			}
			return "", &ExitError{2, message + ". A group grant takes only repositories hosted by Avrea; access to this one follows its code host."}
		}
	}
	message := "Error: Invalid value for '--repo': no repository hosted by Avrea is named " + quoted + ", or it is hidden from you."
	if strings.HasPrefix(value, "rep-") {
		message += " A repository ID is rep- followed by 32 lowercase hexadecimal characters."
	}
	return "", &ExitError{2, message + "\n  Hint: Run `avr repo list --org " + shellQuotePython(r.org) + "` to see repositories." + r.goneHint("rep-")}
}

// installation resolves an installation by the name of its namespace on the
// code host, which is unique only per code host.
func (r *groupGrantResolver) installation(ctx context.Context, value string) (string, error) {
	if installationIDPattern().MatchString(value) {
		return value, nil
	}
	if r.installations == nil {
		rows, _, err := walkPages("installation", 0, func(cursor string, _ int) (client.Page, error) {
			query := url.Values{}
			if cursor != "" {
				query.Set("cursor", cursor)
			}
			// A short answer would hide a match, or the second match of a name
			// that needs the ID.
			page, err := r.api.StrictDataList(ctx, "/orgs/"+url.PathEscape(r.org)+"/installations", query)
			if err != nil {
				return page, apiError(r.cfg, err, "list installations")
			}
			return page, nil
		})
		if err != nil {
			return "", err
		}
		r.installations = rows
	}
	var matches []map[string]any
	for _, row := range r.installations {
		if strings.EqualFold(fieldText(row, "target_name"), value) && installationIDPattern().MatchString(fieldText(row, "installation_id")) {
			matches = append(matches, row)
		}
	}
	quoted := pythonQuote(output.CellText(value))
	switch len(matches) {
	case 0:
		message := "Error: Invalid value for '--installation': no installation is named " + quoted + ", or it is hidden from you."
		if strings.HasPrefix(value, "ins-") {
			message += " An installation ID is ins- followed by 32 lowercase hexadecimal characters."
		}
		// The listing covers every organization of the caller, so the hint
		// names the one whose installation the grant takes.
		return "", &ExitError{2, message + "\n  Hint: Run `avr org install list` to see installations, and pass the ID of one in organization " + output.CellText(r.org) + "." + r.goneHint("ins-")}
	case 1:
		return fieldText(matches[0], "installation_id"), nil
	}
	var message strings.Builder
	fmt.Fprintf(&message, "Error: Invalid value for '--installation': %s names %d installations:", quoted, len(matches))
	for _, row := range matches {
		fmt.Fprintf(&message, "\n    %s  (%s, %s)", output.CellText(fieldText(row, "installation_id")), output.CellText(fieldText(row, "platform")), output.CellText(fieldText(row, "target_name")))
	}
	message.WriteString("\n  Hint: Pass the installation ID.")
	return "", &ExitError{2, message.String()}
}

func newGroupGrant(d Dependencies) *cobra.Command {
	c := &cobra.Command{Use: "grant", Aliases: []string{"grants"}, Short: "List, add and remove a group's resource grants."}
	c.AddCommand(newGroupGrantList(d), newGroupGrantChange(d, "add"), newGroupGrantChange(d, "remove"))
	return c
}

// groupGrantContext resolves the organization and warns a personal access
// token or service token before the first request (see warnAccountCredential).
func groupGrantContext(ctx context.Context, d Dependencies, org string) (config.Config, *client.Client, string, error) {
	return orgContext(ctx, d, org, func(cfg config.Config) error { return warnAccountCredential(d, cfg, "group grants are") })
}

// groupGrantsRoute is the API path of the organization's stored grants.
func groupGrantsRoute(org string, parts ...string) string {
	path := "/orgs/" + url.PathEscape(org) + "/resource-grants"
	for _, part := range parts {
		path += "/" + part
	}
	return path
}

// listGroupGrants reads the grants a selector matches, up to limit rows; a
// limit of 0 reads them all.
func listGroupGrants(ctx context.Context, cfg config.Config, api *client.Client, org string, selector url.Values, limit int, notFound string) ([]map[string]any, bool, error) {
	return walkPages("grant", limit, func(cursor string, wanted int) (client.Page, error) {
		size := groupGrantPageLimit
		if wanted > 0 {
			size = min(wanted, groupGrantPageLimit)
		}
		query := url.Values{"limit": {strconv.Itoa(size)}}
		for key, values := range selector {
			query[key] = values
		}
		if cursor != "" {
			query.Set("cursor", cursor)
		}
		// An answer without its rows is not an empty list: an add decides
		// from this listing whether it lowers a grant.
		page, err := api.StrictDataList(ctx, groupGrantsRoute(org), query)
		if err != nil {
			return page, groupFailure(cfg, err, groupRefusal{action: "list resource grants", notFound: notFound})
		}
		for _, row := range page.Items {
			kind, _ := row["resource_type"].(string)
			level, _ := row["access_level"].(string)
			resource, ok := nullableGrantField(row, "resource_id")
			if !ok || kind == "" || level == "" {
				return page, errors.New("unexpected API response: invalid grant object, type or level")
			}
			if group := selector.Get("group_id"); group != "" {
				if row["principal_type"] != "group" || row["group_id"] != strings.TrimPrefix(group, "eq.") {
					return page, errors.New("unexpected API response: grant does not belong to the requested group")
				}
			} else if selector.Get("resource_type") != "eq."+kind || (resource != "" && selector.Get("resource_id") != "eq."+resource) {
				return page, errors.New("unexpected API response: grant does not apply to the requested object")
			}
		}
		return page, nil
	})
}

func newGroupGrantList(d Dependencies) *cobra.Command {
	var org string
	var limit int
	var o jsonOptions
	objects := make([]string, len(groupGrantTypes))
	c := &cobra.Command{Use: "list [GROUP]", Short: "List the grants a group holds, or the grants on one object.", Args: cobra.MaximumNArgs(1)}
	f := c.Flags()
	orgFlag(c, &org)
	for i, t := range groupGrantTypes {
		_, noun := groupGrantNouns(t.kind)
		help := "List the grants that apply to one " + noun + "."
		if t.flag == "repo" {
			f.StringVarP(&objects[i], t.flag, "R", "", help)
		} else {
			f.StringVar(&objects[i], t.flag, "", help)
		}
	}
	f.IntVarP(&limit, "limit", "L", 100, "Maximum grants.")
	o.flags(c)
	c.RunE = run(func(cmd *cobra.Command, args []string) error {
		// Before the selector, so --json ? lists the fields without one.
		if done, err := o.prepare(cmd, d, groupGrantFields); done || err != nil {
			return err
		}
		// One selector: the API lists a group's grants, or the grants on an
		// object, never both at once.
		var object *groupGrantItem
		for i, t := range groupGrantTypes {
			if !f.Changed(t.flag) {
				continue
			}
			if object != nil || len(args) > 0 {
				return &ExitError{2, "Error: Pass GROUP or one object option, not several: the list starts from a group or from one object."}
			}
			found, err := t.objectItem(objects[i], false)
			if err != nil {
				return err
			}
			object = &found
		}
		value := ""
		if object == nil {
			if len(args) == 0 {
				return &ExitError{2, "Error: Pass GROUP, or one object option to list the grants on that object."}
			}
			var err error
			if value, err = groupReference(args[0], "GROUP"); err != nil {
				return err
			}
		}
		if limit < 1 {
			return &ExitError{2, "Error: --limit must be at least 1."}
		}
		cfg, api, id, err := groupGrantContext(cmd.Context(), d, org)
		if err != nil {
			return err
		}
		paths := map[string]string{}
		selector := url.Values{}
		notFound := groupHiddenHint
		if object == nil {
			group, err := findGroup(cmd.Context(), cfg, api, id, value, "GROUP")
			if err != nil {
				return err
			}
			paths[group.id] = group.path
			selector.Set("group_id", "eq."+group.id)
		} else {
			resolved, err := (&groupGrantResolver{cfg: cfg, api: api, org: id, list: true}).resolve(cmd.Context(), []groupGrantItem{*object})
			if err != nil {
				return err
			}
			selector.Set("resource_type", "eq."+resolved[0].kind)
			selector.Set("resource_id", "eq."+resolved[0].id)
			notFound = "The object may not exist, or no grant you can see applies to it. Grants may also be unavailable with this credential, organization or server."
		}
		rows, more, err := listGroupGrants(cmd.Context(), cfg, api, id, selector, limit, notFound)
		if err != nil {
			return err
		}
		// The grants on an object belong to several groups, which the listing
		// names by path where it shows one: on a terminal, and in JSON that
		// selects group_path. Reading every group for a column nobody sees
		// would cost a large organization a request per 250 groups.
		shown := d.IsTerminal()
		if cmd.Flags().Changed("json") {
			fields, _ := output.Fields(o.fields, groupGrantFields)
			shown = slices.Contains(fields, "group_path")
		}
		grouped := slices.ContainsFunc(rows, func(row map[string]any) bool { return fieldText(row, "group_id") != "" })
		if object != nil && grouped && shown {
			groups, err := listGroups(cmd.Context(), cfg, api, id)
			if err != nil {
				return err
			}
			for i, names := range groupPaths(groups) {
				paths[fieldText(groups[i], "group_id")] = strings.Join(names, "/")
			}
		}
		for _, row := range rows {
			row["group_path"] = nil
			if path := paths[fieldText(row, "group_id")]; path != "" {
				row["group_path"] = path
			}
		}
		if cmd.Flags().Changed("json") {
			err = o.list(cmd, d, rows, groupGrantFields)
		} else {
			err = renderGroupGrants(d, rows)
		}
		if err == nil && more {
			_, err = fmt.Fprintf(d.Err, "\nShowing the first %d grants. Raise --limit to see more.\n", len(rows))
		}
		return err
	})
	return c
}

func renderGroupGrants(d Dependencies, rows []map[string]any) error {
	if !d.IsTerminal() {
		headers := []string{"grant_id", "principal_type", "group_id", "api_key_id", "resource_type", "resource_id", "access_level"}
		cells := make([][]string, 0, len(rows))
		for _, row := range rows {
			line := make([]string, len(headers))
			for i, key := range headers {
				line[i] = fieldText(row, key)
			}
			cells = append(cells, line)
		}
		return output.Table(d.Out, headers, cells, true)
	}
	if len(rows) == 0 {
		_, err := fmt.Fprintln(d.Out, "No grants.")
		return err
	}
	cells := make([][]string, 0, len(rows))
	for _, row := range rows {
		// A token's grant is its own selection, listed for administrators and
		// changed with the token commands.
		holder := "token " + fieldText(row, "api_key_id")
		if fieldText(row, "principal_type") == "group" {
			holder = groupRef{id: fieldText(row, "group_id"), path: fieldText(row, "group_path")}.display()
		}
		label, resource := groupGrantLabel(row)
		cells = append(cells, []string{holder, label, resource, fieldText(row, "access_level"), fieldText(row, "grant_id")})
	}
	return output.Grid(d.Out, []string{"Holder", "Type", "Object", "Level", "Grant ID"}, cells)
}

// groupGrantChange says what an add does to the level the group holds on the
// same object, and whether that needs approval: a type-wide grant, a level
// that drops or cannot be compared, and a raise to admin.
func groupGrantChange(item groupGrantItem, held string) (text string, ask bool) {
	have, want := slices.Index(groupGrantLevels, held), slices.Index(groupGrantLevels, item.level)
	switch {
	case held == "":
		return "grant " + item.level, item.wide || item.level == "admin"
	case held == item.level:
		return "already " + item.level, false
	case have < 0:
		return "replace " + output.CellText(held) + " with " + item.level, true
	case want < have:
		return "lower from " + held + " to " + item.level, true
	}
	return "raise from " + held + " to " + item.level, item.wide || item.level == "admin"
}

// newGroupGrantChange builds `group grant add` and `group grant remove`. Each
// sends one bulk request, which the API applies in one transaction with a
// result per grant and an item limit of its own; avr never splits a batch.
func newGroupGrantChange(d Dependencies, action string) *cobra.Command {
	var org string
	var yes bool
	var o jsonOptions
	g := groupGrantOptions{remove: action == "remove"}
	short, approve := "Grant a group access to resources.", "Change grants without asking."
	if g.remove {
		short, approve = "Remove a group's grants.", "Remove without asking."
	}
	c := &cobra.Command{Use: action + " GROUP", Short: short, Args: func(cmd *cobra.Command, args []string) error {
		err := positionalArguments("GROUP")(cmd, args)
		// A level after an option that takes none reads as a second argument.
		if err == nil || len(args) != 2 || !slices.Contains(groupGrantLevels, strings.ToLower(args[1])) {
			return err
		}
		hint := "For one object, put the level after a colon, for example --repo tools:write."
		switch {
		case action == "remove":
			hint = "A removal takes no level; pass the option alone."
		case cmd.Flags().Changed("all-firewall-rules"):
			hint = "--all-firewall-rules grants read and takes no level."
		}
		return &ExitError{2, "Error: Got unexpected extra argument (" + args[1] + ")\n  Hint: " + hint}
	}}
	orgFlag(c, &org)
	g.flags(c)
	c.Flags().BoolVarP(&yes, "yes", "y", false, approve)
	o.flags(c)
	c.RunE = run(func(cmd *cobra.Command, args []string) error {
		value, err := groupReference(args[0], "GROUP")
		if err != nil {
			return err
		}
		// Output options are checked, and fields listed, before the grant
		// options: --json ? needs none of them.
		if done, err := o.prepare(cmd, d, groupGrantResultFields); done || err != nil {
			return err
		}
		items, err := g.items(cmd)
		if err != nil {
			return err
		}
		cfg, api, id, err := groupGrantContext(cmd.Context(), d, org)
		if err != nil {
			return err
		}
		group, err := findGroup(cmd.Context(), cfg, api, id, value, "GROUP")
		if err != nil {
			return err
		}
		if items, err = (&groupGrantResolver{cfg: cfg, api: api, org: id, remove: g.remove}).resolve(cmd.Context(), items); err != nil {
			return err
		}
		name := output.CellText(group.display())
		var preface strings.Builder
		ask := g.remove
		if g.remove {
			fmt.Fprintf(&preface, "Remove %d grant(s) from group %s:", len(items), name)
			for _, item := range items {
				fmt.Fprintf(&preface, "\n  %s", item.object())
			}
		} else if !yes {
			// The group's own grants decide whether this asks: an add replaces
			// the level the group holds, so it can lower one. Another writer
			// can still change a grant in between: last writer wins.
			held, _, err := listGroupGrants(cmd.Context(), cfg, api, id, url.Values{"group_id": {"eq." + group.id}}, 0, groupHiddenHint)
			if err != nil {
				return err
			}
			levels := map[string]string{}
			for _, row := range held {
				levels[groupGrantItem{kind: fieldText(row, "resource_type"), id: fieldText(row, "resource_id")}.edge()] = fieldText(row, "access_level")
			}
			fmt.Fprintf(&preface, "Change the grants of group %s:", name)
			for _, item := range items {
				text, needs := groupGrantChange(item, levels[item.edge()])
				ask = ask || needs
				fmt.Fprintf(&preface, "\n  %s: %s", item.object(), text)
			}
		}
		if ask {
			question := "Apply them? They change the group's own grants, which its members and the members of its subgroups have."
			if g.remove {
				question = "Remove them? A removal takes only the group's own grant: a type-wide grant or a parent group can still give the access."
			}
			if err = confirmChange(cmd, d, yes, "changing these group grants needs confirmation", preface.String(), question); err != nil {
				return err
			}
		}
		records := make([]map[string]any, len(items))
		for i, item := range items {
			records[i] = item.record(group.id)
		}
		// The check names the group by ID: a rerun by path could reach
		// another group.
		check := checkBeforeRetry(groupCommand("grant list", group.id, id))
		refusal := groupRefusal{
			action:   action + " group grants",
			notFound: "Changing group grants is not available with this credential, organization or server.",
			busy:     "Another change holds the organization's grants or a named object; the request is safe to retry.",
			unknown:  check,
		}
		response, err := api.Do(cmd.Context(), http.MethodPost, groupGrantsRoute(id, "bulk"), map[string]any{action: records})
		if err != nil {
			return groupFailure(cfg, err, refusal)
		}
		rows, extra, err := groupGrantResults(action, group, items, response)
		if err != nil {
			return groupFailure(cfg, err, refusal)
		}
		if cmd.Flags().Changed("json") {
			err = o.list(cmd, d, rows, groupGrantResultFields)
		} else {
			err = renderGroupGrantResults(d, group, items, rows)
		}
		summary := bulkSummary("grant", rows, extra, check)
		if err != nil {
			// The summary can be the only report that a grant did not change,
			// so an output failure must not hide it.
			if summary != "" {
				_, _ = fmt.Fprintln(d.Err, summary)
			}
			return err
		}
		if absent := len(slices.DeleteFunc(slices.Clone(rows), func(row map[string]any) bool { return row["outcome"] != "not_granted" })); absent > 0 {
			if _, err = fmt.Fprintf(d.Err, "%d of these the group did not hold itself. Its members may still have the access through a type-wide grant or a parent group: `avr org members access MEMBER` explains a member's access.\n", absent); err != nil {
				return err
			}
		}
		if summary != "" {
			return &ExitError{1, summary}
		}
		return nil
	})
	return c
}

// nullableGrantField distinguishes a wildcard or absent level (JSON null)
// from a missing, empty, or malformed field in a grant response.
func nullableGrantField(row map[string]any, key string) (string, bool) {
	value, found := row[key]
	if value == nil {
		return "", found
	}
	s, ok := value.(string)
	return s, ok && s != ""
}

// groupGrantResults pairs each requested grant with the API's result for it.
// A grant whose result bulkResult cannot trust is reported as unknown, never
// as success.
func groupGrantResults(action string, group groupRef, items []groupGrantItem, response map[string]any) ([]map[string]any, int, error) {
	// A result for another group answers for no item of this request.
	byEdge, err := bulkResultsBy(response, func(result map[string]any) string {
		return fieldText(result, "group_id") + "\x00" + groupGrantItem{kind: fieldText(result, "resource_type"), id: fieldText(result, "resource_id")}.edge()
	})
	if err != nil {
		return nil, 0, err
	}
	rows := make([]map[string]any, len(items))
	for i, item := range items {
		row := item.record(group.id)
		row["group_path"], row["resource"], row["access_level"] = nil, nil, nil
		if group.path != "" {
			row["group_path"] = group.path
		}
		if !item.wide {
			row["resource"] = item.spec
		}
		if item.level != "" {
			row["access_level"] = item.level
		}
		row["action"], row["status"], row["detail"], row["previous_level"] = action, "unknown", nil, nil
		key := group.id + "\x00" + item.edge()
		result, problem := bulkResult(byEdge[key], action, "grant")
		delete(byEdge, key)
		switch {
		case result == nil:
			row["detail"] = problem
		case !validGrantReceipt(result, action):
			row["detail"] = "the API returned an incomplete or invalid grant receipt"
		case fieldText(result, "access_level") != item.level:
			// A receipt at another level does not confirm this request.
			row["detail"] = "the API answered for another level: " + pythonValue(result["access_level"])
		default:
			row["status"], row["detail"], row["previous_level"] = result["status"], result["detail"], result["previous_level"]
		}
		row["outcome"] = groupGrantOutcome(row)
		rows[i] = row
	}
	// What is left answers for no requested grant: the write did something
	// this command did not ask for, or reports another request's.
	extra := 0
	for _, results := range byEdge {
		extra += len(results)
	}
	return rows, extra, nil
}

func validGrantReceipt(result map[string]any, action string) bool {
	_, objectOK := nullableGrantField(result, "resource_id")
	_, levelOK := nullableGrantField(result, "access_level")
	previous, previousOK := nullableGrantField(result, "previous_level")
	return objectOK && levelOK && previousOK && (action != "remove" || result["status"] != "ok" || previous != "")
}

// groupGrantOutcome says in one word what an item did. A change already in
// place counts as success, so a rerun is safe.
func groupGrantOutcome(row map[string]any) string {
	action, previous := fieldText(row, "action"), fieldText(row, "previous_level")
	switch fieldText(row, "status") {
	case "ok":
		if action == "remove" {
			return "removed"
		}
		have, want := slices.Index(groupGrantLevels, previous), slices.Index(groupGrantLevels, fieldText(row, "access_level"))
		switch {
		case previous == "":
			return "granted"
		case have < 0:
			return "replaced"
		case want < have:
			return "lowered"
		}
		return "raised"
	case "noop":
		if action == "remove" {
			return "not_granted"
		}
		return "unchanged"
	case "error":
		return "refused"
	}
	return "unknown"
}

// groupGrantRefusals explains the API's reasons for refusing one grant.
var groupGrantRefusals = map[string]string{
	"outside_actor_subtree": "you do not manage this group's grants, or the group does not exist",
	"group_suspended":       "the group is suspended",
	"external_object":       "a code host holds this repository, and a group grant takes only repositories hosted by Avrea",
	"target_not_found":      "the object does not exist, or is hidden from you",
	"level_not_allowed":     "this type of object does not take the level",
	"access_not_held":       "you can grant only access you hold yourself, and only an organization administrator changes a type-wide grant of the root group",
}

func renderGroupGrantResults(d Dependencies, group groupRef, items []groupGrantItem, rows []map[string]any) error {
	if !d.IsTerminal() {
		cells := make([][]string, 0, len(rows))
		for _, row := range rows {
			// The API's reason stays with a grant that did not change.
			result := fieldText(row, "outcome")
			if result == "refused" || result == "unknown" {
				result += ": " + fieldText(row, "detail")
			}
			cells = append(cells, []string{fieldText(row, "group_id"), fieldText(row, "group_path"), fieldText(row, "resource_type"), fieldText(row, "resource_id"), fieldText(row, "access_level"), result})
		}
		return output.Table(d.Out, []string{"group_id", "group_path", "resource_type", "resource_id", "access_level", "result"}, cells, true)
	}
	if _, err := fmt.Fprintln(d.Out, "Group "+output.CellText(group.display())); err != nil {
		return err
	}
	cells := make([][]string, 0, len(rows))
	for i, row := range rows {
		level, previous := fieldText(row, "access_level"), output.CellText(fieldText(row, "previous_level"))
		result := fieldText(row, "outcome")
		switch result {
		case "granted":
			result += " " + level
		case "raised", "lowered", "replaced":
			result += " from " + previous + " to " + level
		case "unchanged":
			result = "already " + level
		case "removed":
			result += " (was " + previous + ")"
		case "not_granted":
			result = "no grant of its own"
		case "refused":
			detail := fieldText(row, "detail")
			result += ": " + cmp.Or(groupGrantRefusals[detail], output.CellText(detail))
		default:
			result += ": " + output.CellText(fieldText(row, "detail"))
		}
		cells = append(cells, []string{items[i].object(), result})
	}
	return output.Grid(d.Out, []string{"Grant", "Result"}, cells)
}
