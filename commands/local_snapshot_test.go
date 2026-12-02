package commands

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

// isolateGit keeps the user's and the system's git configuration out of a
// test.
func isolateGit(t *testing.T) {
	t.Helper()
	global := filepath.Join(t.TempDir(), "gitconfig")
	if err := os.WriteFile(global, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GIT_CONFIG_GLOBAL", global)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	for _, key := range []string{"GIT_DIR", "GIT_WORK_TREE", "GIT_INDEX_FILE", "GIT_OBJECT_DIRECTORY", "GIT_ALTERNATE_OBJECT_DIRECTORIES"} {
		t.Setenv(key, "")
		_ = os.Unsetenv(key)
	}
}

func gitIn(t *testing.T, dir string, args ...string) string {
	t.Helper()
	command := exec.CommandContext(t.Context(), "git", append([]string{"-C", dir}, args...)...)
	command.Env = append(os.Environ(), "GIT_AUTHOR_DATE=@1700000000 +0200", "GIT_COMMITTER_DATE=@1700000100 +0200")
	out, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSuffix(string(out), "\n")
}

func writeFile(t *testing.T, dir, name, content string) {
	t.Helper()
	path := filepath.Join(dir, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

// snapshotRepository is a repository with one commit on main and every kind
// of local change: modified, staged, staged then modified again, deleted,
// removed from the index, staged but never committed, untracked and ignored.
func snapshotRepository(t *testing.T) string {
	t.Helper()
	isolateGit(t)
	dir := t.TempDir()
	gitIn(t, dir, "init", "-q", "-b", "main")
	gitIn(t, dir, "config", "user.name", "Fixture")
	gitIn(t, dir, "config", "user.email", "fixture@example.test")
	for _, name := range []string{"modified.txt", "staged.txt", "restaged.txt", "deleted.txt", "removed.txt", "same.txt"} {
		writeFile(t, dir, name, name+" at HEAD\n")
	}
	writeFile(t, dir, ".gitignore", "*.log\n")
	writeFile(t, dir, ".avrea/workflows/ci.yml", "on: push\n")
	gitIn(t, dir, "add", ".")
	gitIn(t, dir, "commit", "-q", "-m", "initial")
	writeFile(t, dir, "modified.txt", "modified in the working tree\n")
	writeFile(t, dir, "staged.txt", "staged\n")
	gitIn(t, dir, "add", "staged.txt")
	writeFile(t, dir, "restaged.txt", "staged first\n")
	gitIn(t, dir, "add", "restaged.txt")
	writeFile(t, dir, "restaged.txt", "then changed again\n")
	if err := os.Remove(filepath.Join(dir, "deleted.txt")); err != nil {
		t.Fatal(err)
	}
	gitIn(t, dir, "rm", "-q", "removed.txt")
	writeFile(t, dir, "new.txt", "staged, never committed\n")
	gitIn(t, dir, "add", "new.txt")
	writeFile(t, dir, "untracked.txt", "untracked\n")
	writeFile(t, dir, "nested/untracked.txt", "untracked in a directory\n")
	writeFile(t, dir, "build.log", "ignored\n")
	return dir
}

// repositoryState is what a snapshot must leave untouched.
func repositoryState(t *testing.T, dir string) string {
	t.Helper()
	index, err := os.ReadFile(filepath.Join(dir, ".git", "index"))
	if err != nil {
		t.Fatal(err)
	}
	return gitIn(t, dir, "--no-optional-locks", "status", "--porcelain=v2", "--branch", "--untracked-files=all") + "\x00" +
		string(index) + "\x00" + gitIn(t, dir, "for-each-ref") + "\x00" + gitIn(t, dir, "rev-parse", "HEAD") + "\x00" + gitIn(t, dir, "symbolic-ref", "-q", "HEAD")
}

func snapshotFiles(t *testing.T, s *localSnapshot) map[string]string {
	t.Helper()
	files := map[string]string{}
	listing, err := runSnapshotGit(t.Context(), s.toplevel, s.env, nil, "ls-tree", "-r", "-z", "--name-only", s.commit)
	if err != nil {
		t.Fatal(err)
	}
	for name := range strings.SplitSeq(listing, "\x00") {
		if name == "" {
			continue
		}
		content, err := runSnapshotGit(t.Context(), s.toplevel, s.env, nil, "cat-file", "blob", s.commit+":"+name)
		if err != nil {
			t.Fatal(err)
		}
		files[name] = content
	}
	return files
}

func capture(t *testing.T, dir string, options snapshotOptions) *localSnapshot {
	t.Helper()
	snapshot, err := captureSnapshot(t.Context(), dir, options)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = snapshot.Close() })
	return snapshot
}

