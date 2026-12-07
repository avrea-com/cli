package commands

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/avrea-com/cli/client"
	"github.com/avrea-com/cli/config"
	"github.com/avrea-com/cli/output"
	"github.com/spf13/cobra"
)

var invitationFields = []string{"invitation_id", "organization_id", "invited_email", "invited_github_username", "role", "status", "source", "inviter_user_id", "accepted_by_user_id", "created_at", "expires_at"}

// receivedInvitationFields leaves out the invitation's token: it is the
// secret that accepts the invitation, and avr never prints it.
var receivedInvitationFields = []string{"invitation_id", "organization_id", "organization_name", "organization_slug", "role", "source", "inviter_user_id", "invited_email", "invited_github_username", "created_at", "expires_at"}

var invitationAcceptFields = []string{"invitation_id", "organization_id", "name", "slug", "role", "invitation_role"}

var invitationDeclineFields = []string{"invitation_id", "organization_id", "status"}

var collaboratorFields = []string{"login", "github_user_id", "highest_permission", "repository_count", "pending_invitation_id", "avatar_url"}

var invitationStatuses = []string{"pending", "accepted", "revoked", "declined"}

// collaboratorOrders are the orders the collaborator listing serves, named
// as the other listings name theirs.
var collaboratorOrders = []string{"login.asc", "repository_count.desc"}

// collaboratorPageLimit is the largest page the collaborator listing serves.
const collaboratorPageLimit = 200

var invitationIDPattern = lazyRegexp(`^oin-[0-9a-f]{32}$`)

var githubUserIDPattern = lazyRegexp(`^[1-9][0-9]*$`)

// githubLookupBusy is the API's reason for refusing an invitation before it
// writes one, when GitHub rate-limits the lookup of a typed username.
const githubLookupBusy = "GitHub is rate-limiting requests; please retry shortly"

func newOrgInvitation(d Dependencies) *cobra.Command {
	c := &cobra.Command{Use: "invitation", Aliases: []string{"invitations"}, Short: "Invite people to the organization and answer invitations."}
	c.AddCommand(newInvitationList(d), newInvitationCreate(d), newInvitationChange(d, "revoke"), newInvitationChange(d, "resend"), newInvitationCollaborators(d),
		newInvitationReceived(d), newInvitationAnswer(d, "accept"), newInvitationAnswer(d, "decline"))
	return c
}

func invitationsRoute(org string, parts ...string) string {
	path := "/orgs/" + url.PathEscape(org) + "/invitations"
	for _, part := range parts {
		path += "/" + url.PathEscape(part)
	}
	return path
}

func invitationListCommand(org string) string {
	return "`avr org invitation list --org " + shellQuotePython(org) + "`"
}

// invitee names whom an invitation is for.
func invitee(row map[string]any) string {
	if login := fieldText(row, "invited_github_username"); login != "" {
		return "@" + login
	}
	return fieldText(row, "invited_email")
}

// A pasted invitation token can land in an extra positional argument.
func invitationArguments(names ...string) cobra.PositionalArgs {
	return func(cmd *cobra.Command, args []string) error {
		if len(args) > len(names) {
			return &ExitError{2, "Error: Unexpected extra invitation argument."}
		}
		return positionalArguments(names...)(cmd, args)
	}
}

func invitationID(value string) (string, error) {
	value = strings.TrimSpace(value)
	if !invitationIDPattern().MatchString(value) {
		return "", &ExitError{2, "Error: The value given is not an invitation ID. An invitation ID is oin- followed by 32 lowercase hexadecimal characters."}
	}
	return value, nil
}

