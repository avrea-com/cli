---
title: avr run
description: "View and manage CI workflow runs."
---

View and manage CI workflow runs.

```sh
avr run [OPTIONS] COMMAND [ARGS]...
```

## Subcommands

### `avr run cancel`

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

- <code class="cli-arg">RUN</code>

**Options**

- <code class="cli-flag">&#x2D;&#x2D;org, -o</code> <code class="cli-value">&lt;TEXT&gt;</code> — Organization ID or slug.
- <code class="cli-flag">-y, &#x2D;&#x2D;yes</code> — Skip the confirmation prompt.

### `avr run diagnose`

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

- <code class="cli-arg">RUN</code>

**Options**

- <code class="cli-flag">&#x2D;&#x2D;org, -o</code> <code class="cli-value">&lt;TEXT&gt;</code> — Organization ID or slug.
- <code class="cli-flag">&#x2D;&#x2D;repo, -R</code> <code class="cli-value">&lt;TEXT&gt;</code> — Repository (org/repo or rep-xxx) the run must belong to.
- <code class="cli-flag">&#x2D;&#x2D;json</code> — Output the diagnostic report as JSON.

### `avr run list`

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

- <code class="cli-flag">&#x2D;&#x2D;org, -o</code> <code class="cli-value">&lt;TEXT&gt;</code> — Organization ID or slug. Uses default org if not specified (see: avr config set org).
- <code class="cli-flag">&#x2D;&#x2D;repo, -R</code> <code class="cli-value">&lt;TEXT&gt;</code> — Filter by repository (org/repo or rep-xxx). Pass --repo more than once to filter multiple repositories. Auto-detected from git remote if omitted. _(repeatable)_
- <code class="cli-flag">&#x2D;&#x2D;status</code> <code class="cli-value">&lt;CHOICE&gt;</code> — Filter by state (queued, in_progress, completed) or conclusion (success, failure, ...). Repeatable. _(choices: `action_required`, `cancelled`, `completed`, `failure`, `in_progress`, `neutral`, `queued`, `skipped`, `stale`, `startup_failure`, `success`, `timed_out` · repeatable)_
- <code class="cli-flag">&#x2D;&#x2D;branch</code> <code class="cli-value">&lt;TEXT&gt;</code> — Filter by branch (repeatable); runs of local changes match the branch they were taken from. _(repeatable)_
- <code class="cli-flag">&#x2D;&#x2D;ci-provider</code> <code class="cli-value">&lt;CHOICE&gt;</code> — Filter by CI engine. _(choices: `github_actions`, `gitlab_ci`, `avrea_ci`)_
- <code class="cli-flag">-w, &#x2D;&#x2D;workflow</code> <code class="cli-value">&lt;TEXT&gt;</code> — Filter by workflow ID (wfl-, repeatable). _(repeatable)_
- <code class="cli-flag">&#x2D;&#x2D;since</code> <code class="cli-value">&lt;TEXT&gt;</code> — Relative time window: '7d', '24h', etc. Sugar for --created-after.
- <code class="cli-flag">&#x2D;&#x2D;from, &#x2D;&#x2D;created-after</code> <code class="cli-value">&lt;TEXT&gt;</code> — Only runs created after this ISO timestamp.
- <code class="cli-flag">&#x2D;&#x2D;to, &#x2D;&#x2D;created-before</code> <code class="cli-value">&lt;TEXT&gt;</code> — Only runs created before this ISO timestamp.
- <code class="cli-flag">-L, &#x2D;&#x2D;limit</code> <code class="cli-value">&lt;INTEGER RANGE&gt;</code> — Max runs to return. _(default: `20`)_
- <code class="cli-flag">&#x2D;&#x2D;cursor</code> <code class="cli-value">&lt;TEXT&gt;</code> — Pagination cursor from a previous response.
- <code class="cli-flag">&#x2D;&#x2D;order</code> <code class="cli-value">&lt;CHOICE&gt;</code> — Sort order. _(choices: `created_at.desc`, `created_at.asc` · default: `created_at.desc`)_
- <code class="cli-flag">&#x2D;&#x2D;json</code> <code class="cli-value">&lt;TEXT&gt;</code> — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- <code class="cli-flag">-q, &#x2D;&#x2D;jq</code> <code class="cli-value">&lt;TEXT&gt;</code> — Filter --json output through a jq expression.
- <code class="cli-flag">&#x2D;&#x2D;web</code> — Open in browser.

