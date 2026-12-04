package commands

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/url"
	"path"
	"strconv"
	"strings"
	"time"

	"github.com/avrea-com/cli/client"
	"github.com/avrea-com/cli/config"
	"github.com/avrea-com/cli/output"
	"github.com/spf13/cobra"
)

var workflowIDPattern = lazyRegexp(`^wfl-[0-9a-f]{32}$`)

type inverseBool struct{ target *bool }

func (v inverseBool) String() string { return strconv.FormatBool(!*v.target) }
func (v inverseBool) Type() string   { return "bool" }
func (v inverseBool) Set(s string) error {
	value, err := strconv.ParseBool(s)
	if err == nil {
		*v.target = !value
	}
	return err
}

func newWorkflowRun(d Dependencies) *cobra.Command {
	var org, repo, ref, invocationKey string
	var fields []string
	var jsonInputs, watch, exitStatus, ndjson bool
	var interval int
	var local localRunFlags
	c := &cobra.Command{Use: "run WORKFLOW", Short: "Trigger a workflow_dispatch event.", Args: cobra.ExactArgs(1)}
	f := c.Flags()
	f.StringVarP(&org, "org", "o", "", "Organization ID or slug.")
	f.StringVarP(&repo, "repo", "R", "", "Repository name or ID; otherwise detect from Git.")
	f.StringVarP(&ref, "ref", "r", "", "Branch or tag; defaults to the repository default branch.")
	f.StringArrayVarP(&fields, "raw-field", "f", nil, "Workflow input key=value (repeatable).")
	f.BoolVar(&jsonInputs, "json", false, "Read a JSON object of inputs from stdin.")
	f.BoolVarP(&watch, "watch", "w", true, "Find the new run and watch it until completion.")
	f.VarP(inverseBool{&watch}, "no-watch", "W", "Return immediately after dispatch.")
	f.Lookup("no-watch").NoOptDefVal = "true"
	f.BoolVar(&exitStatus, "exit-status", false, "With --watch, exit unsuccessfully if the run fails.")
	f.IntVar(&interval, "interval", 3, "Watch refresh interval in seconds; every second instead before the run has jobs and while a job is queued.")
	invocationKeyFlag(c, &invocationKey, "For Avrea CI, reuse this key to retry or resume the same dispatch; not with --local-head or --local-changes.")
	f.BoolVar(&ndjson, "ndjson", false, "Write JSON events to stdout: the snapshot, the dispatch, then the watched run.")
	local.flags(c)
	c.RunE = run(func(cmd *cobra.Command, args []string) error {
		if err := local.validate(cmd); err != nil {
			return err
		}
		cfg, _, api, err := d.load()
		if err != nil {
			return err
		}
		if err = authenticated(cfg); err != nil {
			return err
		}
		if jsonInputs && len(fields) > 0 {
			return &ExitError{1, "Error: Use either -f/--raw-field or --json, not both."}
		}
		if interval < 1 || int64(interval) > int64((1<<63-1)/time.Second) {
			return &ExitError{1, "Error: --interval must be at least 1 second."}
		}
		// spelled holds --json inputs as JSON spells them, for Avrea CI.
		inputs, spelled := map[string]string{}, map[string]string(nil)
		if jsonInputs {
			if d.IsInputTerminal() {
				return &ExitError{1, "Error: --json reads inputs from stdin. Pipe a JSON object in, e.g. echo '{\"env\":\"prod\"}' | avr workflow run ... --json"}
			}
			inputs, spelled, err = parseWorkflowInputs(cmd.Context(), d.In)
			if err != nil {
				return err
			}
		} else {
			for _, pair := range fields {
				key, value, ok := strings.Cut(pair, "=")
				if !ok {
					return &ExitError{1, "Error: Invalid -f value " + pythonQuote(output.CellText(pair)) + ", expected key=value"}
				}
				key = strings.TrimSpace(key)
				if key == "" {
					return &ExitError{1, "Error: Invalid -f value " + pythonQuote(output.CellText(pair)) + ", key is empty"}
				}
				inputs[key] = value
			}
		}
		// human receives what a person reads; with --ndjson stdout holds only
		// JSON events.
		human, stream := d, io.Writer(nil)
		if ndjson {
			human.Out, stream = d.Err, d.Out
		}
		if local.level() != "" {
			if spelled != nil {
				inputs = spelled
			}
			return runLocalWorkflow(cmd, d, human, stream, cfg, api, localWorkflowRun{
				org: org, repo: repo, identifier: args[0], inputs: inputs,
				watch: watch, exitStatus: exitStatus, interval: interval, flags: local,
			})
		}
		orgID, err := resolveOrg(cmd.Context(), d, cfg, api, org)
		if err != nil {
			return err
		}
		repoID, err := requiredWorkflowRepo(cmd.Context(), d, cfg, api, orgID, repo)
		if err != nil {
			return err
		}
		identifier := args[0]
		// workflow is what the API dispatches: a GitHub workflow file name, or
		// the Avrea workflow ID for Avrea CI. file is what the user sees.
		workflow, file, name, platform, avreaCI := identifier, identifier, "", "", false
		if strings.Contains(identifier, "/") || (!strings.HasSuffix(identifier, ".yml") && !strings.HasSuffix(identifier, ".yaml")) {
			wf, err := lookupWorkflow(cmd.Context(), cfg, api, orgID, repoID, identifier)
			if err != nil {
				return err
			}
			workflowPath := fieldText(wf, "path")
			if workflowPath == "" {
				return &ExitError{1, "Error: Workflow " + output.CellText(identifier) + " has no file path on disk and can't be dispatched. Pass a filename like 'build.yml' explicitly."}
			}
			name = fieldText(wf, "name")
			switch provider := fieldText(wf, "ci_provider"); provider {
			case "avrea_ci":
				workflow, file, avreaCI = fieldText(wf, "workflow_id"), workflowPath, true
				if !workflowIDPattern().MatchString(workflow) {
					return &ExitError{1, "Error: The API returned an Avrea CI workflow without a valid workflow ID."}
				}
			case "", "github_actions":
				workflow, file, platform = path.Base(workflowPath), path.Base(workflowPath), fieldText(wf, "platform_id")
			case "gitlab_ci":
				return &ExitError{1, "Error: Manual dispatch is not available for GitLab CI."}
			default:
				return &ExitError{1, fmt.Sprintf("Error: Unsupported CI provider: %s", output.CellText(provider))}
			}
		}
		if invocationKey != "" && !avreaCI {
			return &ExitError{1, "Error: --idempotency-key is supported only for Avrea CI workflows."}
		}
		shownRef := ref
		if !f.Changed("ref") {
			record, err := api.Repository(cmd.Context(), orgID, repoID)
			if err != nil {
				return apiError(cfg, err, "get repository")
			}
			if record["default_branch"] == nil {
				return &ExitError{1, "Error: Could not determine the repository's default branch (not synced yet). Pass --ref <branch> explicitly."}
			}
			ref = fieldText(record, "default_branch")
			shownRef = ref
			_, _ = fmt.Fprintln(d.Err, d.errorPaint("(using default branch: "+output.CellText(ref)+")", "2"))
			if avreaCI {
				// Avrea CI refuses a short name that a tag shares.
				ref = "refs/heads/" + ref
			}
		}
		dispatched := d.Now()
		var response map[string]any
		resume, follow := "", ""
		if avreaCI {
			if invocationKey == "" {
				if invocationKey, err = newInvocationKey(); err != nil {
					return err
				}
			}
			if spelled != nil {
				inputs = spelled
			}
			var flags []string
			if exitStatus {
				flags = append(flags, "--exit-status")
			}
			if f.Changed("interval") {
				flags = append(flags, "--interval", strconv.Itoa(interval))
			}
			follow = avreaCIDispatchCommand(cfg, orgID, repoID, workflow, ref, invocationKey, inputs, flags...)
			resume = follow
			if !watch {
				resume += " --no-watch"
			}
			// Printed first: an interrupted dispatch may already be accepted,
			// and only this command repeats it without starting another run.
			_, _ = fmt.Fprintln(d.Err, d.errorPaint("Retry or resume this dispatch with:\n  "+resume, "2"))
			response, err = submitAvreaCIDispatch(cmd.Context(), d, api, orgID, repoID, workflow, ref, invocationKey, resume, inputs)
			var exit *ExitError
			if errors.As(err, &exit) || cmd.Context().Err() != nil {
				return err
			}
		} else {
			response, err = api.DispatchWorkflow(cmd.Context(), orgID, repoID, workflow, ref, inputs)
		}
		if err != nil {
			failure := apiError(cfg, err, "dispatch workflow")
			var he *client.HTTPError
			if errors.As(err, &he) && !strings.Contains(identifier, "/") && (strings.HasSuffix(identifier, ".yml") || strings.HasSuffix(identifier, ".yaml")) && (he.Status == 404 || he.Status == 422) {
				return withHint(failure, "For Avrea CI, pass the full .avrea/workflows/ path or a wfl- workflow ID.")
			}
			return failure
		}
		label := d.paint(output.CellText(file), "35;1")
		if name != "" && name != file {
			label = d.paint(output.CellText(name), "35;1") + " (" + d.paint(output.CellText(file), "35") + ")"
		}
		if _, err := fmt.Fprintf(human.Out, "%s Triggered %s at %s.\n", d.paint("✓", "32"), label, d.paint(output.CellText(shownRef), "1")); err != nil {
			return err
		}
		if err := emitDispatched(d, stream, response); err != nil {
			return err
		}
		links := linksEnabled(cmd, d)
		runID := fieldText(response, "platform_run_id")
		if runID != "" {
			label := d.paint(output.CellText(runID), "96;1")
			if links {
				fullName := ""
				if strings.Contains(repo, "/") {
					fullName = repo
				} else if record, err := api.Repository(cmd.Context(), orgID, repoID); err == nil {
					fullName = fieldText(record, "full_name")
				}
				if fullName != "" {
					label = linkCell(label, "https://github.com/"+fullName+"/actions/runs/"+runID)
				}
			}
			if _, err := fmt.Fprintln(human.Out, "  GitHub run id: "+label); err != nil {
				return err
			}
		}
		hintRepo := repo
		if hintRepo == "" {
			hintRepo = repoID
		}
		if avreaCI {
			next := avreaCIFollowUp{follow: "Follow the run with:\n  " + follow, resume: "Resume with:\n  " + resume, rejected: 1}
			return followAvreaCIDispatch(cmd, human, cfg, api, orgID, client.Repository{Org: orgID, ID: repoID}, response, watch, exitStatus, interval, next, stream)
		}
		if !watch {
			_, err = fmt.Fprintln(d.Err, d.errorPaint("  → avr run list --repo "+output.CellText(hintRepo)+"    # avrea sync lands shortly", "2"))
			return err
		}
		_, _ = fmt.Fprintln(d.Err, d.errorPaint("Waiting for run to appear in Avrea...", "2"))
		target := dispatchTarget{at: dispatched, workflow: platform, file: file, ref: ref, runID: runID}
		row, err := pollDispatchedRun(cmd.Context(), d, cfg, api, orgID, repoID, target)
		if err != nil {
			return err
		}
		if row == nil {
			// --org keeps the suggestions on the organization this dispatch used.
			orgArg := " --org " + output.CellText(orgSlug(cmd.Context(), cfg, api, orgID))
			resume := "avr run watch <run-id>" + orgArg
			if runID != "" {
				resume = "avr run watch " + runID + orgArg
			}
			message := "Avrea has not recorded the run 90 seconds after the dispatch. Once `avr run list --repo " + output.CellText(hintRepo) + orgArg + "` shows it, follow it with `" + resume + "`."
			if exitStatus {
				// The exit code reports the dispatched run, which was never seen.
				return &ExitError{1, "Error: " + message}
			}
			_, err = fmt.Fprintln(d.Err, d.errorPaint("  "+message, "2"))
			return err
		}
		if runID == "" {
			_, _ = fmt.Fprintln(d.Err, d.errorPaint("  GitHub returned no run ID; following the newest workflow_dispatch run of this workflow on "+output.CellText(ref)+", which a concurrent dispatch could also have started.", "2"))
		}
		return watchDispatchedWorkflow(cmd, human, cfg, api, orgID, fieldText(row, "run_id"), orgSlug(cmd.Context(), cfg, api, orgID), interval, exitStatus, stream)
	})
	return c
}