func newInvitationList(d Dependencies) *cobra.Command {
	var org, status string
	var o jsonOptions
	c := &cobra.Command{Use: "list", Short: "List the organization's invitations.", Args: invitationArguments()}
	orgFlag(c, &org)
	c.Flags().StringVar(&status, "status", "", "Show only invitations in this status.")
	o.flags(c)
	c.RunE = run(func(cmd *cobra.Command, _ []string) error {
		if done, err := o.prepare(cmd, d, invitationFields); done || err != nil {
			return err
		}
		if cmd.Flags().Changed("status") {
			if err := validateChoice("status", status, invitationStatuses); err != nil {
				return err
			}
		}
		cfg, api, id, err := peopleContext(cmd.Context(), d, org, "invitations are")
		if err != nil {
			return err
		}
		all, err := organizationInvitations(cmd.Context(), cfg, api, id)
		if err != nil {
			return err
		}
		rows := []map[string]any{}
		for _, row := range all {
			if status == "" || strings.EqualFold(fieldText(row, "status"), status) {
				rows = append(rows, row)
			}
		}
		if cmd.Flags().Changed("json") {
			return o.list(cmd, d, rows, invitationFields)
		}
		if !d.IsTerminal() {
			headers := []string{"invitation_id", "invited_email", "invited_github_username", "role", "status", "expires_at"}
			return output.Table(d.Out, headers, fieldCells(rows, headers), true)
		}
		if len(rows) == 0 {
			_, err = fmt.Fprintln(d.Out, "No invitations found.")
			return err
		}
		var cells [][]string
		for _, row := range rows {
			cells = append(cells, []string{fieldText(row, "invitation_id"), invitee(row), fieldText(row, "role"), strings.ToLower(fieldText(row, "status")), formatTimestamp(fieldText(row, "expires_at"))})
		}
		return output.Grid(d.Out, []string{"Invitation ID", "Invitee", "Role", "Status", "Expires"}, cells)
	})
	return c
}

// organizationInvitations reads every invitation of the organization,
// following cursors if the API pages the listing.
func organizationInvitations(ctx context.Context, cfg config.Config, api *client.Client, org string) ([]map[string]any, error) {
	rows, _, err := walkPages("invitation", 0, func(cursor string, _ int) (client.Page, error) {
		query := url.Values{}
		if cursor != "" {
			query.Set("cursor", cursor)
		}
		page, err := api.DataList(ctx, invitationsRoute(org), query)
		if err != nil {
			return page, peopleFailure(cfg, err, groupRefusal{action: "list the organization's invitations"})
		}
		return page, nil
	})
	return rows, err
}

// pendingInvitation reads the invitation a revoke asks about, so the
// question names whom it is for. An invitation that is unknown or no longer
// pending is refused before the question.
func pendingInvitation(ctx context.Context, cfg config.Config, api *client.Client, org, invitation string) (map[string]any, error) {
	rows, err := organizationInvitations(ctx, cfg, api, org)
	if err != nil {
		return nil, err
	}
	i := slices.IndexFunc(rows, func(row map[string]any) bool { return fieldText(row, "invitation_id") == invitation })
	if i < 0 {
		return nil, &ExitError{1, "Error: The organization has no invitation " + invitation + ".\n  Hint: Run " + invitationListCommand(org) + " to see its invitations."}
	}
	if status := fieldText(rows[i], "status"); !strings.EqualFold(status, "PENDING") {
		return nil, &ExitError{1, "Error: Invitation " + invitation + " is " + output.CellText(strings.ToLower(status)) + ", not pending, so there is nothing to revoke."}
	}
	return rows[i], nil
}

// renderInvitation reports what a write did to which invitation.
func renderInvitation(d Dependencies, did string, record map[string]any) error {
	_, err := fmt.Fprintf(d.Out, "%s %s as %s. Invitation %s expires %s.\n", did, output.CellText(invitee(record)), output.CellText(fieldText(record, "role")), output.CellText(fieldText(record, "invitation_id")), formatTimestamp(fieldText(record, "expires_at")))
	return err
}

