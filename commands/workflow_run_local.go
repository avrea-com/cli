package commands

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/avrea-com/cli/client"
	"github.com/avrea-com/cli/config"
	"github.com/avrea-com/cli/output"
	"github.com/spf13/cobra"
)

// avreaWorkflowPath is a workflow file path a dirty dispatch accepts.
var avreaWorkflowPath = lazyRegexp(`^\.avrea/workflows/[^/\\\x00-\x1f\x7f]+\.ya?ml$`)

var dirtyRefPattern = lazyRegexp(`^refs/avrea/dirty/[0-9a-f]+-([0-9a-f]{40}|[0-9a-f]{64})$`)

var simulatedEvents = []string{"push", "pull_request", "workflow_dispatch"}

// localRunFlags select a run against local state.
type localRunFlags struct {
	head, changes, untracked, allowSecrets, allowLarge bool
	event                                              string
}

func (l *localRunFlags) flags(c *cobra.Command) {
	f := c.Flags()
	f.BoolVar(&l.head, "local-head", false, "Run at the local HEAD commit, pushed or not.")
	f.BoolVar(&l.changes, "local-changes", false, "Run at HEAD plus staged and unstaged changes to tracked files.")
	f.BoolVar(&l.untracked, "include-untracked", false, "With --local-changes, also include untracked files that are not ignored.")
	f.BoolVar(&l.allowSecrets, "allow-untracked-secrets", false, "Include untracked files whose names suggest secrets.")
	f.BoolVar(&l.allowLarge, "allow-large-untracked", false, "Include untracked files larger than 50 MiB in total.")
	f.StringVar(&l.event, "event", "", "Event a local-state run simulates: push, pull_request or workflow_dispatch.")
}

func (l localRunFlags) level() snapshotLevel {
	switch {
	case l.head:
		return snapshotHead
	case l.changes && l.untracked:
		return snapshotUntracked
	case l.changes:
		return snapshotChanges
	}
	return ""
}

// validate checks the flags before any configuration or network access.
func (l localRunFlags) validate(c *cobra.Command) error {
	changed := c.Flags().Changed
	switch {
	case l.head && l.changes:
		return usageError(c, "--local-head and --local-changes cannot be used together.")
	case l.untracked && !l.changes:
		return usageError(c, "--include-untracked requires --local-changes.")
	case l.allowSecrets && !l.untracked:
		return usageError(c, "--allow-untracked-secrets requires --include-untracked.")
	case l.allowLarge && !l.untracked:
		return usageError(c, "--allow-large-untracked requires --include-untracked.")
	case l.level() != "" && changed("ref"):
		return usageError(c, "--ref cannot be combined with --local-head or --local-changes.")
	case changed("event") && l.level() == "":
		return usageError(c, "--event requires --local-head or --local-changes.")
	case changed("event") && !slices.Contains(simulatedEvents, l.event):
		return usageError(c, "Invalid value for '--event': "+pythonQuote(output.CellText(l.event))+" is not one of 'push', 'pull_request', 'workflow_dispatch'.")
	}
	return nil
}

type localWorkflowRun struct {
	org, repo, identifier, invocationKey string
	inputs                               map[string]string
	watch, exitStatus                    bool
	interval                             int
	flags                                localRunFlags
}

