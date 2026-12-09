---
title: avr group
description: "Build and manage the organization's group tree."
---

Build and manage the organization's group tree.

```sh
avr group [OPTIONS] COMMAND [ARGS]...
```

Groups hold members, service tokens, vCPU limits and grants of access
to resources. Organization members manage them while signed in (avr
auth device-login or avr auth login); a personal access token or
service token cannot. What you may change depends on the groups you
administer: `avr org governance` shows it.

## Subcommands

### `avr group admin`

List, add and remove a group's administrators.

```sh
avr group admin [OPTIONS] COMMAND [ARGS]...
```

An administrator of a group administers it and every group below it,
so a group's administrators include those of the groups above it.

A change names each MEMBER by user ID (usr-...), @me for yourself, or an
email address the member verified. Display names are not accepted:
members choose them, so one can match the wrong person. `avr auth
status` shows your user ID.

#### `avr group admin add`

Add administrators to a group.

```sh
avr group admin add [OPTIONS] GROUP [MEMBER]...
```

GROUP is a group ID (grp-...), the group's path from the root group,
such as Organization/Platform/CI, or the end of a path when only one
group has it, such as Platform/CI.

The result names the group that was resolved. Given by name or path, it
shows the group's path beside its ID, and --json '*' holds the path in
group_path beside group_id. Given by ID, it shows the ID alone.

Name each MEMBER by user ID (usr-...), @me or a verified email address,
as arguments or one per line with --file, where a line starting with #
is a comment unless it is an email address, such as #ops@example.com.
The command sends them all in one change and reports each member's
result. The API limits how many members one change takes and refuses a
larger change whole; split the list then.
Each becomes a member of the group too. A member who is already a
direct administrator counts as done, so a rerun is safe.
Lists the members and asks first unless --yes is passed; reading
members from standard input (--file -) needs --yes.

**Examples**

```sh
avr group admin add Platform/CI ada@example.com
avr group admin add Platform/CI usr-0123456789abcdef0123456789abcdef --yes
avr group admin add Platform/CI --file admins.txt
```

**JSON FIELDS**

`action`, `detail`, `group_id`, `group_path`, `member`, `status`, `user_id`

**Arguments**

- <code class="cli-arg">GROUP</code>
- <code class="cli-arg">[MEMBER...]</code>

**Options**

- <code class="cli-flag">&#x2D;&#x2D;org, -o</code> <code class="cli-value">&lt;TEXT&gt;</code> — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- <code class="cli-flag">&#x2D;&#x2D;file</code> <code class="cli-value">&lt;TEXT&gt;</code> — Read members from a file, one per line; - reads standard input.
- <code class="cli-flag">-y, &#x2D;&#x2D;yes</code> — Add without asking.
- <code class="cli-flag">&#x2D;&#x2D;json</code> <code class="cli-value">&lt;TEXT&gt;</code> — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- <code class="cli-flag">-q, &#x2D;&#x2D;jq</code> <code class="cli-value">&lt;TEXT&gt;</code> — Filter --json output through a jq expression.

#### `avr group admin list`

List a group's administrators, direct and inherited.

```sh
avr group admin list [OPTIONS] GROUP
```

GROUP is a group ID (grp-...), the group's path from the root group,
such as Organization/Platform/CI, or the end of a path when only one
group has it, such as Platform/CI.

Each row names the group whose administrator grant gives the authority,
by path and ID: the group itself, or a group above it for an inherited
administrator. Each person is listed once, with the topmost group that
grants them the role, so a direct grant on this group does not show
beside one from a group above. Any member of the organization may read
the list, to find whom to ask for access.

While the group or a group above it is suspended, the list shows the
administrators who can lift the suspension: those of the nearest active
group above the suspended one.

**Examples**

```sh
avr group admin list Platform/CI
avr group admin list Platform/CI --json user_id,granting_group_path,inherited
```

**JSON FIELDS**

`avatar_url`, `granting_group_id`, `granting_group_path`, `inherited`, `name`, `user_id`

**Arguments**

- <code class="cli-arg">GROUP</code>

**Options**

- <code class="cli-flag">&#x2D;&#x2D;org, -o</code> <code class="cli-value">&lt;TEXT&gt;</code> — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- <code class="cli-flag">&#x2D;&#x2D;json</code> <code class="cli-value">&lt;TEXT&gt;</code> — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- <code class="cli-flag">-q, &#x2D;&#x2D;jq</code> <code class="cli-value">&lt;TEXT&gt;</code> — Filter --json output through a jq expression.

#### `avr group admin remove`

Remove administrators from a group.

```sh
avr group admin remove [OPTIONS] GROUP [MEMBER]...
```

GROUP is a group ID (grp-...), the group's path from the root group,
such as Organization/Platform/CI, or the end of a path when only one
group has it, such as Platform/CI.

The result names the group that was resolved. Given by name or path, it
shows the group's path beside its ID, and --json '*' holds the path in
group_path beside group_id. Given by ID, it shows the ID alone.

Name each MEMBER by user ID (usr-...), @me or a verified email address,
as arguments or one per line with --file, where a line starting with #
is a comment unless it is an email address, such as #ops@example.com.
The command sends them all in one change and reports each member's
result. The API limits how many members one change takes and refuses a
larger change whole; split the list then.
Removing takes away the direct administrator role only: the person
stays a member of the group, and authority inherited from a group above
it remains, which the result notes and `avr group admin list` shows. A
member who is not a direct administrator counts as done, so a rerun is
safe.
Lists the members and asks first unless --yes is passed; reading
members from standard input (--file -) needs --yes.

**Examples**

