package commands

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/mail"
	"net/url"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/avrea-com/cli/client"
	"github.com/avrea-com/cli/config"
	"github.com/avrea-com/cli/output"
	"github.com/spf13/cobra"
)

var groupMemberFields = []string{"user_id", "name", "email", "source", "stale_sources", "added_at"}

var groupMemberResultFields = []string{"group_id", "group_path", "member", "user_id", "action", "status", "detail"}

// groupMemberPageLimit is the largest page GET .../members serves.
const groupMemberPageLimit = 250

// groupMemberBatchLimit is the most members one bulk request may change.
const groupMemberBatchLimit = 250

var userIDPattern = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(`^usr-[0-9a-f]{32}$`) })

// memberRef is a member as the caller named them, and whom that resolved to.
type memberRef struct{ input, userID, name string }

func (m memberRef) display() string {
	if m.name == "" || m.name == m.input {
		return m.userID
	}
	return m.name + " (" + m.userID + ")"
}

// memberResolver turns a MEMBER argument into a user ID. A write names a
// member by user ID, @me or a verified email: a display name is set by the
// member, so one who took a name an administrator uses for someone else would
// receive what was meant for that person. Reads also accept a name.
type memberResolver struct {
	cfg     config.Config
	api     *client.Client
	org     string
	label   string
	me      string
	members []map[string]any
	// verified holds the rows the email lookup answered, by user ID, for a
	// caller that needs more of the member than the ID.
	verified map[string]map[string]any
}

// memberKind is how a MEMBER argument names a member.
type memberKind int

const (
	memberSelf memberKind = iota
	memberID
	memberEmail
	memberName
)

// classifyMember reads a MEMBER argument without asking the API, so a value no
// request could resolve is refused before any request. A refusal offers @me
// only where self says the command takes it.
// userIDShape says what a user ID looks like.
const userIDShape = "A user ID is usr- followed by 32 lowercase hexadecimal characters."

func classifyMember(value, label string, names, self bool) (memberKind, error) {
	value = strings.TrimSpace(value)
	me := ""
	if self {
		me = ", @me"
	}
	switch {
	case value == "":
		return 0, &ExitError{2, "Error: Invalid value for '" + label + "': expected a user ID (usr-...)" + me + " or an email address."}
	case value == "@me":
		return memberSelf, nil
	case userIDPattern().MatchString(value):
		return memberID, nil
	case strings.Contains(strings.TrimPrefix(value, "@"), "@") && (!names || wholeAddress(value) || quotedAddress(value)):
		// A read also takes a display name, which may contain @; a change
		// never does, so there any @ means an address.
		return memberEmail, nil
	case strings.HasPrefix(value, "usr-") && !names:
		return 0, &ExitError{2, "Error: Invalid value for '" + label + "': " + pythonQuote(output.CellText(value)) + " is not a user ID. " + userIDShape}
	case names:
		// A read takes a value shaped like a user ID as a name too: members
		// choose their names, so one may start with usr-.
		return memberName, nil
	}
	return 0, &ExitError{2, "Error: Invalid value for '" + label + "': " + pythonQuote(output.CellText(value)) + " is not a user ID" + me + " or an email address. A change names a member by user ID or verified email, never by display name, which members set themselves.\n  Hint: Ask the person for their user ID (avr auth status shows it), or an organization administrator."}
}

func (r *memberResolver) resolve(ctx context.Context, value string, names bool) (memberRef, error) {
	value = strings.TrimSpace(value)
	kind, err := classifyMember(value, r.label, names, true)
	if err != nil {
		return memberRef{}, err
	}
	switch kind {
	case memberSelf:
		if r.me == "" {
			record, err := r.api.Do(ctx, http.MethodGet, "/users/me", nil)
			if err != nil {
				return memberRef{}, apiError(r.cfg, err, "read your account")
			}
			if r.me = fieldText(record, "id"); !userIDPattern().MatchString(r.me) {
				return memberRef{}, errors.New("unexpected API response: your account has no user ID")
			}
		}
		return memberRef{input: value, userID: r.me}, nil
	case memberID:
		return memberRef{input: value, userID: value}, nil
	case memberEmail:
		return r.byEmail(ctx, value)
	case memberName:
		return r.byName(ctx, value)
	default:
		return memberRef{}, fmt.Errorf("unknown member kind %d", kind)
	}
}