// runLocalWorkflow runs an Avrea CI workflow at a snapshot of local state:
// it captures the snapshot, pushes it to every mirror, dispatches the run and
// then follows it as any Avrea CI dispatch. human writes what a person reads;
// stream, when not nil, receives JSON events.
func runLocalWorkflow(cmd *cobra.Command, d, human Dependencies, stream io.Writer, cfg config.Config, api *client.Client, r localWorkflowRun) error {
	ctx := cmd.Context()
	if err := requirePerson(cfg, "Running a workflow at local state", "push a snapshot"); err != nil {
		return err
	}
	snapshot, err := captureSnapshot(ctx, ".", snapshotOptions{level: r.flags.level(), allowSecrets: r.flags.allowSecrets, allowLarge: r.flags.allowLarge})
	if err != nil {
		return err
	}
	defer func() { _ = snapshot.Close() }()
	if err = reportSnapshot(d, human, stream, snapshot); err != nil {
		return err
	}
	orgID, err := resolveOrg(ctx, d, cfg, api, r.org)
	if err != nil {
		return err
	}
	repoID, err := localRepository(ctx, d, cfg, api, orgID, r.repo)
	if err != nil {
		return err
	}
	workflow, file, name, err := localWorkflow(ctx, cfg, api, orgID, repoID, snapshot, r.identifier)
	if err != nil {
		return err
	}
	ref, targets, err := dirtyPushTargets(ctx, cfg, api, orgID, repoID, snapshot.commit)
	if err != nil {
		return err
	}
	noun := "mirrors"
	if len(targets) == 1 {
		noun = "mirror"
	}
	_, _ = fmt.Fprintln(d.Err, d.errorPaint(fmt.Sprintf("Pushing the snapshot to %d %s...", len(targets), noun), "2"))
	if err = pushSnapshot(ctx, d, snapshot, ref, targets); err != nil {
		return err
	}
	key := r.invocationKey
	if key == "" {
		if key, err = newInvocationKey(); err != nil {
			return err
		}
	}
	request := map[string]any{"workflow": workflow, "ref": ref, "commit_sha": snapshot.commit, "invocation_key": key}
	if snapshot.branch != "" {
		request["source_branch"] = snapshot.branch
	}
	if r.flags.event != "" {
		request["event"] = r.flags.event
	}
	if len(r.inputs) > 0 {
		request["inputs"] = r.inputs
	}
	response, err := submitDirtyDispatch(ctx, d, cfg, api, orgID, repoID, request)
	if err != nil {
		return err
	}
	label := d.paint(output.CellText(file), "35;1")
	if name != "" && name != file {
		label = d.paint(output.CellText(name), "35;1") + " (" + d.paint(output.CellText(file), "35") + ")"
	}
	if _, err = fmt.Fprintf(human.Out, "%s Triggered %s at snapshot %s.\n", d.paint("✓", "32"), label, d.paint(shortSHA(snapshot.commit), "1")); err != nil {
		return err
	}
	if err = emitDispatched(d, stream, response); err != nil {
		return err
	}
	receipt := "Read the dispatch receipt with:\n  " + admissionCommand(cfg, orgID, repoID, fieldText(response, "admission_id"))
	next := avreaCIFollowUp{follow: receipt, resume: receipt, rejected: exitRunRefused}
	return followAvreaCIDispatch(cmd, human, cfg, api, orgID, repoID, response, r.watch, r.exitStatus, r.interval, next, stream)
}

func shortSHA(sha string) string { return sha[:min(len(sha), 12)] }

func admissionCommand(cfg config.Config, org, repo, admission string) string {
	args := []string{"env", "AVR_HOST=" + cfg.Host, "avr", "api", "/orgs/" + url.PathEscape(org) + "/repos/" + url.PathEscape(repo) + "/workflow-admissions/" + url.PathEscape(admission)}
	for i := range args {
		args[i] = shellQuoteControls(args[i])
	}
	return strings.Join(args, " ")
}

