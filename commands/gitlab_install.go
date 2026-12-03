package commands

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/avrea-com/cli/client"
	"github.com/avrea-com/cli/config"
	"github.com/avrea-com/cli/output"
	"github.com/spf13/cobra"
)

var gitLabInstallationFields = []string{"installation_id", "organization_id", "gitlab_namespace_id", "gitlab_namespace_full_path", "target_type", "state", "credential_kind", "access_token_expires_on", "access_token_last_validated_at", "access_token_invalid_at", "webhook_signing_token_count", "webhook_earlier_signing_token_count", "webhook_signing_token_issued_at", "webhook_last_signature_at", "webhook_last_invalid_signature_at", "webhook_last_secret_token_at", "configured_runner_count", "degraded_runner_count", "project_selection_mode", "selected_project_count", "gitlab_project_ids", "created_at", "updated_at"}
var gitLabWriteFields = append(slices.Clone(gitLabInstallationFields), "webhook_setup")

// Printed when a response carries no steps of its own.
const gitLabSigningSteps = `In the GitLab group webhook form, select "Generate signing token", replace the generated value with this signing token, and save. Send a test delivery after saving.`

const gitLabNewSigningToken = "issue a new signing token with 'avr org install rotate-signing-token'"

// After a registration whose output failed.
const gitLabDoNotRepeat = "Do not repeat the request; " + gitLabNewSigningToken + "."

const gitLabAtLimit = "if the signing token limit was reached, run 'avr org install rotate-signing-token --reset'."

// A reset whose response was lost has already ended the earlier tokens, so a
// second reset is refused: the installation is no longer at the limit.
const gitLabAfterReset = "if an earlier reset may have taken effect, run the command again without --reset to issue a new signing token."

const gitLabResetUnknown = "The reset may have taken effect: if the retry reports a conflict, run the command again without --reset."

// For an API that still issues a signing token with each access token.
const gitLabUnrequestedToken = "Warning: Avrea also issued a webhook signing token, which counts toward the installation's signing token limit. It is shown only once: webhook_setup carries it.\n"

const gitLabRotateFields = "'avr org install rotate' replaces the access token only; to get a webhook signing token, run 'avr org install rotate-signing-token'."

const gitLabNotEnabled = "GitLab is not enabled for this organization, the installation belongs to another organization, or the ID is not a GitLab installation. Check it with 'avr org install list'."

// Each flag supplies exactly one integer. IntSlice would also accept CSV.
type projectIDArray struct{ ids *[]int }

func (v projectIDArray) String() string { return fmt.Sprint(*v.ids) }
func (v projectIDArray) Type() string   { return "intSlice" }
func (v projectIDArray) Set(value string) error {
	id, err := strconv.Atoi(value)
	if err == nil {
		*v.ids = append(*v.ids, id)
	}
	return err
}