// byEmail asks the API for the active member who verified the address. The API
// answers only for members the caller may manage and answers any other address
// as no match, so a miss never means the address is unknown to Avrea.
func (r *memberResolver) byEmail(ctx context.Context, email string) (memberRef, error) {
	page, err := r.api.PostList(ctx, "/orgs/"+url.PathEscape(r.org)+"/member-lookups", map[string]any{"email": email})
	quoted := pythonQuote(output.CellText(email))
	if err != nil {
		var he *client.HTTPError
		if errors.As(err, &he) && he.Status == 404 && !reauthenticationRequired(he) {
			return memberRef{}, &ExitError{1, "Error: Looking up members by email is not available with this credential, organization or server (HTTP 404).\n  Hint: Name the member by user ID instead."}
		}
		result := apiError(r.cfg, err, "look up members by email")
		if errors.As(err, &he) && he.Status == 403 && !reauthenticationRequired(he) {
			result = insertTokenHint(result, "Only administrators who manage members can look them up by email.")
		}
		return memberRef{}, result
	}
	switch len(page.Items) {
	case 0:
		return memberRef{}, &ExitError{1, "Error: No member you can manage has verified " + quoted + ".\n  Hint: Ask the person for their user ID (avr auth status shows it), or an organization administrator. Never take one from a name in the member list: members set their names themselves."}
	case 1:
		id := fieldText(page.Items[0], "user_id")
		if !userIDPattern().MatchString(id) {
			return memberRef{}, fmt.Errorf("unexpected API response: the member who verified %s has no user ID", quoted)
		}
		if r.verified == nil {
			r.verified = map[string]map[string]any{}
		}
		r.verified[id] = page.Items[0]
		return memberRef{input: email, userID: id, name: fieldText(page.Items[0], "name")}, nil
	}
	return memberRef{}, fmt.Errorf("unexpected API response: %d members verified %s", len(page.Items), quoted)
}

// byName matches a display name, ignoring case, over the organization's
// active members. Reads only.
func (r *memberResolver) byName(ctx context.Context, name string) (memberRef, error) {
	if r.members == nil {
		rows, err := listOrganizationMembers(ctx, r.cfg, r.api, r.org)
		if err != nil {
			return memberRef{}, err
		}
		r.members = rows
	}
	var matches []memberRef
	for _, row := range r.members {
		if strings.EqualFold(fieldText(row, "state"), "active") && strings.EqualFold(fieldText(row, "name"), name) {
			matches = append(matches, memberRef{input: name, userID: fieldText(row, "user_id"), name: fieldText(row, "name")})
		}
	}
	quoted := pythonQuote(output.CellText(name))
	switch len(matches) {
	case 0:
		message := "Error: Invalid value for '" + r.label + "': no active member is named " + quoted + "."
		if strings.HasPrefix(name, "usr-") {
			message += " " + userIDShape
		}
		return memberRef{}, &ExitError{1, message + "\n  Hint: Run `avr org members --org " + shellQuotePython(r.org) + "` to see members, or pass a user ID."}
	case 1:
		return matches[0], nil
	}
	var message strings.Builder
	fmt.Fprintf(&message, "Error: Invalid value for '%s': %s names %d members:", r.label, quoted, len(matches))
	for _, m := range matches {
		fmt.Fprintf(&message, "\n    %s", output.CellText(m.userID))
	}
	message.WriteString("\n  Hint: Pass the user ID.")
	return memberRef{}, &ExitError{1, message.String()}
}

