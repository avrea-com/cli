package commands

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/avrea-com/cli/client"
	"github.com/avrea-com/cli/config"
	"github.com/spf13/cobra"
)

func TestGitLabWriteDeadlineAndRecovery(t *testing.T) {
	transport := &http.Client{Timeout: time.Second, Transport: watchTransportFunc(func(r *http.Request) (*http.Response, error) {
		deadline, ok := r.Context().Deadline()
		if !ok || time.Until(deadline) < 65*time.Second {
			t.Fatalf("GitLab server deadline not allowed: %v", deadline)
		}
		return &http.Response{StatusCode: 200, Header: http.Header{}, Body: io.NopCloser(strings.NewReader("{}")), Request: r}, nil
	})}
	api := client.New(config.Config{Host: "https://api.example.test", Token: "fixture"}, transport, "fixture")
	if _, e := gitLabWrite(t.Context(), api, http.MethodPost, "/gitlab-fixture", map[string]any{"access_token": "private"}); e != nil {
		t.Fatal(e)
	}
	if api.HTTP.Timeout != time.Second || transport.Timeout != time.Second {
		t.Fatal("write changed caller timeout")
	}
	for _, expression := range []string{".installation_id", "error(.webhook_setup.signing_token)"} {
		d, out, stderr := testDeps(t)
		cmd := &cobra.Command{}
		cmd.SetContext(t.Context())
		row := map[string]any{"installation_id": "ins-fixture", "webhook_setup": map[string]any{"signing_token": "one-time-secret"}}
		e := gitLabCommitted(cmd, d, row, []string{"installation_id", "webhook_setup"}, expression, "The GitLab installation was registered", gitLabDoNotRepeat)
		if e == nil || !strings.Contains(out.String(), "one-time-secret") || strings.Contains(e.Error()+stderr.String(), "one-time-secret") {
			t.Fatalf("lost or leaked credential: %v %s %s", e, out, stderr)
		}
		if !strings.Contains(e.Error(), "rather than retrying") {
			t.Fatal(e)
		}
	}
}

func gitLabSetupDeps(t *testing.T, wantPath, setup string) (Dependencies, *bytes.Buffer, *bytes.Buffer) {
	d, out, stderr := testDeps(t)
	d.In = strings.NewReader("fixture-pat\n")
	d.LoadConfig = func() (config.Config, error) {
		return config.Config{Host: "https://api.example.test", Token: "fixture", Org: inspectionOrg}, nil
	}
	d.HTTP = &http.Client{Transport: watchTransportFunc(func(r *http.Request) (*http.Response, error) {
		if r.Method != http.MethodPost || r.URL.Path != wantPath {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL)
		}
		body := `{"installation_id":"ins-fixture","webhook_setup":` + setup + `}`
		return &http.Response{StatusCode: 201, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
	})}
	return d, out, stderr
}

func TestGitLabSetupPrintsSigningTokenAndSteps(t *testing.T) {
	installation := "/orgs/" + inspectionOrg + "/gitlab-installations/ins-fixture"
	for _, tc := range []struct {
		args  []string
		path  string
		setup string
	}{
		{
			[]string{"org", "install", "add", "--platform", "gitlab", "--group-full-path", "acme", "--project-selection", "all", "--access-token-stdin"},
			"/orgs/" + inspectionOrg + "/gitlab-installations",
			`{"url":"https://hooks.example.test/x","secret":"old-secret","secret_header":"X-Gitlab-Token","warning":"old-warning","signing_token":"whsec_fixture","signing_instructions":"paste-steps","signing_warning":"keep-it"}`,
		},
		{
			[]string{"org", "install", "rotate-signing-token", "--installation-id", "ins-fixture"},
			installation + "/webhook-signing-token-rotations",
			`{"url":"https://hooks.example.test/x","signing_token":"whsec_fixture","instructions":"paste-steps","warning":"keep-it"}`,
		},
		{
			[]string{"org", "install", "rotate-signing-token", "--installation-id", "ins-fixture", "--reset"},
			installation + "/webhook-signing-token-resets",
			`{"url":"https://hooks.example.test/x","signing_token":"whsec_fixture","instructions":"paste-steps","warning":"keep-it"}`,
		},
	} {
		d, out, stderr := gitLabSetupDeps(t, tc.path, tc.setup)
		if code := Execute(t.Context(), tc.args, d); code != 0 {
			t.Fatal(tc.args, code, stderr)
		}
		for _, want := range []string{"https://hooks.example.test/x", "whsec_fixture", "paste-steps"} {
			if !strings.Contains(out.String(), want) {
				t.Fatalf("%v: stdout lacks %q: %s", tc.args, want, out)
			}
		}
		if !strings.Contains(stderr.String(), "keep-it") {
			t.Fatal(tc.args, stderr)
		}
		for _, secret := range []string{"old-secret", "X-Gitlab-Token", "old-warning"} {
			if strings.Contains(out.String()+stderr.String(), secret) {
				t.Fatalf("%v: printed the secret token's %q", tc.args, secret)
			}
		}
	}
}

