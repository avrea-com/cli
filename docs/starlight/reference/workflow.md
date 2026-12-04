---
title: avr workflow
description: "List and view workflow definitions."
---

List and view workflow definitions.

```sh
avr workflow [OPTIONS] COMMAND [ARGS]...
```

## Subcommands

### `avr workflow group`

Set or clear the group a workflow's jobs are charged to.

```sh
avr workflow group [OPTIONS] COMMAND [ARGS]...
```

A workflow's jobs are charged to the group set for it: they count toward
its vCPU limit and those of its parent groups. A workflow without one
charges each job by the group membership of the person who triggers it,
or to the root group. Only GitHub Actions workflows take a group.
Organization administrators who can read the workflow's repository set
and clear it.

#### `avr workflow group clear`

Clear the group a workflow's jobs are charged to.

```sh
avr workflow group clear [OPTIONS] WORKFLOW
```

WORKFLOW can be an Avrea workflow ID (wfl-...), a GitHub numeric
workflow ID (the integer in the GH URL), a workflow filename
(build.yml), or the workflow's display name. All forms except wfl-...
need a repository — pass --repo or run from inside the repo's git
checkout.

Jobs Avrea receives afterwards are charged by the group membership of
the person who triggers them: to their group when they belong to one,
otherwise to the root group. While any group in the organization has a
vCPU limit, a job from someone in several groups is refused instead,
until the workflow names a group. Jobs already running keep their group.
Clearing a workflow without a group changes nothing, so a rerun is
safe. In --json, group_id and group_path are null.

**Examples**

```sh
avr workflow group clear ci.yml --repo acme/web
avr workflow group clear wfl-0123456789abcdef0123456789abcdef
```

**JSON FIELDS**

`group_id`, `group_path`, `name`, `path`, `repository`, `repository_id`, `workflow_id`

**Arguments**

- <code class="cli-arg">WORKFLOW</code>

**Options**

- <code class="cli-flag">&#x2D;&#x2D;org, -o</code> <code class="cli-value">&lt;TEXT&gt;</code> — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- <code class="cli-flag">&#x2D;&#x2D;repo, -R</code> <code class="cli-value">&lt;TEXT&gt;</code> — Repository (org/repo or rep-xxx). Auto-detected from git remote when WORKFLOW is a filename or display name.
- <code class="cli-flag">&#x2D;&#x2D;json</code> <code class="cli-value">&lt;TEXT&gt;</code> — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- <code class="cli-flag">-q, &#x2D;&#x2D;jq</code> <code class="cli-value">&lt;TEXT&gt;</code> — Filter --json output through a jq expression.

#### `avr workflow group set`

Charge a workflow's new jobs to a group.

```sh
avr workflow group set [OPTIONS] WORKFLOW GROUP
```

WORKFLOW can be an Avrea workflow ID (wfl-...), a GitHub numeric
workflow ID (the integer in the GH URL), a workflow filename
(build.yml), or the workflow's display name. All forms except wfl-...
need a repository — pass --repo or run from inside the repo's git
checkout.

GROUP is a group ID (grp-...), the group's path from the root group,
such as Organization/Platform/CI, or the end of a path when only one
group has it, such as Platform/CI.

The result names the group that was resolved. Given by name or path, it
shows the group's path beside its ID, and --json '*' holds the path in
group_path beside group_id. Given by ID, it shows the ID alone.

Jobs Avrea receives afterwards are charged to the group and count
toward its vCPU limit and those of its parent groups; jobs already
running keep their group. While the group or a parent group is
suspended, the workflow's new jobs do not start. A suspended or
deleted group is refused. Setting the group the workflow already
charges changes nothing, so a rerun is safe. `avr group delete`
refuses a group while a workflow in an installed repository charges
it.

**Examples**

```sh
avr workflow group set ci.yml Platform/CI --repo acme/web
avr workflow group set wfl-0123456789abcdef0123456789abcdef Platform/CI
```

**JSON FIELDS**

`group_id`, `group_path`, `name`, `path`, `repository`, `repository_id`, `workflow_id`

**Arguments**