func newInvitationCreate(d Dependencies) *cobra.Command {
	var org, email, login, githubID, role string
	var yes bool
	var o jsonOptions
	c := &cobra.Command{Use: "create", Short: "Invite a person by email or GitHub username.", Args: invitationArguments()}
	orgFlag(c, &org)
	f := c.Flags()
	f.StringVar(&email, "email", "", "Invite the person at this email address.")
	f.StringVar(&login, "github-username", "", "Invite the GitHub account with this username.")
	f.StringVar(&githubID, "github-user-id", "", "The GitHub account's numeric ID, which names the account if the username has changed.")
	f.StringVar(&role, "role", organizationRoles[0], "The role the person gets on accepting.")
	f.BoolVarP(&yes, "yes", "y", false, "Invite with a role other than user without asking.")
	o.flags(c)
	c.RunE = run(func(cmd *cobra.Command, _ []string) error {
		if done, err := o.prepare(cmd, d, invitationFields); done || err != nil {
			return err
		}
		email, login, githubID = strings.TrimSpace(email), strings.TrimPrefix(strings.TrimSpace(login), "@"), strings.TrimSpace(githubID)
		body := map[string]any{"role": role}
		switch {
		case (email == "") == (login == ""):
			return &ExitError{2, "Error: Pass one of --email or --github-username to name the person."}
		case githubID != "" && login == "":
			return &ExitError{2, "Error: --github-user-id goes with --github-username."}
		case githubID != "" && !githubUserIDPattern().MatchString(githubID):
			return &ExitError{2, "Error: Invalid value for '--github-user-id': " + pythonQuote(output.CellText(githubID)) + " is not a GitHub account ID, which is a number."}
		case email != "" && !wholeAddress(email):
			return &ExitError{2, "Error: Invalid value for '--email': " + pythonQuote(output.CellText(email)) + " is not an email address."}
		case email != "":
			body["email"] = email
		default:
			body["github_username"] = login
			if githubID != "" {
				body["github_user_id"] = githubID
			}
		}
		if err := validateChoice("role", role, organizationRoles); err != nil {
			return err
		}
		cfg, api, id, err := peopleContext(cmd.Context(), d, org, "invitations are")
		if err != nil {
			return err
		}
		who := email
		if who == "" {
			who = "@" + login
		}
		if githubID != "" {
			// The ID decides which account is invited when Avrea knows it
			// from the organization's repositories, whatever the username.
			who += " (GitHub account " + githubID + ")"
		}
		// Every role above user lets a new member do more than run jobs.
		var asked, question string
		switch role {
		case "user":
		case "billing_admin":
			asked, question = "inviting a billing administrator", "as a billing administrator? A new member can manage the organization's billing, invoices and payment methods."
		case "admin":
			asked, question = "inviting an administrator", "as an administrator? A new member gets full control of the organization."
		default:
			return fmt.Errorf("no confirmation is defined for the role %s", role)
		}
		if question != "" {
			if err = confirmChange(cmd, d, yes, asked+" needs confirmation", "", "Invite "+output.CellText(who)+" "+question); err != nil {
				return err
			}
		}
		check := checkBeforeRetry(invitationListCommand(id))
		record, err := api.DataRecord(cmd.Context(), http.MethodPost, invitationsRoute(id), body)
		if err != nil {
			var he *client.HTTPError
			if errors.As(err, &he) && he.Status == 503 && he.Detail == githubLookupBusy {
				// Refused before any invitation was written.
				return insertTokenHint(apiError(cfg, he, "invite people to the organization"), "Nothing changed. "+tokenRetryAfter(he))
			}
			return peopleFailure(cfg, err, groupRefusal{action: "invite people to the organization", unknown: check})
		}
		switch {
		case !invitationIDPattern().MatchString(fieldText(record, "invitation_id")):
			return unknownAnswer("The API answered without an invitation", check)
		case record["organization_id"] != id || !strings.EqualFold(fieldText(record, "status"), "PENDING") || record["role"] != role,
			email != "" && !strings.EqualFold(fieldText(record, "invited_email"), email),
			login != "" && fieldText(record, "invited_github_username") == "",
			login != "" && githubID == "" && !strings.EqualFold(fieldText(record, "invited_github_username"), login):
			// An invitation by numeric account ID can return a renamed login.
			return unknownAnswer("The API answered with another invitation than the one requested", check)
		}
		if cmd.Flags().Changed("json") {
			return o.record(cmd, d, record, invitationFields)
		}
		return renderInvitation(d, "Invited", record)
	})
	return c
}