func TestSnapshotLeavesTheRepositoryUntouched(t *testing.T) {
	dir := snapshotRepository(t)
	for _, level := range []snapshotLevel{snapshotHead, snapshotChanges, snapshotUntracked} {
		before := repositoryState(t, dir)
		snapshot := capture(t, dir, snapshotOptions{level: level})
		if after := repositoryState(t, dir); after != before {
			t.Fatalf("%s changed the repository:\n%q\n%q", level, before, after)
		}
		// The snapshot's objects stay out of the repository's object database.
		if err := exec.CommandContext(t.Context(), "git", "-C", dir, "cat-file", "-e", snapshot.commit).Run(); err == nil {
			t.Fatalf("%s wrote %s into the repository", level, snapshot.commit)
		}
		if err := snapshot.Close(); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(snapshot.dir); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("%s left %s behind", level, snapshot.dir)
		}
	}
}

func TestSnapshotOfLocalChangesHoldsTheWorkingTree(t *testing.T) {
	dir := snapshotRepository(t)
	snapshot := capture(t, dir, snapshotOptions{level: snapshotChanges})
	want := map[string]string{
		".gitignore":              "*.log",
		".avrea/workflows/ci.yml": "on: push",
		"modified.txt":            "modified in the working tree",
		"staged.txt":              "staged",
		"restaged.txt":            "then changed again",
		"same.txt":                "same.txt at HEAD",
		"new.txt":                 "staged, never committed",
	}
	got := snapshotFiles(t, snapshot)
	for name, content := range want {
		if got[name] != content {
			t.Errorf("%s: %q", name, got[name])
		}
	}
	if len(got) != len(want) {
		t.Errorf("unexpected files: %v", got)
	}
	if len(snapshot.included) != 0 || !slices.Equal(snapshot.skipped, []string{"nested/untracked.txt", "untracked.txt"}) {
		t.Fatalf("included %v skipped %v", snapshot.included, snapshot.skipped)
	}
}

// A file rewritten in the second its index entry was written has the same
// stat as the entry; git re-reads it only while the index is not older.
func TestSnapshotReadsAFileRewrittenWhenTheIndexWasWritten(t *testing.T) {
	dir := snapshotRepository(t)
	// The rewrite changes the ctime; only the mtime may decide.
	gitIn(t, dir, "config", "core.trustctime", "false")
	second := time.Unix(1700000200, 0)
	backdate := func(name string) {
		t.Helper()
		if err := os.Chtimes(filepath.Join(dir, name), second, second); err != nil {
			t.Fatal(err)
		}
	}
	// The index entry caches the backdated stat, and the rewrite keeps it.
	writeFile(t, dir, "same.txt", "bbbb\n")
	backdate("same.txt")
	gitIn(t, dir, "add", "same.txt")
	writeFile(t, dir, "same.txt", "cccc\n")
	backdate("same.txt")
	backdate(filepath.Join(".git", "index"))
	snapshot := capture(t, dir, snapshotOptions{level: snapshotChanges})
	if got := snapshotFiles(t, snapshot)["same.txt"]; got != "cccc" {
		t.Fatalf("same.txt: %q, want the working tree's", got)
	}
}

func TestSnapshotWithUntrackedFilesAddsThemButNeverIgnoredOnes(t *testing.T) {
	dir := snapshotRepository(t)
	snapshot := capture(t, dir, snapshotOptions{level: snapshotUntracked})
	got := snapshotFiles(t, snapshot)
	if got["untracked.txt"] != "untracked" || got["nested/untracked.txt"] != "untracked in a directory" || got["modified.txt"] != "modified in the working tree" {
		t.Fatal(got)
	}
	if _, ok := got["build.log"]; ok {
		t.Fatal("an ignored file is in the snapshot")
	}
	if !slices.Equal(snapshot.included, []string{"nested/untracked.txt", "untracked.txt"}) || len(snapshot.skipped) != 0 {
		t.Fatalf("included %v skipped %v", snapshot.included, snapshot.skipped)
	}
}