// resolveMembers resolves each MEMBER value for a write, once per person.
func resolveMembers(ctx context.Context, resolver *memberResolver, values []string) ([]memberRef, error) {
	var members []memberRef
	seen := map[string]bool{}
	for _, value := range values {
		member, err := resolver.resolve(ctx, value, false)
		if err != nil {
			return nil, err
		}
		if !seen[member.userID] {
			seen[member.userID] = true
			members = append(members, member)
		}
	}
	return members, nil
}

// listOrganizationMembers reads every member, following cursors if the API
// pages the listing.
func listOrganizationMembers(ctx context.Context, cfg config.Config, api *client.Client, org string) ([]map[string]any, error) {
	rows, _, err := walkPages("member", 0, func(cursor string, _ int) (client.Page, error) {
		query := url.Values{}
		if cursor != "" {
			query.Set("cursor", cursor)
		}
		page, err := api.DataList(ctx, "/orgs/"+url.PathEscape(org)+"/members", query)
		if err != nil {
			return page, apiError(cfg, err, "list members")
		}
		return page, nil
	})
	return rows, err
}

// memberValues reads MEMBER arguments and, with --file, one member per line;
// blank lines, comments and repeats are skipped. More than limit members are
// refused; a limit of 0 leaves the count to the API.
func memberValues(ctx context.Context, d Dependencies, args []string, file string, limit int) ([]string, error) {
	values := make([]string, len(args))
	for i, arg := range args {
		values[i] = strings.TrimSpace(arg)
	}
	values = distinct(values)
	if file != "" {
		reader := d.In
		if file != "-" {
			handle, err := os.Open(file)
			if err != nil {
				return nil, &ExitError{2, "Error: Invalid value for '--file': " + err.Error()}
			}
			defer func() { _ = handle.Close() }()
			reader = handle
		}
		// Reading stops at the first member past the limit, and an
		// interrupt ends a read that standard input keeps open. The read owns
		// its own slice, since it can outlive an interrupted command, and
		// starts no read after the interrupt: the rest of the input belongs
		// to whatever reads it next.
		given := values
		var err error
		values, err = configurationRead(ctx, func() ([]string, error) {
			read := slices.Clone(given)
			seen := map[string]bool{}
			for _, value := range read {
				seen[value] = true
			}
			scanner := bufio.NewScanner(untilDone{ctx, reader})
			for (limit == 0 || len(read) <= limit) && scanner.Scan() {
				if line := strings.TrimSpace(scanner.Text()); line != "" && !memberFileComment(line) && !seen[line] {
					seen[line] = true
					read = append(read, line)
				}
			}
			return read, scanner.Err()
		})
		if err != nil {
			return nil, err
		}
	}
	if limit > 0 && len(values) > limit {
		return nil, &ExitError{2, fmt.Sprintf("Error: One change takes at most %d members; more were given.\n  Hint: Split the list and run the command once per part.", limit)}
	}
	return values, nil
}

// untilDone starts no read once its context is done. A scanner reads again
// inside one Scan while a line is incomplete, so the check sits here.
type untilDone struct {
	ctx    context.Context
	reader io.Reader
}

func (u untilDone) Read(p []byte) (int, error) {
	if err := u.ctx.Err(); err != nil {
		return 0, err
	}
	return u.reader.Read(p)
}

// memberFileComment reports whether a --file line is a comment: one starting
// with #, unless the whole line is an email address, which may start with #
// too. Skipping such an address would leave that member unchanged; a line
// read as an address that no member verified fails the lookup instead.
func memberFileComment(line string) bool {
	if !strings.HasPrefix(line, "#") {
		return false
	}
	return !wholeAddress(line)
}

// wholeAddress reports whether value is an email address and nothing else.
func wholeAddress(value string) bool {
	address, err := mail.ParseAddress(value)
	return err == nil && address.Address == value
}