func gitLabRows(value any) []map[string]any {
	rows := []map[string]any{}
	items, _ := value.([]any)
	for _, item := range items {
		if row, ok := item.(map[string]any); ok {
			rows = append(rows, row)
		}
	}
	return rows
}
func validateGitLabSelectionArgs(selection string, ids []int) error {
	if selection != "" && !strings.EqualFold(selection, "all") && !strings.EqualFold(selection, "selected") {
		return &ExitError{2, "Error: Invalid value for '--project-selection': choose all or selected."}
	}
	for _, id := range ids {
		if id < 1 {
			return &ExitError{2, "Error: Invalid value for '--project-id': must be at least 1."}
		}
	}
	return nil
}
func gitLabSelection(selection string, ids []int) (map[string]any, error) {
	if selection == "" {
		return nil, &ExitError{2, "Error: --project-selection is required"}
	}
	if len(ids) > 1000 {
		return nil, &ExitError{2, "Error: --project-id may be supplied at most 1,000 times"}
	}
	if strings.EqualFold(selection, "all") && len(ids) > 0 {
		return nil, &ExitError{2, "Error: --project-id cannot be used with --project-selection all"}
	}
	if ids == nil {
		ids = []int{}
	}
	return map[string]any{"project_selection_mode": strings.ToUpper(selection), "gitlab_project_ids": ids}, nil
}
func gitLabSecret(cmd *cobra.Command, d Dependencies, stdin bool, label, hint string) (string, error) {
	reader := bufio.NewReader(d.In)
	value := ""
	if stdin {
		type result struct {
			value string
			err   error
		}
		ch := make(chan result, 1)
		go func() { v, e := reader.ReadString('\n'); ch <- result{v, e} }()
		select {
		case <-cmd.Context().Done():
			return "", cmd.Context().Err()
		case got := <-ch:
			if got.err != nil && !errors.Is(got.err, io.EOF) {
				return "", errors.New("could not read credential from stdin")
			}
			value = got.value
		}
	} else {
		if d.Getenv("AVR_PROMPT_DISABLED") != "" {
			return "", &ExitError{1, "Error: " + hint + ", but AVR_PROMPT_DISABLED is set.\nAborted!"}
		}
		for value == "" {
			v, e := terminalPrompt(cmd.Context(), d, reader, label, true)
			if e != nil {
				return "", e
			}
			value = v
		}
	}
	value = strings.TrimSpace(value)
	if value == "" || utf8.RuneCountInString(value) > 4096 {
		return "", &ExitError{2, "Error: " + label + " must contain 1 to 4096 characters"}
	}
	// An Avrea credential (avk_, avs_, avt_ and the like) would be sent to GitLab.
	if len(value) > 4 && strings.HasPrefix(value, "av") && value[2] >= 'a' && value[2] <= 'z' && value[3] == '_' {
		return "", &ExitError{2, "Error: " + label + " looks like an Avrea credential (" + value[:4] + "...). Supply the token GitLab issued."}
	}
	return value, nil
}
func gitLabAPIError(cfg config.Config, err error, action, hint string) error {
	if errors.Is(err, context.Canceled) {
		return err
	}
	var transport *client.TransportError
	if errors.As(err, &transport) {
		lead := "Could not reach Avrea"
		if strings.Contains(transport.Reason, "Timeout") {
			lead = "Timed out"
		}
		return &ExitError{1, "Error: " + lead + " while trying to " + action + ". Try again shortly."}
	}
	result := apiError(cfg, err, action)
	var he *client.HTTPError
	if hint != "" && errors.As(err, &he) && he.Status == 404 {
		return gitLabHint(result, hint)
	}
	return result
}
func gitLabHint(result error, hint string) error {
	first, rest, ok := strings.Cut(result.Error(), "\n")
	if ok {
		rest = "\n" + rest
	}
	return errors.New(first + "\n  Hint: " + hint + rest)
}

// A conflict while a signing token is issued may be the token limit; the same
// status also reports a disconnected installation.
func gitLabIssueError(cfg config.Config, err error, action string) error {
	var he *client.HTTPError
	if errors.As(err, &he) && he.Status == 409 {
		return gitLabHint(apiError(cfg, err, action), gitLabAtLimit)
	}
	return gitLabAPIError(cfg, err, action, gitLabNotEnabled)
}

// Access token rotation issues no signing token on the current API, so its
// conflicts are about the limit only when the API says so.
func gitLabRotateError(cfg config.Config, err error, action string) error {
	var he *client.HTTPError
	if errors.As(err, &he) && he.Status == 409 && strings.Contains(strings.ToLower(he.Detail), "signing token") {
		return gitLabIssueError(cfg, err, action)
	}
	return gitLabAPIError(cfg, err, action, gitLabNotEnabled)
}

// A reset that reached Avrea may have taken effect although its response was
// lost: a refusal rules that out, and so does a connection that was never made.
func gitLabResetError(cfg config.Config, err error, action string) error {
	result := gitLabAPIError(cfg, err, action, gitLabNotEnabled)
	var he *client.HTTPError
	if errors.As(err, &he) {
		switch {
		case he.Status == 409:
			return gitLabHint(result, gitLabAfterReset)
		case he.Status >= 500:
			return gitLabHint(result, gitLabResetUnknown)
		}
		return result
	}
	if errors.Is(err, context.Canceled) {
		return &ExitError{130, "Interrupted. " + gitLabResetUnknown}
	}
	var transport *client.TransportError
	if errors.As(err, &transport) && transport.Unsent {
		return result
	}
	var exit *ExitError
	if errors.As(result, &exit) {
		return &ExitError{exit.Code, exit.Message + " " + gitLabResetUnknown}
	}
	return &ExitError{1, "Error: " + result.Error() + ". " + gitLabResetUnknown}
}