// avreaCIFollowUp says how to continue with a dispatch the command stops
// following: follow after --no-watch, resume when the run does not start in
// time. Each is a sentence that ends with a command. rejected is the exit code
// when the receipt rejects the dispatch.
type avreaCIFollowUp struct {
	follow, resume string
	rejected       int
}

// followAvreaCIDispatch follows the receipt of an accepted Avrea CI dispatch
// in repo to its run, then watches the run unless watch is false. d writes
// what a person reads; stream, when not nil, receives the run's JSON events.
func followAvreaCIDispatch(cmd *cobra.Command, d Dependencies, cfg config.Config, api *client.Client, orgID string, repo client.Repository, response map[string]any, watch, exitStatus bool, interval int, next avreaCIFollowUp, stream io.Writer) error {
	run := fieldText(response, "run_id")
	if !watch {
		if run != "" {
			return printDispatchedRun(d, cfg, orgSlug(cmd.Context(), cfg, api, orgID), run)
		}
		_, err := fmt.Fprintln(d.Err, d.errorPaint("  The run has not started yet. "+next.follow, "2"))
		return err
	}
	_, _ = fmt.Fprintln(d.Err, d.errorPaint("Waiting for run to appear in Avrea...", "2"))
	// Look up the slug for the run's console link while the receipt is read.
	// The lookup ends before this returns: the command's context is cleared
	// once the command has run.
	lookup, cancel := context.WithCancel(cmd.Context())
	slug, looked := make(chan string, 1), make(chan struct{})
	go func() {
		defer close(looked)
		slug <- orgSlug(lookup, cfg, api, orgID)
	}()
	defer func() {
		cancel()
		<-looked
	}()
	if run == "" {
		var read bool
		var err error
		if run, read, err = awaitAvreaCIRun(cmd.Context(), d, cfg, api, repo, fieldText(response, "admission_id"), next.rejected); err != nil {
			return err
		}
		if !read {
			return &ExitError{1, "Error: Could not read the dispatch receipt for 90 seconds, so the run is unknown. " + next.resume}
		}
	}
	if run == "" {
		message := "Avrea CI has not started the run 90 seconds after the dispatch. " + next.resume
		if exitStatus {
			// The exit code reports the dispatched run, which was never seen.
			return &ExitError{1, "Error: " + message}
		}
		_, err := fmt.Fprintln(d.Err, d.errorPaint("  "+message, "2"))
		return err
	}
	return watchDispatchedWorkflow(cmd, d, cfg, api, orgID, run, <-slug, interval, exitStatus, stream)
}