// quotedAddress reports whether value is an email address with a quoted local
// part, such as "Ada Smith"@example.com, and nothing else. Identity providers
// verify such addresses, and the API matches them as spelled, quotes kept.
// The quoted part must end right before the @ and the domain follow it as
// parsed: anything else around them, such as "" <ada@example.com> (Ops), is a
// name or a comment.
func quotedAddress(value string) bool {
	address, err := mail.ParseAddress(value)
	if err != nil || address.Name != "" || !strings.HasPrefix(value, `"`) {
		return false
	}
	quoteEnd := strings.LastIndex(value, `"@`)
	return quoteEnd > 0 && value[quoteEnd+2:] == address.Address[strings.LastIndex(address.Address, "@")+1:]
}

func newGroupMember(d Dependencies) *cobra.Command {
	c := &cobra.Command{Use: "member", Aliases: []string{"members"}, Short: "List, add and remove a group's members."}
	c.AddCommand(newGroupMemberList(d), newGroupRosterChange(d, groupMemberRoster, "add"), newGroupRosterChange(d, groupMemberRoster, "remove"))
	return c
}

func newGroupMemberList(d Dependencies) *cobra.Command {
	var org string
	var limit int
	var o jsonOptions
	c := &cobra.Command{Use: "list GROUP", Short: "List a group's direct members.", Args: positionalArguments("GROUP")}
	orgFlag(c, &org)
	c.Flags().IntVarP(&limit, "limit", "L", 100, "Maximum members.")
	o.flags(c)
	c.RunE = run(func(cmd *cobra.Command, args []string) error {
		value, err := groupReference(args[0], "GROUP")
		if err != nil {
			return err
		}
		if limit < 1 {
			return &ExitError{2, "Error: --limit must be at least 1."}
		}
		if done, err := o.prepare(cmd, d, groupMemberFields); done || err != nil {
			return err
		}
		cfg, api, id, err := personContext(cmd.Context(), d, org, "Listing group members", "list group members")
		if err != nil {
			return err
		}
		group, err := findGroup(cmd.Context(), cfg, api, id, value, "GROUP")
		if err != nil {
			return err
		}
		rows, more, err := walkPages("member", limit, func(cursor string, wanted int) (client.Page, error) {
			query := url.Values{"limit": {strconv.Itoa(min(wanted, groupMemberPageLimit))}}
			if cursor != "" {
				query.Set("cursor", cursor)
			}
			page, err := api.DataList(cmd.Context(), groupRoute(id, group.id, "members"), query)
			if err != nil {
				return page, groupFailure(cfg, err, groupRefusal{action: "list the group's members", notFound: groupHiddenHint})
			}
			return page, nil
		})
		if err != nil {
			return err
		}
		if cmd.Flags().Changed("json") {
			err = o.list(cmd, d, rows, groupMemberFields)
		} else {
			err = renderGroupMembers(d, rows)
		}
		if err == nil && more {
			_, err = fmt.Fprintf(d.Err, "\nShowing the first %d members. Raise --limit to see more.\n", len(rows))
		}
		return err
	})
	return c
}

func renderGroupMembers(d Dependencies, rows []map[string]any) error {
	headers := []string{"user_id", "name", "email", "source", "stale_sources"}
	cells := fieldCells(rows, headers)
	if !d.IsTerminal() {
		return output.Table(d.Out, headers, cells, true)
	}
	if len(rows) == 0 {
		_, err := fmt.Fprintln(d.Out, "No members.")
		return err
	}
	return output.Grid(d.Out, []string{"User ID", "Name", "Email", "Source", "Stale sources"}, cells)
}

