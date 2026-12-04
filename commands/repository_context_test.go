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
// It answers git config for core.sshCommand with sshCommand, as unset when
// that is empty, or with gitErr.
type sshConfigTool struct {
	hostnames  map[string]string
	err        error
	code       int
	calls      [][]string
	sshCommand string
	gitErr     error
}

func (s *sshConfigTool) run(_ context.Context, command ToolCommand) (ToolResult, error) {
	if command.Args[0] == "git" {
		switch {
		case !slices.Equal(command.Args, []string{"git", "config", "--get", "core.sshCommand"}):
			return ToolResult{Code: 129}, nil
		case s.gitErr != nil:
			return ToolResult{}, s.gitErr
		case s.sshCommand == "":
			return ToolResult{Code: 1}, nil
		}
		return ToolResult{Stdout: s.sshCommand + "\n"}, nil
	}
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
		// ssh is what ssh -G is asked about, after the -G, if anything.
		ssh []string
	}{
		{"https://github.com/acme/web.git", "github", nil},
		{"git@github.com:acme/web.git", "github", nil},
		{"github.com:acme/web.git", "github", nil},
		{"https://gitlab.com/acme/web.git", "gitlab", nil},
		// The SSH-over-HTTPS-port hosts are known without asking ssh.
		{"ssh://git@ssh.github.com:443/acme/web.git", "github", nil},
		{"ssh://git@altssh.gitlab.com:443/acme/web.git", "gitlab", nil},
		// Aliases in the SSH configuration.
		{"git@github.com-work:acme/web.git", "github", []string{"--", "git@github.com-work"}},
		{"ssh://git@work/acme/web.git", "github", []string{"--", "git@work"}},
		{"ssh://git@gitlab-work:2222/acme/web.git", "gitlab", []string{"-p", "2222", "--", "git@gitlab-work"}},
		{"git@elsewhere:acme/web.git", "", []string{"--", "git@elsewhere"}},
		// The SSH configuration may name the user, so the remote names none.
		{"work:acme/web.git", "github", []string{"--", "work"}},
		{"ssh://work/acme/web.git", "github", []string{"--", "work"}},
		// It may also choose the host by user, as with Match user.
		{"git@source:acme/web.git", "gitlab", []string{"--", "git@source"}},
		{"source:acme/web.git", "github", []string{"--", "source"}},
		// Other transports never consult the SSH configuration.
		{"https://github.com-work/acme/web.git", "", nil},
		{"git://work/acme/web.git", "", nil},
		// A destination that ssh would read as an option is never passed to it.
		{"git@-oProxyCommand=touch:acme/web.git", "", nil},
		{"ssh://git@-oProxyCommand=touch/acme/web.git", "", nil},
		{"-oProxyCommand=touch:acme/web.git", "", nil},
		{"ssh://-oProxyCommand=touch@work/acme/web.git", "", nil},
	} {
		t.Run(test.remote, func(t *testing.T) {
			tool := &sshConfigTool{hostnames: map[string]string{
				"git@github.com-work": "github.com", "git@work": "GitHub.com", "work": "github.com", "git@gitlab-work": "gitlab.com",
				"git@elsewhere": "git.example.test", "git@source": "gitlab.com", "source": "github.com",
			}}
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
			if test.ssh != nil {
				want = [][]string{append([]string{"ssh", "-G"}, test.ssh...)}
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
		"exit":        {hostnames: map[string]string{"git@work": "github.com"}, code: 255},
		"no hostname": {hostnames: map[string]string{"git@work": ""}},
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

// One answer serves every remote that reaches ssh the same way; another
// user or port may reach another host.
func TestRemotePlatformAsksSSHOncePerDestination(t *testing.T) {
	tool := &sshConfigTool{hostnames: map[string]string{"git@work": "github.com", "work": "gitlab.com", "git@other": "gitlab.com"}}
	d, _, _ := testDeps(t)
	d.RunTool = tool.run
	ctx := withRemoteHosts(t.Context())
	for _, remote := range []string{
		"git@work:acme/web.git", "ssh://git@work/acme/api.git", "git@other:acme/web.git",
		"work:acme/web.git", "ssh://git@work:2222/acme/web.git", "ssh://work/acme/api.git",
	} {
		remotePlatform(ctx, d, remote)
	}
	want := [][]string{
		{"ssh", "-G", "--", "git@work"}, {"ssh", "-G", "--", "git@other"},
		{"ssh", "-G", "--", "work"}, {"ssh", "-G", "-p", "2222", "--", "git@work"},
	}
	if !slices.EqualFunc(tool.calls, want, slices.Equal) {
		t.Fatalf("ssh calls %q, want %q", tool.calls, want)
	}
}

// Git may reach the remote through another SSH command, with another
// configuration that can map the alias to another host. Then the platform is
// left unknown instead of read from the default configuration.
func TestRemotePlatformIgnoresTheSSHConfigurationWhenGitOverridesSSH(t *testing.T) {
	for name, test := range map[string]struct {
		env        map[string]string
		sshCommand string
		gitErr     error
	}{
		"GIT_SSH_COMMAND": {env: map[string]string{"GIT_SSH_COMMAND": "ssh -F ~/.ssh/work_config"}},
		"GIT_SSH":         {env: map[string]string{"GIT_SSH": "/usr/local/bin/work-ssh"}},
		"core.sshCommand": {sshCommand: "ssh -F ~/.ssh/work_config"},
		"git cannot tell": {gitErr: errors.New("exec: \"git\": executable file not found in $PATH")},
	} {
		t.Run(name, func(t *testing.T) {
			// The default configuration maps the alias to GitLab.
			tool := &sshConfigTool{hostnames: map[string]string{"git@work": "gitlab.com"}, sshCommand: test.sshCommand, gitErr: test.gitErr}
			d, _, _ := testDeps(t)
			d.RunTool = tool.run
			d.Getenv = func(key string) string { return test.env[key] }
			name, platform := remotePlatform(withRemoteHosts(t.Context()), d, "git@work:acme/web.git")
			if name != "acme/web" || platform != "" || len(tool.calls) != 0 {
				t.Fatalf("name %q platform %q ssh calls %q", name, platform, tool.calls)
			}
		})
	}
}