- <code class="cli-arg">WORKFLOW</code>
- <code class="cli-arg">GROUP</code>

**Options**

- <code class="cli-flag">&#x2D;&#x2D;org, -o</code> <code class="cli-value">&lt;TEXT&gt;</code> — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- <code class="cli-flag">&#x2D;&#x2D;repo, -R</code> <code class="cli-value">&lt;TEXT&gt;</code> — Repository (org/repo or rep-xxx). Auto-detected from git remote when WORKFLOW is a filename or display name.
- <code class="cli-flag">&#x2D;&#x2D;json</code> <code class="cli-value">&lt;TEXT&gt;</code> — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- <code class="cli-flag">-q, &#x2D;&#x2D;jq</code> <code class="cli-value">&lt;TEXT&gt;</code> — Filter --json output through a jq expression.

### `avr workflow list`

List workflows with aggregate run stats.

```sh
avr workflow list [OPTIONS]
```

**Examples**

```sh
avr workflow list
avr workflow list --repo acme/web
avr workflow list --since 7d
avr workflow list --limit 5
avr workflow list --since all
avr workflow list --json name,runs,median_duration_seconds
```

**JSON FIELDS**

`ci_provider`, `completed_runs`, `failure_count`, `flaked_count`, `median_duration_seconds`, `name`, `path`, `platform_workflow_id`, `repository`, `runs`, `workflow_id`

**Options**

- <code class="cli-flag">&#x2D;&#x2D;org, -o</code> <code class="cli-value">&lt;TEXT&gt;</code> — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- <code class="cli-flag">&#x2D;&#x2D;repo, -R</code> <code class="cli-value">&lt;TEXT&gt;</code> — Filter by repository (org/repo or rep-xxx ID, repeatable). _(repeatable)_
- <code class="cli-flag">&#x2D;&#x2D;since</code> <code class="cli-value">&lt;TEXT&gt;</code> — Time window: '30d', '7d', '24h', or 'all'. _(default: `30d`)_
- <code class="cli-flag">-L, &#x2D;&#x2D;limit</code> <code class="cli-value">&lt;INTEGER RANGE&gt;</code> — Max workflows to show. _(default: `20`)_
- <code class="cli-flag">&#x2D;&#x2D;json</code> <code class="cli-value">&lt;TEXT&gt;</code> — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- <code class="cli-flag">-q, &#x2D;&#x2D;jq</code> <code class="cli-value">&lt;TEXT&gt;</code> — Filter --json output through a jq expression.

### `avr workflow run`

Trigger a workflow_dispatch event.

```sh
avr workflow run [OPTIONS] WORKFLOW
```

WORKFLOW can be an Avrea workflow ID (wfl-...), a GitHub numeric
workflow ID, a workflow path, or the workflow's display name. Bare
filenames (build.yml) select GitHub Actions; use the full
.avrea/workflows/build.yml path for Avrea CI. With --local-head or
--local-changes, a bare filename is the Avrea CI workflow.

Inputs are sent as strings. Avrea CI converts each value to the type
the workflow declares.

--watch follows the run the dispatch started. When GitHub returns no
run ID, it follows the newest workflow_dispatch run of the workflow
on the dispatched ref. With --exit-status, a run that does not appear
within 90 seconds exits 1. An Avrea CI dispatch that is rejected, or
whose receipt cannot be read, exits 1 with or without --exit-status.

An Avrea CI dispatch prints a command that repeats it with its
--idempotency-key. Repeating a dispatch never starts a second run:
use the command to retry after a lost response or to resume
following the run. The command is written to stderr and includes
the input values.

**What runs**

```sh
avr workflow run ci.yml               tip of the default branch
... --ref feat/x                      tip of that branch or tag
... --local-head                      the local HEAD commit, pushed or not
... --local-changes                   HEAD plus staged and unstaged
                                      changes to tracked files
... --local-changes --include-untracked
                                      also files neither tracked nor ignored
```

