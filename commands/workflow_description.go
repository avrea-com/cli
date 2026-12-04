// Command prose and semantic parameter descriptions. Maintain these with the command implementation.
package commands

import "github.com/avrea-com/cli/docgen"

// workflowNaming explains WORKFLOW in a command that also takes a workflow ID
// without a repository.
const workflowNaming = "WORKFLOW can be an Avrea workflow ID (wfl-...), a GitHub numeric\n" +
	"workflow ID (the integer in the GH URL), a workflow filename\n" +
	"(build.yml), or the workflow's display name. All forms except wfl-...\n" +
	"need a repository — pass --repo or run from inside the repo's git\n" +
	"checkout.\n"

// workflowRepoParameter is --repo of a command that also takes a workflow ID
// without a repository.
func workflowRepoParameter() docgen.Parameter {
	return docgen.Parameter{Param: docgen.Param{Name: "repo_flag", Kind: "option", Opts: []string{"--repo"}, Type: "text", Nargs: 1, Help: descriptionText("Repository (org/repo or rep-xxx). Auto-detected from git remote when WORKFLOW is a filename or display name.")}, CompletionKind: "String"}
}

func workflowDescription(path string) docgen.Description {
	switch path {
	case "avr workflow list":
		return docgen.Description{
			Help: "List workflows with aggregate run stats.\n" +
				"\n" +
				"\b\n" +
				"Examples:\n" +
				"    avr workflow list\n" +
				"    avr workflow list --repo acme/web\n" +
				"    avr workflow list --since 7d\n" +
				"    avr workflow list --limit 5\n" +
				"    avr workflow list --since all\n" +
				"    avr workflow list --json name,runs,median_duration_seconds\n" +
				"\n" +
				"\b\n" +
				"JSON FIELDS\n" +
				"    ci_provider, completed_runs, failure_count, flaked_count,\n" +
				"    median_duration_seconds, name, path, platform_workflow_id, repository,\n" +
				"    runs, workflow_id\n",
			Short: "List workflows with aggregate run stats.",
			Parameters: []docgen.Parameter{
				{Param: docgen.Param{Name: "org_id", Kind: "option", Opts: []string{"--org"}, Type: "text", Nargs: 1, Help: descriptionText("Organization ID or slug. Uses default org if not specified (see: avr config set org).")}, CompletionKind: "String"},
				{Param: docgen.Param{Name: "repo_ids", Kind: "option", Opts: []string{"--repo"}, Type: "text", Multiple: true, Nargs: 1, Help: descriptionText("Filter by repository (org/repo or rep-xxx ID, repeatable).")}, CompletionKind: "String"},
				{Param: docgen.Param{Name: "since", Kind: "option", Opts: []string{"--since"}, Type: "text", Nargs: 1, Help: descriptionText("Time window: '30d', '7d', '24h', or 'all'."), ShowDefault: true, Default: "30d"}, Suffix: "  [default: 30d]", CompletionKind: "String"},
				{Param: docgen.Param{Name: "limit", Kind: "option", Opts: []string{"-L", "--limit"}, Type: "integer range", Nargs: 1, Help: descriptionText("Max workflows to show."), ShowDefault: true, Default: 20}, Suffix: "  [default: 20; 1<=x<=1000]", CompletionKind: "IntRange"},
				{Param: docgen.Param{Name: "json_fields", Kind: "option", Opts: []string{"--json"}, Type: "text", Nargs: 1, Help: descriptionText("Output JSON. Pass comma-separated field names, \"*\" for all fields, or \"?\" to list available fields.")}, CompletionKind: "String"},
				{Param: docgen.Param{Name: "jq_expr", Kind: "option", Opts: []string{"-q", "--jq"}, Type: "text", Nargs: 1, Help: descriptionText("Filter --json output through a jq expression.")}, CompletionKind: "String"},
			},
		}
	case "avr workflow run":
		return docgen.Description{
			Help: "Trigger a workflow_dispatch event.\n" +
				"\n" +
				"WORKFLOW can be an Avrea workflow ID (wfl-...), a GitHub numeric\n" +
				"workflow ID, a workflow path, or the workflow's display name. Bare\n" +
				"filenames (build.yml) select GitHub Actions; use the full\n" +
				".avrea/workflows/build.yml path for Avrea CI. With --local-head or\n" +
				"--local-changes, a bare filename is the Avrea CI workflow.\n" +
				"\n" +
				"Inputs are sent as strings. Avrea CI converts each value to the type\n" +
				"the workflow declares.\n" +
				"\n" +
				"--watch follows the run the dispatch started. When GitHub returns no\n" +
				"run ID, it follows the newest workflow_dispatch run of the workflow\n" +
				"on the dispatched ref. With --exit-status, a run that does not appear\n" +
				"within 90 seconds exits 1. An Avrea CI dispatch that is rejected, or\n" +
				"whose receipt cannot be read, exits 1 with or without --exit-status.\n" +
				"\n" +
				"An Avrea CI dispatch prints a command that repeats it with its\n" +
				"--idempotency-key. Repeating a dispatch never starts a second run:\n" +
				"use the command to retry after a lost response or to resume\n" +
				"following the run. The command is written to stderr and includes\n" +
				"the input values.\n" +
				"\n" +
				"\b\n" +
				"What runs:\n" +
				"    avr workflow run ci.yml               tip of the default branch\n" +
				"    ... --ref feat/x                      tip of that branch or tag\n" +
				"    ... --local-head                      the local HEAD commit, pushed or not\n" +
				"    ... --local-changes                   HEAD plus staged and unstaged\n" +
				"                                          changes to tracked files\n" +
				"    ... --local-changes --include-untracked\n" +
				"                                          also files neither tracked nor ignored\n" +
				"\n" +
				"--local-head and --local-changes run an Avrea CI workflow at local\n" +
				"state without pushing a branch and without changing the checkout,\n" +
				"its index or its refs. The snapshot is a new commit on top of HEAD,\n" +
				"pushed to every Avrea mirror of the repository under a temporary\n" +
				"ref; the same state gives the same commit. Run them inside a\n" +
				"checkout of the repository. The run is in that repository's\n" +
				"organization, whichever one is configured, and --org may only name\n" +
				"that one. A workflow selected by display name is still looked up in\n" +
				"the configured organization first; select it by file, path or\n" +
				"workflow ID to avoid that. They need Git 2.31 or newer, Git\n" +
				"mirroring for the repository, runs at local state enabled for the\n" +
				"organization, and a personal login or API key: scoped and service\n" +
				"tokens are refused. A bare file name (ci.yml) means\n" +
				".avrea/workflows/ci.yml in the snapshot, which may be a workflow the\n" +
				"default branch does not have yet. A snapshot that adds or changes Git\n" +
				"LFS files is refused. From a shallow clone, a mirror that does not\n" +
				"have the history the clone stops at refuses the push (exit 6): wait\n" +
				"for the mirror to sync, or run git fetch --unshallow, then try again.\n" +
				"\n" +
				"While a mirror is still syncing, the command waits up to a minute\n" +
				"for it. When a mirror answers the dispatch without the snapshot, it\n" +
				"pushes the snapshot to every mirror again and repeats the dispatch,\n" +
				"twice at most. When Avrea cannot confirm the dispatch right now, it\n" +
				"repeats the same dispatch without pushing again, first after half a\n" +
				"second and then less often, for about 30 seconds, waiting longer\n" +
				"when Avrea asks to; a repeat never starts a second run. A repository\n" +
				"without mirroring or with Avrea CI workflows turned off, and an\n" +
				"invocation key used for another dispatch, fail at once.\n" +
				"\n" +
				"Ignored files are never included. --local-changes names the\n" +
				"untracked files it leaves out. --include-untracked lists the files\n" +
				"it adds and refuses, unless --allow-untracked-secrets or\n" +
				"--allow-large-untracked is passed, names that suggest secrets (.env,\n" +
				"*.pem, *.key, *.p12, id_rsa, credentials.json, .npmrc, .netrc and\n" +
				"similar) and more than 50 MiB of untracked content.\n" +
				"\n" +
				"A run at local state simulates --event without applying its\n" +
				"filters: workflow_dispatch when the workflow declares it, otherwise\n" +
				"push, then pull_request. It receives no secrets or environments\n" +
				"scoped to a branch, publishes no commit status and only reads\n" +
				"caches. A newer run of the same workflow from the same person and\n" +
				"branch cancels the older one. Instead of a command that repeats the\n" +
				"dispatch, it prints one that reads the dispatch receipt.\n" +
				"\n" +
				"--ndjson writes JSON events to stdout and everything else to stderr:\n" +
				"snapshot (level head, changes or untracked; commit_sha, parent_sha,\n" +
				"source_branch, included_untracked, skipped_untracked,\n" +
				"nested_repositories) for a run at local state, dispatched (the\n" +
				"dispatch response), then the watched run's events as avr run watch\n" +
				"--ndjson writes them.\n" +
				"\n" +
				"\b\n" +
				"Exit codes of a run at local state:\n" +
				"    5  the snapshot could not be captured or was refused locally\n" +
				"    6  pushing the snapshot to a mirror failed; nothing was dispatched\n" +
				"    7  Avrea refused the snapshot or the run (HTTP 403, 404, 409 or\n" +
				"       422, or a rejected dispatch)\n" +
				"    1  with --exit-status, the run failed\n" +
				"\n" +
				"\b\n" +
				"Examples:\n" +
				"    avr workflow run build.yml\n" +
				"    avr workflow run \"Build and Deploy\" --ref feat/x\n" +
				"    avr workflow run wfl-abc123 -f env=prod -f region=eu\n" +
				"    echo '{\"env\":\"prod\"}' | avr workflow run build.yml --json\n" +
				"    avr workflow run build.yml --watch --exit-status\n" +
				"    avr workflow run ci.yml --local-changes --exit-status\n" +
				"    avr workflow run ci.yml --local-head --event pull_request\n",
			Short: "Trigger a workflow_dispatch event.",
			Usage: []string{"[OPTIONS]", "WORKFLOW"},
			Parameters: []docgen.Parameter{
				{Param: docgen.Param{Name: "workflow_identifier", Kind: "argument", Opts: []string{"workflow_identifier"}, Type: "text", Required: true, Nargs: 1}, CompletionKind: "String"},
				{Param: docgen.Param{Name: "org_id", Kind: "option", Opts: []string{"--org"}, Type: "text", Nargs: 1, Help: descriptionText("Organization ID or slug.")}, CompletionKind: "String"},
				{Param: docgen.Param{Name: "repo_flag", Kind: "option", Opts: []string{"--repo"}, Type: "text", Nargs: 1, Help: descriptionText("Repository (org/repo or rep-xxx). Auto-detected from git remote if omitted.")}, CompletionKind: "String"},
				{Param: docgen.Param{Name: "ref", Kind: "option", Opts: []string{"-r", "--ref"}, Type: "text", Nargs: 1, Help: descriptionText("Branch or tag to run at. Defaults to the repository's default branch.")}, CompletionKind: "String"},
				{Param: docgen.Param{Name: "raw_fields", Kind: "option", Opts: []string{"-f", "--raw-field"}, Type: "text", Multiple: true, Nargs: 1, Help: descriptionText("Workflow input: key=value (repeatable).")}, CompletionKind: "String"},
				{Param: docgen.Param{Name: "json_inputs", Kind: "option", Opts: []string{"--json"}, Type: "boolean", Nargs: 1, IsFlag: true, Help: descriptionText("Read a JSON object of inputs from stdin.")}, CompletionKind: "Bool"},
				{Param: docgen.Param{Name: "watch", Kind: "option", Opts: []string{"-w", "--watch"}, Secondary: []string{"-W", "--no-watch"}, Type: "boolean", Nargs: 1, IsFlag: true, Help: descriptionText("Poll for the new run and watch it until completion. Pass --no-watch / -W to return immediately."), ShowDefault: true, Default: true}, Suffix: "  [default: w]", CompletionKind: "Bool"},
				{Param: docgen.Param{Name: "exit_status", Kind: "option", Opts: []string{"--exit-status"}, Type: "boolean", Nargs: 1, IsFlag: true, Help: descriptionText("With --watch, exit non-zero if the run failed.")}, CompletionKind: "Bool"},
				{Param: docgen.Param{Name: "interval", Kind: "option", Opts: []string{"--interval"}, Type: "integer", Nargs: 1, Help: descriptionText("With --watch, refresh interval in seconds; every second instead before the run has jobs and while a job is queued."), ShowDefault: true, Default: 3}, Suffix: "  [default: 3]", CompletionKind: "Int"},
				{Param: docgen.Param{Name: "idempotency_key", Kind: "option", Opts: []string{"--idempotency-key"}, Type: "uuid", Nargs: 1, Help: descriptionText("For Avrea CI, reuse this key to retry or resume the same dispatch; not with --local-head or --local-changes.")}, CompletionKind: "UUID"},
				{Param: docgen.Param{Name: "ndjson_output", Kind: "option", Opts: []string{"--ndjson"}, Type: "boolean", Nargs: 1, IsFlag: true, Help: descriptionText("Write JSON events to stdout: the snapshot, the dispatch, then the watched run.")}, CompletionKind: "Bool"},
				{Param: docgen.Param{Name: "local_head", Kind: "option", Opts: []string{"--local-head"}, Type: "boolean", Nargs: 1, IsFlag: true, Help: descriptionText("Run an Avrea CI workflow at the local HEAD commit, pushed or not.")}, CompletionKind: "Bool"},
				{Param: docgen.Param{Name: "local_changes", Kind: "option", Opts: []string{"--local-changes"}, Type: "boolean", Nargs: 1, IsFlag: true, Help: descriptionText("Run an Avrea CI workflow at HEAD plus staged and unstaged changes to tracked files.")}, CompletionKind: "Bool"},
				{Param: docgen.Param{Name: "include_untracked", Kind: "option", Opts: []string{"--include-untracked"}, Type: "boolean", Nargs: 1, IsFlag: true, Help: descriptionText("With --local-changes, also include files that are neither tracked nor ignored.")}, CompletionKind: "Bool"},
				{Param: docgen.Param{Name: "allow_untracked_secrets", Kind: "option", Opts: []string{"--allow-untracked-secrets"}, Type: "boolean", Nargs: 1, IsFlag: true, Help: descriptionText("With --include-untracked, include files whose names suggest secrets.")}, CompletionKind: "Bool"},
				{Param: docgen.Param{Name: "allow_large_untracked", Kind: "option", Opts: []string{"--allow-large-untracked"}, Type: "boolean", Nargs: 1, IsFlag: true, Help: descriptionText("With --include-untracked, include more than 50 MiB of untracked content.")}, CompletionKind: "Bool"},
				{Param: docgen.Param{Name: "event", Kind: "option", Opts: []string{"--event"}, Type: "choice", Nargs: 1, Help: descriptionText("Event a run at local state simulates."), Choices: []string{"push", "pull_request", "workflow_dispatch"}}, CompletionKind: "Choice", CaseSensitive: true},
			},
		}
	case "avr workflow view":
		return docgen.Description{
			Help: "View a workflow with aggregate stats and per-job breakdown.\n" +
				"\n" +
				workflowNaming +
				"\n" +
				"\b\n" +
				"Examples:\n" +
				"    avr workflow view wfl-abc123\n" +
				"    avr workflow view 200589168\n" +
				"    avr workflow view ci.yml\n" +
				"    avr workflow view \"Build and Deploy\" --since 7d\n" +
				"    avr workflow view ci --json runs,median_duration_seconds\n" +
				"    avr workflow view wfl-abc123 --json '*' --jq '.jobs[].job.name'\n" +
				"\n" +
				"\b\n" +
				"JSON FIELDS\n" +
				"    ci_provider, completed_runs, failure_count, flaked_count, jobs,\n" +
				"    median_duration_seconds, name, p95_duration_seconds, path,\n" +
				"    platform_workflow_id, repository, runs, workflow_id\n",
			Short:          "View a workflow with aggregate stats and per-job breakdown.",
			CompletionHelp: "View a workflow with aggregate stats and...",
			Usage:          []string{"[OPTIONS]", "WORKFLOW"},
			Parameters: []docgen.Parameter{
				{Param: docgen.Param{Name: "workflow_identifier", Kind: "argument", Opts: []string{"workflow_identifier"}, Type: "text", Required: true, Nargs: 1}, CompletionKind: "String"},
				{Param: docgen.Param{Name: "org_id", Kind: "option", Opts: []string{"--org"}, Type: "text", Nargs: 1, Help: descriptionText("Organization ID or slug.")}, CompletionKind: "String"},
				workflowRepoParameter(),
				{Param: docgen.Param{Name: "since", Kind: "option", Opts: []string{"--since"}, Type: "text", Nargs: 1, Help: descriptionText("Time window: '30d', '7d', '24h', or 'all'."), ShowDefault: true, Default: "30d"}, Suffix: "  [default: 30d]", CompletionKind: "String"},
				{Param: docgen.Param{Name: "json_fields", Kind: "option", Opts: []string{"--json"}, Type: "text", Nargs: 1, Help: descriptionText("Output JSON. Pass comma-separated field names, \"*\" for all fields, or \"?\" to list available fields.")}, CompletionKind: "String"},
				{Param: docgen.Param{Name: "jq_expr", Kind: "option", Opts: []string{"-q", "--jq"}, Type: "text", Nargs: 1, Help: descriptionText("Filter --json output through a jq expression.")}, CompletionKind: "String"},
				{Param: docgen.Param{Name: "web", Kind: "option", Opts: []string{"--web"}, Type: "boolean", Nargs: 1, IsFlag: true, Help: descriptionText("Open in browser.")}, CompletionKind: "Bool"},
			},
		}
	case "avr workflow group":
		return docgen.Description{
			Help: "Set or clear the group a workflow's jobs are charged to.\n" +
				"\n" +
				"A workflow's jobs are charged to the group set for it: they count toward\n" +
				"its vCPU limit and those of its parent groups. A workflow without one\n" +
				"charges each job by the group membership of the person who triggers it,\n" +
				"or to the root group. Only GitHub Actions workflows take a group.\n" +
				"Organization administrators who can read the workflow's repository set\n" +
				"and clear it.\n",
			Short:    "Set or clear the group a workflow's jobs are charged to.",
			Usage:    []string{"[OPTIONS]", "COMMAND [ARGS]..."},
			Sections: true,
			Commands: []docgen.HelpCommand{
				{Name: "clear", Description: "Clear the group a workflow's jobs are charged to.", AutoShort: true},
				{Name: "set", Description: "Charge a workflow's new jobs to a group.", AutoShort: true},
			},
		}
	case "avr workflow group set":
		return docgen.Description{
			Help: "Charge a workflow's new jobs to a group.\n" +
				"\n" +
				workflowNaming +
				"\n" +
				groupNaming +
				"\n" +
				groupNamed +
				"\n" +
				"Jobs Avrea receives afterwards are charged to the group and count\n" +
				"toward its vCPU limit and those of its parent groups; jobs already\n" +
				"running keep their group. While the group or a parent group is\n" +
				"suspended, the workflow's new jobs do not start. A suspended or\n" +
				"deleted group is refused. Setting the group the workflow already\n" +
				"charges changes nothing, so a rerun is safe. `avr group delete`\n" +
				"refuses a group while a workflow in an installed repository charges\n" +
				"it.\n" +
				"\n" +
				"\b\n" +
				"Examples:\n" +
				"    avr workflow group set ci.yml Platform/CI --repo acme/web\n" +
				"    avr workflow group set wfl-0123456789abcdef0123456789abcdef Platform/CI\n" +
				"\n" +
				jsonFieldsHelp(workflowGroupFields),
			Short:      "Charge a workflow's new jobs to a group.",
			Parameters: groupParameters(workflowRepoParameter()),
		}
	case "avr workflow group clear":
		return docgen.Description{
			Help: "Clear the group a workflow's jobs are charged to.\n" +
				"\n" +
				workflowNaming +
				"\n" +
				"Jobs Avrea receives afterwards are charged by the group membership of\n" +
				"the person who triggers them: to their group when they belong to one,\n" +
				"otherwise to the root group. While any group in the organization has a\n" +
				"vCPU limit, a job from someone in several groups is refused instead,\n" +
				"until the workflow names a group. Jobs already running keep their group.\n" +
				"Clearing a workflow without a group changes nothing, so a rerun is\n" +
				"safe. In --json, group_id and group_path are null.\n" +
				"\n" +
				"\b\n" +
				"Examples:\n" +
				"    avr workflow group clear ci.yml --repo acme/web\n" +
				"    avr workflow group clear wfl-0123456789abcdef0123456789abcdef\n" +
				"\n" +
				jsonFieldsHelp(workflowGroupFields),
			Short:      "Clear the group a workflow's jobs are charged to.",
			Parameters: groupParameters(workflowRepoParameter()),
		}
	case "avr workflow":
		return docgen.Description{
			Help:     "List and view workflow definitions.",
			Short:    "List and view workflow definitions.",
			Usage:    []string{"[OPTIONS]", "COMMAND [ARGS]..."},
			Sections: true,
			Commands: []docgen.HelpCommand{
				{Name: "group", Description: "Set or clear the group a workflow's jobs are charged to.", AutoShort: true},
				{Name: "list", Description: "List workflows with aggregate run stats.", AutoShort: true},
				{Name: "run", Description: "Trigger a workflow_dispatch event.", AutoShort: true},
				{Name: "view", Description: "View a workflow with aggregate stats and per-job breakdown.", AutoShort: true},
			},
		}
	}
	return docgen.Description{}
}
