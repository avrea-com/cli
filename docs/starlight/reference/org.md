---
title: avr org
description: "Manage organizations and installations."
---

Manage organizations and installations.

```sh
avr org [OPTIONS] COMMAND [ARGS]...
```

## Subcommands

### `avr org create`

Create a new organization.

```sh
avr org create [OPTIONS] NAME
```

**JSON FIELDS**

`name`, `organization_id`, `role`, `slug`

**Arguments**

- <code class="cli-arg">NAME</code>

**Options**

- <code class="cli-flag">&#x2D;&#x2D;json</code> <code class="cli-value">&lt;TEXT&gt;</code> — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- <code class="cli-flag">-q, &#x2D;&#x2D;jq</code> <code class="cli-value">&lt;TEXT&gt;</code> — Filter --json output through a jq expression.

### `avr org email-domain`

Claim and verify organization email domains.

```sh
avr org email-domain [OPTIONS] COMMAND [ARGS]...
```

#### `avr org email-domain claim`

Claim a company domain using DNS ownership verification (admin only).

```sh
avr org email-domain claim [OPTIONS] DOMAIN
```

The domain does not need to match your GitHub or Avrea account email.
Publish the returned TXT record, then run ``email-domain verify``.

**Examples**

```sh
avr org email-domain claim example.com
avr org email-domain claim corp.example.com --org acme
```

**JSON FIELDS**

`created_at`, `dns_record_name`, `dns_record_value`, `domain`, `organization_email_domain_id`, `verified`, `verified_at`

**Arguments**

- <code class="cli-arg">DOMAIN</code>

**Options**

- <code class="cli-flag">&#x2D;&#x2D;org, -o</code> <code class="cli-value">&lt;TEXT&gt;</code> — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- <code class="cli-flag">&#x2D;&#x2D;json</code> <code class="cli-value">&lt;TEXT&gt;</code> — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- <code class="cli-flag">-q, &#x2D;&#x2D;jq</code> <code class="cli-value">&lt;TEXT&gt;</code> — Filter --json output through a jq expression.

#### `avr org email-domain list`

List claimed organization email domains (admin only).

```sh
avr org email-domain list [OPTIONS]
```

**JSON FIELDS**

`created_at`, `dns_record_name`, `dns_record_value`, `domain`, `organization_email_domain_id`, `verified`, `verified_at`

**Options**

- <code class="cli-flag">&#x2D;&#x2D;org, -o</code> <code class="cli-value">&lt;TEXT&gt;</code> — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- <code class="cli-flag">&#x2D;&#x2D;json</code> <code class="cli-value">&lt;TEXT&gt;</code> — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- <code class="cli-flag">-q, &#x2D;&#x2D;jq</code> <code class="cli-value">&lt;TEXT&gt;</code> — Filter --json output through a jq expression.

#### `avr org email-domain set`

Set email domains for automatic org membership (admin only).

```sh
avr org email-domain set [OPTIONS] DOMAINS...
```