func TestGitLabSetupWithoutSigningTokenFailsWithRecovery(t *testing.T) {
	for _, args := range [][]string{
		{"org", "install", "add", "--platform", "gitlab", "--group-full-path", "acme", "--project-selection", "all", "--access-token-stdin"},
		{"org", "install", "add", "--platform", "gitlab", "--group-full-path", "acme", "--project-selection", "all", "--access-token-stdin", "--json", "*"},
	} {
		d, out, stderr := gitLabSetupDeps(t, "/orgs/"+inspectionOrg+"/gitlab-installations", `{"url":"https://hooks.example.test/x","secret":"old-secret","signing_token":null}`)
		code := Execute(t.Context(), args, d)
		if code != 1 || !strings.Contains(out.String(), "ins-fixture") || !strings.Contains(stderr.String(), "avr org install rotate-signing-token") {
			t.Fatal(args, code, out, stderr)
		}
	}
}

// Rotation replaces the access token only: its response carries no webhook setup.
func TestGitLabRotateReplacesAccessTokenOnly(t *testing.T) {
	for _, tc := range []struct {
		extra []string
		want  []string
	}{
		{nil, []string{"ins-fixture", "acme/platform", "2027-06-01"}},
		{[]string{"--json", "installation_id,access_token_expires_on"}, []string{`"ins-fixture"`, `"2027-06-01"`}},
	} {
		d, out, stderr := gitLabSetupDeps(t, "", "{}")
		var sent string
		d.HTTP = &http.Client{Transport: watchTransportFunc(func(r *http.Request) (*http.Response, error) {
			if r.Method != http.MethodPost || r.URL.Path != "/orgs/"+inspectionOrg+"/gitlab-installations/ins-fixture/credential-rotations" {
				t.Errorf("unexpected request: %s %s", r.Method, r.URL)
			}
			raw, _ := io.ReadAll(r.Body)
			sent = string(raw)
			body := `{"installation_id":"ins-fixture","gitlab_namespace_full_path":"acme/platform","access_token_expires_on":"2027-06-01"}`
			return &http.Response{StatusCode: 200, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
		})}
		args := append([]string{"org", "install", "rotate", "--installation-id", "ins-fixture", "--access-token-stdin"}, tc.extra...)
		if code := Execute(t.Context(), args, d); code != 0 {
			t.Fatal(args, code, stderr)
		}
		if !strings.Contains(sent, "fixture-pat") {
			t.Fatalf("%v: the new access token was not sent: %s", args, sent)
		}
		for _, want := range tc.want {
			if !strings.Contains(out.String(), want) {
				t.Fatalf("%v: stdout lacks %q: %s", args, want, out)
			}
		}
		if text := strings.ToLower(out.String() + stderr.String()); strings.Contains(text, "signing token") || strings.Contains(text, "fixture-pat") {
			t.Fatalf("%v: mentions a signing token or echoes the access token: %s %s", args, out, stderr)
		}
	}
	// webhook_setup is not a field of the rotation output.
	d, _, stderr := gitLabSetupDeps(t, "", "{}")
	args := []string{"org", "install", "rotate", "--installation-id", "ins-fixture", "--access-token-stdin", "--json", "webhook_setup"}
	if code := Execute(t.Context(), args, d); code == 0 || !strings.Contains(stderr.String(), "Unknown JSON field(s): webhook_setup") || !strings.Contains(stderr.String(), "Hint: 'avr org install rotate' replaces the access token only; to get a webhook signing token, run 'avr org install rotate-signing-token'.") {
		t.Fatal(args, code, stderr)
	}
}

// An API that still issues a signing token with each access token has counted
// it toward the limit, so the token is shown or its absence is reported.
func TestGitLabRotateKeepsAnUnrequestedSigningToken(t *testing.T) {
	path := "/orgs/" + inspectionOrg + "/gitlab-installations/ins-fixture/credential-rotations"
	setup := `{"url":"https://hooks.example.test/x","signing_token":"whsec_fixture","signing_instructions":"paste-steps"}`
	args := []string{"org", "install", "rotate", "--installation-id", "ins-fixture", "--access-token-stdin"}
	d, out, stderr := gitLabSetupDeps(t, path, setup)
	if code := Execute(t.Context(), args, d); code != 0 || !strings.Contains(out.String(), "GitLab access token rotated") || !strings.Contains(out.String(), "whsec_fixture") || !strings.Contains(out.String(), "paste-steps") {
		t.Fatal(code, out, stderr)
	}
	// JSON output gains webhook_setup, which the field list cannot name.
	for _, fields := range []string{"installation_id", "*"} {
		d, out, stderr = gitLabSetupDeps(t, path, setup)
		code := Execute(t.Context(), append(args, "--json", fields), d)
		if code != 0 || !strings.Contains(out.String(), `"installation_id": "ins-fixture"`) || !strings.Contains(out.String(), `"signing_token": "whsec_fixture"`) || strings.Contains(stderr.String(), "whsec_fixture") || !strings.Contains(stderr.String(), "Warning: Avrea also issued a webhook signing token") || !strings.Contains(stderr.String(), "webhook_setup carries it") {
			t.Fatal(fields, code, out, stderr)
		}
	}
	// A filter that drops the token fails, and stdout still carries it.
	d, out, stderr = gitLabSetupDeps(t, path, setup)
	code := Execute(t.Context(), append(args, "--json", "installation_id", "--jq", ".installation_id"), d)
	if code != 1 || !strings.Contains(out.String(), "whsec_fixture") || strings.Contains(stderr.String(), "whsec_fixture") || !strings.Contains(stderr.String(), "also issued a webhook signing token") || !strings.Contains(stderr.String(), tokenFilterRetain) {
		t.Fatal(code, out, stderr)
	}
	// With stdout closed the token is lost: exit 1 and name the way to get another.
	d, _, stderr = gitLabSetupDeps(t, path, setup)
	d.Out = tokenBrokenWriter{}
	code = Execute(t.Context(), append(args, "--json", "installation_id"), d)
	if code != 1 || !strings.Contains(stderr.String(), "the webhook signing token is lost") || !strings.Contains(stderr.String(), "avr org install rotate-signing-token") || strings.Contains(stderr.String(), "whsec_fixture") {
		t.Fatal(code, stderr)
	}
	d, _, stderr = gitLabSetupDeps(t, "", "{}")
	d.HTTP = &http.Client{Transport: watchTransportFunc(func(r *http.Request) (*http.Response, error) {
		body := `{"detail":"Signing token limit reached; explicitly reset the signing tokens"}`
		return &http.Response{StatusCode: 409, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
	})}
	if code := Execute(t.Context(), args, d); code != 1 || !strings.Contains(stderr.String(), "avr org install rotate-signing-token --reset") {
		t.Fatal(code, stderr)
	}
	// Any other conflict is not about signing tokens.
	d, _, stderr = gitLabSetupDeps(t, "", "{}")
	d.HTTP = &http.Client{Transport: watchTransportFunc(func(r *http.Request) (*http.Response, error) {
		body := `{"detail":"Installation is disconnected"}`
		return &http.Response{StatusCode: 409, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
	})}
	if code := Execute(t.Context(), args, d); code != 1 || !strings.Contains(stderr.String(), "Installation is disconnected") || strings.Contains(stderr.String(), "rotate-signing-token") {
		t.Fatal(code, stderr)
	}
}

// A reset whose response was lost is refused when repeated: say how to go on.
func TestGitLabResetFailureNamesTheRunWithoutReset(t *testing.T) {
	args := []string{"org", "install", "rotate-signing-token", "--installation-id", "ins-fixture", "--reset"}
	for _, tc := range []struct {
		respond func(*http.Request) (*http.Response, error)
		want    []string
	}{
		{func(r *http.Request) (*http.Response, error) {
			body := `{"detail":"Signing tokens can only be reset at the limit"}`
			return &http.Response{StatusCode: 409, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
		}, []string{"only be reset at the limit", "Hint: if an earlier reset may have taken effect, run the command again without --reset"}},
		{func(*http.Request) (*http.Response, error) { return nil, errors.New("private transport details") },
			[]string{"while trying to reset GitLab webhook signing tokens", "The reset may have taken effect", "without --reset"}},
		{func(r *http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: 502, Header: http.Header{}, Body: io.NopCloser(strings.NewReader("bad gateway")), Request: r}, nil
		}, []string{"HTTP 502", "The reset may have taken effect", "without --reset"}},
		{func(r *http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: 200, Header: http.Header{}, Body: io.NopCloser(strings.NewReader("[]")), Request: r}, nil
		}, []string{"unexpected API response", "The reset may have taken effect", "without --reset"}},
	} {
		d, _, stderr := gitLabSetupDeps(t, "", "{}")
		d.HTTP = &http.Client{Transport: watchTransportFunc(tc.respond)}
		code := Execute(t.Context(), args, d)
		for _, want := range tc.want {
			if code != 1 || !strings.Contains(stderr.String(), want) {
				t.Fatalf("code %d, stderr lacks %q: %s", code, want, stderr)
			}
		}
		if strings.Contains(stderr.String(), "private transport details") {
			t.Fatal(stderr)
		}
	}
	// Interrupted after the request may have been sent.
	d, _, stderr := gitLabSetupDeps(t, "", "{}")
	ctx, cancel := context.WithCancel(t.Context())
	d.HTTP = &http.Client{Transport: watchTransportFunc(func(*http.Request) (*http.Response, error) {
		cancel()
		return nil, context.Canceled
	})}
	if code := Execute(ctx, args, d); code != 130 || !strings.Contains(stderr.String(), "The reset may have taken effect") {
		t.Fatal(code, stderr)
	}
	// A refusal, or a connection that was never made, leaves the tokens as they were.
	for _, respond := range []func(*http.Request) (*http.Response, error){
		func(*http.Request) (*http.Response, error) {
			return nil, &net.OpError{Op: "dial", Net: "tcp", Err: errors.New("connection refused")}
		},
		func(r *http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: 404, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(`{"detail":"Installation not found"}`)), Request: r}, nil
		},
	} {
		d, _, stderr := gitLabSetupDeps(t, "", "{}")
		d.HTTP = &http.Client{Transport: watchTransportFunc(respond)}
		if code := Execute(t.Context(), args, d); code != 1 || strings.Contains(stderr.String(), "may have taken effect") {
			t.Fatal(code, stderr)
		}
	}
}