--local-head and --local-changes run an Avrea CI workflow at local
state without pushing a branch and without changing the checkout,
its index or its refs. The snapshot is a new commit on top of HEAD,
pushed to every Avrea mirror of the repository under a temporary
ref; the same state gives the same commit. Run them inside a
checkout of the repository. The run is in that repository's
organization, whichever one is configured, and --org may only name
that one. A workflow selected by display name is still looked up in
the configured organization first; select it by file, path or
workflow ID to avoid that. They need Git 2.31 or newer, Git
mirroring for the repository, runs at local state enabled for the
organization, and a personal login or API key: scoped and service
tokens are refused. A bare file name (ci.yml) means
.avrea/workflows/ci.yml in the snapshot, which may be a workflow the
default branch does not have yet. A snapshot that adds or changes Git
LFS files is refused. From a shallow clone, a mirror that does not
have the history the clone stops at refuses the push (exit 6): wait
for the mirror to sync, or run git fetch --unshallow, then try again.

While a mirror is still syncing, the command waits up to a minute
for it. When a mirror answers the dispatch without the snapshot, it
pushes the snapshot to every mirror again and repeats the dispatch,
twice at most. When Avrea cannot confirm the dispatch right now, it
repeats the same dispatch without pushing again, first after half a
second and then less often, for about 30 seconds, waiting longer
when Avrea asks to; a repeat never starts a second run. A repository
without mirroring or with Avrea CI workflows turned off, and an
invocation key used for another dispatch, fail at once.

Ignored files are never included. --local-changes names the
untracked files it leaves out. --include-untracked lists the files
it adds and refuses, unless --allow-untracked-secrets or
--allow-large-untracked is passed, names that suggest secrets (.env,
*.pem, *.key, *.p12, id_rsa, credentials.json, .npmrc, .netrc and
similar) and more than 50 MiB of untracked content.

A run at local state simulates --event without applying its
filters: workflow_dispatch when the workflow declares it, otherwise
push, then pull_request. It receives no secrets or environments
scoped to a branch, publishes no commit status and only reads
caches. A newer run of the same workflow from the same person and
branch cancels the older one. Instead of a command that repeats the
dispatch, it prints one that reads the dispatch receipt.

--ndjson writes JSON events to stdout and everything else to stderr:
snapshot (level head, changes or untracked; commit_sha, parent_sha,
source_branch, included_untracked, skipped_untracked,
nested_repositories) for a run at local state, dispatched (the
dispatch response), then the watched run's events as avr run watch
--ndjson writes them.

Exit codes of a run at local state:

```sh
5  the snapshot could not be captured or was refused locally
6  pushing the snapshot to a mirror failed; nothing was dispatched
7  Avrea refused the snapshot or the run (HTTP 403, 404, 409 or
   422, or a rejected dispatch)
1  with --exit-status, the run failed
```

**Examples**

```sh
avr workflow run build.yml
avr workflow run "Build and Deploy" --ref feat/x
avr workflow run wfl-abc123 -f env=prod -f region=eu
echo '{"env":"prod"}' | avr workflow run build.yml --json
avr workflow run build.yml --watch --exit-status
avr workflow run ci.yml --local-changes --exit-status
avr workflow run ci.yml --local-head --event pull_request
```

**Arguments**

- <code class="cli-arg">WORKFLOW</code>

**Options**

