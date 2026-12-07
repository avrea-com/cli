# Test a change in CI

Avrea runners have warm caches and usually more hardware than the local
machine. Keep quick checks local (format, lint, one focused test) and let CI
run dependency installs, full builds and broad suites.

Run the formatter, linter and type checks before each push rather than
pushing to find their errors. If CI fails twice on the same problem, stop and
report instead of pushing again.

Push only when the task allows it. Then find the run for the exact commit, not
the latest run on the branch:

```sh
avr run list --repo owner/name --branch <branch> --since 1h --limit 100 --json run_id,head_sha,workflow_name,status,conclusion --jq '.[] | select(.head_sha == "<full-sha>")'
avr run watch <run> --exit-status
```

The filter sees only the returned page. No match means the run has not been
recorded yet or is beyond the page: wait and retry, or continue with
`--cursor`. Never treat a missing run as a passing one.

For a workflow with a `workflow_dispatch` trigger, on a branch or tag that is
already pushed:

```sh
avr workflow run <workflow> --repo owner/name --ref <branch> --watch --exit-status
```

It watches the run the dispatch started and exits 1 if that run does not
appear within 90 seconds.

For an Avrea CI workflow, a change that is not pushed can run as it is:

```sh
avr workflow run ci.yml --local-changes --exit-status
```

It pushes a snapshot of HEAD plus staged and unstaged changes to tracked files
to the repository's Avrea mirrors without changing the checkout. Add
`--include-untracked` for new files, which refuses likely secrets; use
`--local-head` for the committed HEAD only. It needs Git mirroring and the
feature enabled for the organization; otherwise push a branch instead.