```sh
avr group admin remove Platform/CI ada@example.com
avr group admin remove Platform/CI usr-0123456789abcdef0123456789abcdef --yes
avr group admin remove Platform/CI --file admins.txt
```

**JSON FIELDS**

`action`, `detail`, `group_id`, `group_path`, `member`, `status`, `user_id`

**Arguments**

- <code class="cli-arg">GROUP</code>
- <code class="cli-arg">[MEMBER...]</code>

**Options**

- <code class="cli-flag">&#x2D;&#x2D;org, -o</code> <code class="cli-value">&lt;TEXT&gt;</code> — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- <code class="cli-flag">&#x2D;&#x2D;file</code> <code class="cli-value">&lt;TEXT&gt;</code> — Read members from a file, one per line; - reads standard input.
- <code class="cli-flag">-y, &#x2D;&#x2D;yes</code> — Remove without asking.
- <code class="cli-flag">&#x2D;&#x2D;json</code> <code class="cli-value">&lt;TEXT&gt;</code> — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- <code class="cli-flag">-q, &#x2D;&#x2D;jq</code> <code class="cli-value">&lt;TEXT&gt;</code> — Filter --json output through a jq expression.

### `avr group create`

Create a group below a parent group.

```sh
avr group create [OPTIONS] NAME
```

NAME is the new group's name, unique below its parent. --parent names
the parent like GROUP in other group commands; the root group,
Organization unless renamed, takes groups at the top of the tree.

The result names the parent that was resolved. When --parent gave a
name or path it shows the parent's path and the new group's path, and
--json '*' holds them in parent_path, beside parent_id, and in path;
group_id is the new group.

Each create sends an idempotency key, printed to standard error before
the request. If the response is lost, rerun the same command with
--idempotency-key KEY: it returns the group that create made instead of
making a second one. A key belongs to one parent, name and label.

**Examples**

```sh
avr group create Platform --parent Organization
avr group create CI --parent Organization/Platform --label runners
```

**JSON FIELDS**

`created_at`, `display_name`, `group_id`, `idempotency_key`, `label`, `member_count`, `ownership`, `parent_id`, `parent_path`, `path`, `soft_deleted_at`, `state`, `suspension_reason`, `updated_at`

**Arguments**

- <code class="cli-arg">NAME</code>

**Options**

- <code class="cli-flag">&#x2D;&#x2D;org, -o</code> <code class="cli-value">&lt;TEXT&gt;</code> — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- <code class="cli-flag">&#x2D;&#x2D;parent</code> <code class="cli-value">&lt;TEXT&gt;</code> — The parent group: a group ID (grp-...), a path, or a name or other end of a path only one group has. _(required)_
- <code class="cli-flag">&#x2D;&#x2D;label</code> <code class="cli-value">&lt;TEXT&gt;</code> — A short label shown with the group.
- <code class="cli-flag">&#x2D;&#x2D;idempotency-key</code> <code class="cli-value">&lt;UUID&gt;</code> — Resume an earlier create with the key it printed.
- <code class="cli-flag">&#x2D;&#x2D;json</code> <code class="cli-value">&lt;TEXT&gt;</code> — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- <code class="cli-flag">-q, &#x2D;&#x2D;jq</code> <code class="cli-value">&lt;TEXT&gt;</code> — Filter --json output through a jq expression.

### `avr group delete`

Delete an empty group.

```sh
avr group delete [OPTIONS] GROUP
```

GROUP is a group ID (grp-...), the group's path from the root group,
such as Organization/Platform/CI, or the end of a path when only one
group has it, such as Platform/CI.

Asks first unless --yes is passed. A group that still has subgroups,
members, a service token that is not revoked or expired, VMs its
service tokens created, a vCPU limit, suspended members or workflows
whose jobs are charged to it is not deleted. The error names each vCPU
limit, suspended member and workflow in a repository you can read, at
most 100 workflows at a time and counting the rest, with the command
that clears it: `avr group limit clear`, `avr group suspension clear`
or `avr workflow group clear`. A group its SAML group
mappings own can be deleted once `avr org saml mapping remove` has
removed them; `avr org saml mapping list` shows them. The command
clears none of these itself.

Deleting a group also removes the resource access it grants, and stops
charging it for workflows of repositories that are no longer installed.

**Examples**

```sh
avr group delete Platform/CI
avr group delete grp-0123456789abcdef0123456789abcdef --yes
```

**JSON FIELDS**

`deleted`, `group_id`, `path`

**Arguments**

- <code class="cli-arg">GROUP</code>

**Options**

- <code class="cli-flag">&#x2D;&#x2D;org, -o</code> <code class="cli-value">&lt;TEXT&gt;</code> — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- <code class="cli-flag">-y, &#x2D;&#x2D;yes</code> — Delete without asking.
- <code class="cli-flag">&#x2D;&#x2D;json</code> <code class="cli-value">&lt;TEXT&gt;</code> — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- <code class="cli-flag">-q, &#x2D;&#x2D;jq</code> <code class="cli-value">&lt;TEXT&gt;</code> — Filter --json output through a jq expression.

### `avr group edit`

Rename a group or change its label.

```sh
avr group edit [OPTIONS] GROUP
```

GROUP is a group ID (grp-...), the group's path from the root group,
such as Organization/Platform/CI, or the end of a path when only one
group has it, such as Platform/CI.

The result names the group that was resolved. Given by name or path, it
shows the group's path after the edit, built from its parents as read
before it, and --json '*' holds that in path beside group_id.

Only the options you pass change; --label '' clears the label.

**Examples**

```sh
avr group edit Platform/CI --name Builds
avr group edit Platform/CI --label ''
```

**JSON FIELDS**

