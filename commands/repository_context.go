package commands

import (
	"context"
	"errors"
	"fmt"
	"iter"
	"net/url"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/avrea-com/cli/client"
	"github.com/avrea-com/cli/config"
	"github.com/avrea-com/cli/output"
)

func gitOrigin(ctx context.Context) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	data, err := exec.CommandContext(ctx, "git", "remote", "get-url", "origin").Output()
	return strings.TrimSpace(string(data)), err
}

var repositoryIDPattern = lazyRegexp("^rep-[0-9a-f]{32}$")

// scpRemote is git's host:path form of an SSH remote. The user is optional,
// as the SSH configuration may name it.
var scpRemote = lazyRegexp("^(?:([^/@:]+)@)?([^/@:]+):(.+)$")

// gitRemote is an origin remote: the repository it names, the host and
// whether git reaches that host over SSH. user and port are the ones an SSH
// remote names, if any.
type gitRemote struct {
	name, host, user, port string
	ssh                    bool
}

func parseRemote(raw string) gitRemote {
	raw = strings.TrimPrefix(raw, "git+")
	var r gitRemote
	if strings.Contains(raw, "://") {
		u, err := url.Parse(raw)
		if err != nil {
			return gitRemote{}
		}
		switch u.Scheme {
		case "ssh":
			r = gitRemote{user: u.User.Username(), port: u.Port(), ssh: true}
		case "http", "https", "git":
		default:
			return gitRemote{}
		}
		r.name, r.host = strings.TrimLeft(u.Path, "/"), u.Hostname()
	} else if parts := scpRemote().FindStringSubmatch(raw); parts != nil {
		r = gitRemote{name: parts[3], host: parts[2], user: parts[1], ssh: true}
	} else {
		return gitRemote{}
	}
	r.name = strings.TrimSuffix(r.name, ".git")
	parts := strings.Split(r.name, "/")
	if len(parts) < 2 {
		return gitRemote{}
	}
	for _, part := range parts {
		if part == "" || part == "." || part == ".." {
			return gitRemote{}
		}
	}
	return r
}

// parseGitRemote names the repository of a remote, and its platform when the
// host alone names one. remotePlatform also reads an SSH alias's real host.
func parseGitRemote(raw string) (name, platform string) {
	r := parseRemote(raw)
	return r.name, hostPlatform(r.host)
}

// hostPlatform is the platform a Git host belongs to, if it is a known one.
func hostPlatform(host string) string {
	switch strings.ToLower(host) {
	// The SSH-over-HTTPS-port hosts are documented at
	// https://docs.github.com/en/authentication/troubleshooting-ssh/using-ssh-over-the-https-port
	// and https://docs.gitlab.com/user/gitlab_com/#alternative-ssh-port.
	case "github.com", "ssh.github.com":
		return "github"
	case "gitlab.com", "altssh.gitlab.com":
		return "gitlab"
	}
	return ""
}

// remotePlatform is parseGitRemote for a command that acts on the platform.
// An SSH remote's host may be an alias from the SSH configuration, so when
// the host names no platform, it asks ssh for the real host, as the remote's
// user and port reach it.
func remotePlatform(ctx context.Context, d Dependencies, raw string) (name, platform string) {
	r := parseRemote(raw)
	if r.name == "" {
		return "", ""
	}
	platform = hostPlatform(r.host)
	if platform == "" && r.ssh {
		platform = hostPlatform(sshHostname(ctx, d, r))
	}
	return r.name, platform
}

// sshConfigTimeout bounds ssh -G, which reads configuration without
// connecting.
const sshConfigTimeout = 2 * time.Second

type remoteHostsKey struct{}

// remoteHosts remembers, within one invocation, the real host ssh named for
// each destination and port, or "" when it named none.
type remoteHosts struct {
	mu    sync.Mutex
	names map[[2]string]string
}

func withRemoteHosts(ctx context.Context) context.Context {
	return context.WithValue(ctx, remoteHostsKey{}, &remoteHosts{names: map[[2]string]string{}})
}

// gitOverridesSSH reports whether Git may reach SSH remotes through another
// command than plain ssh, or whether that cannot be told. Such a command can
// read another SSH configuration, so plain ssh -G would name the wrong host.
// Git reads the command from GIT_SSH_COMMAND, GIT_SSH and core.sshCommand:
// https://git-scm.com/docs/git#Documentation/git.txt-GITSSHCOMMAND
// https://git-scm.com/docs/git-config#Documentation/git-config.txt-coresshCommand
func gitOverridesSSH(ctx context.Context, d Dependencies) bool {
	if d.Getenv("GIT_SSH_COMMAND") != "" || d.Getenv("GIT_SSH") != "" {
		return true
	}
	lookup, cancel := context.WithTimeout(ctx, sshConfigTimeout)
	defer cancel()
	result, err := d.RunTool(lookup, ToolCommand{Args: []string{"git", "config", "--get", "core.sshCommand"}})
	// git config exits 1 when the key is not set.
	return err != nil || result.Code != 1
}

