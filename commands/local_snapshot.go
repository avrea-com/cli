package commands

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/avrea-com/cli/output"
)

// snapshotLevel is how much local state a snapshot holds.
type snapshotLevel string

const (
	// snapshotHead is the tree of the HEAD commit.
	snapshotHead snapshotLevel = "head"
	// snapshotChanges adds staged and unstaged changes to tracked files.
	snapshotChanges snapshotLevel = "changes"
	// snapshotUntracked also adds files that are neither tracked nor ignored.
	snapshotUntracked snapshotLevel = "untracked"
)

// Exit codes of a run against local state. They are documented in the help
// of avr workflow run.
const (
	exitSnapshotFailed = 5
	exitPushFailed     = 6
	exitRunRefused     = 7
)

// untrackedSizeLimit bounds the untracked content a snapshot includes
// without --allow-large-untracked.
const untrackedSizeLimit = 50 << 20

// The snapshot commit's identity and message are fixed, and its dates are
// those of HEAD, so the same local state always gives the same commit.
const (
	snapshotAuthorName  = "avr snapshot"
	snapshotAuthorEmail = "snapshot@avr.invalid"
	snapshotMessage     = "Snapshot of local state"
)

type snapshotOptions struct {
	level        snapshotLevel
	allowSecrets bool
	allowLarge   bool
}

// localSnapshot is a commit of local state whose only parent is HEAD. Its
// objects live in a temporary object directory that borrows the repository's
// objects as an alternate, so neither the repository's object database, its
// index nor its refs change. env lets git see those objects.
type localSnapshot struct {
	level    snapshotLevel
	toplevel string
	head     string
	commit   string
	// branch is the checked-out branch, empty for a detached HEAD.
	branch string
	// included are the untracked files the snapshot holds; skipped are those
	// it leaves out. nested are nested repositories, which it never holds.
	included []string
	skipped  []string
	nested   []string
	dir      string
	env      []string
}

func (s *localSnapshot) Close() error {
	if s == nil || s.dir == "" {
		return nil
	}
	return os.RemoveAll(s.dir)
}

func snapshotFailure(message string) error {
	return &ExitError{exitSnapshotFailed, "Error: " + message}
}

// gitFailure describes a failed git command by the first line git printed.
type gitFailure struct {
	args   []string
	stderr string
	err    error
}

func (e *gitFailure) Error() string {
	line, _, _ := strings.Cut(strings.TrimSpace(e.stderr), "\n")
	if line == "" {
		line = e.err.Error()
	}
	return "git " + gitSubcommand(e.args) + ": " + output.CellText(line)
}

// gitSubcommand names the git command in args, past leading -c options.
func gitSubcommand(args []string) string {
	for len(args) > 2 && args[0] == "-c" {
		args = args[2:]
	}
	if len(args) == 0 {
		return ""
	}
	return args[0]
}

func runSnapshotGit(ctx context.Context, dir string, env []string, stdin []byte, args ...string) (string, error) {
	child := exec.CommandContext(ctx, "git", append([]string{"-C", dir}, args...)...)
	child.Env = env
	var stdout, stderr bytes.Buffer
	child.Stdout, child.Stderr = &stdout, &stderr
	if stdin != nil {
		child.Stdin = bytes.NewReader(stdin)
	}
	if err := child.Run(); err != nil {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		if errors.Is(err, exec.ErrNotFound) {
			return "", snapshotFailure("Git is required. Install git and try again.")
		}
		return "", &gitFailure{args, stderr.String(), err}
	}
	return strings.TrimSuffix(stdout.String(), "\n"), nil
}

// withoutGitStorage drops the variables a snapshot sets for itself.
func withoutGitStorage(env []string) []string {
	return slices.DeleteFunc(slices.Clone(env), func(value string) bool {
		key, _, _ := strings.Cut(value, "=")
		return key == "GIT_INDEX_FILE" || key == "GIT_OBJECT_DIRECTORY" || key == "GIT_ALTERNATE_OBJECT_DIRECTORIES"
	})
}

