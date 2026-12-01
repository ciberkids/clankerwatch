// Copyright (c) Nicholas Fedor 2026 <nick@nickfedor.com>
// SPDX-License-Identifier: AGPL-3.0-or-later

package engine

import (
	"context"
	"errors"
	"time"

	"github.com/nicholas-fedor/clankerwatch/internal/codex"
	"github.com/nicholas-fedor/clankerwatch/internal/usage"
)

// codexStaleFactor and codexStaleSlack set when the codex cache is called
// stale: three missed polls plus a few minutes for a slow run.
const (
	codexStaleFactor = 3
	codexStaleSlack  = 5 * time.Minute

	// codexDefaultInterval applies when the options carry no interval.
	codexDefaultInterval = 10 * time.Minute

	// sourceAgy and sourceCodex name the data source of a snapshot without Claude.
	sourceAgy   = "agy"
	sourceCodex = "codex"
)

// codexStaleAfter is how old the codex cache may be before the widget calls it stale.
func codexStaleAfter(interval time.Duration) time.Duration {
	if interval <= 0 {
		interval = codexDefaultInterval
	}

	return codexStaleFactor*interval + codexStaleSlack
}

// Codex states published in the snapshot. They reuse the Gemini words.
const (
	// CodexOff means the Codex source is switched off.
	CodexOff = GeminiOff

	// CodexOK means the numbers are current.
	CodexOK = GeminiOK

	// CodexStale means the poller has not refreshed the numbers for a while.
	CodexStale = GeminiStale

	// CodexError means the last poll failed. Older numbers may still show.
	CodexError = GeminiError

	// CodexNoData means nothing was collected yet.
	CodexNoData = GeminiNoData
)

// codexData is the codex usage as the engine holds it.
type codexData struct {
	fetchedAt time.Time
	state     string
	message   string
	bars      []usage.Bar
}

// observeCodex reads the codex usage cache.
//
// Parameters:
//   - ctx: scope for logs.
//   - now: the current time.
func (e *Engine) observeCodex(ctx context.Context, now time.Time) {
	if !e.opt.Codex || e.deps.Codex == nil {
		e.codex = codexData{state: CodexOff}

		return
	}

	cache, err := e.deps.Codex.Read()

	switch {
	case errors.Is(err, codex.ErrNoCache):
		e.codex = codexData{
			state:   CodexNoData,
			message: "ChatGPT usage has not been collected yet. Enable the timer: systemctl --user enable --now clankerwatch-codex.timer",
		}
	case err != nil:
		e.log.Warn(ctx, "Reading the codex usage cache failed", logKeyErr, err)

		e.codex = codexData{state: CodexError, message: "The ChatGPT usage cache cannot be read"}
	default:
		e.codex = codexFrom(cache, now, e.opt.CodexInterval)
	}
}

// codexFrom grades a cache reading.
//
// Parameters:
//   - cache: what the poller wrote.
//   - now: the current time.
//   - interval: how often the poller runs.
//
// Returns:
//   - codexData: the bars and their state.
func codexFrom(cache codex.Cache, now time.Time, interval time.Duration) codexData {
	data := codexData{fetchedAt: cache.FetchedAt, state: CodexOK, message: "", bars: codex.Bars(cache.Limits)}

	switch {
	case cache.Error != "":
		data.state, data.message = CodexError, cache.Error
	case now.Sub(cache.FetchedAt) > codexStaleAfter(interval):
		data.state, data.message = CodexStale, "The ChatGPT usage has not been refreshed for a while"
	}

	return data
}

// otherStatus maps the Antigravity and ChatGPT states to the published
// status, for the case where Claude is switched off. It reports ok as soon as
// one enabled source has numbers, and otherwise the first source's problem.
//
// Returns:
//   - Status: the status.
//   - string: the explanation, empty for ok.
func (e *Engine) otherStatus() (Status, string) {
	var (
		first        Status
		firstMessage string
		seen         bool
	)

	for _, candidate := range []struct {
		status  func() (Status, string)
		enabled bool
	}{{e.geminiStatus, e.opt.Gemini}, {e.codexStatus, e.opt.Codex}} {
		if !candidate.enabled {
			continue
		}

		status, message := candidate.status()
		if status == StatusOK {
			return status, message
		}

		if !seen {
			first, firstMessage, seen = status, message, true
		}
	}

	if !seen {
		return StatusStarting, ""
	}

	return first, firstMessage
}

// codexStatus maps the Codex state to a published status.
//
// Returns:
//   - Status: the status.
//   - string: the explanation, empty for ok.
func (e *Engine) codexStatus() (Status, string) {
	switch e.codex.state {
	case CodexOK, CodexStale:
		return StatusOK, ""
	case CodexNoData:
		return StatusNoData, e.codex.message
	case CodexError:
		return StatusError, e.codex.message
	default:
		return StatusStarting, ""
	}
}

// otherSource names the data source of a snapshot without Claude.
//
// Returns:
//   - string: agy or codex.
func (e *Engine) otherSource() string {
	if e.opt.Gemini {
		return sourceAgy
	}

	return sourceCodex
}

// otherFetchedAt is when the enabled non-Claude sources last had numbers.
//
// Returns:
//   - time.Time: the latest fetch time among the enabled sources.
func (e *Engine) otherFetchedAt() time.Time {
	var latest time.Time

	if e.opt.Gemini {
		latest = e.gemini.fetchedAt
	}

	if e.opt.Codex && e.codex.fetchedAt.After(latest) {
		latest = e.codex.fetchedAt
	}

	return latest
}