// GitLab validation can use the server's full 60-second deadline. Copy the
// client so this allowance cannot change other requests or embedded commands.
func gitLabWrite(ctx context.Context, api *client.Client, method, path string, body any) (map[string]any, error) {
	copyClient := *api
	transport := *api.HTTP
	transport.Timeout = 70 * time.Second
	copyClient.HTTP = &transport
	return copyClient.Do(ctx, method, path, body)
}
func gitLabPath(org, id string) string {
	return "/orgs/" + url.PathEscape(org) + "/gitlab-installations/" + url.PathEscape(id)
}
func gitLabWriteProjection(cmd *cobra.Command, o jsonOptions) ([]string, error) {
	if !cmd.Flags().Changed("json") {
		return nil, nil
	}
	fields, e := output.Fields(o.fields, gitLabWriteFields)
	if e != nil {
		return nil, e
	}
	if !slices.Contains(fields, "webhook_setup") {
		return nil, &ExitError{2, "Error: --json must include webhook_setup: it carries the webhook signing token, which is shown only once."}
	}
	return fields, nil
}

// recovery tells how to get another signing token when this one cannot be written.
// The row must carry a signing token: gitLabWriteResult handles one that does not.
func gitLabCommitted(cmd *cobra.Command, d Dependencies, row map[string]any, fields []string, expression, committed, recovery string) error {
	setup, _ := row["webhook_setup"].(map[string]any)
	secret := fieldText(setup, "signing_token")
	var buffer bytes.Buffer
	err := output.JSON(cmd.Context(), &buffer, row, fields, expression, d.IsTerminal())
	retained := err != nil || secret == "" || strings.Contains(buffer.String(), secret)
	if err == nil && !retained {
		err = errors.New("filter discarded credential")
	}
	if err == nil {
		_, err = io.Copy(d.Out, &buffer)
	}
	if err == nil {
		err = flushTokenOutput(d.Out)
	}
	if err == nil {
		err = cmd.Context().Err()
	}
	if err == nil {
		return nil
	}
	message := committed + ", but output failed."
	if !retained {
		message = committed + ", but output failed: " + tokenFilterRetain
	}
	rewrite := output.JSON(context.Background(), d.Out, row, fields, "", d.IsTerminal())
	if rewrite == nil {
		rewrite = flushTokenOutput(d.Out)
	}
	if rewrite == nil {
		message += " stdout contains its unfiltered JSON; save the webhook signing token rather than retrying."
	} else {
		message += " Nothing could be written to stdout; the webhook signing token is lost. " + recovery
	}
	return &ExitError{1, "Error: " + message}
}
func gitLabKeyValues(d Dependencies, title string, pairs [][2]string) error {
	if title != "" {
		if _, e := fmt.Fprintf(d.Out, "%s\n%s\n", title, strings.Repeat("-", utf8.RuneCountInString(title))); e != nil {
			return e
		}
	}
	return output.KeyValues(d.Out, pairs)
}

// gitLabIssue words the output of a command that may carry a signing token.
type gitLabIssue struct {
	// title and committed describe a response that carries a signing token;
	// absentTitle and absent one that does not.
	title, committed    string
	absentTitle, absent string
	// recovery tells how to get another signing token when this one is lost or absent.
	recovery string
	// prefix selects the steps and warning: they are named signing_* beside an
	// installation's other credentials and unprefixed when the token is issued
	// alone. The unprefixed keys of a registration belong to the secret token.
	prefix string
}

func gitLabWriteResult(cmd *cobra.Command, d Dependencies, row map[string]any, fields []string, o jsonOptions, issue gitLabIssue) error {
	setup, _ := row["webhook_setup"].(map[string]any)
	token := fieldText(setup, "signing_token")
	if token == "" {
		// Nothing one-time is at stake: show what came back and report the absence.
		if fields != nil {
			_ = output.JSON(cmd.Context(), d.Out, row, fields, o.expression, d.IsTerminal())
		} else {
			_, _ = gitLabWriteText(d, row, setup, "", issue.absentTitle, issue.prefix)
		}
		return &ExitError{1, "Error: " + issue.absent + " " + issue.recovery}
	}
	if fields != nil {
		return gitLabCommitted(cmd, d, row, fields, o.expression, issue.committed, issue.recovery)
	}
	notice, err := gitLabWriteText(d, row, setup, token, issue.title, issue.prefix)
	if err == nil {
		err = flushTokenOutput(d.Out)
	}
	if err != nil {
		return &ExitError{1, "Error: " + issue.committed + ", but output failed; the one-time webhook signing token may be lost. " + issue.recovery}
	}
	// The token is on stdout: a closed stderr must not report it lost.
	_, _ = io.WriteString(d.Err, notice)
	return nil
}

