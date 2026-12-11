package commands

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/avrea-com/cli/config"
)

var vmRefCommit = strings.Repeat("ab", 20)
var vmRefSHA256 = strings.Repeat("cd", 32)

// vm create sends --ref in the form the API stores for each ref it preloads.
func TestVMCreateSendsEachPreloadRefForm(t *testing.T) {
	for _, tc := range []struct{ ref, want string }{
		{"main", "main"},
		{"feature/x-1", "feature/x-1"},
		{"refs/heads/feature/x-1", "feature/x-1"},
		// Names git and the API accept that need more than [A-Za-z0-9._/-].
		{"dependabot/npm_and_yarn/@babel/core-7.22.5", "dependabot/npm_and_yarn/@babel/core-7.22.5"},
		{"fix+1", "fix+1"},
		{"refs/pull/12/head", "refs/pull/12/head"},
		{" refs/pull/1/head ", "refs/pull/1/head"},
		{strings.ToUpper(vmRefCommit), vmRefCommit},
		{vmRefCommit, vmRefCommit},
		{strings.ToUpper(vmRefSHA256), vmRefSHA256},
		{vmRefSHA256, vmRefSHA256},
		{"refs/heads/" + strings.ToUpper(vmRefSHA256), "refs/heads/" + strings.ToUpper(vmRefSHA256)},
		{strings.Repeat("A", 63), strings.Repeat("A", 63)},
		{strings.Repeat("A", 65), strings.Repeat("A", 65)},
	} {
		t.Run(tc.ref, func(t *testing.T) {
			d, _, stderr := testDeps(t)
			d.LoadConfig = func() (config.Config, error) {
				return config.Config{Host: "https://api.test", Token: "fixture", Org: inspectionOrg}, nil
			}
			sent := []any{}
			d.HTTP = &http.Client{Transport: watchTransportFunc(func(r *http.Request) (*http.Response, error) {
				var body map[string]any
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Fatal(err)
				}
				sent = append(sent, body["ref"])
				return &http.Response{StatusCode: 200, Header: http.Header{}, Request: r, Body: io.NopCloser(strings.NewReader(`{"data":{"vm":{"customer_vm_id":"cvm-fixture"},"password":null}}`))}, nil
			})}
			code := Execute(t.Context(), []string{"vm", "create", "--os", "linux", "--size", "2-vcpu", "--repo", "owner/repo", "--ref", tc.ref, "--json"}, d)
			if code != 0 || len(sent) != 1 || sent[0] != tc.want {
				t.Fatal(code, sent, stderr.String())
			}
		})
	}
}

// Refs the API does not preload fail locally, before any request.
func TestVMRefRefusesWhatTheAPIDoesNotPreload(t *testing.T) {
	for _, ref := range []string{
		"refs/tags/v1",
		"refs/pull/12/merge",
		"refs/pull/0/head",
		"refs/pull/12345678901/head",
		"refs/heads/" + vmRefCommit,
		"a..b",
		"a//b",
		"feat.lock",
		"a/.hidden",
		"trailing/",
		"trailing.",
		"a@{1}",
		"HEAD",
		"@",
		"with space",
		"feat\xff",
		"a\u202eb",
		"-main",
		"refs/heads/",
	} {
		for _, command := range [][]string{
			{"vm", "create", "--os", "linux", "--size", "2-vcpu", "--repo", "owner/repo", "--ref", ref},
			{"vm", "bootstrap", "cvm-fixture", "--repo", "https://example.test/owner/repo.git", "--ref", ref, "--print"},
		} {
			t.Run(command[1]+" "+ref, func(t *testing.T) {
				d, out, stderr := testDeps(t)
				d.HTTP = &http.Client{Transport: watchTransportFunc(func(r *http.Request) (*http.Response, error) {
					t.Fatal("sent a request")
					return nil, nil
				})}
				if code := Execute(t.Context(), command, d); code != 2 || !strings.Contains(stderr.String(), "is not a branch name, refs/pull/<number>/head or a full commit SHA") {
					t.Fatal(code, out.String(), stderr.String())
				}
			})
		}
	}
}

// The bootstrap repo step checks out each ref form from a real remote: a
// branch by name, and a pull request head or a commit only a pull request
// ref reaches, both detached. The second run takes the already-cloned path
// after the pull request gains a commit.
func TestBootstrapRepoStepChecksOutEachRefForm(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("VM bootstrap uses POSIX shells")
	}
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	for _, format := range []string{"sha1", "sha256"} {
		t.Run(format, func(t *testing.T) { testBootstrapRepoStep(t, format) })
	}
}

