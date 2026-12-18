package commands

import (
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/avrea-com/cli/client"
	"github.com/avrea-com/cli/config"
	"github.com/avrea-com/cli/output"
	"github.com/spf13/cobra"
)

var statusFields = []string{"email", "name", "created_at", "user_id", "host", "default_org", "token", "credential_type"}

// apiKeyStatusFields adds when this machine signed in for the key: only a
// sign-in stores an API key here, so the other kinds have no such time.
var apiKeyStatusFields = append(slices.Clone(statusFields), "signed_in_at")

// personalAccessTokenScope and serviceTokenScope say what each token reaches.
const personalAccessTokenScope = "A personal access token can read the repositories you grant and administer VMs you grant or allow it to create."
const serviceTokenScope = "A service token can access resources covered by its grants and the VMs it created in its organization."

// The credential-kind hints apiError appends to a 403 or 404. insertTokenHint
// finds them by these prefixes.
const (
	personalAccessTokenHint = "\n  Hint: " + personalAccessTokenScope
	serviceTokenHint        = "\n  Hint: " + serviceTokenScope
)

// serviceStatusFields extends statusFields with a service token's identity;
// the other credential kinds keep their field set.
var serviceStatusFields = append(slices.Clone(statusFields), "organization_id", "api_key_id", "group_id", "expires_at", "previous_valid_until", "expiring_soon", "grants", "presented_secret", "secret_valid_until", "vm_cap", "vm_count")

