// Copyright (c) Nicholas Fedor 2026 <nick@nickfedor.com>
// SPDX-License-Identifier: AGPL-3.0-or-later

package engine

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nicholas-fedor/clankerwatch/internal/agy"
	"github.com/nicholas-fedor/clankerwatch/internal/codex"
)

// stubCodex serves a fixed cache reading.
type stubCodex struct {
	err   error
	cache codex.Cache
}

func (s stubCodex) Read() (codex.Cache, error) { return s.cache, s.err }

// codexCache returns a fresh reading with one credit limit.
func codexCache(at time.Time) codex.Cache {
	return codex.Cache{
		V:         1,
		FetchedAt: at,
		Plan:      "business",
		Limits: []codex.Limit{
			{ID: "codex:spend", Kind: "spend", Label: "Credit limit", Short: "Cr", Percent: 25, ResetsAt: at.Add(72 * time.Hour)},
		},
	}
}

// TestCodexOnlyPublishesItsBars checks Claude off leaves only codex's bars, and the status follows codex.
func TestCodexOnlyPublishesItsBars(t *testing.T) {
	t.Parallel()

	opt := testOptions()
	opt.Claude, opt.Codex = false, true

	e := newTestEngine(t, opt, Deps{Codex: stubCodex{cache: codexCache(time.Now())}})
	snap := snapshotOf(t, e)

	assert.Equal(t, StatusOK, snap.Status)
	assert.True(t, snap.Codex)
	assert.Equal(t, CodexOK, snap.CodexStatus)
	require.Len(t, snap.Bars, 1)
	assert.Equal(t, "codex:spend", snap.Bars[0].ID)
	assert.Equal(t, "codex", snap.Bars[0].Provider)
	assert.Equal(t, "codex", snap.Source)
	assert.Positive(t, snap.FetchedAtMs)
}

// TestCodexOnlyWithoutACacheAsksForData checks a missing cache is reported, never a Claude login problem.
func TestCodexOnlyWithoutACacheAsksForData(t *testing.T) {
	t.Parallel()

	opt := testOptions()
	opt.Claude, opt.Codex = false, true

	e := newTestEngine(t, opt, Deps{Codex: stubCodex{err: codex.ErrNoCache}})
	snap := snapshotOf(t, e)

	assert.Equal(t, StatusNoData, snap.Status)
	assert.Equal(t, CodexNoData, snap.CodexStatus)
	assert.Empty(t, snap.Bars)
}

// TestCodexAndGeminiWithoutClaudeStayOkWhileOneHasData checks one healthy provider keeps the status ok.
func TestCodexAndGeminiWithoutClaudeStayOkWhileOneHasData(t *testing.T) {
	t.Parallel()

	opt := testOptions()
	opt.Claude, opt.Gemini, opt.Codex = false, true, true

	e := newTestEngine(t, opt, Deps{
		Gemini: stubGemini{err: agy.ErrNoCache},
		Codex:  stubCodex{cache: codexCache(time.Now())},
	})
	snap := snapshotOf(t, e)

	assert.Equal(t, StatusOK, snap.Status)
	assert.Equal(t, GeminiNoData, snap.GeminiStatus)
	assert.Equal(t, CodexOK, snap.CodexStatus)
	assert.Equal(t, "agy", snap.Source)
}

// TestStaleAndFailedCodexReadings checks the state labels.
func TestStaleAndFailedCodexReadings(t *testing.T) {
	t.Parallel()

	now := time.Now()

	stale := codexFrom(codexCache(now.Add(-time.Hour)), now, 10*time.Minute)
	assert.Equal(t, CodexStale, stale.state)
	assert.NotEmpty(t, stale.bars, "stale numbers are still shown")

	failed := codexCache(now)
	failed.Error = "run codex: exit status 1"

	got := codexFrom(failed, now, 10*time.Minute)
	assert.Equal(t, CodexError, got.state)
	assert.Equal(t, failed.Error, got.message)
	assert.NotEmpty(t, got.bars, "the last good reading survives a failed poll")
}

// TestCodexOffPublishesNoCodexBars checks the default: no codex data unless it is switched on.
func TestCodexOffPublishesNoCodexBars(t *testing.T) {
	t.Parallel()

	e := newTestEngine(t, testOptions(), Deps{Codex: stubCodex{cache: codexCache(time.Now())}})
	snap := snapshotOf(t, e)

	assert.Equal(t, CodexOff, snap.CodexStatus)

	for _, bar := range snap.Bars {
		assert.NotEqual(t, "codex", bar.Provider)
	}
}