// groupRoster is a list of people a group keeps, its members or its
// administrators, which add and remove change with one bulk request.
type groupRoster struct {
	command string // the avr group subcommand that lists it
	route   string // the API path below the group
	noun    string // one person on it
	plural  string
	// asks holds the actions that ask before sending.
	asks map[string]bool
	// limit is the most members one change takes, refused before sending; 0
	// leaves the count to the API.
	limit    int
	notFound string
	// delegated says a change needs delegation, which the 404 hint then names.
	delegated bool
	// present and absent say what an add and a remove found already in place.
	present, absent string
	// inherited completes the outcome of a result the API marks as leaving
	// authority from an ancestor group in place, when the roster has any.
	inherited string
	// refusals explains the API's reasons for refusing one person.
	refusals map[string]string
	// checkLimit says what the roster's list cannot show of a change whose
	// outcome is unknown, when there is such a case.
	checkLimit string
}

// Reasons the API gives for refusing one person in more than one batch.
const (
	refusedInactiveMember = "not an active member of the organization"
	refusedRootAdmin      = "an organization administrator, whom only an organization administrator can change"
)

var groupMemberRoster = groupRoster{
	command: "member", route: "members", noun: "member", plural: "members",
	asks: map[string]bool{"remove": true}, limit: groupMemberBatchLimit, notFound: groupHiddenHint,
	present: "already a member", absent: "not a member",
	refusals: map[string]string{
		// Only with delegation on: with it off, the removal takes the role too.
		"admin_grant_retained": "an administrator of this group; remove the role first with `avr group admin remove`",
		"not_org_member":       refusedInactiveMember,
		"root_admin_protected": refusedRootAdmin,
	},
}

// newGroupRosterChange builds `group member add` and `remove`, and their
// counterparts for the other rosters. Each sends one bulk request, which the
// API applies in one transaction with a result per member and an item limit
// of its own; avr never splits a batch.
func newGroupRosterChange(d Dependencies, roster groupRoster, action string) *cobra.Command {
	var org, file string
	var yes bool
	var o jsonOptions
	verb, gerund, preposition := "Add", "Adding", "to"
	if action == "remove" {
		verb, gerund, preposition = "Remove", "Removing", "from"
	}
	asks := roster.asks[action]
	c := &cobra.Command{Use: action + " GROUP [MEMBER]...", Short: verb + " " + roster.plural + " " + preposition + " a group.", Args: cobra.MinimumNArgs(1)}
	f := c.Flags()
	orgFlag(c, &org)
	f.StringVar(&file, "file", "", "Read members from a file, one per line; - reads standard input.")
	if asks {
		f.BoolVarP(&yes, "yes", "y", false, verb+" without asking.")
	}
	o.flags(c)
	c.RunE = run(func(cmd *cobra.Command, args []string) error {
		value, err := groupReference(args[0], "GROUP")
		if err != nil {
			return err
		}
		// Output options are checked, and fields listed, before any member is
		// read, so neither waits on standard input.
		if done, err := o.prepare(cmd, d, groupMemberResultFields); done || err != nil {
			return err
		}
		if asks && file == "-" && !yes {
			return &ExitError{2, "Error: " + gerund + " " + roster.plural + " read from standard input needs --yes: the confirmation prompt cannot read the same input."}
		}
		values, err := memberValues(cmd.Context(), d, args[1:], file, roster.limit)
		if err != nil {
			return err
		}
		if len(values) == 0 {
			return &ExitError{2, "Error: Pass at least one MEMBER, or --file."}
		}
		for _, value := range values {
			if _, err := classifyMember(value, "MEMBER", false, true); err != nil {
				return err
			}
		}
		cfg, api, id, err := personContext(cmd.Context(), d, org, "Changing group "+roster.plural, "change group "+roster.plural)
		if err != nil {
			return err
		}
		group, err := findGroup(cmd.Context(), cfg, api, id, value, "GROUP")
		if err != nil {
			return err
		}
		members, err := resolveMembers(cmd.Context(), &memberResolver{cfg: cfg, api: api, org: id, label: "MEMBER"}, values)
		if err != nil {
			return err
		}
		if asks {
			var preface strings.Builder
			fmt.Fprintf(&preface, "%s %d %s(s) %s group %s:", verb, len(members), roster.noun, preposition, output.CellText(group.display()))
			for _, member := range members {
				fmt.Fprintf(&preface, "\n  %s", output.CellText(member.display()))
			}
			if err = confirmChange(cmd, d, yes, strings.ToLower(gerund)+" group "+roster.plural+" needs confirmation", preface.String(), verb+" them?"); err != nil {
				return err
			}
		}
		ids := make([]string, len(members))
		for i, member := range members {
			ids[i] = member.userID
		}
		// The check names the group by ID: a rerun by path or email could
		// reach another group, or no longer find a member it removed.
		check := checkBeforeRetry(groupCommand(roster.command+" list", group.id, id))
		if roster.checkLimit != "" {
			check += " " + roster.checkLimit
		}
		refusal := groupRefusal{
			action:   action + " group " + roster.plural,
			notFound: roster.notFound,
			unknown:  check,
		}
		if roster.delegated {
			refusal.notFound += " " + delegationHint(id)
		}
		response, err := api.Do(cmd.Context(), http.MethodPost, groupRoute(id, group.id, roster.route, "bulk"), map[string]any{action: ids})
		if err != nil {
			return groupFailure(cfg, err, refusal)
		}
		rows, extra, err := groupMemberResults(action, roster.noun, members, response)
		if err != nil {
			return groupFailure(cfg, err, refusal)
		}
		for _, row := range rows {
			row["group_id"], row["group_path"] = group.id, group.pathValue()
		}
		if cmd.Flags().Changed("json") {
			err = o.list(cmd, d, rows, groupMemberResultFields)
		} else {
			err = roster.render(d, group, rows)
		}
		summary := bulkSummary(roster.noun, rows, extra, check)
		if err != nil {
			// The summary can be the only report that a member did not
			// change, so an output failure must not hide it.
			if summary != "" {
				_, _ = fmt.Fprintln(d.Err, summary)
			}
			return err
		}
		if summary != "" {
			return &ExitError{1, summary}
		}
		return nil
	})
	return c
}

