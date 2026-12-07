<!-- markdownlint-disable no-inline-html first-line-heading -->
<div align="center">

<h1>clankerwatch</h1>

<p>
  <img src="https://img.shields.io/github/go-mod/go-version/ciberkids/clankerwatch" alt="Go version">
  <a href="LICENSE.md"><img src="https://img.shields.io/badge/license-AGPL--3.0--or--later-blue" alt="License: AGPL-3.0-or-later"></a>
</p>

<p><strong>AI subscription usage in the KDE Plasma panel: Claude Code, Antigravity (agy), and ChatGPT (Codex), in any combination.</strong></p>

<p>
  <a href="https://ciberkids.github.io/clankerwatch/">Documentation</a> ·
  <a href="#installation">Installation</a> ·
  <a href="docs/content/configuration/_index.md">Configuration</a> ·
  <a href="CONTRIBUTING.md">Contributing</a>
</p>

</div>

> [!NOTE]
> This is a fork of [nicholas-fedor/clankerwatch](https://github.com/nicholas-fedor/clankerwatch) that adds Antigravity (Gemini) and ChatGPT (Codex) usage. The Claude Code side is unchanged upstream behavior. The name, the D-Bus name, and the Go module path are kept from upstream so the fork stays easy to merge. Releases, signatures, and the hosted documentation belong to upstream; this fork ships no release packages, so you build it yourself.

## Overview

Clanker Watch is a KDE Plasma widget that shows how much of your AI subscription limits you have used. It has two parts:

- **A Plasma 6 widget.** The panel shows your first limits, and the popup titled *AI usage* has one section per active provider, with the provider's icon in front of every bar.
- **A small static Go daemon** that D-Bus starts on demand and that owns all logic. It publishes one JSON snapshot on the session bus, and the widget only renders it.

| Provider | Source | Data |
| --- | --- | --- |
| **Claude Code** | Claude Code's own login and cached usage, read-only. Asks Anthropic's usage endpoint at most every 5 minutes (**hybrid**), or never (**cache-only**). | Session, weekly, and per-model limits, plus extra usage. |
| **Antigravity (agy)** | `agy -p "/usage"`, run by a separate timer, never by the daemon. | The 5-hour and weekly limit of each model group. |
| **ChatGPT (Codex)** | `codex app-server`, asked by a separate timer, never by the daemon. | The 5-hour and weekly windows on Plus and Pro, or the credit limit on Business. |

Each provider is switched on or off on its own. At least one must stay on.

## Quickstart

1. [Build and install it](#installation) with `task install`.
2. Only for Antigravity and ChatGPT: set `gemini: true` and/or `codex: true` in `~/.config/clankerwatch/config.yaml` (or tick them in the widget settings) and run `systemctl --user enable --now clankerwatch-agy.timer` and/or `systemctl --user enable --now clankerwatch-codex.timer`.
3. Right-click the panel, choose **Add Widgets**, and add **Clanker Watch**. The widget starts its background service on its own.

## Installation

Requirements: KDE Plasma 6.4 or later, a systemd user session, and Linux on `amd64` or `arm64`. Claude Code signed in with a Claude subscription for the Claude section, the `agy` CLI (on `PATH` or in `~/.local/bin`) for the Antigravity section, and the `codex` CLI, signed in, for the ChatGPT section.

### From source

With Go and [Task](https://taskfile.dev) (`go-task` on Arch):

```sh
task install     # daemon, systemd units, D-Bus activation file, settings file, and widget
task update      # reinstall after pulling, restarting what changed
task uninstall   # remove everything except your settings and state
```

### As a package

There is no published release of the fork. To get a `.rpm`, `.deb`, `.apk`, or Arch package of your own build, run [GoReleaser](https://goreleaser.com) in snapshot mode:

```sh
task release:snapshot   # unsigned packages in dist/
```

The packages are unsigned, so your package manager needs to be told to accept them (for example `sudo rpm -Uvh --nosignature` or `apk add --allow-untrusted`). A snapshot version sorts below the release it is built from, so on RPM add `--oldpackage` when replacing an installed upstream package.

## Usage

- **The panel** shows up to two limits, such as `5h ▕bar▏ 66%` over `7d ▕bar▏ 17%`. The text follows the panel's thickness: a thick panel stacks the two limits, a thin one puts them side by side, and on a vertical panel each percentage sits over its bar.
- **Which limits:** tick up to two under **In the panel** in the settings, in the order you want them. With none ticked, the panel shows the first limit of the first two providers (Claude, then Antigravity, then ChatGPT), or the first two limits of a single provider. A Claude account without a session limit, such as a verified Ultra account, starts with its weekly limit.
- **A left click** opens the popup, titled *AI usage*. It has one section per provider, and every limit shows its reset time ("Resets in 2 hr 10 min", "Tomorrow 09:00"). The Claude section also shows extra usage against its monthly limit. With three providers the sections scroll instead of being cut off. **A middle click** asks for a refresh.
- **The popup's footer** says when the numbers were updated and when the next check is due. When something goes wrong it keeps the last good numbers and says why: offline, rate limited (with the retry time), an endpoint error, a failed Antigravity or ChatGPT check (marked stale), or paused until Claude Code is used again. In the last three days before the Claude Code login expires, it shows *Login expires in …*.
- **Alerts:** bars turn to the theme's warning and critical colors at the alert thresholds, 80% and 95% by default, and a desktop notification fires when usage crosses one. You can change the thresholds or turn the alerts off. A separate alert fires when the Claude Code login needs attention. Hidden limits send no alerts. `clankerwatch notify-test` sends a sample notification, so you can check that alerts get through.
- Fonts and colors follow your Plasma theme.

The settings page (right-click the widget, **Configure Clanker Watch…**) writes `~/.config/clankerwatch/config.yaml` and applies each change at once. It has:

- one block per provider, each with its own on/off switch, data source, and interval (Claude has an active and an idle interval);
- **Limits to show**: a tick per limit to show or hide it, and an **In the panel** tick next to it;
- the alert thresholds and the login alert.

A setting forced by an environment variable or a command-line flag is greyed out, and a note at the top names it and its source.

If something looks wrong, see the [troubleshooting guide](docs/content/troubleshooting/_index.md).

## Commands

| Command | What it does |
| --- | --- |
| `clankerwatch serve` | The daemon. D-Bus starts it through systemd, so you do not run it by hand. |
| `clankerwatch status` | Prints the resolved settings, the files clankerwatch reads, and the snapshot the daemon would publish now. It never uses the network. `--json` gives machine-readable output. |
| `clankerwatch agy-poll` | Collects Antigravity usage once, if it is due. The timer runs it. `--force` runs agy now, even in cache-only mode. |
| `clankerwatch codex-poll` | The same for ChatGPT. |
| `clankerwatch notify-test` | Sends one sample notification. |
| `clankerwatch demo` | Cycles the widget through every state on canned data. Stop the service first (`systemctl --user stop clankerwatch`). |
| `clankerwatch version` | Prints the version. |

The [CLI reference](docs/content/cli-reference/_index.md) lists every flag.

## Configuration

Everything is in `~/.config/clankerwatch/config.yaml`, in environment variables, and in flags. The settings that matter most:

```yaml
claude: true         # show Claude Code usage
mode: hybrid         # hybrid, or cache-only to never call Anthropic
interval: 5m         # how often Anthropic is asked while Claude Code is active, at least 2m
idleInterval: 20m    # how often while Claude Code is idle, never shorter than interval

gemini: false        # show Antigravity (agy) usage
geminiMode: poll     # poll, or cache-only to never run agy
geminiInterval: 10m  # how often agy is asked, at least 5m

codex: false         # show ChatGPT (Codex) usage
codexMode: poll      # poll, or cache-only to never run codex
codexInterval: 10m   # how often codex is asked, at least 5m

hidden: []           # bar ids to hide, for example ['agy:3p-weekly', 'codex:spend']
panel: []            # up to two bar ids for the panel, for example [session, 'codex:spend']

notify: [80, 95]     # alert thresholds in percent; [] turns usage alerts off
notifyAuth: true     # alert when the Claude Code login needs attention
```

Unknown keys are errors, so a typo never passes silently. After editing the file by hand, apply it with `systemctl --user reload clankerwatch`. A `CLANKERWATCH_*` environment variable overrides a key, and a command-line flag overrides both.

See the [configuration guide](docs/content/configuration/_index.md) for every setting.

## How it works

**Claude Code.** In the default **hybrid** mode, the daemon reads Claude Code's login from `~/.claude/.credentials.json` without ever writing it, and never refreshes the token, because a refresh would sign Claude Code out. It identifies itself honestly, sends the token only to `api.anthropic.com`, and backs off when the endpoint rate limits it.

**Antigravity.** The daemon never runs `agy`. A separate timer, `clankerwatch-agy.timer`, runs `clankerwatch agy-poll` in its own sandbox. That command asks agy for `/usage` no more often than `geminiInterval`, and writes `~/.local/state/clankerwatch/agy-usage.json`, which the daemon reads. A failed run keeps the last good numbers and marks them stale.

**ChatGPT.** The same way: `clankerwatch-codex.timer` runs `clankerwatch codex-poll`, which starts `codex app-server`, makes one read-only `account/rateLimits/read` request, and writes `~/.local/state/clankerwatch/codex-usage.json`. The account id in the answer is never stored.

The widget starts no processes and never polls. Anthropic's terms do not cover personal read-only use of Claude Code's login. Hybrid mode keeps that use minimal, and **cache-only** mode avoids it entirely. See [how it works](docs/content/how-it-works/_index.md) and [security](docs/content/security/_index.md) for the details.

## Contributing

Bug reports and pull requests are welcome. [CONTRIBUTING.md](CONTRIBUTING.md) explains how the project fits together, how to build, test, and lint it, and the rules every change follows.

## License

clankerwatch is free software under the [GNU Affero General Public License v3.0 or later](LICENSE.md). It is based on the work of [Nicholas Fedor](https://github.com/nicholas-fedor/clankerwatch).
