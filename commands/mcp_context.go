package commands

import (
	"bytes"
	"context"
	"encoding/json"
	"net/url"
	"strings"
	"sync"

	"github.com/avrea-com/cli/config"
)

// mcpState is what one server keeps between tool calls.
type mcpState struct {
	d Dependencies

	mu      sync.Mutex
	context *mcpContextOutput

	// arguments holds each tool's argument names, for validation hints.
	arguments map[string]string
	// lists holds each tool's arguments that take a list.
	lists map[string][]string

	// viewData loads what a view tool's view draws, by tool name.
	viewData map[string]func(context.Context, json.RawMessage) (any, error)

	// pollTick replaces the timer between looks at the event source in tests.
	pollTick chan struct{}
}

type mcpOrganization struct {
	ID   string `json:"id"`
	Slug string `json:"slug,omitempty"`
}

type mcpContextOutput struct {
	Host          string            `json:"host"`
	Credential    string            `json:"credential" jsonschema:"API key, scoped token or service token."`
	Organizations []mcpOrganization `json:"organizations" jsonschema:"Organizations this credential reaches."`
	Organization  string            `json:"organization" jsonschema:"The organization tools use when none is passed. Empty when there is no default; then pass one."`
	Reason        string            `json:"organization_reason" jsonschema:"Why that organization is the default."`
	Repository    string            `json:"repository" jsonschema:"owner/name of the working directory's repository, when it is a Git checkout."`
	RepositoryIn  string            `json:"repository_organization" jsonschema:"The organization that has that repository. Empty when none of them does."`
}

type mcpRunOutput struct {
	RunID           string      `json:"run_id"`
	Repository      string      `json:"repository"`
	Workflow        string      `json:"workflow"`
	Title           string      `json:"title"`
	Event           string      `json:"event"`
	Branch          string      `json:"branch"`
	HeadSHA         string      `json:"head_sha"`
	Attempt         int         `json:"attempt"`
	Status          string      `json:"status"`
	Conclusion      string      `json:"conclusion"`
	CreatedAt       string      `json:"created_at"`
	DurationSeconds float64     `json:"duration_seconds"`
	URL             string      `json:"url"`
	Jobs            []mcpRunJob `json:"jobs"`
	JobsOmitted     int         `json:"jobs_omitted" jsonschema:"Jobs left out because the run has more than the limit."`
}

type mcpRunJob struct {
	JobID           string   `json:"job_id"`
	Name            string   `json:"name"`
	Status          string   `json:"status"`
	Conclusion      string   `json:"conclusion"`
	DurationSeconds float64  `json:"duration_seconds"`
	Runner          string   `json:"runner" jsonschema:"The runner labels the job asked for."`
	OnAvrea         bool     `json:"on_avrea" jsonschema:"False for jobs on GitHub-hosted runners, which have no Avrea logs or metrics."`
	FailedSteps     []string `json:"failed_steps,omitempty"`
}

// A run can have hundreds of matrix jobs; the rest are counted, not listed.
const mcpMaxRunJobs = 100

// resolveContext works out who is signed in and which organization the working
// directory belongs to. It is kept once it succeeds, so a failure (for example
// before the user signs in) is retried on the next call.
func (s *mcpState) resolveContext(ctx context.Context) (mcpContextOutput, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.context != nil {
		return *s.context, nil
	}
	var out, stderr bytes.Buffer
	d := mcpDeps(s.d, &out, &stderr)
	result := mcpContextOutput{Organizations: []mcpOrganization{}}
	cfg, _, api, err := d.load()
	if err != nil {
		return result, err
	}
	if err = authenticated(cfg); err != nil {
		return result, err
	}
	result.Host, result.Credential = cfg.Host, config.Kind(cfg.Token).String()
	if config.IsOrgBound(cfg.Token) {
		id, err := resolveOrg(ctx, d, cfg, api, "")
		if err != nil {
			return result, err
		}
		result.Organizations = append(result.Organizations, mcpOrganization{ID: id})
		result.Organization, result.Reason = id, "the "+result.Credential+" is bound to it"
	} else {
		page, err := api.Organizations(ctx)
		if err != nil {
			return result, apiError(cfg, err, "list organizations")
		}
		for _, record := range page.Items {
			org := mcpOrganization{ID: fieldText(record, "organization_id"), Slug: fieldText(record, "slug")}
			result.Organizations = append(result.Organizations, org)
			if cfg.Org != "" && (org.ID == cfg.Org || strings.EqualFold(org.Slug, cfg.Org)) {
				result.Organization, result.Reason = org.Slug, "it is the configured default (avr config set org, or AVR_ORG)"
			}
		}
	}
	if remote, err := d.GitRemote(ctx); err == nil {
		name, platform := parseGitRemote(remote)
		result.Repository = name
		for _, org := range result.Organizations {
			if name == "" || config.IsOrgBound(cfg.Token) {
				break
			}
			query := url.Values{"name": {name}}
			if platform != "" {
				query.Set("platform", platform)
			}
			if _, err := api.ResolveRepository(ctx, org.ID, query); err == nil {
				result.RepositoryIn = org.Slug
				break
			}
		}
	}
	switch {
	case result.Organization != "":
	case result.RepositoryIn != "":
		result.Organization, result.Reason = result.RepositoryIn, "it has the working directory's repository"
	case len(result.Organizations) == 1:
		result.Organization, result.Reason = result.Organizations[0].Slug, "it is the only one"
	default:
		result.Reason = "none is configured and the working directory's repository is in none of them"
	}
	s.context = &result
	return result, nil
}