// bulkResultsBy reads the results of a bulk answer and groups them by key,
// which identifies the item a result is for.
func bulkResultsBy(response map[string]any, key func(map[string]any) string) (map[string][]map[string]any, error) {
	raw, ok := response["results"].([]any)
	if !ok {
		return nil, errors.New("unexpected API response: expected results")
	}
	by := map[string][]map[string]any{}
	for _, item := range raw {
		result, ok := item.(map[string]any)
		if !ok {
			return nil, errors.New("unexpected API response: expected result objects")
		}
		k := key(result)
		by[k] = append(by[k], result)
	}
	return by, nil
}

// bulkResult returns the API's one result for an item of action, or why its
// outcome is unknown: the result is missing, repeated, for another action or
// of a status avr does not know. noun names the item.
func bulkResult(results []map[string]any, action, noun string) (map[string]any, string) {
	switch {
	case len(results) == 0:
		return nil, "the API returned no result for this " + noun
	case len(results) > 1:
		return nil, "the API returned more than one result for this " + noun
	case results[0]["action"] != action:
		return nil, "the API returned a result for another action"
	case !slices.Contains([]any{"ok", "noop", "error"}, results[0]["status"]):
		return nil, "the API returned a status this version of avr does not know: " + pythonValue(results[0]["status"])
	}
	return results[0], ""
}