`created_at`, `display_name`, `group_id`, `label`, `member_count`, `ownership`, `parent_id`, `path`, `soft_deleted_at`, `state`, `suspension_reason`, `updated_at`

**Arguments**

- <code class="cli-arg">GROUP</code>

**Options**

- <code class="cli-flag">&#x2D;&#x2D;org, -o</code> <code class="cli-value">&lt;TEXT&gt;</code> — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- <code class="cli-flag">&#x2D;&#x2D;name</code> <code class="cli-value">&lt;TEXT&gt;</code> — The group's new name.
- <code class="cli-flag">&#x2D;&#x2D;label</code> <code class="cli-value">&lt;TEXT&gt;</code> — The group's new label; an empty value clears it.
- <code class="cli-flag">&#x2D;&#x2D;json</code> <code class="cli-value">&lt;TEXT&gt;</code> — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- <code class="cli-flag">-q, &#x2D;&#x2D;jq</code> <code class="cli-value">&lt;TEXT&gt;</code> — Filter --json output through a jq expression.

### `avr group grant`

List, add and remove a group's resource grants.

```sh
avr group grant [OPTIONS] COMMAND [ARGS]...
```

A grant gives a group's members, and the members of its subgroups, a
level of access to one object or to every object of a type: read, write
or admin on VMs and on repositories hosted by Avrea, read on
installations and organization firewall rules. Access to a repository
on a code host follows the code host, not a grant.

You can grant only access you hold yourself. A group's grants do not
list everyone with access: organization administrators and a VM's
creator reach objects without one, and the group's members also have
the grants of its parent groups. `avr org members access MEMBER`
explains what a member can reach and why.

#### `avr group grant add`

Grant a group access to resources.

```sh
avr group grant add [OPTIONS] GROUP
```

GROUP is a group ID (grp-...), the group's path from the root group,
such as Organization/Platform/CI, or the end of a path when only one
group has it, such as Platform/CI.

Name a VM or a repository hosted by Avrea with its level after a
colon: read, write or admin. A VM needs its level; a repository
without one is granted at read. Installations and organization
firewall rules take read only. A type-wide option grants every object
of the type, including later ones, at the level it is given;
--all-firewall-rules grants read. The API refuses a level a type does
not take, and never grants above the access you hold yourself.

The command sends every grant in one change and reports each one's
result. A grant the group already holds on the same object is replaced
at the new level, and one already at that level counts as done. When
two people change the same grant, the last one wins, so a rerun also
replaces a level someone else set in between.

Without --yes the command reads the group's grants first, then lists
the changes and asks when one lowers a level, or gives admin or a
type-wide level the group does not already hold. A grant already at
its level does not ask and is still sent.

**Examples**

```sh
avr group grant add Platform/CI --vm cvm-0123456789abcdef0123456789abcdef:write
avr group grant add Platform/CI --repo tools --repo deploy:write
avr group grant add Platform --all-vms read --all-firewall-rules --yes
```

**JSON FIELDS**

`access_level`, `action`, `detail`, `group_id`, `group_path`, `outcome`, `previous_level`, `resource`, `resource_id`, `resource_type`, `status`

**Arguments**

- <code class="cli-arg">GROUP</code>

**Options**

- <code class="cli-flag">&#x2D;&#x2D;org, -o</code> <code class="cli-value">&lt;TEXT&gt;</code> — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- <code class="cli-flag">-R, &#x2D;&#x2D;repo</code> <code class="cli-value">&lt;TEXT&gt;</code> — Grant access to one repository hosted by Avrea, by name or ID (rep-xxx), at read or the level after a colon. Repeatable. _(repeatable)_
- <code class="cli-flag">&#x2D;&#x2D;all-repos</code> <code class="cli-value">&lt;CHOICE&gt;</code> — Grant access to every repository hosted by Avrea, including later ones, at this level. _(choices: `read`, `write`, `admin`)_
- <code class="cli-flag">&#x2D;&#x2D;vm</code> <code class="cli-value">&lt;TEXT&gt;</code> — Grant access to one VM, by ID (cvm-xxx), at the level after a colon. Repeatable. _(repeatable)_
- <code class="cli-flag">&#x2D;&#x2D;all-vms</code> <code class="cli-value">&lt;CHOICE&gt;</code> — Grant access to every VM, including later ones, at this level. _(choices: `read`, `write`, `admin`)_
- <code class="cli-flag">&#x2D;&#x2D;installation</code> <code class="cli-value">&lt;TEXT&gt;</code> — Grant read access to one installation, by name or ID (ins-xxx). Repeatable. _(repeatable)_
- <code class="cli-flag">&#x2D;&#x2D;all-installations</code> <code class="cli-value">&lt;CHOICE&gt;</code> — Grant access to every installation, including later ones, at this level. _(choices: `read`)_
- <code class="cli-flag">&#x2D;&#x2D;firewall-rule</code> <code class="cli-value">&lt;TEXT&gt;</code> — Grant read access to one organization egress firewall rule, by ID (efr-xxx). Repeatable. _(repeatable)_
- <code class="cli-flag">&#x2D;&#x2D;all-firewall-rules</code> — Grant read access to every organization egress firewall rule, including later ones.
- <code class="cli-flag">-y, &#x2D;&#x2D;yes</code> — Change grants without asking.
- <code class="cli-flag">&#x2D;&#x2D;json</code> <code class="cli-value">&lt;TEXT&gt;</code> — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- <code class="cli-flag">-q, &#x2D;&#x2D;jq</code> <code class="cli-value">&lt;TEXT&gt;</code> — Filter --json output through a jq expression.

#### `avr group grant list`

List the grants a group holds, or the grants on one object.

