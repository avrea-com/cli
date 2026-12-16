// Command prose and semantic parameter descriptions. Maintain these with the command implementation.
package commands

import (
	"strings"

	"github.com/avrea-com/cli/docgen"
)

// orgMemberNaming explains MEMBER for a command that changes one member and
// whose help does not offer @me: a role change, a removal or a suspension.
const orgMemberNaming = "MEMBER is a user ID (usr-...) or an email address the member verified.\n" +
	"Display names are not accepted: members choose them, so one can match\n" +
	"the wrong person.\n"

// orgCapabilityMeaning names the capabilities a member can be granted.
const orgCapabilityMeaning = "A capability lets a member do one kind of organization administration\n" +
	"without the administrator role: manage_billing (Manage billing),\n" +
	"manage_ci_installations (Manage installations), manage_sso (Manage SSO)\n" +
	"or manage_audit_exports (Manage audit exports).\n"

// samlMappingMeaning says what a SAML group mapping does to a group.
const samlMappingMeaning = "A mapping lets your identity provider decide who belongs to a group: a\n" +
	"member whose sign-in names the mapped IdP group joins the group at that\n" +
	"sign-in, and keeps the membership for 14 days after the last sign-in that\n" +
	"named it. Nobody joins before signing in again. Members of a group SAML\n" +
	"owns are not added or removed in Avrea, and the group cannot be deleted\n" +
	"while a mapping fills it.\n"

// samlLimitOption describes --limit of a SAML group listing of noun.
func samlLimitOption(noun string) docgen.Parameter {
	return docgen.Parameter{Param: docgen.Param{Name: "limit", Kind: "option", Opts: []string{"-L", "--limit"}, Type: "integer range", Nargs: 1, Help: descriptionText("Max " + noun + " to return."), ShowDefault: true, Default: 100}, Suffix: "  [default: 100; x>=1]", CompletionKind: "IntRange"}
}

// orgRoleOption describes --role; fallback is its default, if it has one.
func orgRoleOption(help, fallback string) docgen.Parameter {
	p := docgen.Parameter{Param: docgen.Param{Name: "role", Kind: "option", Opts: []string{"--role"}, Type: "choice", Nargs: 1, Help: descriptionText(help), Choices: organizationRoles}, CompletionKind: "Choice"}
	if fallback != "" {
		p.ShowDefault, p.Default, p.Suffix = true, fallback, "  [default: "+fallback+"]"
	}
	return p
}

