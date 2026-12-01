// Copyright (c) Nicholas Fedor 2026 <nick@nickfedor.com>
// SPDX-License-Identifier: AGPL-3.0-or-later

package engine

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nicholas-fedor/clankerwatch/internal/agy"
)

// stubGemini serves a fixed cache reading.
type stubGemini struct {
	err   error
	cache agy.Cache
}

func (s stubGemini) Read() (agy.Cache, error) { return s.cache, s.err }

// geminiCache returns a fresh reading with a nearly used five-hour window.
func geminiCache(at time.Time) agy.Cache {
	return agy.Cache{
		V:         1,
		FetchedAt: at,
		Buckets: []agy.Bucket{
			{ID: "gemini-weekly", Group: "Gemini Models", Window: "weekly", Remaining: 0.7, ResetsAt: at.Add(72 * time.Hour)},
			{ID: "gemini-5h", Group: "Gemini Models", Window: "5h", Remaining: 0.02, ResetsAt: at.Add(3 * time.Hour)},
		},
	}
}

// snapshotOf decodes the engine's published snapshot.
func snapshotOf(t *testing.T, e *Engine) snapshot {
	t.Helper()

	var snap snapshot

	require.NoError(t, json.Unmarshal([]byte(e.Snapshot()), &snap))

	return snap
}

// TestGeminiOnlyPublishesItsBars checks Claude off leaves only agy's bars, and the status follows agy.
func TestGeminiOnlyPublishesItsBars(t *testing.T) {
	t.Parallel()

	opt := testOptions()
	opt.Claude, opt.Gemini = false, true

	e := newTestEngine(t, opt, Deps{Gemini: stubGemini{cache: geminiCache(time.Now())}})
	snap := snapshotOf(t, e)

	assert.Equal(t, StatusOK, snap.Status)
	assert.False(t, snap.Claude)
	assert.True(t, snap.Gemini)
	assert.Equal(t, GeminiOK, snap.GeminiStatus)
	require.Len(t, snap.Bars, 2)
	assert.Equal(t, "agy:gemini-5h", snap.Bars[0].ID, "the five-hour window comes first")
	assert.InDelta(t, 98.0, snap.Bars[0].Percent, 0.001)
}

// TestGeminiOnlyWithoutACacheAsksForData checks a missing cache is reported, never a Claude login problem.
func TestGeminiOnlyWithoutACacheAsksForData(t *testing.T) {
	t.Parallel()

	opt := testOptions()
	opt.Claude, opt.Gemini = false, true

	e := newTestEngine(t, opt, Deps{Gemini: stubGemini{err: agy.ErrNoCache}})
	snap := snapshotOf(t, e)

	assert.Equal(t, StatusNoData, snap.Status)
	assert.Equal(t, GeminiNoData, snap.GeminiStatus)
	assert.Empty(t, snap.Bars)
}

// TestBothSourcesMergeBarsAndKeepClaudeStatus checks Gemini bars sit after Claude's and do not touch Claude's status.
func TestBothSourcesMergeBarsAndKeepClaudeStatus(t *testing.T) {
	t.Parallel()

	opt := testOptions()
	opt.Gemini = true

	e := newTestEngine(t, opt, Deps{Gemini: stubGemini{cache: geminiCache(time.Now())}})
	withData(t, e, testPayload(t, 40, 20, time.Now().Add(2*time.Hour)), time.Now())
	e.publishSnapshot()

	snap := snapshotOf(t, e)

	assert.True(t, snap.Claude)
	require.GreaterOrEqual(t, len(snap.Bars), 3)
	assert.Equal(t, "gemini", snap.Bars[len(snap.Bars)-1].Group)
	assert.NotEqual(t, "gemini", snap.Bars[0].Group)
}

// TestStaleAndFailedGeminiReadings checks the state labels.
func TestStaleAndFailedGeminiReadings(t *testing.T) {
	t.Parallel()

	now := time.Now()

	stale := geminiFrom(geminiCache(now.Add(-time.Hour)), now, 10*time.Minute)
	assert.Equal(t, GeminiStale, stale.state)
	assert.NotEmpty(t, stale.bars, "stale numbers are still shown")

	failed := geminiCache(now)
	failed.Error = "run agy: exit status 1"

	got := geminiFrom(failed, now, 10*time.Minute)
	assert.Equal(t, GeminiError, got.state)
	assert.Equal(t, failed.Error, got.message)
	assert.NotEmpty(t, got.bars, "the last good reading survives a failed poll")
}

// TestGeminiOffPublishesNoGeminiBars checks the default: no agy data unless it is switched on.
func TestGeminiOffPublishesNoGeminiBars(t *testing.T) {
	t.Parallel()

	e := newTestEngine(t, testOptions(), Deps{Gemini: stubGemini{cache: geminiCache(time.Now())}})
	snap := snapshotOf(t, e)

	assert.Equal(t, GeminiOff, snap.GeminiStatus)

	for _, bar := range snap.Bars {
		assert.NotEqual(t, "gemini", bar.Group)
	}
}