```sh
avr group grant list [OPTIONS] [GROUP]
```

GROUP is a group ID (grp-...), the group's path from the root group,
such as Organization/Platform/CI, or the end of a path when only one
group has it, such as Platform/CI.

Pass GROUP for the grants the group holds itself, or one object option
for the grants on that object together with the grants on every object
of its type. Name a repository hosted by Avrea or an installation by
name or ID, a VM or a firewall rule by ID.

You see the grants of the groups you manage. An organization
administrator sees them all, including the selections of personal
access tokens and service tokens, which the token commands change.

**Examples**

```sh
avr group grant list Platform/CI
avr group grant list --vm cvm-0123456789abcdef0123456789abcdef
avr group grant list Platform/CI --json resource_type,resource_id,access_level
```

**JSON FIELDS**

`access_level`, `api_key_id`, `created_at`, `grant_id`, `granted_by`, `group_id`, `group_path`, `principal_type`, `resource_id`, `resource_type`, `updated_at`

**Arguments**

- <code class="cli-arg">[GROUP]</code>

**Options**

- <code class="cli-flag">&#x2D;&#x2D;org, -o</code> <code class="cli-value">&lt;TEXT&gt;</code> — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- <code class="cli-flag">-R, &#x2D;&#x2D;repo</code> <code class="cli-value">&lt;TEXT&gt;</code> — List the grants that apply to one repository hosted by Avrea, by name or ID (rep-xxx).
- <code class="cli-flag">&#x2D;&#x2D;vm</code> <code class="cli-value">&lt;TEXT&gt;</code> — List the grants that apply to one VM, by ID (cvm-xxx).
- <code class="cli-flag">&#x2D;&#x2D;installation</code> <code class="cli-value">&lt;TEXT&gt;</code> — List the grants that apply to one installation, by name or ID (ins-xxx).
- <code class="cli-flag">&#x2D;&#x2D;firewall-rule</code> <code class="cli-value">&lt;TEXT&gt;</code> — List the grants that apply to one organization egress firewall rule, by ID (efr-xxx).
- <code class="cli-flag">-L, &#x2D;&#x2D;limit</code> <code class="cli-value">&lt;INTEGER RANGE&gt;</code> — Max grants to return. _(default: `100`)_
- <code class="cli-flag">&#x2D;&#x2D;json</code> <code class="cli-value">&lt;TEXT&gt;</code> — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- <code class="cli-flag">-q, &#x2D;&#x2D;jq</code> <code class="cli-value">&lt;TEXT&gt;</code> — Filter --json output through a jq expression.

#### `avr group grant remove`

Remove a group's grants.

```sh
avr group grant remove [OPTIONS] GROUP
```

GROUP is a group ID (grp-...), the group's path from the root group,
such as Organization/Platform/CI, or the end of a path when only one
group has it, such as Platform/CI.

Name each object as `avr group grant add` does, without a level. A
type-wide option removes the grant on every object of the type and
leaves the grants on single objects. A grant on an object that is gone
is removed by the object's ID, which `avr group grant list` shows.

Lists the grants and asks first unless --yes is passed. The command
removes them in one change and reports each one's result. Removing a
grant the group does not hold counts as done; its members may still
have the access through a type-wide grant or a parent group.

**Examples**

```sh
avr group grant remove Platform/CI --repo tools
avr group grant remove Platform --all-vms --yes
```

**JSON FIELDS**

`access_level`, `action`, `detail`, `group_id`, `group_path`, `outcome`, `previous_level`, `resource`, `resource_id`, `resource_type`, `status`

**Arguments**

- <code class="cli-arg">GROUP</code>

**Options**

- <code class="cli-flag">&#x2D;&#x2D;org, -o</code> <code class="cli-value">&lt;TEXT&gt;</code> — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- <code class="cli-flag">-R, &#x2D;&#x2D;repo</code> <code class="cli-value">&lt;TEXT&gt;</code> — Remove the grant on one repository hosted by Avrea, by name or ID (rep-xxx). Repeatable. _(repeatable)_
- <code class="cli-flag">&#x2D;&#x2D;all-repos</code> — Remove the grant on every repository hosted by Avrea; grants on single ones stay.
- <code class="cli-flag">&#x2D;&#x2D;vm</code> <code class="cli-value">&lt;TEXT&gt;</code> — Remove the grant on one VM, by ID (cvm-xxx). Repeatable. _(repeatable)_
- <code class="cli-flag">&#x2D;&#x2D;all-vms</code> — Remove the grant on every VM; grants on single ones stay.
- <code class="cli-flag">&#x2D;&#x2D;installation</code> <code class="cli-value">&lt;TEXT&gt;</code> — Remove the grant on one installation, by name or ID (ins-xxx). Repeatable. _(repeatable)_
- <code class="cli-flag">&#x2D;&#x2D;all-installations</code> — Remove the grant on every installation; grants on single ones stay.
- <code class="cli-flag">&#x2D;&#x2D;firewall-rule</code> <code class="cli-value">&lt;TEXT&gt;</code> — Remove the grant on one organization egress firewall rule, by ID (efr-xxx). Repeatable. _(repeatable)_
- <code class="cli-flag">&#x2D;&#x2D;all-firewall-rules</code> — Remove the grant on every organization egress firewall rule; grants on single ones stay.
- <code class="cli-flag">-y, &#x2D;&#x2D;yes</code> — Remove without asking.
- <code class="cli-flag">&#x2D;&#x2D;json</code> <code class="cli-value">&lt;TEXT&gt;</code> — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- <code class="cli-flag">-q, &#x2D;&#x2D;jq</code> <code class="cli-value">&lt;TEXT&gt;</code> — Filter --json output through a jq expression.

