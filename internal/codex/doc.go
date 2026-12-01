// Copyright (c) Nicholas Fedor 2026 <nick@nickfedor.com>
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package codex collects ChatGPT usage through the Codex CLI.
//
// The daemon never runs codex. `clankerwatch codex-poll` does, from a separate
// systemd user unit, asks `codex app-server` for the account's rate limits, and
// writes them to a cache file in the daemon's state directory. The daemon only
// reads that file.
package codex
