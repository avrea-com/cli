package commands

import (
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/avrea-com/cli/config"
)

func TestGitVersionAtLeast(t *testing.T) {
	for version, want := range map[string]bool{
		"2.30.9":                 false,
		"2.31.0":                 true,
		"2.39.5 (Apple Git-154)": true,
		"2.45.1.windows.1":       true,
		"3.0.0":                  true,
		"1.99.0":                 false,
		"":                       false,
		"unknown":                false,
	} {
		if got := gitVersionAtLeast(version, 2, 31); got != want {
			t.Errorf("%q: %v", version, got)
		}
	}
}

// fakeGit puts a git first on PATH that prints version and fails otherwise.
func fakeGit(t *testing.T, version string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("POSIX shell script as git")
	}
	dir := t.TempDir()
	script := "#!/bin/sh\nif [ \"$1\" = version ]; then echo 'git version " + version + "'; exit 0; fi\nexit 99\n"
	if err := os.WriteFile(filepath.Join(dir, "git"), []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
}

func TestRequireGitRefusesAnOldGit(t *testing.T) {
	fakeGit(t, "2.30.2")
	var exit *ExitError
	if err := requireGit(t.Context()); !errors.As(err, &exit) || exit.Code != 1 || !strings.Contains(exit.Message, "requires Git 2.31 or newer; found '2.30.2'") {
		t.Fatal(err)
	}
	fakeGit(t, "2.31.0")
	if err := requireGit(t.Context()); err != nil {
		t.Fatal(err)
	}
}

func TestCloneRefusesAnOldGitBeforeAskingForAMirror(t *testing.T) {
	d, _, stderr := testDeps(t)
	d.LoadConfig = func() (config.Config, error) {
		return config.Config{Host: "https://api.example.test", Token: "fixture"}, nil
	}
	d.HTTP = &http.Client{Transport: watchTransportFunc(func(r *http.Request) (*http.Response, error) {
		t.Errorf("unexpected request %s", r.URL)
		return nil, errors.New("unexpected request")
	})}
	fakeGit(t, "2.30.2")
	if code := Execute(t.Context(), []string{"repo", "clone", "acme/web"}, d); code != 1 || !strings.Contains(stderr.String(), "requires Git 2.31 or newer") {
		t.Fatal(code, stderr)
	}
}

func TestLocalRunRefusesAnOldGitBeforeCapturingASnapshot(t *testing.T) {
	t.Chdir(snapshotRepository(t))
	server := newLocalRunServer(t)
	d, _, stderr, pushes := localRunDeps(t, server)
	fakeGit(t, "2.30.2")
	code := Execute(t.Context(), []string{"workflow", "run", "ci.yml", "--local-changes"}, d)
	if code != exitSnapshotFailed || len(*pushes) != 0 || len(server.dispatches) != 0 || !strings.Contains(stderr.String(), "requires Git 2.31 or newer") {
		t.Fatalf("code %d pushes %d stderr %q", code, len(*pushes), stderr)
	}
}