func TestSnapshotIsAReproducibleChildOfHead(t *testing.T) {
	dir := snapshotRepository(t)
	head := gitIn(t, dir, "rev-parse", "HEAD")
	for _, level := range []snapshotLevel{snapshotHead, snapshotChanges, snapshotUntracked} {
		first := capture(t, dir, snapshotOptions{level: level})
		second := capture(t, dir, snapshotOptions{level: level})
		if first.commit != second.commit || first.commit == head || first.head != head || first.branch != "main" {
			t.Fatalf("%s: %s then %s on %s", level, first.commit, second.commit, head)
		}
		parents, err := runSnapshotGit(t.Context(), dir, first.env, nil, "rev-list", "--parents", "-n", "1", first.commit)
		if err != nil || parents != first.commit+" "+head {
			t.Fatalf("%s: parents %q %v", level, parents, err)
		}
		// The dates are HEAD's, not the time of the snapshot.
		dates, err := runSnapshotGit(t.Context(), dir, first.env, nil, "show", "-s", "--format=%at %ct", first.commit)
		if err != nil || dates != "1700000000 1700000100" {
			t.Fatalf("%s: dates %q %v", level, dates, err)
		}
	}
	snapshot := capture(t, dir, snapshotOptions{level: snapshotHead})
	tree, err := runSnapshotGit(t.Context(), dir, snapshot.env, nil, "rev-parse", snapshot.commit+"^{tree}")
	if err != nil || tree != gitIn(t, dir, "rev-parse", "HEAD^{tree}") {
		t.Fatalf("tree %s %v", tree, err)
	}
}

func TestSnapshotWithoutChangesIsStillANewCommit(t *testing.T) {
	isolateGit(t)
	dir := t.TempDir()
	gitIn(t, dir, "init", "-q", "-b", "main")
	writeFile(t, dir, "file.txt", "content\n")
	gitIn(t, dir, "add", ".")
	gitIn(t, dir, "-c", "user.name=Fixture", "-c", "user.email=fixture@example.test", "commit", "-q", "-m", "initial")
	head := capture(t, dir, snapshotOptions{level: snapshotHead})
	changes := capture(t, dir, snapshotOptions{level: snapshotChanges})
	if head.commit != changes.commit || head.commit == head.head {
		t.Fatalf("head %s changes %s parent %s", head.commit, changes.commit, head.head)
	}
}

func TestSnapshotOnADetachedHeadHasNoBranch(t *testing.T) {
	dir := snapshotRepository(t)
	gitIn(t, dir, "checkout", "-q", "--detach")
	if snapshot := capture(t, dir, snapshotOptions{level: snapshotChanges}); snapshot.branch != "" {
		t.Fatal(snapshot.branch)
	}
}

func TestSnapshotNeedsAWorkingTreeWithACommit(t *testing.T) {
	isolateGit(t)
	empty := t.TempDir()
	gitIn(t, empty, "init", "-q")
	for _, dir := range []string{t.TempDir(), empty} {
		_, err := captureSnapshot(t.Context(), dir, snapshotOptions{level: snapshotChanges})
		var exit *ExitError
		if !errors.As(err, &exit) || exit.Code != exitSnapshotFailed {
			t.Fatalf("%s: %v", dir, err)
		}
	}
}

func TestLooksSecret(t *testing.T) {
	for name, secret := range map[string]bool{
		".env": true, "app/.env": true, ".env.local": true, ".env.production": true, ".ENV": true,
		".env.example": false, ".env.sample": false, ".env.template": false, ".env.local.example": false, ".env.dist": false,
		"server.pem": true, "tls.key": true, "cert.p12": true, "cert.pfx": true, "release.jks": true, "id_rsa": true, "keys/id_ed25519": true,
		"id_ed25519.pub": false, "credentials.json": true, ".npmrc": true, ".netrc": true, ".pypirc": true,
		"README.md": false, "monkey": false, "env.txt": false, "keyboard.go": false,
		"prod.env": true, "config/staging.env": true, "example.env": false, ".env-local": true, ".env-example": false,
		".envrc": true, ".docker/config.json": true, "home/.docker/config.json": true, "config.json": false, "docker/config.json": false,
		"terraform.tfvars": true, "prod.auto.tfvars": true, "terraform.tfvars.example": false, "terraform.tfstate": true,
		"terraform.tfstate.backup": true, "kubeconfig": true, ".vault-token": true, "environment.go": false,
	} {
		if looksSecret(name) != secret {
			t.Errorf("%s: want %v", name, secret)
		}
	}
}

