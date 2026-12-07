---
title: avr auth
description: "Authenticate and manage credentials."
---

Authenticate and manage credentials.

```sh
avr auth [OPTIONS] COMMAND [ARGS]...
```

## Subcommands

### `avr auth device-login`

Sign in by approving this machine from any device.

```sh
avr auth device-login [OPTIONS]
```

Sign in by approving this machine from a browser on any device.

Works anywhere: a laptop, an SSH session, a VM, a container or a coding
agent's terminal. Open the displayed link or scan the QR code, confirm
the code, and approve access. The CLI waits for approval and saves your
credentials. QR codes appear only in compatible terminals wide enough
to display them.

The link also opens in a browser on this machine when it has a desktop
session or BROWSER is set. It does not open with --no-browser, in CI or
with AVR_IN_AUTOMATION set, or over SSH. Set AVR_BROWSER to the browser
command to open it over SSH too.

The CLI sends this machine's short hostname and operating system
version before you approve. Use --no-device-details, or set
DO_NOT_TRACK=1 in the environment, to omit both. Otherwise, the
approved key is named after this machine in the key list.

**Options**

- <code class="cli-flag">&#x2D;&#x2D;no-browser</code> — Do not open the sign-in link in a browser on this machine; still display it.
- <code class="cli-flag">&#x2D;&#x2D;no-device-details</code> — Omit the hostname and operating system from the sign-in request. DO_NOT_TRACK=1 does the same for every run.
- <code class="cli-flag">&#x2D;&#x2D;no-qr</code> — Hide the terminal QR code; still display the sign-in link.

### `avr auth login`

Authenticate via browser and store credentials.

```sh
avr auth login [OPTIONS]
```

Authenticate via a browser on this machine and store credentials.

Without a local browser, as over SSH or in a coding agent, use
avr auth device-login.

The new key is named after this machine's short hostname. Set
DO_NOT_TRACK=1 in the environment to name it plain "CLI" instead.

**Options**

- <code class="cli-flag">&#x2D;&#x2D;provider</code> <code class="cli-value">&lt;CHOICE&gt;</code> — OAuth provider to use for CLI login. _(choices: `google`, `github`, `gitlab` · default: `github`)_
- <code class="cli-flag">&#x2D;&#x2D;email</code> <code class="cli-value">&lt;TEXT&gt;</code> — Work email. Routes through your company's SSO if its domain requires it, ignoring --provider.

### `avr auth logout`

Revoke the current API key and remove stored credentials.

```sh
avr auth logout [OPTIONS]
```

### `avr auth status`

Display the authenticated user and connection state.

```sh
avr auth status [OPTIONS]
```

**Options**

- <code class="cli-flag">&#x2D;&#x2D;show-token</code> — Display the auth token in plain text.
- <code class="cli-flag">&#x2D;&#x2D;json</code> <code class="cli-value">&lt;TEXT&gt;</code> — Output JSON. Pass comma-separated field names, "*" for all fields, or "?" to list available fields.
- <code class="cli-flag">-q, &#x2D;&#x2D;jq</code> <code class="cli-value">&lt;TEXT&gt;</code> — Filter --json output through a jq expression.

### `avr auth switch`

Switch the default host used when AVR_HOST isn't set.

```sh
avr auth switch [OPTIONS] [HOST]
```

**Examples**

```sh
avr auth switch                     # show current default + all hosts
avr auth switch https://api.avrea.com
```

**Arguments**

- <code class="cli-arg">[HOST]</code>