func TestGitLabLostJSONOutputKeepsTheCommandsRecovery(t *testing.T) {
	for _, tc := range []struct {
		args []string
		path string
		want []string
		not  string
	}{
		{[]string{"org", "install", "add", "--platform", "gitlab", "--group-full-path", "acme", "--project-selection", "all", "--access-token-stdin", "--json", "*"},
			"/orgs/" + inspectionOrg + "/gitlab-installations", []string{"Do not repeat the request", "avr org install list"}, "Run the command again"},
		{[]string{"org", "install", "rotate-signing-token", "--installation-id", "ins-fixture", "--json", "*"},
			"/orgs/" + inspectionOrg + "/gitlab-installations/ins-fixture/webhook-signing-token-rotations", []string{"Run the command again to issue another."}, "Do not repeat"},
	} {
		d, _, stderr := gitLabSetupDeps(t, tc.path, `{"signing_token":"lost-secret"}`)
		d.Out = tokenBrokenWriter{}
		code := Execute(t.Context(), tc.args, d)
		message := stderr.String()
		if code != 1 || !strings.Contains(message, "the webhook signing token is lost") || strings.Contains(message, "lost-secret") || strings.Contains(message, tc.not) {
			t.Fatal(tc.args, code, message)
		}
		for _, want := range tc.want {
			if !strings.Contains(message, want) {
				t.Fatalf("%v: stderr lacks %q: %s", tc.args, want, message)
			}
		}
	}
}