func TestUntrackedSecretsAreRefusedUnlessAllowed(t *testing.T) {
	dir := snapshotRepository(t)
	writeFile(t, dir, ".env", "TOKEN=x\n")
	writeFile(t, dir, "config/.env.example", "TOKEN=\n")
	writeFile(t, dir, "deploy/server.pem", "key\n")
	_, err := captureSnapshot(t.Context(), dir, snapshotOptions{level: snapshotUntracked})
	var exit *ExitError
	if !errors.As(err, &exit) || exit.Code != exitSnapshotFailed || !strings.Contains(exit.Message, "  .env\n  deploy/server.pem\n") ||
		strings.Contains(exit.Message, "example") || !strings.Contains(exit.Message, "--allow-untracked-secrets") {
		t.Fatalf("%v", err)
	}
	snapshot := capture(t, dir, snapshotOptions{level: snapshotUntracked, allowSecrets: true})
	if !slices.Contains(snapshot.included, ".env") {
		t.Fatal(snapshot.included)
	}
	// Without --include-untracked nothing untracked is pushed, so nothing is refused.
	capture(t, dir, snapshotOptions{level: snapshotChanges})
}

func TestLargeUntrackedContentIsRefusedUnlessAllowed(t *testing.T) {
	dir := snapshotRepository(t)
	writeFile(t, dir, "small.bin", "small\n")
	for name, size := range map[string]int64{"big.bin": 40 << 20, "medium.bin": 11 << 20} {
		file, err := os.Create(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		if err = file.Truncate(size); err != nil {
			t.Fatal(err)
		}
		_ = file.Close()
	}
	_, err := captureSnapshot(t.Context(), dir, snapshotOptions{level: snapshotUntracked})
	var exit *ExitError
	if !errors.As(err, &exit) || exit.Code != exitSnapshotFailed || !strings.Contains(exit.Message, "  big.bin (40.0 MiB)\n  medium.bin (11.0 MiB)\n") ||
		!strings.Contains(exit.Message, "--allow-large-untracked") {
		t.Fatalf("%v", err)
	}
	snapshot := capture(t, dir, snapshotOptions{level: snapshotUntracked, allowLarge: true})
	if !slices.Contains(snapshot.included, "big.bin") {
		t.Fatal(snapshot.included)
	}
	if got, err := runSnapshotGit(t.Context(), dir, snapshot.env, nil, "cat-file", "-s", snapshot.commit+":big.bin"); err != nil || got != "41943040" {
		t.Fatal(got, err)
	}
}

func TestPathListCountsWhatItLeavesOut(t *testing.T) {
	got := pathList([]string{"a", "b\x1b[31m", "c"}, 2)
	if !strings.HasPrefix(got, "  a\n  b") || !strings.HasSuffix(got, "\n  ... and 1 more") || strings.ContainsRune(got, '\x1b') {
		t.Fatalf("%q", got)
	}
}

func TestAGitFailureNamesTheCommandPastItsOptions(t *testing.T) {
	for _, args := range [][]string{
		{"add", "--update"},
		{"-c", "core.splitIndex=false", "add", "--update"},
		{"-c", "core.splitIndex=false", "-c", "gc.auto=0", "add", "--update"},
	} {
		failure := &gitFailure{args: args, stderr: "error: external filter 'false' failed 1\n"}
		if got := failure.Error(); got != "git add: error: external filter 'false' failed 1" {
			t.Errorf("%v: %q", args, got)
		}
	}
}

func snapshotRefusal(t *testing.T, dir string, options snapshotOptions) string {
	t.Helper()
	snapshot, err := captureSnapshot(t.Context(), dir, options)
	if err == nil {
		_ = snapshot.Close()
		t.Fatalf("%s was not refused", options.level)
	}
	var exit *ExitError
	if !errors.As(err, &exit) || exit.Code != exitSnapshotFailed {
		t.Fatalf("%s: %v", options.level, err)
	}
	return exit.Message
}

// git sends a shallow clone's boundary with the push. A mirror that holds the
// history behind that boundary accepts it, as git receive-pack does.
func TestASnapshotOfAShallowClonePushesToAMirrorWithTheHistory(t *testing.T) {
	source := snapshotRepository(t)
	gitIn(t, source, "commit", "-q", "-m", "second")
	mirror := filepath.Join(t.TempDir(), "mirror.git")
	gitIn(t, t.TempDir(), "clone", "-q", "--bare", source, mirror)
	clone := filepath.Join(t.TempDir(), "clone")
	gitIn(t, t.TempDir(), "clone", "-q", "--depth", "1", "file://"+source, clone)
	if got := gitIn(t, clone, "rev-parse", "--is-shallow-repository"); got != "true" {
		t.Fatalf("the clone is not shallow: %q", got)
	}
	writeFile(t, clone, "same.txt", "changed in the shallow clone\n")
	d, _, _ := testDeps(t)
	d.RunTool = func(ctx context.Context, command ToolCommand) (ToolResult, error) {
		return executeTool(ctx, d, command)
	}
	for _, level := range []snapshotLevel{snapshotHead, snapshotChanges} {
		snapshot := capture(t, clone, snapshotOptions{level: level})
		ref := "refs/avrea/dirty/0000019a00000000-" + snapshot.commit
		if err := pushSnapshot(t.Context(), d, snapshot, ref, []pushTarget{{url: "file://" + mirror, token: "push.token"}}); err != nil {
			t.Fatalf("%s: %v", level, err)
		}
		if got := gitIn(t, mirror, "rev-parse", ref); got != snapshot.commit {
			t.Fatalf("%s: mirror has %s at %s", level, got, ref)
		}
	}
	if got := gitIn(t, mirror, "rev-parse", "--is-shallow-repository"); got != "false" {
		t.Fatalf("the push made the mirror shallow: %q", got)
	}
	gitIn(t, mirror, "fsck", "--no-progress", "--connectivity-only")
}

// A mirror without the history a shallow clone stops at refuses its push,
// and the failure says how to recover.
func TestAShallowSnapshotAMirrorCannotConnectSaysHowToRecover(t *testing.T) {
	source := snapshotRepository(t)
	gitIn(t, source, "commit", "-q", "-m", "second")
	mirror := filepath.Join(t.TempDir(), "mirror.git")
	gitIn(t, t.TempDir(), "init", "-q", "--bare", mirror)
	clone := filepath.Join(t.TempDir(), "clone")
	gitIn(t, t.TempDir(), "clone", "-q", "--depth", "1", "file://"+source, clone)
	d, _, _ := testDeps(t)
	d.RunTool = func(ctx context.Context, command ToolCommand) (ToolResult, error) {
		return executeTool(ctx, d, command)
	}
	snapshot := capture(t, clone, snapshotOptions{level: snapshotHead})
	ref := "refs/avrea/dirty/0000019a00000000-" + snapshot.commit
	err := pushSnapshot(t.Context(), d, snapshot, ref, []pushTarget{{url: "file://" + mirror, token: "push.token"}})
	var exit *ExitError
	if !errors.As(err, &exit) || exit.Code != exitPushFailed || !strings.Contains(exit.Message, "shallow update not allowed") || !strings.Contains(exit.Message, "git fetch --unshallow") {
		t.Fatalf("%v", err)
	}
	if refs := gitIn(t, mirror, "for-each-ref"); refs != "" {
		t.Fatalf("the mirror received %q", refs)
	}
}

func TestSnapshotWithChangedLFSFilesIsRefused(t *testing.T) {
	dir := snapshotRepository(t)
	// No LFS driver is configured, so git stores these files as they are.
	writeFile(t, dir, ".gitattributes", "*.bin filter=lfs diff=lfs merge=lfs -text\n")
	writeFile(t, dir, "model.bin", "at HEAD\n")
	gitIn(t, dir, "add", ".gitattributes", "model.bin")
	gitIn(t, dir, "commit", "-q", "-m", "lfs")
	// HEAD carries the pointers as pushed; only local changes are refused.
	capture(t, dir, snapshotOptions{level: snapshotHead})
	capture(t, dir, snapshotOptions{level: snapshotChanges})

	writeFile(t, dir, "model.bin", "changed\n")
	if message := snapshotRefusal(t, dir, snapshotOptions{level: snapshotChanges}); !strings.Contains(message, "Git LFS") || !strings.Contains(message, "  model.bin") {
		t.Fatalf("%q", message)
	}
	gitIn(t, dir, "checkout", "--", "model.bin")
	writeFile(t, dir, "weights.bin", "untracked\n")
	capture(t, dir, snapshotOptions{level: snapshotChanges})
	if message := snapshotRefusal(t, dir, snapshotOptions{level: snapshotUntracked}); !strings.Contains(message, "  weights.bin") || strings.Contains(message, "model.bin") {
		t.Fatalf("%q", message)
	}
}

func TestNestedRepositoriesAreReportedApartFromUntrackedFiles(t *testing.T) {
	dir := snapshotRepository(t)
	gitIn(t, dir, "init", "-q", filepath.Join(dir, "vendor", "lib"))
	writeFile(t, dir, "vendor/lib/file.txt", "belongs to the nested repository\n")
	for _, test := range []struct {
		level    snapshotLevel
		skipped  []string
		included []string
		report   string // what the run prints after the snapshot line
	}{
		{snapshotChanges, []string{"nested/untracked.txt", "untracked.txt"}, nil, "2 untracked files not included (use --include-untracked):\n  nested/untracked.txt\n  untracked.txt\n1 nested Git repository not included:\n  vendor/lib/\n"},
		{snapshotUntracked, nil, []string{"nested/untracked.txt", "untracked.txt"}, "1 nested Git repository not included:\n  vendor/lib/\n"},
	} {
		snapshot := capture(t, dir, snapshotOptions{level: test.level})
		if !slices.Equal(snapshot.skipped, test.skipped) || !slices.Equal(snapshot.included, test.included) || !slices.Equal(snapshot.nested, []string{"vendor/lib/"}) {
			t.Fatalf("%s: skipped %v included %v nested %v", test.level, snapshot.skipped, snapshot.included, snapshot.nested)
		}
		t.Chdir(dir)
		server := newLocalRunServer(t)
		d, _, stderr, _ := localRunDeps(t, server)
		args := []string{"workflow", "run", "ci.yml", "--local-changes"}
		if test.level == snapshotUntracked {
			args = append(args, "--include-untracked")
		}
		if code := Execute(t.Context(), args, d); code != 0 || !strings.Contains(stderr.String(), test.report) {
			t.Fatalf("%s: code %d stderr %q", test.level, code, stderr)
		}
		if _, ok := snapshotFiles(t, snapshot)["vendor/lib/file.txt"]; ok {
			t.Fatalf("%s holds the nested repository's file", test.level)
		}
	}
}

func TestSnapshotOfARepositoryWhosePathHoldsAColon(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows paths cannot hold ':'")
	}
	dir := filepath.Join(t.TempDir(), "pro:ject")
	if err := os.Rename(snapshotRepository(t), dir); err != nil {
		t.Fatal(err)
	}
	for _, level := range []snapshotLevel{snapshotHead, snapshotChanges} {
		snapshot := capture(t, dir, snapshotOptions{level: level})
		if got := snapshotFiles(t, snapshot)["same.txt"]; got != "same.txt at HEAD" {
			t.Fatalf("%s: same.txt %q", level, got)
		}
	}
}