// reportSnapshot tells the user what the snapshot holds before anything is
// pushed.
func reportSnapshot(d, human Dependencies, stream io.Writer, s *localSnapshot) error {
	where := "detached HEAD"
	if s.branch != "" {
		where = "branch " + output.CellText(s.branch)
	}
	what := map[snapshotLevel]string{snapshotHead: "HEAD", snapshotChanges: "HEAD with local changes", snapshotUntracked: "HEAD with local changes and untracked files"}[s.level]
	_, _ = fmt.Fprintln(d.Err, d.errorPaint(fmt.Sprintf("Snapshot %s of %s on %s (parent %s).", shortSHA(s.commit), what, where, shortSHA(s.head)), "2"))
	if len(s.included) > 0 {
		_, _ = fmt.Fprintf(d.Err, "Including %s:\n%s\n", countNoun(len(s.included), "untracked file"), pathList(s.included, 20))
	}
	if len(s.skipped) > 0 {
		if s.level == snapshotUntracked {
			_, _ = fmt.Fprintf(d.Err, "%s not included:\n%s\n", countNoun(len(s.skipped), "nested Git repository"), pathList(s.skipped, 10))
		} else {
			_, _ = fmt.Fprintf(d.Err, "%s not included (use --include-untracked):\n%s\n", countNoun(len(s.skipped), "untracked file"), pathList(s.skipped, 10))
		}
	}
	var branch any
	if s.branch != "" {
		branch = s.branch
	}
	return emitWorkflowEvent(d, stream, map[string]any{
		"event": "snapshot", "level": string(s.level), "commit_sha": s.commit, "parent_sha": s.head, "source_branch": branch,
		"included_untracked": nonNil(s.included), "skipped_untracked": nonNil(s.skipped),
	})
}

func nonNil(values []string) []string {
	if values == nil {
		return []string{}
	}
	return values
}

func countNoun(n int, noun string) string {
	if n == 1 {
		return "1 " + noun
	}
	if strings.HasSuffix(noun, "y") {
		return fmt.Sprintf("%d %sies", n, strings.TrimSuffix(noun, "y"))
	}
	return fmt.Sprintf("%d %ss", n, noun)
}

// localRepository resolves the repository to run in, and requires the
// checkout to be a clone of it: the snapshot is pushed there.
func localRepository(ctx context.Context, d Dependencies, cfg config.Config, api *client.Client, org, repo string) (string, error) {
	id, err := requiredWorkflowRepo(ctx, d, cfg, api, org, repo)
	if err != nil {
		return "", err
	}
	named := repo
	if named == "" {
		named = cfg.Repo
	}
	if named == "" {
		// The repository came from this checkout's remote.
		return id, nil
	}
	remote, err := d.GitRemote(ctx)
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	checkout, platform := "", ""
	if err == nil {
		checkout, platform = parseGitRemote(remote)
	}
	if checkout == "" {
		return "", &ExitError{1, "Error: This checkout has no origin remote naming a repository, so it cannot be matched to " + output.CellText(named) + ". Run from a checkout of that repository."}
	}
	own, err := resolveRepository(ctx, d, cfg, api, org, checkout, platform)
	if err != nil {
		return "", err
	}
	if own != id {
		return "", &ExitError{1, "Error: This checkout is " + output.CellText(checkout) + ", not " + output.CellText(named) + ". Run from a checkout of the repository to run in."}
	}
	return id, nil
}

// localWorkflow selects the Avrea CI workflow a dirty dispatch runs. A
// workflow file is read from the snapshot, so a bare file name means
// .avrea/workflows/<name>, and it may not exist on the default branch yet.
// It returns the workflow as the API takes it, the file and display name.
func localWorkflow(ctx context.Context, cfg config.Config, api *client.Client, org, repo string, s *localSnapshot, identifier string) (workflow, file, name string, err error) {
	switch {
	case workflowIDPattern().MatchString(identifier):
		return identifier, identifier, "", nil
	case !strings.Contains(identifier, "/") && (strings.HasSuffix(identifier, ".yml") || strings.HasSuffix(identifier, ".yaml")):
		identifier = ".avrea/workflows/" + identifier
		fallthrough
	case strings.HasPrefix(identifier, ".avrea/"):
		if !avreaWorkflowPath().MatchString(identifier) {
			return "", "", "", &ExitError{1, "Error: " + pythonQuote(output.CellText(identifier)) + " is not an Avrea CI workflow file. Name a file in .avrea/workflows/."}
		}
		if _, err := runSnapshotGit(ctx, s.toplevel, s.env, nil, "cat-file", "-e", s.commit+":"+identifier); err != nil {
			if ctx.Err() != nil {
				return "", "", "", ctx.Err()
			}
			return "", "", "", &ExitError{1, "Error: " + output.CellText(identifier) + " is not in the snapshot."}
		}
		return identifier, identifier, "", nil
	}
	wf, err := lookupWorkflow(ctx, cfg, api, org, repo, identifier)
	if err != nil {
		return "", "", "", err
	}
	if fieldText(wf, "ci_provider") != "avrea_ci" {
		return "", "", "", &ExitError{1, "Error: Only Avrea CI workflows can run at local state; " + output.CellText(identifier) + " is not one."}
	}
	workflow = fieldText(wf, "workflow_id")
	if !workflowIDPattern().MatchString(workflow) {
		return "", "", "", &ExitError{1, "Error: The API returned an Avrea CI workflow without a valid workflow ID."}
	}
	file = fieldText(wf, "path")
	if file == "" {
		file = workflow
	}
	return workflow, file, fieldText(wf, "name"), nil
}