### `avr group limit`

Show, set and clear a group's vCPU limit.

```sh
avr group limit [OPTIONS] COMMAND [ARGS]...
```

A group's vCPU limit caps the vCPU that the group and its subgroups use
at once. Limits on parent groups apply too: a job starts only when it
fits under every limit on its group's path, counting what the other
groups below each one already use.

#### `avr group limit clear`

Remove a group's own vCPU limit.

```sh
avr group limit clear [OPTIONS] GROUP
```

GROUP is a group ID (grp-...), the group's path from the root group,
such as Organization/Platform/CI, or the end of a path when only one
group has it, such as Platform/CI.

The result names the group that was resolved. Given by name or path, it
shows the group's path beside its ID, and --json '*' holds the path in
group_path beside group_id. Given by ID, it shows the ID alone.

Asks first unless --yes is passed. Limits on parent groups still apply.

**Examples**

```sh
avr group limit clear Platform/CI --yes
```

**JSON FIELDS**

`cleared`, `group_id`, `group_path`, `limit_key`

**Arguments**

- <code class="cli-arg">GROUP</code>

**Options**

- <code class="cli-flag">&#x2D;&#x2D;org, -o</code> <code class="cli-value">&lt;TEXT&gt;</code> — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- <code class="cli-flag">-y, &#x2D;&#x2D;yes</code> — Clear without asking.
- <code class="cli-flag">&#x2D;&#x2D;json</code> <code class="cli-value">&lt;TEXT&gt;</code> — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- <code class="cli-flag">-q, &#x2D;&#x2D;jq</code> <code class="cli-value">&lt;TEXT&gt;</code> — Filter --json output through a jq expression.

#### `avr group limit list`

Show the limits that apply to a group, its own and inherited.

```sh
avr group limit list [OPTIONS] GROUP
```

GROUP is a group ID (grp-...), the group's path from the root group,
such as Organization/Platform/CI, or the end of a path when only one
group has it, such as Platform/CI.

**Examples**

```sh
avr group limit list Platform/CI
```

**JSON FIELDS**

`group_id`, `inherited`, `kind`, `limit_key`, `limit_type`, `period`, `timezone`, `value`

**Arguments**

- <code class="cli-arg">GROUP</code>

**Options**

- <code class="cli-flag">&#x2D;&#x2D;org, -o</code> <code class="cli-value">&lt;TEXT&gt;</code> — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- <code class="cli-flag">&#x2D;&#x2D;json</code> <code class="cli-value">&lt;TEXT&gt;</code> — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- <code class="cli-flag">-q, &#x2D;&#x2D;jq</code> <code class="cli-value">&lt;TEXT&gt;</code> — Filter --json output through a jq expression.

#### `avr group limit set`

Set a group's own vCPU limit.

```sh
avr group limit set [OPTIONS] GROUP
```

GROUP is a group ID (grp-...), the group's path from the root group,
such as Organization/Platform/CI, or the end of a path when only one
group has it, such as Platform/CI.

The result names the group that was resolved. Given by name or path, it
shows the group's path beside its ID, and --json '*' holds the path in
group_path beside group_id. Given by ID, it shows the ID alone.

Asks first unless --yes is passed or the change raises or keeps the
group's own limit: a first limit or a lower one can make new jobs wait.
Running jobs keep running.

**Examples**

```sh
avr group limit set Platform/CI --max-vcpu 64
```

**JSON FIELDS**

`group_id`, `group_path`, `inherited`, `kind`, `limit_key`, `limit_type`, `period`, `previous_value`, `timezone`, `value`

**Arguments**

- <code class="cli-arg">GROUP</code>

**Options**

- <code class="cli-flag">&#x2D;&#x2D;org, -o</code> <code class="cli-value">&lt;TEXT&gt;</code> — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- <code class="cli-flag">&#x2D;&#x2D;max-vcpu</code> <code class="cli-value">&lt;INTEGER&gt;</code> — The most vCPU the group and its subgroups may use at once. _(required)_
- <code class="cli-flag">-y, &#x2D;&#x2D;yes</code> — Set the limit without asking.
- <code class="cli-flag">&#x2D;&#x2D;json</code> <code class="cli-value">&lt;TEXT&gt;</code> — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- <code class="cli-flag">-q, &#x2D;&#x2D;jq</code> <code class="cli-value">&lt;TEXT&gt;</code> — Filter --json output through a jq expression.

### `avr group list`

List the organization's groups by path.

```sh
avr group list [OPTIONS]
```

A group's path is the display names from the root group down, joined
with /, such as Organization/Platform/CI; a parent is listed before its
children. Pass a group's ID or path to --group when you create or list
service tokens.

**Examples**

```sh
avr group list
avr group list --json group_id,path --jq '.[].path'
```

**JSON FIELDS**

`created_at`, `display_name`, `group_id`, `label`, `member_count`, `ownership`, `parent_id`, `path`, `soft_deleted_at`, `state`, `suspension_reason`, `updated_at`

**Options**

- <code class="cli-flag">&#x2D;&#x2D;org, -o</code> <code class="cli-value">&lt;TEXT&gt;</code> — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- <code class="cli-flag">-L, &#x2D;&#x2D;limit</code> <code class="cli-value">&lt;INTEGER RANGE&gt;</code> — Max groups to return. _(default: `50`)_
- <code class="cli-flag">&#x2D;&#x2D;json</code> <code class="cli-value">&lt;TEXT&gt;</code> — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- <code class="cli-flag">-q, &#x2D;&#x2D;jq</code> <code class="cli-value">&lt;TEXT&gt;</code> — Filter --json output through a jq expression.

### `avr group member`