// organization is what a tool passes as the organization: the caller's choice,
// else the default from resolveContext. Empty leaves the decision, and its
// error message, to the command.
func (s *mcpState) organization(ctx context.Context, explicit string) string {
	if explicit != "" {
		return explicit
	}
	resolved, err := s.resolveContext(ctx)
	if err != nil {
		return ""
	}
	return resolved.Organization
}

func (s *mcpState) withOrg(ctx context.Context, args []string, explicit string) []string {
	if org := s.organization(ctx, explicit); org != "" {
		return append(args, "--org", org)
	}
	return args
}

// mcpGetRun returns a run in a fixed, small shape: the complete record carries
// every step of every job, which is tens of kilobytes for a matrix build.
func (s *mcpState) mcpGetRun(ctx context.Context, in mcpRunInput) (mcpRunOutput, error) {
	result := mcpRunOutput{Jobs: []mcpRunJob{}}
	var out, stderr bytes.Buffer
	d := mcpDeps(s.d, &out, &stderr)
	cfg, _, api, err := d.load()
	if err != nil {
		return result, err
	}
	if err = authenticated(cfg); err != nil {
		return result, err
	}
	ref, orgID, err := referenceAndOrg(ctx, d, cfg, api, in.Run, s.organization(ctx, in.Organization))
	if err != nil {
		return result, err
	}
	record, err := resolveRun(ctx, cfg, api, orgID, ref, []string{"jobs", "workflow"}, "get workflow run")
	if err != nil {
		return result, err
	}
	repository, _ := record["repository"].(map[string]any)
	result.RunID, result.Repository = fieldText(record, "run_id"), fieldText(repository, "full_name")
	result.Workflow, result.Title, result.Event = fieldText(record, "workflow_name"), fieldText(record, "display_title"), fieldText(record, "event")
	result.Branch, result.HeadSHA = fieldText(record, "head_branch"), fieldText(record, "head_sha")
	result.Attempt = int(metricNumber(record["run_attempt"]))
	result.Status, result.Conclusion = fieldText(record, "status"), fieldText(record, "conclusion")
	result.CreatedAt, result.DurationSeconds = fieldText(record, "created_at"), metricNumber(record["duration_seconds"])
	if slug := orgSlug(ctx, cfg, api, orgID); slug != "" {
		result.URL = consoleURL(cfg.Host) + "/org/" + url.PathEscape(slug) + "/runs/" + url.PathEscape(result.RunID)
	}
	for _, job := range objectList(record["jobs"]) {
		if len(result.Jobs) == mcpMaxRunJobs {
			result.JobsOmitted++
			continue
		}
		labels, _ := job["job_labels"].([]any)
		runner := make([]string, 0, len(labels))
		for _, label := range labels {
			if text, ok := label.(string); ok {
				runner = append(runner, text)
			}
		}
		onAvrea, _ := job["running_on_avrea"].(bool)
		item := mcpRunJob{
			JobID: fieldText(job, "job_id"), Name: fieldText(job, "job_name"), Status: fieldText(job, "state"), Conclusion: fieldText(job, "conclusion"),
			DurationSeconds: metricNumber(job["duration_seconds"]), Runner: strings.Join(runner, ", "), OnAvrea: onAvrea,
		}
		for _, step := range objectList(job["steps"]) {
			if stepFailed(step) {
				item.FailedSteps = append(item.FailedSteps, fieldText(step, "name"))
			}
		}
		result.Jobs = append(result.Jobs, item)
	}
	return result, nil
}

// stepFailed is true for a step that ended in anything but success or a skip.
func stepFailed(step map[string]any) bool {
	conclusion := fieldText(step, "conclusion")
	return conclusion != "" && conclusion != "success" && conclusion != "skipped"
}