// newInvitationChange builds revoke and resend, which act on one pending
// invitation by ID and answer with its record.
func newInvitationChange(d Dependencies, action string) *cobra.Command {
	var org string
	var yes bool
	var o jsonOptions
	short := "Send a pending invitation again with a fresh expiry."
	if action == "revoke" {
		short = "Revoke a pending invitation."
	}
	c := &cobra.Command{Use: action + " INVITATION", Short: short, Args: invitationArguments("INVITATION")}
	orgFlag(c, &org)
	if action == "revoke" {
		c.Flags().BoolVarP(&yes, "yes", "y", false, "Revoke without asking.")
	}
	o.flags(c)
	c.RunE = run(func(cmd *cobra.Command, args []string) error {
		if done, err := o.prepare(cmd, d, invitationFields); done || err != nil {
			return err
		}
		invitation, err := invitationID(args[0])
		if err != nil {
			return err
		}
		cfg, api, id, err := peopleContext(cmd.Context(), d, org, "invitations are")
		if err != nil {
			return err
		}
		method, path := http.MethodPost, invitationsRoute(id, invitation, "resend")
		refusal := groupRefusal{
			action:   "send the invitation again",
			notFound: "The invitation may not exist, may no longer be pending, or came from an email domain rather than an invitation.",
			unknown:  checkBeforeRetry(invitationListCommand(id)),
		}
		if action == "revoke" {
			method, path = http.MethodDelete, invitationsRoute(id, invitation)
			refusal.action, refusal.notFound = "revoke the invitation", "The invitation may not exist, or is no longer pending."
			// With --yes nothing is asked, so nothing is read first: the API
			// refuses an unknown or answered invitation without a change.
			if !yes {
				row, err := pendingInvitation(cmd.Context(), cfg, api, id, invitation)
				if err != nil {
					return err
				}
				if err = confirmChange(cmd, d, yes, "revoking an invitation needs confirmation", "", "Revoke the invitation of "+output.CellText(invitee(row))+" as "+output.CellText(fieldText(row, "role"))+" ("+invitation+")? The person can no longer accept it."); err != nil {
					return err
				}
			}
		}
		record, err := api.DataRecord(cmd.Context(), method, path, nil)
		if err != nil {
			return peopleFailure(cfg, err, refusal)
		}
		wanted := "PENDING"
		if action == "revoke" {
			wanted = "REVOKED"
		}
		if record["organization_id"] != id || fieldText(record, "invitation_id") != invitation || !strings.EqualFold(fieldText(record, "status"), wanted) {
			return unknownAnswer("The API answered for another invitation or status than the one requested", refusal.unknown)
		}
		if cmd.Flags().Changed("json") {
			return o.record(cmd, d, record, invitationFields)
		}
		if action == "revoke" {
			_, err = fmt.Fprintf(d.Out, "Revoked invitation %s for %s.\n", invitation, output.CellText(invitee(record)))
			return err
		}
		return renderInvitation(d, "Reinvited", record)
	})
	return c
}