func newStatus(d Dependencies) *cobra.Command {
	var show bool
	var fields, expression string
	cmd := &cobra.Command{Use: "status", Short: "Display the authenticated user and connection state.", Args: cobra.NoArgs}
	cmd.Flags().BoolVar(&show, "show-token", false, "Display the auth token in plain text.")
	cmd.Flags().StringVar(&fields, "json", "", "Output comma-separated fields, * for all, or ? to list fields.")
	cmd.Flags().StringVarP(&expression, "jq", "q", "", "Filter JSON with an embedded jq expression.")
	cmd.RunE = run(func(cmd *cobra.Command, _ []string) error {
		cfg, store, err := d.configuration()
		if err != nil {
			return err
		}
		kind := config.Kind(cfg.Token)
		signedIn := signedInAt(store.Read(), cfg)
		var available []string
		switch kind {
		case config.APIKey:
			available = apiKeyStatusFields
		case config.PersonalAccessToken:
			available = statusFields
		case config.ServiceToken:
			available = serviceStatusFields
		default:
			return fmt.Errorf("unsupported credential: %s", kind)
		}
		hasJSON := cmd.Flags().Changed("json")
		if expression != "" && !hasJSON {
			return &ExitError{2, "Error: --jq requires --json"}
		}
		var selected []string
		if hasJSON {
			if fields == "?" {
				return output.Discovery(d.Out, available)
			}
			if _, err := output.Fields(fields, available); err != nil {
				return err
			}
		}
		if err := authenticated(cfg); err != nil {
			return err
		}
		if hasJSON {
			// Checked before the identity request, which a service token pays
			// for out of its request allowance.
			schema := make([]string, 0, len(available))
			for _, f := range available {
				if f != "token" || show {
					schema = append(schema, f)
				}
			}
			if selected, err = output.Fields(fields, schema); err != nil {
				return err
			}
			if expression != "" {
				if _, err = output.CompileJQ(expression); err != nil {
					return err
				}
			}
		}
		result := map[string]any{}
		switch kind {
		case config.APIKey:
			result, err = d.apiClient(cfg).Do(cmd.Context(), http.MethodGet, "/users/me", nil)
			if err != nil {
				return apiError(cfg, err, "fetch user info")
			}
		case config.PersonalAccessToken:
		case config.ServiceToken:
			// Unlike a personal access token, a service token can read its own identity,
			// so this verifies it against the API.
			result, err = serviceIdentity(cmd.Context(), cfg, d.apiClient(cfg))
			if err != nil {
				return apiError(cfg, err, "verify the service token")
			}
		default:
			return fmt.Errorf("unsupported credential: %s", kind)
		}
		if hasJSON {
			result["user_id"] = result["id"]
			result["host"] = cfg.Host
			result["default_org"] = nil
			if cfg.Org != "" {
				result["default_org"] = cfg.Org
			}
			result["credential_type"] = kind.ID()
			if kind == config.APIKey {
				result["signed_in_at"] = nil
				if signedIn != "" {
					result["signed_in_at"] = signedIn
				}
			}
			delete(result, "token")
			if show {
				result["token"] = cfg.Token
			}
			return output.JSON(cmd.Context(), d.Out, result, selected, expression, d.IsTerminal())
		}
		var b strings.Builder
		width := 12
		if config.IsOrgBound(cfg.Token) {
			width = 13
		}
		row := func(key string, value any) { fmt.Fprintf(&b, "%-*s %s\n", width, key, output.Text(fmt.Sprint(value))) }
		switch kind {
		case config.PersonalAccessToken:
			row("Credential", kind.String())
			row("Host", cfg.Host)
			org := cfg.Org
			if org == "" {
				org = "(not set: pass --org org-... or set AVR_ORG)"
			} else if !strings.HasPrefix(org, "org-") {
				org += " (a slug: a personal access token needs the ID, org-...)"
			}
			row("Organization", org)
			row("Token", maskToken(cfg.Token, show))
			b.WriteString("\n" + d.paint("  "+personalAccessTokenScope, "2") + "\n" + d.paint("  It is not checked here: an expired or revoked one fails on first use.", "2") + "\n")
		case config.ServiceToken:
			expires, present := result["expires_at"]
			switch {
			case !present:
				expires = "-"
			case expires == nil:
				expires = "never"
			default:
				expires = formatTimestamp(fieldText(result, "expires_at"))
			}
			row("Credential", kind.String())
			row("Name", fallback(result["name"], "-"))
			row("Token ID", fallback(result["api_key_id"], "-"))
			row("Organization", fallback(result["organization_id"], "-"))
			row("Group", fallback(result["group_id"], "-"))
			row("Expires", expires)
			presented, stops := fieldText(result, "presented_secret"), formatTimestamp(fieldText(result, "secret_valid_until"))
			switch presented {
			case "current":
				row("Secret", "current")
			case "previous":
				row("Secret", "previous, works until "+stops)
			}
			row("Grants", tokenGrantsSummary(result))
			row("Host", cfg.Host)
			row("Token", maskToken(cfg.Token, show))
			b.WriteString("\n")
			if result["expiring_soon"] == true {
				b.WriteString(d.paint("  ! This service token expires soon: an organization admin can rotate it with \x60avr service-token rotate\x60; then update AVR_TOKEN.", "33") + "\n")
			}
			switch until := fieldText(result, "previous_valid_until"); {
			case presented == "previous":
				b.WriteString(d.paint("  ! AVR_TOKEN holds the secret a rotation replaced. It stops working at "+stops+": switch to the new secret.", "33") + "\n")
			case presented == "" && timestampAfter(until, d.Now()):
				// An API that does not say which secret was presented. The field
				// stays set after the overlap ends; by then the replaced secret
				// is already refused and the advice no longer applies.
				b.WriteString(d.paint("  ! This token was rotated: the replaced secret stops working at "+formatTimestamp(until)+". If AVR_TOKEN still holds it, switch to the new secret.", "33") + "\n")
			}
			b.WriteString(d.paint("  "+serviceTokenScope, "2") + "\n")
		case config.APIKey:
			row("User ID", fallback(result["id"], "-"))
			row("Email", fallback(result["email"], "-"))
			name, exists := result["name"]
			if !exists {
				name = "N/A"
			} else if name == nil {
				name = "None"
			}
			row("Name", name)
			row("Host", cfg.Host)
			row("Default org", fallback(cfg.Org, "(not set)"))
			row("Created", fallback(result["created_at"], "-"))
			if signedIn != "" {
				row("Signed in", relativeAge(signedIn, d.Now())+" ("+signedIn+")")
			}
			row("Token", maskToken(cfg.Token, show))
			b.WriteString("\n" + d.paint("  Switch host:        avr auth switch <host>", "2") + "\n" + d.paint("  Switch default org: avr config set org <slug>", "2") + "\n")
		}
		_, err = fmt.Fprint(d.Out, b.String())
		return err
	})
	return cmd
}

func fallback(value any, other string) any {
	if value == nil || value == "" {
		return other
	}
	return value
}
func maskToken(token string, show bool) string {
	if token == "" {
		return "(none)"
	}
	if show {
		return token
	}
	prefix := ""
	if len([]rune(token)) > 8 {
		prefix = string([]rune(token)[:4])
	}
	return prefix + strings.Repeat("*", 32)
}

