package commands

import (
	"bytes"
	"context"
	"errors"
	"io"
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
		e := gitLabCommitted(cmd, d, row, []string{"installation_id", "webhook_setup"}, expression, "The GitLab installation was registered")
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
			[]string{"org", "install", "rotate", "--installation-id", "ins-fixture", "--access-token-stdin"},
			installation + "/credential-rotations",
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
		{"org", "install", "rotate", "--installation-id", "ins-fixture", "--access-token-stdin"},
		{"org", "install", "rotate", "--installation-id", "ins-fixture", "--access-token-stdin", "--json", "*"},
	} {
		d, out, stderr := gitLabSetupDeps(t, "/orgs/"+inspectionOrg+"/gitlab-installations/ins-fixture/credential-rotations", `{"url":"https://hooks.example.test/x","secret":"old-secret","signing_token":null}`)
		code := Execute(t.Context(), args, d)
		if code != 1 || !strings.Contains(out.String(), "ins-fixture") || !strings.Contains(stderr.String(), "avr org install rotate-signing-token") {
			t.Fatal(args, code, out, stderr)
		}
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
	e = gitLabCommitted(cmd, d, map[string]any{"webhook_setup": map[string]any{"signing_token": "recover-after-interrupt"}}, []string{"webhook_setup"}, ".", "The credentials were rotated")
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