func newInvitationCollaborators(d Dependencies) *cobra.Command {
	var org, search, order string
	var limit int
	var o jsonOptions
	c := &cobra.Command{Use: "collaborators", Short: "List GitHub collaborators who are not members yet.", Args: invitationArguments()}
	orgFlag(c, &org)
	f := c.Flags()
	f.StringVar(&search, "search", "", "Show only usernames that contain this text.")
	f.StringVar(&order, "order", collaboratorOrders[0], "Sort order.")
	f.IntVarP(&limit, "limit", "L", 50, "Maximum collaborators.")
	o.flags(c)
	c.RunE = run(func(cmd *cobra.Command, _ []string) error {
		if done, err := o.prepare(cmd, d, collaboratorFields); done || err != nil {
			return err
		}
		if limit < 1 {
			return &ExitError{2, "Error: --limit must be at least 1."}
		}
		if n := utf8.RuneCountInString(search); cmd.Flags().Changed("search") && (n < 1 || n > 64) {
			return &ExitError{2, "Error: Invalid value for '--search': expected 1 to 64 characters."}
		}
		if err := validateChoice("order", order, collaboratorOrders); err != nil {
			return err
		}
		cfg, api, id, err := peopleContext(cmd.Context(), d, org, "invitations are")
		if err != nil {
			return err
		}
		var completeness map[string]any
		rows, more, err := walkPages("collaborator", limit, func(cursor string, wanted int) (client.Page, error) {
			query := url.Values{"order": {order}, "limit": {strconv.Itoa(min(wanted, collaboratorPageLimit))}}
			if search != "" {
				query.Set("search", search)
			}
			if cursor != "" {
				query.Set("cursor", cursor)
			}
			page, err := api.DataList(cmd.Context(), "/orgs/"+url.PathEscape(id)+"/github-collaborators", query)
			if err != nil {
				return page, peopleFailure(cfg, err, groupRefusal{action: "list the organization's GitHub collaborators"})
			}
			if completeness == nil {
				completeness, _ = page.Fields["completeness"].(map[string]any)
			}
			return page, nil
		})
		if err != nil {
			return err
		}
		if cmd.Flags().Changed("json") {
			err = o.list(cmd, d, rows, collaboratorFields)
		} else if !d.IsTerminal() {
			headers := []string{"login", "github_user_id", "highest_permission", "repository_count", "pending_invitation_id"}
			err = output.Table(d.Out, headers, fieldCells(rows, headers), true)
		} else if len(rows) == 0 {
			_, err = fmt.Fprintln(d.Out, "No collaborators found.")
		} else {
			var cells [][]string
			for _, row := range rows {
				cells = append(cells, []string{fieldText(row, "login"), fieldText(row, "github_user_id"), fieldText(row, "highest_permission"), fieldText(row, "repository_count"), fieldText(row, "pending_invitation_id")})
			}
			err = output.Grid(d.Out, []string{"Username", "GitHub ID", "Permission", "Repositories", "Pending invitation"}, cells)
		}
		// What limits the list goes to stderr, so the listing stays data.
		var notes []string
		if more {
			notes = append(notes, fmt.Sprintf("Showing the first %d collaborators. Raise --limit to see more.", len(rows)))
		}
		if completeness["viewer_github_linked"] == false {
			notes = append(notes, "No GitHub account is linked to your Avrea account, so no collaborator is visible to you.")
		}
		if count, err := strconv.Atoi(fieldText(completeness, "unsynced_repository_count")); err == nil && count > 0 {
			notes = append(notes, strconv.Itoa(count)+" repositories have not been read from GitHub yet, so the list may still grow.")
		}
		if err == nil && len(notes) > 0 {
			_, err = fmt.Fprintln(d.Err, "\n"+strings.Join(notes, "\n"))
		}
		return err
	})
	return c
}

// accountContext loads the credentials of a command that acts for the
// signed-in account itself and needs no organization, so a first invitation
// can be answered.
func accountContext(d Dependencies) (config.Config, *client.Client, error) {
	cfg, _, api, err := d.load()
	if err != nil {
		return cfg, api, err
	}
	if err = authenticated(cfg); err != nil {
		return cfg, api, err
	}
	return cfg, api, warnAccountCredential(d, cfg, "your invitations are")
}

const receivedInvitationsCommand = "`avr org invitation received`"

// receivedInvitations reads the caller's pending invitations. tokens maps
// each invitation ID to the secret that answers it, which is taken out of
// the rows so no output can carry it.
func receivedInvitations(ctx context.Context, cfg config.Config, api *client.Client) (rows []map[string]any, tokens map[string]string, err error) {
	rows, _, err = walkPages("invitation", 0, func(cursor string, _ int) (client.Page, error) {
		query := url.Values{}
		if cursor != "" {
			query.Set("cursor", cursor)
		}
		page, err := api.DataList(ctx, "/users/me/invitations", query)
		if err != nil {
			return page, peopleFailure(cfg, err, groupRefusal{action: "list your invitations"})
		}
		return page, nil
	})
	if err != nil {
		return nil, nil, err
	}
	tokens = map[string]string{}
	for _, row := range rows {
		tokens[fieldText(row, "invitation_id")] = fieldText(row, "token")
		delete(row, "token")
	}
	return rows, tokens, nil
}

func invitationOrganization(row map[string]any) string {
	return fieldText(row, "organization_name") + " (" + fieldText(row, "organization_slug") + ")"
}

