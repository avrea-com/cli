package commands

import (
	"context"
	"errors"
	"fmt"
	"iter"
	"net/url"
	"os/exec"
	"strings"
	"time"

	"github.com/avrea-com/cli/client"
	"github.com/avrea-com/cli/config"
	"github.com/avrea-com/cli/output"
)

func gitOrigin(ctx context.Context) (string, error) {
	return gitOriginIn(ctx, "")
}

// gitOriginIn reads the origin remote of the checkout at dir, or of the
// working directory when dir is empty.
func gitOriginIn(ctx context.Context, dir string) (string, error) {
	data, err := gitOutput(ctx, dir, "remote", "get-url", "origin")
	return strings.TrimSpace(string(data)), err
}

// gitWorkTree reports whether dir is inside a Git work tree.
func gitWorkTree(ctx context.Context, dir string) bool {
	data, err := gitOutput(ctx, dir, "rev-parse", "--is-inside-work-tree")
	return err == nil && strings.TrimSpace(string(data)) == "true"
}

func gitOutput(ctx context.Context, dir string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if dir != "" {
		args = append([]string{"-C", dir}, args...)
	}
	return exec.CommandContext(ctx, "git", args...).Output()
}

var repositoryIDPattern = lazyRegexp("^rep-[0-9a-f]{32}$")

var scpRemote = lazyRegexp("^[^/@:]+@([^/:]+):(.+)$")

func parseGitRemote(raw string) (name, platform string) {
	raw = strings.TrimPrefix(raw, "git+")
	var host string
	if parts := scpRemote().FindStringSubmatch(raw); parts != nil {
		host, name = parts[1], parts[2]
	} else {
		u, err := url.Parse(raw)
		if err != nil {
			return "", ""
		}
		switch u.Scheme {
		case "ssh", "http", "https", "git":
		default:
			return "", ""
		}
		host, name = u.Hostname(), strings.TrimLeft(u.Path, "/")
	}
	name = strings.TrimSuffix(name, ".git")
	parts := strings.Split(name, "/")
	if len(parts) < 2 {
		return "", ""
	}
	for _, part := range parts {
		if part == "" || part == "." || part == ".." {
			return "", ""
		}
	}
	switch strings.ToLower(host) {
	case "github.com":
		platform = "github"
	case "gitlab.com":
		platform = "gitlab"
	}
	return name, platform
}

// workingRepository is the repository a command defaults to: AVR_REPO, else
// the working directory's origin remote, with the platform its host implies.
// detected reports the remote case. Outside a checkout the name is empty and
// err is set only when ctx ended.
func workingRepository(ctx context.Context, d Dependencies, cfg config.Config) (name, platform string, detected bool, err error) {
	if cfg.Repo != "" {
		return cfg.Repo, "", false, nil
	}
	remote, err := d.GitRemote(ctx)
	if err != nil {
		return "", "", false, ctx.Err()
	}
	name, platform = parseGitRemote(remote)
	return name, platform, true, nil
}

type missingRepository struct{ message string }

func (e *missingRepository) Error() string { return e.message }

func invalidRepositoryFormat(repo string) error {
	return fmt.Errorf("invalid repository format: %q\nUse org/repo (e.g. acme/web) or a repo ID (rep-...)", output.CellText(repo))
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
				if strings.EqualFold(fieldText(r, "full_name"), repo) && fieldText(r, "repository_id") != "" {
					warnCase(fieldText(r, "full_name"))
					return fieldText(r, "repository_id"), nil
				}
			}
			if page.NextCursor == "" {
				return "", &missingRepository{fmt.Sprintf("This %s does not reach repository %q.\n  \x60avr repo list\x60 shows the repositories it reaches.\nAborted!", config.Kind(cfg.Token), output.CellText(repo))}
			}
		}
	}
	query := url.Values{"name": {repo}}
	if platform != "" {
		query.Set("platform", platform)
	}
	record, err := api.ResolveRepository(ctx, org, query)
	if err == nil {
		if fieldText(record, "repository_id") == "" {
			return "", errors.New("unexpected API response: repository_id is missing")
		}
		warnCase(fieldText(record, "full_name"))
		return fieldText(record, "repository_id"), nil
	}
	var he *client.HTTPError
	if !errors.As(err, &he) || he.Status != 404 {
		return "", apiError(cfg, err, "resolve the repository")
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
	if name, platform, fromRemote, err = workingRepository(ctx, d, cfg); err != nil {
		return "", "", false, err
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