// groupMemberResults pairs each requested member with the API's result for
// them. A member whose result bulkResult cannot trust is reported as unknown,
// never as success. noun names the item in that report; extra counts results
// for people the request did not name.
func groupMemberResults(action, noun string, members []memberRef, response map[string]any) ([]map[string]any, int, error) {
	byUser, err := bulkResultsBy(response, func(result map[string]any) string { return fieldText(result, "user_id") })
	if err != nil {
		return nil, 0, err
	}
	rows := make([]map[string]any, len(members))
	for i, member := range members {
		row := map[string]any{"member": member.input, "user_id": member.userID, "action": action, "status": "unknown", "detail": nil}
		if result, problem := bulkResult(byUser[member.userID], action, noun); result == nil {
			row["detail"] = problem
		} else {
			row["status"], row["detail"] = result["status"], result["detail"]
		}
		delete(byUser, member.userID)
		rows[i] = row
	}
	extra := 0
	for _, results := range byUser {
		extra += len(results)
	}
	return rows, extra, nil
}

// bulkSummary is the error that fails a bulk command unless every item, named
// by noun, was changed or already in place, counting refusals apart from
// unknown outcomes, which check tells how to verify; it is empty otherwise.
func bulkSummary(noun string, rows []map[string]any, extra int, check string) string {
	counts := map[any]int{}
	for _, row := range rows {
		counts[row["status"]]++
	}
	if counts["error"] == 0 && counts["unknown"] == 0 && extra == 0 {
		return ""
	}
	var parts []string
	for _, part := range []struct {
		status any
		label  string
	}{{"ok", "changed"}, {"noop", "already in place"}, {"error", "refused"}, {"unknown", "with an unknown outcome"}} {
		if counts[part.status] > 0 {
			parts = append(parts, fmt.Sprintf("%d %s", counts[part.status], part.label))
		}
	}
	var lines []string
	if counts["error"] > 0 || counts["unknown"] > 0 {
		lines = append(lines, "Error: Not every "+noun+" was changed: "+strings.Join(parts, ", ")+".")
	}
	if extra > 0 {
		lines = append(lines, fmt.Sprintf("Error: The API answered for %d %s(s) this command did not request.", extra, noun))
	}
	if counts["unknown"] > 0 || extra > 0 {
		lines = append(lines, "  Hint: "+check)
	}
	return strings.Join(lines, "\n")
}

// render names the group the change resolved with the results: in a heading
// on a terminal and in each row when piped, as group grant changes do.
func (r groupRoster) render(d Dependencies, group groupRef, rows []map[string]any) error {
	if !d.IsTerminal() {
		cells := make([][]string, 0, len(rows))
		for _, row := range rows {
			cells = append(cells, []string{fieldText(row, "group_id"), fieldText(row, "group_path"), fieldText(row, "member"), fieldText(row, "user_id"), r.outcome(row)})
		}
		return output.Table(d.Out, []string{"group_id", "group_path", "member", "user_id", "result"}, cells, true)
	}
	cells := make([][]string, 0, len(rows))
	for _, row := range rows {
		cells = append(cells, []string{fieldText(row, "member"), fieldText(row, "user_id"), r.outcome(row)})
	}
	if _, err := fmt.Fprintln(d.Out, "Group "+output.CellText(group.display())); err != nil {
		return err
	}
	return output.Grid(d.Out, []string{"Member", "User ID", "Result"}, cells)
}

// outcome says what one item did. A change already in place counts as
// success, so a rerun is safe.
func (r groupRoster) outcome(row map[string]any) string {
	action, status, detail := fieldText(row, "action"), fieldText(row, "status"), fieldText(row, "detail")
	var said string
	switch {
	case status == "ok" && action == "add":
		said = "added"
	case status == "ok" && action == "remove":
		said = "removed"
	case status == "noop" && action == "add":
		said = r.present
	case status == "noop" && action == "remove":
		said = r.absent
	case status == "error":
		if reason, ok := r.refusals[detail]; ok {
			detail = reason
		}
		return "refused: " + detail
	default:
		return status + ": " + detail
	}
	if r.inherited != "" && detail == "inherited_admin" {
		said += "; " + r.inherited
	}
	return said
}