func newInvitationReceived(d Dependencies) *cobra.Command {
	var o jsonOptions
	c := &cobra.Command{Use: "received", Short: "List the invitations you can accept.", Args: invitationArguments()}
	o.flags(c)
	c.RunE = run(func(cmd *cobra.Command, _ []string) error {
		if done, err := o.prepare(cmd, d, receivedInvitationFields); done || err != nil {
			return err
		}
		cfg, api, err := accountContext(d)
		if err != nil {
			return err
		}
		rows, _, err := receivedInvitations(cmd.Context(), cfg, api)
		if err != nil {
			return err
		}
		if cmd.Flags().Changed("json") {
			return o.list(cmd, d, rows, receivedInvitationFields)
		}
		if !d.IsTerminal() {
			headers := []string{"invitation_id", "organization_id", "organization_name", "organization_slug", "role", "expires_at"}
			return output.Table(d.Out, headers, fieldCells(rows, headers), true)
		}
		if len(rows) == 0 {
			_, err = fmt.Fprintln(d.Out, "No invitations found.")
			return err
		}
		var cells [][]string
		for _, row := range rows {
			cells = append(cells, []string{fieldText(row, "invitation_id"), invitationOrganization(row), fieldText(row, "role"), formatTimestamp(fieldText(row, "expires_at"))})
		}
		return output.Grid(d.Out, []string{"Invitation ID", "Organization", "Role", "Expires"}, cells)
	})
	return c
}

// receivedInvitation finds the one pending invitation value names: by its
// ID, or by the ID or slug of the organization it invites to. A name does
// not serve: whoever creates an organization chooses it, so one can match
// the wrong organization.
func receivedInvitation(rows []map[string]any, value string) (map[string]any, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil, &ExitError{2, "Error: Invalid value for 'INVITATION': expected an invitation ID or the organization's slug."}
	}
	// A value shaped like an invitation or organization ID names only what
	// that ID names, even when an organization has taken it as its slug. In
	// another letter case it is no ID, and a slug matches in any case, so it
	// is refused rather than matched against slugs.
	byInvitation, byOrganization := invitationIDPattern().MatchString(value), organizationIDPattern().MatchString(value)
	if miscasedID(value, invitationIDPattern, organizationIDPattern) {
		return nil, &ExitError{2, "Error: Invalid value for 'INVITATION': IDs are lowercase. Pass the ID as " + receivedInvitationsCommand + " shows it."}
	}
	var matches []map[string]any
	for _, row := range rows {
		if fieldText(row, "invitation_id") == value || (!byInvitation && fieldText(row, "organization_id") == value) ||
			(!byInvitation && !byOrganization && strings.EqualFold(fieldText(row, "organization_slug"), value)) {
			matches = append(matches, row)
		}
	}
	switch len(matches) {
	case 0:
		return nil, &ExitError{1, "Error: No pending invitation for you matches the value given. It may have expired, been revoked or been answered already.\n  Hint: Run " + receivedInvitationsCommand + " to see your invitations."}
	case 1:
		return matches[0], nil
	}
	var message strings.Builder
	fmt.Fprintf(&message, "Error: Invalid value for 'INVITATION': the value given names %d invitations:", len(matches))
	for _, row := range matches {
		fmt.Fprintf(&message, "\n    %s  %s", output.CellText(fieldText(row, "invitation_id")), output.CellText(invitationOrganization(row)))
	}
	message.WriteString("\n  Hint: Pass the invitation ID.")
	return nil, &ExitError{1, message.String()}
}