func TestGitLabSigningTokenOutputNamesTheAccessTokenExpiry(t *testing.T) {
	d, out, stderr := gitLabSetupDeps(t, "", "{}")
	d.HTTP = &http.Client{Transport: watchTransportFunc(func(r *http.Request) (*http.Response, error) {
		body := `{"installation_id":"ins-fixture","access_token_expires_on":"2027-06-01","webhook_setup":{"signing_token":"whsec_fixture"}}`
		return &http.Response{StatusCode: 200, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
	})}
	args := []string{"org", "install", "rotate-signing-token", "--installation-id", "ins-fixture"}
	if code := Execute(t.Context(), args, d); code != 0 || !strings.Contains(out.String(), "Access token expires") || !strings.Contains(out.String(), "2027-06-01") {
		t.Fatal(code, out, stderr)
	}
	// The API reports when GitLab last sent the legacy secret token.
	d, out, stderr = gitLabSetupDeps(t, "", "{}")
	if code := Execute(t.Context(), append(args, "--json", "?"), d); code != 0 || !strings.Contains(out.String(), "webhook_last_secret_token_at") {
		t.Fatal(code, out, stderr)
	}
}

// A value the response does not carry is not printed as a setting to apply.
func TestGitLabSetupOmitsSettingsTheResponseLacks(t *testing.T) {
	path := "/orgs/" + inspectionOrg + "/gitlab-installations/ins-fixture/webhook-signing-token-rotations"
	args := []string{"org", "install", "rotate-signing-token", "--installation-id", "ins-fixture"}
	d, out, stderr := gitLabSetupDeps(t, path, `{"signing_token":"whsec_fixture"}`)
	if code := Execute(t.Context(), args, d); code != 0 || !strings.Contains(out.String(), "whsec_fixture") {
		t.Fatal(code, out, stderr)
	}
	for _, absent := range []string{"None", "disabled", "URL", "Enabled triggers", "SSL verification", "Unlisted triggers", "Access token expires", "Project selection", "Selected project count"} {
		if strings.Contains(out.String(), absent) {
			t.Fatalf("stdout prints %q for a value the response lacks: %s", absent, out)
		}
	}
	d, out, stderr = gitLabSetupDeps(t, path, `{"url":"https://hooks.example.test/x","signing_token":"whsec_fixture","enabled_triggers":["push_events","job_events"],"ssl_verification":true,"unlisted_triggers_enabled":false}`)
	if code := Execute(t.Context(), args, d); code != 0 {
		t.Fatal(code, out, stderr)
	}
	for _, want := range []string{"https://hooks.example.test/x", "push_events, job_events", "SSL verification", "enabled", "Unlisted triggers", "disabled"} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("stdout lacks %q: %s", want, out)
		}
	}
}