List, add and remove a group's members.

```sh
avr group member [OPTIONS] COMMAND [ARGS]...
```

A change names each MEMBER by user ID (usr-...), @me for yourself, or an
email address the member verified. Display names are not accepted:
members choose them, so one can match the wrong person. `avr auth
status` shows your user ID.

#### `avr group member add`

Add members to a group.

```sh
avr group member add [OPTIONS] GROUP [MEMBER]...
```

GROUP is a group ID (grp-...), the group's path from the root group,
such as Organization/Platform/CI, or the end of a path when only one
group has it, such as Platform/CI.

The result names the group that was resolved. Given by name or path, it
shows the group's path beside its ID, and --json '*' holds the path in
group_path beside group_id. Given by ID, it shows the ID alone.

Name each MEMBER by user ID (usr-...), @me or a verified email address,
as arguments or one per line with --file, where a line starting with #
is a comment unless it is an email address, such as #ops@example.com.
The command adds them all in one change, up to 250, and reports
each member's result; a member already in the state asked for counts
as done, so a rerun is safe.

**Examples**

```sh
avr group member add Platform/CI @me
avr group member add Platform/CI usr-0123456789abcdef0123456789abcdef
avr group member add Platform/CI --file members.txt
```

**JSON FIELDS**

`action`, `detail`, `group_id`, `group_path`, `member`, `status`, `user_id`

**Arguments**

- <code class="cli-arg">GROUP</code>
- <code class="cli-arg">[MEMBER...]</code>

**Options**

- <code class="cli-flag">&#x2D;&#x2D;org, -o</code> <code class="cli-value">&lt;TEXT&gt;</code> — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- <code class="cli-flag">&#x2D;&#x2D;file</code> <code class="cli-value">&lt;TEXT&gt;</code> — Read members from a file, one per line; - reads standard input.
- <code class="cli-flag">&#x2D;&#x2D;json</code> <code class="cli-value">&lt;TEXT&gt;</code> — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- <code class="cli-flag">-q, &#x2D;&#x2D;jq</code> <code class="cli-value">&lt;TEXT&gt;</code> — Filter --json output through a jq expression.

#### `avr group member list`

List a group's direct members.

```sh
avr group member list [OPTIONS] GROUP
```

GROUP is a group ID (grp-...), the group's path from the root group,
such as Organization/Platform/CI, or the end of a path when only one
group has it, such as Platform/CI.

Members of subgroups are listed with the subgroup.

**Examples**

```sh
avr group member list Platform/CI
avr group member list Platform/CI -L 1000 --json user_id,email
```

**JSON FIELDS**

`added_at`, `email`, `name`, `source`, `stale_sources`, `user_id`

**Arguments**

- <code class="cli-arg">GROUP</code>

**Options**

- <code class="cli-flag">&#x2D;&#x2D;org, -o</code> <code class="cli-value">&lt;TEXT&gt;</code> — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- <code class="cli-flag">-L, &#x2D;&#x2D;limit</code> <code class="cli-value">&lt;INTEGER RANGE&gt;</code> — Max members to return. _(default: `100`)_
- <code class="cli-flag">&#x2D;&#x2D;json</code> <code class="cli-value">&lt;TEXT&gt;</code> — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- <code class="cli-flag">-q, &#x2D;&#x2D;jq</code> <code class="cli-value">&lt;TEXT&gt;</code> — Filter --json output through a jq expression.

#### `avr group member remove`

Remove members from a group.

```sh
avr group member remove [OPTIONS] GROUP [MEMBER]...
```

GROUP is a group ID (grp-...), the group's path from the root group,
such as Organization/Platform/CI, or the end of a path when only one
group has it, such as Platform/CI.

The result names the group that was resolved. Given by name or path, it
shows the group's path beside its ID, and --json '*' holds the path in
group_path beside group_id. Given by ID, it shows the ID alone.

Name each MEMBER by user ID (usr-...), @me or a verified email address,
as arguments or one per line with --file, where a line starting with #
is a comment unless it is an email address, such as #ops@example.com.
The command removes them all in one change, up to 250, and reports
each member's result; a member already in the state asked for counts
as done, so a rerun is safe.
Lists the members and asks first unless --yes is passed; reading
members from standard input (--file -) needs --yes.

**Examples**

```sh
avr group member remove Platform/CI @me
avr group member remove Platform/CI usr-0123456789abcdef0123456789abcdef
avr group member remove Platform/CI --file members.txt
```

**JSON FIELDS**

`action`, `detail`, `group_id`, `group_path`, `member`, `status`, `user_id`

**Arguments**

- <code class="cli-arg">GROUP</code>
- <code class="cli-arg">[MEMBER...]</code>

**Options**

- <code class="cli-flag">&#x2D;&#x2D;org, -o</code> <code class="cli-value">&lt;TEXT&gt;</code> — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- <code class="cli-flag">&#x2D;&#x2D;file</code> <code class="cli-value">&lt;TEXT&gt;</code> — Read members from a file, one per line; - reads standard input.
- <code class="cli-flag">-y, &#x2D;&#x2D;yes</code> — Remove without asking.
- <code class="cli-flag">&#x2D;&#x2D;json</code> <code class="cli-value">&lt;TEXT&gt;</code> — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- <code class="cli-flag">-q, &#x2D;&#x2D;jq</code> <code class="cli-value">&lt;TEXT&gt;</code> — Filter --json output through a jq expression.

### `avr group resume`

Lift a group's suspension.

```sh
avr group resume [OPTIONS] GROUP
```

GROUP is a group ID (grp-...), the group's path from the root group,
such as Organization/Platform/CI, or the end of a path when only one
group has it, such as Platform/CI.