// newInvitationAnswer builds accept and decline, which answer one of the
// caller's own invitations with the secret the listing gives for it.
func newInvitationAnswer(d Dependencies, action string) *cobra.Command {
	var yes bool
	var o jsonOptions
	short, fields := "Accept an invitation and join its organization.", invitationAcceptFields
	if action == "decline" {
		short, fields = "Decline an invitation.", invitationDeclineFields
	}
	c := &cobra.Command{Use: action + " INVITATION", Short: short, Args: invitationArguments("INVITATION")}
	if action == "decline" {
		c.Flags().BoolVarP(&yes, "yes", "y", false, "Decline without asking.")
	}
	o.flags(c)
	c.RunE = run(func(cmd *cobra.Command, args []string) error {
		if done, err := o.prepare(cmd, d, fields); done || err != nil {
			return err
		}
		cfg, api, err := accountContext(d)
		if err != nil {
			return err
		}
		rows, tokens, err := receivedInvitations(cmd.Context(), cfg, api)
		if err != nil {
			return err
		}
		invitation, err := receivedInvitation(rows, args[0])
		if err != nil {
			return err
		}
		id, organization := fieldText(invitation, "invitation_id"), output.CellText(invitationOrganization(invitation))
		if !invitationIDPattern().MatchString(id) || tokens[id] == "" || fieldText(invitation, "organization_id") == "" || fieldText(invitation, "role") == "" {
			return fmt.Errorf("unexpected API response: the invitation to %s cannot be answered", organization)
		}
		refusal := groupRefusal{
			action:   "accept the invitation",
			notFound: "The invitation may have expired, been revoked or been answered already.",
			unknown:  "Check your membership with `avr org list` and your pending invitations with " + receivedInvitationsCommand + " before retrying.",
		}
		if action == "decline" {
			refusal.action = "decline the invitation"
			refusal.unknown = checkBeforeRetry(receivedInvitationsCommand) + " An answered invitation is no longer listed."
			if err = confirmChange(cmd, d, yes, "declining an invitation needs confirmation", "", "Decline the invitation to "+organization+"? Only a new invitation replaces it."); err != nil {
				return err
			}
		}
		record, err := api.DataRecord(cmd.Context(), http.MethodPost, "/users/me/invitations/"+url.PathEscape(id)+"/"+action, map[string]any{"token": tokens[id]})
		if err != nil {
			var he *client.HTTPError
			failure := peopleFailure(cfg, err, refusal)
			if action == "accept" && errors.As(err, &he) && he.Status == 404 && (he.Detail == "Membership not found" || he.Detail == "Organization not found") {
				// The server looks up the resulting membership after accepting.
				failure = unknownAnswer("The API could not read the organization or membership after acceptance", refusal.unknown)
			} else if action == "accept" && errors.As(err, &he) && he.Status == 409 && he.RetryAfter == "" {
				// The API withdraws an invitation it refuses this way, so
				// this is not a refusal that changed nothing. A 409 that
				// names a retry time is a busy refusal and keeps the
				// invitation.
				failure = insertTokenHint(apiError(cfg, he, refusal.action), "The invitation no longer stands; ask an administrator of the organization for a new one.")
			}
			return withoutSecret(failure, tokens[id])
		}
		if answered, ok := record["invitation_id"]; fieldText(record, "organization_id") != fieldText(invitation, "organization_id") || (ok && answered != id) {
			return unknownAnswer("The API answered for another invitation than the one requested", refusal.unknown)
		}
		if action == "decline" {
			if record["invitation_id"] == nil || !strings.EqualFold(fieldText(record, "status"), "DECLINED") {
				return unknownAnswer("The API did not confirm the declined invitation", refusal.unknown)
			}
		} else {
			if record["invitation_role"] != invitation["role"] || fieldText(record, "role") == "" || fieldText(record, "name") == "" || fieldText(record, "slug") == "" {
				return unknownAnswer("The API did not confirm the accepted invitation and resulting membership", refusal.unknown)
			}
			// The accept endpoint identifies the organization, but omits the invitation ID.
			record["invitation_id"] = id
		}
		if cmd.Flags().Changed("json") {
			return o.record(cmd, d, record, fields)
		}
		if action == "decline" {
			_, err = fmt.Fprintln(d.Out, "Declined the invitation to "+organization+".")
			return err
		}
		role, invited := fieldText(record, "role"), fieldText(record, "invitation_role")
		message := "Joined " + output.CellText(fieldText(record, "name")+" ("+fieldText(record, "slug")+")") + " as " + output.CellText(role) + "."
		// The role can differ for an existing member and when another pending
		// invitation was accepted with this one; the answer does not say which.
		if role != invited {
			message += " The invitation named the role " + output.CellText(invited) + "."
		}
		_, err = fmt.Fprintln(d.Out, message+"\nRun `avr config set org "+output.CellText(shellQuotePython(fieldText(record, "slug")))+"` to make it your default organization.")
		return err
	})
	return c
}

// withoutSecret keeps secret out of a failure's text, should the API's
// reason ever repeat it.
func withoutSecret(failure error, secret string) error {
	if secret == "" || !strings.Contains(failure.Error(), secret) {
		return failure
	}
	text := strings.ReplaceAll(failure.Error(), secret, "[hidden]")
	var exit *ExitError
	if errors.As(failure, &exit) {
		return &ExitError{exit.Code, text}
	}
	return errors.New(text)
}