### `avr run logs`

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

- <code class="cli-arg">RUN</code>

**Options**

- <code class="cli-flag">&#x2D;&#x2D;org, -o</code> <code class="cli-value">&lt;TEXT&gt;</code> — Organization ID or slug.
- <code class="cli-flag">&#x2D;&#x2D;job</code> <code class="cli-value">&lt;TEXT&gt;</code> — Restrict to GitHub jobs whose name contains this string.
- <code class="cli-flag">-f, &#x2D;&#x2D;follow</code> — Tail logs as they appear (running jobs only).
- <code class="cli-flag">&#x2D;&#x2D;failed</code> — Show only logs from failed jobs.
- <code class="cli-flag">&#x2D;&#x2D;all-levels</code> — Include diagnostic-level lines (off by default).
- <code class="cli-flag">&#x2D;&#x2D;no-pager</code> — Print directly to stdout instead of paging through `less`. Same as setting AVR_PAGER=''.

### `avr run rerun`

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

- <code class="cli-arg">RUN</code>

**Options**

- <code class="cli-flag">&#x2D;&#x2D;org, -o</code> <code class="cli-value">&lt;TEXT&gt;</code> — Organization ID or slug.
- <code class="cli-flag">&#x2D;&#x2D;failed</code> — Re-run failed jobs and dependents; includes cancelled jobs for Avrea CI.
- <code class="cli-flag">&#x2D;&#x2D;job</code> <code class="cli-value">&lt;TEXT&gt;</code> — Avrea job name or ID to rerun with dependents; repeat for multiple jobs. _(repeatable)_
- <code class="cli-flag">&#x2D;&#x2D;idempotency-key</code> <code class="cli-value">&lt;UUID&gt;</code> — Reuse a previous Avrea CI rerun request UUID.
- <code class="cli-flag">-y, &#x2D;&#x2D;yes</code> — Skip the confirmation prompt.

### `avr run view`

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

- <code class="cli-arg">[RUN]</code>

**Options**

- <code class="cli-flag">&#x2D;&#x2D;org, -o</code> <code class="cli-value">&lt;TEXT&gt;</code> — Organization ID or slug.
- <code class="cli-flag">&#x2D;&#x2D;repo, -R</code> <code class="cli-value">&lt;TEXT&gt;</code> — Repository (org/repo or rep-xxx) the run must belong to. Without RUN, show its recent runs.
- <code class="cli-flag">&#x2D;&#x2D;steps</code> — Expand each job to show its individual steps.
- <code class="cli-flag">&#x2D;&#x2D;log</code> — Print full logs for all jobs.
- <code class="cli-flag">&#x2D;&#x2D;log-failed</code> — Print logs only for failed steps.
- <code class="cli-flag">&#x2D;&#x2D;job</code> <code class="cli-value">&lt;TEXT&gt;</code> — Restrict view and logs to jobs whose name contains this string.
- <code class="cli-flag">&#x2D;&#x2D;json</code> <code class="cli-value">&lt;TEXT&gt;</code> — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- <code class="cli-flag">-q, &#x2D;&#x2D;jq</code> <code class="cli-value">&lt;TEXT&gt;</code> — Filter --json output through a jq expression.
- <code class="cli-flag">&#x2D;&#x2D;web</code> — Open in browser.
- <code class="cli-flag">&#x2D;&#x2D;no-pager</code> — Print logs directly to stdout instead of paging through `less`. Same as setting AVR_PAGER=''.

### `avr run watch`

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

- <code class="cli-arg">[RUN]</code>

**Options**

- <code class="cli-flag">&#x2D;&#x2D;org, -o</code> <code class="cli-value">&lt;TEXT&gt;</code> — Organization ID or slug.
- <code class="cli-flag">&#x2D;&#x2D;repo, -R</code> <code class="cli-value">&lt;TEXT&gt;</code> — Scope the auto-select to a repo (org/name or rep-xxx, repeatable). Auto-detected from git remote if omitted. _(repeatable)_
- <code class="cli-flag">&#x2D;&#x2D;exit-status</code> — Exit non-zero if run failed.
- <code class="cli-flag">&#x2D;&#x2D;interval</code> <code class="cli-value">&lt;INTEGER&gt;</code> — Refresh interval in seconds; every second instead before the run has jobs and while a job is queued. _(default: `3`)_
- <code class="cli-flag">&#x2D;&#x2D;ndjson</code> — Force NDJSON event stream (default when stdout isn't a TTY).