// captureSnapshot commits the local state of the working tree that contains
// dir. Discovery runs with the caller's git environment; every write goes to
// a throwaway index and object directory.
func captureSnapshot(ctx context.Context, dir string, options snapshotOptions) (_ *localSnapshot, err error) {
	base := append(cloneEnvironment(), "GIT_OPTIONAL_LOCKS=0")
	git := func(env []string, stdin []byte, args ...string) (string, error) {
		return runSnapshotGit(ctx, dir, env, stdin, args...)
	}
	top, err := git(base, nil, "rev-parse", "--show-toplevel")
	if err != nil {
		var failure *gitFailure
		if errors.As(err, &failure) {
			return nil, snapshotFailure("Run this inside a Git working tree of the repository: " + failure.Error())
		}
		return nil, err
	}
	dir = top
	head, err := git(base, nil, "rev-parse", "--verify", "--quiet", "HEAD^{commit}")
	if err != nil {
		var failure *gitFailure
		if errors.As(err, &failure) {
			return nil, snapshotFailure("The repository has no commit yet. Commit once, then run against local state.")
		}
		return nil, err
	}
	snapshot := &localSnapshot{level: options.level, toplevel: top, head: head}
	if ref, err := git(base, nil, "symbolic-ref", "--quiet", "HEAD"); err == nil {
		snapshot.branch = strings.TrimPrefix(ref, "refs/heads/")
	} else if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	// The mirrors refuse the shallow lines git sends from a shallow clone.
	if shallow, err := git(base, nil, "rev-parse", "--is-shallow-repository"); err != nil {
		return nil, captureError(err)
	} else if shallow == "true" {
		return nil, snapshotFailure("This repository is a shallow clone, which the mirrors cannot receive yet. Run `git fetch --unshallow`, then try again.")
	}
	paths, err := git(base, nil, "rev-parse", "--path-format=absolute", "--git-path", "index", "--git-path", "objects")
	if err != nil {
		return nil, captureError(err)
	}
	index, objects, ok := strings.Cut(paths, "\n")
	// Anything but two absolute paths would point the snapshot elsewhere.
	if !ok || strings.Contains(objects, "\n") || !filepath.IsAbs(index) || !filepath.IsAbs(objects) {
		return nil, snapshotFailure("Git did not report the repository's index and object directory.")
	}
	snapshot.dir, err = os.MkdirTemp("", "avr-snapshot-")
	if err != nil {
		return nil, snapshotFailure("Could not create a temporary directory: " + err.Error())
	}
	defer func() {
		if err != nil {
			_ = snapshot.Close()
		}
	}()
	store := filepath.Join(snapshot.dir, "objects")
	if err = os.Mkdir(store, 0o700); err != nil {
		return nil, snapshotFailure("Could not create a temporary directory: " + err.Error())
	}
	// The store reads the repository's objects through its alternates file:
	// GIT_ALTERNATE_OBJECT_DIRECTORIES splits on ':', which a path may hold.
	if err = os.Mkdir(filepath.Join(store, "info"), 0o700); err != nil {
		return nil, snapshotFailure("Could not create a temporary directory: " + err.Error())
	}
	if err = os.WriteFile(filepath.Join(store, "info", "alternates"), []byte(objects+"\n"), 0o600); err != nil {
		return nil, snapshotFailure("Could not create a temporary directory: " + err.Error())
	}
	snapshot.env = append(withoutGitStorage(base),
		"GIT_INDEX_FILE="+filepath.Join(snapshot.dir, "index"),
		"GIT_OBJECT_DIRECTORY="+store,
		"GIT_LITERAL_PATHSPECS=1",
	)
	if inherited := os.Getenv("GIT_ALTERNATE_OBJECT_DIRECTORIES"); inherited != "" {
		snapshot.env = append(snapshot.env, "GIT_ALTERNATE_OBJECT_DIRECTORIES="+inherited)
	}
	// Index writes stay in the temporary index: a split index would write
	// its shared part into the repository.
	scratch := func(stdin []byte, args ...string) (string, error) {
		return git(snapshot.env, stdin, append([]string{"-c", "core.splitIndex=false", "-c", "gc.auto=0", "-c", "maintenance.auto=false"}, args...)...)
	}
	var tree string
	switch options.level {
	case snapshotHead:
		tree, err = git(base, nil, "rev-parse", "HEAD^{tree}")
	case snapshotChanges, snapshotUntracked:
		tree, err = changesTree(ctx, snapshot, options, index, base, git, scratch)
	default:
		return nil, fmt.Errorf("unknown snapshot level %q", options.level)
	}
	if err != nil {
		return nil, captureError(err)
	}
	if options.level != snapshotHead {
		if err = refuseLFSChanges(snapshot, tree, git); err != nil {
			return nil, err
		}
	}
	if snapshot.commit, err = snapshotCommit(snapshot, tree, git); err != nil {
		return nil, captureError(err)
	}
	return snapshot, nil
}