// Each command reads its own steps and warning: a registration's unprefixed
// ones belong to the secret token.
func TestGitLabSetupReadsOnlyItsOwnStepsAndWarning(t *testing.T) {
	installation := "/orgs/" + inspectionOrg + "/gitlab-installations/ins-fixture"
	for _, tc := range []struct {
		args  []string
		path  string
		setup string
	}{
		{[]string{"org", "install", "add", "--platform", "gitlab", "--group-full-path", "acme", "--project-selection", "all", "--access-token-stdin"},
			"/orgs/" + inspectionOrg + "/gitlab-installations",
			`{"secret":"old-secret","warning":"other-warning","instructions":"other-steps","signing_token":"whsec_fixture","signing_instructions":null,"signing_warning":""}`},
		{[]string{"org", "install", "rotate-signing-token", "--installation-id", "ins-fixture"},
			installation + "/webhook-signing-token-rotations",
			`{"signing_token":"whsec_fixture","signing_instructions":"other-steps","signing_warning":"other-warning"}`},
	} {
		d, out, stderr := gitLabSetupDeps(t, tc.path, tc.setup)
		code := Execute(t.Context(), tc.args, d)
		if code != 0 || !strings.Contains(out.String(), "whsec_fixture") || !strings.Contains(out.String(), gitLabSigningSteps) || !strings.Contains(stderr.String(), "Save the signing token now") {
			t.Fatal(tc.args, code, out, stderr)
		}
		if text := out.String() + stderr.String(); strings.Contains(text, "other-steps") || strings.Contains(text, "other-warning") {
			t.Fatalf("%v: printed another credential's steps or warning: %s", tc.args, text)
		}
	}
}

