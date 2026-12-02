package commands

import (
	"context"
	"errors"
	"slices"
	"testing"
)

// sshConfigTool answers ssh -G for the hosts in hostnames, as ssh prints the
// effective configuration, and records every call. A host it does not know
// fails, as with an error from ssh.
type sshConfigTool struct {
	hostnames map[string]string
	err       error
	code      int
	calls     [][]string
}

func (s *sshConfigTool) run(_ context.Context, command ToolCommand) (ToolResult, error) {
	s.calls = append(s.calls, slices.Clone(command.Args))
	if s.err != nil {
		return ToolResult{}, s.err
	}
	hostname, ok := s.hostnames[command.Args[len(command.Args)-1]]
	if !ok {
		return ToolResult{Code: 255, Stderr: "ssh: unknown option"}, nil
	}
	if hostname == "" {
		return ToolResult{Code: s.code, Stdout: "user git\nport 22\n"}, nil
	}
	return ToolResult{Code: s.code, Stdout: "user git\nhostname " + hostname + "\nport 22\n"}, nil
}

func TestRemotePlatformReadsTheRealHostOfAnSSHRemote(t *testing.T) {
	for _, test := range []struct {
		remote, platform string
		// ssh is the host ssh -G is asked about, if any.
		ssh string
	}{
		{"https://github.com/acme/web.git", "github", ""},
		{"git@github.com:acme/web.git", "github", ""},
		{"https://gitlab.com/acme/web.git", "gitlab", ""},
		// The SSH-over-HTTPS-port hosts are known without asking ssh.
		{"ssh://git@ssh.github.com:443/acme/web.git", "github", ""},
		{"ssh://git@altssh.gitlab.com:443/acme/web.git", "gitlab", ""},
		// Aliases in the SSH configuration.
		{"git@github.com-work:acme/web.git", "github", "github.com-work"},
		{"ssh://git@work/acme/web.git", "github", "work"},
		{"ssh://git@gitlab-work:2222/acme/web.git", "gitlab", "gitlab-work"},
		{"git@elsewhere:acme/web.git", "", "elsewhere"},
		// Other transports never consult the SSH configuration.
		{"https://github.com-work/acme/web.git", "", ""},
		{"git://work/acme/web.git", "", ""},
		// A host that ssh would read as an option is never passed to it.
		{"git@-oProxyCommand=touch:acme/web.git", "", ""},
		{"ssh://git@-oProxyCommand=touch/acme/web.git", "", ""},
	} {
		t.Run(test.remote, func(t *testing.T) {
			tool := &sshConfigTool{hostnames: map[string]string{"github.com-work": "github.com", "work": "GitHub.com", "gitlab-work": "gitlab.com", "elsewhere": "git.example.test"}}
			d, _, _ := testDeps(t)
			d.RunTool = tool.run
			name, platform := remotePlatform(withRemoteHosts(t.Context()), d, test.remote)
			if platform != test.platform {
				t.Fatalf("platform %q, want %q", platform, test.platform)
			}
			if name != "acme/web" && test.platform != "" {
				t.Fatalf("name %q", name)
			}
			var want [][]string
			if test.ssh != "" {
				want = [][]string{{"ssh", "-G", "--", test.ssh}}
			}
			if !slices.EqualFunc(tool.calls, want, slices.Equal) {
				t.Fatalf("ssh calls %q, want %q", tool.calls, want)
			}
		})
	}
}

// Whatever keeps ssh from answering leaves the platform unknown.
func TestRemotePlatformIsUnknownWhenSSHCannotSay(t *testing.T) {
	for name, tool := range map[string]*sshConfigTool{
		"missing":     {err: errors.New("exec: \"ssh\": executable file not found in $PATH")},
		"timeout":     {err: context.DeadlineExceeded},
		"exit":        {hostnames: map[string]string{"work": "github.com"}, code: 255},
		"no hostname": {hostnames: map[string]string{"work": ""}},
	} {
		t.Run(name, func(t *testing.T) {
			d, _, stderr := testDeps(t)
			d.RunTool = tool.run
			if _, platform := remotePlatform(withRemoteHosts(t.Context()), d, "git@work:acme/web.git"); platform != "" || len(tool.calls) != 1 || stderr.Len() != 0 {
				t.Fatalf("platform %q calls %d stderr %q", platform, len(tool.calls), stderr)
			}
		})
	}
}

func TestRemotePlatformAsksSSHOncePerHost(t *testing.T) {
	tool := &sshConfigTool{hostnames: map[string]string{"work": "github.com", "other": "gitlab.com"}}
	d, _, _ := testDeps(t)
	d.RunTool = tool.run
	ctx := withRemoteHosts(t.Context())
	for _, remote := range []string{"git@work:acme/web.git", "ssh://git@work/acme/api.git", "git@other:acme/web.git"} {
		remotePlatform(ctx, d, remote)
	}
	if len(tool.calls) != 2 {
		t.Fatalf("ssh calls %q", tool.calls)
	}
}
