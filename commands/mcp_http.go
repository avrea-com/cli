package commands

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/avrea-com/cli/config"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// mcpHTTPHandler serves the same tools over Streamable HTTP, the way a hosted
// adapter would: it keeps no session and no credential of its own. Every
// request must carry the caller's Avrea token as a bearer token, and the tools
// call the API with that token, so the API decides what the caller may see.
// Of the machine the server runs on, only the API host reaches a request: not
// its login, default organization, working directory or AVR_ environment.
func mcpHTTPHandler(d Dependencies, experimental bool) (http.Handler, error) {
	own, _, err := d.configuration()
	if err != nil {
		return nil, err
	}
	bearer := func(r *http.Request) string {
		token, _ := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		return strings.TrimSpace(token)
	}
	streamable := mcp.NewStreamableHTTPHandler(func(r *http.Request) *mcp.Server {
		token := bearer(r)
		caller := d
		caller.LoadConfig = func() (config.Config, error) {
			return config.Config{Host: own.Host, HostSource: own.HostSource, Token: token}, nil
		}
		caller.Getenv = func(string) string { return "" }
		caller.LookupEnv = func(string) (string, bool) { return "", false }
		caller.GitRemote = func(context.Context) (string, error) { return "", nil }
		server, _ := newMCPServer(caller, experimental)
		return server
	}, &mcp.StreamableHTTPOptions{Stateless: true})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if bearer(r) == "" {
			w.Header().Set("WWW-Authenticate", `Bearer realm="avrea"`)
			http.Error(w, "an Avrea API token is required as a bearer token", http.StatusUnauthorized)
			return
		}
		streamable.ServeHTTP(w, r)
	}), nil
}

// serveMCPHTTP listens on address until the context ends.
func serveMCPHTTP(ctx context.Context, d Dependencies, address string, experimental bool) error {
	handler, err := mcpHTTPHandler(d, experimental)
	if err != nil {
		return err
	}
	listener, err := d.Listen(ctx, "tcp", address)
	if err != nil {
		return err
	}
	mux := http.NewServeMux()
	mux.Handle("/mcp", handler)
	server := &http.Server{Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	go func() {
		<-ctx.Done()
		_ = server.Close()
	}()
	if err = server.Serve(listener); errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}