The result names the group that was resolved. Given by name or path, it
shows the group's path beside its ID, and --json '*' holds the path in
group_path beside group_id. Given by ID, it shows the ID alone.

Reads the group first: a group that is not suspended is left alone and
counts as done. Otherwise asks first unless --yes is passed. Resuming
lifts the group's own suspension; a suspended group above it still
applies. `avr group admin list` shows who can lift a suspension.

**Examples**

```sh
avr group resume Platform/CI
avr group resume grp-0123456789abcdef0123456789abcdef --yes
```

**JSON FIELDS**

`group_id`, `group_path`, `previous_state`, `resumed`

**Arguments**

- <code class="cli-arg">GROUP</code>

**Options**

- <code class="cli-flag">&#x2D;&#x2D;org, -o</code> <code class="cli-value">&lt;TEXT&gt;</code> — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- <code class="cli-flag">-y, &#x2D;&#x2D;yes</code> — Resume without asking.
- <code class="cli-flag">&#x2D;&#x2D;json</code> <code class="cli-value">&lt;TEXT&gt;</code> — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- <code class="cli-flag">-q, &#x2D;&#x2D;jq</code> <code class="cli-value">&lt;TEXT&gt;</code> — Filter --json output through a jq expression.

### `avr group suspend`

Suspend a group and the groups below it.

```sh
avr group suspend [OPTIONS] GROUP
```

GROUP is a group ID (grp-...), the group's path from the root group,
such as Organization/Platform/CI, or the end of a path when only one
group has it, such as Platform/CI.

The result names the group that was resolved. Given by name or path, it
shows the group's path beside its ID, and --json '*' holds the path in
group_path beside group_id. Given by ID, it shows the ID alone.

While a group is suspended, new work in it and in the groups below it
is blocked, and so are management changes there. Running jobs finish.
The authority to suspend or resume a group comes from the groups above
it, and the root group cannot be suspended.

Asks first unless --yes is passed. Suspending a suspended group replaces
its reason, or clears the reason when --reason is not given; the
question and the result say which, and a group already suspended with
the same reason counts as done.

**Examples**

```sh
avr group suspend Platform/CI --reason 'cost review'
avr group suspend grp-0123456789abcdef0123456789abcdef --yes
```

**JSON FIELDS**

`created_at`, `display_name`, `group_id`, `group_path`, `label`, `member_count`, `ownership`, `parent_id`, `previous_state`, `previous_suspension_reason`, `soft_deleted_at`, `state`, `suspension_reason`, `updated_at`

**Arguments**

- <code class="cli-arg">GROUP</code>

**Options**

- <code class="cli-flag">&#x2D;&#x2D;org, -o</code> <code class="cli-value">&lt;TEXT&gt;</code> — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- <code class="cli-flag">&#x2D;&#x2D;reason</code> <code class="cli-value">&lt;TEXT&gt;</code> — Why the group is suspended, shown to those who may lift it.
- <code class="cli-flag">-y, &#x2D;&#x2D;yes</code> — Suspend without asking.
- <code class="cli-flag">&#x2D;&#x2D;json</code> <code class="cli-value">&lt;TEXT&gt;</code> — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- <code class="cli-flag">-q, &#x2D;&#x2D;jq</code> <code class="cli-value">&lt;TEXT&gt;</code> — Filter --json output through a jq expression.

### `avr group suspension`

List, add and clear member suspensions in a group.

```sh
avr group suspension [OPTIONS] COMMAND [ARGS]...
```

A member suspended in a group cannot start new work or make management
changes in it or in the groups below it until the suspension is
cleared. Running jobs finish.

MEMBER is a user ID (usr-...) or an email address the member verified.
Display names are not accepted: members choose them, so one can match
the wrong person.

`avr group suspension list` shows the user IDs of suspended members.
You cannot suspend yourself or clear your own suspension.

#### `avr group suspension add`

Suspend a member in a group and the groups below it.

```sh
avr group suspension add [OPTIONS] GROUP MEMBER
```

GROUP is a group ID (grp-...), the group's path from the root group,
such as Organization/Platform/CI, or the end of a path when only one
group has it, such as Platform/CI.

The result names the group that was resolved. Given by name or path, it
shows the group's path beside its ID, and --json '*' holds the path in
group_path beside group_id. Given by ID, it shows the ID alone.

MEMBER is a user ID (usr-...) or an email address the member verified.
Display names are not accepted: members choose them, so one can match
the wrong person.

Asks first unless --yes is passed. You cannot suspend yourself. Only
an organization administrator can suspend another one, and a group
administrator cannot suspend someone whose authority over the group
comes from a group above their own.

Suspending a member already suspended in the group counts as done; the
suspension then takes the reason given, or none when --reason is not
given, and the result says the member was already suspended.

**Examples**

```sh
avr group suspension add Platform/CI ada@example.com --reason 'leaked token'
avr group suspension add Platform/CI usr-0123456789abcdef0123456789abcdef --yes
```

**JSON FIELDS**

`created`, `created_at`, `group_id`, `group_path`, `member`, `organization_id`, `reason`, `scope_group_id`, `suspended_by`, `suspension_id`, `user_id`

**Arguments**

- <code class="cli-arg">GROUP</code>
- <code class="cli-arg">MEMBER</code>

**Options**

- <code class="cli-flag">&#x2D;&#x2D;org, -o</code> <code class="cli-value">&lt;TEXT&gt;</code> — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- <code class="cli-flag">&#x2D;&#x2D;reason</code> <code class="cli-value">&lt;TEXT&gt;</code> — Why the member is suspended, shown to those who may clear it.
- <code class="cli-flag">-y, &#x2D;&#x2D;yes</code> — Suspend without asking.
- <code class="cli-flag">&#x2D;&#x2D;json</code> <code class="cli-value">&lt;TEXT&gt;</code> — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- <code class="cli-flag">-q, &#x2D;&#x2D;jq</code> <code class="cli-value">&lt;TEXT&gt;</code> — Filter --json output through a jq expression.