// sshHostname is the host ssh connects to for an SSH remote, from the
// hostname line of ssh -G, or "" when ssh cannot say or Git may not use
// plain ssh. ssh is asked as git
// asks it, with the remote's user and port, because the configuration can
// choose the host by either. A user or host starting with "-" is never passed
// on, as ssh would read it as an option.
func sshHostname(ctx context.Context, d Dependencies, r gitRemote) string {
	if r.host == "" || strings.HasPrefix(r.host, "-") || strings.HasPrefix(r.user, "-") {
		return ""
	}
	destination := r.host
	if r.user != "" {
		destination = r.user + "@" + r.host
	}
	args := []string{"ssh", "-G"}
	if r.port != "" {
		args = append(args, "-p", r.port)
	}
	args = append(args, "--", destination)
	key := [2]string{destination, r.port}
	state, _ := ctx.Value(remoteHostsKey{}).(*remoteHosts)
	if state != nil {
		state.mu.Lock()
		defer state.mu.Unlock()
		if name, ok := state.names[key]; ok {
			return name
		}
	}
	name := ""
	if gitOverridesSSH(ctx, d) {
		if state != nil && ctx.Err() == nil {
			state.names[key] = name
		}
		return name
	}
	lookup, cancel := context.WithTimeout(ctx, sshConfigTimeout)
	result, err := d.RunTool(lookup, ToolCommand{Args: args})
	cancel()
	if err == nil && result.Code == 0 {
		for line := range strings.Lines(result.Stdout) {
			if value, ok := strings.CutPrefix(strings.TrimSpace(line), "hostname "); ok {
				name = strings.TrimSpace(value)
				break
			}
		}
	}
	if state != nil && ctx.Err() == nil {
		state.names[key] = name
	}
	return name
}

type missingRepository struct{ message string }

func (e *missingRepository) Error() string { return e.message }

func invalidRepositoryFormat(repo string) error {
	return fmt.Errorf("invalid repository format: %q\nUse org/repo (e.g. acme/web) or a repo ID (rep-...)", output.CellText(repo))
}

// repositoryFullNamed reports whether a listed repository carries the full
// name, without regard to case: the one comparison every lookup of a
// repository by name in a listing shares.
func repositoryFullNamed(row map[string]any, name string) bool {
	return strings.EqualFold(fieldText(row, "full_name"), name)
}

func resolveRepository(ctx context.Context, d Dependencies, cfg config.Config, api *client.Client, org, repo, platform string) (string, error) {
	if strings.HasPrefix(repo, "rep-") && !strings.Contains(repo, "/") {
		return repo, nil
	}
	if !strings.Contains(repo, "/") {
		return "", invalidRepositoryFormat(repo)
	}
	warnCase := func(actual string) {
		if actual != "" && actual != repo && strings.EqualFold(actual, repo) && d.IsErrorTerminal() {
			_, _ = fmt.Fprintln(d.Err, d.errorPaint(fmt.Sprintf("(using repo: %s → %s)", output.CellText(repo), output.CellText(actual)), "2"))
		}
	}
	// The resolve route is not open to organization-bound tokens; match the
	// repositories the token lists instead.
	if config.IsOrgBound(cfg.Token) {
		query := url.Values{"q": {repo}, "limit": {"100"}}
		for page, err := range repositoryPages(ctx, api, org, query) {
			if err != nil {
				return "", apiError(cfg, err, "resolve the repository")
			}
			for _, record := range page.Items {
				r := record
				if platform != "" && fieldText(r, "platform") != platform {
					continue
				}
				if repositoryFullNamed(r, repo) && fieldText(r, "repository_id") != "" {
					warnCase(fieldText(r, "full_name"))
					return fieldText(r, "repository_id"), nil
				}
			}
			if page.NextCursor == "" {
				return "", &missingRepository{fmt.Sprintf("This %s does not reach repository %q.\n  \x60avr repo list\x60 shows the repositories it reaches.\nAborted!", config.Kind(cfg.Token), output.CellText(repo))}
			}
		}
	}
	// lookup answers a nil *HTTPError with the repository's id, or the 404 of
	// a name the platform does not have.
	lookup := func(platform string) (string, *client.HTTPError, error) {
		query := url.Values{"name": {repo}}
		if platform != "" {
			query.Set("platform", platform)
		}
		record, err := api.ResolveRepository(ctx, org, query)
		if err == nil {
			if fieldText(record, "repository_id") == "" {
				return "", nil, errors.New("unexpected API response: repository_id is missing")
			}
			warnCase(fieldText(record, "full_name"))
			return fieldText(record, "repository_id"), nil, nil
		}
		var he *client.HTTPError
		if !errors.As(err, &he) || he.Status != 404 {
			return "", nil, apiError(cfg, err, "resolve the repository")
		}
		return "", he, nil
	}
	id, he, err := lookup(platform)
	if err != nil || he == nil {
		return id, err
	}
	// A name given without a platform is looked up on GitHub, which is what
	// the API takes it for. A GitLab project is named the same way, so a miss
	// is tried there before it is reported. The report stays GitHub's.
	if platform == "" {
		id, missing, err := lookup("gitlab")
		if err != nil || missing == nil {
			return id, err
		}
	}
	var message strings.Builder
	detail, structured := he.Payload["detail"].(map[string]any)
	if structured {
		fmt.Fprintf(&message, "Repository %q is not in org %q.", output.CellText(repo), output.CellText(org))
	} else {
		fmt.Fprintf(&message, "Failed to resolve repository %s (HTTP 404).", pythonQuote(output.CellText(repo)))
	}
	reason := ""
	if !structured {
		reason, _ = he.Payload["detail"].(string)
	}
	if platform == "gitlab" {
		if reason != "" {
			reason += " "
		}
		reason += "Check the GitLab repository connection, your access, and whether GitLab support is enabled."
	}
	if reason != "" {
		fmt.Fprintf(&message, "\n  %s", output.CellText(reason))
	}
	if names, ok := detail["nearby_full_names"].([]any); ok && len(names) > 0 {
		message.WriteString("\n\n  Did you mean one of these?")
		for _, name := range names {
			fmt.Fprintf(&message, "\n    %s", output.CellText(fmt.Sprint(name)))
		}
	}
	if orgs, ok := detail["other_orgs"].([]any); ok && len(orgs) > 0 {
		message.WriteString("\n\n  You also belong to:")
		for _, item := range orgs {
			if o, ok := item.(map[string]any); ok {
				fmt.Fprintf(&message, "\n    %s  (%s)", output.CellText(pythonValue(fallback(o["slug"], fieldText(o, "organization_id")))), output.CellText(fieldText(o, "organization_id")))
			}
		}
		message.WriteString("\n  Try \x60--org <id>\x60 for one-shot, or \x60avr config set org <slug>\x60 to switch default.")
	} else if structured && reason == "" {
		message.WriteString("\n\n  Connect this repo: open the Avrea console and add it to the org.")
	}
	message.WriteString("\nAborted!")
	return "", &missingRepository{message.String()}
}