// A response without a signing token is not reported as an issued or lost one.
func TestGitLabSigningTokenAbsentIsNotReportedIssued(t *testing.T) {
	installation := "/orgs/" + inspectionOrg + "/gitlab-installations/ins-fixture"
	for _, tc := range []struct {
		extra []string
		path  string
		want  string
	}{
		{nil, "/webhook-signing-token-rotations", "Error: Avrea returned no webhook signing token. Run the command again to issue another."},
		{[]string{"--json", "*"}, "/webhook-signing-token-rotations", "Error: Avrea returned no webhook signing token. Run the command again to issue another."},
		{[]string{"--reset"}, "/webhook-signing-token-resets", "Error: Avrea returned no webhook signing token; the reset may have taken effect. Run the command again without --reset to issue another."},
	} {
		args := append([]string{"org", "install", "rotate-signing-token", "--installation-id", "ins-fixture"}, tc.extra...)
		for _, broken := range []bool{false, true} {
			d, out, stderr := gitLabSetupDeps(t, installation+tc.path, `{"url":"https://hooks.example.test/x"}`)
			if broken {
				d.Out = tokenBrokenWriter{}
			}
			code := Execute(t.Context(), args, d)
			text := out.String() + stderr.String()
			if code != 1 || !strings.Contains(stderr.String(), tc.want) || (!broken && !strings.Contains(out.String(), "ins-fixture")) {
				t.Fatal(args, broken, code, out, stderr)
			}
			for _, wrong := range []string{"was issued", "were reset", "token issued", "tokens reset", "lost", "exact settings"} {
				if strings.Contains(text, wrong) {
					t.Fatalf("%v: reports %q without a token: %s", args, wrong, text)
				}
			}
		}
	}
}

