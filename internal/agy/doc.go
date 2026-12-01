// Copyright (c) Nicholas Fedor 2026 <nick@nickfedor.com>
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package agy collects Antigravity (agy) quota usage.
//
// Collecting runs the agy binary, which starts a language server and may
// rewrite its own login, so it happens outside the daemon: `clankerwatch
// agy-poll` runs it from its own timer and writes a small cache file. The
// daemon only reads that file, which keeps its sandbox unchanged.
package agy