// localRunError explains a refusal from the push-target or dispatch request,
// with the hint for its status, if any. A refusal exits with exitRunRefused;
// other failures keep their exit codes.
func localRunError(cfg config.Config, err error, action string, hints map[int]string) error {
	var he *client.HTTPError
	if errors.As(err, &he) {
		failure := apiError(cfg, err, action)
		var exit *ExitError
		if errors.As(failure, &exit) {
			return failure
		}
		message := failure.Error()
		if hint := hints[he.Status]; hint != "" {
			message += "\n  Hint: " + hint
		}
		switch he.Status {
		case 403, 404, 409, 422:
			return &ExitError{exitRunRefused, "Error: " + message}
		}
		return failure
	}
	var te *client.TransportError
	if errors.As(err, &te) {
		return &ExitError{1, "Error: Could not reach Avrea to " + action + "."}
	}
	return err
}

type pushTarget struct{ url, token string }

// dirtyPushTargets asks where to push the snapshot. Every URL must be a
// secure mirror URL, and the ref must name the snapshot commit.
func dirtyPushTargets(ctx context.Context, cfg config.Config, api *client.Client, org, repo, commit string) (string, []pushTarget, error) {
	record, err := api.DirtyPushTargets(ctx, org, repo, commit)
	if err != nil {
		return "", nil, localRunError(cfg, err, "get push targets for the snapshot", map[int]string{
			404: "running workflows at local state must be available to the organization.",
			409: "check `avr repo mirror status`: mirroring must be enabled, and while a mirror is syncing, retry shortly.",
		})
	}
	invalid := &ExitError{1, "Error: The API returned invalid push targets for the snapshot."}
	ref := fieldText(record, "ref")
	if match := dirtyRefPattern().FindStringSubmatch(ref); match == nil || match[1] != commit {
		return "", nil, invalid
	}
	rows, ok := record["targets"].([]any)
	if !ok || len(rows) == 0 {
		return "", nil, invalid
	}
	var targets []pushTarget
	for _, row := range rows {
		fields, ok := row.(map[string]any)
		if !ok {
			return "", nil, invalid
		}
		raw, token := fieldText(fields, "url"), fieldText(fields, "token")
		u, err := url.Parse(raw)
		if err != nil || !repoPart().MatchString(token) {
			return "", nil, invalid
		}
		// Reuse the credential adapter's authority and secure-transport checks.
		if _, err = gitURL(raw, strings.TrimSuffix(strings.TrimPrefix(u.Path, "/"), ".git")); err != nil {
			return "", nil, &ExitError{1, "Error: The API returned an invalid or insecure mirror endpoint."}
		}
		if !slices.ContainsFunc(targets, func(t pushTarget) bool { return t.url == raw }) {
			targets = append(targets, pushTarget{raw, token})
		}
	}
	return ref, targets, nil
}