// The push runs the real git with the command's arguments and the snapshot's
// temporary object store, so git must accept every flag and find every object.
func TestASnapshotPushReachesARepository(t *testing.T) {
	dir := snapshotRepository(t)
	before := repositoryState(t, dir)
	mirror := filepath.Join(t.TempDir(), "mirror.git")
	gitIn(t, t.TempDir(), "init", "-q", "--bare", mirror)
	snapshot := capture(t, dir, snapshotOptions{level: snapshotUntracked})
	d, _, _ := testDeps(t)
	d.RunTool = func(ctx context.Context, command ToolCommand) (ToolResult, error) {
		return executeTool(ctx, d, command)
	}
	ref := "refs/avrea/dirty/0000019a00000000-" + snapshot.commit
	if err := pushSnapshot(t.Context(), d, snapshot, ref, []pushTarget{{url: "file://" + mirror, token: "push.token"}}); err != nil {
		t.Fatal(err)
	}
	if got := gitIn(t, mirror, "rev-parse", ref); got != snapshot.commit {
		t.Fatalf("mirror has %s at %s", got, ref)
	}
	if got := gitIn(t, mirror, "show", snapshot.commit+":untracked.txt"); got != "untracked" {
		t.Fatalf("untracked.txt: %q", got)
	}
	gitIn(t, mirror, "fsck", "--no-progress", "--connectivity-only")
	if after := repositoryState(t, dir); after != before {
		t.Fatal("the push changed the repository")
	}
}