func TestGitLabSigningTokenLimitNamesReset(t *testing.T) {
	for _, tc := range []struct {
		args []string
		hint bool
	}{
		{[]string{"org", "install", "rotate-signing-token", "--installation-id", "ins-fixture"}, true},
		{[]string{"org", "install", "rotate-signing-token", "--installation-id", "ins-fixture", "--reset"}, false},
	} {
		d, _, stderr := gitLabSetupDeps(t, "", "{}")
		d.HTTP = &http.Client{Transport: watchTransportFunc(func(r *http.Request) (*http.Response, error) {
			body := `{"detail":"Signing token limit reached; explicitly reset the signing tokens"}`
			return &http.Response{StatusCode: 409, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
		})}
		code := Execute(t.Context(), tc.args, d)
		if code != 1 || !strings.Contains(stderr.String(), "Signing token limit reached") || tc.hint != strings.Contains(stderr.String(), "Hint: if the signing token limit was reached, run 'avr org install rotate-signing-token --reset'.") {
			t.Fatal(tc.args, code, stderr)
		}
	}
}

func TestGitLabSetupKeepsStepLinesAndSurvivesClosedStderr(t *testing.T) {
	args := []string{"org", "install", "rotate-signing-token", "--installation-id", "ins-fixture"}
	path := "/orgs/" + inspectionOrg + "/gitlab-installations/ins-fixture/webhook-signing-token-rotations"
	setup := `{"url":"https://hooks.example.test/x","signing_token":"whsec_fixture","instructions":"first step\nsecond\u001b step","warning":"keep-it\nsafe"}`
	d, out, stderr := gitLabSetupDeps(t, path, setup)
	if code := Execute(t.Context(), args, d); code != 0 || !strings.Contains(out.String(), "first step\nsecond\\u001b step") || !strings.Contains(stderr.String(), "keep-it\nsafe") {
		t.Fatal(code, out, stderr)
	}
	d, out, _ = gitLabSetupDeps(t, path, setup)
	d.Err = tokenBrokenWriter{}
	if code := Execute(t.Context(), args, d); code != 0 || !strings.Contains(out.String(), "whsec_fixture") {
		t.Fatal("a closed stderr reported the printed token lost", code, out)
	}
}

func TestGitLabProjectIDFlagsRejectCommaBeforeAPI(t *testing.T) {
	for _, args := range [][]string{
		{"org", "install", "add", "--platform", "gitlab", "--group-full-path", "acme", "--project-selection", "selected", "--project-id", "1,2"},
		{"org", "install", "set-selection", "--installation-id", "ins-fixture", "--project-selection", "selected", "--project-id", "1,2"},
	} {
		d, _, stderr := testDeps(t)
		d.LoadConfig = func() (config.Config, error) {
			t.Fatal("invalid IDs reached configuration/API")
			return config.Config{}, nil
		}
		if code := Execute(t.Context(), args, d); code != 2 || !strings.Contains(stderr.String(), "project-id") {
			t.Fatal(code, stderr)
		}
	}
}
func TestGitLabCreatedRunnerUncertainAndRejected(t *testing.T) {
	for _, status := range []int{403, 422, 503} {
		err := gitLabRunnerPutError(&client.HTTPError{Status: status, Detail: "fixture denied"}, "42", "small")
		if !strings.Contains(err.Error(), "42") {
			t.Fatal("missing recovery ID", err)
		}
		if status >= 500 && !strings.Contains(err.Error(), "could not be confirmed") {
			t.Fatal(err)
		}
		if status < 500 && !strings.Contains(err.Error(), "not configured in Avrea") {
			t.Fatal(err)
		}
	}
}
func TestGitLabSecretRefusesAvreaCredentials(t *testing.T) {
	for _, value := range []string{"avk_key", "avs_personal", "avt_service", "avo_operator"} {
		d, _, _ := testDeps(t)
		d.In = strings.NewReader(value + "\n")
		cmd := &cobra.Command{}
		cmd.SetContext(t.Context())
		secret, e := gitLabSecret(cmd, d, true, "GitLab token", "fixture")
		var exit *ExitError
		if secret != "" || !errors.As(e, &exit) || exit.Code != 2 || !strings.Contains(exit.Message, "looks like an Avrea credential") || strings.Contains(exit.Message, value) {
			t.Fatal(value, secret, e)
		}
	}
}
func TestGitLabSecretReadsOnlyFirstLineAndNeverEchoes(t *testing.T) {
	d, out, stderr := testDeps(t)
	d.In = strings.NewReader("  first-secret  \nsecond-secret\n")
	cmd := &cobra.Command{}
	cmd.SetContext(t.Context())
	secret, e := gitLabSecret(cmd, d, true, "GitLab token", "fixture")
	if e != nil || secret != "first-secret" || out.Len() != 0 || stderr.Len() != 0 {
		t.Fatalf("secret read failed %v", e)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	cmd.SetContext(ctx)
	d.Out = &bytes.Buffer{}
	e = gitLabCommitted(cmd, d, map[string]any{"webhook_setup": map[string]any{"signing_token": "recover-after-interrupt"}}, []string{"webhook_setup"}, ".", "The credentials were rotated", gitLabDoNotRepeat)
	if e == nil || !strings.Contains(d.Out.(*bytes.Buffer).String(), "recover-after-interrupt") {
		t.Fatal("interrupt lost secret", e)
	}
	if !errors.Is(ctx.Err(), context.Canceled) {
		t.Fatal(ctx.Err())
	}
}

func TestInstallationReadTransportErrorNamesAction(t *testing.T) {
	d, _, stderr := testDeps(t)
	d.LoadConfig = func() (config.Config, error) {
		return config.Config{Host: "https://api.example.test", Token: "fixture"}, nil
	}
	d.HTTP = &http.Client{Transport: watchTransportFunc(func(*http.Request) (*http.Response, error) { return nil, errors.New("private transport details") })}
	code := Execute(t.Context(), []string{"org", "install", "list"}, d)
	if code != 1 || stderr.String() != "Error: Could not reach Avrea while trying to fetch installations. Try again shortly.\n" {
		t.Fatal(code, stderr)
	}
}