// pushSnapshot pushes the snapshot commit to ref on every target at once.
// The token reaches git only in the environment. Every push must succeed.
func pushSnapshot(ctx context.Context, d Dependencies, s *localSnapshot, ref string, targets []pushTarget) error {
	// The push credentials expire after ten minutes.
	pushCtx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()
	failures := make([]string, len(targets))
	var group sync.WaitGroup
	for i, target := range targets {
		group.Go(func() {
			args := append([]string{"git", "-C", s.toplevel}, mirrorAuthorizationConfig(target.url)...)
			args = append(args, "-c", "push.pushOption=", "push", "--no-verify", "--no-follow-tags", "--no-signed", "--recurse-submodules=no", "--no-progress", target.url, s.commit+":"+ref)
			env := append(slices.Clone(s.env), gitAuthorizationVariable+"=Authorization: Bearer "+target.token)
			result, err := d.RunTool(pushCtx, ToolCommand{Args: args, Env: env})
			host := target.url
			if u, err := url.Parse(target.url); err == nil {
				host = u.Host
			}
			switch {
			case err != nil && errors.Is(err, context.DeadlineExceeded):
				failures[i] = "  " + output.CellText(host) + ": the push timed out."
			case err != nil:
				failures[i] = "  " + output.CellText(host) + ": " + output.CellText(strings.ReplaceAll(err.Error(), target.token, "***"))
			case result.Code != 0:
				failures[i] = "  " + output.CellText(host) + ":\n" + pushRefusal(result, target.token)
			}
		})
	}
	group.Wait()
	if err := ctx.Err(); err != nil {
		return err
	}
	var failed []string
	for _, failure := range failures {
		if failure != "" {
			failed = append(failed, failure)
		}
	}
	if len(failed) > 0 {
		return &ExitError{exitPushFailed, "Error: Could not push the snapshot to every mirror, so no run was started.\n" + strings.Join(failed, "\n")}
	}
	return nil
}

// pushRefusal keeps what git and the remote said about a failed push.
func pushRefusal(result ToolResult, token string) string {
	var lines []string
	for line := range strings.SplitSeq(result.Stdout+"\n"+result.Stderr, "\n") {
		line = strings.TrimSpace(strings.ReplaceAll(line, token, "***"))
		if line != "" {
			lines = append(lines, "    "+output.CellText(line))
		}
	}
	if len(lines) == 0 {
		return fmt.Sprintf("    git push exited with status %d.", result.Code)
	}
	return strings.Join(lines[max(0, len(lines)-20):], "\n")
}

// submitDirtyDispatch dispatches the run with a bounded retry. The API answers
// 409 until it sees the snapshot on every mirror, and a retry with the same
// invocation key never starts a second run.
func submitDirtyDispatch(ctx context.Context, d Dependencies, cfg config.Config, api *client.Client, org, repo string, request map[string]any) (map[string]any, error) {
	const attempts = 4
	for attempt := 1; ; attempt++ {
		response, err := api.DispatchDirtyWorkflow(ctx, org, repo, request)
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if err == nil {
			if run := fieldText(response, "run_id"); !admissionIDPattern().MatchString(fieldText(response, "admission_id")) || run != "" && !runIDPattern().MatchString(run) {
				return nil, &ExitError{1, "Error: The API returned an invalid Avrea CI dispatch receipt."}
			}
			return response, nil
		}
		var he *client.HTTPError
		var te *client.TransportError
		retry := errors.As(err, &te) || errors.As(err, &he) && (he.Status == 409 || he.Status == 429 || he.Status >= 500)
		if !retry || attempt == attempts {
			return nil, localRunError(cfg, err, "dispatch the workflow", map[int]string{409: "if the snapshot is not on every mirror yet, retry shortly."})
		}
		if err = d.Wait(ctx, time.Duration(attempt)*2*time.Second); err != nil {
			return nil, err
		}
	}
}