// emitDispatched writes the dispatch response as a JSON event to stream.
func emitDispatched(d Dependencies, stream io.Writer, response map[string]any) error {
	event := maps.Clone(response)
	if event == nil {
		event = map[string]any{}
	}
	event["event"] = "dispatched"
	return emitWorkflowEvent(d, stream, event)
}

func emitWorkflowEvent(d Dependencies, stream io.Writer, event map[string]any) error {
	if stream == nil {
		return nil
	}
	event["timestamp"] = d.Now().UTC().Format(time.RFC3339Nano)
	encoder := json.NewEncoder(stream)
	encoder.SetEscapeHTML(false)
	return encoder.Encode(event)
}

func printDispatchedRun(d Dependencies, cfg config.Config, slug, runID string) error {
	_, err := fmt.Fprintln(d.Out, "  Run: "+d.paint(output.CellText(runID), "96;1")+"\n  "+consoleURL(cfg.Host)+"/org/"+output.CellText(slug)+"/runs/"+output.CellText(runID))
	return err
}

// watchDispatchedWorkflow watches a dispatched run of the organization with
// slug. d writes what a person reads; stream, when not nil, receives the
// run's JSON events instead of the live display.
func watchDispatchedWorkflow(cmd *cobra.Command, d Dependencies, cfg config.Config, api *client.Client, orgID, runID, slug string, interval int, exitStatus bool, stream io.Writer) error {
	if runID != "" {
		if err := printDispatchedRun(d, cfg, slug, runID); err != nil {
			return err
		}
	}
	if stream != nil {
		d.Out = stream
		return watchRun(cmd.Context(), d, cfg, api, orgID, runID, time.Duration(interval)*time.Second, exitStatus, true, "")
	}
	if !linksEnabled(cmd, d) {
		slug = ""
	}
	return watchRun(cmd.Context(), d, cfg, api, orgID, runID, time.Duration(interval)*time.Second, exitStatus, false, slug)
}