func orgDescription(path string) docgen.Description {
	switch path {
	case "avr org create":
		return docgen.Description{
			Help: "Create a new organization.\n" +
				"\n" +
				"\b\n" +
				"JSON FIELDS\n" +
				"    name, organization_id, role, slug\n",
			Short: "Create a new organization.",
			Usage: []string{"[OPTIONS]", "NAME"},
			Parameters: []docgen.Parameter{
				{Param: docgen.Param{Name: "name", Kind: "argument", Opts: []string{"name"}, Type: "text", Required: true, Nargs: 1}, CompletionKind: "String"},
				{Param: docgen.Param{Name: "json_fields", Kind: "option", Opts: []string{"--json"}, Type: "text", Nargs: 1, Help: descriptionText("Output JSON. Pass comma-separated field names, \"*\" for all fields, or \"?\" to list available fields.")}, CompletionKind: "String"},
				{Param: docgen.Param{Name: "jq_expr", Kind: "option", Opts: []string{"-q", "--jq"}, Type: "text", Nargs: 1, Help: descriptionText("Filter --json output through a jq expression.")}, CompletionKind: "String"},
			},
		}
	case "avr org email-domain claim":
		return docgen.Description{
			Help: "Claim a company domain using DNS ownership verification (admin only).\n" +
				"\n" +
				"The domain does not need to match your GitHub or Avrea account email.\n" +
				"Publish the returned TXT record, then run ``email-domain verify``.\n" +
				"\n" +
				"\b\n" +
				"Examples:\n" +
				"    avr org email-domain claim example.com\n" +
				"    avr org email-domain claim corp.example.com --org acme\n" +
				"\n" +
				"\b\n" +
				"JSON FIELDS\n" +
				"    created_at, dns_record_name, dns_record_value, domain,\n" +
				"    organization_email_domain_id, verified, verified_at\n",
			Short:          "Claim a company domain using DNS ownership verification (admin only).",
			CompletionHelp: "Claim a company domain using DNS ownership...",
			Usage:          []string{"[OPTIONS]", "DOMAIN"},
			Parameters: []docgen.Parameter{
				{Param: docgen.Param{Name: "org_id", Kind: "option", Opts: []string{"--org"}, Type: "text", Nargs: 1, Help: descriptionText("Organization ID or slug. Uses default org if not specified (see: avr config set org).")}, CompletionKind: "String"},
				{Param: docgen.Param{Name: "domain", Kind: "argument", Opts: []string{"domain"}, Type: "text", Required: true, Nargs: 1}, CompletionKind: "String"},
				{Param: docgen.Param{Name: "json_fields", Kind: "option", Opts: []string{"--json"}, Type: "text", Nargs: 1, Help: descriptionText("Output JSON. Pass comma-separated field names, \"*\" for all fields, or \"?\" to list available fields.")}, CompletionKind: "String"},
				{Param: docgen.Param{Name: "jq_expr", Kind: "option", Opts: []string{"-q", "--jq"}, Type: "text", Nargs: 1, Help: descriptionText("Filter --json output through a jq expression.")}, CompletionKind: "String"},
			},
		}
	case "avr org email-domain list":
		return docgen.Description{
			Help: "List claimed organization email domains (admin only).\n" +
				"\n" +
				"\b\n" +
				"JSON FIELDS\n" +
				"    created_at, dns_record_name, dns_record_value, domain,\n" +
				"    organization_email_domain_id, verified, verified_at\n",
			Short:          "List claimed organization email domains (admin only).",
			CompletionHelp: "List claimed organization email domains...",
			Parameters: []docgen.Parameter{
				{Param: docgen.Param{Name: "org_id", Kind: "option", Opts: []string{"--org"}, Type: "text", Nargs: 1, Help: descriptionText("Organization ID or slug. Uses default org if not specified (see: avr config set org).")}, CompletionKind: "String"},
				{Param: docgen.Param{Name: "json_fields", Kind: "option", Opts: []string{"--json"}, Type: "text", Nargs: 1, Help: descriptionText("Output JSON. Pass comma-separated field names, \"*\" for all fields, or \"?\" to list available fields.")}, CompletionKind: "String"},
				{Param: docgen.Param{Name: "jq_expr", Kind: "option", Opts: []string{"-q", "--jq"}, Type: "text", Nargs: 1, Help: descriptionText("Filter --json output through a jq expression.")}, CompletionKind: "String"},
			},
		}
	case "avr org email-domain set":
		return docgen.Description{
			Help: "Set email domains for automatic org membership (admin only).\n" +
				"\n" +
				"Replaces all existing domains — a typo wipes the org's auto-membership\n" +
				"policy. Confirms before applying; pass --yes to skip the prompt (required\n" +
				"when stdout isn't a TTY, e.g. in CI).\n" +
				"\n" +
				"\b\n" +
				"Examples:\n" +
				"    avr org email-domain set example.com\n" +
				"    avr org email-domain set example.com corp.example.com --yes\n",
			Short:          "Set email domains for automatic org membership (admin only).",
			CompletionHelp: "Set email domains for automatic org...",
			Usage:          []string{"[OPTIONS]", "DOMAINS..."},
			Parameters: []docgen.Parameter{
				{Param: docgen.Param{Name: "org_id", Kind: "option", Opts: []string{"--org"}, Type: "text", Nargs: 1, Help: descriptionText("Organization ID or slug. Uses default org if not specified (see: avr config set org).")}, CompletionKind: "String"},
				{Param: docgen.Param{Name: "confirmed", Kind: "option", Opts: []string{"--yes", "-y"}, Type: "boolean", Nargs: 1, IsFlag: true, Help: descriptionText("Skip confirmation prompt.")}, CompletionKind: "Bool"},
				{Param: docgen.Param{Name: "domains", Kind: "argument", Opts: []string{"domains"}, Type: "text", Required: true, Nargs: -1}, CompletionKind: "String"},
			},
		}
	case "avr org email-domain verify":
		return docgen.Description{
			Help: "Check a claimed domain's DNS TXT record (admin only).\n" +
				"\n" +
				"Each invocation performs a fresh DNS lookup. If DNS has not propagated,\n" +
				"wait and run the command again.\n" +
				"\n" +
				"\b\n" +
				"Examples:\n" +
				"    avr org email-domain verify example.com\n" +
				"    avr org email-domain verify corp.example.com --org acme\n" +
				"\n" +
				"\b\n" +
				"JSON FIELDS\n" +
				"    created_at, dns_record_name, dns_record_value, domain,\n" +
				"    organization_email_domain_id, verified, verified_at\n",
			Short:          "Check a claimed domain's DNS TXT record (admin only).",
			CompletionHelp: "Check a claimed domain's DNS TXT record...",
			Usage:          []string{"[OPTIONS]", "DOMAIN"},
			Parameters: []docgen.Parameter{
				{Param: docgen.Param{Name: "org_id", Kind: "option", Opts: []string{"--org"}, Type: "text", Nargs: 1, Help: descriptionText("Organization ID or slug. Uses default org if not specified (see: avr config set org).")}, CompletionKind: "String"},
				{Param: docgen.Param{Name: "domain", Kind: "argument", Opts: []string{"domain"}, Type: "text", Required: true, Nargs: 1}, CompletionKind: "String"},
				{Param: docgen.Param{Name: "json_fields", Kind: "option", Opts: []string{"--json"}, Type: "text", Nargs: 1, Help: descriptionText("Output JSON. Pass comma-separated field names, \"*\" for all fields, or \"?\" to list available fields.")}, CompletionKind: "String"},
				{Param: docgen.Param{Name: "jq_expr", Kind: "option", Opts: []string{"-q", "--jq"}, Type: "text", Nargs: 1, Help: descriptionText("Filter --json output through a jq expression.")}, CompletionKind: "String"},
			},
		}
	case "avr org email-domain":
		return docgen.Description{
			Help:     "Claim and verify organization email domains.",
			Short:    "Claim and verify organization email domains.",
			Usage:    []string{"[OPTIONS]", "COMMAND [ARGS]..."},
			Sections: true,
			Commands: []docgen.HelpCommand{
				{Name: "claim", Description: "Claim a company domain using DNS ownership verification (admin only).", AutoShort: true},
				{Name: "list", Description: "List claimed organization email domains (admin only).", AutoShort: true},
				{Name: "set", Description: "Set email domains for automatic org membership (admin only).", AutoShort: true},
				{Name: "verify", Description: "Check a claimed domain's DNS TXT record (admin only).", AutoShort: true},
			},
		}
	case "avr org install add":
		return docgen.Description{
			Help: "Add a GitHub or GitLab installation.\n" +
				"\n" +
				"GitHub is the default and retains the browser-based GitHub App flow.\n" +
				"\n" +
				"For GitLab, create an expiring gitlab.com group access token with Reporter\n" +
				"role, api, and read_repository. The token is read from a hidden prompt\n" +
				"or stdin and is never accepted as a command-line value.\n" +
				"\n" +
				"\b\n" +
				"Examples:\n" +
				"    avr org install add\n" +
				"    avr org install add --platform gitlab --group-full-path acme/platform --project-selection all\n" +
				"    printf '%s\\n' \"$GITLAB_TOKEN\" | avr org install add --platform gitlab \\\n" +
				"        --group-full-path acme/platform --project-selection selected \\\n" +
				"        --project-id 123 --access-token-stdin\n" +
				"\n" +
				"With --json, GitHub emits the installations detected within --wait-seconds\n" +
				"as a list and keeps progress messages on stderr; GitLab emits the\n" +
				"registered installation, and the field list or jq filter must keep\n" +
				"webhook_setup, which carries the one-time webhook signing token.\n" +
				"\n" +
				"\b\n" +
				"JSON FIELDS (GitHub)\n" +
				"    created_at, installation_id, organization_name, organization_slug,\n" +
				"    platform, platform_installation_id, platform_settings_url, state,\n" +
				"    target_id, target_name, target_type, configured_runner_count, degraded_runner_count\n" +
				"\n" +
				"\b\n" +
				"JSON FIELDS (GitLab)\n" +
				"    access_token_expires_on, access_token_invalid_at,\n" +
				"    access_token_last_validated_at, created_at, credential_kind,\n" +
				"    gitlab_namespace_full_path, gitlab_namespace_id, gitlab_project_ids,\n" +
				"    installation_id, organization_id, project_selection_mode, configured_runner_count,\n" +
				"    degraded_runner_count, selected_project_count, state, target_type,\n" +
				"    updated_at, webhook_earlier_signing_token_count,\n" +
				"    webhook_last_invalid_signature_at, webhook_last_secret_token_at,\n" +
				"    webhook_last_signature_at, webhook_setup, webhook_signing_token_count,\n" +
				"    webhook_signing_token_issued_at\n",
			Short: "Add a GitHub or GitLab installation.",
			Parameters: []docgen.Parameter{
				{Param: docgen.Param{Name: "org_id", Kind: "option", Opts: []string{"--org"}, Type: "text", Nargs: 1, Help: descriptionText("Organization ID or slug. Uses default org if not specified (see: avr config set org).")}, CompletionKind: "String"},
				{Param: docgen.Param{Name: "platform", Kind: "option", Opts: []string{"--platform"}, Type: "choice", Nargs: 1, Help: descriptionText("Source platform to install."), ShowDefault: true, Default: "github", Choices: []string{"github", "gitlab"}}, Suffix: "  [default: github]", CompletionKind: "Choice"},
				{Param: docgen.Param{Name: "group_full_path", Kind: "option", Opts: []string{"--group-full-path"}, Type: "text", Nargs: 1, Help: descriptionText("GitLab group full path, such as acme/platform.")}, CompletionKind: "String"},
				{Param: docgen.Param{Name: "project_selection", Kind: "option", Opts: []string{"--project-selection"}, Type: "choice", Nargs: 1, Help: descriptionText("GitLab project selection mode."), Choices: []string{"all", "selected"}}, CompletionKind: "Choice"},
				{Param: docgen.Param{Name: "project_ids", Kind: "option", Opts: []string{"--project-id"}, Type: "integer range", Multiple: true, Nargs: 1, Help: descriptionText("GitLab numeric project ID to select (repeatable, up to 1,000).")}, Suffix: "  [x>=1]", CompletionKind: "IntRange"},
				{Param: docgen.Param{Name: "access_token_stdin", Kind: "option", Opts: []string{"--access-token-stdin"}, Type: "boolean", Nargs: 1, IsFlag: true, Help: descriptionText("Read the GitLab group access token from stdin instead of prompting.")}, CompletionKind: "Bool"},
				{Param: docgen.Param{Name: "no_browser", Kind: "option", Opts: []string{"--no-browser"}, Type: "boolean", Nargs: 1, IsFlag: true, Help: descriptionText("Do not open browser automatically.")}, CompletionKind: "Bool"},
				{Param: docgen.Param{Name: "wait_seconds", Kind: "option", Opts: []string{"--wait-seconds"}, Type: "integer", Nargs: 1, Help: descriptionText("Seconds to wait for detection."), ShowDefault: true, Default: 120}, Suffix: "  [default: 120]", CompletionKind: "Int"},
				{Param: docgen.Param{Name: "json_fields", Kind: "option", Opts: []string{"--json"}, Type: "text", Nargs: 1, Help: descriptionText("Output JSON. Pass comma-separated field names, \"*\" for all fields, or \"?\" to list available fields.")}, CompletionKind: "String"},
				{Param: docgen.Param{Name: "jq_expr", Kind: "option", Opts: []string{"-q", "--jq"}, Type: "text", Nargs: 1, Help: descriptionText("Filter --json output through a jq expression.")}, CompletionKind: "String"},
			},
		}
	case "avr org install list":
		return docgen.Description{
			Help: "List accessible installations across all your organizations.\n" +
				"\n" +
				"\b\n" +
				"JSON FIELDS\n" +
				"    created_at, installation_id, organization_name, organization_slug,\n" +
				"    platform, platform_installation_id, platform_settings_url, state,\n" +
				"    target_id, target_name, target_type, configured_runner_count, degraded_runner_count\n",
			Short:          "List accessible installations across all your organizations.",
			CompletionHelp: "List accessible installations across all...",
			Parameters: []docgen.Parameter{
				{Param: docgen.Param{Name: "json_fields", Kind: "option", Opts: []string{"--json"}, Type: "text", Nargs: 1, Help: descriptionText("Output JSON. Pass comma-separated field names, \"*\" for all fields, or \"?\" to list available fields.")}, CompletionKind: "String"},
				{Param: docgen.Param{Name: "jq_expr", Kind: "option", Opts: []string{"-q", "--jq"}, Type: "text", Nargs: 1, Help: descriptionText("Filter --json output through a jq expression.")}, CompletionKind: "String"},
			},
		}
	case "avr org install remove":
		return docgen.Description{
			Help: "Remove an installation using its provider-specific lifecycle.\n" +
				"\n" +
				"GitHub installations are suspended. GitLab installations are permanently\n" +
				"disconnected, including their Avrea history; use `avr org install rotate`\n" +
				"for a credential problem instead. Pass --yes to skip confirmation.\n" +
				"\n" +
				"\b\n" +
				"JSON FIELDS\n" +
				"    action, installation_id, organization_id, platform\n",
			Short:          "Remove an installation using its provider-specific lifecycle.",
			CompletionHelp: "Remove an installation using its...",
			Parameters: []docgen.Parameter{
				{Param: docgen.Param{Name: "org_id", Kind: "option", Opts: []string{"--org"}, Type: "text", Nargs: 1, Help: descriptionText("Organization ID or slug. Uses default org if not specified (see: avr config set org).")}, CompletionKind: "String"},
				{Param: docgen.Param{Name: "installation_id", Kind: "option", Opts: []string{"--installation-id"}, Type: "text", Required: true, Nargs: 1, Help: descriptionText("Installation ID to remove (ins-xxx format)")}, Suffix: "  [required]", CompletionKind: "String"},
				{Param: docgen.Param{Name: "confirmed", Kind: "option", Opts: []string{"--yes", "-y"}, Type: "boolean", Nargs: 1, IsFlag: true, Help: descriptionText("Skip confirmation prompt.")}, CompletionKind: "Bool"},
				{Param: docgen.Param{Name: "json_fields", Kind: "option", Opts: []string{"--json"}, Type: "text", Nargs: 1, Help: descriptionText("Output JSON. Pass comma-separated field names, \"*\" for all fields, or \"?\" to list available fields.")}, CompletionKind: "String"},
				{Param: docgen.Param{Name: "jq_expr", Kind: "option", Opts: []string{"-q", "--jq"}, Type: "text", Nargs: 1, Help: descriptionText("Filter --json output through a jq expression.")}, CompletionKind: "String"},
			},
		}
	case "avr org install rotate":
		return docgen.Description{
			Help: "Rotate a GitLab installation's access token.\n" +
				"\n" +
				"Create an expiring gitlab.com group access token with Reporter role,\n" +
				"api, and read_repository. The new token is read from a hidden prompt\n" +
				"or stdin and is never accepted as a command-line value.\n" +
				"\n" +
				"The webhook and its signing tokens are not changed. To issue a new\n" +
				"signing token, run 'avr org install rotate-signing-token'.\n" +
				"\n" +
				"\b\n" +
				"JSON FIELDS\n" +
				"    access_token_expires_on, access_token_invalid_at,\n" +
				"    access_token_last_validated_at, created_at, credential_kind,\n" +
				"    gitlab_namespace_full_path, gitlab_namespace_id, gitlab_project_ids,\n" +
				"    installation_id, organization_id, project_selection_mode, configured_runner_count,\n" +
				"    degraded_runner_count, selected_project_count, state, target_type,\n" +
				"    updated_at, webhook_earlier_signing_token_count,\n" +
				"    webhook_last_invalid_signature_at, webhook_last_secret_token_at,\n" +
				"    webhook_last_signature_at, webhook_signing_token_count,\n" +
				"    webhook_signing_token_issued_at\n",
			Short:          "Rotate a GitLab installation's access token.",
			CompletionHelp: "Rotate a GitLab installation's access...",
			Parameters: []docgen.Parameter{
				{Param: docgen.Param{Name: "org_id", Kind: "option", Opts: []string{"--org"}, Type: "text", Nargs: 1, Help: descriptionText("Organization ID or slug. Uses default org if not specified (see: avr config set org).")}, CompletionKind: "String"},
				{Param: docgen.Param{Name: "installation_id", Kind: "option", Opts: []string{"--installation-id"}, Type: "text", Required: true, Nargs: 1, Help: descriptionText("GitLab installation ID (ins-xxx format).")}, Suffix: "  [required]", CompletionKind: "String"},
				{Param: docgen.Param{Name: "access_token_stdin", Kind: "option", Opts: []string{"--access-token-stdin"}, Type: "boolean", Nargs: 1, IsFlag: true, Help: descriptionText("Read the GitLab group access token from stdin instead of prompting.")}, CompletionKind: "Bool"},
				{Param: docgen.Param{Name: "json_fields", Kind: "option", Opts: []string{"--json"}, Type: "text", Nargs: 1, Help: descriptionText("Output JSON. Pass comma-separated field names, \"*\" for all fields, or \"?\" to list available fields.")}, CompletionKind: "String"},
				{Param: docgen.Param{Name: "jq_expr", Kind: "option", Opts: []string{"-q", "--jq"}, Type: "text", Nargs: 1, Help: descriptionText("Filter --json output through a jq expression.")}, CompletionKind: "String"},
			},
		}
	case "avr org install rotate-signing-token":
		return docgen.Description{
			Help: "Issue a new webhook signing token for a GitLab installation.\n" +
				"\n" +
				"Use it when the signing token is no longer at hand, or to replace one.\n" +
				"The output carries the token and the steps to enter it in GitLab's\n" +
				"webhook form. The access token and the runners are not changed.\n" +
				"\n" +
				"Earlier signing tokens keep working until a delivery arrives signed\n" +
				"with a later one, so save the new token in GitLab and send a test\n" +
				"delivery. An installation accepts a limited number of signing tokens\n" +
				"at once. At the limit, pass --reset: every earlier signing token stops\n" +
				"working at once and signed deliveries are refused until GitLab has the\n" +
				"new one.\n" +
				"\n" +
				"With --json, the field list or jq filter must keep webhook_setup, which\n" +
				"carries the one-time webhook signing token.\n" +
				"\n" +
				"\b\n" +
				"JSON FIELDS\n" +
				"    access_token_expires_on, access_token_invalid_at,\n" +
				"    access_token_last_validated_at, created_at, credential_kind,\n" +
				"    gitlab_namespace_full_path, gitlab_namespace_id, gitlab_project_ids,\n" +
				"    installation_id, organization_id, project_selection_mode, configured_runner_count,\n" +
				"    degraded_runner_count, selected_project_count, state, target_type,\n" +
				"    updated_at, webhook_earlier_signing_token_count,\n" +
				"    webhook_last_invalid_signature_at, webhook_last_secret_token_at,\n" +
				"    webhook_last_signature_at, webhook_setup, webhook_signing_token_count,\n" +
				"    webhook_signing_token_issued_at\n",
			Short:          "Issue a new webhook signing token for a GitLab installation.",
			CompletionHelp: "Issue a new webhook signing token for a...",
			Parameters: []docgen.Parameter{
				{Param: docgen.Param{Name: "org_id", Kind: "option", Opts: []string{"--org"}, Type: "text", Nargs: 1, Help: descriptionText("Organization ID or slug. Uses default org if not specified (see: avr config set org).")}, CompletionKind: "String"},
				{Param: docgen.Param{Name: "installation_id", Kind: "option", Opts: []string{"--installation-id"}, Type: "text", Required: true, Nargs: 1, Help: descriptionText("GitLab installation ID (ins-xxx format).")}, Suffix: "  [required]", CompletionKind: "String"},
				{Param: docgen.Param{Name: "reset", Kind: "option", Opts: []string{"--reset"}, Type: "boolean", Nargs: 1, IsFlag: true, Help: descriptionText("End every earlier signing token at once. Allowed only at the limit.")}, CompletionKind: "Bool"},
				{Param: docgen.Param{Name: "json_fields", Kind: "option", Opts: []string{"--json"}, Type: "text", Nargs: 1, Help: descriptionText("Output JSON. Pass comma-separated field names, \"*\" for all fields, or \"?\" to list available fields.")}, CompletionKind: "String"},
				{Param: docgen.Param{Name: "jq_expr", Kind: "option", Opts: []string{"-q", "--jq"}, Type: "text", Nargs: 1, Help: descriptionText("Filter --json output through a jq expression.")}, CompletionKind: "String"},
			},
		}
	case "avr org install runner create":
		return docgen.Description{
			Help: "Create group runners in GitLab and configure their machine types in Avrea.\n" +
				"\n" +
				"Supply your own GitLab personal access token with create_runner scope and Owner\n" +
				"role. It is sent only to gitlab.com and is never persisted. Already\n" +
				"configured machine types must be replaced with 'runner set'.\n" +
				"\n" +
				"\b\n" +
				"JSON FIELDS\n" +
				"    data, setup\n",
			Short:          "Create group runners in GitLab and configure their machine types in Avrea.",
			CompletionHelp: "Create group runners in GitLab and...",
			Parameters: []docgen.Parameter{
				{Param: docgen.Param{Name: "org_id", Kind: "option", Opts: []string{"--org"}, Type: "text", Nargs: 1, Help: descriptionText("Organization ID or slug. Uses default org if not specified (see: avr config set org).")}, CompletionKind: "String"},
				{Param: docgen.Param{Name: "installation_id", Kind: "option", Opts: []string{"--installation-id"}, Type: "text", Required: true, Nargs: 1, Help: descriptionText("GitLab installation ID (ins-xxx format).")}, Suffix: "  [required]", CompletionKind: "String"},
				{Param: docgen.Param{Name: "machine_types", Kind: "option", Opts: []string{"--machine-type"}, Type: "text", Required: true, Multiple: true, Nargs: 1, Help: descriptionText("Machine type to create; repeat for multiple machine types.")}, Suffix: "  [required]", CompletionKind: "String"},
				{Param: docgen.Param{Name: "protected", Kind: "option", Opts: []string{"--protected"}, Type: "boolean", Nargs: 1, IsFlag: true, Help: descriptionText("Restrict the runners to protected branches and tags.")}, CompletionKind: "Bool"},
				{Param: docgen.Param{Name: "personal_access_token_stdin", Kind: "option", Opts: []string{"--personal-access-token-stdin"}, Type: "boolean", Nargs: 1, IsFlag: true, Help: descriptionText("Read your GitLab personal access token from standard input instead of a hidden prompt.")}, CompletionKind: "Bool"},
				{Param: docgen.Param{Name: "json_fields", Kind: "option", Opts: []string{"--json"}, Type: "text", Nargs: 1, Help: descriptionText("Output JSON. Pass comma-separated field names, \"*\" for all fields, or \"?\" to list available fields.")}, CompletionKind: "String"},
				{Param: docgen.Param{Name: "jq_expr", Kind: "option", Opts: []string{"-q", "--jq"}, Type: "text", Nargs: 1, Help: descriptionText("Filter --json output through a jq expression.")}, CompletionKind: "String"},
			},
		}
	case "avr org install runner delete":
		return docgen.Description{
			Help: "Remove MACHINE_TYPE's runner configuration from Avrea.\n" +
				"\n" +
				"The runner object in GitLab remains for the group Owner to remove.\n" +
				"\n" +
				"\b\n" +
				"JSON FIELDS\n" +
				"    deleted, installation_id, machine_type\n",
			Short:          "Remove MACHINE_TYPE's runner configuration from Avrea.",
			CompletionHelp: "Remove MACHINE_TYPE's runner configuration...",
			Usage:          []string{"[OPTIONS]", "MACHINE_TYPE"},
			Parameters: []docgen.Parameter{
				{Param: docgen.Param{Name: "machine_type", Kind: "argument", Opts: []string{"machine_type"}, Type: "text", Required: true, Nargs: 1}, CompletionKind: "String"},
				{Param: docgen.Param{Name: "org_id", Kind: "option", Opts: []string{"--org"}, Type: "text", Nargs: 1, Help: descriptionText("Organization ID or slug. Uses default org if not specified (see: avr config set org).")}, CompletionKind: "String"},
				{Param: docgen.Param{Name: "installation_id", Kind: "option", Opts: []string{"--installation-id"}, Type: "text", Required: true, Nargs: 1, Help: descriptionText("GitLab installation ID (ins-xxx format).")}, Suffix: "  [required]", CompletionKind: "String"},
				{Param: docgen.Param{Name: "confirmed", Kind: "option", Opts: []string{"--yes", "-y"}, Type: "boolean", Nargs: 1, IsFlag: true, Help: descriptionText("Skip the confirmation prompt.")}, CompletionKind: "Bool"},
				{Param: docgen.Param{Name: "json_fields", Kind: "option", Opts: []string{"--json"}, Type: "text", Nargs: 1, Help: descriptionText("Output JSON. Pass comma-separated field names, \"*\" for all fields, or \"?\" to list available fields.")}, CompletionKind: "String"},
				{Param: docgen.Param{Name: "jq_expr", Kind: "option", Opts: []string{"-q", "--jq"}, Type: "text", Nargs: 1, Help: descriptionText("Filter --json output through a jq expression.")}, CompletionKind: "String"},
			},
		}
	case "avr org install runner list":
		return docgen.Description{
			Help: "List all machine types, runner status, and exact GitLab setup instructions.\n" +
				"\n" +
				"\b\n" +
				"JSON FIELDS\n" +
				"    data, setup\n",
			Short:          "List all machine types, runner status, and exact GitLab setup instructions.",
			CompletionHelp: "List all machine types, runner status, and...",
			Parameters: []docgen.Parameter{
				{Param: docgen.Param{Name: "org_id", Kind: "option", Opts: []string{"--org"}, Type: "text", Nargs: 1, Help: descriptionText("Organization ID or slug. Uses default org if not specified (see: avr config set org).")}, CompletionKind: "String"},
				{Param: docgen.Param{Name: "installation_id", Kind: "option", Opts: []string{"--installation-id"}, Type: "text", Required: true, Nargs: 1, Help: descriptionText("GitLab installation ID (ins-xxx format).")}, Suffix: "  [required]", CompletionKind: "String"},
				{Param: docgen.Param{Name: "json_fields", Kind: "option", Opts: []string{"--json"}, Type: "text", Nargs: 1, Help: descriptionText("Output JSON. Pass comma-separated field names, \"*\" for all fields, or \"?\" to list available fields.")}, CompletionKind: "String"},
				{Param: docgen.Param{Name: "jq_expr", Kind: "option", Opts: []string{"-q", "--jq"}, Type: "text", Nargs: 1, Help: descriptionText("Filter --json output through a jq expression.")}, CompletionKind: "String"},
			},
		}
	case "avr org install runner set":
		return docgen.Description{
			Help: "Verify and configure MACHINE_TYPE, replacing its previous runner if present.\n" +
				"\n" +
				"Read the token from a hidden prompt or --runner-token-stdin.\n" +
				"\n" +
				"\b\n" +
				"JSON FIELDS\n" +
				"    architecture, configured, cpu_count, description, disk_gb,\n" +
				"    invalid_at, machine_type, memory_mb, paused, run_untagged,\n" +
				"    runner_id, status, tag, token_expires_at, verified_at\n",
			Short:          "Verify and configure MACHINE_TYPE, replacing its previous runner if present.",
			CompletionHelp: "Verify and configure MACHINE_TYPE,...",
			Usage:          []string{"[OPTIONS]", "MACHINE_TYPE"},
			Parameters: []docgen.Parameter{
				{Param: docgen.Param{Name: "machine_type", Kind: "argument", Opts: []string{"machine_type"}, Type: "text", Required: true, Nargs: 1}, CompletionKind: "String"},
				{Param: docgen.Param{Name: "org_id", Kind: "option", Opts: []string{"--org"}, Type: "text", Nargs: 1, Help: descriptionText("Organization ID or slug. Uses default org if not specified (see: avr config set org).")}, CompletionKind: "String"},
				{Param: docgen.Param{Name: "installation_id", Kind: "option", Opts: []string{"--installation-id"}, Type: "text", Required: true, Nargs: 1, Help: descriptionText("GitLab installation ID (ins-xxx format).")}, Suffix: "  [required]", CompletionKind: "String"},
				{Param: docgen.Param{Name: "runner_token_stdin", Kind: "option", Opts: []string{"--runner-token-stdin"}, Type: "boolean", Nargs: 1, IsFlag: true, Help: descriptionText("Read the runner authentication token from standard input.")}, CompletionKind: "Bool"},
				{Param: docgen.Param{Name: "json_fields", Kind: "option", Opts: []string{"--json"}, Type: "text", Nargs: 1, Help: descriptionText("Output JSON. Pass comma-separated field names, \"*\" for all fields, or \"?\" to list available fields.")}, CompletionKind: "String"},
				{Param: docgen.Param{Name: "jq_expr", Kind: "option", Opts: []string{"-q", "--jq"}, Type: "text", Nargs: 1, Help: descriptionText("Filter --json output through a jq expression.")}, CompletionKind: "String"},
			},
		}
	case "avr org install runner":
		return docgen.Description{
			Help:           "Manage GitLab runners, one per Linux machine type.",
			Short:          "Manage GitLab runners, one per Linux machine type.",
			CompletionHelp: "Manage GitLab runners, one per Linux...",
			Usage:          []string{"[OPTIONS]", "COMMAND [ARGS]..."},
			Sections:       true,
			Commands: []docgen.HelpCommand{
				{Name: "create", Description: "Create group runners in GitLab and configure their machine types in Avrea.", AutoShort: true},
				{Name: "delete", Description: "Remove MACHINE_TYPE's runner configuration from Avrea.", AutoShort: true},
				{Name: "list", Description: "List all machine types, runner status, and exact GitLab setup instructions.", AutoShort: true},
				{Name: "set", Description: "Verify and configure MACHINE_TYPE, replacing its previous runner if present.", AutoShort: true},
			},
		}
	case "avr org install set-selection":
		return docgen.Description{
			Help: "Replace a GitLab installation's project selection.\n" +
				"\n" +
				"Use `--project-selection selected` without `--project-id` to select no\n" +
				"projects. This updates the selection only; the next project sync applies\n" +
				"it.\n" +
				"\n" +
				"\b\n" +
				"JSON FIELDS\n" +
				"    access_token_expires_on, access_token_invalid_at,\n" +
				"    access_token_last_validated_at, created_at, credential_kind,\n" +
				"    gitlab_namespace_full_path, gitlab_namespace_id, gitlab_project_ids,\n" +
				"    installation_id, organization_id, project_selection_mode, configured_runner_count,\n" +
				"    degraded_runner_count, selected_project_count, state, target_type,\n" +
				"    updated_at, webhook_earlier_signing_token_count,\n" +
				"    webhook_last_invalid_signature_at, webhook_last_secret_token_at,\n" +
				"    webhook_last_signature_at, webhook_signing_token_count,\n" +
				"    webhook_signing_token_issued_at\n",
			Short:          "Replace a GitLab installation's project selection.",
			CompletionHelp: "Replace a GitLab installation's project...",
			Parameters: []docgen.Parameter{
				{Param: docgen.Param{Name: "org_id", Kind: "option", Opts: []string{"--org"}, Type: "text", Nargs: 1, Help: descriptionText("Organization ID or slug. Uses default org if not specified (see: avr config set org).")}, CompletionKind: "String"},
				{Param: docgen.Param{Name: "installation_id", Kind: "option", Opts: []string{"--installation-id"}, Type: "text", Required: true, Nargs: 1, Help: descriptionText("GitLab installation ID (ins-xxx format).")}, Suffix: "  [required]", CompletionKind: "String"},
				{Param: docgen.Param{Name: "project_selection", Kind: "option", Opts: []string{"--project-selection"}, Type: "choice", Required: true, Nargs: 1, Help: descriptionText("Project selection mode."), Choices: []string{"all", "selected"}}, Suffix: "  [required]", CompletionKind: "Choice"},
				{Param: docgen.Param{Name: "project_ids", Kind: "option", Opts: []string{"--project-id"}, Type: "integer range", Multiple: true, Nargs: 1, Help: descriptionText("GitLab numeric project ID to select (repeatable, up to 1,000).")}, Suffix: "  [x>=1]", CompletionKind: "IntRange"},
				{Param: docgen.Param{Name: "json_fields", Kind: "option", Opts: []string{"--json"}, Type: "text", Nargs: 1, Help: descriptionText("Output JSON. Pass comma-separated field names, \"*\" for all fields, or \"?\" to list available fields.")}, CompletionKind: "String"},
				{Param: docgen.Param{Name: "jq_expr", Kind: "option", Opts: []string{"-q", "--jq"}, Type: "text", Nargs: 1, Help: descriptionText("Filter --json output through a jq expression.")}, CompletionKind: "String"},
			},
		}
	case "avr org install":
		return docgen.Description{
			Help:     "Manage GitHub and GitLab installations.",
			Short:    "Manage GitHub and GitLab installations.",
			Usage:    []string{"[OPTIONS]", "COMMAND [ARGS]..."},
			Sections: true,
			Commands: []docgen.HelpCommand{
				{Name: "add", Description: "Add a GitHub or GitLab installation.", AutoShort: true},
				{Name: "list", Description: "List accessible installations across all your organizations.", AutoShort: true},
				{Name: "remove", Description: "Remove an installation using its provider-specific lifecycle.", AutoShort: true},
				{Name: "rotate", Description: "Rotate a GitLab installation's access token.", AutoShort: true},
				{Name: "rotate-signing-token", Description: "Issue a new webhook signing token for a GitLab installation.", AutoShort: true},
				{Name: "runner", Description: "Manage GitLab runners, one per Linux machine type.", AutoShort: true},
				{Name: "set-selection", Description: "Replace a GitLab installation's project selection.", AutoShort: true},
			},
		}
	case "avr org list":
		return docgen.Description{
			Help: "List organizations you belong to.\n" +
				"\n" +
				"\b\n" +
				"Examples:\n" +
				"    avr org list\n" +
				"    avr org list --json slug,role\n" +
				"    avr org list --json '*' -q '.[] | select(.role == \"admin\")'\n" +
				"\n" +
				"\b\n" +
				"JSON FIELDS\n" +
				"    name, organization_id, role, slug\n",
			Short: "List organizations you belong to.",
			Parameters: []docgen.Parameter{
				{Param: docgen.Param{Name: "json_fields", Kind: "option", Opts: []string{"--json"}, Type: "text", Nargs: 1, Help: descriptionText("Output JSON. Pass comma-separated field names, \"*\" for all fields, or \"?\" to list available fields.")}, CompletionKind: "String"},
				{Param: docgen.Param{Name: "jq_expr", Kind: "option", Opts: []string{"-q", "--jq"}, Type: "text", Nargs: 1, Help: descriptionText("Filter --json output through a jq expression.")}, CompletionKind: "String"},
			},
		}
	case "avr org members":
		return docgen.Description{
			Help: "List organization members.\n" +
				"\n" +
				"`avr org members access MEMBER` explains what one member can reach,\n" +
				"`avr org members edit MEMBER --role ROLE` changes a member's role,\n" +
				"`avr org members capability add` and `remove` change members'\n" +
				"organization capabilities and `avr org members remove MEMBER` removes a\n" +
				"member.\n" +
				"\n" +
				"\b\n" +
				"Examples:\n" +
				"    avr org members\n" +
				"    avr org members --org org-abc123\n" +
				"    avr org members --json name,role\n" +
				"\n" +
				jsonFieldsHelp(memberFields),
			Short: "List organization members.",
			Usage: []string{"[OPTIONS]", "[COMMAND [ARGS]...]"},
			Parameters: []docgen.Parameter{
				{Param: docgen.Param{Name: "org_id", Kind: "option", Opts: []string{"--org"}, Type: "text", Nargs: 1, Help: descriptionText("Organization ID or slug. Uses default org if not specified (see: avr config set org).")}, CompletionKind: "String"},
				{Param: docgen.Param{Name: "json_fields", Kind: "option", Opts: []string{"--json"}, Type: "text", Nargs: 1, Help: descriptionText("Output JSON. Pass comma-separated field names, \"*\" for all fields, or \"?\" to list available fields.")}, CompletionKind: "String"},
				{Param: docgen.Param{Name: "jq_expr", Kind: "option", Opts: []string{"-q", "--jq"}, Type: "text", Nargs: 1, Help: descriptionText("Filter --json output through a jq expression.")}, CompletionKind: "String"},
			},
		}
	case "avr org members access":
		return docgen.Description{
			Help: "Explain a member's effective access and where it comes from.\n" +
				"\n" +
				"MEMBER is a user ID (usr-...), @me, an email address the member\n" +
				"verified, or a display name that only one active member has. The\n" +
				"answer lists the member's groups, what each grant reaches and why, and\n" +
				"their organization capabilities. A partial answer says so.\n" +
				"\n" +
				"\b\n" +
				"Examples:\n" +
				"    avr org members access @me\n" +
				"    avr org members access usr-0123456789abcdef0123456789abcdef --json groups\n" +
				"\n" +
				jsonFieldsHelp(effectiveAccessFields),
			Short:      "Explain a member's effective access and where it comes from.",
			Parameters: append([]docgen.Parameter{serviceTokenOrgParameter()}, serviceTokenJSONParameters()...),
		}
	case "avr org members capability":
		return docgen.Description{
			Help: "Grant and remove members' organization capabilities.\n" +
				"\n" +
				orgCapabilityMeaning +
				"\n" +
				"`avr org members access MEMBER` shows a member's capabilities;\n" +
				"with --json governance, governance.manual_root_capabilities lists\n" +
				"those granted directly.\n",
			Short:    "Grant and remove members' organization capabilities.",
			Usage:    []string{"[OPTIONS]", "COMMAND [ARGS]..."},
			Sections: true,
			Commands: []docgen.HelpCommand{
				{Name: "add", Description: "Grant organization capabilities to members.", AutoShort: true},
				{Name: "remove", Description: "Remove organization capabilities from members.", AutoShort: true},
			},
		}
	case "avr org members capability add", "avr org members capability remove":
		short, approve, each, effect := "Grant organization capabilities to members.", "Grant without asking.",
			"Every member given gets every --capability given",
			"A capability already granted counts as done, so a rerun is safe. A\n"+
				"grant stays until it is removed, whatever the member's role.\n"
		if path == "avr org members capability remove" {
			short, approve, each, effect = "Remove organization capabilities from members.", "Remove without asking.",
				"Every --capability given is removed from every member given",
				"Removal takes only a direct grant. A capability the member does not hold\n"+
					"through a grant counts as done and is reported as not granted directly;\n"+
					"one their role gives stays until the role changes.\n"
		}
		command := path[len("avr "):]
		return docgen.Description{
			Help: short + "\n" +
				"\n" +
				orgCapabilityMeaning +
				"\n" +
				"Name each MEMBER by user ID (usr-...), @me or a verified email address,\n" +
				"as arguments or one per line with --file, where a line starting with #\n" +
				"is a comment unless it is an email address. Display names are not\n" +
				"accepted: members choose them, so one can match the wrong person.\n" +
				"\n" +
				each + ", in one change of up to\n" +
				"250 member and capability pairs, and the result of each pair is\n" +
				"reported. " + effect +
				"\n" +
				"Only an organization administrator changes capabilities, and only the\n" +
				"ones they hold themselves. Lists the members and asks first unless\n" +
				"--yes is passed; reading members from standard input (--file -) needs\n" +
				"--yes. Avrea may ask you to sign in again first. `avr org members\n" +
				"access MEMBER --json governance` lists the capabilities granted to the\n" +
				"member directly in governance.manual_root_capabilities.\n" +
				"\n" +
				"\b\n" +
				"Examples:\n" +
				"    avr " + command + " ada@example.com --capability manage_billing\n" +
				"    avr " + command + " usr-0123456789abcdef0123456789abcdef --capability manage_sso --capability manage_audit_exports --yes\n" +
				"    avr " + command + " --file members.txt --capability manage_ci_installations\n" +
				"\n" +
				jsonFieldsHelp(capabilityResultFields),
			Short: short,
			Parameters: groupParameters(
				groupRequired(docgen.Parameter{Param: docgen.Param{Name: "capability", Kind: "option", Opts: []string{"--capability"}, Type: "choice", Multiple: true, Nargs: 1, Help: descriptionText("A capability; repeat for more."), Choices: organizationCapabilities}, CompletionKind: "Choice"}),
				groupMemberOptions("")[0],
				groupYesOption(approve),
			),
		}
	case "avr org members edit":
		return docgen.Description{
			Help: "Change a member's role in the organization.\n" +
				"\n" +
				orgMemberNaming +
				"\n" +
				"Only an organization administrator can change roles. Roles are user,\n" +
				"billing_admin and admin. Asks first unless --yes is passed; a member\n" +
				"who already has the role is left alone. You cannot change your own\n" +
				"role, and the last administrator keeps theirs. Avrea may ask you to\n" +
				"sign in again first.\n" +
				"\n" +
				"\b\n" +
				"Examples:\n" +
				"    avr org members edit ada@example.com --role admin\n" +
				"    avr org members edit usr-0123456789abcdef0123456789abcdef --role user --yes\n" +
				"\n" +
				jsonFieldsHelp(memberEditFields),
			Short: "Change a member's role in the organization.",
			Parameters: groupParameters(
				groupRequired(orgRoleOption("The member's new role.", "")),
				groupYesOption("Change the role without asking."),
			),
		}
	case "avr org members remove":
		return docgen.Description{
			Help: "Remove a member from the organization.\n" +
				"\n" +
				orgMemberNaming +
				"\n" +
				"Asks first unless --yes is passed. Removal takes the member's group\n" +
				"memberships, capability grants and pending invitations with it and\n" +
				"cancels their queued jobs; running jobs finish, and only a new\n" +
				"invitation brings the member back. Where this full removal is not\n" +
				"available, removal ends only the membership and leaves the member's\n" +
				"pending invitations, any of which brings them back when accepted.\n" +
				"The command reports both outcomes alike. When the member must stay\n" +
				"out, revoke their pending invitations before you remove them:\n" +
				"`avr org invitation list --status pending` shows each one with the\n" +
				"email address or GitHub username it invites, and\n" +
				"`avr org invitation revoke` takes its invitation ID. Only an\n" +
				"organization administrator can remove members, and not themselves\n" +
				"or the last administrator.\n" +
				"\n" +
				"\b\n" +
				"Examples:\n" +
				"    avr org members remove ada@example.com\n" +
				"    avr org members remove usr-0123456789abcdef0123456789abcdef --yes\n" +
				"\n" +
				jsonFieldsHelp(memberRemoveFields),
			Short: "Remove a member from the organization.",
			Parameters: groupParameters(
				groupYesOption("Remove without asking."),
			),
		}
	case "avr org invitation":
		return docgen.Description{
			Help: "Invite people to the organization and answer invitations.\n" +
				"\n" +
				"Administrators use list, create, resend, revoke and collaborators,\n" +
				"which act on the organization. received, accept and decline act on\n" +
				"your own invitations and need no organization, so they also work\n" +
				"before you belong to one.\n",
			Short:    "Invite people to the organization and answer invitations.",
			Usage:    []string{"[OPTIONS]", "COMMAND [ARGS]..."},
			Sections: true,
			Commands: []docgen.HelpCommand{
				{Name: "accept", Description: "Accept an invitation and join its organization.", AutoShort: true},
				{Name: "collaborators", Description: "List GitHub collaborators who are not members yet.", AutoShort: true},
				{Name: "create", Description: "Invite a person by email or GitHub username.", AutoShort: true},
				{Name: "decline", Description: "Decline an invitation.", AutoShort: true},
				{Name: "list", Description: "List the organization's invitations.", AutoShort: true},
				{Name: "received", Description: "List the invitations you can accept.", AutoShort: true},
				{Name: "resend", Description: "Send a pending invitation again with a fresh expiry.", AutoShort: true},
				{Name: "revoke", Description: "Revoke a pending invitation.", AutoShort: true},
			},
		}
	case "avr org invitation list":
		return docgen.Description{
			Help: "List the organization's invitations.\n" +
				"\n" +
				"Lists every invitation, answered ones included; --status narrows it.\n" +
				"A pending invitation past its expiry can still be sent again with\n" +
				"`avr org invitation resend`, unless its source is email_domain or\n" +
				"the person has joined since.\n" +
				"\n" +
				"\b\n" +
				"Examples:\n" +
				"    avr org invitation list --status pending\n" +
				"    avr org invitation list --json invitation_id,invited_email,status\n" +
				"    avr org invitation list --status pending --json invitation_id,source,expires_at\n" +
				"\n" +
				jsonFieldsHelp(invitationFields),
			Short: "List the organization's invitations.",
			Parameters: groupParameters(
				docgen.Parameter{Param: docgen.Param{Name: "status", Kind: "option", Opts: []string{"--status"}, Type: "choice", Nargs: 1, Help: descriptionText("Show only invitations in this status."), Choices: invitationStatuses}, CompletionKind: "Choice"},
			),
		}
	case "avr org invitation create":
		return docgen.Description{
			Help: "Invite a person by email or GitHub username.\n" +
				"\n" +
				"Pass --email or --github-username. The person gets --role, user\n" +
				"unless given, when accepting makes them a member; someone who is a\n" +
				"member already keeps their role. Accepting one invitation accepts the\n" +
				"person's other pending invitations to the organization too, and a new\n" +
				"member gets the most privileged role among them. Inviting with any role\n" +
				"other than user asks first unless --yes is passed. Avrea may ask you to\n" +
				"sign in again first.\n" +
				"\n" +
				"`avr org invitation collaborators` lists GitHub accounts to invite with\n" +
				"their numeric IDs. With --github-user-id the ID names the account: a\n" +
				"collaborator is invited under the username GitHub last reported for\n" +
				"that ID, and for anyone else the invitation is refused if the\n" +
				"username now belongs to another account.\n" +
				"\n" +
				"\b\n" +
				"Examples:\n" +
				"    avr org invitation create --email ada@example.com\n" +
				"    avr org invitation create --github-username octocat --github-user-id 583231\n" +
				"    avr org invitation create --email ada@example.com --role admin --yes\n" +
				"\n" +
				jsonFieldsHelp(invitationFields),
			Short: "Invite a person by email or GitHub username.",
			Parameters: groupParameters(
				groupTextOption("email", "ADDRESS", "Invite the person at this email address."),
				groupTextOption("github-username", "USERNAME", "Invite the GitHub account with this username."),
				groupTextOption("github-user-id", "ID", "The GitHub account's numeric ID, which names the account if the username has changed."),
				orgRoleOption("The role the person gets on accepting.", "user"),
				groupYesOption("Invite with a role other than user without asking."),
			),
		}
	case "avr org invitation revoke", "avr org invitation resend":
		short, body, extra := "Send a pending invitation again with a fresh expiry.", "The invitation keeps its ID, invitee and role and gets a new expiry.\n"+
			"An expired invitation can be sent again; one that came from an email\n"+
			"domain cannot. Avrea may ask you to sign in again first.\n", []docgen.Parameter(nil)
		if path == "avr org invitation revoke" {
			short, body, extra = "Revoke a pending invitation.", "Asks first, naming whom the invitation is for and its role, unless\n"+
				"--yes is passed; an invitation that is not pending is refused before\n"+
				"the question. The person can no longer accept the invitation; a new\n"+
				"one can be created at any time.\n", []docgen.Parameter{groupYesOption("Revoke without asking.")}
		}
		verb := strings.TrimPrefix(path, "avr org invitation ")
		return docgen.Description{
			Help: short + "\n" +
				"\n" +
				"INVITATION is an invitation ID (oin-...), which `avr org invitation\n" +
				"list` shows.\n" +
				"\n" +
				body +
				"\n" +
				"\b\n" +
				"Examples:\n" +
				"    avr org invitation " + verb + " oin-0123456789abcdef0123456789abcdef\n" +
				"\n" +
				jsonFieldsHelp(invitationFields),
			Short:      short,
			Parameters: groupParameters(extra...),
		}
	case "avr org invitation collaborators":
		return docgen.Description{
			Help: "List GitHub collaborators who are not members yet.\n" +
				"\n" +
				"Lists people with access to the organization's GitHub repositories\n" +
				"whom you can see there through your own linked GitHub account, with\n" +
				"the ID of a pending invitation if they have one. Without a linked\n" +
				"GitHub account the list is empty, and it can grow while Avrea is\n" +
				"still reading repositories; both are noted on standard error.\n" +
				"\n" +
				"\b\n" +
				"Examples:\n" +
				"    avr org invitation collaborators --search octo\n" +
				"    avr org invitation collaborators --order repository_count.desc --json login\n" +
				"\n" +
				jsonFieldsHelp(collaboratorFields),
			Short: "List GitHub collaborators who are not members yet.",
			Parameters: groupParameters(
				groupTextOption("search", "TEXT", "Show only usernames that contain this text."),
				docgen.Parameter{Param: docgen.Param{Name: "order", Kind: "option", Opts: []string{"--order"}, Type: "choice", Nargs: 1, Help: descriptionText("Sort order."), ShowDefault: true, Default: collaboratorOrders[0], Choices: collaboratorOrders}, Suffix: "  [default: " + collaboratorOrders[0] + "]", CompletionKind: "Choice"},
				docgen.Parameter{Param: docgen.Param{Name: "limit", Kind: "option", Opts: []string{"-L", "--limit"}, Type: "integer range", Nargs: 1, Help: descriptionText("Max collaborators to return."), ShowDefault: true, Default: 50}, Suffix: "  [default: 50; x>=1]", CompletionKind: "IntRange"},
			),
		}
	case "avr org invitation received":
		return docgen.Description{
			Help: "List the invitations you can accept.\n" +
				"\n" +
				"Lists the pending invitations sent to an email address you verified\n" +
				"or to your linked GitHub account. Needs no organization.\n" +
				"\n" +
				"\b\n" +
				"Examples:\n" +
				"    avr org invitation received\n" +
				"    avr org invitation received --json invitation_id,organization_slug\n" +
				"\n" +
				jsonFieldsHelp(receivedInvitationFields),
			Short:      "List the invitations you can accept.",
			Parameters: serviceTokenJSONParameters(),
		}
	case "avr org invitation accept", "avr org invitation decline":
		short, body, fields, extra := "Accept an invitation and join its organization.", "Accepting makes you a member and accepts your other pending\n"+
			"invitations to the organization with it, such as one to your email\n"+
			"address and one to your GitHub account. You join with the most\n"+
			"privileged role among them, which can be higher than the role of\n"+
			"the invitation you name; if you are a member already, your role\n"+
			"stays as it is.\n", invitationAcceptFields, []docgen.Parameter(nil)
		if path == "avr org invitation decline" {
			short, body, fields, extra = "Decline an invitation.", "Asks first unless --yes is passed. Only a new invitation replaces a\n"+
				"declined one.\n", invitationDeclineFields, []docgen.Parameter{groupYesOption("Decline without asking.")}
		}
		verb := strings.TrimPrefix(path, "avr org invitation ")
		return docgen.Description{
			Help: short + "\n" +
				"\n" +
				"INVITATION is one of your pending invitations: its ID (oin-...), or\n" +
				"the slug or ID of the organization it invites you to. `avr org\n" +
				"invitation received` lists them. Needs no organization.\n" +
				"\n" +
				body +
				"\n" +
				"\b\n" +
				"Examples:\n" +
				"    avr org invitation " + verb + " acme\n" +
				"    avr org invitation " + verb + " oin-0123456789abcdef0123456789abcdef\n" +
				"\n" +
				jsonFieldsHelp(fields),
			Short:      short,
			Parameters: append(extra, serviceTokenJSONParameters()...),
		}
	case "avr org governance":
		return docgen.Description{
			Help: "Show what you may manage in the organization.\n" +
				"\n" +
				"Shows whether groups, resource access and delegation are on, which\n" +
				"organization capabilities you hold, and for each group listed for you\n" +
				"what you may and may not do there.\n" +
				"\n" +
				"\b\n" +
				"Examples:\n" +
				"    avr org governance\n" +
				"    avr org governance --json groups --jq '.groups[].display_name'\n" +
				"\n" +
				jsonFieldsHelp(governanceFields),
			Short:      "Show what you may manage in the organization.",
			Parameters: append([]docgen.Parameter{serviceTokenOrgParameter()}, serviceTokenJSONParameters()...),
		}
	case "avr org saml configure":
		return docgen.Description{
			Help: "Create or replace SAML configuration from IdP metadata (admin only).\n" +
				"\n" +
				"METADATA is an IdP metadata XML file; pass - to read it from stdin.\n" +
				"Reconfiguring requires the complete metadata document again.\n" +
				"\n" +
				"\b\n" +
				"Examples:\n" +
				"    avr org saml configure idp-metadata.xml\n" +
				"    cat idp-metadata.xml | avr org saml configure - --org acme\n" +
				"    avr org saml configure idp.xml --email-attribute mail \\\n" +
				"        --given-name-attribute firstName --family-name-attribute lastName\n" +
				"\n" +
				"\b\n" +
				"JSON FIELDS\n" +
				"    allow_idp_initiated, attr_email, attr_family_name, attr_given_name,\n" +
				"    attr_groups, created_at, default_role, idp_entity_id, idp_slo_url,\n" +
				"    idp_sso_url, is_enforced, jit_provisioning, name_id_format,\n" +
				"    organization_id, organization_saml_config_id, updated_at\n",
			Short:          "Create or replace SAML configuration from IdP metadata (admin only).",
			CompletionHelp: "Create or replace SAML configuration from...",
			Usage:          []string{"[OPTIONS]", "METADATA"},
			Parameters: []docgen.Parameter{
				{Param: docgen.Param{Name: "org_id", Kind: "option", Opts: []string{"--org"}, Type: "text", Nargs: 1, Help: descriptionText("Organization ID or slug. Uses default org if not specified (see: avr config set org).")}, CompletionKind: "String"},
				{Param: docgen.Param{Name: "attr_email", Kind: "option", Opts: []string{"--email-attribute", "--attr-email"}, Type: "text", Nargs: 1, Help: descriptionText("IdP attribute carrying the member email."), ShowDefault: true, Default: "email"}, Suffix: "  [default: email]", CompletionKind: "String"},
				{Param: docgen.Param{Name: "attr_given_name", Kind: "option", Opts: []string{"--given-name-attribute", "--attr-given-name"}, Type: "text", Nargs: 1, Help: descriptionText("IdP given-name attribute.")}, CompletionKind: "String"},
				{Param: docgen.Param{Name: "attr_family_name", Kind: "option", Opts: []string{"--family-name-attribute", "--attr-family-name"}, Type: "text", Nargs: 1, Help: descriptionText("IdP family-name attribute.")}, CompletionKind: "String"},
				{Param: docgen.Param{Name: "attr_groups", Kind: "option", Opts: []string{"--groups-attribute", "--attr-groups"}, Type: "text", Nargs: 1, Help: descriptionText("IdP groups attribute.")}, CompletionKind: "String"},
				{Param: docgen.Param{Name: "default_role", Kind: "option", Opts: []string{"--default-role"}, Type: "choice", Nargs: 1, Help: descriptionText("Role assigned to JIT-provisioned members."), ShowDefault: true, Default: "user", Choices: []string{"user", "admin", "billing_admin"}}, Suffix: "  [default: user]", CompletionKind: "Choice"},
				{Param: docgen.Param{Name: "jit_provisioning", Kind: "option", Opts: []string{"--jit-provisioning"}, Secondary: []string{"--no-jit-provisioning"}, Type: "boolean", Nargs: 1, IsFlag: true, Help: descriptionText("Allow SAML to provision new members."), ShowDefault: true, Default: true}, Suffix: "  [default: jit-provisioning]", CompletionKind: "Bool"},
				{Param: docgen.Param{Name: "allow_idp_initiated", Kind: "option", Opts: []string{"--allow-idp-initiated"}, Secondary: []string{"--no-allow-idp-initiated"}, Type: "boolean", Nargs: 1, IsFlag: true, Help: descriptionText("Allow sign-in initiated from the IdP."), ShowDefault: true, Default: false}, Suffix: "  [default: no-allow-idp-initiated]", CompletionKind: "Bool"},
				{Param: docgen.Param{Name: "metadata", Kind: "argument", Opts: []string{"metadata"}, Type: "filename", Required: true, Nargs: 1}, CompletionKind: "File"},
				{Param: docgen.Param{Name: "json_fields", Kind: "option", Opts: []string{"--json"}, Type: "text", Nargs: 1, Help: descriptionText("Output JSON. Pass comma-separated field names, \"*\" for all fields, or \"?\" to list available fields.")}, CompletionKind: "String"},
				{Param: docgen.Param{Name: "jq_expr", Kind: "option", Opts: []string{"-q", "--jq"}, Type: "text", Nargs: 1, Help: descriptionText("Filter --json output through a jq expression.")}, CompletionKind: "String"},
			},
		}
	case "avr org saml enforcement":
		return docgen.Description{
			Help: "Enable or disable mandatory SAML sign-in (admin only).\n" +
				"\n" +
				"Enabling requires a configured SAML connection and at least one verified\n" +
				"company domain.\n" +
				"\n" +
				"\b\n" +
				"Examples:\n" +
				"    avr org saml enforcement on\n" +
				"    avr org saml enforcement off --org acme\n" +
				"\n" +
				jsonFieldsHelp(samlFields),
			Short:          "Enable or disable mandatory SAML sign-in (admin only).",
			CompletionHelp: "Enable or disable mandatory SAML sign-in...",
			Usage:          []string{"[OPTIONS]", "{on|off}"},
			Parameters: []docgen.Parameter{
				{Param: docgen.Param{Name: "org_id", Kind: "option", Opts: []string{"--org"}, Type: "text", Nargs: 1, Help: descriptionText("Organization ID or slug. Uses default org if not specified (see: avr config set org).")}, CompletionKind: "String"},
				{Param: docgen.Param{Name: "state", Kind: "argument", Opts: []string{"state"}, Type: "choice", Required: true, Nargs: 1, Choices: []string{"on", "off"}}, CompletionKind: "Choice"},
				{Param: docgen.Param{Name: "json_fields", Kind: "option", Opts: []string{"--json"}, Type: "text", Nargs: 1, Help: descriptionText("Output JSON. Pass comma-separated field names, \"*\" for all fields, or \"?\" to list available fields.")}, CompletionKind: "String"},
				{Param: docgen.Param{Name: "jq_expr", Kind: "option", Opts: []string{"-q", "--jq"}, Type: "text", Nargs: 1, Help: descriptionText("Filter --json output through a jq expression.")}, CompletionKind: "String"},
			},
		}
	case "avr org saml remove":
		return docgen.Description{
			Help: "Remove the organization's SAML configuration (admin only).\n" +
				"\n" +
				"Pass --yes to skip the confirmation prompt (required when prompts are\n" +
				"disabled for automation).\n" +
				"\n" +
				"The API refuses while SAML group mappings exist. `avr org saml mapping\n" +
				"list` lists them and `avr org saml mapping remove` removes them;\n" +
				"removing a group's last mapping hands the group to Avrea.\n",
			Short:          "Remove the organization's SAML configuration (admin only).",
			CompletionHelp: "Remove the organization's SAML...",
			Parameters: []docgen.Parameter{
				{Param: docgen.Param{Name: "org_id", Kind: "option", Opts: []string{"--org"}, Type: "text", Nargs: 1, Help: descriptionText("Organization ID or slug. Uses default org if not specified (see: avr config set org).")}, CompletionKind: "String"},
				{Param: docgen.Param{Name: "confirmed", Kind: "option", Opts: []string{"--yes", "-y"}, Type: "boolean", Nargs: 1, IsFlag: true, Help: descriptionText("Skip confirmation prompt.")}, CompletionKind: "Bool"},
			},
		}
	case "avr org saml mapping":
		return docgen.Description{
			Help: "List, add and remove SAML group mappings.\n" +
				"\n" +
				samlMappingMeaning +
				"\n" +
				"`avr org saml unmapped-groups` lists IdP groups seen at sign-in that no\n" +
				"mapping names yet.\n",
			Short:    "List, add and remove SAML group mappings.",
			Usage:    []string{"[OPTIONS]", "COMMAND [ARGS]..."},
			Sections: true,
			Commands: []docgen.HelpCommand{
				{Name: "add", Description: "Map an IdP group to an Avrea group.", AutoShort: true},
				{Name: "list", Description: "List the IdP groups mapped to Avrea groups.", AutoShort: true},
				{Name: "remove", Description: "Remove a SAML group mapping.", AutoShort: true},
			},
		}
	case "avr org saml mapping list":
		return docgen.Description{
			Help: "List the IdP groups mapped to Avrea groups.\n" +
				"\n" +
				"Each mapping names its IdP group and the group it fills, by path and\n" +
				"ID. When the group list cannot be read, groups are shown by ID with a\n" +
				"warning.\n" +
				"\n" +
				"\b\n" +
				"Examples:\n" +
				"    avr org saml mapping list\n" +
				"    avr org saml mapping list --json idp_group,group_path\n" +
				"\n" +
				jsonFieldsHelp(samlMappingFields),
			Short:      "List the IdP groups mapped to Avrea groups.",
			Parameters: groupParameters(samlLimitOption("mappings")),
		}
	case "avr org saml mapping add":
		return docgen.Description{
			Help: "Map an IdP group to an Avrea group.\n" +
				"\n" +
				"IDP_GROUP is the group value exactly as your identity provider sends it\n" +
				"at sign-in, case included. `avr org saml unmapped-groups` lists values\n" +
				"seen at sign-in that have no mapping. An IdP group takes one mapping.\n" +
				"\n" +
				samlMappingMeaning +
				"\n" +
				"The group must be one SAML owns: pass --group GROUP for a group\n" +
				"another mapping already fills, or --new-group NAME --parent GROUP to\n" +
				"create one below the parent, with --label for its label.\n" +
				"\n" +
				groupNaming +
				"\n" +
				"The result names the group, or the new group's parent, that was\n" +
				"resolved: by path beside its ID when given by name or path, and in\n" +
				"group_path and parent_path with --json '*'. Given by ID, it shows the\n" +
				"ID alone.\n" +
				"\n" +
				"Asks first unless --yes is passed. Avrea may ask you to sign in again\n" +
				"first. If the answer is lost, the outcome is unknown: `avr org saml\n" +
				"mapping list` shows whether the mapping exists. A rerun that finds the\n" +
				"IdP group already mapped, or the new group's name taken, says so and\n" +
				"changes nothing.\n" +
				"\n" +
				"\b\n" +
				"Examples:\n" +
				"    avr org saml mapping add engineering --new-group Engineering --parent Organization\n" +
				"    avr org saml mapping add eng-oncall --group Organization/Engineering --yes\n" +
				"\n" +
				jsonFieldsHelp(samlMappingAddFields),
			Short: "Map an IdP group to an Avrea group.",
			Parameters: groupParameters(
				groupTextOption("group", "GROUP", "A group SAML owns: "+groupOptionNaming+"."),
				groupTextOption("new-group", "NAME", "Create a group SAML owns with this name."),
				groupTextOption("parent", "GROUP", "The new group's parent: "+groupOptionNaming+"."),
				groupTextOption("label", "TEXT", "A short label shown with the new group."),
				groupYesOption("Map without asking."),
			),
		}
	case "avr org saml mapping remove":
		return docgen.Description{
			Help: "Remove a SAML group mapping.\n" +
				"\n" +
				"MAPPING is a mapping ID (sgm-...) or the mapping's IdP group, matched\n" +
				"exactly, case included; a value that is a mapping's ID names that\n" +
				"mapping. The question names the IdP group and group.\n" +
				"\n" +
				"Members lose the membership the mapping gave at once, unless another\n" +
				"mapping of the group also names one of their IdP groups. When it is\n" +
				"the group's last mapping, the group becomes an ordinary Avrea group\n" +
				"without members from sign-in, which can be given members and deleted\n" +
				"like any other.\n" +
				"\n" +
				"Asks first unless --yes is passed. If the answer is lost, the outcome\n" +
				"is unknown: a removed mapping is no longer listed by `avr org saml\n" +
				"mapping list`.\n" +
				"\n" +
				"\b\n" +
				"Examples:\n" +
				"    avr org saml mapping remove engineering\n" +
				"    avr org saml mapping remove sgm-0123456789abcdef0123456789abcdef --yes\n" +
				"\n" +
				jsonFieldsHelp(samlMappingRemoveFields),
			Short:      "Remove a SAML group mapping.",
			Parameters: groupParameters(groupYesOption("Remove without asking.")),
		}
	case "avr org saml unmapped-groups":
		return docgen.Description{
			Help: "List IdP groups seen at sign-in that no mapping names.\n" +
				"\n" +
				"Your identity provider names a member's groups at each sign-in. A value\n" +
				"no mapping names is listed here, newest first, for 90 days after a\n" +
				"sign-in last named it, or until a mapping takes it; only the most\n" +
				"recently seen values are kept. `avr org saml mapping add IDP_GROUP`\n" +
				"maps one.\n" +
				"\n" +
				"\b\n" +
				"Examples:\n" +
				"    avr org saml unmapped-groups\n" +
				"    avr org saml unmapped-groups --json idp_group --jq '.[].idp_group'\n" +
				"\n" +
				jsonFieldsHelp(samlUnmappedFields),
			Short:      "List IdP groups seen at sign-in that no mapping names.",
			Parameters: groupParameters(samlLimitOption("IdP groups")),
		}
	case "avr org saml show":
		return docgen.Description{
			Help: "Show the current SAML configuration (admin only).\n" +
				"\n" +
				"\b\n" +
				"JSON FIELDS\n" +
				"    allow_idp_initiated, attr_email, attr_family_name, attr_given_name,\n" +
				"    attr_groups, created_at, default_role, idp_entity_id, idp_slo_url,\n" +
				"    idp_sso_url, is_enforced, jit_provisioning, name_id_format,\n" +
				"    organization_id, organization_saml_config_id, updated_at\n",
			Short:          "Show the current SAML configuration (admin only).",
			CompletionHelp: "Show the current SAML configuration (admin...",
			Parameters: []docgen.Parameter{
				{Param: docgen.Param{Name: "org_id", Kind: "option", Opts: []string{"--org"}, Type: "text", Nargs: 1, Help: descriptionText("Organization ID or slug. Uses default org if not specified (see: avr config set org).")}, CompletionKind: "String"},
				{Param: docgen.Param{Name: "json_fields", Kind: "option", Opts: []string{"--json"}, Type: "text", Nargs: 1, Help: descriptionText("Output JSON. Pass comma-separated field names, \"*\" for all fields, or \"?\" to list available fields.")}, CompletionKind: "String"},
				{Param: docgen.Param{Name: "jq_expr", Kind: "option", Opts: []string{"-q", "--jq"}, Type: "text", Nargs: 1, Help: descriptionText("Filter --json output through a jq expression.")}, CompletionKind: "String"},
			},
		}
	case "avr org saml sp-metadata":
		return docgen.Description{
			Help: "Print Avrea's SAML service-provider metadata XML.\n" +
				"\n" +
				"Redirect stdout to a file for import into your identity provider.\n" +
				"\n" +
				"\b\n" +
				"Examples:\n" +
				"    avr org saml sp-metadata > avrea-sp.xml\n" +
				"    avr org saml sp-metadata --org acme\n",
			Short:          "Print Avrea's SAML service-provider metadata XML.",
			CompletionHelp: "Print Avrea's SAML service-provider...",
			Parameters: []docgen.Parameter{
				{Param: docgen.Param{Name: "org_id", Kind: "option", Opts: []string{"--org"}, Type: "text", Nargs: 1, Help: descriptionText("Organization ID or slug. Uses default org if not specified (see: avr config set org).")}, CompletionKind: "String"},
			},
		}
	case "avr org saml test":
		return docgen.Description{
			Help: "Test the SAML connection in a browser (admin only).\n" +
				"\n" +
				"The test performs a real IdP sign-in and displays the parsed assertion\n" +
				"without creating a new Avrea session.\n" +
				"\n" +
				"\b\n" +
				"Examples:\n" +
				"    avr org saml test\n" +
				"    avr org saml test --org acme --no-browser\n",
			Short:          "Test the SAML connection in a browser (admin only).",
			CompletionHelp: "Test the SAML connection in a browser...",
			Parameters: []docgen.Parameter{
				{Param: docgen.Param{Name: "org_id", Kind: "option", Opts: []string{"--org"}, Type: "text", Nargs: 1, Help: descriptionText("Organization ID or slug. Uses default org if not specified (see: avr config set org).")}, CompletionKind: "String"},
				{Param: docgen.Param{Name: "no_browser", Kind: "option", Opts: []string{"--no-browser"}, Type: "boolean", Nargs: 1, IsFlag: true, Help: descriptionText("Print the test URL without opening a browser.")}, CompletionKind: "Bool"},
			},
		}
	case "avr org saml":
		return docgen.Description{
			Help:           "Configure SAML single sign-on for an organization.",
			Short:          "Configure SAML single sign-on for an organization.",
			CompletionHelp: "Configure SAML single sign-on for an...",
			Usage:          []string{"[OPTIONS]", "COMMAND [ARGS]..."},
			Sections:       true,
			Commands: []docgen.HelpCommand{
				{Name: "configure", Description: "Create or replace SAML configuration from IdP metadata (admin only).", AutoShort: true},
				{Name: "enforcement", Description: "Enable or disable mandatory SAML sign-in (admin only).", AutoShort: true},
				{Name: "mapping", Description: "List, add and remove SAML group mappings.", AutoShort: true},
				{Name: "remove", Description: "Remove the organization's SAML configuration (admin only).", AutoShort: true},
				{Name: "show", Description: "Show the current SAML configuration (admin only).", AutoShort: true},
				{Name: "sp-metadata", Description: "Print Avrea's SAML service-provider metadata XML.", AutoShort: true},
				{Name: "test", Description: "Test the SAML connection in a browser (admin only).", AutoShort: true},
				{Name: "unmapped-groups", Description: "List IdP groups seen at sign-in that no mapping names.", AutoShort: true},
			},
		}
	case "avr org":
		return docgen.Description{
			Help:     "Manage organizations and installations.",
			Short:    "Manage organizations and installations.",
			Usage:    []string{"[OPTIONS]", "COMMAND [ARGS]..."},
			Sections: true,
			Commands: []docgen.HelpCommand{
				{Name: "create", Description: "Create a new organization.", AutoShort: true},
				{Name: "email-domain", Description: "Claim and verify organization email domains.", AutoShort: true},
				{Name: "governance", Description: "Show what you may manage in the organization.", AutoShort: true},
				{Name: "install", Description: "Manage GitHub and GitLab installations.", AutoShort: true},
				{Name: "invitation", Description: "Invite people to the organization and answer invitations.", AutoShort: true},
				{Name: "list", Description: "List organizations you belong to.", AutoShort: true},
				{Name: "members", Description: "List organization members.", AutoShort: true},
				{Name: "saml", Description: "Configure SAML single sign-on for an organization.", AutoShort: true},
			},
		}
	}
	return docgen.Description{}
}