func NewLogout(deps Dependencies) *cobra.Command {
	d := deps.defaults()
	return &cobra.Command{Use: "logout", Short: "Revoke the current API key and remove stored credentials.", Args: cobra.NoArgs,
		RunE: run(func(cmd *cobra.Command, _ []string) error {
			cfg, store, api, err := d.load()
			if err != nil {
				return err
			}
			if config.IsService(cfg.Token) {
				return &ExitError{1, "Error: Logout does not revoke a service token and leaves stored credentials unchanged.\n  Hint: unset AVR_TOKEN to stop using the token. An organization admin can revoke it with `avr service-token revoke <token-id>`."}
			}
			if err := store.ValidateMutation(); err != nil {
				return err
			}
			if cfg.Token != "" {
				_, err = api.Do(cmd.Context(), http.MethodDelete, "/users/me/api-keys/current", nil)
				if err != nil {
					if cmd.Context().Err() != nil {
						return cmd.Context().Err()
					}
					var he *client.HTTPError
					if errors.As(err, &he) {
						_, _ = fmt.Fprintln(d.Err, "Warning: Could not revoke API key on server.")
					} else {
						_, _ = fmt.Fprintln(d.Err, "Warning: Could not reach server to revoke API key.")
					}
				}
			}
			cleared, err := store.Clear(cfg.Host)
			if err != nil {
				return err
			}
			message := "No stored credentials found."
			if cleared {
				message = d.paint("✓", "32") + " Logged out."
			}
			_, err = fmt.Fprintln(d.Out, message)
			return err
		})}
}

func newSwitch(d Dependencies) *cobra.Command {
	return &cobra.Command{Use: "switch [host]", Short: "Switch the default host used when AVR_HOST isn't set.", Args: cobra.MaximumNArgs(1),
		RunE: run(func(_ *cobra.Command, args []string) error {
			_, store, err := d.configuration()
			if err != nil {
				return err
			}
			h := store.Read()
			if len(h.Order) == 0 {
				return &ExitError{1, "No stored credentials. Run `avr auth device-login` or `avr auth login` first."}
			}
			if len(args) == 0 {
				if d.IsTerminal() {
					_, _ = fmt.Fprintln(d.Err, "Stored hosts:")
				}
				for _, host := range h.Order {
					if _, err = fmt.Fprintln(d.Out, output.Text(host)); err != nil {
						return err
					}
					if host == h.DefaultHost && d.IsTerminal() {
						_, _ = fmt.Fprintln(d.Err, d.errorPaint("  (default: "+output.Text(host)+")", "32"))
					}
				}
				_, err = fmt.Fprintf(d.Err, "\nPass one of these to switch, e.g. `avr auth switch %s`.\n", output.Text(h.Order[0]))
				return err
			}
			target := strings.TrimRight(args[0], "/")
			if _, ok := h.Entries[target]; !ok {
				var b strings.Builder
				fmt.Fprintf(&b, "Error: no stored credentials for host '%s'.\nAvailable hosts:", output.Text(target))
				for _, host := range h.Order {
					fmt.Fprintf(&b, "\n  %s", output.Text(host))
				}
				return &ExitError{1, b.String()}
			}
			if err := store.Switch(target); err != nil {
				return err
			}
			_, err = fmt.Fprintf(d.Out, "%s Default host set to %s\n", d.paint("✓", "32"), d.paint(output.Text(target), "1"))
			return err
		})}
}

// reauthenticationRequired reports the API's X-Reauthentication-Required
// refusal: the credential is too old for a change that outlives the session.
func reauthenticationRequired(he *client.HTTPError) bool {
	return he.Status == 403 && he.Reauthentication != ""
}

// notOrgMemberDetail is how the API refuses a caller who is not a member of
// the organization a request names.
const notOrgMemberDetail = "Not a member of this organization"

func apiError(cfg config.Config, err error, action string) error {
	return describeAPIError(cfg, err, action, true)
}