// refuseLFSChanges refuses a snapshot that adds or changes Git LFS files:
// the push carries only their pointers, so a checkout could not fetch them.
func refuseLFSChanges(s *localSnapshot, tree string, git gitCommand) error {
	changed, err := git(s.env, nil, "diff-tree", "-r", "-z", "--no-renames", "--name-only", "--diff-filter=AM", s.head, tree)
	if err != nil {
		return captureError(err)
	}
	if changed == "" {
		return nil
	}
	attributes, err := git(s.env, []byte(changed), "check-attr", "--stdin", "-z", "filter")
	if err != nil {
		return captureError(err)
	}
	// -z prints path, attribute and value, each ending in NUL.
	fields := strings.Split(attributes, "\x00")
	var lfs []string
	for i := 0; i+2 < len(fields); i += 3 {
		if fields[i+2] == "lfs" {
			lfs = append(lfs, fields[i])
		}
	}
	if len(lfs) == 0 {
		return nil
	}
	return snapshotFailure("Runs at local state cannot carry Git LFS files yet. Commit and push these changes, or leave them out:\n" + pathList(lfs, 10))
}

func captureError(err error) error {
	var failure *gitFailure
	if errors.As(err, &failure) {
		return snapshotFailure("Could not capture the local snapshot: " + failure.Error())
	}
	return err
}

type gitCommand func(env []string, stdin []byte, args ...string) (string, error)
type scratchCommand func(stdin []byte, args ...string) (string, error)

// copyIndex copies the index with its modification time. Git re-reads a
// file whose cached mtime is not older than the index's own (racy git,
// https://git-scm.com/docs/racy-git); a copy with a newer mtime would make
// it trust the cached stat of a file rewritten in that same second. The
// stat comes first: an index rewritten meanwhile gets an older time, which
// only makes git re-read more.
func copyIndex(source, target string) error {
	info, err := os.Stat(source)
	if err != nil {
		return err
	}
	content, err := os.ReadFile(source)
	if err != nil {
		return err
	}
	if err = os.WriteFile(target, content, 0o600); err != nil {
		return err
	}
	return os.Chtimes(target, info.ModTime(), info.ModTime())
}

// changesTree writes the tree of the working tree's tracked files, starting
// from a copy of the real index so files staged but never committed count as
// tracked. add --update then records every modification and deletion.
func changesTree(ctx context.Context, s *localSnapshot, options snapshotOptions, index string, base []string, git gitCommand, scratch scratchCommand) (string, error) {
	err := copyIndex(index, filepath.Join(s.dir, "index"))
	switch {
	case err == nil:
	case errors.Is(err, fs.ErrNotExist):
		if _, err = scratch(nil, "read-tree", "HEAD"); err != nil {
			return "", err
		}
	default:
		return "", snapshotFailure("Could not copy the index: " + err.Error())
	}
	if _, err = scratch(nil, "add", "--update"); err != nil {
		return "", err
	}
	listing, err := git(base, nil, "ls-files", "-z", "--others", "--exclude-standard")
	if err != nil {
		return "", err
	}
	var untracked []string
	for name := range strings.SplitSeq(listing, "\x00") {
		if name == "" {
			continue
		}
		// A nested repository is listed as its directory. Its files belong
		// to that repository, so a snapshot never adds them.
		switch {
		case strings.HasSuffix(name, "/"):
			s.nested = append(s.nested, name)
		case options.level != snapshotUntracked:
			s.skipped = append(s.skipped, name)
		default:
			untracked = append(untracked, name)
		}
	}
	if len(untracked) > 0 {
		if err = guardUntracked(s.toplevel, untracked, options); err != nil {
			return "", err
		}
		if err = ctx.Err(); err != nil {
			return "", err
		}
		if _, err = scratch([]byte(strings.Join(untracked, "\x00")), "add", "--pathspec-from-file=-", "--pathspec-file-nul"); err != nil {
			return "", err
		}
		s.included = untracked
	}
	return scratch(nil, "write-tree")
}

