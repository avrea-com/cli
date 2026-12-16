# avr(1) — Avrea command-line client

Reference for `avr`. Generated from the source tree — do not edit by hand. Run `make docs` to regenerate.

## Name

`avr` — Avrea on the command line.

## Synopsis

```sh
avr [GLOBAL OPTIONS] COMMAND [ARGS]...
```

**Global options**

- `--version, -V` — Show the version and exit.
- `--no-color` — Disable colored output. Also honors NO_COLOR=1.
- `--verbose, -v` — Show debug information including HTTP requests.
- `--links / --no-links` — Make IDs clickable via OSC 8 hyperlinks. Auto-disabled off-TTY. Also honors AVR_LINKS=0. _(default: `True` · env: `AVR_LINKS`)_

## Aliases

- `builders` → `builder`
- `groups` → `group`
- `jobs` → `job`
- `logs` → `log`
- `orgs` → `org`
- `prs` → `pr`
- `repos` → `repo`
- `secrets` → `secret`
- `service-tokens` → `service-token`
- `tokens` → `token`
- `variables` → `variable`
- `vms` → `vm`
- `workflows` → `workflow`

## Commands

### Core Commands

- [`avr artifact`](#avr-artifact) — Manage workflow artifacts.
- [`avr status`](#avr-status) — Show recent runs, performance stats, and cache health.
- [`avr run`](#avr-run) — View and manage CI workflow runs.
- [`avr pr`](#avr-pr) — View and comment on pull requests.
- [`avr job`](#avr-job) — Inspect Avrea job VMs (SSH, metrics, logs).
- [`avr vm`](#avr-vm) — Manage long-running VMs (SSH/RDP/VNC).
- [`avr build`](#avr-build) — Build container images remotely with docker buildx on Avrea builders.
- [`avr builder`](#avr-builder) — Manage remote builder sessions.
- [`avr workflow`](#avr-workflow) — List and view workflow definitions.
- [`avr cache`](#avr-cache) — Inspect and manage the Avrea build cache.
- [`avr tests`](#avr-tests) — Read recorded tests: a job's results, repository search and ranking, one test's history and one result.
- [`avr sbom`](#avr-sbom) — View, generate, and download repository SBOMs.
- [`avr log`](#avr-log) — Search across runner execution logs.

### Setup & Config

- [`avr auth`](#avr-auth) — Authenticate and manage credentials.
- [`avr token`](#avr-token) — Create and manage personal access tokens.
- [`avr service-token`](#avr-service-token) — Create and manage the organization's service tokens.
- [`avr group`](#avr-group) — Build and manage the organization's group tree.
- [`avr config`](#avr-config) — View and manage CLI configuration.
- [`avr settings`](#avr-settings) — View and toggle cache and runner settings.
- [`avr skill`](#avr-skill) — Teach coding agents to use avr.
- [`avr reference`](#avr-reference) — List avr's commands, options and JSON fields.
- [`avr firewall`](#avr-firewall) — Manage the egress firewall rule list for orgs and repositories.
- [`avr billing`](#avr-billing) — Manage billing, invoices, and payment methods.
- [`avr audit-events`](#avr-audit-events) — View audit events for organization writes.

### Additional Commands

- [`avr repo`](#avr-repo) — Manage repositories, git mirrors, and public mirrors.
- [`avr org`](#avr-org) — Manage organizations and installations.
- [`avr health`](#avr-health) — Check Avrea platform status.
- [`avr api`](#avr-api) — Call an Avrea API endpoint.
- [`avr feedback`](#avr-feedback) — Send feedback or report a bug.
- [`avr secret`](#avr-secret) — Manage organization and repository secrets.
- [`avr variable`](#avr-variable) — Manage organization and repository variables.

## Reference

### `avr artifact`

Manage workflow artifacts.

```sh
avr artifact [OPTIONS] COMMAND [ARGS]...
```

#### `avr artifact delete`

Delete ART_ID from the selected repository.

```sh
avr artifact delete [OPTIONS] ART_ID
```

**JSON FIELDS**

`deleted`, `id`

**Arguments**

- `ART_ID`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug; defaults to the configured organization.
- `--repo, -R <TEXT>` — Repository name or ID; defaults to the current git repository.
- `--yes, -y` — Skip confirmation.
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

#### `avr artifact download`

Download ART_ID and verify its size and SHA-256 before replacing the destination.

```sh
avr artifact download [OPTIONS] ART_ID
```

**JSON FIELDS**

`digest_sha256`, `id`, `path`, `size_bytes`

**Arguments**

- `ART_ID`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug; defaults to the configured organization.
- `--repo, -R <TEXT>` — Repository name or ID; defaults to the current git repository.
- `--path <PATH>` — Destination directory or filename. ZIPs stay archived. _(default: `.`)_
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

#### `avr artifact get`

Get metadata for ART_ID in the selected repository.

```sh
avr artifact get [OPTIONS] ART_ID
```

**JSON FIELDS**

`archived`, `completed_at`, `created_at`, `digest_sha256`, `expires_at`, `file_count`, `file_name`, `id`, `name`, `repository_id`, `run_attempt`, `run_kind`, `size_bytes`, `state`, `workflow_run_id`

**Arguments**

- `ART_ID`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug; defaults to the configured organization.
- `--repo, -R <TEXT>` — Repository name or ID; defaults to the current git repository.
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

#### `avr artifact list`

List artifacts in REPO, optionally restricted to one run.

```sh
avr artifact list [OPTIONS] REPO
```

**JSON FIELDS**

`archived`, `completed_at`, `created_at`, `digest_sha256`, `expires_at`, `file_count`, `file_name`, `id`, `name`, `repository_id`, `run_attempt`, `run_kind`, `size_bytes`, `state`, `workflow_run_id`

**Arguments**

- `REPO`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug.
- `--run-id <TEXT>` — Numeric GitHub run ID or run- ID.
- `--limit <INTEGER RANGE>` — Maximum artifacts per page. _(default: `50`)_
- `--cursor <TEXT>` — Continue from a previous page's cursor.
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

### `avr status`

Show recent runs, performance stats, and cache health.

```sh
avr status [OPTIONS]
```

**Options**

- `--org, -o <TEXT>` — Organization ID or slug.
- `--repo, -R <TEXT>` — Repository (org/repo or rep-xxx). Auto-detected from git remote if omitted.
- `--since <TEXT>` — Time window for stats panels: '7d', '24h', etc. _(default: `7d`)_
- `--json` — Output raw JSON.

### `avr run`

View and manage CI workflow runs.

```sh
avr run [OPTIONS] COMMAND [ARGS]...
```

#### `avr run cancel`

Cancel an in-progress or queued workflow run.

```sh
avr run cancel [OPTIONS] RUN
```

RUN accepts the same Avrea IDs, GitHub run IDs, and run URLs as
`avr run view`.

**Examples**

```sh
avr run cancel run-019e5a2e474e71c297e452279d4bcdea
avr run cancel run-019e5a2e474e71c297e452279d4bcdea --yes
```

**Arguments**

- `RUN`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug.
- `-y, --yes` — Skip the confirmation prompt.

#### `avr run diagnose`

Explain a failed or unexpectedly slow workflow run.

```sh
avr run diagnose [OPTIONS] RUN
```

RUN accepts the same Avrea IDs, GitHub run IDs, and run URLs as
`avr run view`. A job URL selects that job's attempt; the report still
covers the whole attempt. The report combines jobs and failed steps, bounded
failed-job log tails, queue/execution timings, runner metrics, and a
prior-success workflow baseline. RUN already selects the run; --repo only
checks that the run belongs to that repository.

For each job the report names the steps that did not pass and up to three
passed steps that each took at least a tenth of the job's run time. With
--json it also has the running step, and `steps_omitted` counts the rest;
`avr job view` lists every step.

**Examples**

```sh
avr run diagnose run-019e5a2e474e71c297e452279d4bcdea
avr run diagnose 123456789 --json
avr run diagnose https://github.com/acme/widgets/actions/runs/123456789
avr run diagnose https://github.com/acme/widgets/actions/runs/123456789/job/987654321
```

**Arguments**

- `RUN`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug.
- `--repo, -R <TEXT>` — Repository (org/repo or rep-xxx) the run must belong to.
- `--json` — Output the diagnostic report as JSON.

#### `avr run list`

List workflow runs for an organization.

```sh
avr run list [OPTIONS]
```

**Examples**

```sh
avr run list
avr run list --status failure --limit 5
avr run list --status in_progress --json status,conclusion,head_branch
avr run list --branch main --status completed
avr run list --since 24h
avr run list --json '?'           # list available fields
avr run list --json '*'           # all fields
avr run list --json status,conclusion -q '[.[] | select(.status == "completed")]'
```

**JSON FIELDS**

`ci_provider`, `conclusion`, `created_at`, `dirty`, `display_title`, `duration_seconds`, `event`, `head_branch`, `head_sha`, `platform_run_id`, `repository`, `run_attempt`, `run_id`, `run_number`, `simulated_event`, `source_branch`, `status`, `triggering_actor`, `updated_at`, `workflow`, `workflow_id`, `workflow_name`, `workflow_path`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `--repo, -R <TEXT>` — Filter by repository (org/repo or rep-xxx). Pass --repo more than once to filter multiple repositories. Auto-detected from git remote if omitted. _(repeatable)_
- `--status <CHOICE>` — Filter by state (queued, in_progress, completed) or conclusion (success, failure, ...). Repeatable. _(choices: `action_required`, `cancelled`, `completed`, `failure`, `in_progress`, `neutral`, `queued`, `skipped`, `stale`, `startup_failure`, `success`, `timed_out` · repeatable)_
- `--branch <TEXT>` — Filter by branch (repeatable); runs of local changes match the branch they were taken from. _(repeatable)_
- `--ci-provider <CHOICE>` — Filter by CI engine. _(choices: `github_actions`, `gitlab_ci`, `avrea_ci`)_
- `-w, --workflow <TEXT>` — Filter by workflow ID (wfl-, repeatable). _(repeatable)_
- `--since <TEXT>` — Relative time window: '7d', '24h', etc. Sugar for --created-after.
- `--from, --created-after <TEXT>` — Only runs created after this ISO timestamp.
- `--to, --created-before <TEXT>` — Only runs created before this ISO timestamp.
- `-L, --limit <INTEGER RANGE>` — Max runs to return. _(default: `20`)_
- `--cursor <TEXT>` — Pagination cursor from a previous response.
- `--order <CHOICE>` — Sort order. _(choices: `created_at.desc`, `created_at.asc` · default: `created_at.desc`)_
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.
- `--web` — Open in browser.

#### `avr run logs`

Fetch logs for a workflow run's jobs.

```sh
avr run logs [OPTIONS] RUN
```

RUN accepts the same Avrea IDs, GitHub run IDs, and run URLs as
`avr run view`. A GitHub job URL shows only that job's logs.

Long-form alternative to `avr run view --log[-failed]`. Use --follow to
tail logs in real time for an in-progress job; pass --job to scope to a
specific job when a run has many.

**Examples**

```sh
avr run logs run-019e5a2e474e71c297e452279d4bcdea
avr run logs run-019e5a2e474e71c297e452279d4bcdea --failed
avr run logs run-019e5a2e474e71c297e452279d4bcdea --job test
avr run logs run-019e5a2e474e71c297e452279d4bcdea --follow
avr run logs https://github.com/acme/widgets/actions/runs/123456789/job/987654321
```

**Arguments**

- `RUN`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug.
- `--job <TEXT>` — Restrict to GitHub jobs whose name contains this string.
- `-f, --follow` — Tail logs as they appear (running jobs only).
- `--failed` — Show only logs from failed jobs.
- `--all-levels` — Include diagnostic-level lines (off by default).
- `--no-pager` — Print directly to stdout instead of paging through `less`. Same as setting AVR_PAGER=''.

#### `avr run rerun`

Re-run a completed workflow run.

```sh
avr run rerun [OPTIONS] RUN
```

RUN accepts the same Avrea IDs, GitHub run IDs, and run URLs as
`avr run view`.

Avrea CI keeps the original revision. Use --failed for failed/cancelled
jobs or repeat --job for selected jobs. Their downstream dependents also
rerun; other results are retained. The new attempt can be watched immediately.

**Examples**

```sh
avr run rerun run-019e5a2e474e71c297e452279d4bcdea
avr run rerun run-019e5a2e474e71c297e452279d4bcdea --failed
avr run rerun run-019e5a2e474e71c297e452279d4bcdea --yes
avr run rerun run-019e5a2e474e71c297e452279d4bcdea --job build --job test
```

**Arguments**

- `RUN`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug.
- `--failed` — Re-run failed jobs and dependents; includes cancelled jobs for Avrea CI.
- `--job <TEXT>` — Avrea job name or ID to rerun with dependents; repeat for multiple jobs. _(repeatable)_
- `--idempotency-key <UUID>` — Reuse a previous Avrea CI rerun request UUID.
- `-y, --yes` — Skip the confirmation prompt.

#### `avr run view`

View a workflow run with its jobs.

```sh
avr run view [OPTIONS] [RUN]
```

RUN accepts an Avrea run ID, a positive GitHub run ID, a GitHub Actions
run or job URL, or an Avrea console run URL. A job URL opens the attempt
that job belongs to. Without RUN, shows 10 most recent runs.
RUN already selects the run; --repo only checks that the run belongs to
that repository, and narrows the recent runs when RUN is omitted.

**Examples**

```sh
avr run view
avr run view run-019e5a2e474e71c297e452279d4bcdea
avr run view 123456789
avr run view https://github.com/acme/widgets/actions/runs/123456789
avr run view https://github.com/acme/widgets/actions/runs/123456789/job/987654321
avr run view run-019e5a2e474e71c297e452279d4bcdea --steps
avr run view run-019e5a2e474e71c297e452279d4bcdea --log-failed
avr run view run-019e5a2e474e71c297e452279d4bcdea --job Build
avr run view run-019e5a2e474e71c297e452279d4bcdea --json conclusion,jobs
avr run view run-019e5a2e474e71c297e452279d4bcdea --json '*' --jq '.jobs[].job_name'
```

**JSON FIELDS**

`ci_provider`, `conclusion`, `created_at`, `dirty`, `display_title`, `duration_seconds`, `event`, `head_branch`, `head_sha`, `jobs`, `platform_run_id`, `repository`, `run_attempt`, `run_id`, `run_number`, `simulated_event`, `source_branch`, `status`, `triggering_actor`, `updated_at`, `workflow`, `workflow_id`, `workflow_name`, `workflow_path`

**Arguments**

- `[RUN]`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug.
- `--repo, -R <TEXT>` — Repository (org/repo or rep-xxx) the run must belong to. Without RUN, show its recent runs.
- `--steps` — Expand each job to show its individual steps.
- `--log` — Print full logs for all jobs.
- `--log-failed` — Print logs only for failed steps.
- `--job <TEXT>` — Restrict view and logs to jobs whose name contains this string.
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.
- `--web` — Open in browser.
- `--no-pager` — Print logs directly to stdout instead of paging through `less`. Same as setting AVR_PAGER=''.

#### `avr run watch`

Watch a workflow run until it completes.

```sh
avr run watch [OPTIONS] [RUN]
```

RUN accepts the same Avrea IDs, GitHub run IDs, and run URLs as
`avr run view`. Without RUN, auto-selects the latest in-progress run.
Pass --repo (repeatable) to scope the auto-select to specific repositories.

NDJSON job and run completion events include ci_provider
(github_actions, gitlab_ci, or avrea_ci). Avrea CI jobs have a null
platform_job_id; correlate events using run_id and avrea_job_id.

**Examples**

```sh
avr run watch
avr run watch --repo acme/web
avr run watch --repo a/x --repo b/y
avr run watch run-019e5a2e474e71c297e452279d4bcdea --exit-status
avr run watch run-019e5a2e474e71c297e452279d4bcdea --ndjson | jq -c .
```

**Arguments**

- `[RUN]`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug.
- `--repo, -R <TEXT>` — Scope the auto-select to a repo (org/name or rep-xxx, repeatable). Auto-detected from git remote if omitted. _(repeatable)_
- `--exit-status` — Exit non-zero if run failed.
- `--interval <INTEGER>` — Refresh interval in seconds; every second instead before the run has jobs and while a job is queued. _(default: `3`)_
- `--ndjson` — Force NDJSON event stream (default when stdout isn't a TTY).

### `avr pr`

View and comment on pull requests.

```sh
avr pr [OPTIONS] COMMAND [ARGS]...
```

#### `avr pr comment`

Comment on a pull request.

```sh
avr pr comment [OPTIONS] NUMBER
```

Avrea stores the comment and, when GitHub sync is enabled for the
organization, publishes it to GitHub asynchronously as the Avrea GitHub App or
your linked GitHub account, with attribution.

Without --path, the comment applies to the whole pull request. With --path and
--line, it starts an inline review thread on the pull request's current head
commit. --start-line extends it to a range of lines. Line numbers refer to the
new file (--side right) or the old file (--side left).

Requires a signed-in account (personal access tokens and service tokens
cannot comment), pull request comments enabled for the organization, and
an Avrea Git mirror of the repository.

**Examples**

```sh
avr pr comment 42 --body "Looks good to me."
avr pr comment 42 --body-file review.md
go test ./... 2>&1 | tail -n 20 | avr pr comment 42 --body-file -
avr pr comment 42 --path src/app.go --line 18 --body "Handle this error."
avr pr comment 42 --path src/app.go --start-line 10 --line 14 --side left --body "Why?"
avr pr comment 42 --body "Ship it" --json id,publication
```

**JSON FIELDS**

`base_sha`, `body`, `commit_sha`, `created_at`, `end_line`, `id`, `path`, `publication`, `pull_number`, `repository_id`, `side`, `start_line`, `thread_id`

**Arguments**

- `NUMBER`

**Options**

- `--body <TEXT>` — Comment text in Markdown.
- `--body-file <FILENAME>` — Read the comment text from a file, or - for stdin.
- `--path <TEXT>` — Comment inline on this file, relative to the repository root. Requires --line.
- `--line <INTEGER RANGE>` — Line to comment on, or the last line of a --start-line range.
- `--start-line <INTEGER RANGE>` — First line of a multi-line inline comment. Defaults to --line.
- `--side <CHOICE>` — Diff side the lines refer to: right for the new file, left for the old file. _(choices: `right`, `left` · default: `right`)_
- `--repo, -R <TEXT>` — Repository (org/repo or rep-xxx). Auto-detected from git remote if omitted.
- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

#### `avr pr list`

List pull requests across repositories.

```sh
avr pr list [OPTIONS]
```

**Examples**

```sh
avr pr list
avr pr list --scope authored
avr pr list --repo acme/widgets --state merged
avr pr list --json number,title,mergeability
avr pr list --json '?'           # list available fields
avr pr list --json '*'           # all fields
```

**JSON FIELDS**

`author_login`, `base_ref`, `base_sha`, `check_status`, `comment_count`, `created_at`, `draft`, `head_ref`, `head_sha`, `mergeability`, `merged`, `number`, `repository_full_name`, `repository_id`, `state`, `title`, `unresolved_thread_count`, `updated_at`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `--repo, -R <TEXT>` — Filter by repository (org/repo or rep-xxx). Pass --repo more than once to filter multiple repositories. Auto-detected from git remote if omitted. _(repeatable)_
- `--scope <CHOICE>` — List all, authored, involved, rest, or attention PRs. Attention requires open state. _(choices: `all`, `authored`, `involved`, `rest`, `attention` · default: `all`)_
- `--state <CHOICE>` — Filter by pull request state. 'all' removes the state filter. _(choices: `open`, `closed`, `merged`, `all` · default: `open`)_
- `-L, --limit <INTEGER RANGE>` — Max PRs to return. _(default: `20`)_
- `--cursor <TEXT>` — Pagination cursor from a previous response.
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

### `avr job`

Inspect Avrea job VMs (SSH, metrics, logs).

```sh
avr job [OPTIONS] COMMAND [ARGS]...
```

#### `avr job list`

List jobs for an organization.

```sh
avr job list [OPTIONS]
```

**Examples**

```sh
avr job list
avr job list --status failure --limit 5
avr job list --status in_progress --json job_name,state,conclusion
avr job list --since 24h
avr job list --json '?'           # list available fields
avr job list --json '*'           # all fields
```

**JSON FIELDS**

`ci_provider`, `run_id`, `completed_at`, `conclusion`, `created_at`, `duration_seconds`, `platform_job_id`, `platform_run_id`, `platform`, `job_id`, `job_name`, `labels`, `repository`, `repository_id`, `running_on_avrea`, `started_at`, `state`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `--repo, -R <TEXT>` — Filter by repository (org/repo or rep-xxx). Pass --repo more than once to filter multiple repositories. Auto-detected from git remote if omitted. _(repeatable)_
- `--name <TEXT>` — Filter by job name (repeatable). _(repeatable)_
- `--status <CHOICE>` — Filter by state (queued, in_progress, completed) or conclusion (success, failure, ...). Repeatable. _(choices: `action_required`, `cancelled`, `completed`, `failure`, `in_progress`, `neutral`, `queued`, `skipped`, `stale`, `startup_failure`, `success`, `timed_out` · repeatable)_
- `--on-avrea / --shadowing` — Filter by Avrea-run vs shadowing jobs.
- `--ci-provider <CHOICE>` — Filter by CI engine. _(choices: `github_actions`, `gitlab_ci`, `avrea_ci`)_
- `-w, --workflow <TEXT>` — Filter by workflow ID (wfl-, repeatable). _(repeatable)_
- `--since <TEXT>` — Relative time window: '7d', '24h', etc.
- `-L, --limit <INTEGER RANGE>` — Max jobs to return. _(default: `20`)_
- `--cursor <TEXT>` — Pagination cursor from a previous response.
- `--order <CHOICE>` — Sort order. _(choices: `created_at.desc`, `created_at.asc` · default: `created_at.desc`)_
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

#### `avr job logs`

View logs for a job, grouped by step.

```sh
avr job logs [OPTIONS] JOB_ID
```

**Examples**

```sh
avr job logs job-abc123
avr job logs job-abc123 --failed
avr job logs job-abc123 --step "Build" --level error
avr job logs job-abc123 --follow
```

**Arguments**

- `JOB_ID`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug.
- `--failed` — Only show logs from failed steps.
- `--step <TEXT>` — Filter to a specific step by name.
- `--level <CHOICE>` — Filter by log level. _(choices: `debug`, `info`, `notice`, `warning`, `error`)_
- `--follow, -f` — Follow logs for in-progress jobs.
- `--all-levels` — Include diagnostic-level lines (hidden by default).
- `--no-pager` — Print directly to stdout instead of paging through `less`. Same as setting AVR_PAGER=''.

#### `avr job metrics`

Show CPU/memory/IO gauges for a job's VM.

```sh
avr job metrics [OPTIONS] JOB_ID
```

**Examples**

```sh
avr job metrics job-abc123
avr job metrics job-abc123 --source cpu --source network
avr job metrics job-abc123 --watch
```

**Arguments**

- `JOB_ID`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug.
- `--source <CHOICE>` — Metric source (repeatable). Defaults to cpu and memory. _(choices: `cpu`, `memory`, `filesystem`, `load`, `disk-io`, `disk-ops`, `network` · repeatable)_
- `--start <INTEGER>` — Start time (Unix seconds). Single-shot only; defaults to execution start.
- `--end <INTEGER>` — End time (Unix seconds). Single-shot only; defaults to execution end or now.
- `-w, --watch` — Stream live metrics until completion (Ctrl-C to exit).
- `--json` — Output raw metrics responses as JSON.

#### `avr job ssh`

SSH into a running job's VM.

```sh
avr job ssh [OPTIONS] JOB_ID
```

**Arguments**

- `JOB_ID`

**Options**

- `--print-command` — Print the SSH command instead of connecting.
- `--show-password` — Display the SSH password (use with caution).

#### `avr job view`

View a single job with its steps.

```sh
avr job view [OPTIONS] JOB_ID
```

**Examples**

```sh
avr job view job-abc123
avr job view job-abc123 --log-failed
avr job view job-abc123 --json conclusion,steps
avr job view job-abc123 --json '*' --jq '.steps[] | select(.conclusion=="failure")'
```

**JSON FIELDS**

`ci_provider`, `run_id`, `completed_at`, `conclusion`, `created_at`, `duration_seconds`, `platform_job_id`, `platform_run_id`, `platform`, `job_id`, `job_name`, `labels`, `repository`, `repository_id`, `running_on_avrea`, `started_at`, `state`, `steps`, `workflow_run`

**Arguments**

- `JOB_ID`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug.
- `--log` — Print full logs for the job.
- `--log-failed` — Print logs only for failed steps.
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.
- `--web` — Open in browser.
- `--no-pager` — Print logs directly to stdout instead of paging through `less`. Same as setting AVR_PAGER=''.

#### `avr job watch`

Watch active jobs with auto-refresh (Ctrl+C to stop).

```sh
avr job watch [OPTIONS]
```

**Options**

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified.
- `--repo, -R <TEXT>` — Filter by repository (org/repo or rep-xxx). Pass --repo more than once to filter multiple repositories. Auto-detected from git remote if omitted. _(repeatable)_
- `--name <TEXT>` — Filter by job name (repeatable). _(repeatable)_
- `--interval <INTEGER>` — Refresh interval in seconds. _(default: `5`)_
- `--ndjson` — Emit one JSON object per refresh (default when stdout isn't a TTY).

### `avr vm`

Manage long-running VMs (SSH/RDP/VNC).

```sh
avr vm [OPTIONS] COMMAND [ARGS]...
```

#### `avr vm bootstrap`

Set up a RUNNING VM with your dev essentials over SSH.

```sh
avr vm bootstrap [OPTIONS] VM_ID_OR_NAME
```

Each selected step runs on the VM and streams its output; bootstrap stops at
the first failure. Secrets (GitHub token, forwarded env values, agent
credentials) ride SSH stdin, never argv. A forwarded CLAUDE_CODE_OAUTH_TOKEN
is a year-long, subscription-wide bearer, so it is only carried under the
explicit --forward-agent-creds opt-in. Bootstrap changes survive pause
and resume on the preserved disk. Example:

```sh
avr vm bootstrap cvm-abc123 --setup-github --install claude,codex \
  --repo https://github.com/me/project --env AWS_REGION=eu-north-1
```

**Arguments**

- `VM_ID_OR_NAME`

**Options**

- `--org, -o <TEXT>` — Organization ID. Uses default org if not specified (see: avr config set org).
- `-i, --identity <PATH>` — SSH private key file. Sets IdentitiesOnly=yes, so ssh offers only this key and other configured identities, including matching keys in the agent.
- `--setup-github / --no-setup-github` — Forward your local `gh auth token` into the VM (gh auth login --with-token + gh auth setup-git).
- `--install <TEXT>` — Install an agent CLI (repeatable or comma-separated): claude, codex. _(repeatable)_
- `--forward-agent-creds` — Forward the installed agents' credentials from your environment (ANTHROPIC_API_KEY / CLAUDE_CODE_OAUTH_TOKEN / OPENAI_API_KEY). If claude has none, offers to run `claude setup-token`.
- `--install-avr` — Install the native avr release matching this CLI in ~/.local/bin (requires curl, tar and SHA-256 tooling).
- `--repo, -R <TEXT>` — Clone this git repo into the VM's home directory.
- `--ref <TEXT>` — Branch, refs/pull/&lt;number&gt;/head or 40-character commit SHA to check out after cloning (requires --repo). A pull request or commit is checked out detached. Tags are not supported.
- `--dotfiles <TEXT>` — Clone this dotfiles repo and run its installer.
- `--env <TEXT>` — Set an env var in the VM: KEY=VALUE, or a bare KEY to forward it from your environment. Repeatable. _(repeatable)_
- `--run <TEXT>` — Run a custom script last: an inline script, or @path to a file.
- `--print` — Print the ordered plan (secrets redacted) without running.

#### `avr vm capabilities`

List available operating systems, architectures, sizes, and quotas.

```sh
avr vm capabilities [OPTIONS]
```

**Options**

- `--org, -o <TEXT>` — Organization ID or slug.
- `--json` — Emit capabilities and quotas as JSON.

#### `avr vm create`

Create a long-running VM.

```sh
avr vm create [OPTIONS]
```

Provisioning is asynchronous: poll `avr vm show <id>` until the state is
RUNNING and endpoints are populated, or pass --wait to block until then and
print a ready-to-paste connect command with the password baked in. The
response carries a one-time password for the VM's local account; save it
now, it is never stored.

With --from-spawn-script it creates an agent sandbox for a coding-agent
vendor's work order instead, for that vendor's controller to run. For
example, as Claude Code's spawn-runner hook:

```sh
exec avr vm create --from-spawn-script claude-code --org <org-id>
```

Organization admins can pass --egress-rules inline or as @path to a JSON
file. Personal access tokens cannot set these rules. Use an array of up to
100 rule objects. Every rule requires action ("allow" or "deny"). A
non-default rule takes exactly one of fqdn (hostname) or cidr (IPv4 CIDR).
Protocol is "any" by default and also accepts "tcp", "udp" and "icmp".
TCP and UDP rules may set port_start and port_end to integers from 0 to
65535. One endpoint matches one port. Two form an inclusive range with
start at or below end. Omitting both matches all ports.

An optional is_default boolean defaults to false. At most one rule can
set it to true, with protocol "any" and no destination or ports. Agent
sandboxes always deny unmatched traffic. The first matching non-default
rule in array order wins. An optional nonnegative integer position is
ignored.

Save these rules as egress.json to allow HTTPS to the npm and PyPI
registries.

```sh
cat > egress.json <<'JSON'
[
  {"action":"allow","fqdn":"registry.npmjs.org","protocol":"tcp","port_start":443},
  {"action":"allow","fqdn":"pypi.org","protocol":"tcp","port_start":443},
  {"action":"allow","fqdn":"files.pythonhosted.org","protocol":"tcp","port_start":443}
]
JSON
```

Apply the file when creating or updating a VM.

```sh
avr vm create --name builder --os linux --size 2-vcpu --egress-rules @egress.json
avr vm update builder --egress-rules @egress.json
```

**Options**

- `--org, -o <TEXT>` — Organization ID. Uses default org if not specified (see: avr config set org).
- `--name <TEXT>` — Unique VM name. Generated by the server when omitted.
- `--os <CHOICE>` — Guest operating system. Required unless --from-spawn-script, which is always linux. _(choices: `linux`, `macos`, `windows`)_
- `--arch <TEXT>` — CPU architecture (see: avr vm capabilities). Defaults to the selected OS's default.
- `--idempotency-key <TEXT>` — Retry creates safely with the same organization-scoped key.
- `--https-port <INTEGER RANGE>` — Publish a guest port as public HTTPS. Repeatable; the first is default. _(repeatable)_
- `--os-version <TEXT>` — Guest OS version (e.g. ubuntu-26.04; see: avr vm capabilities). Defaults to the latest version for the chosen --os.
- `--size <TEXT>` — Hardware tier, e.g. 2-vcpu (see: avr vm capabilities). Availability: linux x86_64 1-32 vCPU, linux arm64 up to 16, macos 8/16, windows 2-16. Required unless --from-spawn-script, which defaults to 4-vcpu.
- `--ssh-key <TEXT>` — SSH public key, or @path to read one from a file. Repeatable. _(repeatable)_
- `--remote-desktop / --no-remote-desktop` — Enable a remote desktop: RDP (Windows, Linux) or VNC (macOS Screen Sharing). Availability depends on OS version; the server validates.
- `--ttl <TEXT>` — TTL before pause, or deletion when pause is unavailable (e.g. 8h, 7d, 1800s). Default 8h, max 7d.
- `--egress-rules <TEXT>` — Per-VM egress firewall rules as a JSON array, or @path to a JSON file.
- `--repo, -R <TEXT>` — Git repository (owner/repo) to preload into the VM at boot. Best-effort; the checkout is warmed from Avrea's mirror when available.
- `--ref <TEXT>` — Branch, refs/pull/&lt;number&gt;/head or 40-character commit SHA to preload (default: the repository's default branch). Requires --repo. Tags are not supported.
- `--fetch-depth <INTEGER RANGE>` — Git history to preload with --repo, like actions/checkout fetch-depth: 1 (default) = branch tip, N = N commits, 0 = all branches and tags.
- `--disable-cache <TEXT>` — Disable a build/CI cache on this VM (repeatable, or comma-separated). Narrowing only: a VM can turn off an inherited cache but not turn one on. e.g. gha, packages, bazel, gradle, maven, turbo, nx, go-build (or a raw cache.&lt;name&gt;.enabled key). Repository-scoped caches require --repo. _(repeatable)_
- `--wait` — Wait until the VM is RUNNING, then print a ready-to-paste connect command with the password baked in.
- `--wait-timeout <INTEGER>` — Seconds to wait when --wait is set. _(default: `300`)_
- `--json` — Emit the raw API response (VM plus one-time password) as JSON.
- `--from-spawn-script <CHOICE>` — Run as a coding-agent vendor controller's spawn script: read the work order the controller passes in its environment, create an agent sandbox that starts the vendor's worker, print its ID, and exit 0 when created or already created, 1 to have the vendor retry, 2 or higher when refused. Needs an organization ID (org-...) from --org or the default org. _(choices: `claude-code`)_

#### `avr vm delete`

Delete a VM.

```sh
avr vm delete [OPTIONS] VM_ID_OR_NAME
```

Delete a VM. Asynchronous while live: shows DELETING until the node confirms the stop.

**Arguments**

- `VM_ID_OR_NAME`

**Options**

- `--org, -o <TEXT>` — Organization ID. Uses default org if not specified (see: avr config set org).
- `--yes, -y` — Skip the confirmation prompt.
- `--wait` — Wait until the VM is fully deleted before returning.
- `--wait-timeout <INTEGER>` — Seconds to wait when --wait is set. _(default: `300`)_
- `--json` — Emit the raw API response as JSON.

#### `avr vm firewall`

Watch firewall blocks on a running VM or agent sandbox.

```sh
avr vm firewall [OPTIONS] VM_ID_OR_NAME
```

Watch firewall blocks on a running VM or agent sandbox until its run ends. Pass the VM ID or display name. Each snapshot shows recent denied DNS names and cumulative packet and byte counts by IP firewall rule. Destination IPs of dropped packets are unavailable.

**Arguments**

- `VM_ID_OR_NAME` — VM ID or display name.

**Options**

- `--org, -o <TEXT>` — Organization ID or slug.
- `--json` — Emit the full live snapshot, including top destinations, as one JSON object per line.

#### `avr vm fork`

Boot a copy of a PAUSED VM's disk; the source remains paused.

```sh
avr vm fork [OPTIONS] VM_ID_OR_NAME
```

Copies the source's machine configuration and disk, including its SSH host
keys and password, but discards memory state. A password that a personal
access token set or received may be replaced without returning its
replacement. No password is returned; use update --rotate-password if
needed. Requires admin access to the source.

**Arguments**

- `VM_ID_OR_NAME`

**Options**

- `--name <TEXT>` — Fork name. Defaults to a name derived from the source.
- `--ttl <TEXT>` — Fork TTL (e.g. 8h, 7d). Default 8h, max 7d.
- `--org, -o <TEXT>` — Organization ID or slug.
- `--wait` — Wait for the fork to become connectable.
- `--wait-timeout <INTEGER RANGE>` — Seconds to wait when --wait is set. _(default: `300`)_
- `--json` — Emit the fork VM as JSON.

#### `avr vm list`

List the organization's VMs, newest first (deleted ones excluded).

```sh
avr vm list [OPTIONS]
```

**Options**

- `--org, -o <TEXT>` — Organization ID. Uses default org if not specified (see: avr config set org).
- `--state <CHOICE>` — Filter by lifecycle state. _(choices: `PENDING`, `STARTING`, `RUNNING`, `PAUSING`, `PAUSED`, `STOPPING`, `DELETING`, `FAILED`)_
- `--scope <CHOICE>` — Visible VMs or only your own. _(choices: `all`, `mine` · default: `all`)_
- `--sandbox / --no-sandbox` — Agent sandboxes only, or human-created VMs only.
- `-L, --limit <INTEGER RANGE>` — Max VMs to return. _(default: `50`)_
- `--cursor <TEXT>` — Pagination cursor from a previous response.
- `--json` — Emit the VM list as JSON.

#### `avr vm metrics`

Show CPU/memory/IO metrics for a VM's current or last run.

```sh
avr vm metrics [OPTIONS] VM_ID_OR_NAME
```

**Arguments**

- `VM_ID_OR_NAME`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug.
- `--source <CHOICE>` — Metric source. Repeatable; defaults to cpu and memory. _(choices: `cpu`, `memory`, `filesystem`, `load`, `disk-io`, `disk-ops`, `network` · repeatable)_
- `--start <INTEGER>` — Start time in Unix seconds (single-shot only).
- `--end <INTEGER>` — End time in Unix seconds (single-shot only).
- `--watch, -w` — Stream live metrics until the run completes; Ctrl-C to exit.
- `--json` — Emit metrics JSON; watch emits one snapshot per line.

#### `avr vm pause`

Pause a RUNNING Linux x86_64 VM while preserving its disk.

```sh
avr vm pause [OPTIONS] VM_ID_OR_NAME
```

By default the snapshot is disk-only: the filesystem survives, but resume
performs a fresh boot and running processes do not. Pass --memory to also
preserve guest memory and continue processes from where they stopped.

**Arguments**

- `VM_ID_OR_NAME`

**Options**

- `--org, -o <TEXT>` — Organization ID. Uses default org if not specified (see: avr config set org).
- `--memory` — Include guest memory and device state so running processes continue on resume.
- `--wait` — Wait until the VM reaches PAUSED before returning.
- `--wait-timeout <INTEGER>` — Seconds to wait when --wait is set. _(default: `300`)_
- `--json` — Emit the raw API response as JSON.

#### `avr vm port-forward`

Forward one or more local ports to TCP ports on the VM over SSH.

```sh
avr vm port-forward [OPTIONS] VM_ID_OR_NAME
```

The generic primitive behind `avr vm rdp` / `avr vm vnc`: opens
127.0.0.1:&lt;local&gt; -&gt; &lt;VM&gt;:&lt;guest&gt; through the VM's SSH endpoint for each
--port, and holds them open until Ctrl-C. Bring your own client.

```sh
avr vm port-forward cvm-abc123 --port 8080
avr vm port-forward cvm-abc123 --port 8080 --port 5432 --port 9000:3000
```

**Arguments**

- `VM_ID_OR_NAME`

**Options**

- `--org, -o <TEXT>` — Organization ID. Uses default org if not specified (see: avr config set org).
- `--port <TEXT>` — Guest TCP port to forward, optionally with a local bind port (e.g. 8080 or 9000:8080). Repeatable. _(repeatable · required)_
- `--local-port <INTEGER RANGE>` — Local port to bind for a single bare --port (with multiple ports, use --port LOCAL:GUEST instead).
- `-i, --identity <PATH>` — SSH private key file. Sets IdentitiesOnly=yes, so ssh offers only this key and other configured identities, including matching keys in the agent.
- `--print` — Print the ssh command and exit, without opening the tunnel.

#### `avr vm rdp`

Open an RDP desktop on a Windows or Linux VM over an SSH tunnel.

```sh
avr vm rdp [OPTIONS] VM_ID_OR_NAME
```

Forwards a local port to the guest's RDP service (:3389) through the VM's
SSH endpoint, so the desktop is never exposed publicly. Holds the tunnel
open until Ctrl-C; pass --launch to also start a local RDP client.

**Arguments**

- `VM_ID_OR_NAME`

**Options**

- `--org, -o <TEXT>` — Organization ID. Uses default org if not specified (see: avr config set org).
- `--local-port <INTEGER RANGE>` — Local port to bind (default: an unused port).
- `-i, --identity <PATH>` — SSH private key file. Sets IdentitiesOnly=yes, so ssh offers only this key and other configured identities, including matching keys in the agent.
- `--launch / --no-launch` — Also start a local RDP client, instead of just printing the connect command.
- `--print` — Print the tunnel and client commands and exit, without opening the tunnel.

#### `avr vm resume`

Resume a PAUSED VM from its preserved snapshot.

```sh
avr vm resume [OPTIONS] VM_ID_OR_NAME
```

The existing password remains unless resume withdraws credentials supplied
to a personal access token. Use update --rotate-password to obtain a fresh
one. If a memory restore cannot complete, retry with --discard-memory to
boot the preserved disk without restoring running processes.

**Arguments**

- `VM_ID_OR_NAME`

**Options**

- `--org, -o <TEXT>` — Organization ID. Uses default org if not specified (see: avr config set org).
- `--discard-memory` — Ignore saved memory state and fresh-boot the preserved disk (recovery for a stuck memory restore).
- `--wait` — Wait until the VM is RUNNING and connectable.
- `--wait-timeout <INTEGER>` — Seconds to wait when --wait is set. _(default: `300`)_
- `--json` — Emit the raw API response as JSON.

#### `avr vm rotate-https-label`

Replace public HTTPS URLs to invalidate leaked URLs.

```sh
avr vm rotate-https-label [OPTIONS] VM_ID_OR_NAME
```

Routes change once ingress applies the rotation. On a running VM,
AVREA_SANDBOX_URL (in new login shells) and /vm/info follow within seconds;
a paused VM picks up the new URLs at resume.

**Arguments**

- `VM_ID_OR_NAME`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug.
- `--json` — Emit the updated VM as JSON.

#### `avr vm show`

Show a VM's details, including connection endpoints and egress rules.

```sh
avr vm show [OPTIONS] VM_ID_OR_NAME
```

**Arguments**

- `VM_ID_OR_NAME`

**Options**

- `--org, -o <TEXT>` — Organization ID. Uses default org if not specified (see: avr config set org).
- `--json` — Emit the full VM record (with egress rules) as JSON.

#### `avr vm ssh`

Open an SSH session to a RUNNING VM, or run a command on it.

```sh
avr vm ssh [OPTIONS] VM_ID_OR_NAME [SSH_ARGS]...
```

With no extra arguments this opens an interactive session. Anything after
`--` is run as a remote command instead, e.g.:

```sh
avr vm ssh cvm-abc123 -- uname -a
```

A one-off `-- <cmd>` runs in a non-login shell that sources no startup files,
so it won't see env forwarded by `avr vm bootstrap`. Pass `--login` to run it
in a login shell instead (e.g. so `claude` finds its subscription token):

```sh
avr vm ssh cvm-abc123 --login -- claude -p 'summarize the repo'
```

Pass `--session <name>` to attach to (or create) a persistent tmux session,
so the shell and any long-running process in it survive a dropped
connection; reconnect with the same name to resume where you left off. A
`-- <cmd>` given with --session runs only when the session is first created;
reattaching to an existing session resumes it and does not rerun the command.

When the VM's endpoint publishes a host key it is pinned, so the first
connect neither prompts nor is spoofable. If the endpoint has no host key,
`avr` prints a warning and falls back to trust-on-first-use, so this
spoofing protection is conditional rather than guaranteed. For
port-forwarding use `avr vm port-forward`.

**Arguments**

- `VM_ID_OR_NAME`
- `[SSH_ARGS...]`

**Options**

- `--org <TEXT>` — Organization ID. Uses default org if not specified (see: avr config set org).
- `-i, --identity <PATH>` — SSH private key file. Sets IdentitiesOnly=yes, so ssh offers only this key and other configured identities, including matching keys in the agent.
- `--session <TEXT>` — Attach to (or create) a persistent tmux session by this name, so the shell and any long-running process in it survive a dropped connection. Reconnect with the same --session. A `-- <cmd>` runs only when the session is created, not on reattach.
- `--login` — Run the `-- <cmd>` in a login shell (bash -lc) so it sees bootstrap-forwarded env like CLAUDE_CODE_OAUTH_TOKEN. Needed for a non-interactive command; a plain `ssh host cmd` shell sources nothing.
- `--print` — Print the ssh command instead of running it.

#### `avr vm ssh-config`

Print (or --append) an ssh_config Host block for a RUNNING VM.

```sh
avr vm ssh-config [OPTIONS] VM_ID_OR_NAME
```

Reach the VM with plain `ssh`, scp/rsync, and VS Code / Cursor Remote-SSH,
host key pinned, without wrapping each tool. Redirect it yourself:

```sh
avr vm ssh-config cvm-abc123 >> ~/.ssh/config
```

or let --append manage the block for you (idempotent — re-run after a
resume to refresh the endpoint in place):

```sh
avr vm ssh-config cvm-abc123 --append
```

The block references a dedicated known_hosts file that this command writes
the pinned host key into (one entry per VM). If the endpoint publishes no
host key, the block falls back to accept-new (trust-on-first-use) and a
warning is printed.

**Arguments**

- `VM_ID_OR_NAME`

**Options**

- `--org, -o <TEXT>` — Organization ID. Uses default org if not specified (see: avr config set org).
- `-i, --identity <PATH>` — IdentityFile to write into the block, with IdentitiesOnly yes.
- `--host-alias <TEXT>` — Host alias for the block (default: avr-&lt;vm-id&gt;).
- `--known-hosts-file <PATH>` — Where to pin the host key (default: ~/.ssh/avr_known_hosts).
- `--append` — Write the block into your SSH config (default: ~/.ssh/config) instead of printing it, replacing any prior block for the same alias in place.
- `--config-file <PATH>` — SSH config file for --append (default: ~/.ssh/config).

#### `avr vm update`

Update a VM's name, TTL, or SSH keys, or rotate its password.

```sh
avr vm update [OPTIONS] VM_ID_OR_NAME
```

Use avr vm pause, avr vm resume, or avr vm delete for lifecycle changes.

--egress-rules replaces the entire VM rule list. Pass [] to clear it.
See avr vm create --help for the JSON format and an example.

**Arguments**

- `VM_ID_OR_NAME`

**Options**

- `--org, -o <TEXT>` — Organization ID. Uses default org if not specified (see: avr config set org).
- `--name <TEXT>` — New display name.
- `--ttl <TEXT>` — Extend the TTL window from now (e.g. 8h, 7d). Max 7d.
- `--ssh-key <TEXT>` — Replace stored SSH public keys (literal or @path). Repeatable. Applies live on a RUNNING VM, otherwise at next resume. _(repeatable)_
- `--rotate-password` — Provision a fresh one-time password (returned in the response).
- `--egress-rules <TEXT>` — Replace the per-VM egress rules with this JSON array (or @path to a file).
- `--json` — Emit the raw API response as JSON.
- `--https-port <INTEGER RANGE>` — Replace public HTTPS ports. Repeatable; applies live on a RUNNING VM, otherwise at next start or resume. _(repeatable)_
- `--clear-https-ports` — Publish no HTTPS ports. Applies live on a RUNNING VM, otherwise at next start or resume.

#### `avr vm usage`

Show usage metering (runtime / vCPU / memory seconds) per VM.

```sh
avr vm usage [OPTIONS]
```

Each power-on cycle's window is clipped to the requested period and summed.
Deleted VMs are included: usage survives deletion.

**Options**

- `--org, -o <TEXT>` — Organization ID. Uses default org if not specified (see: avr config set org).
- `--start <DATETIME>` — Inclusive period start (default: 30 days ago).
- `--end <DATETIME>` — Exclusive period end (default: now).
- `--json` — Emit the usage report as JSON.

#### `avr vm vnc`

Open a VNC desktop on a macOS VM (Screen Sharing) over an SSH tunnel.

```sh
avr vm vnc [OPTIONS] VM_ID_OR_NAME
```

Forwards a local port to the guest's Screen Sharing service (:5900) through
the VM's SSH endpoint, so the desktop is never exposed publicly. Holds the
tunnel open until Ctrl-C; pass --launch to also open Screen Sharing.

**Arguments**

- `VM_ID_OR_NAME`

**Options**

- `--org, -o <TEXT>` — Organization ID. Uses default org if not specified (see: avr config set org).
- `--local-port <INTEGER RANGE>` — Local port to bind (default: an unused port).
- `-i, --identity <PATH>` — SSH private key file. Sets IdentitiesOnly=yes, so ssh offers only this key and other configured identities, including matching keys in the agent.
- `--launch / --no-launch` — Also start a local VNC client (macOS Screen Sharing), instead of just printing the connect command.
- `--print` — Print the tunnel and client commands and exit, without opening the tunnel.

### `avr build`

Build container images remotely with docker buildx on Avrea builders.

```sh
avr build [OPTIONS] [BUILDX_ARGS]...
```

Mirrors `docker build`: every flag not listed below is forwarded verbatim
to `docker buildx build` running against buildkitd in an ephemeral Avrea
builder VM, so `-t`, `--push`, `--build-arg`, `-f`, `--output` etc. all
behave as they do locally. Registry credentials come from your local
`docker login` and are forwarded per build; Avrea never stores them.

Requires either a local docker CLI with buildx, or podman plus the
standalone docker-buildx binary; with both installed podman is used
unless --engine docker (or AVR_BUILD_ENGINE=docker) is given. With podman,
`--load` goes into podman's image store and `podman login` credentials are
used for --push. Also requires an authenticated `avr` client and the
OpenSSH client.

Without --platform the image is built for this machine's CPU
architecture, as `docker build` does: linux/arm64 on Apple silicon and
other ARM machines, linux/amd64 on x86. Pass --platform to build for
another architecture, such as linux/amd64 for an x86 server.

The repository (--repo, AVR_REPO, or auto-detected from the git remote)
only scopes the build cache. It is optional: without one, or when the
auto-detected repository isn't connected to the org, the build runs
without a repo-scoped cache.

With a repository, layers are cached in Avrea's GHA cache (BuildKit's
type=gha backend, mode=max), scoped per Dockerfile path, --target and
platform. The first build reads the default branch's CI cache; writes go
to a builder-only scope that CI never reads. Passing any --cache-from or
--cache-to replaces these defaults.

**Examples**

```sh
avr build -t myimage .
avr build --push -t registry.avrea.com/acme/app:latest .
avr build --platform linux/amd64,linux/arm64 --push -t acme/app .
avr build --size 8-vcpu --build-arg VERSION=1.2 -t app .
```

Like `docker build`, a single-platform build without --push or --output
is loaded into the local image store (docker, or podman through its API
socket); pass `--output type=cacheonly` to skip that. A `Containerfile`
in the build context is used when there is no `Dockerfile`. Like
`podman build`, the build context defaults to the current directory.

Multi-platform builds create one builder session per architecture and
require --push or --output (a manifest list cannot be loaded into the
local docker daemon).

The builder sessions are deleted when the build exits, also on Ctrl-C.
`avr builder list` shows sessions a killed client left behind.

When token-authenticated builds are enabled for your organization, a
token with VM creation permission can run `avr build`. Each requested
platform uses one VM creation or active VM slot under the token's
existing limit. The token can list, inspect, and stop its own builder
sessions. Attaching a repository requires read access to that
repository. The build inherits the token's cache and package
restrictions.

**Arguments**

- `[BUILDX_ARGS...]`

**Options**

- `--platform <TEXT>` — Target platform(s): linux/amd64 and/or linux/arm64, comma-separated or repeated. Each platform builds natively on its own builder VM. Defaults to this machine's architecture. _(repeatable)_
- `--repo, -R <TEXT>` — Repository the build belongs to (org/repo or rep-...); scopes the build cache. Optional — auto-detected from the git remote if omitted.
- `--org <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `--size <CHOICE>` — Builder VM size (per platform). _(choices: `1-vcpu`, `2-vcpu`, `4-vcpu`, `8-vcpu`, `16-vcpu`, `32-vcpu` · default: `4-vcpu`)_
- `--ttl <TEXT>` — Builder session TTL, e.g. 30m or 2h. Default 1h, max 8h.
- `--keep-sessions` — Debug: leave the builder sessions running after the build instead of deleting them.
- `--provision-timeout <INTEGER>` — Seconds to wait for builder VMs to become reachable. _(default: `300`)_
- `--engine <CHOICE>` — Local container tooling: docker (docker CLI + buildx plugin) or podman (podman + standalone docker-buildx). auto prefers podman when both are available. Env: AVR_BUILD_ENGINE. _(choices: `auto`, `docker`, `podman` · default: `auto` · env: `AVR_BUILD_ENGINE`)_

### `avr builder`

Manage remote builder sessions.

```sh
avr builder [OPTIONS] COMMAND [ARGS]...
```

Builder sessions are the ephemeral VMs behind `avr build`. `avr build`
normally creates and deletes its own, but a crashed client leaves its
session running until the TTL expires — `list` finds those, `stop`
reclaims them (and their quota) immediately.

#### `avr builder list`

List builder sessions, newest first.

```sh
avr builder list [OPTIONS]
```

Sessions are never hard-deleted, so terminal (STOPPED/FAILED) sessions
keep appearing here; filter with --state RUNNING to see only live ones.
Non-admin members see only their own sessions.

**Examples**

```sh
avr builder list
avr builder list --state RUNNING
avr builder list --json builder_session_id,state,stop_at
```

**JSON FIELDS**

`builder_session_id`, `cpu_count`, `created_at`, `disk_gb`, `memory_mb`, `platform`, `repository_full_name`, `state`, `state_reason`, `stop_at`, `updated_at`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `--state <CHOICE>` — Filter by state. _(choices: `PENDING`, `STARTING`, `RUNNING`, `STOPPING`, `STOPPED`, `FAILED`)_
- `-L, --limit <INTEGER RANGE>` — Max sessions. _(default: `50`)_
- `--cursor <TEXT>` — Pagination cursor from a previous response.
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

#### `avr builder stop`

Stop a builder session, reclaiming its VM and quota slot.

```sh
avr builder stop [OPTIONS] SESSION_ID
```

Asynchronous while the VM is live: the session shows STOPPING until the
node confirms teardown. Stopping is idempotent — repeating it on an
already-stopped session succeeds.

**Arguments**

- `SESSION_ID`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `--yes, -y` — Skip the confirmation prompt.
- `--json` — Emit the raw API response as JSON.

### `avr workflow`

List and view workflow definitions.

```sh
avr workflow [OPTIONS] COMMAND [ARGS]...
```

#### `avr workflow group`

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

##### `avr workflow group clear`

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

- `WORKFLOW`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `--repo, -R <TEXT>` — Repository (org/repo or rep-xxx). Auto-detected from git remote when WORKFLOW is a filename or display name.
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

##### `avr workflow group set`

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

- `WORKFLOW`
- `GROUP`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `--repo, -R <TEXT>` — Repository (org/repo or rep-xxx). Auto-detected from git remote when WORKFLOW is a filename or display name.
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

#### `avr workflow list`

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

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `--repo, -R <TEXT>` — Filter by repository (org/repo or rep-xxx ID, repeatable). _(repeatable)_
- `--since <TEXT>` — Time window: '30d', '7d', '24h', or 'all'. _(default: `30d`)_
- `-L, --limit <INTEGER RANGE>` — Max workflows to show. _(default: `20`)_
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

#### `avr workflow run`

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

- `WORKFLOW`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug.
- `--repo, -R <TEXT>` — Repository (org/repo or rep-xxx). Auto-detected from git remote if omitted.
- `-r, --ref <TEXT>` — Branch or tag to run at. Defaults to the repository's default branch.
- `-f, --raw-field <TEXT>` — Workflow input: key=value (repeatable). _(repeatable)_
- `--json` — Read a JSON object of inputs from stdin.
- `-w, --watch / -W, --no-watch` — Poll for the new run and watch it until completion. Pass --no-watch / -W to return immediately. _(default: `True`)_
- `--exit-status` — With --watch, exit non-zero if the run failed.
- `--interval <INTEGER>` — With --watch, refresh interval in seconds; every second instead before the run has jobs and while a job is queued. _(default: `3`)_
- `--idempotency-key <UUID>` — For Avrea CI, reuse this key to retry or resume the same dispatch; not with --local-head or --local-changes.
- `--ndjson` — Write JSON events to stdout: the snapshot, the dispatch, then the watched run.
- `--local-head` — Run an Avrea CI workflow at the local HEAD commit, pushed or not.
- `--local-changes` — Run an Avrea CI workflow at HEAD plus staged and unstaged changes to tracked files.
- `--include-untracked` — With --local-changes, also include files that are neither tracked nor ignored.
- `--allow-untracked-secrets` — With --include-untracked, include files whose names suggest secrets.
- `--allow-large-untracked` — With --include-untracked, include more than 50 MiB of untracked content.
- `--event <CHOICE>` — Event a run at local state simulates. _(choices: `push`, `pull_request`, `workflow_dispatch`)_

#### `avr workflow view`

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

- `WORKFLOW`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug.
- `--repo, -R <TEXT>` — Repository (org/repo or rep-xxx). Auto-detected from git remote when WORKFLOW is a filename or display name.
- `--since <TEXT>` — Time window: '30d', '7d', '24h', or 'all'. _(default: `30d`)_
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.
- `--web` — Open in browser.

### `avr cache`

Inspect and manage the Avrea build cache.

```sh
avr cache [OPTIONS] COMMAND [ARGS]...
```

#### `avr cache delete`

Delete cache entries by key name or all entries.

```sh
avr cache delete [OPTIONS]
```

Exactly one of --key or --all must be provided.
When using --key, --type is required to scope the deletion.
With --all, the purge runs asynchronously; the command reports its status.

**Examples**

```sh
avr cache delete --repo rep-abc123 --type gha --key "node_modules" --ref refs/heads/main --yes
avr cache delete --repo rep-abc123 --all --yes
```

**Options**

- `--repo, -R <TEXT>` — Repository (org/repo or rep-xxx). Auto-detected from git remote if omitted.
- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `--type <TEXT>` — Cache type (required with --key, e.g. gha, bazel, sccache).
- `--key <TEXT>` — Delete entries matching this cache key name.
- `--ref <TEXT>` — Ref to narrow deletion scope (used by gha).
- `--all` — Delete ALL cache entries for the repository.
- `--yes, -y` — Skip confirmation prompt.

#### `avr cache list`

List cache entries for a repository.

```sh
avr cache list [OPTIONS]
```

List cache entries for a repository.
Large caches use cursor pagination; follow the next-page hint on stderr.
Sort order and offsets apply only to smaller, sorted result sets.

**Examples**

```sh
avr cache list --repo rep-abc123
avr cache list --repo rep-abc123 --type gha --limit 50
avr cache list --repo rep-abc123 --key "node_modules" --ref refs/heads/main
avr cache list --repo rep-abc123 --json key,size_bytes,created_at
```

**JSON FIELDS**

`cache_type`, `created_at`, `hit_count`, `key`, `last_accessed_at`, `ref`, `size_bytes`, `version`

**Options**

- `--repo, -R <TEXT>` — Repository (org/repo or rep-xxx). Auto-detected from git remote if omitted.
- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `--type <TEXT>` — Filter by cache type (e.g. gha, bazel, turbo, rclone).
- `--key <TEXT>` — Filter by key prefix.
- `--ref <TEXT>` — Filter by exact ref match.
- `-L, --limit <INTEGER RANGE>` — Max entries to return. _(default: `100`)_
- `--offset <INTEGER RANGE>` — Number of entries to skip in sorted results. _(default: `0`)_
- `--cursor <TEXT>` — Pagination cursor for large caches. Cannot combine with --offset.
- `--order <CHOICE>` — Sort order. _(choices: `created_at.desc`, `created_at.asc` · default: `created_at.desc`)_
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.
- `--web` — Open in browser.

#### `avr cache usage`

Show cache usage summary for a repository.

```sh
avr cache usage [OPTIONS]
```

**Examples**

```sh
avr cache usage --repo rep-abc123
avr cache usage --repo rep-abc123 --json '*'
```

**JSON FIELDS**

`by_type`, `over_quota`, `quota_bytes`, `total_size_bytes`

**Options**

- `--repo, -R <TEXT>` — Repository (org/repo or rep-xxx). Auto-detected from git remote if omitted.
- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

### `avr tests`

Read recorded tests: a job's results, repository search and ranking, one test's history and one result.

```sh
avr tests [OPTIONS] COMMAND [ARGS]...
```

Use avr tests RUN_OR_JOB (or avr tests list RUN_OR_JOB) for one job's
tests, timings and failure messages. Accepts Avrea run/job IDs,
GitHub run IDs and run or job URLs, and Avrea console run URLs.
A single-job run is selected automatically. Use --job NAME to select
one job from a run with several jobs.

Use avr tests search to find tests across a repository's reports,
avr tests rank to rank them by mean duration or failed reports,
avr tests history for one test's earlier runs, and avr tests view
for one result's failure summary and when its failure started.

#### `avr tests history`

Read one test's recorded runs in a repository, newest first.

```sh
avr tests history [OPTIONS] TEST
```

TEST is a test name. An exact name is preferred over tests that only
contain it. When several recorded tests match, the command lists them
with the test ID and configuration to pass instead; it never picks one.
If some reports were not searched, only an exact name can be selected.

Each row is one report: how often the test passed, failed, errored or
was skipped in it, the mean recorded duration (none when the test
recorded no duration) and the job that ran it. Open a row's job with
avr tests JOB --test NAME to read its failure message.

Reports still being prepared are marked; a read that stops early does
not mean the test never ran. Continue with --cursor for older runs.

**JSON FIELDS**

`configuration_digest`, `data`, `identity`, `organization_id`, `pagination`, `repository_id`, `scope`, `status`, `test_id`

**Arguments**

- `TEST`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug. Defaults to the configured organization.
- `--repo, -R <TEXT>` — Repository (owner/name or rep-ID). Defaults to the current git repository.
- `--configuration <TEXT>` — Configuration digest of the test; required with a test ID.
- `-L, --limit <INTEGER RANGE>` — Maximum recorded runs to return. _(default: `20`)_
- `--cursor <TEXT>` — Continue from a previous response's next_cursor.
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

#### `avr tests list`

Read one job's latest confirmed execution, or every job of a run.

```sh
avr tests list [OPTIONS] RUN_OR_JOB
```

RUN_OR_JOB accepts the same run references as avr run view, or an Avrea
job ID (job-). A run selects one job: --job NAME must match exactly one,
and without it a run must have one job. A GitHub job URL selects that job
first; --job must also match it.

--all-jobs reads every job of RUN instead, job by job, each at its latest
execution, and lists the jobs with their counts. --status failed --status
errored finds a run's failures. A job whose results could not be read is
named with the command that reads it alone; the rest of the run is still
listed. With --test, --suite or --class, a named job may in fact be
complete.

Names, outcomes, recorded durations and available failure messages are
shown together, and each failed or errored row is followed by the
avr tests view command that reads when it started failing.
A failed test is data, not a command error. Missing,
pending, partial and expired evidence are reported explicitly; an older
execution is never substituted. Complete describes collected reports.

Use --json '*' for the complete response or --json FIELDS to select
fields. Continue with --cursor when pagination.next_cursor is present.
All outcomes are included by default. Repeat --status to match any selected
outcome, for example --status failed --status errored. Names match literally
and combine with the status selection using AND. Every matching
occurrence is retained, including duplicate names. A continuation means
more of the report remains to be searched, not necessarily more matches.
API refusal or a changed report fails the command without partial output.

Counts cover all recorded occurrences before filtering, including repeats.
Unknown counts stay unknown. Use --summary for counts and collection state
without downloading results; it cannot combine with test filters, --cursor
or an explicit --limit. Indexing, unavailable and limited listings do not
mean no tests were reported.

**JSON FIELDS**

`commit_sha`, `counts`, `data`, `execution_id`, `filters`, `job_id`, `observed_at`, `organization_id`, `pagination`, `reason`, `reporting_state`, `repository_id`, `status`, `total_count`

**Arguments**

- `RUN_OR_JOB`

**Options**

- `--job <TEXT>` — Select one run job by case-insensitive name substring.
- `--org, -o <TEXT>` — Organization ID or slug. Defaults to the configured organization.
- `--repo, -R <TEXT>` — Repository (owner/name or rep-ID). Defaults to the job's or run's repository.
- `-L, --limit <INTEGER RANGE>` — Maximum occurrences to return; short pages are followed, up to 20 result pages. _(default: `100`)_
- `--cursor <TEXT>` — Continue from a previous response's next_cursor with the same filters.
- `--test <TEXT>` — Exact test name (case-sensitive; no wildcards).
- `--suite <TEXT>` — Exact suite name; combined with other filters using AND.
- `--class <TEXT>` — Exact nonempty class name.
- `--status <CHOICE>` — Recorded test outcome (repeatable; matches any selected outcome). _(choices: `passed`, `failed`, `skipped`, `errored` · repeatable)_
- `--summary` — Show report counts and collection state without downloading test results.
- `--all-jobs` — Read every job of RUN, job by job, instead of selecting one.
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

#### `avr tests rank`

Rank a repository's tests by mean duration or failed reports.

```sh
avr tests rank [OPTIONS] [QUERY]
```

Each row is one test under one job configuration, with statistics over
the repository's most recent reports: in how many it failed or errored,
out of those where it ran, and its mean and longest duration. Durations
are test time, not job time. A later passing attempt of the same job is
another report.

The statistics describe the reports listed in the header, not the whole
retained history; the header says when older reports were left out.
Use avr tests history for one test's earlier runs.

--order duration_mean_ms.desc ranks the longest mean duration first and
failed_reports.desc the tests that failed in the most reports. QUERY,
--status, --framework and --min-duration select tests as avr tests search
does. --status and --min-duration keep the tests with such a result and
show the newest one; every searched report still counts.

Each failed or errored row is followed by the avr tests view command
that reads its failure summary and when it started failing. Use
--json '*' for every row's result ID.

**JSON FIELDS**

`data`, `filters`, `order`, `organization_id`, `pagination`, `repository_id`, `scope`, `status`, `truncated`

**Arguments**

- `[QUERY]`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug. Defaults to the configured organization.
- `--repo, -R <TEXT>` — Repository (owner/name or rep-ID). Defaults to the current git repository.
- `--order <CHOICE>` — Ranking order. _(choices: `duration_mean_ms.desc`, `failed_reports.desc` · default: `duration_mean_ms.desc`)_
- `-L, --limit <INTEGER RANGE>` — Maximum tests to return; short pages are followed, up to 20 result pages. _(default: `50`)_
- `--cursor <TEXT>` — Continue from a previous response's next_cursor with the same query, order and filters.
- `--status <CHOICE>` — Rank only tests with a result of one of these outcomes (repeatable); every searched report still counts. _(choices: `passed`, `failed`, `skipped`, `errored` · repeatable)_
- `--framework <CHOICE>` — Test framework (repeatable; matches any selected framework). _(choices: `pytest`, `vitest`, `jest`, `go`, `junit`, `playwright`, `bun`, `rust` · repeatable)_
- `--min-duration <TEXT>` — Only tests with a result at least this long: e.g. 500ms, 2s, 1m, or a number of milliseconds. 1 ms to 99,999,999 ms.
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

#### `avr tests search`

Search the tests recorded for a repository.

```sh
avr tests search [OPTIONS] [QUERY]
```

Search the tests recorded for a repository, newest report first.

Each row is a test's latest recorded result across the repository's
retained reports. QUERY matches a substring of the test name, suite or
class, case-insensitively and literally. Repeat --status to match any
selected outcome, for example --status failed --status errored. With
--status, each row is the test's most recent result with a selected
outcome, so a test that has passed since still appears.
--framework keeps tests of the selected frameworks, and --min-duration
keeps tests with a result at least that long, listing that result.

The header reports how many reports were searched and their time range.
Reports still being indexed or unavailable are counted, not hidden; a
test absent from an incomplete search may still be recorded.

Each failed or errored row is followed by the avr tests view command
that reads its failure summary and when it started failing. Read a
test's earlier runs with avr tests history. Use --json '*' for test
IDs, configuration digests and result IDs.

**JSON FIELDS**

`data`, `filters`, `organization_id`, `pagination`, `repository_id`, `scope`, `status`, `truncated`

**Arguments**

- `[QUERY]`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug. Defaults to the configured organization.
- `--repo, -R <TEXT>` — Repository (owner/name or rep-ID). Defaults to the current git repository.
- `-L, --limit <INTEGER RANGE>` — Maximum tests to return; short pages are followed, up to 20 result pages. _(default: `50`)_
- `--cursor <TEXT>` — Continue from a previous response's next_cursor with the same query and filters.
- `--status <CHOICE>` — Show each test's most recent result with one of these outcomes (repeatable). A test that has passed since still appears. _(choices: `passed`, `failed`, `skipped`, `errored` · repeatable)_
- `--framework <CHOICE>` — Test framework (repeatable; matches any selected framework). _(choices: `pytest`, `vitest`, `jest`, `go`, `junit`, `playwright`, `bun`, `rust` · repeatable)_
- `--min-duration <TEXT>` — Only tests with a result at least this long: e.g. 500ms, 2s, 1m, or a number of milliseconds. 1 ms to 99,999,999 ms.
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

#### `avr tests view`

Read one recorded test result and when its failure started.

```sh
avr tests view [OPTIONS] RESULT
```

RESULT is a result_id. avr tests search, rank and list print this
command under their table for each failed or errored row. Every row's
result_id is in their --json output, for example:

```sh
avr tests search login --status failed --json data -q '.data[].result_id'
```

It identifies one exact occurrence; a re-run never replaces it with a
newer result. The result shows the test, outcome, duration, job, commit
and the recorded failure summary.

For a failed or errored result, the command also checks earlier runs
of the same job configuration on the same branch: where the failure
started, the last run that passed and how many reports failed since.
A commit range is named only as a candidate: it holds the change only
when runs on the branch follow commit order. Reports still indexing or
unavailable are counted and say why a start could not be named.

Use --json '*' for the result and its failure_start; failure_start is
null when the result did not fail, and is not read when --json leaves
it out. Use --web to open the result in the console.

**JSON FIELDS**

`commit_sha`, `data`, `execution_id`, `failure_start`, `job_id`, `organization_id`, `report_finished_at`, `repository_id`, `result_id`, `status`

**Arguments**

- `RESULT`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug. Defaults to the configured organization.
- `--repo, -R <TEXT>` — Repository (owner/name or rep-ID). Defaults to the current git repository.
- `--web` — Open in browser.
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

### `avr sbom`

View, generate, and download repository SBOMs.

```sh
avr sbom [OPTIONS] COMMAND [ARGS]...
```

#### `avr sbom download`

Download an SBOM artifact (CycloneDX, SPDX, or dependency inventory).

```sh
avr sbom download [OPTIONS] [COMMIT]
```

COMMIT is the commit of a recorded SBOM, as a full SHA or a unique prefix
of at least 7 characters such as the one `avr sbom list` shows. Defaults to
the latest SBOM.

**Examples**

```sh
avr sbom download --repo acme/api
avr sbom download --repo acme/api --format spdx --out api.spdx.json
avr sbom download 3f2c9a1b7d04 --repo acme/api --out - | jq .components
```

**Arguments**

- `[COMMIT]`

**Options**

- `--repo, -R <TEXT>` — Repository (org/repo or rep-xxx). Auto-detected from git remote if omitted.
- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `--commit <TEXT>` — Same as the COMMIT argument.
- `--format <CHOICE>` — Artifact to download. _(choices: `cyclonedx`, `inventory`, `spdx` · default: `cyclonedx`)_
- `--out <TEXT>` — Output file path, or "-" for stdout. Defaults to the artifact filename in the current directory.

#### `avr sbom generate`

Start SBOM generation for a repository.

```sh
avr sbom generate [OPTIONS] [REF]
```

REF is the branch, tag, or commit SHA to analyse; an abbreviated SHA such
as the one `avr sbom list` shows works too. Defaults to the default-branch
tip. Without --wait, commit_sha is the full SHA of the commit the run
analyses when REF is a full SHA or one the API expanded.

One analysis runs per repository at a time. A request for the same ref as
the analysis already running joins it; a request for a different ref is
rejected (HTTP 409) until that analysis finishes. Once an SBOM has been
recorded for the repository, a new run is refused (HTTP 429) for a
cooldown period, and the error says how many seconds remain.

With --wait and a REF that names a commit, success means a new SBOM for
that commit is downloadable, whatever the analysis task's own outcome
(task_status); commit_sha and recorded_at identify it. A failed analysis
can still deliver its SBOM later, so such a wait runs to --wait-timeout
before reporting failure. For a branch, tag, or the default branch the API
does not say which commit the run resolved, so --wait reports the analysis
task's outcome only. Transient errors while waiting are retried until
--wait-timeout; a wait that times out leaves the analysis running.

**Examples**

```sh
avr sbom generate --repo acme/api
avr sbom generate v1.4.0 --repo acme/api
avr sbom generate 3f2c9a1b7d04 --repo acme/api --wait
```

**JSON FIELDS**

`ai_task_id`, `commit_sha`, `error_code`, `recorded_at`, `status`, `task_status`

**Arguments**

- `[REF]`

**Options**

- `--repo, -R <TEXT>` — Repository (org/repo or rep-xxx). Auto-detected from git remote if omitted.
- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `--ref <TEXT>` — Same as the REF argument.
- `--wait` — Wait until generation finishes before returning.
- `--wait-timeout <INTEGER RANGE>` — Seconds to wait when --wait is set. _(default: `900`)_
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

#### `avr sbom list`

List the repository's recorded SBOMs, newest first.

```sh
avr sbom list [OPTIONS]
```

Counts shown as "?" were not recorded by the SBOM's schema version.

**Examples**

```sh
avr sbom list --repo acme/api
avr sbom list --repo acme/api --json commit_sha,copyleft_count
```

**JSON FIELDS**

`artifacts`, `branch`, `commit_sha`, `copyleft_count`, `generated_at`, `is_release`, `recorded_at`, `schema_version`, `total_dependencies`, `unresolved`

**Options**

- `--repo, -R <TEXT>` — Repository (org/repo or rep-xxx). Auto-detected from git remote if omitted.
- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `-L, --limit <INTEGER RANGE>` — Max SBOMs to return. _(default: `50`)_
- `--cursor <TEXT>` — Opaque cursor from a previous response's next_cursor.
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

#### `avr sbom view`

Show an SBOM's summary: dependency counts, licenses, and artifacts.

```sh
avr sbom view [OPTIONS] [COMMIT]
```

COMMIT is the commit of a recorded SBOM, as a full SHA or a unique prefix
of at least 7 characters such as the one `avr sbom list` shows. Defaults to
the latest SBOM.

A long license table is cut to the most common licenses and a long copyleft
list to its first names; --full lists all of them. Long license names are
clipped; the summary in --json carries them whole.

**Examples**

```sh
avr sbom view --repo acme/api
avr sbom view 3f2c9a1b7d04 --repo acme/api
avr sbom view --repo acme/api --full
avr sbom view --repo acme/api --json summary --jq .summary.licenses
```

**JSON FIELDS**

`artifacts`, `branch`, `commit_sha`, `generated_at`, `is_release`, `recorded_at`, `schema_version`, `summary`

**Arguments**

- `[COMMIT]`

**Options**

- `--repo, -R <TEXT>` — Repository (org/repo or rep-xxx). Auto-detected from git remote if omitted.
- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `--commit <TEXT>` — Same as the COMMIT argument.
- `--full` — List every license and copyleft dependency in the summary. Long lists are otherwise cut to the 10 most common licenses and the first 10 copyleft dependencies.
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

### `avr log`

Search across runner execution logs.

```sh
avr log [OPTIONS] COMMAND [ARGS]...
```

#### `avr log search`

Search logs for a repository.

```sh
avr log search [OPTIONS]
```

Performs full-text search when --query is provided, otherwise returns
logs sorted by line number. Results are filtered to logs from repositories
you have access to.

**Examples**

```sh
avr log search --repo acme/web --query "error"
avr log search --repo rep-abc123 --level error --limit 50
avr log search --repo rep-abc123 --vm-id vm-xyz --stream stderr
avr log search --repo rep-abc123 --query "OOM" --json content,timestamp,vm_id
```

**JSON FIELDS**

`content`, `group_name`, `id`, `level`, `line_number`, `repository_id`, `score`, `step_name`, `step_record_id`, `stream`, `timestamp`, `vm_id`

**Options**

- `--repo, -R <TEXT>` — Repository (org/repo or rep-xxx). Auto-detected from git remote if omitted.
- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified.
- `--query <TEXT>` — Full-text search query
- `--stream <CHOICE>` — Filter by output stream _(choices: `stdout`, `stderr`)_
- `--level <CHOICE>` — Filter by log level _(choices: `debug`, `info`, `warning`, `error`)_
- `--vm-id <TEXT>` — Filter by execution/VM ID
- `-L, --limit <INTEGER>` — Maximum results to return _(default: `100`)_
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

### `avr auth`

Authenticate and manage credentials.

```sh
avr auth [OPTIONS] COMMAND [ARGS]...
```

#### `avr auth device-login`

Sign in by approving this machine from any device.

```sh
avr auth device-login [OPTIONS]
```

Sign in by approving this machine from a browser on any device.

Works anywhere: a laptop, an SSH session, a VM, a container or a coding
agent's terminal. Open the displayed link or scan the QR code, confirm
the code, and approve access. The CLI waits for approval and saves your
credentials. QR codes appear only in compatible terminals wide enough
to display them.

The link also opens in a browser on this machine when it has a desktop
session or BROWSER is set. It does not open with --no-browser, in CI or
with AVR_IN_AUTOMATION set, or over SSH. Set AVR_BROWSER to the browser
command to open it over SSH too.

The CLI sends this machine's short hostname and operating system
version before you approve. Use --no-device-details, or set
DO_NOT_TRACK=1 in the environment, to omit both. Otherwise, the
approved key is named after this machine in the key list.

**Options**

- `--no-browser` — Do not open the sign-in link in a browser on this machine; still display it.
- `--no-device-details` — Omit the hostname and operating system from the sign-in request. DO_NOT_TRACK=1 does the same for every run.
- `--no-qr` — Hide the terminal QR code; still display the sign-in link.

#### `avr auth login`

Authenticate via browser and store credentials.

```sh
avr auth login [OPTIONS]
```

Authenticate via a browser on this machine and store credentials.

Without a local browser, as over SSH or in a coding agent, use
avr auth device-login.

The new key is named after this machine's short hostname. Set
DO_NOT_TRACK=1 in the environment to name it plain "CLI" instead.

**Options**

- `--provider <CHOICE>` — OAuth provider to use for CLI login. _(choices: `google`, `github`, `gitlab` · default: `github`)_
- `--email <TEXT>` — Work email. Routes through your company's SSO if its domain requires it, ignoring --provider.

#### `avr auth logout`

Revoke the current API key and remove stored credentials.

```sh
avr auth logout [OPTIONS]
```

#### `avr auth status`

Display the authenticated user and connection state.

```sh
avr auth status [OPTIONS]
```

**Options**

- `--show-token` — Display the auth token in plain text.
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

#### `avr auth switch`

Switch the default host used when AVR_HOST isn't set.

```sh
avr auth switch [OPTIONS] [HOST]
```

**Examples**

```sh
avr auth switch                     # show current default + all hosts
avr auth switch https://api.avrea.com
```

**Arguments**

- `[HOST]`

### `avr token`

Create and manage personal access tokens.

```sh
avr token [OPTIONS] COMMAND [ARGS]...
```

A personal access token (avs_...) is a credential of your own, bound to
one organization, that expires within seven days. It can read the
repositories you grant and administer VMs you grant or allow it to
create. It cannot create further tokens. To use one, set AVR_TOKEN to
the credential and AVR_ORG to the organization ID.

It acts as you and stops working when you leave the organization. For
automation that must outlive a person, use a service token, which
belongs to a group: see avr service-token.

With token-authenticated builds enabled, --allow-vm-create also permits
avr build. Each platform counts toward the token's VM limit.

#### `avr token create`

Create a personal access token and print its credential.

```sh
avr token create [OPTIONS]
```

The credential is shown once and cannot be retrieved later. A token needs
at least one of --repo, --vm or --allow-vm-create. Repository grants are
read-only and VM grants are admin; an optional level suffix
(--repo acme/api:read, --vm cvm-abc123:admin) must name that level.

The command prints export lines for AVR_TOKEN and AVR_ORG. A personal
access token needs the org-... ID in AVR_ORG or --org, ignores the stored
organization and cannot create further tokens. Pass run IDs rather than
console URLs, whose organization slug the token cannot resolve.
If the request is
interrupted or the server answers with a 5xx error, a token may already
exist: check avr token list before retrying. A 404 names its reason;
if personal access tokens are unavailable, contact support@avrea.com.

**Examples**

```sh
avr token create --name ci-read --repo acme/api --repo acme/web
avr token create --name agent --vm cvm-abc123 --ttl 30m
avr token create --name sandbox --allow-vm-create --vm-create-limit 3
avr token create --name ci-read --repo acme/api --json token --jq .token
```

**JSON FIELDS**

`allow_vm_create`, `created_at`, `expires_at`, `grants`, `id`, `last_used_at`, `name`, `organization_id`, `revoked_at`, `revoked_reason`, `token`, `user_id`, `vm_create_count`, `vm_create_limit`

**Options**

- `--name <TEXT>` — Token name (1-100 characters). _(required)_
- `--repo, -R <TEXT>` — Grant read access to a repository (org/repo or rep-xxx). Repeatable. _(repeatable)_
- `--vm <TEXT>` — Grant admin access to a VM, by VM ID. Repeatable. _(repeatable)_
- `--allow-vm-create` — Let the token create VMs.
- `--vm-create-limit <INTEGER RANGE>` — Max VMs the token may create; needs --allow-vm-create. The server default is 1.
- `--ttl <TEXT>` — Lifetime: e.g. 30m, 8h, 7d, or a number of seconds. 60 seconds to 7 days; the server default is 8 hours.
- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

#### `avr token list`

List live tokens, newest first.

```sh
avr token list [OPTIONS]
```

Shows your own tokens, or every member's when you are an organization
admin. Revoked and expired tokens are not listed; `avr token view` still
reads them by ID.

**Examples**

```sh
avr token list
avr token list --json id,name,expires_at
```

**JSON FIELDS**

`allow_vm_create`, `created_at`, `expires_at`, `grants`, `id`, `last_used_at`, `name`, `organization_id`, `revoked_at`, `revoked_reason`, `user_id`, `vm_create_count`, `vm_create_limit`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `-L, --limit <INTEGER RANGE>` — Max tokens to return. _(default: `50`)_
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

#### `avr token revoke`

Revoke a token.

```sh
avr token revoke [OPTIONS] TOKEN_ID
```

Requests made with the token are refused from then on. Revoking a token
that is already revoked succeeds.

**Examples**

```sh
avr token revoke <token-id>
avr token revoke <token-id> --yes
```

**Arguments**

- `TOKEN_ID`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `--yes, -y` — Skip the confirmation prompt.

#### `avr token view`

Show a token's details and grants, including a revoked or expired one.

```sh
avr token view [OPTIONS] TOKEN_ID
```

The credential itself is never shown again after `avr token create`.

**Examples**

```sh
avr token view <token-id>
avr token view <token-id> --json grants
```

**JSON FIELDS**

`allow_vm_create`, `created_at`, `expires_at`, `grants`, `id`, `last_used_at`, `name`, `organization_id`, `revoked_at`, `revoked_reason`, `user_id`, `vm_create_count`, `vm_create_limit`

**Arguments**

- `TOKEN_ID`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

### `avr service-token`

Create and manage the organization's service tokens.

```sh
avr service-token [OPTIONS] COMMAND [ARGS]...
```

A service token (avt_...) belongs to a group of one organization rather
than to a person, and keeps working when its creator leaves. It reads
only the repositories and egress firewall rules its access names. With
--analytics it also reads the workflow analytics of those repositories,
and with --billing-usage the organization's billing usage and cost.
Organization admins manage service tokens while signed in (avr auth
device-login or avr auth login); a personal access token or service
token cannot.

A service token reaches the VMs its grants name. With --max-owned-vms it
creates VMs, and it administers those VMs even after VM creation is
stopped. It runs avr vm create without --repo or --egress-rules, list,
show, ssh, ssh-config, metrics without --watch, update without
--egress-rules, rotate-https-label, pause, resume, fork and delete.
A read grant is enough for the commands that only read a VM, and a
write grant for the rest; on a VM it created the token needs no grant.
These act only on a VM the token created: update with --ssh-key,
--rotate-password, --https-port or --clear-https-ports, while no boot
runs or the running one is the token's; resume and fork, from a
paused boot that is the token's. A boot is the token's when it
created, started or resumed it. fork also needs --max-owned-vms and
counts toward it; a VM with its own egress rules cannot be forked. No
one can pause, resume or fork an agent sandbox (avr vm create
--from-spawn-script) or change its TTL, and the token cannot set its
SSH keys or rotate its password. avr vm capabilities needs a VM grant
or --max-owned-vms.
Revoking the token deletes the VMs it created.

To use a service token, set AVR_TOKEN to its secret. Its organization
applies automatically; set AVR_ORG to the org-... ID in loops to save a
request per command. By default, a service token has 60 requests per
minute, or 31 per VM it may own when that is more, up to 600. Commands
that need a person, such as avr feedback, refuse it, and avr auth logout
does not revoke it: unset AVR_TOKEN instead. After a suspected leak,
revoke-all revokes every service token of the organization.

With token-authenticated builds enabled, --max-owned-vms also permits
avr build. Customer VMs and active builder sessions share the same
limit. Revoking the token stops its builders. Rotating its secret
preserves them.

#### `avr service-token create`

Create a service token and print its secret once.

```sh
avr service-token create [OPTIONS]
```

The token belongs to the group --group names, not to you, and keeps
working when you leave the organization. It needs at least one grant
or --max-owned-vms. Repository and firewall-rule grants are reads; a
VM grant is read or write. Each grant must be within your own access
now. --analytics lets the token read workflow analytics, runner usage
and right-sizing for the repositories it is granted, and needs your
read access to each of them; without --repo it reads none.
--billing-usage lets it read the organization's usage and cost in the
current billing period, and needs billing management in the
organization. With --max-owned-vms the token creates VMs and
administers the ones it created; a token of the root group cannot
create VMs. The secret is shown once and cannot be retrieved later:
store it, for example as a CI secret, and set it as AVR_TOKEN where
the token is used. The API may ask for a recent sign-in; the command
then exits 4 and says to sign in again.

The result names the group --group resolved. When it was given by
name or path the result shows its path, and --json '*' holds it in
group_path beside group_id.

--group takes a group ID or a group's path as `avr group list` shows it,
such as Organization/Platform/CI. Names compare without case. A value equal to
one group's whole path selects that group; otherwise the end of a path,
such as Platform/CI or a group name like CI, must select exactly one
group. A value that names different groups with and without the
slashes around it needs the group ID.

With --json, the selection must include the token field, because the
secret cannot be read again. If a --jq filter fails or drops the
secret, the command prints the unfiltered JSON instead and exits
nonzero, so the secret is not lost.

**Examples**

```sh
avr service-token create --name ci --group Platform/CI --repo acme/api
avr service-token create --name egress --group CI --all-firewall-rules --ttl 7d
avr service-token create --name agents --group Platform/CI --repo acme/api --max-owned-vms 5
avr service-token create --name insights --group Platform/CI --repo acme/api --analytics --billing-usage
avr service-token create --name ci --group <group-id> --repo acme/api --json token --jq .token
```

**JSON FIELDS**

`blocked_by`, `created_at`, `created_by`, `expires_at`, `expiring_soon`, `grants`, `grants_version`, `group_id`, `group_path`, `id`, `last_used_at`, `name`, `organization_id`, `previous_valid_until`, `revoked_at`, `revoked_reason`, `rotated_at`, `rotation_version`, `status`, `token`, `vm_cap`, `vm_count`

**Options**

- `--name <TEXT>` — Token name (1-100 characters). _(required)_
- `--group <TEXT>` — The group that owns the token: a group ID (grp-...), a path, or a name or other end of a path only one group has. _(required)_
- `--repo, -R <TEXT>` — Grant read access to a repository (org/repo or rep-xxx). Repeatable. _(repeatable)_
- `--firewall-rule <TEXT>` — Grant read access to an egress firewall rule, by rule ID (efr-xxx). Repeatable. _(repeatable)_
- `--all-firewall-rules` — Grant read access to every egress firewall rule, including rules added later.
- `--vm <TEXT>` — Grant access to a VM, by VM ID (cvm-xxx): read, or write with cvm-xxx:write. Repeatable. _(repeatable)_
- `--all-vms <CHOICE>` — Grant read or write access to every VM of the organization, including VMs created later. _(choices: `read`, `write`)_
- `--analytics` — Grant read access to workflow analytics, runner usage and right-sizing for the repositories the token is granted. Adding this grant requires your read access to every repository the token selects.
- `--billing-usage` — Grant read access to the organization's usage and cost in the current billing period. Adding this grant requires billing management in the organization.
- `--max-owned-vms <INTEGER RANGE>` — Let the token create VMs and hold up to this many VMs and active builder sessions at once, 1 to 2147483647; a place frees once a VM finishes deleting or a builder stops. A token of the root group cannot create VMs.
- `--ttl <TEXT>` — Lifetime: e.g. 30m, 8h, 7d, or a number of seconds. 60 seconds to 90 days; the server default is 30 days.
- `--never-expires` — The secret never expires: anyone holding it keeps its access until it is revoked. Cannot be combined with --ttl.
- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

#### `avr service-token list`

List the organization's service tokens, soonest expiry first.

```sh
avr service-token list [OPTIONS]
```

Lists live, expired and revoked tokens; tokens that never expire come
last. A live token whose requests are refused all the same, for example
while its group is suspended, shows as blocked with the reason.

--group takes a group ID or a group's path as `avr group list` shows it,
such as Organization/Platform/CI. Names compare without case. A value equal to
one group's whole path selects that group; otherwise the end of a path,
such as Platform/CI or a group name like CI, must select exactly one
group. A value that names different groups with and without the
slashes around it needs the group ID.

**Examples**

```sh
avr service-token list
avr service-token list --status live --group Platform/CI
avr service-token list --json id,name,expires_at
```

**JSON FIELDS**

`blocked_by`, `created_at`, `created_by`, `expires_at`, `expiring_soon`, `grants`, `grants_version`, `group_id`, `id`, `last_used_at`, `name`, `organization_id`, `previous_valid_until`, `revoked_at`, `revoked_reason`, `rotated_at`, `rotation_version`, `status`, `vm_cap`, `vm_count`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `--group <TEXT>` — Only the tokens this group owns: a group ID (grp-...), a path, or a name or other end of a path only one group has.
- `--status <CHOICE>` — Only tokens with this status. _(choices: `live`, `expired`, `revoked`)_
- `-L, --limit <INTEGER RANGE>` — Max tokens to return. _(default: `50`)_
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

#### `avr service-token revoke`

Revoke a service token.

```sh
avr service-token revoke [OPTIONS] TOKEN_ID
```

Its current secret and any old secret still in its rotation overlap stop
working on their next request, its grants are removed, and the VMs it
created are deleted. Revoking a token that is already revoked succeeds.

**Examples**

```sh
avr service-token revoke <token-id>
avr service-token revoke <token-id> --yes
```

**Arguments**

- `TOKEN_ID`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `--yes, -y` — Skip the confirmation prompt.

#### `avr service-token revoke-all`

Revoke every service token of the organization.

```sh
avr service-token revoke-all [OPTIONS]
```

For a suspected leak: every unrevoked service token of the organization,
expired ones included, stops working on its next request, and the VMs
those tokens created are deleted.

**Examples**

```sh
avr service-token revoke-all --org <org>
avr service-token revoke-all --org <org> --yes
```

**Options**

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `--yes, -y` — Skip the confirmation prompt.

#### `avr service-token rotate`

Issue a service token a new secret and print it once.

```sh
avr service-token rotate [OPTIONS] TOKEN_ID
```

The new secret gets its own lifetime. The old secret keeps working for
the overlap, never past the expiry of either secret, so pipelines can
switch without a gap. Rotating again inside the overlap retires the old
secret at once; run from a terminal, the command asks first unless --yes
is given. The API may ask for a recent sign-in; the command then exits 4
and says to sign in again.

With --json, the selection must include the token field, because the
secret cannot be read again. If a --jq filter fails or drops the
secret, the command prints the unfiltered JSON instead and exits
nonzero, so the secret is not lost.

**Examples**

```sh
avr service-token rotate <token-id>
avr service-token rotate <token-id> --ttl 30d --overlap 2h
avr service-token rotate <token-id> --json token --jq .token
```

**JSON FIELDS**

`blocked_by`, `created_at`, `created_by`, `expires_at`, `expiring_soon`, `grants`, `grants_version`, `group_id`, `id`, `last_used_at`, `name`, `organization_id`, `previous_valid_until`, `revoked_at`, `revoked_reason`, `rotated_at`, `rotation_version`, `status`, `vm_cap`, `vm_count`, `token`

**Arguments**

- `TOKEN_ID`

**Options**

- `--ttl <TEXT>` — Lifetime: e.g. 30m, 8h, 7d, or a number of seconds. 60 seconds to 90 days; the server default is 30 days.
- `--never-expires` — The secret never expires: anyone holding it keeps its access until it is revoked. Cannot be combined with --ttl.
- `--overlap <TEXT>` — How long the old secret keeps working: e.g. 2h, 3d, or a number of seconds. 1 hour to 7 days; the server default is 24 hours.
- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `--yes, -y` — Skip the confirmation prompt.
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

#### `avr service-token set-access`

Replace a service token's grants or change its VM creation.

```sh
avr service-token set-access [OPTIONS] TOKEN_ID
```

Grant options (--repo, --firewall-rule, --all-firewall-rules, --vm,
--all-vms, --analytics and --billing-usage) replace every grant the
token holds: a grant you leave out is removed, so repeat the ones to
keep. Without grant options the grants stay; --no-grants removes them
all and leaves VM creation as it is. The maximum of owned VMs stays
unless --max-owned-vms or --no-vm-create changes it. When the change
removes or lowers a grant or VM creation, the command lists what goes
and asks first. It asks only when standard input and standard error
are terminals and AVR_PROMPT_DISABLED is empty; otherwise it prints
the list and exits 1. --yes applies the change without the list or
the question. It reads the token first, and the change fails if
another change to the token's grants or VM creation was saved in
between; deleting a VM or firewall rule the token is granted does not
count as one. A grant that widens its access must be within your own
access now; --analytics and --billing-usage ask for your access only
when they add the grant, not when they keep one the token holds.
--analytics without --repo reads no analytics. The API may ask for a
recent sign-in; the command then exits 4 and says to sign in again.
The change applies to the token's next request.

**Examples**

```sh
avr service-token set-access <token-id> --repo acme/api --repo acme/web
avr service-token set-access <token-id> --all-firewall-rules --yes
avr service-token set-access <token-id> --repo acme/api --analytics --billing-usage
avr service-token set-access <token-id> --max-owned-vms 10
avr service-token set-access <token-id> --no-vm-create
```

**Arguments**

- `TOKEN_ID`

**Options**

- `--repo, -R <TEXT>` — Grant read access to a repository (org/repo or rep-xxx). Repeatable. _(repeatable)_
- `--firewall-rule <TEXT>` — Grant read access to an egress firewall rule, by rule ID (efr-xxx). Repeatable. _(repeatable)_
- `--all-firewall-rules` — Grant read access to every egress firewall rule, including rules added later.
- `--vm <TEXT>` — Grant access to a VM, by VM ID (cvm-xxx): read, or write with cvm-xxx:write. Repeatable. _(repeatable)_
- `--all-vms <CHOICE>` — Grant read or write access to every VM of the organization, including VMs created later. _(choices: `read`, `write`)_
- `--analytics` — Grant read access to workflow analytics, runner usage and right-sizing for the repositories the token is granted. Adding this grant requires your read access to every repository the token selects.
- `--billing-usage` — Grant read access to the organization's usage and cost in the current billing period. Adding this grant requires billing management in the organization.
- `--max-owned-vms <INTEGER RANGE>` — Let the token create VMs and hold up to this many VMs and active builder sessions at once, 1 to 2147483647; a place frees once a VM finishes deleting or a builder stops. A token of the root group cannot create VMs. Lowering it keeps the VMs the token owns. Omit to keep the current maximum.
- `--no-grants` — Remove every grant; whether the token creates VMs stays as it is. Cannot be combined with grant options.
- `--no-vm-create` — Stop the token creating VMs; its grants stay unless grant options are given. It keeps administering the VMs it created.
- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `--yes, -y` — Apply the change without asking, even when it removes or lowers access.

#### `avr service-token view`

Show a service token's details, versions and grants.

```sh
avr service-token view [OPTIONS] TOKEN_ID
```

Reads a revoked or expired token as well. Its grants are removed when it
is revoked and 30 days after it expires. The secret itself is never
shown again after `avr service-token create` or `rotate`.

**Examples**

```sh
avr service-token view <token-id>
avr service-token view <token-id> --json grants
```

**JSON FIELDS**

`blocked_by`, `created_at`, `created_by`, `expires_at`, `expiring_soon`, `grants`, `grants_version`, `group_id`, `id`, `last_used_at`, `name`, `organization_id`, `previous_valid_until`, `revoked_at`, `revoked_reason`, `rotated_at`, `rotation_version`, `status`, `vm_cap`, `vm_count`

**Arguments**

- `TOKEN_ID`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

### `avr group`

Build and manage the organization's group tree.

```sh
avr group [OPTIONS] COMMAND [ARGS]...
```

Groups hold members, service tokens, vCPU limits and grants of access
to resources. Organization members manage them while signed in (avr
auth device-login or avr auth login); a personal access token or
service token cannot. What you may change depends on the groups you
administer: `avr org governance` shows it.

#### `avr group admin`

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

##### `avr group admin add`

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

- `GROUP`
- `[MEMBER...]`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `--file <TEXT>` — Read members from a file, one per line; - reads standard input.
- `-y, --yes` — Add without asking.
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

##### `avr group admin list`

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

- `GROUP`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

##### `avr group admin remove`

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

- `GROUP`
- `[MEMBER...]`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `--file <TEXT>` — Read members from a file, one per line; - reads standard input.
- `-y, --yes` — Remove without asking.
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

#### `avr group create`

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

- `NAME`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `--parent <TEXT>` — The parent group: a group ID (grp-...), a path, or a name or other end of a path only one group has. _(required)_
- `--label <TEXT>` — A short label shown with the group.
- `--idempotency-key <UUID>` — Resume an earlier create with the key it printed.
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

#### `avr group delete`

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

- `GROUP`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `-y, --yes` — Delete without asking.
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

#### `avr group edit`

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

- `GROUP`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `--name <TEXT>` — The group's new name.
- `--label <TEXT>` — The group's new label; an empty value clears it.
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

#### `avr group grant`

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

##### `avr group grant add`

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

- `GROUP`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `-R, --repo <TEXT>` — Grant access to one repository hosted by Avrea, by name or ID (rep-xxx), at read or the level after a colon. Repeatable. _(repeatable)_
- `--all-repos <CHOICE>` — Grant access to every repository hosted by Avrea, including later ones, at this level. _(choices: `read`, `write`, `admin`)_
- `--vm <TEXT>` — Grant access to one VM, by ID (cvm-xxx), at the level after a colon. Repeatable. _(repeatable)_
- `--all-vms <CHOICE>` — Grant access to every VM, including later ones, at this level. _(choices: `read`, `write`, `admin`)_
- `--installation <TEXT>` — Grant read access to one installation, by name or ID (ins-xxx). Repeatable. _(repeatable)_
- `--all-installations <CHOICE>` — Grant access to every installation, including later ones, at this level. _(choices: `read`)_
- `--firewall-rule <TEXT>` — Grant read access to one organization egress firewall rule, by ID (efr-xxx). Repeatable. _(repeatable)_
- `--all-firewall-rules` — Grant read access to every organization egress firewall rule, including later ones.
- `-y, --yes` — Change grants without asking.
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

##### `avr group grant list`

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

- `[GROUP]`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `-R, --repo <TEXT>` — List the grants that apply to one repository hosted by Avrea, by name or ID (rep-xxx).
- `--vm <TEXT>` — List the grants that apply to one VM, by ID (cvm-xxx).
- `--installation <TEXT>` — List the grants that apply to one installation, by name or ID (ins-xxx).
- `--firewall-rule <TEXT>` — List the grants that apply to one organization egress firewall rule, by ID (efr-xxx).
- `-L, --limit <INTEGER RANGE>` — Max grants to return. _(default: `100`)_
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

##### `avr group grant remove`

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

- `GROUP`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `-R, --repo <TEXT>` — Remove the grant on one repository hosted by Avrea, by name or ID (rep-xxx). Repeatable. _(repeatable)_
- `--all-repos` — Remove the grant on every repository hosted by Avrea; grants on single ones stay.
- `--vm <TEXT>` — Remove the grant on one VM, by ID (cvm-xxx). Repeatable. _(repeatable)_
- `--all-vms` — Remove the grant on every VM; grants on single ones stay.
- `--installation <TEXT>` — Remove the grant on one installation, by name or ID (ins-xxx). Repeatable. _(repeatable)_
- `--all-installations` — Remove the grant on every installation; grants on single ones stay.
- `--firewall-rule <TEXT>` — Remove the grant on one organization egress firewall rule, by ID (efr-xxx). Repeatable. _(repeatable)_
- `--all-firewall-rules` — Remove the grant on every organization egress firewall rule; grants on single ones stay.
- `-y, --yes` — Remove without asking.
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

#### `avr group limit`

Show, set and clear a group's vCPU limit.

```sh
avr group limit [OPTIONS] COMMAND [ARGS]...
```

A group's vCPU limit caps the vCPU that the group and its subgroups use
at once. Limits on parent groups apply too: a job starts only when it
fits under every limit on its group's path, counting what the other
groups below each one already use.

##### `avr group limit clear`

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

- `GROUP`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `-y, --yes` — Clear without asking.
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

##### `avr group limit list`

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

- `GROUP`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

##### `avr group limit set`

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

- `GROUP`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `--max-vcpu <INTEGER>` — The most vCPU the group and its subgroups may use at once. _(required)_
- `-y, --yes` — Set the limit without asking.
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

#### `avr group list`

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

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `-L, --limit <INTEGER RANGE>` — Max groups to return. _(default: `50`)_
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

#### `avr group member`

List, add and remove a group's members.

```sh
avr group member [OPTIONS] COMMAND [ARGS]...
```

A change names each MEMBER by user ID (usr-...), @me for yourself, or an
email address the member verified. Display names are not accepted:
members choose them, so one can match the wrong person. `avr auth
status` shows your user ID.

##### `avr group member add`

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

- `GROUP`
- `[MEMBER...]`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `--file <TEXT>` — Read members from a file, one per line; - reads standard input.
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

##### `avr group member list`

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

- `GROUP`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `-L, --limit <INTEGER RANGE>` — Max members to return. _(default: `100`)_
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

##### `avr group member remove`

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

- `GROUP`
- `[MEMBER...]`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `--file <TEXT>` — Read members from a file, one per line; - reads standard input.
- `-y, --yes` — Remove without asking.
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

#### `avr group resume`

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

- `GROUP`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `-y, --yes` — Resume without asking.
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

#### `avr group suspend`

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

- `GROUP`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `--reason <TEXT>` — Why the group is suspended, shown to those who may lift it.
- `-y, --yes` — Suspend without asking.
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

#### `avr group suspension`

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

##### `avr group suspension add`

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

- `GROUP`
- `MEMBER`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `--reason <TEXT>` — Why the member is suspended, shown to those who may clear it.
- `-y, --yes` — Suspend without asking.
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

##### `avr group suspension clear`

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

- `GROUP`
- `MEMBER`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `-y, --yes` — Clear without asking.
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

##### `avr group suspension list`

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

- `GROUP`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `-L, --limit <INTEGER RANGE>` — Max suspensions to return. _(default: `100`)_
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

#### `avr group usage`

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

- `GROUP`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

#### `avr group view`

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

- `GROUP`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

### `avr config`

View and manage CLI configuration.

```sh
avr config [OPTIONS] [COMMAND] [ARGS]...
```

#### `avr config get`

Print the value of a configuration key.

```sh
avr config get [OPTIONS] {org}
```

**Available keys**

- `org`: Active organization ID

**Arguments**

- `KEY` _(choices: `org`)_

#### `avr config list`

Show the active CLI configuration (host, auth, org, default repo).

```sh
avr config list [OPTIONS]
```

#### `avr config set`

Set a CLI configuration value.

```sh
avr config set [OPTIONS] {org} VALUE
```

**Available keys**

- `org`: Active organization (ID or slug)

**Examples**

```sh
avr config set org org-abc123
avr config set org acme
```

**Arguments**

- `KEY` _(choices: `org`)_
- `VALUE`

#### `avr config unset`

Remove a configuration override.

```sh
avr config unset [OPTIONS] {org}
```

**Available keys**

- `org`: Drop the stored default organization for the active host

**Examples**

```sh
avr config unset org
```

**Arguments**

- `KEY` _(choices: `org`)_

### `avr settings`

View and toggle cache and runner settings.

```sh
avr settings [OPTIONS] COMMAND [ARGS]...
```

#### `avr settings list`

List settings with their current values and source.

```sh
avr settings list [OPTIONS]
```

Inside a connected checkout the repository is auto-detected from the git
remote and its effective values are shown. Pass --org to see organization
values (this suppresses auto-detection), or --repo / AVR_REPO to target a
repository.

**Examples**

```sh
avr settings list --org org-abc123
avr settings list --org org-abc123 --repo rep-xyz789
avr settings list --repo acme/web
avr settings list --prefix cache.
avr settings list --json key,value,source
```

**JSON FIELDS**

`key`, `source`, `value`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified.
- `--repo, -R <TEXT>` — Repository (org/repo or rep-xxx). Auto-detected from git unless --org given.
- `--prefix <TEXT>` — Filter by key prefix (e.g. 'cache.').
- `--web` — Open in browser.
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

#### `avr settings reset`

Remove a setting override, reverting to the inherited or default value.

```sh
avr settings reset [OPTIONS] KEY
```

Clears the repository override when run inside a connected checkout (the
repo is auto-detected), when --repo is given, or when AVR_REPO is set. Pass
--org to clear the organization-scoped value (this suppresses auto-detection).

**Examples**

```sh
avr settings reset cache.gha.enabled --repo rep-xyz789
avr settings reset cache.packages.enabled --org org-abc123
```

**Arguments**

- `KEY`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified.
- `--repo, -R <TEXT>` — Repository (org/repo or rep-xxx). Auto-detected from git unless --org given.

#### `avr settings schema`

List available setting definitions.

```sh
avr settings schema [OPTIONS]
```

**Examples**

```sh
avr settings schema
avr settings schema --prefix cache. --scope repository
avr settings schema --json '*'
```

**JSON FIELDS**

`choices`, `default`, `description`, `inherits`, `key`, `max_value`, `min_value`, `scopes`, `value_type`

**Options**

- `--prefix <TEXT>` — Filter by key prefix (e.g. 'cache.').
- `--scope <CHOICE>` — Filter by scope. _(choices: `repository`, `organization`)_
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

#### `avr settings set`

Set a setting value.

```sh
avr settings set [OPTIONS] KEY VALUE
```

VALUE is parsed as a boolean (true/false) or integer when possible,
otherwise treated as a string.

Writes a repository override when run inside a connected checkout (the repo
is auto-detected), when --repo is given, or when AVR_REPO is set. Otherwise
targets org scope (the default org, or --org); org-only settings must be set
with --org. A checkout whose repo isn't connected to the org is an error
rather than a silent org-wide write.

**Examples**

```sh
avr settings set cache.gha.enabled false --org org-abc123
avr settings set cache.packages.enabled true --repo rep-xyz789
```

**Arguments**

- `KEY`
- `VALUE`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified.
- `--repo, -R <TEXT>` — Repository (org/repo or rep-xxx). Auto-detected from git unless --org given.

### `avr skill`

Teach coding agents to use avr.

```sh
avr skill [OPTIONS] COMMAND [ARGS]...
```

The skill follows the open Agent Skills format. It tells an agent when
avr is relevant and points it at avr skill show, so the guidance always
matches the installed avr. Claude Code reads it from .claude/skills;
Codex, Cursor, GitHub Copilot, Gemini CLI, Devin, OpenCode, Pi and
other Agent Skills tools read it from .agents/skills, and Kiro from
.kiro/skills. For an agent that reads none of them, add a line to its
instructions that says to run avr skill show before working with
Avrea CI.

#### `avr skill install`

Install the avr skill for coding agents.

```sh
avr skill install [OPTIONS]
```

Writes one SKILL.md per location: ~/.claude/skills/avrea-cli for
Claude Code (or under CLAUDE_CONFIG_DIR) and ~/.agents/skills/avrea-cli
for Codex, Cursor, GitHub Copilot, Gemini CLI, Devin, OpenCode, Pi and
other Agent Skills tools; codex is accepted for agents. Without
--agent, both are installed. kiro writes ~/.kiro/skills/avrea-cli for
Kiro, which reads only its own folder. Running it again updates the
file. A SKILL.md that avr did not install is left alone unless --force
is given.

With --project, the skill goes into .claude/skills and .agents/skills
(or .kiro/skills) at the top of the current git repository instead.
Commit it so cloud
agents working on the repository, such as Devin or Codex cloud, find it.
Those environments also need avr installed and AVR_TOKEN set to a personal
access token or service token.

**Examples**

```sh
avr skill install
avr skill install --agent claude
avr skill install --project --agent agents
```

**Options**

- `--agent <CHOICE>` — Location to install for (repeatable): claude; agents for Codex, Cursor, Copilot, Gemini CLI, Devin and others; or kiro. Defaults to claude and agents. _(choices: `claude`, `agents`, `codex`, `kiro` · repeatable)_
- `--project` — Use the current git repository instead of your home directory.
- `--force` — Replace a skill that avr did not install.

#### `avr skill show`

Print the avr guide for coding agents.

```sh
avr skill show [OPTIONS] [TOPIC]
```

Without a topic, prints the rules every task follows and the list of
topics. With a topic, prints that part of the guide. The guide belongs
to the installed avr version.

**Topics**

- `test`: Push a change and follow its CI run, or dispatch a workflow
- `diagnose`: Find why a run failed: diagnosis, logs, tests, metrics and reruns
- `speed`: Find why CI is slow: timings, caches and right-sized runners
- `vms`: Create, use and delete on-demand Linux, macOS and Windows VMs
- `admin`: Manage members, groups, grants, limits and SAML mappings

**Arguments**

- `[TOPIC]` _(choices: `test`, `diagnose`, `speed`, `vms`, `admin`)_

#### `avr skill uninstall`

Remove the installed avr skill.

```sh
avr skill uninstall [OPTIONS]
```

Without --agent, the skill is removed from the claude and agents
locations. With
--project, it is removed from the current git repository. Other files
in the skill directory are kept.

**Options**

- `--agent <CHOICE>` — Location to uninstall from (repeatable): claude, agents or kiro. Defaults to claude and agents. _(choices: `claude`, `agents`, `codex`, `kiro` · repeatable)_
- `--project` — Use the current git repository instead of your home directory.
- `--force` — Remove a skill that avr did not install.

### `avr reference`

List avr's commands, options and JSON fields.

```sh
avr reference [OPTIONS] [COMMAND]...
```

Lists every command, or those below the COMMAND words given, from the
same data as the reference documentation. The words may be aliases,
such as groups. With --json each row holds a command's help, its
options and arguments, and the fields its --json accepts, so a script
or coding agent can learn avr without reading help text. It needs no
sign-in and makes no requests.

Without COMMAND words the first row is avr itself, with its own
options. Each is marked inherited when every command takes it too.

json_fields lists a command's default fields. It is empty where the
fields depend on the credential or platform, as for auth status and
org install add, and an option such as tests list --summary or secret
get --version-id selects others. The command with --json ? lists the
fields of that invocation.

**Examples**

```sh
avr reference
avr reference group member
avr reference --json command,json_fields --jq '.[] | select(.json_fields | length > 0)'
```

**JSON FIELDS**

`command`, `deprecated`, `help`, `is_group`, `json_fields`, `params`, `short_help`, `usage`

**Arguments**

- `[COMMAND...]`

**Options**

- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

### `avr firewall`

Manage the egress firewall rule list for orgs and repositories.

```sh
avr firewall [OPTIONS] COMMAND [ARGS]...
```

#### `avr firewall add`

Add a rule.

```sh
avr firewall add [OPTIONS]
```

Add a rule. Exactly one of --cidr, --fqdn, --any must be specified.

**Options**

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified.
- `--repo, -R <TEXT>` — Repository ID or owner/repo. If provided, adds at repo scope.
- `--action <CHOICE>` _(choices: `allow`, `deny` · required)_
- `--cidr <TEXT>` — Destination CIDR (e.g. 10.0.0.0/8 or 1.2.3.4/32).
- `--fqdn <TEXT>` — Destination hostname (e.g. api.example.com).
- `--any` — Set the catch-all default, preserving its ID if it already exists.
- `--proto <CHOICE>` _(choices: `tcp`, `udp`, `icmp`, `any` · default: `any`)_
- `--ports <TEXT>` — Port or port range (0-65535), or all.
- `--position <INTEGER>` — Insert at a specific 0-indexed position.

#### `avr firewall delete`

Delete a rule by ID.

```sh
avr firewall delete [OPTIONS] RULE_ID
```

**Arguments**

- `RULE_ID`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified.
- `--repo, -R <TEXT>` — Repository ID or owner/repo. If provided, deletes a repo-level rule.

#### `avr firewall edit`

Edit specified fields of an existing firewall rule.

```sh
avr firewall edit [OPTIONS] RULE_ID
```

Edit only the supplied fields, preserving rule identity and order.
Switching hostname/CIDR clears the other matcher. Any or ICMP clears ports.
Use --ports all to remove a port restriction; numeric ports require a TCP/UDP rule.

**Arguments**

- `RULE_ID`

**Options**

- `--action <CHOICE>` _(choices: `allow`, `deny`)_
- `--proto <CHOICE>` _(choices: `tcp`, `udp`, `icmp`, `any`)_
- `--cidr <TEXT>` — Destination IPv4 address or CIDR; replaces the hostname.
- `--fqdn <TEXT>` — Destination hostname; replaces the CIDR.
- `--org, -o <TEXT>` — Organization ID or slug; defaults to the configured organization.
- `--ports <TEXT>` — Port, range, or all to clear the port restriction.
- `--repo, -R <TEXT>` — Repository ID or owner/repo. If provided, uses repository scope.

#### `avr firewall export`

Export this scope's rules as portable JSON.

```sh
avr firewall export [OPTIONS]
```

Export the selected scope in the same versioned JSON format as the console.
Inherited rules and storage IDs are excluded. Use --file PATH, or redirect stdout.

**Options**

- `--file <TEXT>` — Output file, or - for stdout. Existing files are not overwritten. _(default: `-`)_
- `--org, -o <TEXT>` — Organization ID or slug; defaults to the configured organization.
- `--repo, -R <TEXT>` — Repository ID or owner/repo. If provided, uses repository scope.

#### `avr firewall flow-summaries`

Show per-VM network activity summaries captured at VM stop.

```sh
avr firewall flow-summaries [OPTIONS]
```

Each row is the totals + top-N destinations for one VM run. The Blocked
column counts both per-rule packet drops and DNS queries the firewall
refused to resolve. Use ``--with-drops`` to triage what the firewall
blocked after editing a rule or ``--job`` to include every execution
attempt for a job.

**Options**

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified.
- `--repo, -R <TEXT>` — Repository ID or owner/repo. _(required)_
- `--job, --job-id <TEXT>` — Filter to every VM execution attempt for a job ID.
- `--with-drops` — Show only summaries where the firewall blocked at least one flow.
- `-L, --limit <INTEGER RANGE>` — Max summaries to return. _(default: `20`)_
- `--offset <INTEGER RANGE>` — Number of summaries to skip. _(default: `0`)_
- `--from, --start-after <TEXT>` — Only include summaries that started at or after this ISO-8601 timestamp.
- `--to, --end-before <TEXT>` — Only include summaries that ended at or before this ISO-8601 timestamp.
- `--json` — Emit raw JSON instead of a table.

#### `avr firewall import`

Append or replace this scope's rules from a portable JSON file.

```sh
avr firewall import [OPTIONS]
```

Import a console-compatible JSON policy into one organization or repository.
Append skips duplicates and supplied defaults. Replace uses the file's default;
without one, repository defaults inherit and organization defaults are retained.
Every import is validated before applying. Use --dry-run to review changes.
Replace prompts for confirmation; --yes is required with stdin or automation.
If the policy changes after preview, the import fails without overwriting it.

**Options**

- `--mode <CHOICE>` _(choices: `append`, `replace` · default: `append`)_
- `--dry-run` — Validate and summarize changes without applying them.
- `--file <TEXT>` — Policy file, or - to read stdin. _(required)_
- `--org, -o <TEXT>` — Organization ID or slug; defaults to the configured organization.
- `--repo, -R <TEXT>` — Repository ID or owner/repo. If provided, uses repository scope.
- `--yes, -y` — Skip replacement confirmation.

#### `avr firewall list`

List egress firewall rules for the given scope.

```sh
avr firewall list [OPTIONS]
```

**Options**

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified.
- `--repo, -R <TEXT>` — Repository ID or owner/repo. If provided, shows the repo-level list.
- `--json` — Output rules as JSON instead of a table.

#### `avr firewall move`

Move a rule to a new position (rewrites the full ordering atomically).

```sh
avr firewall move [OPTIONS] RULE_ID
```

**Arguments**

- `RULE_ID`

**Options**

- `--to <INTEGER>` — Target 0-indexed position. _(required)_
- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified.
- `--repo, -R <TEXT>` — Repository ID or owner/repo. If provided, moves a repo-level rule.

#### `avr firewall set-default`

Set the default action, or use --inherit with --repo to restore organization inheritance.

```sh
avr firewall set-default [OPTIONS]
```

**Options**

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified.
- `--repo, -R <TEXT>` — Repository ID or owner/repo. If provided, sets the repo-level default.
- `--action <CHOICE>` _(choices: `allow`, `deny`)_
- `--inherit` — Remove the repository default override.

#### `avr firewall show`

Show rules in evaluation order and their source.

```sh
avr firewall show [OPTIONS]
```

Show rules in evaluation order with repository/organization ownership. Built-in service exceptions are not listed. Running jobs retain their dispatched policy.

**Options**

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified.
- `--repo, -R <TEXT>` — Repository ID or owner/repo. _(required)_
- `--json` — Output resolved rules as JSON instead of a table.

### `avr billing`

Manage billing, invoices, and payment methods.

```sh
avr billing [OPTIONS] COMMAND [ARGS]...
```

#### `avr billing invoices`

Manage invoices.

```sh
avr billing invoices [OPTIONS] COMMAND [ARGS]...
```

##### `avr billing invoices download`

Download an invoice PDF.

```sh
avr billing invoices download [OPTIONS] INVOICE_ID
```

**Arguments**

- `INVOICE_ID`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `--out <TEXT>` — Output file path. Defaults to &lt;invoice_id&gt;.pdf.

##### `avr billing invoices list`

List invoices.

```sh
avr billing invoices list [OPTIONS]
```

**JSON FIELDS**

`created_at`, `currency`, `has_pdf`, `invoice_id`, `period_end`, `period_start`, `status`, `subtotal_cents`, `tax_cents`, `total_cents`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `-L, --limit <INTEGER RANGE>` — Max invoices to return. _(default: `50`)_
- `--cursor <TEXT>` — Pagination cursor from a previous response.
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

##### `avr billing invoices show`

Show details for a single invoice.

```sh
avr billing invoices show [OPTIONS] INVOICE_ID
```

**JSON FIELDS**

`created_at`, `currency`, `has_pdf`, `invoice_id`, `line_items`, `period_end`, `period_start`, `status`, `subtotal_cents`, `tax_cents`, `total_cents`

**Arguments**

- `INVOICE_ID`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

#### `avr billing payment-methods`

Manage payment methods.

```sh
avr billing payment-methods [OPTIONS] COMMAND [ARGS]...
```

##### `avr billing payment-methods add`

Add a credit card as a payment method.

```sh
avr billing payment-methods add [OPTIONS]
```

Opens the billing page of the Avrea console, where you enter the card and complete any 3D Secure authentication your card issuer requires. Card details go directly to Stripe and never pass through the CLI or Avrea servers.

The command waits until the new card appears.

**Options**

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).

##### `avr billing payment-methods list`

List payment methods.

```sh
avr billing payment-methods list [OPTIONS]
```

**JSON FIELDS**

`card_brand`, `card_exp_month`, `card_exp_year`, `card_last4`, `is_default`, `payment_method_id`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

##### `avr billing payment-methods remove`

Remove a payment method.

```sh
avr billing payment-methods remove [OPTIONS] PM_ID
```

**Arguments**

- `PM_ID`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `--yes` — Skip confirmation prompt.

##### `avr billing payment-methods set-default`

Set a payment method as the default.

```sh
avr billing payment-methods set-default [OPTIONS] PM_ID
```

**Arguments**

- `PM_ID`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).

#### `avr billing settings`

Show billing settings.

```sh
avr billing settings [OPTIONS]
```

**JSON FIELDS**

`billing_address`, `billing_emails`, `tax_id`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

#### `avr billing summary`

Show billing summary for the organization.

```sh
avr billing summary [OPTIONS]
```

**JSON FIELDS**

`billing_emails`, `default_payment_method`, `has_billing`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

#### `avr billing update-settings`

Update billing settings.

```sh
avr billing update-settings [OPTIONS]
```

**Examples**

```sh
avr billing update-settings --email billing@example.com
avr billing update-settings --tax-id EU123456789
avr billing update-settings --email a@example.com,b@example.com --tax-id FI12345678
```

**JSON FIELDS**

`billing_address`, `billing_emails`, `tax_id`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `--email <TEXT>` — Billing email address(es), comma-separated.
- `--tax-id <TEXT>` — Tax ID (e.g. VAT number).
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

### `avr audit-events`

View audit events for organization writes.

```sh
avr audit-events [OPTIONS] COMMAND [ARGS]...
```

#### `avr audit-events list`

List audit events for the organization.

```sh
avr audit-events list [OPTIONS]
```

**JSON FIELDS**

`acting_api_key_id`, `action`, `actor_type`, `actor_user_id`, `client_ip`, `created_at`, `event_data`, `event_id`, `resource_id`, `resource_type`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `--resource-type <TEXT>` — Filter by resource type (e.g. api_key, user).
- `--action <TEXT>` — Filter by action (CREATE, UPDATE, DELETE, ...).
- `--actor-user-id <TEXT>` — Filter by acting user id.
- `--from, --created-after <TEXT>` — ISO-8601 lower bound (inclusive) on created_at.
- `--to, --created-before <TEXT>` — ISO-8601 upper bound (exclusive) on created_at.
- `-L, --limit <INTEGER RANGE>` — Max events to return. _(default: `100`)_
- `--cursor <TEXT>` — Opaque cursor from a previous response's next_cursor.
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

### `avr repo`

Manage repositories, git mirrors, and public mirrors.

```sh
avr repo [OPTIONS] COMMAND [ARGS]...
```

#### `avr repo clone`

Clone a repository from its nearest available Avrea mirror.

```sh
avr repo clone [OPTIONS] REPOSITORY [DIRECTORY]
```

REPOSITORY is an owner/repository name or an Avrea repository ID (rep-...).
When several placements are available, the first to serve the repository
wins. A single placement is used directly. Use --placement to select an
exact URL or hostname. Requires Git 2.31 or newer.

The origin remote stays on the selected read-only mirror. A repository-local
Avrea credential helper obtains fresh Git JWTs for subsequent fetch and pull
operations using your Avrea login. Push changes to the source repository
using a separate remote. These Git tokens are short-lived, and shorter
still when obtained with a personal access token. Tokens are never saved
in the repository.

**Examples**

```sh
avr repo clone foo/faa
avr repo clone foo/faa my-checkout --depth 1
avr repo clone foo/faa --placement https://git.fi.a.avrea.io
```

**Arguments**

- `REPOSITORY`
- `[DIRECTORY]`

**Options**

- `--placement <TEXT>` — Exact mirror URL or hostname from the repository's placements.
- `--branch, -b <TEXT>` — Branch or tag to check out.
- `--depth <INTEGER RANGE>` — Create a shallow clone with this many commits.

#### `avr repo list`

List repositories you can access in an organization.

```sh
avr repo list [OPTIONS]
```

**Examples**

```sh
avr repo list
avr repo list --json full_name,repository_id
avr repo list --json '*' -q '.[].full_name'
```

**JSON FIELDS**

`full_name`, `platform`, `platform_repository_id`, `repository_id`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `-L, --limit <INTEGER RANGE>` — Max repositories to return. _(default: `100`)_
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

#### `avr repo mirror`

Manage this repository's avrea-git mirror (feature-flagged).

```sh
avr repo mirror [OPTIONS] COMMAND [ARGS]...
```

##### `avr repo mirror create`

Enable mirroring and place a connected repository at a location.

```sh
avr repo mirror create [OPTIONS] REPOSITORY
```

REPOSITORY is an owner/repo name on GitHub or a namespace/repo name on
GitLab (including nested groups). GitLab repositories cannot be mirrored
until GitLab mirroring is enabled for your organization. The repository
must already be connected to the
selected Avrea organization. Requires the organization admin role.

Safe to repeat: existing placements and their source configuration are
preserved. The initial sync runs asynchronously; use `mirror status`
with the returned repository ID to check progress.

**Examples**

```sh
avr repo mirror locations
avr repo mirror create acme/widgets --location gsc-fi
avr repo mirror create acme/team/widgets --source gitlab --location gsc-fi
```

**JSON FIELDS**

`enabled`, `full_name`, `placements`, `repository_id`

**Arguments**

- `REPOSITORY`

**Options**

- `--source <CHOICE>` — Source platform. GitLab requires GitLab mirroring to be enabled for your organization. _(choices: `github`, `gitlab` · default: `github`)_
- `--location <TEXT>` — Cluster ID, datacenter ID, or unique name from `avr repo mirror locations`. _(required)_
- `--org, -o <TEXT>` — Organization ID or slug. Uses the default organization.
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

##### `avr repo mirror disable`

Stop mirroring the repository into avrea-git.

```sh
avr repo mirror disable [OPTIONS]
```

Placements are kept but become inert, so re-enabling restores them.
Requires the organization admin role.

**Examples**

```sh
avr repo mirror disable
avr repo mirror disable --repo acme/widgets --yes
```

**JSON FIELDS**

`enabled`, `full_name`, `placements`, `repository_id`

**Options**

- `--repo, -R <TEXT>` — Repository (org/repo or rep-xxx). Auto-detected from git remote if omitted.
- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `--yes, -y` — Skip the confirmation prompt.
- `--source <CHOICE>` — Source platform. GitLab requires GitLab mirroring to be enabled for your organization. _(choices: `github`, `gitlab` · default: `github`)_
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

##### `avr repo mirror enable`

Declare the repository mirrored into avrea-git.

```sh
avr repo mirror enable [OPTIONS]
```

Enabling makes existing placements active again; a freshly declared
repository still needs at least one placement (`avr repo mirror place`)
before anything is synced. Requires the organization admin role.

**Examples**

```sh
avr repo mirror enable
avr repo mirror enable --repo acme/widgets
```

**JSON FIELDS**

`enabled`, `full_name`, `placements`, `repository_id`

**Options**

- `--repo, -R <TEXT>` — Repository (org/repo or rep-xxx). Auto-detected from git remote if omitted.
- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `--source <CHOICE>` — Source platform. GitLab requires GitLab mirroring to be enabled for your organization. _(choices: `github`, `gitlab` · default: `github`)_
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

##### `avr repo mirror locations`

List available mirror locations and their cluster IDs.

```sh
avr repo mirror locations [OPTIONS]
```

Use a cluster ID, datacenter ID, or unique name with `mirror create --location`.

**Examples**

```sh
avr repo mirror locations
avr repo mirror locations --json cluster_id,name
```

**JSON FIELDS**

`cluster_id`, `datacenter_id`, `name`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug. Uses the default organization.
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

##### `avr repo mirror place`

Place the repository's mirror in a git cluster.

```sh
avr repo mirror place [OPTIONS] CLUSTER_ID
```

CLUSTER_ID is one of the ids from `avr repo mirror locations`. Placing is
idempotent; a new placement syncs from the upstream platform copy.
Mirroring must be enabled first. Requires the organization admin role.

**Examples**

```sh
avr repo mirror place gsc-fi
avr repo mirror place gsc-fi --repo acme/widgets
```

**JSON FIELDS**

`enabled`, `full_name`, `placements`, `repository_id`

**Arguments**

- `CLUSTER_ID`

**Options**

- `--repo, -R <TEXT>` — Repository (org/repo or rep-xxx). Auto-detected from git remote if omitted.
- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `--source <CHOICE>` — Source platform. GitLab requires GitLab mirroring to be enabled for your organization. _(choices: `github`, `gitlab` · default: `github`)_
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

##### `avr repo mirror status`

Show the repository's git-mirror declaration and placements.

```sh
avr repo mirror status [OPTIONS]
```

**Examples**

```sh
avr repo mirror status
avr repo mirror status --repo acme/widgets
avr repo mirror status --json enabled,placements
```

**JSON FIELDS**

`enabled`, `full_name`, `placements`, `repository_id`

**Options**

- `--repo, -R <TEXT>` — Repository (org/repo or rep-xxx). Auto-detected from git remote if omitted.
- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `--source <CHOICE>` — Source platform. GitLab requires GitLab mirroring to be enabled for your organization. _(choices: `github`, `gitlab` · default: `github`)_
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

##### `avr repo mirror unplace`

Remove the repository's mirror from a git cluster.

```sh
avr repo mirror unplace [OPTIONS] CLUSTER_ID
```

The mirrored data in that cluster is dropped; other placements are
unaffected. Requires the organization admin role.

**Examples**

```sh
avr repo mirror unplace gsc-fi
avr repo mirror unplace gsc-fi --repo acme/widgets --yes
```

**JSON FIELDS**

`enabled`, `full_name`, `placements`, `repository_id`

**Arguments**

- `CLUSTER_ID`

**Options**

- `--repo, -R <TEXT>` — Repository (org/repo or rep-xxx). Auto-detected from git remote if omitted.
- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `--yes, -y` — Skip the confirmation prompt.
- `--source <CHOICE>` — Source platform. GitLab requires GitLab mirroring to be enabled for your organization. _(choices: `github`, `gitlab` · default: `github`)_
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

#### `avr repo public-mirror`

Request and browse mirrors of public GitHub repositories.

```sh
avr repo public-mirror [OPTIONS] COMMAND [ARGS]...
```

##### `avr repo public-mirror cancel`

Cancel one pending public-mirror request.

```sh
avr repo public-mirror cancel [OPTIONS] REQUEST_ID
```

An approved mirror is global and cannot be withdrawn by a requester.

**Examples**

```sh
avr repo public-mirror cancel pmr-0123456789abcdef0123456789abcdef
avr repo public-mirror cancel pmr-0123456789abcdef0123456789abcdef --yes
```

**JSON FIELDS**

`approval_state`, `created_at`, `github_snapshot`, `public_access_expires_at`, `reason`, `repository_full_name`, `repository_id`, `request_id`, `requester_organization_id`, `requester_user_id`, `review_note`, `reviewed_at`, `reviewed_by_user_id`, `status`, `updated_at`

**Arguments**

- `REQUEST_ID`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `--yes, -y` — Skip the confirmation prompt.
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

##### `avr repo public-mirror check`

Check whether a public GitHub repository mirror is available.

```sh
avr repo public-mirror check [OPTIONS] FULL_NAME
```

FULL_NAME must be an owner/repository name. This performs an exact lookup;
the global public-mirror catalog cannot be listed.

A repository that is not mirrored is an answer, not a failure: the command
reports ``Available: no`` (``available: false`` under --json) and exits 0.
Only a real failure — denied, malformed name, server error — exits non-zero.

**Examples**

```sh
avr repo public-mirror check rust-lang/rust
avr repo public-mirror check rust-lang/rust --json '*'
avr repo public-mirror check rust-lang/rust --json available,default_branch
```

**JSON FIELDS**

`approval_state`, `available`, `default_branch`, `https_clone_url`, `installation_kind`, `is_archived`, `is_disabled`, `is_fork`, `mirror_enabled`, `platform_owner_id`, `platform_owner_login`, `platform_owner_type`, `platform_pushed_at`, `platform_repository_id`, `platform_size_kb`, `public_access_expires_at`, `public_metadata_verified_at`, `repository_full_name`, `repository_id`

**Arguments**

- `FULL_NAME`

**Options**

- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

##### `avr repo public-mirror request`

Request a mirror of a public GitHub repository.

```sh
avr repo public-mirror request [OPTIONS] FULL_NAME
```

FULL_NAME is the canonical GitHub owner/repository name. Avrea validates
the repository with GitHub before recording the request.

**Examples**

```sh
avr repo public-mirror request rust-lang/rust
avr repo public-mirror request rust-lang/rust --reason "Build dependency"
avr repo public-mirror request rust-lang/rust --org acme --json '*'
```

**JSON FIELDS**

`approval_state`, `created_at`, `github_snapshot`, `public_access_expires_at`, `reason`, `repository_full_name`, `repository_id`, `request_id`, `requester_organization_id`, `requester_user_id`, `review_note`, `reviewed_at`, `reviewed_by_user_id`, `status`, `updated_at`

**Arguments**

- `FULL_NAME`

**Options**

- `--reason <TEXT>` — Why your organization needs this repository mirrored.
- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

##### `avr repo public-mirror requests`

List your organization's public-mirror requests.

```sh
avr repo public-mirror requests [OPTIONS]
```

**Examples**

```sh
avr repo public-mirror requests
avr repo public-mirror requests --org acme
avr repo public-mirror requests --json request_id,status,repository_full_name
```

**JSON FIELDS**

`approval_state`, `created_at`, `github_snapshot`, `public_access_expires_at`, `reason`, `repository_full_name`, `repository_id`, `request_id`, `requester_organization_id`, `requester_user_id`, `review_note`, `reviewed_at`, `reviewed_by_user_id`, `status`, `updated_at`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

##### `avr repo public-mirror view`

View one public-mirror request.

```sh
avr repo public-mirror view [OPTIONS] REQUEST_ID
```

**Examples**

```sh
avr repo public-mirror view pmr-0123456789abcdef0123456789abcdef
avr repo public-mirror view pmr-0123456789abcdef0123456789abcdef --json '*'
```

**JSON FIELDS**

`approval_state`, `created_at`, `github_snapshot`, `public_access_expires_at`, `reason`, `repository_full_name`, `repository_id`, `request_id`, `requester_organization_id`, `requester_user_id`, `review_note`, `reviewed_at`, `reviewed_by_user_id`, `status`, `updated_at`

**Arguments**

- `REQUEST_ID`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

### `avr org`

Manage organizations and installations.

```sh
avr org [OPTIONS] COMMAND [ARGS]...
```

#### `avr org create`

Create a new organization.

```sh
avr org create [OPTIONS] NAME
```

**JSON FIELDS**

`name`, `organization_id`, `role`, `slug`

**Arguments**

- `NAME`

**Options**

- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

#### `avr org email-domain`

Claim and verify organization email domains.

```sh
avr org email-domain [OPTIONS] COMMAND [ARGS]...
```

##### `avr org email-domain claim`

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

- `DOMAIN`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

##### `avr org email-domain list`

List claimed organization email domains (admin only).

```sh
avr org email-domain list [OPTIONS]
```

**JSON FIELDS**

`created_at`, `dns_record_name`, `dns_record_value`, `domain`, `organization_email_domain_id`, `verified`, `verified_at`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

##### `avr org email-domain set`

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

- `DOMAINS...`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `--yes, -y` — Skip confirmation prompt.

##### `avr org email-domain verify`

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

- `DOMAIN`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

#### `avr org governance`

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

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

#### `avr org install`

Manage GitHub and GitLab installations.

```sh
avr org install [OPTIONS] COMMAND [ARGS]...
```

##### `avr org install add`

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

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `--platform <CHOICE>` — Source platform to install. _(choices: `github`, `gitlab` · default: `github`)_
- `--group-full-path <TEXT>` — GitLab group full path, such as acme/platform.
- `--project-selection <CHOICE>` — GitLab project selection mode. _(choices: `all`, `selected`)_
- `--project-id <INTEGER RANGE>` — GitLab numeric project ID to select (repeatable, up to 1,000). _(repeatable)_
- `--access-token-stdin` — Read the GitLab group access token from stdin instead of prompting.
- `--no-browser` — Do not open browser automatically.
- `--wait-seconds <INTEGER>` — Seconds to wait for detection. _(default: `120`)_
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

##### `avr org install list`

List accessible installations across all your organizations.

```sh
avr org install list [OPTIONS]
```

**JSON FIELDS**

`created_at`, `installation_id`, `organization_name`, `organization_slug`, `platform`, `platform_installation_id`, `platform_settings_url`, `state`, `target_id`, `target_name`, `target_type`, `configured_runner_count`, `degraded_runner_count`

**Options**

- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

##### `avr org install remove`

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

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `--installation-id <TEXT>` — Installation ID to remove (ins-xxx format) _(required)_
- `--yes, -y` — Skip confirmation prompt.
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

##### `avr org install rotate`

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

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `--installation-id <TEXT>` — GitLab installation ID (ins-xxx format). _(required)_
- `--access-token-stdin` — Read the GitLab group access token from stdin instead of prompting.
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

##### `avr org install rotate-signing-token`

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

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `--installation-id <TEXT>` — GitLab installation ID (ins-xxx format). _(required)_
- `--reset` — End every earlier signing token at once. Allowed only at the limit.
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

##### `avr org install runner`

Manage GitLab runners, one per Linux machine type.

```sh
avr org install runner [OPTIONS] COMMAND [ARGS]...
```

###### `avr org install runner create`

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

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `--installation-id <TEXT>` — GitLab installation ID (ins-xxx format). _(required)_
- `--machine-type <TEXT>` — Machine type to create; repeat for multiple machine types. _(repeatable · required)_
- `--protected` — Restrict the runners to protected branches and tags.
- `--personal-access-token-stdin` — Read your GitLab personal access token from standard input instead of a hidden prompt.
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

###### `avr org install runner delete`

Remove MACHINE_TYPE's runner configuration from Avrea.

```sh
avr org install runner delete [OPTIONS] MACHINE_TYPE
```

The runner object in GitLab remains for the group Owner to remove.

**JSON FIELDS**

`deleted`, `installation_id`, `machine_type`

**Arguments**

- `MACHINE_TYPE`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `--installation-id <TEXT>` — GitLab installation ID (ins-xxx format). _(required)_
- `--yes, -y` — Skip the confirmation prompt.
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

###### `avr org install runner list`

List all machine types, runner status, and exact GitLab setup instructions.

```sh
avr org install runner list [OPTIONS]
```

**JSON FIELDS**

`data`, `setup`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `--installation-id <TEXT>` — GitLab installation ID (ins-xxx format). _(required)_
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

###### `avr org install runner set`

Verify and configure MACHINE_TYPE, replacing its previous runner if present.

```sh
avr org install runner set [OPTIONS] MACHINE_TYPE
```

Read the token from a hidden prompt or --runner-token-stdin.

**JSON FIELDS**

`architecture`, `configured`, `cpu_count`, `description`, `disk_gb`, `invalid_at`, `machine_type`, `memory_mb`, `paused`, `run_untagged`, `runner_id`, `status`, `tag`, `token_expires_at`, `verified_at`

**Arguments**

- `MACHINE_TYPE`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `--installation-id <TEXT>` — GitLab installation ID (ins-xxx format). _(required)_
- `--runner-token-stdin` — Read the runner authentication token from standard input.
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

##### `avr org install set-selection`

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

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `--installation-id <TEXT>` — GitLab installation ID (ins-xxx format). _(required)_
- `--project-selection <CHOICE>` — Project selection mode. _(choices: `all`, `selected` · required)_
- `--project-id <INTEGER RANGE>` — GitLab numeric project ID to select (repeatable, up to 1,000). _(repeatable)_
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

#### `avr org invitation`

Invite people to the organization and answer invitations.

```sh
avr org invitation [OPTIONS] COMMAND [ARGS]...
```

Administrators use list, create, resend, revoke and collaborators,
which act on the organization. received, accept and decline act on
your own invitations and need no organization, so they also work
before you belong to one.

##### `avr org invitation accept`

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

- `INVITATION`

**Options**

- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

##### `avr org invitation collaborators`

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

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `--search <TEXT>` — Show only usernames that contain this text.
- `--order <CHOICE>` — Sort order. _(choices: `login.asc`, `repository_count.desc` · default: `login.asc`)_
- `-L, --limit <INTEGER RANGE>` — Max collaborators to return. _(default: `50`)_
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

##### `avr org invitation create`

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

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `--email <TEXT>` — Invite the person at this email address.
- `--github-username <TEXT>` — Invite the GitHub account with this username.
- `--github-user-id <TEXT>` — The GitHub account's numeric ID, which names the account if the username has changed.
- `--role <CHOICE>` — The role the person gets on accepting. _(choices: `user`, `billing_admin`, `admin` · default: `user`)_
- `-y, --yes` — Invite with a role other than user without asking.
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

##### `avr org invitation decline`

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

- `INVITATION`

**Options**

- `-y, --yes` — Decline without asking.
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

##### `avr org invitation list`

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

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `--status <CHOICE>` — Show only invitations in this status. _(choices: `pending`, `accepted`, `revoked`, `declined`)_
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

##### `avr org invitation received`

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

- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

##### `avr org invitation resend`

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

- `INVITATION`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

##### `avr org invitation revoke`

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

- `INVITATION`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `-y, --yes` — Revoke without asking.
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

#### `avr org list`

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

- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

#### `avr org members`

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

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

##### `avr org members access`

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

- `MEMBER`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

##### `avr org members capability`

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

###### `avr org members capability add`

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

- `[MEMBER...]`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `--capability <CHOICE>` — A capability; repeat for more. _(choices: `manage_billing`, `manage_ci_installations`, `manage_sso`, `manage_audit_exports` · repeatable · required)_
- `--file <TEXT>` — Read members from a file, one per line; - reads standard input.
- `-y, --yes` — Grant without asking.
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

###### `avr org members capability remove`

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

- `[MEMBER...]`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `--capability <CHOICE>` — A capability; repeat for more. _(choices: `manage_billing`, `manage_ci_installations`, `manage_sso`, `manage_audit_exports` · repeatable · required)_
- `--file <TEXT>` — Read members from a file, one per line; - reads standard input.
- `-y, --yes` — Remove without asking.
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

##### `avr org members edit`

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

- `MEMBER`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `--role <CHOICE>` — The member's new role. _(choices: `user`, `billing_admin`, `admin` · required)_
- `-y, --yes` — Change the role without asking.
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

##### `avr org members remove`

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

- `MEMBER`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `-y, --yes` — Remove without asking.
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

#### `avr org saml`

Configure SAML single sign-on for an organization.

```sh
avr org saml [OPTIONS] COMMAND [ARGS]...
```

##### `avr org saml configure`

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

- `METADATA`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `--email-attribute, --attr-email <TEXT>` — IdP attribute carrying the member email. _(default: `email`)_
- `--given-name-attribute, --attr-given-name <TEXT>` — IdP given-name attribute.
- `--family-name-attribute, --attr-family-name <TEXT>` — IdP family-name attribute.
- `--groups-attribute, --attr-groups <TEXT>` — IdP groups attribute.
- `--default-role <CHOICE>` — Role assigned to JIT-provisioned members. _(choices: `user`, `admin`, `billing_admin` · default: `user`)_
- `--jit-provisioning / --no-jit-provisioning` — Allow SAML to provision new members. _(default: `True`)_
- `--allow-idp-initiated / --no-allow-idp-initiated` — Allow sign-in initiated from the IdP.
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

##### `avr org saml enforcement`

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

- `STATE` _(choices: `on`, `off`)_

**Options**

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

##### `avr org saml mapping`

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

###### `avr org saml mapping add`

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

- `IDP_GROUP`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `--group <TEXT>` — A group SAML owns: a group ID (grp-...), a path, or a name or other end of a path only one group has.
- `--new-group <TEXT>` — Create a group SAML owns with this name.
- `--parent <TEXT>` — The new group's parent: a group ID (grp-...), a path, or a name or other end of a path only one group has.
- `--label <TEXT>` — A short label shown with the new group.
- `-y, --yes` — Map without asking.
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

###### `avr org saml mapping list`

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

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `-L, --limit <INTEGER RANGE>` — Max mappings to return. _(default: `100`)_
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

###### `avr org saml mapping remove`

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

- `MAPPING`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `-y, --yes` — Remove without asking.
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

##### `avr org saml remove`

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

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `--yes, -y` — Skip confirmation prompt.

##### `avr org saml show`

Show the current SAML configuration (admin only).

```sh
avr org saml show [OPTIONS]
```

**JSON FIELDS**

`allow_idp_initiated`, `attr_email`, `attr_family_name`, `attr_given_name`, `attr_groups`, `created_at`, `default_role`, `idp_entity_id`, `idp_slo_url`, `idp_sso_url`, `is_enforced`, `jit_provisioning`, `name_id_format`, `organization_id`, `organization_saml_config_id`, `updated_at`

**Options**

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

##### `avr org saml sp-metadata`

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

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).

##### `avr org saml test`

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

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `--no-browser` — Print the test URL without opening a browser.

##### `avr org saml unmapped-groups`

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

- `--org, -o <TEXT>` — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- `-L, --limit <INTEGER RANGE>` — Max IdP groups to return. _(default: `100`)_
- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

### `avr health`

Check Avrea platform status.

```sh
avr health [OPTIONS]
```

**Examples**

```sh
avr health
avr health --json status
avr health --json '*' -q '.status'
```

**JSON FIELDS**

`status`

**Options**

- `--json <TEXT>` — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- `-q, --jq <TEXT>` — Filter --json output through a jq expression.

### `avr api`

Call an Avrea API endpoint.

```sh
avr api [OPTIONS] <endpoint>
```

Use GET by default, or POST when supplying fields or input. With GET, HEAD, or --input, fields become query parameters.

**Examples**

```sh
avr api users/me/organizations
avr api /orgs/acme/workflow-runs -X GET -F limit=5
avr api /logs/search --input search.json
avr api users/me/organizations -i
```

**Arguments**

- `ENDPOINT`

**Options**

- `--field, -F <TEXT>` — Add a typed field (key=value, @file or @-). _(default: `()` · repeatable)_
- `--header, -H <TEXT>` — Set a request header (name: value). _(default: `()` · repeatable)_
- `--include, -i` — Print response status and headers.
- `--input <TEXT>` — Read the body from a file or - for stdin.
- `--jq, -q <TEXT>` — Filter the JSON response.
- `--method, -X <TEXT>` — HTTP request method.
- `--raw-field, -f <TEXT>` — Add a literal string field (key=value). _(default: `()` · repeatable)_
- `--silent` — Suppress the response body.

### `avr feedback`

Send feedback or report a bug.

```sh
avr feedback [OPTIONS] MESSAGE | status FEEDBACK_ID
```

Send MESSAGE to the Avrea team. Sign in with avr auth device-login or avr auth login
first.

Use --bug for a bug report and --org SLUG_OR_ID to attribute it to an
organization. Without --org, feedback is personal, regardless of your default
organization. Contact details come from your account.

The idempotency key is printed before sending. If the response is lost or
the server asks you to retry, repeat the same message, --bug setting and organization
with --idempotency-key KEY. For a key conflict, use the original content
or omit --idempotency-key to create a new submission.
Acceptance queues delivery; use avr feedback status FEEDBACK_ID to check it.
Use -- before a message beginning with a dash, help, or a word resembling status.

**Examples**

```sh
avr feedback "Please support Lambda Cloud"
avr feedback --bug "Run logs are missing"
avr feedback status FEEDBACK_ID
```

**JSON FIELDS**

`created_at`, `id`, `idempotency_key`, `status`

**Arguments**

- `[MESSAGE]`

**Options**

- `--bug` — Mark the feedback as a bug report.
- `--idempotency-key <TEXT>` — Reuse a previous submission UUID (normalized to 32 lowercase hex characters).
- `--jq, -q <TEXT>` — Filter JSON with an embedded jq expression.
- `--json <TEXT>` — Output comma-separated fields, * for all, or ? to list fields.
- `--org, -o <TEXT>` — Attribute feedback to this organization slug or ID.

#### `avr feedback status`

Read the delivery status of your feedback.

```sh
avr feedback status [OPTIONS] FEEDBACK_ID
```

**JSON FIELDS**

`created_at`, `id`, `status`

**Arguments**

- `FEEDBACK_ID`

**Options**

- `--jq, -q <TEXT>` — Filter JSON with an embedded jq expression.
- `--json <TEXT>` — Output comma-separated fields, * for all, or ? to list fields.

### `avr secret`

Manage organization and repository secrets.

```sh
avr secret [OPTIONS] COMMAND [ARGS]...
```

#### `avr secret delete`

Delete one scoped value, or the whole name with --all.

```sh
avr secret delete [OPTIONS] NAME
```

**JSON FIELDS**

`availability`, `label`, `message`, `name`, `resource_id`, `stage`, `status`, `variant_id`, `version_id`

**Arguments**

- `NAME`

**Options**

- `--all` — Delete the name and all of its scoped values.
- `--jq, -q <TEXT>` — Filter JSON with an embedded jq expression.
- `--json <TEXT>` — Output comma-separated fields, * for all, or ? to list fields.
- `--org, -o <TEXT>` — Organization ID or slug; does not broaden availability.
- `--repo, -R <TEXT>` — Repository full name or ID; defaults to the current checkout.
- `--variant <TEXT>` — Select an existing scoped value by label.
- `--variant-id <TEXT>` — Select an existing scoped value by ID.
- `--yes, -y` — Skip confirmation.

#### `avr secret edit`

Edit description, label, or availability without replacing a value.

```sh
avr secret edit [OPTIONS] NAME
```

**JSON FIELDS**

`availability`, `label`, `message`, `name`, `resource_id`, `stage`, `status`, `variant_id`, `version_id`

**Arguments**

- `NAME`

**Options**

- `--branch <TEXT>` — Branch pattern; repeat for alternatives. _(default: `()` · repeatable)_
- `--clear-branch` — Remove branch restrictions.
- `--clear-env` — Remove environment restrictions.
- `--clear-label` — Clear the scoped value label.
- `--clear-workflow` — Remove workflow restrictions.
- `--description <TEXT>` — Organization-wide description shared by all scoped values; an empty string clears it.
- `--env, -e <TEXT>` — Environment pattern; repeat for alternatives. _(default: `()` · repeatable)_
- `--jq, -q <TEXT>` — Filter JSON with an embedded jq expression.
- `--json <TEXT>` — Output comma-separated fields, * for all, or ? to list fields.
- `--label <TEXT>` — Label for the scoped value.
- `--org, -o <TEXT>` — Organization ID or slug; does not broaden availability.
- `--repo, -R <TEXT>` — Repository full name or ID; defaults to the current checkout.
- `--repos <TEXT>` — Organization availability: repository names or IDs, comma-separated. _(default: `()` · repeatable)_
- `--variant <TEXT>` — Select an existing scoped value by label.
- `--variant-id <TEXT>` — Select an existing scoped value by ID.
- `--visibility <TEXT>` — Organization availability: all, private, or selected (requires --repos).
- `--workflow <TEXT>` — Workflow path pattern; repeat for alternatives. _(default: `()` · repeatable)_

#### `avr secret get`

Inspect a secret.

```sh
avr secret get [OPTIONS] NAME
```

**JSON FIELDS**

`as_file`, `description`, `name`, `secret_id`, `updated_at`, `variants`

**Arguments**

- `NAME`

**Options**

- `--jq, -q <TEXT>` — Filter JSON with an embedded jq expression.
- `--json <TEXT>` — Output comma-separated fields, * for all, or ? to list fields.
- `--org, -o <TEXT>` — Organization ID or slug; does not broaden availability.
- `--repo, -R <TEXT>` — Repository full name or ID; defaults to the current checkout.
- `--variant <TEXT>` — Select an existing scoped value by label.
- `--variant-id <TEXT>` — Select an existing scoped value by ID.
- `--version-id <TEXT>` — Inspect a specific submitted version without resubmitting it.

#### `avr secret list`

List names, scoped-value counts, and update times.

```sh
avr secret list [OPTIONS]
```

**JSON FIELDS**

`as_file`, `description`, `name`, `secret_id`, `updated_at`, `variants`

**Options**

- `--jq, -q <TEXT>` — Filter JSON with an embedded jq expression.
- `--json <TEXT>` — Output comma-separated fields, * for all, or ? to list fields.
- `--org, -o <TEXT>` — Organization ID or slug; does not broaden availability.
- `--repo, -R <TEXT>` — Repository full name or ID; defaults to the current checkout.

#### `avr secret set`

Create or replace a scoped value.

```sh
avr secret set [OPTIONS] [NAME]
```

**JSON FIELDS**

`availability`, `label`, `message`, `name`, `resource_id`, `stage`, `status`, `variant_id`, `version_id`

**Arguments**

- `[NAME]`

**Options**

- `--branch <TEXT>` — Branch pattern; repeat for alternatives. _(default: `()` · repeatable)_
- `--description <TEXT>` — Description for a newly created name; use edit to change an existing description.
- `--env, -e <TEXT>` — Environment pattern; repeat for alternatives. _(default: `()` · repeatable)_
- `--env-file, -f <TEXT>` — Read literal NAME=value entries from a dotenv file (- for stdin); no expansion.
- `--jq, -q <TEXT>` — Filter JSON with an embedded jq expression.
- `--json <TEXT>` — Output comma-separated fields, * for all, or ? to list fields.
- `--label <TEXT>` — Label for the scoped value.
- `--org, -o <TEXT>` — Organization ID or slug; does not broaden availability.
- `--repo, -R <TEXT>` — Repository full name or ID; defaults to the current checkout.
- `--repos <TEXT>` — Organization availability: repository names or IDs, comma-separated. _(default: `()` · repeatable)_
- `--type <TEXT>` — Secret type: env_var or file; chosen at creation. _(default: `env_var`)_
- `--variant <TEXT>` — Select an existing scoped value by label.
- `--variant-id <TEXT>` — Select an existing scoped value by ID.
- `--visibility <TEXT>` — Organization availability: all, private, or selected (requires --repos).
- `--wait <TEXT>` — Wait for write confirmation. With 0s, return the receipt immediately; unconfirmed writes exit nonzero. _(default: `30s`)_
- `--workflow <TEXT>` — Workflow path pattern; repeat for alternatives. _(default: `()` · repeatable)_

### `avr variable`

Manage organization and repository variables.

```sh
avr variable [OPTIONS] COMMAND [ARGS]...
```

#### `avr variable delete`

Delete one scoped value, or the whole name with --all.

```sh
avr variable delete [OPTIONS] NAME
```

**JSON FIELDS**

`availability`, `label`, `message`, `name`, `resource_id`, `stage`, `status`, `variant_id`, `version_id`

**Arguments**

- `NAME`

**Options**

- `--all` — Delete the name and all of its scoped values.
- `--jq, -q <TEXT>` — Filter JSON with an embedded jq expression.
- `--json <TEXT>` — Output comma-separated fields, * for all, or ? to list fields.
- `--org, -o <TEXT>` — Organization ID or slug; does not broaden availability.
- `--repo, -R <TEXT>` — Repository full name or ID; defaults to the current checkout.
- `--variant <TEXT>` — Select an existing scoped value by label.
- `--variant-id <TEXT>` — Select an existing scoped value by ID.
- `--yes, -y` — Skip confirmation.

#### `avr variable edit`

Edit description, label, or availability without replacing a value.

```sh
avr variable edit [OPTIONS] NAME
```

**JSON FIELDS**

`availability`, `label`, `message`, `name`, `resource_id`, `stage`, `status`, `variant_id`, `version_id`

**Arguments**

- `NAME`

**Options**

- `--branch <TEXT>` — Branch pattern; repeat for alternatives. _(default: `()` · repeatable)_
- `--clear-branch` — Remove branch restrictions.
- `--clear-env` — Remove environment restrictions.
- `--clear-label` — Clear the scoped value label.
- `--clear-workflow` — Remove workflow restrictions.
- `--description <TEXT>` — Organization-wide description shared by all scoped values; an empty string clears it.
- `--env, -e <TEXT>` — Environment pattern; repeat for alternatives. _(default: `()` · repeatable)_
- `--jq, -q <TEXT>` — Filter JSON with an embedded jq expression.
- `--json <TEXT>` — Output comma-separated fields, * for all, or ? to list fields.
- `--label <TEXT>` — Label for the scoped value.
- `--org, -o <TEXT>` — Organization ID or slug; does not broaden availability.
- `--repo, -R <TEXT>` — Repository full name or ID; defaults to the current checkout.
- `--repos <TEXT>` — Organization availability: repository names or IDs, comma-separated. _(default: `()` · repeatable)_
- `--variant <TEXT>` — Select an existing scoped value by label.
- `--variant-id <TEXT>` — Select an existing scoped value by ID.
- `--visibility <TEXT>` — Organization availability: all, private, or selected (requires --repos).
- `--workflow <TEXT>` — Workflow path pattern; repeat for alternatives. _(default: `()` · repeatable)_

#### `avr variable get`

Inspect a variable.

```sh
avr variable get [OPTIONS] NAME
```

**JSON FIELDS**

`availability`, `current_version`, `current_version_created_at`, `current_version_id`, `has_value`, `label`, `updated_at`, `value`, `variable_variant_id`

**Arguments**

- `NAME`

**Options**

- `--jq, -q <TEXT>` — Filter JSON with an embedded jq expression.
- `--json <TEXT>` — Output comma-separated fields, * for all, or ? to list fields.
- `--org, -o <TEXT>` — Organization ID or slug; does not broaden availability.
- `--repo, -R <TEXT>` — Repository full name or ID; defaults to the current checkout.
- `--variant <TEXT>` — Select an existing scoped value by label.
- `--variant-id <TEXT>` — Select an existing scoped value by ID.

#### `avr variable list`

List names, scoped-value counts, and update times.

```sh
avr variable list [OPTIONS]
```

**JSON FIELDS**

`description`, `name`, `updated_at`, `variable_id`, `variants`

**Options**

- `--jq, -q <TEXT>` — Filter JSON with an embedded jq expression.
- `--json <TEXT>` — Output comma-separated fields, * for all, or ? to list fields.
- `--org, -o <TEXT>` — Organization ID or slug; does not broaden availability.
- `--repo, -R <TEXT>` — Repository full name or ID; defaults to the current checkout.

#### `avr variable set`

Create or replace a scoped value.

```sh
avr variable set [OPTIONS] [NAME]
```

**JSON FIELDS**

`availability`, `label`, `message`, `name`, `resource_id`, `stage`, `status`, `variant_id`, `version_id`

**Arguments**

- `[NAME]`

**Options**

- `--body, -b <TEXT>` — Variable value; otherwise prompt or read stdin.
- `--branch <TEXT>` — Branch pattern; repeat for alternatives. _(default: `()` · repeatable)_
- `--description <TEXT>` — Description for a newly created name; use edit to change an existing description.
- `--env, -e <TEXT>` — Environment pattern; repeat for alternatives. _(default: `()` · repeatable)_
- `--env-file, -f <TEXT>` — Read literal NAME=value entries from a dotenv file (- for stdin); no expansion.
- `--jq, -q <TEXT>` — Filter JSON with an embedded jq expression.
- `--json <TEXT>` — Output comma-separated fields, * for all, or ? to list fields.
- `--label <TEXT>` — Label for the scoped value.
- `--org, -o <TEXT>` — Organization ID or slug; does not broaden availability.
- `--repo, -R <TEXT>` — Repository full name or ID; defaults to the current checkout.
- `--repos <TEXT>` — Organization availability: repository names or IDs, comma-separated. _(default: `()` · repeatable)_
- `--variant <TEXT>` — Select an existing scoped value by label.
- `--variant-id <TEXT>` — Select an existing scoped value by ID.
- `--visibility <TEXT>` — Organization availability: all, private, or selected (requires --repos).
- `--workflow <TEXT>` — Workflow path pattern; repeat for alternatives. _(default: `()` · repeatable)_
