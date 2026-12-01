// Copyright (c) Nicholas Fedor 2026 <nick@nickfedor.com>
// SPDX-License-Identifier: AGPL-3.0-or-later

package config

// Environment variables that override the settings file and the defaults.
const (
	// EnvConfig names the settings file.
	EnvConfig = "CLANKERWATCH_CONFIG"

	// EnvMode selects the data source.
	EnvMode = "CLANKERWATCH_MODE"

	// EnvInterval sets the polling interval while Claude Code is active.
	EnvInterval = "CLANKERWATCH_INTERVAL"

	// EnvIdleInterval sets the polling interval while Claude Code is idle.
	EnvIdleInterval = "CLANKERWATCH_IDLE_INTERVAL"

	// EnvNotify sets the alert thresholds. An empty value disables them.
	EnvNotify = "CLANKERWATCH_NOTIFY"

	// EnvNotifyAuth toggles the alert for a login that needs attention.
	EnvNotifyAuth = "CLANKERWATCH_NOTIFY_AUTH"

	// EnvClaude toggles the Claude Code source.
	EnvClaude = "CLANKERWATCH_CLAUDE"

	// EnvGemini toggles the Gemini (Antigravity) source.
	EnvGemini = "CLANKERWATCH_GEMINI"

	// EnvGeminiMode sets how Antigravity's usage is collected.
	EnvGeminiMode = "CLANKERWATCH_GEMINI_MODE"

	// EnvGeminiInterval sets how often agy is asked.
	EnvGeminiInterval = "CLANKERWATCH_GEMINI_INTERVAL"

	// EnvCodex toggles the Codex (ChatGPT) source.
	EnvCodex = "CLANKERWATCH_CODEX"

	// EnvCodexMode sets how ChatGPT's usage is collected.
	EnvCodexMode = "CLANKERWATCH_CODEX_MODE"

	// EnvCodexInterval sets how often codex is asked.
	EnvCodexInterval = "CLANKERWATCH_CODEX_INTERVAL"

	// EnvPanel lists the IDs of the bars to show in the panel, separated by commas.
	EnvPanel = "CLANKERWATCH_PANEL"

	// EnvHidden lists the IDs of bars to hide, separated by commas.
	EnvHidden = "CLANKERWATCH_HIDDEN"

	// EnvLogLevel sets the minimum log level.
	EnvLogLevel = "CLANKERWATCH_LOG_LEVEL"

	// EnvStateDir overrides the state directory.
	EnvStateDir = "CLANKERWATCH_STATE_DIR"

	// EnvClaudeConfigDir is Claude Code's own config directory override.
	EnvClaudeConfigDir = "CLAUDE_CONFIG_DIR"
)
