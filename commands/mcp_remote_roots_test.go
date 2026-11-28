//nolint:staticcheck // Roots are deprecated (SEP-2577), but clients still send them.
package commands

import (
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// mcpRootsProtocolVersion is a protocol version in which a server asks the
// client for its roots.
const mcpRootsProtocolVersion = "2025-11-25"

// mcpTestCheckout creates a Git repository with one commit on branch trunk
// and the given origin, and returns its directory and commit.
func mcpTestCheckout(t *testing.T, origin string) (dir, sha string) {
	t.Helper()
	dir = t.TempDir()
	git := func(args ...string) string {
		t.Helper()
		cmd := exec.CommandContext(t.Context(), "git", append([]string{"-C", dir, "-c", "user.name=Test", "-c", "user.email=test@example.test", "-c", "commit.gpgsign=false"}, args...)...)
		cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_NOSYSTEM=1")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	git("init", "--quiet", "--initial-branch=trunk")
	git("remote", "add", "origin", origin)
	git("commit", "--quiet", "--allow-empty", "-m", "initial")
	return dir, git("rev-parse", "HEAD")
}

func mcpFileRoot(dir string) *mcp.Root {
	return &mcp.Root{URI: (&url.URL{Scheme: "file", Path: filepath.ToSlash(dir)}).String()}
}

func TestMCPRemoteReadsTheCheckoutFromRoots(t *testing.T) {
	checkout, sha := mcpTestCheckout(t, "https://github.com/other/app.git")
	test := newMCPConnectorTestWith(t, mcpConnectorSetup{
		org: "acme",
		// The first root is not a work tree, so the second one is used.
		roots:           []*mcp.Root{mcpFileRoot(t.TempDir()), mcpFileRoot(checkout)},
		protocolVersion: mcpRootsProtocolVersion,
	})
	test.connector.head = gitHead

	structured, result := mcpTestCall(t, test.session, "get_context", nil)
	if result.IsError {
		t.Fatal(mcpTestText(result))
	}
	want := map[string]any{"repository": "other/app", "branch": "trunk", "head_sha": sha, "source": "roots", "organization_default": "acme"}
	if !reflect.DeepEqual(structured["local"], want) {
		t.Fatalf("got %v\nwant %v", structured["local"], want)
	}
	mcpTestCall(t, test.session, "list_runs", nil)
	if got := test.remote.lastArguments(t, "list_runs")["repository"]; got != "other/app" {
		t.Fatalf("filling must use the root's repository, got %v", got)
	}

	// Without a work tree among the roots, the working directory applies again.
	test.client.RemoveRoots(mcpFileRoot(checkout).URI)
	structured, _ = mcpTestCall(t, test.session, "get_context", nil)
	if local, _ := structured["local"].(map[string]any); local["source"] != "working directory" || local["repository"] != "acme/web" {
		t.Fatalf("a roots change must be read again, got %v", local)
	}
	mcpTestCall(t, test.session, "list_runs", nil)
	if got := test.remote.lastArguments(t, "list_runs")["repository"]; got != "acme/web" {
		t.Fatalf("got %v", got)
	}
}

func TestMCPRemoteWithoutRootsUsesTheWorkingDirectory(t *testing.T) {
	checkout, _ := mcpTestCheckout(t, "https://github.com/other/app.git")
	for _, tt := range []struct {
		name  string
		setup mcpConnectorSetup
	}{
		{"the client does not advertise roots", mcpConnectorSetup{
			client:          func(options *mcp.ClientOptions) { options.Capabilities = &mcp.ClientCapabilities{} },
			protocolVersion: mcpRootsProtocolVersion,
		}},
		// From this version a server can only ask for roots inside a request,
		// which the connector does not do.
		{"the protocol has no server-initiated roots", mcpConnectorSetup{protocolVersion: "2026-07-28"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			tt.setup.org, tt.setup.roots = "acme", []*mcp.Root{mcpFileRoot(checkout)}
			test := newMCPConnectorTestWith(t, tt.setup)
			structured, _ := mcpTestCall(t, test.session, "get_context", nil)
			if local, _ := structured["local"].(map[string]any); local["source"] != "working directory" || local["repository"] != "acme/web" {
				t.Fatalf("got %v", local)
			}
		})
	}
}
