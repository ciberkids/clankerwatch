// Copyright (c) Nicholas Fedor 2026 <nick@nickfedor.com>
// SPDX-License-Identifier: AGPL-3.0-or-later

package codex_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nicholas-fedor/clankerwatch/internal/codex"
)

func fixture(t *testing.T, name string) []byte {
	t.Helper()

	raw, err := os.ReadFile(filepath.Join("testdata", name))
	require.NoError(t, err)

	return raw
}

func TestParseBusinessSpendLimit(t *testing.T) {
	t.Parallel()

	plan, limits, err := codex.Parse(fixture(t, "business.json"))
	require.NoError(t, err)

	assert.Equal(t, "business", plan)
	require.Len(t, limits, 1)
	assert.Equal(t, "codex:spend", limits[0].ID)
	assert.InDelta(t, 25.0, limits[0].Percent, 0.001)
	assert.Equal(t, int64(1797552000), limits[0].ResetsAt.Unix())

	bars := codex.Bars(limits)
	require.Len(t, bars, 1)
	assert.Equal(t, "codex", bars[0].Provider)
}

func TestParseWindowsAndOtherFamilies(t *testing.T) {
	t.Parallel()

	plan, limits, err := codex.Parse(fixture(t, "plus.json"))
	require.NoError(t, err)

	assert.Equal(t, "plus", plan)
	require.Len(t, limits, 3)

	assert.Equal(t, "codex:primary", limits[0].ID)
	assert.Equal(t, "5h", limits[0].Short)
	assert.InDelta(t, 42.0, limits[0].Percent, 0.001)
	assert.Equal(t, "codex:secondary", limits[1].ID)
	assert.Equal(t, "7d", limits[1].Short)
	assert.Equal(t, "codex:codex_other:primary", limits[2].ID)
	assert.True(t, strings.HasPrefix(limits[2].Label, "GPT-5.3-Codex-Spark"))
	assert.True(t, limits[2].ResetsAt.IsZero())
}

func TestParseNoLimits(t *testing.T) {
	t.Parallel()

	_, _, err := codex.Parse([]byte(`{"rateLimits":{"limitId":"codex","primary":null,"secondary":null,"planType":"free"}}`))
	require.ErrorIs(t, err, codex.ErrNoLimits)
}

func TestCacheNeverHoldsTheAccountID(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "codex-usage.json")
	run := func(context.Context) ([]byte, error) { return fixture(t, "business.json"), nil }

	require.NoError(t, codex.Poll(t.Context(), run, path, time.Unix(1_700_000_000, 0)))

	raw, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.NotContains(t, string(raw), "00000000-0000")
	assert.NotContains(t, string(raw), "accountId")
}

func TestPollKeepsLastGoodLimitsOnFailure(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "codex-usage.json")
	good := func(context.Context) ([]byte, error) { return fixture(t, "plus.json"), nil }
	bad := func(context.Context) ([]byte, error) { return nil, errors.New("boom") }

	require.NoError(t, codex.Poll(t.Context(), good, path, time.Unix(1_700_000_000, 0)))
	require.Error(t, codex.Poll(t.Context(), bad, path, time.Unix(1_700_000_600, 0)))

	cache, err := codex.ReadCache(path)
	require.NoError(t, err)
	assert.Equal(t, "boom", cache.Error)
	assert.Len(t, cache.Limits, 3)
	assert.Equal(t, int64(1_700_000_000), cache.FetchedAt.Unix())
	assert.Equal(t, int64(1_700_000_600), cache.AttemptedAt.Unix())
}

func TestDue(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "codex-usage.json")
	now := time.Unix(1_700_000_000, 0)

	assert.True(t, codex.Due(path, now, 10*time.Minute), "no cache yet")

	run := func(context.Context) ([]byte, error) { return fixture(t, "plus.json"), nil }
	require.NoError(t, codex.Poll(t.Context(), run, path, now))

	assert.False(t, codex.Due(path, now.Add(5*time.Minute), 10*time.Minute))
	assert.True(t, codex.Due(path, now.Add(10*time.Minute), 10*time.Minute))
}
