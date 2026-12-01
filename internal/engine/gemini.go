// Copyright (c) Nicholas Fedor 2026 <nick@nickfedor.com>
// SPDX-License-Identifier: AGPL-3.0-or-later

package engine

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/nicholas-fedor/clankerwatch/internal/agy"
	"github.com/nicholas-fedor/clankerwatch/internal/usage"
)

// geminiStaleFactor and geminiStaleSlack set when the agy cache is called
// stale: three missed polls plus a few minutes for a slow run.
const (
	geminiStaleFactor = 3
	geminiStaleSlack  = 5 * time.Minute

	// geminiDefaultInterval applies when the options carry no interval.
	geminiDefaultInterval = 10 * time.Minute
)

// geminiStaleAfter is how old the agy cache may be before the widget calls it stale.
func geminiStaleAfter(interval time.Duration) time.Duration {
	if interval <= 0 {
		interval = geminiDefaultInterval
	}

	return geminiStaleFactor*interval + geminiStaleSlack
}

// Gemini states published in the snapshot.
const (
	// GeminiOff means the Gemini source is switched off.
	GeminiOff = "off"

	// GeminiOK means the numbers are current.
	GeminiOK = "ok"

	// GeminiStale means the poller has not refreshed the numbers for a while.
	GeminiStale = "stale"

	// GeminiError means the last poll failed. Older numbers may still show.
	GeminiError = "error"

	// GeminiNoData means nothing was collected yet.
	GeminiNoData = "no_data"
)

// geminiData is the agy usage as the engine holds it.
type geminiData struct {
	fetchedAt time.Time
	state     string
	message   string
	bars      []usage.Bar
}

// observeGemini reads the agy usage cache.
//
// Parameters:
//   - ctx: scope for logs.
//   - now: the current time.
func (e *Engine) observeGemini(ctx context.Context, now time.Time) {
	if !e.opt.Gemini || e.deps.Gemini == nil {
		e.gemini = geminiData{state: GeminiOff}

		return
	}

	cache, err := e.deps.Gemini.Read()

	switch {
	case errors.Is(err, agy.ErrNoCache):
		e.gemini = geminiData{
			state:   GeminiNoData,
			message: "Antigravity usage has not been collected yet. Enable the timer: systemctl --user enable --now clankerwatch-agy.timer",
		}
	case err != nil:
		e.log.Warn(ctx, "Reading the agy usage cache failed", logKeyErr, err)

		e.gemini = geminiData{state: GeminiError, message: "The Antigravity usage cache cannot be read"}
	default:
		e.gemini = geminiFrom(cache, now, e.opt.GeminiInterval)
	}
}

// geminiFrom grades a cache reading.
//
// Parameters:
//   - cache: what the poller wrote.
//   - now: the current time.
//   - interval: how often the poller runs.
//
// Returns:
//   - geminiData: the bars and their state.
func geminiFrom(cache agy.Cache, now time.Time, interval time.Duration) geminiData {
	data := geminiData{fetchedAt: cache.FetchedAt, state: GeminiOK, message: "", bars: agy.Bars(cache.Buckets)}

	switch {
	case cache.Error != "":
		data.state, data.message = GeminiError, cache.Error
	case now.Sub(cache.FetchedAt) > geminiStaleAfter(interval):
		data.state, data.message = GeminiStale, "The Antigravity usage has not been refreshed for a while"
	}

	return data
}

// availableBars returns every bar the enabled sources have, hidden or not:
// Claude's, then Gemini's, then Codex's. The settings page lists them so a hidden bar can be
// shown again.
//
// Returns:
//   - []usage.Bar: a new slice.
func (e *Engine) availableBars() []usage.Bar {
	var bars []usage.Bar

	if e.opt.Claude {
		bars = append(bars, e.usage.Bars...)
	}

	bars = append(bars, e.gemini.bars...)

	return append(bars, e.codex.bars...)
}

// allBars returns the bars the widget and the alerts work on: the available
// ones minus those the user hid.
//
// Returns:
//   - []usage.Bar: a new slice.
func (e *Engine) allBars() []usage.Bar {
	bars := e.availableBars()

	if len(e.opt.Hidden) == 0 {
		return bars
	}

	return slices.DeleteFunc(bars, func(bar usage.Bar) bool { return slices.Contains(e.opt.Hidden, bar.ID) })
}

// geminiStatus maps the Gemini state to the published status, for the case
// where Claude is switched off and Gemini is the only source.
//
// Returns:
//   - Status: the status.
//   - string: the explanation, empty for ok.
func (e *Engine) geminiStatus() (Status, string) {
	switch e.gemini.state {
	case GeminiOK, GeminiStale:
		return StatusOK, ""
	case GeminiNoData:
		return StatusNoData, e.gemini.message
	case GeminiError:
		if len(e.gemini.bars) > 0 {
			return StatusError, e.gemini.message
		}

		return StatusError, e.gemini.message
	default:
		return StatusStarting, ""
	}
}