Replaces all existing domains — a typo wipes the org's auto-membership
policy. Confirms before applying; pass --yes to skip the prompt (required
when stdout isn't a TTY, e.g. in CI).

**Examples**

```sh
avr org email-domain set example.com
avr org email-domain set example.com corp.example.com --yes
```

**Arguments**

- <code class="cli-arg">DOMAINS...</code>

**Options**

- <code class="cli-flag">&#x2D;&#x2D;org, -o</code> <code class="cli-value">&lt;TEXT&gt;</code> — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- <code class="cli-flag">&#x2D;&#x2D;yes, -y</code> — Skip confirmation prompt.

#### `avr org email-domain verify`

Check a claimed domain's DNS TXT record (admin only).

```sh
avr org email-domain verify [OPTIONS] DOMAIN
```

Each invocation performs a fresh DNS lookup. If DNS has not propagated,
wait and run the command again.

**Examples**

```sh
avr org email-domain verify example.com
avr org email-domain verify corp.example.com --org acme
```

**JSON FIELDS**

`created_at`, `dns_record_name`, `dns_record_value`, `domain`, `organization_email_domain_id`, `verified`, `verified_at`

**Arguments**

- <code class="cli-arg">DOMAIN</code>

**Options**

- <code class="cli-flag">&#x2D;&#x2D;org, -o</code> <code class="cli-value">&lt;TEXT&gt;</code> — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- <code class="cli-flag">&#x2D;&#x2D;json</code> <code class="cli-value">&lt;TEXT&gt;</code> — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- <code class="cli-flag">-q, &#x2D;&#x2D;jq</code> <code class="cli-value">&lt;TEXT&gt;</code> — Filter --json output through a jq expression.

### `avr org governance`

Show what you may manage in the organization.

```sh
avr org governance [OPTIONS]
```

Shows whether groups, resource access and delegation are on, which
organization capabilities you hold, and for each group listed for you
what you may and may not do there.

**Examples**

```sh
avr org governance
avr org governance --json groups --jq '.groups[].display_name'
```

**JSON FIELDS**

`delegation_enabled`, `eligible_root_admin`, `groups`, `groups_enabled`, `manual_root_capabilities`, `resource_access_enabled`, `root_capabilities`

**Options**

- <code class="cli-flag">&#x2D;&#x2D;org, -o</code> <code class="cli-value">&lt;TEXT&gt;</code> — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- <code class="cli-flag">&#x2D;&#x2D;json</code> <code class="cli-value">&lt;TEXT&gt;</code> — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- <code class="cli-flag">-q, &#x2D;&#x2D;jq</code> <code class="cli-value">&lt;TEXT&gt;</code> — Filter --json output through a jq expression.

### `avr org install`

Manage GitHub and GitLab installations.

```sh
avr org install [OPTIONS] COMMAND [ARGS]...
```

#### `avr org install add`

Add a GitHub or GitLab installation.

```sh
avr org install add [OPTIONS]
```

GitHub is the default and retains the browser-based GitHub App flow.

For GitLab, create an expiring gitlab.com group access token with Reporter
role, api, and read_repository. The token is read from a hidden prompt
or stdin and is never accepted as a command-line value.

**Examples**

```sh
avr org install add
avr org install add --platform gitlab --group-full-path acme/platform --project-selection all
printf '%s\n' "$GITLAB_TOKEN" | avr org install add --platform gitlab \
    --group-full-path acme/platform --project-selection selected \
    --project-id 123 --access-token-stdin
```

With --json, GitHub emits the installations detected within --wait-seconds
as a list and keeps progress messages on stderr; GitLab emits the
registered installation, and the field list or jq filter must keep
webhook_setup, which carries the one-time webhook signing token.

**JSON FIELDS (GitHub)**

`created_at`, `installation_id`, `organization_name`, `organization_slug`, `platform`, `platform_installation_id`, `platform_settings_url`, `state`, `target_id`, `target_name`, `target_type`, `configured_runner_count`, `degraded_runner_count`

**JSON FIELDS (GitLab)**

`access_token_expires_on`, `access_token_invalid_at`, `access_token_last_validated_at`, `created_at`, `credential_kind`, `gitlab_namespace_full_path`, `gitlab_namespace_id`, `gitlab_project_ids`, `installation_id`, `organization_id`, `project_selection_mode`, `configured_runner_count`, `degraded_runner_count`, `selected_project_count`, `state`, `target_type`, `updated_at`, `webhook_earlier_signing_token_count`, `webhook_last_invalid_signature_at`, `webhook_last_secret_token_at`, `webhook_last_signature_at`, `webhook_setup`, `webhook_signing_token_count`, `webhook_signing_token_issued_at`

**Options**

- <code class="cli-flag">&#x2D;&#x2D;org, -o</code> <code class="cli-value">&lt;TEXT&gt;</code> — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- <code class="cli-flag">&#x2D;&#x2D;platform</code> <code class="cli-value">&lt;CHOICE&gt;</code> — Source platform to install. _(choices: `github`, `gitlab` · default: `github`)_
- <code class="cli-flag">&#x2D;&#x2D;group-full-path</code> <code class="cli-value">&lt;TEXT&gt;</code> — GitLab group full path, such as acme/platform.
- <code class="cli-flag">&#x2D;&#x2D;project-selection</code> <code class="cli-value">&lt;CHOICE&gt;</code> — GitLab project selection mode. _(choices: `all`, `selected`)_
- <code class="cli-flag">&#x2D;&#x2D;project-id</code> <code class="cli-value">&lt;INTEGER RANGE&gt;</code> — GitLab numeric project ID to select (repeatable, up to 1,000). _(repeatable)_
- <code class="cli-flag">&#x2D;&#x2D;access-token-stdin</code> — Read the GitLab group access token from stdin instead of prompting.
- <code class="cli-flag">&#x2D;&#x2D;no-browser</code> — Do not open browser automatically.
- <code class="cli-flag">&#x2D;&#x2D;wait-seconds</code> <code class="cli-value">&lt;INTEGER&gt;</code> — Seconds to wait for detection. _(default: `120`)_
- <code class="cli-flag">&#x2D;&#x2D;json</code> <code class="cli-value">&lt;TEXT&gt;</code> — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- <code class="cli-flag">-q, &#x2D;&#x2D;jq</code> <code class="cli-value">&lt;TEXT&gt;</code> — Filter --json output through a jq expression.

#### `avr org install list`

List accessible installations across all your organizations.

```sh
avr org install list [OPTIONS]
```

**JSON FIELDS**

`created_at`, `installation_id`, `organization_name`, `organization_slug`, `platform`, `platform_installation_id`, `platform_settings_url`, `state`, `target_id`, `target_name`, `target_type`, `configured_runner_count`, `degraded_runner_count`

**Options**

- <code class="cli-flag">&#x2D;&#x2D;json</code> <code class="cli-value">&lt;TEXT&gt;</code> — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- <code class="cli-flag">-q, &#x2D;&#x2D;jq</code> <code class="cli-value">&lt;TEXT&gt;</code> — Filter --json output through a jq expression.

#### `avr org install remove`

Remove an installation using its provider-specific lifecycle.

```sh
avr org install remove [OPTIONS]
```

GitHub installations are suspended. GitLab installations are permanently
disconnected, including their Avrea history; use `avr org install rotate`
for a credential problem instead. Pass --yes to skip confirmation.

**JSON FIELDS**

`action`, `installation_id`, `organization_id`, `platform`

**Options**

- <code class="cli-flag">&#x2D;&#x2D;org, -o</code> <code class="cli-value">&lt;TEXT&gt;</code> — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- <code class="cli-flag">&#x2D;&#x2D;installation-id</code> <code class="cli-value">&lt;TEXT&gt;</code> — Installation ID to remove (ins-xxx format) _(required)_
- <code class="cli-flag">&#x2D;&#x2D;yes, -y</code> — Skip confirmation prompt.
- <code class="cli-flag">&#x2D;&#x2D;json</code> <code class="cli-value">&lt;TEXT&gt;</code> — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- <code class="cli-flag">-q, &#x2D;&#x2D;jq</code> <code class="cli-value">&lt;TEXT&gt;</code> — Filter --json output through a jq expression.

#### `avr org install rotate`

Rotate a GitLab installation's access token.

```sh
avr org install rotate [OPTIONS]
```

Create an expiring gitlab.com group access token with Reporter role,
api, and read_repository. The new token is read from a hidden prompt
or stdin and is never accepted as a command-line value.

The webhook and its signing tokens are not changed. To issue a new
signing token, run 'avr org install rotate-signing-token'.

**JSON FIELDS**

`access_token_expires_on`, `access_token_invalid_at`, `access_token_last_validated_at`, `created_at`, `credential_kind`, `gitlab_namespace_full_path`, `gitlab_namespace_id`, `gitlab_project_ids`, `installation_id`, `organization_id`, `project_selection_mode`, `configured_runner_count`, `degraded_runner_count`, `selected_project_count`, `state`, `target_type`, `updated_at`, `webhook_earlier_signing_token_count`, `webhook_last_invalid_signature_at`, `webhook_last_secret_token_at`, `webhook_last_signature_at`, `webhook_signing_token_count`, `webhook_signing_token_issued_at`

**Options**

- <code class="cli-flag">&#x2D;&#x2D;org, -o</code> <code class="cli-value">&lt;TEXT&gt;</code> — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- <code class="cli-flag">&#x2D;&#x2D;installation-id</code> <code class="cli-value">&lt;TEXT&gt;</code> — GitLab installation ID (ins-xxx format). _(required)_
- <code class="cli-flag">&#x2D;&#x2D;access-token-stdin</code> — Read the GitLab group access token from stdin instead of prompting.
- <code class="cli-flag">&#x2D;&#x2D;json</code> <code class="cli-value">&lt;TEXT&gt;</code> — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- <code class="cli-flag">-q, &#x2D;&#x2D;jq</code> <code class="cli-value">&lt;TEXT&gt;</code> — Filter --json output through a jq expression.

#### `avr org install rotate-signing-token`

Issue a new webhook signing token for a GitLab installation.

```sh
avr org install rotate-signing-token [OPTIONS]
```

Use it when the signing token is no longer at hand, or to replace one.
The output carries the token and the steps to enter it in GitLab's
webhook form. The access token and the runners are not changed.

Earlier signing tokens keep working until a delivery arrives signed
with a later one, so save the new token in GitLab and send a test
delivery. An installation accepts a limited number of signing tokens
at once. At the limit, pass --reset: every earlier signing token stops
working at once and signed deliveries are refused until GitLab has the
new one.

With --json, the field list or jq filter must keep webhook_setup, which
carries the one-time webhook signing token.

**JSON FIELDS**

`access_token_expires_on`, `access_token_invalid_at`, `access_token_last_validated_at`, `created_at`, `credential_kind`, `gitlab_namespace_full_path`, `gitlab_namespace_id`, `gitlab_project_ids`, `installation_id`, `organization_id`, `project_selection_mode`, `configured_runner_count`, `degraded_runner_count`, `selected_project_count`, `state`, `target_type`, `updated_at`, `webhook_earlier_signing_token_count`, `webhook_last_invalid_signature_at`, `webhook_last_secret_token_at`, `webhook_last_signature_at`, `webhook_setup`, `webhook_signing_token_count`, `webhook_signing_token_issued_at`

**Options**

- <code class="cli-flag">&#x2D;&#x2D;org, -o</code> <code class="cli-value">&lt;TEXT&gt;</code> — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- <code class="cli-flag">&#x2D;&#x2D;installation-id</code> <code class="cli-value">&lt;TEXT&gt;</code> — GitLab installation ID (ins-xxx format). _(required)_
- <code class="cli-flag">&#x2D;&#x2D;reset</code> — End every earlier signing token at once. Allowed only at the limit.
- <code class="cli-flag">&#x2D;&#x2D;json</code> <code class="cli-value">&lt;TEXT&gt;</code> — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- <code class="cli-flag">-q, &#x2D;&#x2D;jq</code> <code class="cli-value">&lt;TEXT&gt;</code> — Filter --json output through a jq expression.

#### `avr org install runner`

Manage GitLab runners, one per Linux machine type.

```sh
avr org install runner [OPTIONS] COMMAND [ARGS]...
```

##### `avr org install runner create`

Create group runners in GitLab and configure their machine types in Avrea.

```sh
avr org install runner create [OPTIONS]
```

Supply your own GitLab personal access token with create_runner scope and Owner
role. It is sent only to gitlab.com and is never persisted. Already
configured machine types must be replaced with 'runner set'.

**JSON FIELDS**

`data`, `setup`

**Options**

- <code class="cli-flag">&#x2D;&#x2D;org, -o</code> <code class="cli-value">&lt;TEXT&gt;</code> — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- <code class="cli-flag">&#x2D;&#x2D;installation-id</code> <code class="cli-value">&lt;TEXT&gt;</code> — GitLab installation ID (ins-xxx format). _(required)_
- <code class="cli-flag">&#x2D;&#x2D;machine-type</code> <code class="cli-value">&lt;TEXT&gt;</code> — Machine type to create; repeat for multiple machine types. _(repeatable · required)_
- <code class="cli-flag">&#x2D;&#x2D;protected</code> — Restrict the runners to protected branches and tags.
- <code class="cli-flag">&#x2D;&#x2D;personal-access-token-stdin</code> — Read your GitLab personal access token from standard input instead of a hidden prompt.
- <code class="cli-flag">&#x2D;&#x2D;json</code> <code class="cli-value">&lt;TEXT&gt;</code> — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- <code class="cli-flag">-q, &#x2D;&#x2D;jq</code> <code class="cli-value">&lt;TEXT&gt;</code> — Filter --json output through a jq expression.

##### `avr org install runner delete`

Remove MACHINE_TYPE's runner configuration from Avrea.

```sh
avr org install runner delete [OPTIONS] MACHINE_TYPE
```

The runner object in GitLab remains for the group Owner to remove.

**JSON FIELDS**

`deleted`, `installation_id`, `machine_type`

**Arguments**

- <code class="cli-arg">MACHINE_TYPE</code>

**Options**

- <code class="cli-flag">&#x2D;&#x2D;org, -o</code> <code class="cli-value">&lt;TEXT&gt;</code> — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- <code class="cli-flag">&#x2D;&#x2D;installation-id</code> <code class="cli-value">&lt;TEXT&gt;</code> — GitLab installation ID (ins-xxx format). _(required)_
- <code class="cli-flag">&#x2D;&#x2D;yes, -y</code> — Skip the confirmation prompt.
- <code class="cli-flag">&#x2D;&#x2D;json</code> <code class="cli-value">&lt;TEXT&gt;</code> — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- <code class="cli-flag">-q, &#x2D;&#x2D;jq</code> <code class="cli-value">&lt;TEXT&gt;</code> — Filter --json output through a jq expression.

##### `avr org install runner list`

List all machine types, runner status, and exact GitLab setup instructions.

```sh
avr org install runner list [OPTIONS]
```

**JSON FIELDS**

`data`, `setup`

**Options**

- <code class="cli-flag">&#x2D;&#x2D;org, -o</code> <code class="cli-value">&lt;TEXT&gt;</code> — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- <code class="cli-flag">&#x2D;&#x2D;installation-id</code> <code class="cli-value">&lt;TEXT&gt;</code> — GitLab installation ID (ins-xxx format). _(required)_
- <code class="cli-flag">&#x2D;&#x2D;json</code> <code class="cli-value">&lt;TEXT&gt;</code> — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- <code class="cli-flag">-q, &#x2D;&#x2D;jq</code> <code class="cli-value">&lt;TEXT&gt;</code> — Filter --json output through a jq expression.

##### `avr org install runner set`

Verify and configure MACHINE_TYPE, replacing its previous runner if present.

```sh
avr org install runner set [OPTIONS] MACHINE_TYPE
```

Read the token from a hidden prompt or --runner-token-stdin.

**JSON FIELDS**

`architecture`, `configured`, `cpu_count`, `description`, `disk_gb`, `invalid_at`, `machine_type`, `memory_mb`, `paused`, `run_untagged`, `runner_id`, `status`, `tag`, `token_expires_at`, `verified_at`

**Arguments**

- <code class="cli-arg">MACHINE_TYPE</code>

**Options**

- <code class="cli-flag">&#x2D;&#x2D;org, -o</code> <code class="cli-value">&lt;TEXT&gt;</code> — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- <code class="cli-flag">&#x2D;&#x2D;installation-id</code> <code class="cli-value">&lt;TEXT&gt;</code> — GitLab installation ID (ins-xxx format). _(required)_
- <code class="cli-flag">&#x2D;&#x2D;runner-token-stdin</code> — Read the runner authentication token from standard input.
- <code class="cli-flag">&#x2D;&#x2D;json</code> <code class="cli-value">&lt;TEXT&gt;</code> — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- <code class="cli-flag">-q, &#x2D;&#x2D;jq</code> <code class="cli-value">&lt;TEXT&gt;</code> — Filter --json output through a jq expression.

#### `avr org install set-selection`

Replace a GitLab installation's project selection.

```sh
avr org install set-selection [OPTIONS]
```

Use `--project-selection selected` without `--project-id` to select no
projects. This updates the selection only; the next project sync applies
it.

**JSON FIELDS**

`access_token_expires_on`, `access_token_invalid_at`, `access_token_last_validated_at`, `created_at`, `credential_kind`, `gitlab_namespace_full_path`, `gitlab_namespace_id`, `gitlab_project_ids`, `installation_id`, `organization_id`, `project_selection_mode`, `configured_runner_count`, `degraded_runner_count`, `selected_project_count`, `state`, `target_type`, `updated_at`, `webhook_earlier_signing_token_count`, `webhook_last_invalid_signature_at`, `webhook_last_secret_token_at`, `webhook_last_signature_at`, `webhook_signing_token_count`, `webhook_signing_token_issued_at`

**Options**

- <code class="cli-flag">&#x2D;&#x2D;org, -o</code> <code class="cli-value">&lt;TEXT&gt;</code> — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- <code class="cli-flag">&#x2D;&#x2D;installation-id</code> <code class="cli-value">&lt;TEXT&gt;</code> — GitLab installation ID (ins-xxx format). _(required)_
- <code class="cli-flag">&#x2D;&#x2D;project-selection</code> <code class="cli-value">&lt;CHOICE&gt;</code> — Project selection mode. _(choices: `all`, `selected` · required)_
- <code class="cli-flag">&#x2D;&#x2D;project-id</code> <code class="cli-value">&lt;INTEGER RANGE&gt;</code> — GitLab numeric project ID to select (repeatable, up to 1,000). _(repeatable)_
- <code class="cli-flag">&#x2D;&#x2D;json</code> <code class="cli-value">&lt;TEXT&gt;</code> — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- <code class="cli-flag">-q, &#x2D;&#x2D;jq</code> <code class="cli-value">&lt;TEXT&gt;</code> — Filter --json output through a jq expression.

### `avr org invitation`

Invite people to the organization and answer invitations.

```sh
avr org invitation [OPTIONS] COMMAND [ARGS]...
```

Administrators use list, create, resend, revoke and collaborators,
which act on the organization. received, accept and decline act on
your own invitations and need no organization, so they also work
before you belong to one.

#### `avr org invitation accept`

Accept an invitation and join its organization.

```sh
avr org invitation accept [OPTIONS] INVITATION
```

INVITATION is one of your pending invitations: its ID (oin-...), or
the slug or ID of the organization it invites you to. `avr org
invitation received` lists them. Needs no organization.

Accepting makes you a member and accepts your other pending
invitations to the organization with it, such as one to your email
address and one to your GitHub account. You join with the most
privileged role among them, which can be higher than the role of
the invitation you name; if you are a member already, your role
stays as it is.

**Examples**

```sh
avr org invitation accept acme
avr org invitation accept oin-0123456789abcdef0123456789abcdef
```

**JSON FIELDS**

`invitation_id`, `invitation_role`, `name`, `organization_id`, `role`, `slug`

**Arguments**

- <code class="cli-arg">INVITATION</code>

**Options**

- <code class="cli-flag">&#x2D;&#x2D;json</code> <code class="cli-value">&lt;TEXT&gt;</code> — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- <code class="cli-flag">-q, &#x2D;&#x2D;jq</code> <code class="cli-value">&lt;TEXT&gt;</code> — Filter --json output through a jq expression.

#### `avr org invitation collaborators`

List GitHub collaborators who are not members yet.

```sh
avr org invitation collaborators [OPTIONS]
```

Lists people with access to the organization's GitHub repositories
whom you can see there through your own linked GitHub account, with
the ID of a pending invitation if they have one. Without a linked
GitHub account the list is empty, and it can grow while Avrea is
still reading repositories; both are noted on standard error.

**Examples**

```sh
avr org invitation collaborators --search octo
avr org invitation collaborators --order repository_count.desc --json login
```

**JSON FIELDS**

`avatar_url`, `github_user_id`, `highest_permission`, `login`, `pending_invitation_id`, `repository_count`

**Options**

- <code class="cli-flag">&#x2D;&#x2D;org, -o</code> <code class="cli-value">&lt;TEXT&gt;</code> — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- <code class="cli-flag">&#x2D;&#x2D;search</code> <code class="cli-value">&lt;TEXT&gt;</code> — Show only usernames that contain this text.
- <code class="cli-flag">&#x2D;&#x2D;order</code> <code class="cli-value">&lt;CHOICE&gt;</code> — Sort order. _(choices: `login.asc`, `repository_count.desc` · default: `login.asc`)_
- <code class="cli-flag">-L, &#x2D;&#x2D;limit</code> <code class="cli-value">&lt;INTEGER RANGE&gt;</code> — Max collaborators to return. _(default: `50`)_
- <code class="cli-flag">&#x2D;&#x2D;json</code> <code class="cli-value">&lt;TEXT&gt;</code> — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- <code class="cli-flag">-q, &#x2D;&#x2D;jq</code> <code class="cli-value">&lt;TEXT&gt;</code> — Filter --json output through a jq expression.

#### `avr org invitation create`

Invite a person by email or GitHub username.

```sh
avr org invitation create [OPTIONS]
```

Pass --email or --github-username. The person gets --role, user
unless given, when accepting makes them a member; someone who is a
member already keeps their role. Accepting one invitation accepts the
person's other pending invitations to the organization too, and a new
member gets the most privileged role among them. Inviting with any role
other than user asks first unless --yes is passed. Avrea may ask you to
sign in again first.

`avr org invitation collaborators` lists GitHub accounts to invite with
their numeric IDs. With --github-user-id the ID names the account: a
collaborator is invited under the username GitHub last reported for
that ID, and for anyone else the invitation is refused if the
username now belongs to another account.

**Examples**

```sh
avr org invitation create --email ada@example.com
avr org invitation create --github-username octocat --github-user-id 583231
avr org invitation create --email ada@example.com --role admin --yes
```

**JSON FIELDS**

`accepted_by_user_id`, `created_at`, `expires_at`, `invitation_id`, `invited_email`, `invited_github_username`, `inviter_user_id`, `organization_id`, `role`, `source`, `status`

**Options**

- <code class="cli-flag">&#x2D;&#x2D;org, -o</code> <code class="cli-value">&lt;TEXT&gt;</code> — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- <code class="cli-flag">&#x2D;&#x2D;email</code> <code class="cli-value">&lt;TEXT&gt;</code> — Invite the person at this email address.
- <code class="cli-flag">&#x2D;&#x2D;github-username</code> <code class="cli-value">&lt;TEXT&gt;</code> — Invite the GitHub account with this username.
- <code class="cli-flag">&#x2D;&#x2D;github-user-id</code> <code class="cli-value">&lt;TEXT&gt;</code> — The GitHub account's numeric ID, which names the account if the username has changed.
- <code class="cli-flag">&#x2D;&#x2D;role</code> <code class="cli-value">&lt;CHOICE&gt;</code> — The role the person gets on accepting. _(choices: `user`, `billing_admin`, `admin` · default: `user`)_
- <code class="cli-flag">-y, &#x2D;&#x2D;yes</code> — Invite with a role other than user without asking.
- <code class="cli-flag">&#x2D;&#x2D;json</code> <code class="cli-value">&lt;TEXT&gt;</code> — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- <code class="cli-flag">-q, &#x2D;&#x2D;jq</code> <code class="cli-value">&lt;TEXT&gt;</code> — Filter --json output through a jq expression.

#### `avr org invitation decline`

Decline an invitation.

```sh
avr org invitation decline [OPTIONS] INVITATION
```

INVITATION is one of your pending invitations: its ID (oin-...), or
the slug or ID of the organization it invites you to. `avr org
invitation received` lists them. Needs no organization.

Asks first unless --yes is passed. Only a new invitation replaces a
declined one.

**Examples**

```sh
avr org invitation decline acme
avr org invitation decline oin-0123456789abcdef0123456789abcdef
```

**JSON FIELDS**

`invitation_id`, `organization_id`, `status`

**Arguments**

- <code class="cli-arg">INVITATION</code>

**Options**

- <code class="cli-flag">-y, &#x2D;&#x2D;yes</code> — Decline without asking.
- <code class="cli-flag">&#x2D;&#x2D;json</code> <code class="cli-value">&lt;TEXT&gt;</code> — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- <code class="cli-flag">-q, &#x2D;&#x2D;jq</code> <code class="cli-value">&lt;TEXT&gt;</code> — Filter --json output through a jq expression.

#### `avr org invitation list`

List the organization's invitations.

```sh
avr org invitation list [OPTIONS]
```

Lists every invitation, answered ones included; --status narrows it.
A pending invitation past its expiry can still be sent again with
`avr org invitation resend`, unless its source is email_domain or
the person has joined since.

**Examples**

```sh
avr org invitation list --status pending
avr org invitation list --json invitation_id,invited_email,status
avr org invitation list --status pending --json invitation_id,source,expires_at
```

**JSON FIELDS**

`accepted_by_user_id`, `created_at`, `expires_at`, `invitation_id`, `invited_email`, `invited_github_username`, `inviter_user_id`, `organization_id`, `role`, `source`, `status`

**Options**

- <code class="cli-flag">&#x2D;&#x2D;org, -o</code> <code class="cli-value">&lt;TEXT&gt;</code> — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- <code class="cli-flag">&#x2D;&#x2D;status</code> <code class="cli-value">&lt;CHOICE&gt;</code> — Show only invitations in this status. _(choices: `pending`, `accepted`, `revoked`, `declined`)_
- <code class="cli-flag">&#x2D;&#x2D;json</code> <code class="cli-value">&lt;TEXT&gt;</code> — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- <code class="cli-flag">-q, &#x2D;&#x2D;jq</code> <code class="cli-value">&lt;TEXT&gt;</code> — Filter --json output through a jq expression.

#### `avr org invitation received`

List the invitations you can accept.

```sh
avr org invitation received [OPTIONS]
```

Lists the pending invitations sent to an email address you verified
or to your linked GitHub account. Needs no organization.

**Examples**

```sh
avr org invitation received
avr org invitation received --json invitation_id,organization_slug
```

**JSON FIELDS**

`created_at`, `expires_at`, `invitation_id`, `invited_email`, `invited_github_username`, `inviter_user_id`, `organization_id`, `organization_name`, `organization_slug`, `role`, `source`

**Options**

- <code class="cli-flag">&#x2D;&#x2D;json</code> <code class="cli-value">&lt;TEXT&gt;</code> — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- <code class="cli-flag">-q, &#x2D;&#x2D;jq</code> <code class="cli-value">&lt;TEXT&gt;</code> — Filter --json output through a jq expression.

#### `avr org invitation resend`

Send a pending invitation again with a fresh expiry.

```sh
avr org invitation resend [OPTIONS] INVITATION
```

INVITATION is an invitation ID (oin-...), which `avr org invitation
list` shows.

The invitation keeps its ID, invitee and role and gets a new expiry.
An expired invitation can be sent again; one that came from an email
domain cannot. Avrea may ask you to sign in again first.

**Examples**

```sh
avr org invitation resend oin-0123456789abcdef0123456789abcdef
```

**JSON FIELDS**

`accepted_by_user_id`, `created_at`, `expires_at`, `invitation_id`, `invited_email`, `invited_github_username`, `inviter_user_id`, `organization_id`, `role`, `source`, `status`

**Arguments**

- <code class="cli-arg">INVITATION</code>

**Options**

- <code class="cli-flag">&#x2D;&#x2D;org, -o</code> <code class="cli-value">&lt;TEXT&gt;</code> — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- <code class="cli-flag">&#x2D;&#x2D;json</code> <code class="cli-value">&lt;TEXT&gt;</code> — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- <code class="cli-flag">-q, &#x2D;&#x2D;jq</code> <code class="cli-value">&lt;TEXT&gt;</code> — Filter --json output through a jq expression.

#### `avr org invitation revoke`

Revoke a pending invitation.

```sh
avr org invitation revoke [OPTIONS] INVITATION
```

INVITATION is an invitation ID (oin-...), which `avr org invitation
list` shows.

Asks first, naming whom the invitation is for and its role, unless
--yes is passed; an invitation that is not pending is refused before
the question. The person can no longer accept the invitation; a new
one can be created at any time.

**Examples**

```sh
avr org invitation revoke oin-0123456789abcdef0123456789abcdef
```

**JSON FIELDS**

`accepted_by_user_id`, `created_at`, `expires_at`, `invitation_id`, `invited_email`, `invited_github_username`, `inviter_user_id`, `organization_id`, `role`, `source`, `status`

**Arguments**

- <code class="cli-arg">INVITATION</code>

**Options**

- <code class="cli-flag">&#x2D;&#x2D;org, -o</code> <code class="cli-value">&lt;TEXT&gt;</code> — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- <code class="cli-flag">-y, &#x2D;&#x2D;yes</code> — Revoke without asking.
- <code class="cli-flag">&#x2D;&#x2D;json</code> <code class="cli-value">&lt;TEXT&gt;</code> — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- <code class="cli-flag">-q, &#x2D;&#x2D;jq</code> <code class="cli-value">&lt;TEXT&gt;</code> — Filter --json output through a jq expression.

### `avr org list`

List organizations you belong to.

```sh
avr org list [OPTIONS]
```

**Examples**

```sh
avr org list
avr org list --json slug,role
avr org list --json '*' -q '.[] | select(.role == "admin")'
```

**JSON FIELDS**

`name`, `organization_id`, `role`, `slug`

**Options**

- <code class="cli-flag">&#x2D;&#x2D;json</code> <code class="cli-value">&lt;TEXT&gt;</code> — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- <code class="cli-flag">-q, &#x2D;&#x2D;jq</code> <code class="cli-value">&lt;TEXT&gt;</code> — Filter --json output through a jq expression.

### `avr org members`

List organization members.

```sh
avr org members [OPTIONS] [COMMAND [ARGS]...]
```

`avr org members access MEMBER` explains what one member can reach,
`avr org members edit MEMBER --role ROLE` changes a member's role,
`avr org members capability add` and `remove` change members'
organization capabilities and `avr org members remove MEMBER` removes a
member.

**Examples**

```sh
avr org members
avr org members --org org-abc123
avr org members --json name,role
```

**JSON FIELDS**

`joined_at`, `name`, `role`, `user_id`

**Options**

- <code class="cli-flag">&#x2D;&#x2D;org, -o</code> <code class="cli-value">&lt;TEXT&gt;</code> — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- <code class="cli-flag">&#x2D;&#x2D;json</code> <code class="cli-value">&lt;TEXT&gt;</code> — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- <code class="cli-flag">-q, &#x2D;&#x2D;jq</code> <code class="cli-value">&lt;TEXT&gt;</code> — Filter --json output through a jq expression.

#### `avr org members access`

Explain a member's effective access and where it comes from.

```sh
avr org members access [OPTIONS] MEMBER
```

MEMBER is a user ID (usr-...), @me, an email address the member
verified, or a display name that only one active member has. The
answer lists the member's groups, what each grant reaches and why, and
their organization capabilities. A partial answer says so.

**Examples**

```sh
avr org members access @me
avr org members access usr-0123456789abcdef0123456789abcdef --json groups
```

**JSON FIELDS**

`governance`, `groups`, `notes`, `org_role`, `org_role_source`, `resource_access`, `resource_access_complete`, `resource_access_truncated`, `root_capabilities`, `user_id`

**Arguments**

- <code class="cli-arg">MEMBER</code>

**Options**

- <code class="cli-flag">&#x2D;&#x2D;org, -o</code> <code class="cli-value">&lt;TEXT&gt;</code> — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- <code class="cli-flag">&#x2D;&#x2D;json</code> <code class="cli-value">&lt;TEXT&gt;</code> — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- <code class="cli-flag">-q, &#x2D;&#x2D;jq</code> <code class="cli-value">&lt;TEXT&gt;</code> — Filter --json output through a jq expression.

#### `avr org members capability`

Grant and remove members' organization capabilities.

```sh
avr org members capability [OPTIONS] COMMAND [ARGS]...
```

A capability lets a member do one kind of organization administration
without the administrator role: manage_billing (Manage billing),
manage_ci_installations (Manage installations), manage_sso (Manage SSO)
or manage_audit_exports (Manage audit exports).

`avr org members access MEMBER` shows a member's capabilities;
with --json governance, governance.manual_root_capabilities lists
those granted directly.

##### `avr org members capability add`

Grant organization capabilities to members.

```sh
avr org members capability add [OPTIONS] [MEMBER]...
```

A capability lets a member do one kind of organization administration
without the administrator role: manage_billing (Manage billing),
manage_ci_installations (Manage installations), manage_sso (Manage SSO)
or manage_audit_exports (Manage audit exports).

Name each MEMBER by user ID (usr-...), @me or a verified email address,
as arguments or one per line with --file, where a line starting with #
is a comment unless it is an email address. Display names are not
accepted: members choose them, so one can match the wrong person.

Every member given gets every --capability given, in one change of up to
250 member and capability pairs, and the result of each pair is
reported. A capability already granted counts as done, so a rerun is safe. A
grant stays until it is removed, whatever the member's role.

Only an organization administrator changes capabilities, and only the
ones they hold themselves. Lists the members and asks first unless
--yes is passed; reading members from standard input (--file -) needs
--yes. Avrea may ask you to sign in again first. `avr org members
access MEMBER --json governance` lists the capabilities granted to the
member directly in governance.manual_root_capabilities.

**Examples**

```sh
avr org members capability add ada@example.com --capability manage_billing
avr org members capability add usr-0123456789abcdef0123456789abcdef --capability manage_sso --capability manage_audit_exports --yes
avr org members capability add --file members.txt --capability manage_ci_installations
```

**JSON FIELDS**

`action`, `capability`, `detail`, `member`, `status`, `user_id`

**Arguments**

- <code class="cli-arg">[MEMBER...]</code>

**Options**

- <code class="cli-flag">&#x2D;&#x2D;org, -o</code> <code class="cli-value">&lt;TEXT&gt;</code> — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- <code class="cli-flag">&#x2D;&#x2D;capability</code> <code class="cli-value">&lt;CHOICE&gt;</code> — A capability; repeat for more. _(choices: `manage_billing`, `manage_ci_installations`, `manage_sso`, `manage_audit_exports` · repeatable · required)_
- <code class="cli-flag">&#x2D;&#x2D;file</code> <code class="cli-value">&lt;TEXT&gt;</code> — Read members from a file, one per line; - reads standard input.
- <code class="cli-flag">-y, &#x2D;&#x2D;yes</code> — Grant without asking.
- <code class="cli-flag">&#x2D;&#x2D;json</code> <code class="cli-value">&lt;TEXT&gt;</code> — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- <code class="cli-flag">-q, &#x2D;&#x2D;jq</code> <code class="cli-value">&lt;TEXT&gt;</code> — Filter --json output through a jq expression.

##### `avr org members capability remove`

Remove organization capabilities from members.

```sh
avr org members capability remove [OPTIONS] [MEMBER]...
```

A capability lets a member do one kind of organization administration
without the administrator role: manage_billing (Manage billing),
manage_ci_installations (Manage installations), manage_sso (Manage SSO)
or manage_audit_exports (Manage audit exports).

Name each MEMBER by user ID (usr-...), @me or a verified email address,
as arguments or one per line with --file, where a line starting with #
is a comment unless it is an email address. Display names are not
accepted: members choose them, so one can match the wrong person.

Every --capability given is removed from every member given, in one change of up to
250 member and capability pairs, and the result of each pair is
reported. Removal takes only a direct grant. A capability the member does not hold
through a grant counts as done and is reported as not granted directly;
one their role gives stays until the role changes.

Only an organization administrator changes capabilities, and only the
ones they hold themselves. Lists the members and asks first unless
--yes is passed; reading members from standard input (--file -) needs
--yes. Avrea may ask you to sign in again first. `avr org members
access MEMBER --json governance` lists the capabilities granted to the
member directly in governance.manual_root_capabilities.

**Examples**

```sh
avr org members capability remove ada@example.com --capability manage_billing
avr org members capability remove usr-0123456789abcdef0123456789abcdef --capability manage_sso --capability manage_audit_exports --yes
avr org members capability remove --file members.txt --capability manage_ci_installations
```

**JSON FIELDS**

`action`, `capability`, `detail`, `member`, `status`, `user_id`

**Arguments**

- <code class="cli-arg">[MEMBER...]</code>

**Options**

- <code class="cli-flag">&#x2D;&#x2D;org, -o</code> <code class="cli-value">&lt;TEXT&gt;</code> — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- <code class="cli-flag">&#x2D;&#x2D;capability</code> <code class="cli-value">&lt;CHOICE&gt;</code> — A capability; repeat for more. _(choices: `manage_billing`, `manage_ci_installations`, `manage_sso`, `manage_audit_exports` · repeatable · required)_
- <code class="cli-flag">&#x2D;&#x2D;file</code> <code class="cli-value">&lt;TEXT&gt;</code> — Read members from a file, one per line; - reads standard input.
- <code class="cli-flag">-y, &#x2D;&#x2D;yes</code> — Remove without asking.
- <code class="cli-flag">&#x2D;&#x2D;json</code> <code class="cli-value">&lt;TEXT&gt;</code> — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- <code class="cli-flag">-q, &#x2D;&#x2D;jq</code> <code class="cli-value">&lt;TEXT&gt;</code> — Filter --json output through a jq expression.

#### `avr org members edit`

Change a member's role in the organization.

```sh
avr org members edit [OPTIONS] MEMBER
```

MEMBER is a user ID (usr-...) or an email address the member verified.
Display names are not accepted: members choose them, so one can match
the wrong person.

Only an organization administrator can change roles. Roles are user,
billing_admin and admin. Asks first unless --yes is passed; a member
who already has the role is left alone. You cannot change your own
role, and the last administrator keeps theirs. Avrea may ask you to
sign in again first.

**Examples**

```sh
avr org members edit ada@example.com --role admin
avr org members edit usr-0123456789abcdef0123456789abcdef --role user --yes
```

**JSON FIELDS**

`changed`, `joined_at`, `name`, `previous_role`, `role`, `state`, `user_id`

**Arguments**

- <code class="cli-arg">MEMBER</code>

**Options**

- <code class="cli-flag">&#x2D;&#x2D;org, -o</code> <code class="cli-value">&lt;TEXT&gt;</code> — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- <code class="cli-flag">&#x2D;&#x2D;role</code> <code class="cli-value">&lt;CHOICE&gt;</code> — The member's new role. _(choices: `user`, `billing_admin`, `admin` · required)_
- <code class="cli-flag">-y, &#x2D;&#x2D;yes</code> — Change the role without asking.
- <code class="cli-flag">&#x2D;&#x2D;json</code> <code class="cli-value">&lt;TEXT&gt;</code> — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- <code class="cli-flag">-q, &#x2D;&#x2D;jq</code> <code class="cli-value">&lt;TEXT&gt;</code> — Filter --json output through a jq expression.

#### `avr org members remove`

Remove a member from the organization.

```sh
avr org members remove [OPTIONS] MEMBER
```

MEMBER is a user ID (usr-...) or an email address the member verified.
Display names are not accepted: members choose them, so one can match
the wrong person.

Asks first unless --yes is passed. Removal takes the member's group
memberships, capability grants and pending invitations with it and
cancels their queued jobs; running jobs finish, and only a new
invitation brings the member back. Where this full removal is not
available, removal ends only the membership and leaves the member's
pending invitations, any of which brings them back when accepted.
The command reports both outcomes alike. When the member must stay
out, revoke their pending invitations before you remove them:
`avr org invitation list --status pending` shows each one with the
email address or GitHub username it invites, and
`avr org invitation revoke` takes its invitation ID. Only an
organization administrator can remove members, and not themselves
or the last administrator.

**Examples**

```sh
avr org members remove ada@example.com
avr org members remove usr-0123456789abcdef0123456789abcdef --yes
```

**JSON FIELDS**

`name`, `removed`, `role`, `user_id`

**Arguments**

- <code class="cli-arg">MEMBER</code>

**Options**

- <code class="cli-flag">&#x2D;&#x2D;org, -o</code> <code class="cli-value">&lt;TEXT&gt;</code> — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- <code class="cli-flag">-y, &#x2D;&#x2D;yes</code> — Remove without asking.
- <code class="cli-flag">&#x2D;&#x2D;json</code> <code class="cli-value">&lt;TEXT&gt;</code> — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- <code class="cli-flag">-q, &#x2D;&#x2D;jq</code> <code class="cli-value">&lt;TEXT&gt;</code> — Filter --json output through a jq expression.

### `avr org saml`

Configure SAML single sign-on for an organization.

```sh
avr org saml [OPTIONS] COMMAND [ARGS]...
```

#### `avr org saml configure`

Create or replace SAML configuration from IdP metadata (admin only).

```sh
avr org saml configure [OPTIONS] METADATA
```

METADATA is an IdP metadata XML file; pass - to read it from stdin.
Reconfiguring requires the complete metadata document again.

**Examples**

```sh
avr org saml configure idp-metadata.xml
cat idp-metadata.xml | avr org saml configure - --org acme
avr org saml configure idp.xml --email-attribute mail \
    --given-name-attribute firstName --family-name-attribute lastName
```

**JSON FIELDS**

`allow_idp_initiated`, `attr_email`, `attr_family_name`, `attr_given_name`, `attr_groups`, `created_at`, `default_role`, `idp_entity_id`, `idp_slo_url`, `idp_sso_url`, `is_enforced`, `jit_provisioning`, `name_id_format`, `organization_id`, `organization_saml_config_id`, `updated_at`

**Arguments**

- <code class="cli-arg">METADATA</code>

**Options**

- <code class="cli-flag">&#x2D;&#x2D;org, -o</code> <code class="cli-value">&lt;TEXT&gt;</code> — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- <code class="cli-flag">&#x2D;&#x2D;email-attribute, &#x2D;&#x2D;attr-email</code> <code class="cli-value">&lt;TEXT&gt;</code> — IdP attribute carrying the member email. _(default: `email`)_
- <code class="cli-flag">&#x2D;&#x2D;given-name-attribute, &#x2D;&#x2D;attr-given-name</code> <code class="cli-value">&lt;TEXT&gt;</code> — IdP given-name attribute.
- <code class="cli-flag">&#x2D;&#x2D;family-name-attribute, &#x2D;&#x2D;attr-family-name</code> <code class="cli-value">&lt;TEXT&gt;</code> — IdP family-name attribute.
- <code class="cli-flag">&#x2D;&#x2D;groups-attribute, &#x2D;&#x2D;attr-groups</code> <code class="cli-value">&lt;TEXT&gt;</code> — IdP groups attribute.
- <code class="cli-flag">&#x2D;&#x2D;default-role</code> <code class="cli-value">&lt;CHOICE&gt;</code> — Role assigned to JIT-provisioned members. _(choices: `user`, `admin`, `billing_admin` · default: `user`)_
- <code class="cli-flag">&#x2D;&#x2D;jit-provisioning / &#x2D;&#x2D;no-jit-provisioning</code> — Allow SAML to provision new members. _(default: `True`)_
- <code class="cli-flag">&#x2D;&#x2D;allow-idp-initiated / &#x2D;&#x2D;no-allow-idp-initiated</code> — Allow sign-in initiated from the IdP.
- <code class="cli-flag">&#x2D;&#x2D;json</code> <code class="cli-value">&lt;TEXT&gt;</code> — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- <code class="cli-flag">-q, &#x2D;&#x2D;jq</code> <code class="cli-value">&lt;TEXT&gt;</code> — Filter --json output through a jq expression.

#### `avr org saml enforcement`

Enable or disable mandatory SAML sign-in (admin only).

```sh
avr org saml enforcement [OPTIONS] {on|off}
```

Enabling requires a configured SAML connection and at least one verified
company domain.

**Examples**

```sh
avr org saml enforcement on
avr org saml enforcement off --org acme
```

**JSON FIELDS**

`allow_idp_initiated`, `attr_email`, `attr_family_name`, `attr_given_name`, `attr_groups`, `created_at`, `default_role`, `idp_entity_id`, `idp_slo_url`, `idp_sso_url`, `is_enforced`, `jit_provisioning`, `name_id_format`, `organization_id`, `organization_saml_config_id`, `updated_at`

**Arguments**

- <code class="cli-arg">STATE</code> _(choices: `on`, `off`)_

**Options**

- <code class="cli-flag">&#x2D;&#x2D;org, -o</code> <code class="cli-value">&lt;TEXT&gt;</code> — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- <code class="cli-flag">&#x2D;&#x2D;json</code> <code class="cli-value">&lt;TEXT&gt;</code> — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- <code class="cli-flag">-q, &#x2D;&#x2D;jq</code> <code class="cli-value">&lt;TEXT&gt;</code> — Filter --json output through a jq expression.

#### `avr org saml mapping`

List, add and remove SAML group mappings.

```sh
avr org saml mapping [OPTIONS] COMMAND [ARGS]...
```

A mapping lets your identity provider decide who belongs to a group: a
member whose sign-in names the mapped IdP group joins the group at that
sign-in, and keeps the membership for 14 days after the last sign-in that
named it. Nobody joins before signing in again. Members of a group SAML
owns are not added or removed in Avrea, and the group cannot be deleted
while a mapping fills it.

`avr org saml unmapped-groups` lists IdP groups seen at sign-in that no
mapping names yet.

##### `avr org saml mapping add`

Map an IdP group to an Avrea group.

```sh
avr org saml mapping add [OPTIONS] IDP_GROUP
```

IDP_GROUP is the group value exactly as your identity provider sends it
at sign-in, case included. `avr org saml unmapped-groups` lists values
seen at sign-in that have no mapping. An IdP group takes one mapping.

A mapping lets your identity provider decide who belongs to a group: a
member whose sign-in names the mapped IdP group joins the group at that
sign-in, and keeps the membership for 14 days after the last sign-in that
named it. Nobody joins before signing in again. Members of a group SAML
owns are not added or removed in Avrea, and the group cannot be deleted
while a mapping fills it.

The group must be one SAML owns: pass --group GROUP for a group
another mapping already fills, or --new-group NAME --parent GROUP to
create one below the parent, with --label for its label.

GROUP is a group ID (grp-...), the group's path from the root group,
such as Organization/Platform/CI, or the end of a path when only one
group has it, such as Platform/CI.

The result names the group, or the new group's parent, that was
resolved: by path beside its ID when given by name or path, and in
group_path and parent_path with --json '*'. Given by ID, it shows the
ID alone.

Asks first unless --yes is passed. Avrea may ask you to sign in again
first. If the answer is lost, the outcome is unknown: `avr org saml
mapping list` shows whether the mapping exists. A rerun that finds the
IdP group already mapped, or the new group's name taken, says so and
changes nothing.

**Examples**

```sh
avr org saml mapping add engineering --new-group Engineering --parent Organization
avr org saml mapping add eng-oncall --group Organization/Engineering --yes
```

**JSON FIELDS**

`created_at`, `created_by`, `group_id`, `group_path`, `idp_connection_id`, `idp_group`, `mapping_id`, `organization_id`, `parent_id`, `parent_path`, `updated_at`

**Arguments**

- <code class="cli-arg">IDP_GROUP</code>

**Options**

- <code class="cli-flag">&#x2D;&#x2D;org, -o</code> <code class="cli-value">&lt;TEXT&gt;</code> — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- <code class="cli-flag">&#x2D;&#x2D;group</code> <code class="cli-value">&lt;TEXT&gt;</code> — A group SAML owns: a group ID (grp-...), a path, or a name or other end of a path only one group has.
- <code class="cli-flag">&#x2D;&#x2D;new-group</code> <code class="cli-value">&lt;TEXT&gt;</code> — Create a group SAML owns with this name.
- <code class="cli-flag">&#x2D;&#x2D;parent</code> <code class="cli-value">&lt;TEXT&gt;</code> — The new group's parent: a group ID (grp-...), a path, or a name or other end of a path only one group has.
- <code class="cli-flag">&#x2D;&#x2D;label</code> <code class="cli-value">&lt;TEXT&gt;</code> — A short label shown with the new group.
- <code class="cli-flag">-y, &#x2D;&#x2D;yes</code> — Map without asking.
- <code class="cli-flag">&#x2D;&#x2D;json</code> <code class="cli-value">&lt;TEXT&gt;</code> — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- <code class="cli-flag">-q, &#x2D;&#x2D;jq</code> <code class="cli-value">&lt;TEXT&gt;</code> — Filter --json output through a jq expression.

##### `avr org saml mapping list`

List the IdP groups mapped to Avrea groups.

```sh
avr org saml mapping list [OPTIONS]
```

Each mapping names its IdP group and the group it fills, by path and
ID. When the group list cannot be read, groups are shown by ID with a
warning.

**Examples**

```sh
avr org saml mapping list
avr org saml mapping list --json idp_group,group_path
```

**JSON FIELDS**

`created_at`, `created_by`, `group_id`, `group_path`, `idp_connection_id`, `idp_group`, `mapping_id`, `organization_id`, `updated_at`

**Options**

- <code class="cli-flag">&#x2D;&#x2D;org, -o</code> <code class="cli-value">&lt;TEXT&gt;</code> — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- <code class="cli-flag">-L, &#x2D;&#x2D;limit</code> <code class="cli-value">&lt;INTEGER RANGE&gt;</code> — Max mappings to return. _(default: `100`)_
- <code class="cli-flag">&#x2D;&#x2D;json</code> <code class="cli-value">&lt;TEXT&gt;</code> — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- <code class="cli-flag">-q, &#x2D;&#x2D;jq</code> <code class="cli-value">&lt;TEXT&gt;</code> — Filter --json output through a jq expression.

##### `avr org saml mapping remove`

Remove a SAML group mapping.

```sh
avr org saml mapping remove [OPTIONS] MAPPING
```

MAPPING is a mapping ID (sgm-...) or the mapping's IdP group, matched
exactly, case included; a value that is a mapping's ID names that
mapping. The question names the IdP group and group.

Members lose the membership the mapping gave at once, unless another
mapping of the group also names one of their IdP groups. When it is
the group's last mapping, the group becomes an ordinary Avrea group
without members from sign-in, which can be given members and deleted
like any other.

Asks first unless --yes is passed. If the answer is lost, the outcome
is unknown: a removed mapping is no longer listed by `avr org saml
mapping list`.

**Examples**

```sh
avr org saml mapping remove engineering
avr org saml mapping remove sgm-0123456789abcdef0123456789abcdef --yes
```

**JSON FIELDS**

`created_at`, `created_by`, `group_id`, `group_path`, `idp_connection_id`, `idp_group`, `mapping_id`, `organization_id`, `removed`, `updated_at`

**Arguments**

- <code class="cli-arg">MAPPING</code>

**Options**

- <code class="cli-flag">&#x2D;&#x2D;org, -o</code> <code class="cli-value">&lt;TEXT&gt;</code> — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- <code class="cli-flag">-y, &#x2D;&#x2D;yes</code> — Remove without asking.
- <code class="cli-flag">&#x2D;&#x2D;json</code> <code class="cli-value">&lt;TEXT&gt;</code> — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- <code class="cli-flag">-q, &#x2D;&#x2D;jq</code> <code class="cli-value">&lt;TEXT&gt;</code> — Filter --json output through a jq expression.

#### `avr org saml remove`

Remove the organization's SAML configuration (admin only).

```sh
avr org saml remove [OPTIONS]
```

Pass --yes to skip the confirmation prompt (required when prompts are
disabled for automation).

The API refuses while SAML group mappings exist. `avr org saml mapping
list` lists them and `avr org saml mapping remove` removes them;
removing a group's last mapping hands the group to Avrea.

**Options**

- <code class="cli-flag">&#x2D;&#x2D;org, -o</code> <code class="cli-value">&lt;TEXT&gt;</code> — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- <code class="cli-flag">&#x2D;&#x2D;yes, -y</code> — Skip confirmation prompt.

#### `avr org saml show`

Show the current SAML configuration (admin only).

```sh
avr org saml show [OPTIONS]
```

**JSON FIELDS**

`allow_idp_initiated`, `attr_email`, `attr_family_name`, `attr_given_name`, `attr_groups`, `created_at`, `default_role`, `idp_entity_id`, `idp_slo_url`, `idp_sso_url`, `is_enforced`, `jit_provisioning`, `name_id_format`, `organization_id`, `organization_saml_config_id`, `updated_at`

**Options**

- <code class="cli-flag">&#x2D;&#x2D;org, -o</code> <code class="cli-value">&lt;TEXT&gt;</code> — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- <code class="cli-flag">&#x2D;&#x2D;json</code> <code class="cli-value">&lt;TEXT&gt;</code> — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- <code class="cli-flag">-q, &#x2D;&#x2D;jq</code> <code class="cli-value">&lt;TEXT&gt;</code> — Filter --json output through a jq expression.

#### `avr org saml sp-metadata`

Print Avrea's SAML service-provider metadata XML.

```sh
avr org saml sp-metadata [OPTIONS]
```

Redirect stdout to a file for import into your identity provider.

**Examples**

```sh
avr org saml sp-metadata > avrea-sp.xml
avr org saml sp-metadata --org acme
```

**Options**

- <code class="cli-flag">&#x2D;&#x2D;org, -o</code> <code class="cli-value">&lt;TEXT&gt;</code> — Organization ID or slug. Uses default org if not specified (see: avr config set org).

#### `avr org saml test`

Test the SAML connection in a browser (admin only).

```sh
avr org saml test [OPTIONS]
```

The test performs a real IdP sign-in and displays the parsed assertion
without creating a new Avrea session.

**Examples**

```sh
avr org saml test
avr org saml test --org acme --no-browser
```

**Options**

- <code class="cli-flag">&#x2D;&#x2D;org, -o</code> <code class="cli-value">&lt;TEXT&gt;</code> — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- <code class="cli-flag">&#x2D;&#x2D;no-browser</code> — Print the test URL without opening a browser.

#### `avr org saml unmapped-groups`

List IdP groups seen at sign-in that no mapping names.

```sh
avr org saml unmapped-groups [OPTIONS]
```

Your identity provider names a member's groups at each sign-in. A value
no mapping names is listed here, newest first, for 90 days after a
sign-in last named it, or until a mapping takes it; only the most
recently seen values are kept. `avr org saml mapping add IDP_GROUP`
maps one.

**Examples**

```sh
avr org saml unmapped-groups
avr org saml unmapped-groups --json idp_group --jq '.[].idp_group'
```

**JSON FIELDS**

`first_seen_at`, `idp_group`, `last_seen_at`

**Options**

- <code class="cli-flag">&#x2D;&#x2D;org, -o</code> <code class="cli-value">&lt;TEXT&gt;</code> — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- <code class="cli-flag">-L, &#x2D;&#x2D;limit</code> <code class="cli-value">&lt;INTEGER RANGE&gt;</code> — Max IdP groups to return. _(default: `100`)_
- <code class="cli-flag">&#x2D;&#x2D;json</code> <code class="cli-value">&lt;TEXT&gt;</code> — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- <code class="cli-flag">-q, &#x2D;&#x2D;jq</code> <code class="cli-value">&lt;TEXT&gt;</code> — Filter --json output through a jq expression.