// detectRepository names the repository of a command given none: AVR_REPO,
// then the git remote. fromRemote reports a name taken from the git remote,
// which a command may drop when the organization does not have it. No
// repository at all is "" without an error.
func detectRepository(ctx context.Context, d Dependencies, cfg config.Config) (name, platform string, fromRemote bool, err error) {
	name = cfg.Repo
	if name == "" {
		remote, err := d.GitRemote(ctx)
		if err != nil {
			return "", "", false, ctx.Err()
		}
		name, platform = remotePlatform(ctx, d, remote)
		fromRemote = true
	}
	if name != "" && d.IsErrorTerminal() && d.Getenv("AVR_REPO") != name {
		_, _ = fmt.Fprintln(d.Err, d.errorPaint("(using repo: "+output.CellText(name)+")", "2"))
	}
	return name, platform, fromRemote, nil
}

func resolveRepositories(ctx context.Context, d Dependencies, cfg config.Config, api *client.Client, org string, repos []string, soft bool) ([]string, error) {
	platform := ""
	detected := false
	if len(repos) == 0 {
		name, detectedPlatform, fromRemote, err := detectRepository(ctx, d, cfg)
		if err != nil || name == "" {
			return nil, err
		}
		platform, detected = detectedPlatform, fromRemote
		repos = []string{name}
	}
	result := make([]string, 0, len(repos))
	for _, repo := range repos {
		id, err := resolveRepository(ctx, d, cfg, api, org, repo, platform)
		if err != nil {
			var missing *missingRepository
			if detected && soft && errors.As(err, &missing) {
				note := fmt.Sprintf("auto-detected %s isn't in this org — showing org-wide results.", output.CellText(repo))
				if config.IsOrgBound(cfg.Token) {
					note = fmt.Sprintf("auto-detected %s is not a repository this %s reaches; showing all that it reaches.", output.CellText(repo), config.Kind(cfg.Token))
				}
				_, _ = fmt.Fprintln(d.Err, d.errorPaint("  ("+note+")", "2"))
				return nil, nil
			}
			return nil, err
		}
		result = append(result, id)
	}
	return result, nil
}

// repositoryPages streams results so callers retain their own matching and error rules.
func repositoryPages(ctx context.Context, api *client.Client, org string, query url.Values) iter.Seq2[client.Page, error] {
	return func(yield func(client.Page, error) bool) {
		seen := map[string]bool{}
		for {
			page, err := api.Repositories(ctx, org, query)
			if !yield(page, err) || err != nil || page.NextCursor == "" {
				return
			}
			if len(page.Items) == 0 || seen[page.NextCursor] {
				yield(client.Page{}, errors.New("repository listing returned a cursor that does not advance"))
				return
			}
			seen[page.NextCursor] = true
			query.Set("cursor", page.NextCursor)
		}
	}
}
