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
	case l.level() != "" && changed("idempotency-key"):
		// Each invocation pushes its own snapshot ref, and a key is bound to the
		// ref of its first dispatch, so a key can never resume a local run.
		return usageError(c, "--idempotency-key cannot be combined with --local-head or --local-changes: each run at local state pushes a new snapshot.")
	case changed("event") && l.level() == "":
		return usageError(c, "--event requires --local-head or --local-changes.")
	case changed("event") && !slices.Contains(simulatedEvents, l.event):
		return usageError(c, "Invalid value for '--event': "+pythonQuote(output.CellText(l.event))+" is not one of 'push', 'pull_request', 'workflow_dispatch'.")
	}
	return nil
}

type localWorkflowRun struct {
	org, repo, identifier string
	inputs                map[string]string
	watch, exitStatus     bool
	interval              int
	flags                 localRunFlags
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
	// A local run reports every local failure with the snapshot exit code.
	if err := requireGit(ctx); err != nil {
		var exit *ExitError
		if errors.As(err, &exit) {
			return &ExitError{exitSnapshotFailed, exit.Message}
		}
		return err
	}
	snapshot, err := captureSnapshot(ctx, ".", snapshotOptions{level: r.flags.level(), allowSecrets: r.flags.allowSecrets, allowLarge: r.flags.allowLarge})
	if err != nil {
		return err
	}
	defer func() { _ = snapshot.Close() }()
	if err = reportSnapshot(d, stream, snapshot); err != nil {
		return err
	}
	repo, err := newLocalRepository(ctx, d, cfg, api, r.org, r.repo)
	if err != nil {
		return err
	}
	workflow, file, name, err := localWorkflow(ctx, cfg, api, repo, snapshot, r.identifier)
	if err != nil {
		return err
	}
	key, err := newInvocationKey()
	if err != nil {
		return err
	}
	request := map[string]any{"workflow": workflow, "commit_sha": snapshot.commit, "invocation_key": key}
	if snapshot.branch != "" {
		request["source_branch"] = snapshot.branch
	}
	if r.flags.event != "" {
		request["event"] = r.flags.event
	}
	if len(r.inputs) > 0 {
		request["inputs"] = r.inputs
	}
	response, err := pushAndDispatch(ctx, d, cfg, api, repo, snapshot, request)
	// Nothing reads the snapshot after the push. A watch can last hours, and a
	// SIGTERM or SIGHUP ends it without running deferred cleanup.
	_ = snapshot.Close()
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
	receipt := "Read the dispatch receipt with:\n  " + admissionCommand(cfg, repo.ref, fieldText(response, "admission_id"))
	next := avreaCIFollowUp{follow: receipt, resume: receipt, rejected: exitRunRefused}
	return followAvreaCIDispatch(cmd, human, cfg, api, repo.ref.Org, repo.ref, response, r.watch, r.exitStatus, r.interval, next, stream)
}

func shortSHA(sha string) string { return sha[:min(len(sha), 12)] }

func admissionCommand(cfg config.Config, repo client.Repository, admission string) string {
	args := []string{"env", "AVR_HOST=" + cfg.Host, "avr", "api", repo.AdmissionPath(admission)}
	for i := range args {
		args[i] = shellQuoteControls(args[i])
	}
	return strings.Join(args, " ")
}