func testBootstrapRepoStep(t *testing.T, format string) {
	root := t.TempDir()
	gitEnv := append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1", "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.test", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.test")
	git := func(dir string, args ...string) string {
		t.Helper()
		cmd := exec.CommandContext(t.Context(), "git", append([]string{"-C", dir}, args...)...)
		cmd.Env = gitEnv
		raw, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatal(args, err, string(raw))
		}
		return strings.TrimSpace(string(raw))
	}
	work := filepath.Join(root, "work")
	if err := os.Mkdir(work, 0o755); err != nil {
		t.Fatal(err)
	}
	git(work, "init", "-q", "-b", "main", "--object-format="+format)
	// A directory named like a missing branch must not be checked out as a path.
	if err := os.MkdirAll(filepath.Join(work, "docs"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(work, "docs", "guide.md"), []byte("guide\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	git(work, "add", "docs")
	git(work, "commit", "-q", "-m", "base")
	git(work, "branch", "feature")
	git(work, "branch", "release")
	git(work, "checkout", "-q", "-b", "contribution")
	git(work, "commit", "-q", "--allow-empty", "-m", "pull request head")
	head := git(work, "rev-parse", "HEAD")
	git(work, "commit", "-q", "--allow-empty", "-m", "pull request update")
	update := git(work, "rev-parse", "HEAD")
	// A tag named like a branch must not win over the branch.
	git(work, "tag", "release", head)
	git(work, "checkout", "-q", "main")
	origin := filepath.Join(root, "repo.git")
	git(root, "clone", "-q", "--bare", work, origin)
	// Only refs/pull/7/head reaches the pull request's commits, as on GitHub.
	git(origin, "update-ref", "refs/pull/7/head", head)
	git(origin, "branch", "-D", "contribution")
	git(origin, "config", "uploadpack.allowReachableSHA1InWant", "true")
	base := git(origin, "rev-parse", "main")
	// The named branch and the bare object ID must select different commits.
	hexBranch := vmRefSHA256
	if format == "sha256" {
		hexBranch = head
	}
	git(origin, "update-ref", "refs/heads/"+hexBranch, base)
	// A guest whose git config renames the clone's remote.
	renamed := filepath.Join(root, "renamed-remote.gitconfig")
	if err := os.WriteFile(renamed, []byte("[clone]\n\tdefaultRemoteName = upstream\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		ref, config  string
		want, branch [2]string
	}{
		{ref: "", want: [2]string{base, base}, branch: [2]string{"main", "main"}},
		{ref: "feature", want: [2]string{base, base}, branch: [2]string{"feature", "feature"}},
		{ref: "release", want: [2]string{base, base}, branch: [2]string{"release", "release"}},
		{ref: "feature", config: renamed, want: [2]string{base, base}, branch: [2]string{"feature", "feature"}},
		{ref: "refs/pull/7/head", want: [2]string{head, update}},
		{ref: "refs/pull/7/head", config: renamed, want: [2]string{head, update}},
		{ref: head, want: [2]string{head, head}},
		{ref: "refs/heads/" + hexBranch, want: [2]string{base, base}, branch: [2]string{hexBranch, hexBranch}},
	} {
		t.Run("ref "+tc.ref+" "+filepath.Base(tc.config), func(t *testing.T) {
			git(origin, "update-ref", "refs/pull/7/head", head)
			home := t.TempDir()
			config := tc.config
			if config == "" {
				config = "/dev/null"
			}
			ref := tc.ref
			if ref != "" {
				var err error
				if ref, err = validateVMRef(ref); err != nil {
					t.Fatal(err)
				}
			}
			steps, err := bootstrapSteps(bootstrapOptions{repo: "file://" + origin, ref: ref}, bootstrapEnvironment{}, nil, "", nil)
			if err != nil || len(steps) != 1 {
				t.Fatal(err, len(steps))
			}
			dest := filepath.Join(home, "repo")
			for run := range 2 {
				if run == 1 {
					git(origin, "update-ref", "refs/pull/7/head", update)
					if tc.ref == head && format == "sha256" {
						git(dest, "update-ref", "refs/heads/"+head, base)
					}
				}
				cmd := exec.CommandContext(t.Context(), "bash", "-c", steps[0].script)
				cmd.Env = append(os.Environ(), "HOME="+home, "GIT_CONFIG_GLOBAL="+config, "GIT_CONFIG_NOSYSTEM=1")
				if raw, err := cmd.CombinedOutput(); err != nil {
					t.Fatal(run, err, string(raw))
				}
				if got := git(dest, "rev-parse", "HEAD"); got != tc.want[run] {
					t.Fatalf("run %d: HEAD %s; want %s", run, got, tc.want[run])
				}
				branch := ""
				if out, err := exec.CommandContext(t.Context(), "git", "-C", dest, "symbolic-ref", "-q", "HEAD").Output(); err == nil {
					branch = strings.TrimPrefix(strings.TrimSpace(string(out)), "refs/heads/")
				}
				if branch != tc.branch[run] {
					t.Fatalf("run %d: branch %q; want %q", run, branch, tc.branch[run])
				}
				if branch != "" {
					remote := "origin"
					if tc.config == renamed {
						remote = "upstream"
					}
					if upstream := git(dest, "rev-parse", "--symbolic-full-name", branch+"@{upstream}"); upstream != "refs/remotes/"+remote+"/"+branch {
						t.Fatalf("run %d: upstream %s", run, upstream)
					}
				}
			}
		})
	}

	// A tag object's ID peels to a different commit ID. A SHA-1 repository
	// can also advertise a branch named like a SHA-256 object.
	git(origin, "-c", "tag.gpgSign=false", "tag", "-a", "-m", "tag object", "annotated", head)
	invalidCommits := []string{git(origin, "rev-parse", "refs/tags/annotated")}
	if format == "sha1" {
		invalidCommits = append(invalidCommits, hexBranch)
	}
	for _, ref := range invalidCommits {
		t.Run("different commit "+ref, func(t *testing.T) {
			steps, err := bootstrapSteps(bootstrapOptions{repo: "file://" + origin, ref: ref}, bootstrapEnvironment{}, nil, "", nil)
			if err != nil {
				t.Fatal(err)
			}
			cmd := exec.CommandContext(t.Context(), "bash", "-c", steps[0].script)
			cmd.Env = append(gitEnv, "HOME="+t.TempDir())
			raw, err := cmd.CombinedOutput()
			if err == nil || !strings.Contains(string(raw), "requested commit "+ref+" but fetched ") {
				t.Fatalf("expected a commit mismatch for %s: %v: %s", ref, err, raw)
			}
		})
	}

	// A fork whose feature branch is at another commit than --repo's.
	fork := filepath.Join(root, "fork.git")
	git(root, "clone", "-q", "--bare", origin, fork)
	git(fork, "update-ref", "refs/heads/feature", head)
	// A fork whose feature branch is at the same commit.
	mirror := filepath.Join(root, "mirror.git")
	git(root, "clone", "-q", "--bare", origin, mirror)

	// An existing clone gets the branch at --repo's commit, tracking the
	// remote that is --repo, or no remote when none is.
	for _, tc := range []struct {
		name     string
		clone    []string
		setup    func(dest string)
		upstream string
	}{
		{"remote spelled differently", []string{"clone", "-q", origin}, func(string) {}, "refs/remotes/origin/feature"},
		// A fork with the branch at the same commit, listed before origin.
		{"second remote", []string{"clone", "-q", "file://" + origin}, func(dest string) {
			git(dest, "remote", "add", "fork", mirror)
			git(dest, "fetch", "-q", "fork")
		}, "refs/remotes/origin/feature"},
		// The remote's fetch refspec covers only the default branch.
		{"single-branch clone", []string{"clone", "-q", "--single-branch", "file://" + origin}, func(string) {}, "refs/remotes/origin/feature"},
		{"only another fork", []string{"clone", "-q", fork}, func(string) {}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			home := t.TempDir()
			dest := filepath.Join(home, "repo")
			git(root, append(tc.clone, dest)...)
			tc.setup(dest)
			steps, err := bootstrapSteps(bootstrapOptions{repo: "file://" + origin, ref: "feature"}, bootstrapEnvironment{}, nil, "", nil)
			if err != nil || len(steps) != 1 {
				t.Fatal(err, len(steps))
			}
			cmd := exec.CommandContext(t.Context(), "bash", "-c", steps[0].script)
			cmd.Env = append(os.Environ(), "HOME="+home, "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1")
			if raw, err := cmd.CombinedOutput(); err != nil {
				t.Fatal(err, string(raw))
			}
			if got := git(dest, "symbolic-ref", "HEAD"); got != "refs/heads/feature" {
				t.Fatalf("HEAD %s", got)
			}
			if got := git(dest, "rev-parse", "HEAD"); got != base {
				t.Fatalf("feature at %s; want %s", got, base)
			}
			upstream := ""
			if out, err := exec.CommandContext(t.Context(), "git", "-C", dest, "rev-parse", "--symbolic-full-name", "feature@{upstream}").Output(); err == nil {
				upstream = strings.TrimSpace(string(out))
			}
			if upstream != tc.upstream {
				t.Fatalf("upstream %q; want %q", upstream, tc.upstream)
			}
		})
	}

	t.Run("missing branch", func(t *testing.T) {
		home := t.TempDir()
		steps, err := bootstrapSteps(bootstrapOptions{repo: "file://" + origin, ref: "docs"}, bootstrapEnvironment{}, nil, "", nil)
		if err != nil || len(steps) != 1 {
			t.Fatal(err, len(steps))
		}
		cmd := exec.CommandContext(t.Context(), "bash", "-c", steps[0].script)
		cmd.Env = append(os.Environ(), "HOME="+home, "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1")
		if raw, err := cmd.CombinedOutput(); err == nil || strings.Contains(string(raw), "repo ready") {
			t.Fatalf("succeeded without the branch: %s", raw)
		}
	})
}