// dispatchTarget identifies the run a GitHub dispatch started. GitHub returns
// the run ID for most dispatches; without it, the closest match is a
// workflow_dispatch run of the same workflow on the dispatched ref, created
// after the dispatch. A workflow is its GitHub ID when known, otherwise its
// file name. A run records its branch or tag by short name, whichever form
// --ref used.
type dispatchTarget struct {
	at                         time.Time
	workflow, file, ref, runID string
}

func dispatchMatches(row map[string]any, target dispatchTarget) bool {
	// Both providers share the repository's run list. A row without
	// ci_provider is GitHub Actions, as everywhere else in the CLI.
	if runCIProvider(row) != "github_actions" {
		return false
	}
	if target.runID != "" {
		return fieldText(row, "platform_run_id") == target.runID
	}
	if fieldText(row, "event") != "workflow_dispatch" {
		return false
	}
	created, err := time.Parse(time.RFC3339Nano, fieldText(row, "created_at"))
	if err != nil || created.Before(target.at.Add(-5*time.Second)) {
		return false
	}
	ref := strings.TrimPrefix(strings.TrimPrefix(target.ref, "refs/heads/"), "refs/tags/")
	if fieldText(row, "head_branch") != ref {
		return false
	}
	if target.workflow != "" {
		return fieldText(row, "platform_workflow_id") == target.workflow
	}
	return path.Base(fieldText(row, "workflow_path")) == path.Base(target.file)
}

func pollDispatchedRun(ctx context.Context, d Dependencies, cfg config.Config, api *client.Client, org, repo string, target dispatchTarget) (map[string]any, error) {
	page := url.Values{"repository_ids": {repo}, "limit": {"100"}, "order": {"created_at.desc"}}
	queries := []url.Values{page}
	if target.runID != "" {
		// The exact lookup finds the run however busy the repository is, but
		// covers only GitHub.com runs; a run from a registered GitHub host is
		// still found on the repository's newest page.
		byID := url.Values{"repository_ids": {repo}, "platform_run_id": {target.runID}, "limit": {"10"}, "order": {"created_at.desc"}}
		queries = []url.Values{byID, page}
	}
	return pollRuns(ctx, d, cfg, api, org, queries, 90*time.Second, "poll for dispatched run", true, func(row map[string]any) bool {
		return dispatchMatches(row, target)
	})
}
