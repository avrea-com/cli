//nolint:staticcheck // Roots are deprecated (SEP-2577), but clients still send them.
package commands

import (
	"context"
	"net/url"
	"path/filepath"
	"runtime"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// A client can start the connector in one directory and work in another, for
// example a Git worktree. When the client supports roots, the first file root
// that is a Git work tree is the checkout the connector reads.

const (
	mcpSourceRoots            = "roots"
	mcpSourceWorkingDirectory = "working directory"

	mcpRootsTimeout = 5 * time.Second
)

// mcpWorkdir is the checkout the connector reads. An empty dir is the
// process working directory.
type mcpWorkdir struct{ dir, source string }

// workdir returns the checkout for a request from session, or from the
// client that initialized when session is nil. The roots are read once, and
// again after the client reports a change.
func (c *mcpConnector) workdir(ctx context.Context, session *mcp.ServerSession) mcpWorkdir {
	fallback := mcpWorkdir{source: mcpSourceWorkingDirectory}
	if session == nil {
		session = c.local.Load()
	}
	if session == nil {
		return fallback
	}
	params := session.InitializeParams()
	if params == nil || params.Capabilities == nil || params.Capabilities.RootsV2 == nil {
		return fallback
	}
	c.rootsMu.Lock()
	if c.roots != nil {
		defer c.rootsMu.Unlock()
		return *c.roots
	}
	generation := c.rootsGen
	c.rootsMu.Unlock()

	// Not under rootsMu: the client may report a change while it answers.
	found := fallback
	ctx, cancel := context.WithTimeout(ctx, mcpRootsTimeout)
	defer cancel()
	if result, err := session.ListRoots(ctx, nil); err == nil {
		for _, root := range result.Roots {
			u, err := url.Parse(root.URI)
			if err != nil || u.Scheme != "file" || u.Path == "" {
				continue
			}
			path := u.Path
			if runtime.GOOS == "windows" && len(path) > 2 && path[0] == '/' && path[2] == ':' {
				path = path[1:] // file:///C:/src is C:\src.
			}
			if dir := filepath.FromSlash(path); gitWorkTree(ctx, dir) {
				found = mcpWorkdir{dir: dir, source: mcpSourceRoots}
				break
			}
		}
	}
	c.rootsMu.Lock()
	if c.rootsGen == generation {
		c.roots = &found
	}
	c.rootsMu.Unlock()
	return found
}

func (c *mcpConnector) rootsChanged() {
	c.rootsMu.Lock()
	defer c.rootsMu.Unlock()
	c.roots = nil
	c.rootsGen++
}
