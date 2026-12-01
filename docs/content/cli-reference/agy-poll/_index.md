---
title: "Agy-poll"
description: "Run agy once, read its quota, and write the result where the daemon reads it."
type: docs
---

Run agy once, read its quota, and write the result where the daemon reads it.

The daemon never starts agy itself: agy starts a language server and may
rewrite its own login, which the daemon's sandbox forbids. Run this from the
clankerwatch-agy.timer user unit. It does nothing, and exits successfully,
when the gemini setting is off.

## Usage

```bash
clankerwatch agy-poll
```

## Examples

### Collect once, by hand.

```bash
clankerwatch agy-poll --gemini
```

### Run it every ten minutes.

```bash
systemctl --user enable --now clankerwatch-agy.timer
```

## Global options

These settings flags are accepted by every command. See [Configuration](/configuration/) for how they combine with environment variables and the settings file.

| Flag | Short | Default | Type | Description |
| --- | --- | --- | --- | --- |
| `--claude` |  | `true` | bool | show Claude Code's usage ($CLANKERWATCH_CLAUDE) |
| `--claude-config-dir` |  | `""` | string | Claude Code's config directory ($CLAUDE_CONFIG_DIR) |
| `--config` |  | `""` | string | YAML settings file, default $XDG_CONFIG_HOME/clankerwatch/config.yaml ($CLANKERWATCH_CONFIG) |
| `--gemini` |  | `false` | bool | show Antigravity (agy) usage, which `clankerwatch agy-poll` collects ($CLANKERWATCH_GEMINI) |
| `--hidden` |  | `""` | string | IDs of bars to hide, separated by commas ($CLANKERWATCH_HIDDEN) |
| `--idle-interval` |  | `20m0s` | duration | polling interval while Claude Code is idle ($CLANKERWATCH_IDLE_INTERVAL) |
| `--interval` |  | `5m0s` | duration | polling interval while Claude Code is active, at least 2m ($CLANKERWATCH_INTERVAL) |
| `--log-level` |  | `info` | string | debug, info, warn, or error ($CLANKERWATCH_LOG_LEVEL) |
| `--mode` |  | `hybrid` | string | data source: hybrid, or cache-only to never read credentials or use the network ($CLANKERWATCH_MODE) |
| `--notify` |  | `80,95` | string | alert thresholds in percent, empty to turn alerts off ($CLANKERWATCH_NOTIFY) |
| `--notify-auth` |  | `true` | bool | alert when the Claude Code login needs attention ($CLANKERWATCH_NOTIFY_AUTH) |
| `--state-dir` |  | `""` | string | directory for the daemon's state, default $XDG_STATE_HOME/clankerwatch ($CLANKERWATCH_STATE_DIR) |
