# Diagnose a failed or slow run

Check the run's state first. This prints its status and conclusion and each
job's ID, name, state and conclusion, without the steps that make the full
JSON large:

```sh
avr run view <run> --json status,conclusion,jobs --jq '{status, conclusion, jobs: [.jobs[] | {job_id, job_name, state, conclusion}]}'
```

If the run succeeded or is still queued or in progress, and no finished job has
a conclusion other than `success` or `skipped`, report that and stop unless the
user named a problem. A job can fail while its run is still in progress.
Otherwise, or when the user says the run is slow or stuck, work from the
cheapest evidence to the most expensive:

```sh
avr run diagnose <run>
avr run view <run> --log-failed
avr tests list <run> --all-jobs --status failed --status errored
avr job logs <job-id> --failed
avr job metrics <job-id> --source cpu --source memory --source filesystem
avr log search --repo owner/name --query "<error text>" --level error
avr artifact list owner/name --run-id <run>
```

- `run diagnose` combines failed steps, each job's slowest steps, log tails,
  queue and execution timings, runner metrics and a baseline from earlier
  successful runs. Start there. `--json` adds each job's details and is many
  times larger; use it only for a field the text leaves out.
- `tests list <run> --all-jobs` reads every job of the run; `--job <name>`
  reads one. A failed test is data, not a command error. A listing returns at
  most `--limit` results; when it reports a continuation cursor, continue with
  `--cursor` before saying which tests failed. A job whose results could not
  be listed is named; read it with `avr tests list <job-id>` before saying it
  had no failures.
- For one failed test, `avr tests view <result-id>` prints its failure summary
  and when it started failing on its branch: the last pass and the first
  failure. `tests list`, `tests search` and `tests rank` print that command
  under their table for each failed or errored row; every row's `result_id`
  is in their `--json '*'` output. `avr tests history <test>` lists its
  earlier runs, and
  `avr tests rank --order failed_reports.desc` the tests that failed in the
  most recent reports. Use them to tell a new failure from an old or flaky one.
- Check metrics for timeouts, out-of-memory kills, full disks and stalls.
- `log search` covers the repository's recent runs: use it to tell whether an
  error is new or recurring.
- `artifact list` and `artifact download` fetch test reports and build outputs
  a run uploaded.
- `avr job ssh <job-id>` reaches a job only while it is still running.

Never fix a flaky test by hiding it: no added retries, longer timeouts,
skips, quarantine or `continue-on-error`. Find the cause, or report the
evidence and stop.

Before changing code, decide whether the failure is in the change, a flaky
test, the cache, or the infrastructure. Report the run, the commit and the
failing step. Rerun only when the task allows it and the evidence points to a
flake or an infrastructure fault, and say so before you do:

```sh
avr run rerun <run> --failed --yes
```