// reportSnapshot tells the user what the snapshot holds before anything is
// pushed.
func reportSnapshot(d Dependencies, stream io.Writer, s *localSnapshot) error {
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
		_, _ = fmt.Fprintf(d.Err, "%s not included (use --include-untracked):\n%s\n", countNoun(len(s.skipped), "untracked file"), pathList(s.skipped, 10))
	}
	if len(s.nested) > 0 {
		_, _ = fmt.Fprintf(d.Err, "%s not included:\n%s\n", countNoun(len(s.nested), "nested Git repository"), pathList(s.nested, 10))
	}
	var branch any
	if s.branch != "" {
		branch = s.branch
	}
	return emitWorkflowEvent(d, stream, map[string]any{
		"event": "snapshot", "level": string(s.level), "commit_sha": s.commit, "parent_sha": s.head, "source_branch": branch,
		"included_untracked": nonNil(s.included), "skipped_untracked": nonNil(s.skipped), "nested_repositories": nonNil(s.nested),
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

// localRepository is the repository a run at local state runs in. The routes
// such a run calls take a GitHub repository by name, so the name is resolved
// to an ID only when a request needs the ID, or when the API answers the
// named push-target request with 404: an API without the named routes does,
// and so does one that does not have the repository, which resolving then
// reports.
//
// The run is in the repository's organization, which the push targets name.
// Resolving a name to an ID needs an organization before that: the one --org
// names, or else the configured one.
type localRepository struct {
	d   Dependencies
	cfg config.Config
	api *client.Client
	// orgOption is --org, if given.
	orgOption string
	// name and platform are what resolving the repository asks for.
	name, platform string
	// ref.Org is set once the organization is known.
	ref client.Repository
}

// org is the organization to resolve the repository in.
func (r *localRepository) org(ctx context.Context) (string, error) {
	if r.ref.Org == "" {
		org, err := resolveOrg(ctx, r.d, r.cfg, r.api, r.orgOption)
		if err != nil {
			return "", err
		}
		r.ref.Org = org
	}
	return r.ref.Org, nil
}

// inOrganization records the organization the push targets name as the
// repository's, with its slug for the run's console link. --org must name
// that organization, by ID or slug, since nothing has been pushed yet.
func (r *localRepository) inOrganization(ctx context.Context, org, slug string) error {
	if r.orgOption != "" && r.orgOption != org && !strings.EqualFold(r.orgOption, slug) {
		return &ExitError{1, "Error: This checkout's repository is in organization " + output.CellText(slug) + ", not " + output.CellText(r.orgOption) + ". Omit --org, or pass --org " + output.CellText(slug) + "."}
	}
	rememberOrganizationSlug(ctx, r.cfg, org, slug)
	r.ref.Org = org
	return nil
}

// newLocalRepository names the repository to run in, and requires the
// checkout to be a clone of it: the snapshot is pushed there.
func newLocalRepository(ctx context.Context, d Dependencies, cfg config.Config, api *client.Client, orgOption, repo string) (*localRepository, error) {
	r := &localRepository{d: d, cfg: cfg, api: api, orgOption: orgOption}
	named := repo
	if named == "" {
		named = cfg.Repo
	}
	if named == "" {
		// The repository is this checkout's remote.
		name, platform, _, err := detectRepository(ctx, d, cfg)
		if err != nil {
			return nil, err
		}
		if name == "" {
			return nil, undeterminedRepository()
		}
		return r, r.byName(ctx, name, platform)
	}
	remote, err := d.GitRemote(ctx)
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	checkout, platform := "", ""
	if err == nil {
		checkout, platform = remotePlatform(ctx, d, remote)
	}
	if checkout == "" {
		return nil, &ExitError{1, "Error: This checkout has no origin remote naming a repository, so it cannot be matched to " + output.CellText(named) + ". Run from a checkout of that repository."}
	}
	if strings.EqualFold(named, checkout) {
		return r, r.byName(ctx, checkout, platform)
	}
	// The names differ, but may still be one repository, as after a rename.
	org, err := r.org(ctx)
	if err != nil {
		return nil, err
	}
	id, err := resolveRepository(ctx, d, cfg, api, org, named, "")
	if err != nil {
		return nil, err
	}
	own, err := resolveRepository(ctx, d, cfg, api, org, checkout, platform)
	if err != nil {
		return nil, err
	}
	if own != id {
		return nil, &ExitError{1, "Error: This checkout is " + output.CellText(checkout) + ", not " + output.CellText(named) + ". Run from a checkout of the repository to run in."}
	}
	r.ref.ID = id
	return r, nil
}

// byName addresses the repository by name on GitHub, and resolves any other.
func (r *localRepository) byName(ctx context.Context, name, platform string) error {
	r.name, r.platform = name, platform
	if platform == "github" {
		r.ref.Name, r.ref.Platform = name, platform
		return nil
	}
	_, err := r.id(ctx)
	return err
}

// id resolves the repository's ID, once, and addresses it by ID from then on.
func (r *localRepository) id(ctx context.Context) (string, error) {
	if r.ref.ID != "" {
		return r.ref.ID, nil
	}
	org, err := r.org(ctx)
	if err != nil {
		return "", err
	}
	id, err := resolveRepository(ctx, r.d, r.cfg, r.api, org, r.name, r.platform)
	if err != nil {
		return "", err
	}
	r.ref = client.Repository{Org: org, ID: id}
	return id, nil
}

// localWorkflow selects the Avrea CI workflow a dirty dispatch runs. A
// workflow file is read from the snapshot, so a bare file name means
// .avrea/workflows/<name>, and it may not exist on the default branch yet.
// It returns the workflow as the API takes it, the file and display name.
func localWorkflow(ctx context.Context, cfg config.Config, api *client.Client, repo *localRepository, s *localSnapshot, identifier string) (workflow, file, name string, err error) {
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
	// Workflows are listed by repository ID only.
	id, err := repo.id(ctx)
	if err != nil {
		return "", "", "", err
	}
	wf, err := lookupWorkflow(ctx, cfg, api, repo.ref.Org, id, identifier)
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
		switch he.Status {
		case 403, 404, 409, 422:
			refused := error(&ExitError{exitRunRefused, "Error: " + failure.Error()})
			if hint := hints[he.Status]; hint != "" {
				refused = withHint(refused, hint)
			}
			return refused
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

// pushTargets is where one snapshot ref is pushed, and when the first of
// their credentials expires.
type pushTargets struct {
	ref     string
	targets []pushTarget
	expires time.Time
}

// Bounds on waiting for the repository's mirrors and on repeating the push
// and the dispatch.
const (
	mirrorReadyWait  = time.Minute
	snapshotRepushes = 2
	// An unconfirmed dispatch is retried for 30 seconds after the first such
	// answer, with waits of 0.5, 1, 2, 4 and then 8 seconds, so the first
	// retries come soon after a brief refusal. The last retry starts as the
	// 30 seconds end.
	dispatchRetryWindow  = 30 * time.Second
	dispatchRetryWait    = 500 * time.Millisecond
	dispatchRetryMaxWait = 8 * time.Second
	// A credential this close to its expiry is replaced before pushing again.
	pushTokenMargin = time.Minute
)

// awaitDirtyPushTargets asks where to push the snapshot. A 409 with code
// mirror_off fails at once: mirroring is disabled for the repository. Any
// other 409 means a mirror is not usable yet (code mirror_syncing; an API
// without codes words both alike), so it waits a bounded time for a syncing
// mirror before giving up.
func awaitDirtyPushTargets(ctx context.Context, d Dependencies, cfg config.Config, api *client.Client, repo *localRepository, commit string) (pushTargets, error) {
	deadline := d.Now().Add(mirrorReadyWait)
	for delay := 5 * time.Second; ; delay = min(delay*2, 15*time.Second) {
		targets, err := dirtyPushTargets(ctx, cfg, api, repo, commit)
		var he *client.HTTPError
		if err == nil || !errors.As(err, &he) || he.Status != 409 {
			return targets, err
		}
		if he.Payload["code"] == "mirror_off" {
			return pushTargets{}, localRunError(cfg, err, "get push targets for the snapshot", map[int]string{
				409: "mirroring must be enabled for the repository; `avr repo mirror status` shows its declaration.",
			})
		}
		remaining := deadline.Sub(d.Now())
		if remaining <= 0 {
			return pushTargets{}, localRunError(cfg, err, "get push targets for the snapshot", map[int]string{
				409: "check `avr repo mirror status`: mirroring must be enabled for the repository, and every mirror must have finished syncing.",
			})
		}
		wait := min(delay, remaining)
		reason := "The repository's mirrors cannot take the snapshot yet"
		if he.Detail != "" {
			reason = strings.TrimSuffix(output.CellText(he.Detail), ".")
		}
		_, _ = fmt.Fprintln(d.Err, d.errorPaint(fmt.Sprintf("%s. Asking again in %s...", reason, wait.Round(time.Second)), "2"))
		if err = d.Wait(ctx, wait); err != nil {
			return pushTargets{}, err
		}
	}
}

// dirtyPushTargets asks once where to push the snapshot. Every URL must be a
// secure mirror URL, the ref must name the snapshot commit, and the answer
// must name the repository's organization, which --org may not contradict. A 409 comes
// back as the HTTP error for the caller to wait on. A 404 for a repository
// addressed by name resolves it and asks again by ID.
func dirtyPushTargets(ctx context.Context, cfg config.Config, api *client.Client, repo *localRepository, commit string) (pushTargets, error) {
	record, err := api.DirtyPushTargets(ctx, repo.ref, commit)
	var missing *client.HTTPError
	if errors.As(err, &missing) && missing.Status == 404 && repo.ref.Name != "" {
		if _, err = repo.id(ctx); err != nil {
			return pushTargets{}, err
		}
		record, err = api.DirtyPushTargets(ctx, repo.ref, commit)
	}
	if err != nil {
		var he *client.HTTPError
		if errors.As(err, &he) && he.Status == 409 {
			return pushTargets{}, err
		}
		return pushTargets{}, localRunError(cfg, err, "get push targets for the snapshot", map[int]string{
			404: "running workflows at local state must be available to the organization.",
		})
	}
	invalid := &ExitError{1, "Error: The API returned invalid push targets for the snapshot."}
	result := pushTargets{ref: fieldText(record, "ref")}
	if match := dirtyRefPattern().FindStringSubmatch(result.ref); match == nil || match[1] != commit {
		return pushTargets{}, invalid
	}
	org, slug := fieldText(record, "organization_id"), fieldText(record, "organization_slug")
	if !organizationIDPattern().MatchString(org) || slug == "" {
		return pushTargets{}, invalid
	}
	rows, ok := record["targets"].([]any)
	if !ok || len(rows) == 0 {
		return pushTargets{}, invalid
	}
	for _, row := range rows {
		fields, ok := row.(map[string]any)
		if !ok {
			return pushTargets{}, invalid
		}
		raw, token := fieldText(fields, "url"), fieldText(fields, "token")
		u, err := url.Parse(raw)
		if err != nil || !repoPart().MatchString(token) {
			return pushTargets{}, invalid
		}
		expires, err := time.Parse(time.RFC3339, fieldText(fields, "expires_at"))
		if err != nil {
			return pushTargets{}, invalid
		}
		// Reuse the credential adapter's authority and secure-transport checks.
		if _, err = gitURL(raw, strings.TrimSuffix(strings.TrimPrefix(u.Path, "/"), ".git")); err != nil {
			return pushTargets{}, &ExitError{1, "Error: The API returned an invalid or insecure mirror endpoint."}
		}
		if result.expires.IsZero() || expires.Before(result.expires) {
			result.expires = expires
		}
		if !slices.ContainsFunc(result.targets, func(t pushTarget) bool { return t.url == raw }) {
			result.targets = append(result.targets, pushTarget{raw, token})
		}
	}
	if err := repo.inOrganization(ctx, org, slug); err != nil {
		return pushTargets{}, err
	}
	return result, nil
}

// pushAndDispatch pushes the snapshot to every mirror and dispatches the run
// at it. A 409 from the dispatch with code workflows_disabled or
// idempotency_key_reused fails at once, as pushing again cannot change it.
// Any other 409 means a mirror answered without the snapshot (code
// snapshot_missing, or no code from an older API): it pushes again, to new
// push targets once the credentials are about to expire, and repeats the
// dispatch, a bounded number of times. The invocation key stays the same
// throughout: a refused dispatch admits nothing, and a repeat of an admitted
// one returns its receipt.
func pushAndDispatch(ctx context.Context, d Dependencies, cfg config.Config, api *client.Client, repo *localRepository, s *localSnapshot, request map[string]any) (map[string]any, error) {
	targets, err := awaitDirtyPushTargets(ctx, d, cfg, api, repo, s.commit)
	if err != nil {
		return nil, err
	}
	for repush := 0; ; repush++ {
		if repush > 0 && !d.Now().Before(targets.expires.Add(-pushTokenMargin)) {
			if targets, err = awaitDirtyPushTargets(ctx, d, cfg, api, repo, s.commit); err != nil {
				return nil, err
			}
		}
		noun := "mirrors"
		if len(targets.targets) == 1 {
			noun = "mirror"
		}
		_, _ = fmt.Fprintln(d.Err, d.errorPaint(fmt.Sprintf("Pushing the snapshot to %d %s...", len(targets.targets), noun), "2"))
		if err = pushSnapshot(ctx, d, s, targets.ref, targets.targets); err != nil {
			return nil, err
		}
		request["ref"] = targets.ref
		response, err := submitDirtyDispatch(ctx, d, api, repo.ref, request)
		var he *client.HTTPError
		hint := "if a mirror still lacks the snapshot after it was pushed again, check `avr repo mirror status`."
		if errors.As(err, &he) && he.Status == 409 {
			switch he.Payload["code"] {
			case "workflows_disabled":
				hint = ""
			case "idempotency_key_reused":
				hint = "the invocation key belongs to another dispatch; run the command again to start a new run."
			default:
				if repush < snapshotRepushes {
					_, _ = fmt.Fprintln(d.Err, d.errorPaint("A mirror does not have the snapshot yet; pushing it again.", "2"))
					continue
				}
			}
		}
		if err != nil {
			return nil, localRunError(cfg, err, "dispatch the workflow", map[int]string{409: hint})
		}
		return response, nil
	}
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
	// A mirror answers a refused token with a Basic challenge, and git, with
	// prompts and credential helpers off, reports that it could not prompt.
	if strings.Contains(result.Stderr, "could not read Username") && strings.Contains(result.Stderr, "terminal prompts disabled") {
		return "    The mirror refused the push credential. Run the command again for a new one."
	}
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
	refusal := strings.Join(lines[max(0, len(lines)-20):], "\n")
	// A mirror refuses a push from a shallow clone with git's own wording
	// when it lacks the history the clone stops at.
	if strings.Contains(result.Stdout+result.Stderr, "shallow update not allowed") {
		refusal += "\n    The mirror does not have the history this shallow clone stops at." +
			"\n    Wait for the mirror to sync, or fetch more history (git fetch --unshallow), then try again."
	}
	return refusal
}

// submitDirtyDispatch dispatches the run. When Avrea could not confirm the
// snapshot or permission right now (503, any other 5xx, 429 or a lost
// response), it repeats the same request with bounded backoff and no new
// push: the dispatch may have been admitted, and a repeat with the same
// invocation key returns its receipt. It retries for dispatchRetryWindow
// after the first such answer, however long Avrea takes to give each one. A
// 503 or 429 with Retry-After seconds waits at least that long, up to
// dispatchRetryAfterCap, and ends the retries when less time is left than
// that. Any other error comes back unwrapped.
func submitDirtyDispatch(ctx context.Context, d Dependencies, api *client.Client, repo client.Repository, request map[string]any) (map[string]any, error) {
	var deadline time.Time
	for delay := dispatchRetryWait; ; delay = min(delay*2, dispatchRetryMaxWait) {
		response, err := api.DispatchDirtyWorkflow(ctx, repo, request)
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
		transient := errors.As(err, &te) || errors.As(err, &he) && (he.Status == 429 || he.Status >= 500)
		if !transient {
			return nil, err
		}
		now := d.Now()
		if deadline.IsZero() {
			deadline = now.Add(dispatchRetryWindow)
		}
		if !now.Before(deadline) {
			return nil, err
		}
		remaining := deadline.Sub(now)
		wait := delay
		var reason string
		if te != nil {
			reason = output.CellText(te.Reason)
		} else {
			reason = strings.TrimSuffix(output.CellText(he.Detail), ".")
			if reason == "" {
				reason = fmt.Sprintf("HTTP %d", he.Status)
			}
			// A repeat sooner than Avrea asked for would be refused again.
			retryAfter := dispatchRetryAfter(he)
			if retryAfter > remaining {
				return nil, err
			}
			wait = max(wait, retryAfter)
		}
		wait = min(wait, remaining)
		_, _ = fmt.Fprintln(d.Err, d.errorPaint(fmt.Sprintf("Avrea could not confirm the dispatch yet (%s). Retrying in %s...", reason, wait), "2"))
		if err = d.Wait(ctx, wait); err != nil {
			return nil, err
		}
	}
}