// gitLabWriteText returns the stderr notice to print once stdout is flushed.
// A row or setting the response does not carry is left out: printed as a
// default, it would read as a setting to apply.
func gitLabWriteText(d Dependencies, row, setup map[string]any, token, title, prefix string) (string, error) {
	pairs := [][2]string{}
	for _, p := range [][2]string{{"Installation ID", "installation_id"}, {"GitLab group", "gitlab_namespace_full_path"}, {"Access token expires", "access_token_expires_on"}, {"Project selection", "project_selection_mode"}, {"Selected project count", "selected_project_count"}} {
		if value, ok := row[p[1]]; ok {
			pairs = append(pairs, [2]string{p[0], pythonValue(value)})
		}
	}
	if e := gitLabKeyValues(d, title, pairs); e != nil || token == "" {
		return "", e
	}
	if _, e := fmt.Fprintln(d.Out, "\nConfigure the GitLab group webhook with these exact settings:"); e != nil {
		return "", e
	}
	enabled := func(value any) string {
		if value == true {
			return "enabled"
		}
		return "disabled"
	}
	settings := [][2]string{}
	if text := fieldText(setup, "url"); text != "" {
		settings = append(settings, [2]string{"URL", text})
	}
	settings = append(settings, [2]string{"Signing token (shown once)", token})
	if items, ok := setup["enabled_triggers"].([]any); ok {
		triggers := []string{}
		for _, item := range items {
			triggers = append(triggers, pythonValue(item))
		}
		settings = append(settings, [2]string{"Enabled triggers", strings.Join(triggers, ", ")})
	}
	for _, p := range [][2]string{{"SSL verification", "ssl_verification"}, {"Unlisted triggers", "unlisted_triggers_enabled"}} {
		if value, ok := setup[p[1]].(bool); ok {
			settings = append(settings, [2]string{p[0], enabled(value)})
		}
	}
	if e := gitLabKeyValues(d, "", settings); e != nil {
		return "", e
	}
	steps := fieldText(setup, prefix+"instructions")
	if steps == "" {
		steps = gitLabSigningSteps
	}
	if _, e := fmt.Fprintf(d.Out, "\n%s\n", output.MultilineText(steps)); e != nil {
		return "", e
	}
	notice := "Save the signing token now: Avrea cannot show it again.\n"
	if warning := fieldText(setup, prefix+"warning"); warning != "" {
		notice += output.MultilineText(warning) + "\n"
	}
	return notice, nil
}
func addGitLabInstallation(cmd *cobra.Command, d Dependencies, cfg config.Config, api *client.Client, org, group, selection string, ids []int, stdin bool, o jsonOptions) error {
	if strings.TrimSpace(group) == "" {
		return &ExitError{2, "Error: --group-full-path is required with --platform gitlab"}
	}
	if selection == "" {
		return &ExitError{2, "Error: --project-selection is required with --platform gitlab"}
	}
	incompatible := []string{}
	if value, _ := cmd.Flags().GetBool("no-browser"); value {
		incompatible = append(incompatible, "--no-browser")
	}
	if cmd.Flags().Changed("wait-seconds") {
		incompatible = append(incompatible, "--wait-seconds")
	}
	if len(incompatible) > 0 {
		return &ExitError{2, "Error: " + strings.Join(incompatible, ", ") + " cannot be used with --platform gitlab"}
	}
	body, e := gitLabSelection(selection, ids)
	if e != nil {
		return e
	}
	orgID, e := resolveOrg(cmd.Context(), d, cfg, api, org)
	if e != nil {
		return e
	}
	fields, e := gitLabWriteProjection(cmd, o)
	if e != nil {
		return e
	}
	token, e := gitLabSecret(cmd, d, stdin, "GitLab group access token", "GitLab access token input requires a hidden prompt or --access-token-stdin")
	if e != nil {
		return e
	}
	body["group_full_path"] = strings.TrimSpace(group)
	body["access_token"] = token
	row, e := gitLabWrite(cmd.Context(), api, http.MethodPost, "/orgs/"+url.PathEscape(orgID)+"/gitlab-installations", body)
	if e != nil {
		return gitLabAPIError(cfg, e, "register GitLab installation", "GitLab is not enabled for this organization.")
	}
	return gitLabWriteResult(cmd, d, row, fields, o, gitLabIssue{
		title: "GitLab installation configured", committed: "The GitLab installation was registered",
		absentTitle: "GitLab installation configured", absent: "The GitLab installation was registered, but Avrea returned no webhook signing token.",
		recovery: gitLabDoNotRepeat + " Find the installation ID with 'avr org install list'.", prefix: "signing_",
	})
}
func newGitLabSelection(d Dependencies) *cobra.Command {
	var org, id, selection string
	var ids []int
	var o jsonOptions
	c := &cobra.Command{Use: "set-selection", Short: "Replace a GitLab installation's project selection.", Args: cobra.NoArgs}
	orgFlag(c, &org)
	c.Flags().StringVar(&id, "installation-id", "", "GitLab installation ID.")
	c.Flags().StringVar(&selection, "project-selection", "", "Project selection mode.")
	c.Flags().Var(projectIDArray{&ids}, "project-id", "Project ID (repeatable).")
	o.flags(c)
	c.RunE = run(func(cmd *cobra.Command, _ []string) error {
		for _, flag := range []string{"installation-id", "project-selection"} {
			if !cmd.Flags().Changed(flag) {
				return &ExitError{2, "Error: Missing option '--" + flag + "'."}
			}
		}
		if e := validateGitLabSelectionArgs(selection, ids); e != nil {
			return e
		}
		if done, e := o.prepare(cmd, d, gitLabInstallationFields); done || e != nil {
			return e
		}
		cfg, _, api, e := d.load()
		if e != nil {
			return e
		}
		if e = authenticated(cfg); e != nil {
			return e
		}
		body, e := gitLabSelection(selection, ids)
		if e != nil {
			return e
		}
		orgID, e := resolveOrg(cmd.Context(), d, cfg, api, org)
		if e != nil {
			return e
		}
		row, e := gitLabWrite(cmd.Context(), api, http.MethodPatch, gitLabPath(orgID, id), body)
		if e != nil {
			return gitLabAPIError(cfg, e, "update GitLab project selection", gitLabNotEnabled)
		}
		if len(row) == 0 {
			return &ExitError{1, "Error: GitLab project selection update returned no installation details"}
		}
		if cmd.Flags().Changed("json") {
			return o.record(cmd, d, row, gitLabInstallationFields)
		}
		projects := []string{}
		items, _ := row["gitlab_project_ids"].([]any)
		for _, v := range items {
			projects = append(projects, pythonValue(v))
		}
		text := strings.Join(projects, ", ")
		if text == "" {
			text = "none"
		}
		return gitLabKeyValues(d, "GitLab project selection updated", [][2]string{{"Installation ID", pythonValue(row["installation_id"])}, {"GitLab group", pythonValue(row["gitlab_namespace_full_path"])}, {"Project selection", pythonValue(row["project_selection_mode"])}, {"Selected project count", pythonValue(row["selected_project_count"])}, {"GitLab project IDs", text}})
	})
	return c
}
func newGitLabRotate(d Dependencies) *cobra.Command {
	var org, id string
	var stdin bool
	var o jsonOptions
	c := &cobra.Command{Use: "rotate", Short: "Rotate a GitLab installation's access token.", Args: cobra.NoArgs}
	orgFlag(c, &org)
	c.Flags().StringVar(&id, "installation-id", "", "GitLab installation ID.")
	c.Flags().BoolVar(&stdin, "access-token-stdin", false, "Read the group access token from stdin.")
	o.flags(c)
	c.RunE = run(func(cmd *cobra.Command, _ []string) error {
		if !cmd.Flags().Changed("installation-id") {
			return &ExitError{2, "Error: Missing option '--installation-id'."}
		}
		if done, e := o.prepare(cmd, d, gitLabInstallationFields); done || e != nil {
			// Rotation used to require this field.
			if e != nil && slices.Contains(strings.FieldsFunc(o.fields, func(r rune) bool { return r == ',' || r == ' ' }), "webhook_setup") {
				return gitLabHint(e, gitLabRotateFields)
			}
			return e
		}
		cfg, api, orgID, e := organizationContext(cmd.Context(), d, org)
		if e != nil {
			return e
		}
		token, e := gitLabSecret(cmd, d, stdin, "GitLab group access token", "GitLab access token input requires a hidden prompt or --access-token-stdin")
		if e != nil {
			return e
		}
		row, e := gitLabWrite(cmd.Context(), api, http.MethodPost, gitLabPath(orgID, id)+"/credential-rotations", map[string]any{"access_token": token})
		if e != nil {
			return gitLabRotateError(cfg, e, "rotate the GitLab access token")
		}
		if len(row) == 0 {
			return &ExitError{1, "Error: The GitLab access token was rotated, but Avrea returned no installation details"}
		}
		// An API that still issues a signing token here has already counted it
		// toward the limit: show it rather than discard it. JSON output gains
		// webhook_setup, and a filter that drops the token fails the command.
		setup, _ := row["webhook_setup"].(map[string]any)
		issued := fieldText(setup, "signing_token") != ""
		unrequested := gitLabIssue{
			title: "GitLab access token rotated", committed: "The GitLab access token was rotated and Avrea also issued a webhook signing token",
			recovery: "To get another, " + gitLabNewSigningToken + ".", prefix: "signing_",
		}
		if cmd.Flags().Changed("json") {
			if !issued {
				return o.record(cmd, d, row, gitLabInstallationFields)
			}
			fields, e := output.Fields(o.fields, gitLabInstallationFields)
			if e != nil {
				return e
			}
			if e = gitLabWriteResult(cmd, d, row, append(fields, "webhook_setup"), o, unrequested); e == nil {
				_, _ = io.WriteString(d.Err, gitLabUnrequestedToken)
			}
			return e
		}
		if issued {
			return gitLabWriteResult(cmd, d, row, nil, o, unrequested)
		}
		return gitLabKeyValues(d, "GitLab access token rotated", [][2]string{{"Installation ID", pythonValue(row["installation_id"])}, {"GitLab group", pythonValue(row["gitlab_namespace_full_path"])}, {"Access token expires", pythonValue(row["access_token_expires_on"])}})
	})
	return c
}
func newGitLabSigningToken(d Dependencies) *cobra.Command {
	var org, id string
	var reset bool
	var o jsonOptions
	c := &cobra.Command{Use: "rotate-signing-token", Short: "Issue a new webhook signing token for a GitLab installation.", Args: cobra.NoArgs}
	orgFlag(c, &org)
	c.Flags().StringVar(&id, "installation-id", "", "GitLab installation ID.")
	c.Flags().BoolVar(&reset, "reset", false, "End every earlier signing token at once.")
	o.flags(c)
	c.RunE = run(func(cmd *cobra.Command, _ []string) error {
		if !cmd.Flags().Changed("installation-id") {
			return &ExitError{2, "Error: Missing option '--installation-id'."}
		}
		if done, e := o.prepare(cmd, d, gitLabWriteFields); done || e != nil {
			return e
		}
		cfg, api, orgID, e := organizationContext(cmd.Context(), d, org)
		if e != nil {
			return e
		}
		fields, e := gitLabWriteProjection(cmd, o)
		if e != nil {
			return e
		}
		path, action := "/webhook-signing-token-rotations", "issue a GitLab webhook signing token"
		issue := gitLabIssue{
			title: "GitLab webhook signing token issued", committed: "A new webhook signing token was issued",
			absentTitle: "GitLab installation", absent: "Avrea returned no webhook signing token.",
			recovery: "Run the command again to issue another.",
		}
		if reset {
			path, action = "/webhook-signing-token-resets", "reset GitLab webhook signing tokens"
			issue.title, issue.committed = "GitLab webhook signing tokens reset", "The webhook signing tokens were reset"
			issue.absent = "Avrea returned no webhook signing token; the reset may have taken effect."
			issue.recovery = "Run the command again without --reset to issue another."
		}
		row, e := gitLabWrite(cmd.Context(), api, http.MethodPost, gitLabPath(orgID, id)+path, nil)
		if e != nil {
			if reset {
				return gitLabResetError(cfg, e, action)
			}
			return gitLabIssueError(cfg, e, action)
		}
		return gitLabWriteResult(cmd, d, row, fields, o, issue)
	})
	return c
}