// describeAPIError is apiError for a caller that may have to print nothing
// from the response body, such as `avr api --silent`: with showDetail false
// the API's detail still chooses the hint but is left out of the message.
func describeAPIError(cfg config.Config, err error, action string, showDetail bool) error {
	var he *client.HTTPError
	if !errors.As(err, &he) {
		return err
	}
	detail := ""
	if showDetail && he.Detail != "" {
		detail = ": " + output.CellText(he.Detail)
	}
	if reauthenticationRequired(he) {
		message := "Error: Avrea needs a recent sign-in to " + action + " (HTTP 403)" + detail +
			"\n  Hint: Sign in again with \x60avr auth device-login\x60 or \x60avr auth login\x60, then retry. If AVR_TOKEN is set, unset it first: it takes precedence over the new sign-in."
		if cfg.Host != config.DefaultHost {
			message += "\n  API: " + cfg.Host + he.Path
		}
		return &ExitError{4, message}
	}
	kind := config.Kind(cfg.Token)
	bound := config.IsOrgBound(cfg.Token)
	if he.Status == 401 && bound {
		subject := "The " + kind.String() + " was rejected"
		if cfg.Host != config.DefaultHost {
			subject = cfg.Host + " rejected the " + kind.String()
		}
		reason := detail
		if reason == "" {
			reason = "."
		}
		check := "the API's reason above"
		if detail == "" {
			check = "why the API rejected it"
		}
		hint := "ask a member of the organization to check " + check + ". If a replacement is needed, create one with `avr token create` and set it as AVR_TOKEN."
		if kind == config.ServiceToken {
			hint = "an organization admin can check the token with `avr service-token view <token-id>`. A revoked or expired token cannot be rotated: create a new one with `avr service-token create`. A live token was rotated: use its new secret, or rotate it again with `avr service-token rotate <token-id>`. Then set the secret as AVR_TOKEN."
		}
		return &ExitError{4, "Error: " + subject + " (HTTP 401)" + reason + "\n  Hint: " + hint}
	}
	if he.Status == 401 {
		origin := ""
		if cfg.Host != config.DefaultHost {
			origin = fmt.Sprintf("Error: %s rejected your credentials (HTTP 401).\n", cfg.Host)
		}
		return &ExitError{4, origin + authHint}
	}
	var message string
	switch he.Status {
	case 403:
		message = "You don't have access to " + action + " (HTTP 403)" + detail
		// Another organization helps only when the refusal is about
		// membership; a role or capability refusal names its own reason.
		if !bound && (he.Detail == "" || he.Detail == notOrgMemberDetail) {
			message += "\n  Hint: run `avr org list` to see available orgs, or pass --org."
		}
	case 404:
		message = "Not found while trying to " + action + " (HTTP 404)" + detail
	case 409:
		message = "Conflict while trying to " + action + " (HTTP 409)" + detail
	case 422:
		message = "Failed to " + action + " (HTTP 422)" + detail
	case 429:
		message = "Avrea is rate-limiting requests (HTTP 429)" + detail
		if n, e := strconv.Atoi(he.RetryAfter); e == nil && n >= 0 {
			message += fmt.Sprintf("\n  Retry in %ds.", n)
		} else {
			message += "\n  Try again in a few seconds."
		}
	default:
		if he.Status >= 500 && he.Status < 600 {
			message = fmt.Sprintf("Avrea is having trouble (HTTP %d). Try again shortly — `avr health` shows status.", he.Status)
			if detail != "" {
				message += "\n  Detail" + detail
			}
		} else {
			message = fmt.Sprintf("Failed to %s (HTTP %d)%s", action, he.Status, detail)
		}
	}
	if he.Status == 403 || he.Status == 404 {
		switch kind {
		case config.PersonalAccessToken:
			message += personalAccessTokenHint + " Check that this is one of the operations open to tokens."
		case config.ServiceToken:
			message += serviceTokenHint + " Check that this is one of the operations open to service tokens."
		case config.APIKey:
		}
	}
	if cfg.Host != config.DefaultHost {
		message += "\n  API: " + cfg.Host + he.Path
	}
	return errors.New(message)
}

// requirePerson refuses an organization-bound token before a command that acts
// as a signed-in person sends any request.
func requirePerson(cfg config.Config, subject, action string) error {
	if !config.IsOrgBound(cfg.Token) {
		return nil
	}
	kind := config.Kind(cfg.Token).String()
	return &ExitError{4, "Error: " + subject + " needs a signed-in account; " + kind + "s cannot " + action + ".\n  Hint: unset AVR_TOKEN if it contains the " + kind + ", then run avr auth device-login or avr auth login."}
}
