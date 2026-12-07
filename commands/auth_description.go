// Command prose and semantic parameter descriptions. Maintain these with the command implementation.
package commands

import "github.com/avrea-com/cli/docgen"

func authDescription(path string) docgen.Description {
	switch path {
	case "avr auth device-login":
		return docgen.Description{
			Help: "Sign in by approving this machine from a browser on any device.\n" +
				"\n" +
				"Works anywhere: a laptop, an SSH session, a VM, a container or a coding\n" +
				"agent's terminal. Open the displayed link or scan the QR code, confirm\n" +
				"the code, and approve access. The CLI waits for approval and saves your\n" +
				"credentials. QR codes appear only in compatible terminals wide enough\n" +
				"to display them.\n" +
				"\n" +
				"The link also opens in a browser on this machine when it has a desktop\n" +
				"session or BROWSER is set. It does not open with --no-browser, in CI or\n" +
				"with AVR_IN_AUTOMATION set, or over SSH. Set AVR_BROWSER to the browser\n" +
				"command to open it over SSH too.\n" +
				"\n" +
				"The CLI sends this machine's short hostname and operating system\n" +
				"version before you approve. Use --no-device-details, or set\n" +
				"DO_NOT_TRACK=1 in the environment, to omit both. Otherwise, the\n" +
				"approved key is named after this machine in the key list.\n",
			Short:          "Sign in by approving this machine from any device.",
			CompletionHelp: "Sign in by approving this machine from...",
			Parameters: []docgen.Parameter{
				{Param: docgen.Param{Name: "no_browser", Kind: "option", Opts: []string{"--no-browser"}, Type: "boolean", Nargs: 1, IsFlag: true, Help: descriptionText(noBrowserHelp)}, CompletionKind: "Bool"},
				{Param: docgen.Param{Name: "no_device_details", Kind: "option", Opts: []string{"--no-device-details"}, Type: "boolean", Nargs: 1, IsFlag: true, Help: descriptionText(omitDeviceDetailsHelp)}, CompletionKind: "Bool"},
				{Param: docgen.Param{Name: "no_qr", Kind: "option", Opts: []string{"--no-qr"}, Type: "boolean", Nargs: 1, IsFlag: true, Help: descriptionText("Hide the terminal QR code; still display the sign-in link.")}, CompletionKind: "Bool"},
			},
		}
	case "avr auth git-credential":
		return docgen.Description{
			Help:  "Git credential protocol adapter, installed by `avr repo clone`.",
			Short: "Git credential protocol adapter, installed...",
			Usage: []string{"[OPTIONS]", "{get|store|erase}"},
			Parameters: []docgen.Parameter{
				{Param: docgen.Param{Name: "url", Kind: "option", Opts: []string{"--url"}, Type: "text", Nargs: 1, Help: descriptionText("Exact clone URL this helper may authenticate.")}, Suffix: "  [required]", CompletionKind: "String"},
				{Param: docgen.Param{Name: "full_name", Kind: "option", Opts: []string{"--repo"}, Type: "text", Nargs: 1, Help: descriptionText("Repository whose Git token to request.")}, Suffix: "  [required]", CompletionKind: "String"},
				{Param: docgen.Param{Name: "operation", Kind: "argument", Opts: []string{"operation"}, Type: "text", Nargs: 1, Choices: []string{"get", "store", "erase"}}, CompletionKind: "Choice", CaseSensitive: true},
			},
		}
	case "avr auth login":
		return docgen.Description{
			Help: "Authenticate via a browser on this machine and store credentials.\n" +
				"\n" +
				"Without a local browser, as over SSH or in a coding agent, use\n" +
				"avr auth device-login.\n" +
				"\n" +
				"The new key is named after this machine's short hostname. Set\n" +
				"DO_NOT_TRACK=1 in the environment to name it plain \"CLI\" instead.\n",
			Short:          "Authenticate via browser and store credentials.",
			CompletionHelp: "Authenticate via browser and store...",
			Parameters: []docgen.Parameter{
				{Param: docgen.Param{Name: "provider", Kind: "option", Opts: []string{"--provider"}, Type: "choice", Nargs: 1, Help: descriptionText("OAuth provider to use for CLI login."), ShowDefault: true, Default: "github", Choices: []string{"google", "github", "gitlab"}}, Suffix: "  [default: github]", CompletionKind: "Choice"},
				{Param: docgen.Param{Name: "email", Kind: "option", Opts: []string{"--email"}, Type: "text", Nargs: 1, Help: descriptionText("Work email. Routes through your company's SSO if its domain requires it, ignoring --provider.")}, CompletionKind: "String"},
			},
		}
	case "avr auth logout":
		return docgen.Description{
			Help:           "Revoke the current API key and remove stored credentials.",
			Short:          "Revoke the current API key and remove stored credentials.",
			CompletionHelp: "Revoke the current API key and remove...",
		}
	case "avr auth status":
		return docgen.Description{
			Help:           "Display the authenticated user and connection state.",
			Short:          "Display the authenticated user and connection state.",
			CompletionHelp: "Display the authenticated user and...",
			Parameters: []docgen.Parameter{
				{Param: docgen.Param{Name: "show_token", Kind: "option", Opts: []string{"--show-token"}, Type: "boolean", Nargs: 1, IsFlag: true, Help: descriptionText("Display the auth token in plain text.")}, CompletionKind: "Bool"},
				{Param: docgen.Param{Name: "json_fields", Kind: "option", Opts: []string{"--json"}, Type: "text", Nargs: 1, Help: descriptionText("Output JSON. Pass comma-separated field names, \"*\" for all fields, or \"?\" to list available fields.")}, CompletionKind: "String"},
				{Param: docgen.Param{Name: "jq_expr", Kind: "option", Opts: []string{"-q", "--jq"}, Type: "text", Nargs: 1, Help: descriptionText("Filter --json output through a jq expression.")}, CompletionKind: "String"},
			},
		}
	case "avr auth switch":
		return docgen.Description{
			Help: "Switch the default host used when AVR_HOST isn't set.\n" +
				"\n" +
				"\b\n" +
				"Examples:\n" +
				"    avr auth switch                     # show current default + all hosts\n" +
				"    avr auth switch https://api.avrea.com\n",
			Short:          "Switch the default host used when AVR_HOST isn't set.",
			CompletionHelp: "Switch the default host used when AVR_HOST...",
			Usage:          []string{"[OPTIONS]", "[HOST]"},
			Parameters: []docgen.Parameter{
				{Param: docgen.Param{Name: "host", Kind: "argument", Opts: []string{"host"}, Type: "text", Nargs: 1}, CompletionKind: "String"},
			},
		}
	case "avr auth":
		return docgen.Description{
			Help:     "Authenticate and manage credentials.",
			Short:    "Authenticate and manage credentials.",
			Usage:    []string{"[OPTIONS]", "COMMAND [ARGS]..."},
			Sections: true,
			Commands: []docgen.HelpCommand{
				{Name: "device-login", Description: "Sign in by approving this machine from any device.", AutoShort: true},
				{Name: "login", Description: "Authenticate via browser and store credentials.", AutoShort: true},
				{Name: "logout", Description: "Revoke the current API key and remove stored credentials.", AutoShort: true},
				{Name: "status", Description: "Display the authenticated user and connection state.", AutoShort: true},
				{Name: "switch", Description: "Switch the default host used when AVR_HOST isn't set.", AutoShort: true},
			},
		}
	}
	return docgen.Description{}
}