#### `avr group suspension clear`

Clear a member's suspension in a group.

```sh
avr group suspension clear [OPTIONS] GROUP MEMBER
```

GROUP is a group ID (grp-...), the group's path from the root group,
such as Organization/Platform/CI, or the end of a path when only one
group has it, such as Platform/CI.

The result names the group that was resolved. Given by name or path, it
shows the group's path beside its ID, and --json '*' holds the path in
group_path beside group_id. Given by ID, it shows the ID alone.

MEMBER is a user ID (usr-...) or an email address the member verified.
Display names are not accepted: members choose them, so one can match
the wrong person.

Reads the group's suspensions first: a member who is not suspended in
the group is left alone and counts as done. Otherwise asks first
unless --yes is passed. You cannot clear your own suspension.

**Examples**

```sh
avr group suspension clear Platform/CI usr-0123456789abcdef0123456789abcdef
avr group suspension clear Platform/CI ada@example.com --yes
```

**JSON FIELDS**

`cleared`, `group_id`, `group_path`, `member`, `suspension_id`, `user_id`

**Arguments**

- <code class="cli-arg">GROUP</code>
- <code class="cli-arg">MEMBER</code>

**Options**

- <code class="cli-flag">&#x2D;&#x2D;org, -o</code> <code class="cli-value">&lt;TEXT&gt;</code> — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- <code class="cli-flag">-y, &#x2D;&#x2D;yes</code> — Clear without asking.
- <code class="cli-flag">&#x2D;&#x2D;json</code> <code class="cli-value">&lt;TEXT&gt;</code> — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- <code class="cli-flag">-q, &#x2D;&#x2D;jq</code> <code class="cli-value">&lt;TEXT&gt;</code> — Filter --json output through a jq expression.

#### `avr group suspension list`

List the members suspended in a group.

```sh
avr group suspension list [OPTIONS] GROUP
```

GROUP is a group ID (grp-...), the group's path from the root group,
such as Organization/Platform/CI, or the end of a path when only one
group has it, such as Platform/CI.

Lists the suspensions placed in this group, newest first. Suspensions
placed in a group above it apply here too and are listed with that
group.

**Examples**

```sh
avr group suspension list Platform/CI
avr group suspension list Platform/CI --json user_id,reason
```

**JSON FIELDS**

`created_at`, `organization_id`, `reason`, `scope_group_id`, `suspended_by`, `suspension_id`, `user_id`

**Arguments**

- <code class="cli-arg">GROUP</code>

**Options**

- <code class="cli-flag">&#x2D;&#x2D;org, -o</code> <code class="cli-value">&lt;TEXT&gt;</code> — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- <code class="cli-flag">-L, &#x2D;&#x2D;limit</code> <code class="cli-value">&lt;INTEGER RANGE&gt;</code> — Max suspensions to return. _(default: `100`)_
- <code class="cli-flag">&#x2D;&#x2D;json</code> <code class="cli-value">&lt;TEXT&gt;</code> — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- <code class="cli-flag">-q, &#x2D;&#x2D;jq</code> <code class="cli-value">&lt;TEXT&gt;</code> — Filter --json output through a jq expression.

### `avr group usage`

Show the vCPU a group uses and the limits on its path.

```sh
avr group usage [OPTIONS] GROUP
```

GROUP is a group ID (grp-...), the group's path from the root group,
such as Organization/Platform/CI, or the end of a path when only one
group has it, such as Platform/CI.

Usage counts the group and its subgroups.

**Examples**

```sh
avr group usage Platform
avr group usage Platform --json used_vcpu,pools
```

**JSON FIELDS**

`group_id`, `group_state`, `measured_at`, `pools`, `used_vcpu`

**Arguments**

- <code class="cli-arg">GROUP</code>

**Options**

- <code class="cli-flag">&#x2D;&#x2D;org, -o</code> <code class="cli-value">&lt;TEXT&gt;</code> — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- <code class="cli-flag">&#x2D;&#x2D;json</code> <code class="cli-value">&lt;TEXT&gt;</code> — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- <code class="cli-flag">-q, &#x2D;&#x2D;jq</code> <code class="cli-value">&lt;TEXT&gt;</code> — Filter --json output through a jq expression.

### `avr group view`

Show a group's details and path.

```sh
avr group view [OPTIONS] GROUP
```

GROUP is a group ID (grp-...), the group's path from the root group,
such as Organization/Platform/CI, or the end of a path when only one
group has it, such as Platform/CI.

**Examples**

```sh
avr group view Organization/Platform
avr group view Platform/CI --json group_id,member_count
```

**JSON FIELDS**

`created_at`, `display_name`, `group_id`, `label`, `member_count`, `ownership`, `parent_id`, `path`, `soft_deleted_at`, `state`, `suspension_reason`, `updated_at`

**Arguments**

- <code class="cli-arg">GROUP</code>

**Options**

- <code class="cli-flag">&#x2D;&#x2D;org, -o</code> <code class="cli-value">&lt;TEXT&gt;</code> — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- <code class="cli-flag">&#x2D;&#x2D;json</code> <code class="cli-value">&lt;TEXT&gt;</code> — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- <code class="cli-flag">-q, &#x2D;&#x2D;jq</code> <code class="cli-value">&lt;TEXT&gt;</code> — Filter --json output through a jq expression.
