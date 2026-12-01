---
title: "Demo"
description: "Serve canned usage on the D-Bus session bus, cycling through every state the widget shows: normal, warning, critical, extra usage, no session limit, rate lim..."
type: docs
---

Serve canned usage on the D-Bus session bus, cycling through every state the
widget shows: normal, warning, critical, extra usage, no session limit, rate
limited, paused, and signed out, about every 12 seconds.

The real engine runs on scripted data, so alerts fire as they would for real.
Nothing reads Claude Code's files or uses the network. Stop the service first,
because only one process can own the bus name.

## Usage

```bash
clankerwatch demo
```

## Examples

### Replay states without sending desktop notifications.

```bash
systemctl --user stop clankerwatch
clankerwatch demo --notify "" --notify-auth=false
```

## Global options

These settings flags are accepted by every command. See [Configuration](/configuration/) for how they combine with environment variables and the settings file.

| Flag | Short | Default | Type | Description |
| --- | --- | --- | --- | --- |
| `--claude` |  | `true` | bool | show Claude Code's usage ($CLANKERWATCH_CLAUDE) |
| `--claude-config-dir` |  | `""` | string | Claude Code's config directory ($CLAUDE_CONFIG_DIR) |
| `--codex` |  | `false` | bool | show ChatGPT (Codex) usage, which `clankerwatch codex-poll` collects ($CLANKERWATCH_CODEX) |
| `--codex-interval` |  | `10m0s` | duration | how often codex is asked, at least 5m ($CLANKERWATCH_CODEX_INTERVAL) |
| `--codex-mode` |  | `poll` | string | ChatGPT data source: poll to run codex, or cache-only to never run it ($CLANKERWATCH_CODEX_MODE) |
| `--config` |  | `""` | string | YAML settings file, default $XDG_CONFIG_HOME/clankerwatch/config.yaml ($CLANKERWATCH_CONFIG) |
| `--gemini` |  | `false` | bool | show Antigravity (agy) usage, which `clankerwatch agy-poll` collects ($CLANKERWATCH_GEMINI) |
| `--gemini-interval` |  | `10m0s` | duration | how often agy is asked, at least 5m ($CLANKERWATCH_GEMINI_INTERVAL) |
| `--gemini-mode` |  | `poll` | string | Antigravity data source: poll to run agy, or cache-only to never run it ($CLANKERWATCH_GEMINI_MODE) |
| `--hidden` |  | `""` | string | IDs of bars to hide, separated by commas ($CLANKERWATCH_HIDDEN) |
| `--idle-interval` |  | `20m0s` | duration | polling interval while Claude Code is idle ($CLANKERWATCH_IDLE_INTERVAL) |
| `--interval` |  | `5m0s` | duration | polling interval while Claude Code is active, at least 2m ($CLANKERWATCH_INTERVAL) |
| `--log-level` |  | `info` | string | debug, info, warn, or error ($CLANKERWATCH_LOG_LEVEL) |
| `--mode` |  | `hybrid` | string | data source: hybrid, or cache-only to never read credentials or use the network ($CLANKERWATCH_MODE) |
| `--notify` |  | `80,95` | string | alert thresholds in percent, empty to turn alerts off ($CLANKERWATCH_NOTIFY) |
| `--notify-auth` |  | `true` | bool | alert when the Claude Code login needs attention ($CLANKERWATCH_NOTIFY_AUTH) |
| `--panel` |  | `""` | string | IDs of the bars to show in the panel, in order, at most 2, separated by commas ($CLANKERWATCH_PANEL) |
| `--state-dir` |  | `""` | string | directory for the daemon's state, default $XDG_STATE_HOME/clankerwatch ($CLANKERWATCH_STATE_DIR) |
