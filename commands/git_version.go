package commands

import (
	"context"
	"errors"
	"os/exec"
	"strconv"
	"strings"

	"github.com/avrea-com/cli/output"
)

// The mirror commands pass the mirror token with git --config-env, which Git
// 2.31 added (https://github.com/git/git/blob/v2.31.0/Documentation/RelNotes/2.31.0.txt).
const gitMinimumMajor, gitMinimumMinor = 2, 31

// requireGit refuses a missing Git or one older than the mirror commands need.
func requireGit(ctx context.Context) error {
	out, err := exec.CommandContext(ctx, "git", "version").Output()
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if errors.Is(err, exec.ErrNotFound) {
			return &ExitError{1, "Error: Git is required. Install git and try again."}
		}
		return &ExitError{1, "Error: Could not run git version."}
	}
	version := strings.TrimPrefix(strings.TrimSpace(string(out)), "git version ")
	if !gitVersionAtLeast(version, gitMinimumMajor, gitMinimumMinor) {
		return &ExitError{1, "Error: This command requires Git 2.31 or newer; found " + pythonQuote(output.CellText(version)) + "."}
	}
	return nil
}

// gitVersionAtLeast compares the major and minor numbers of a git version
// string, such as 2.45.1.windows.1 or 2.39.5 (Apple Git-154).
func gitVersionAtLeast(version string, major, minor int) bool {
	first, rest, _ := strings.Cut(version, ".")
	second, _, _ := strings.Cut(rest, ".")
	gotMajor, err := strconv.Atoi(first)
	if err != nil {
		return false
	}
	gotMinor, err := strconv.Atoi(second)
	if err != nil {
		return false
	}
	return gotMajor > major || gotMajor == major && gotMinor >= minor
}