- <code class="cli-flag">&#x2D;&#x2D;org, -o</code> <code class="cli-value">&lt;TEXT&gt;</code> — Organization ID or slug.
- <code class="cli-flag">&#x2D;&#x2D;repo, -R</code> <code class="cli-value">&lt;TEXT&gt;</code> — Repository (org/repo or rep-xxx). Auto-detected from git remote if omitted.
- <code class="cli-flag">-r, &#x2D;&#x2D;ref</code> <code class="cli-value">&lt;TEXT&gt;</code> — Branch or tag to run at. Defaults to the repository's default branch.
- <code class="cli-flag">-f, &#x2D;&#x2D;raw-field</code> <code class="cli-value">&lt;TEXT&gt;</code> — Workflow input: key=value (repeatable). _(repeatable)_
- <code class="cli-flag">&#x2D;&#x2D;json</code> — Read a JSON object of inputs from stdin.
- <code class="cli-flag">-w, &#x2D;&#x2D;watch / -W, &#x2D;&#x2D;no-watch</code> — Poll for the new run and watch it until completion. Pass --no-watch / -W to return immediately. _(default: `True`)_
- <code class="cli-flag">&#x2D;&#x2D;exit-status</code> — With --watch, exit non-zero if the run failed.
- <code class="cli-flag">&#x2D;&#x2D;interval</code> <code class="cli-value">&lt;INTEGER&gt;</code> — With --watch, refresh interval in seconds; every second instead before the run has jobs and while a job is queued. _(default: `3`)_
- <code class="cli-flag">&#x2D;&#x2D;idempotency-key</code> <code class="cli-value">&lt;UUID&gt;</code> — For Avrea CI, reuse this key to retry or resume the same dispatch; not with --local-head or --local-changes.
- <code class="cli-flag">&#x2D;&#x2D;ndjson</code> — Write JSON events to stdout: the snapshot, the dispatch, then the watched run.
- <code class="cli-flag">&#x2D;&#x2D;local-head</code> — Run an Avrea CI workflow at the local HEAD commit, pushed or not.
- <code class="cli-flag">&#x2D;&#x2D;local-changes</code> — Run an Avrea CI workflow at HEAD plus staged and unstaged changes to tracked files.
- <code class="cli-flag">&#x2D;&#x2D;include-untracked</code> — With --local-changes, also include files that are neither tracked nor ignored.
- <code class="cli-flag">&#x2D;&#x2D;allow-untracked-secrets</code> — With --include-untracked, include files whose names suggest secrets.
- <code class="cli-flag">&#x2D;&#x2D;allow-large-untracked</code> — With --include-untracked, include more than 50 MiB of untracked content.
- <code class="cli-flag">&#x2D;&#x2D;event</code> <code class="cli-value">&lt;CHOICE&gt;</code> — Event a run at local state simulates. _(choices: `push`, `pull_request`, `workflow_dispatch`)_

### `avr workflow view`

View a workflow with aggregate stats and per-job breakdown.

```sh
avr workflow view [OPTIONS] WORKFLOW
```

WORKFLOW can be an Avrea workflow ID (wfl-...), a GitHub numeric
workflow ID (the integer in the GH URL), a workflow filename
(build.yml), or the workflow's display name. All forms except wfl-...
need a repository — pass --repo or run from inside the repo's git
checkout.

**Examples**

```sh
avr workflow view wfl-abc123
avr workflow view 200589168
avr workflow view ci.yml
avr workflow view "Build and Deploy" --since 7d
avr workflow view ci --json runs,median_duration_seconds
avr workflow view wfl-abc123 --json '*' --jq '.jobs[].job.name'
```

**JSON FIELDS**

`ci_provider`, `completed_runs`, `failure_count`, `flaked_count`, `jobs`, `median_duration_seconds`, `name`, `p95_duration_seconds`, `path`, `platform_workflow_id`, `repository`, `runs`, `workflow_id`

**Arguments**

- <code class="cli-arg">WORKFLOW</code>

**Options**

- <code class="cli-flag">&#x2D;&#x2D;org, -o</code> <code class="cli-value">&lt;TEXT&gt;</code> — Organization ID or slug.
- <code class="cli-flag">&#x2D;&#x2D;repo, -R</code> <code class="cli-value">&lt;TEXT&gt;</code> — Repository (org/repo or rep-xxx). Auto-detected from git remote when WORKFLOW is a filename or display name.
- <code class="cli-flag">&#x2D;&#x2D;since</code> <code class="cli-value">&lt;TEXT&gt;</code> — Time window: '30d', '7d', '24h', or 'all'. _(default: `30d`)_
- <code class="cli-flag">&#x2D;&#x2D;json</code> <code class="cli-value">&lt;TEXT&gt;</code> — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- <code class="cli-flag">-q, &#x2D;&#x2D;jq</code> <code class="cli-value">&lt;TEXT&gt;</code> — Filter --json output through a jq expression.
- <code class="cli-flag">&#x2D;&#x2D;web</code> — Open in browser.