// snapshotCommit commits tree on top of HEAD with HEAD's dates.
func snapshotCommit(s *localSnapshot, tree string, git gitCommand) (string, error) {
	raw, err := git(s.env, nil, "cat-file", "commit", s.head)
	if err != nil {
		return "", err
	}
	dates := map[string]string{}
	for line := range strings.SplitSeq(raw, "\n") {
		if line == "" {
			break
		}
		role, rest, _ := strings.Cut(line, " ")
		if role != "author" && role != "committer" {
			continue
		}
		fields := strings.Fields(rest)
		if len(fields) < 2 {
			return "", snapshotFailure("Could not read the dates of HEAD.")
		}
		dates[role] = "@" + fields[len(fields)-2] + " " + fields[len(fields)-1]
	}
	if dates["author"] == "" || dates["committer"] == "" {
		return "", snapshotFailure("Could not read the dates of HEAD.")
	}
	env := append(slices.Clone(s.env),
		"GIT_AUTHOR_NAME="+snapshotAuthorName, "GIT_AUTHOR_EMAIL="+snapshotAuthorEmail, "GIT_AUTHOR_DATE="+dates["author"],
		"GIT_COMMITTER_NAME="+snapshotAuthorName, "GIT_COMMITTER_EMAIL="+snapshotAuthorEmail, "GIT_COMMITTER_DATE="+dates["committer"],
	)
	// A signature would differ on every invocation.
	return git(env, nil, "-c", "commit.gpgSign=false", "-c", "i18n.commitEncoding=UTF-8", "commit-tree", "--no-gpg-sign", tree, "-p", s.head, "-m", snapshotMessage)
}

var secretExtensions = []string{".pem", ".key", ".p12", ".pfx", ".jks", ".keystore", ".ppk", ".tfvars", ".tfstate"}

var secretNames = []string{
	"id_rsa", "id_dsa", "id_ecdsa", "id_ed25519",
	"credentials", "credentials.json", ".npmrc", ".netrc", "_netrc", ".pypirc", ".git-credentials", ".dockercfg",
	".envrc", "kubeconfig", ".vault-token",
}

var placeholderWords = []string{"example", "sample", "template", "dist"}

// looksSecret reports a file name that commonly holds credentials. An
// example, sample or template environment file is a placeholder.
func looksSecret(name string) bool {
	lower := strings.ToLower(name)
	base := path.Base(lower)
	switch {
	case base == ".env":
		return true
	case strings.HasPrefix(base, ".env.") || strings.HasPrefix(base, ".env-"):
		return !slices.Contains(placeholderWords, base[strings.LastIndexAny(base, ".-")+1:])
	case path.Ext(base) == ".env":
		return !slices.Contains(placeholderWords, strings.TrimSuffix(base, ".env"))
	case lower == ".docker/config.json" || strings.HasSuffix(lower, "/.docker/config.json"),
		strings.HasSuffix(base, ".tfstate.backup"):
		return true
	}
	return slices.Contains(secretNames, base) || slices.Contains(secretExtensions, path.Ext(base))
}

// guardUntracked refuses untracked files that look like secrets or that are
// too large in total, unless the options allow them.
func guardUntracked(top string, names []string, options snapshotOptions) error {
	if !options.allowSecrets {
		var secrets []string
		for _, name := range names {
			if looksSecret(name) {
				secrets = append(secrets, name)
			}
		}
		if len(secrets) > 0 {
			return snapshotFailure("Untracked files that may hold secrets would be pushed:\n" + pathList(secrets, 20) +
				"\n  Hint: add them to .gitignore, or pass --allow-untracked-secrets to include them.")
		}
	}
	if options.allowLarge {
		return nil
	}
	type sized struct {
		name string
		size int64
	}
	var files []sized
	var total int64
	for _, name := range names {
		info, err := os.Lstat(filepath.Join(top, filepath.FromSlash(name)))
		if err != nil {
			continue
		}
		files = append(files, sized{name, info.Size()})
		total += info.Size()
	}
	if total <= untrackedSizeLimit {
		return nil
	}
	slices.SortStableFunc(files, func(a, b sized) int { return cmp.Compare(b.size, a.size) })
	var lines []string
	for _, file := range files[:min(len(files), 5)] {
		lines = append(lines, "  "+output.CellText(file.name)+" ("+mebibytes(file.size)+")")
	}
	return snapshotFailure("Untracked files total " + mebibytes(total) + ", more than the " + mebibytes(untrackedSizeLimit) + " limit. The largest:\n" +
		strings.Join(lines, "\n") + "\n  Hint: add them to .gitignore, or pass --allow-large-untracked to include them.")
}

func mebibytes(size int64) string {
	return fmt.Sprintf("%.1f MiB", float64(size)/(1<<20))
}

// pathList indents up to limit paths and counts the rest.
func pathList(names []string, limit int) string {
	lines := make([]string, 0, min(len(names), limit)+1)
	for _, name := range names[:min(len(names), limit)] {
		lines = append(lines, "  "+output.CellText(name))
	}
	if len(names) > limit {
		lines = append(lines, fmt.Sprintf("  ... and %d more", len(names)-limit))
	}
	return strings.Join(lines, "\n")
}
