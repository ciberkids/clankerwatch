// Copyright (c) Nicholas Fedor 2026 <nick@nickfedor.com>
// SPDX-License-Identifier: AGPL-3.0-or-later

package agy_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/nicholas-fedor/clankerwatch/internal/agy"
)

func sample(t *testing.T) []byte {
	t.Helper()

	data, err := os.ReadFile(filepath.Join("testdata", "usage.json"))
	if err != nil {
		t.Fatal(err)
	}

	return data
}

func TestParseAndBars(t *testing.T) {
	t.Parallel()

	buckets, err := agy.Parse(sample(t))
	if err != nil {
		t.Fatal(err)
	}

	if len(buckets) != 4 {
		t.Fatalf("got %d buckets, want 4", len(buckets))
	}

	bars := agy.Bars(buckets)
	if len(bars) != 2 {
		t.Fatalf("got %d bars, want 2 (groups without a reset time are dropped)", len(bars))
	}

	byID := map[string]float64{}
	for _, bar := range bars {
		byID[bar.ID] = bar.Percent
	}

	if got := byID["agy:gemini-5h"]; got != 99.7 {
		t.Errorf("5h percent used = %v, want 99.7", got)
	}

	if got := byID["agy:gemini-weekly"]; got != 30.1 {
		t.Errorf("weekly percent used = %v, want 30.1", got)
	}
}

func TestParseRejects(t *testing.T) {
	t.Parallel()

	for name, input := range map[string]string{
		"not json":   "nope",
		"failure":    `{"status":"ERROR"}`,
		"no buckets": `{"status":"SUCCESS","command":{"data":{"groups":[]}}}`,
	} {
		_, err := agy.Parse([]byte(input))
		if err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
}

func TestPollKeepsLastGoodReading(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "agy-usage.json")
	now := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)

	good := func(context.Context) ([]byte, error) { return sample(t), nil }

	err := agy.Poll(context.Background(), good, path, now)
	if err != nil {
		t.Fatal(err)
	}

	bad := func(context.Context) ([]byte, error) { return nil, errors.New("boom") }

	err = agy.Poll(context.Background(), bad, path, now.Add(time.Hour))
	if err == nil {
		t.Fatal("want the failure returned")
	}

	cache, err := agy.ReadCache(path)
	if err != nil {
		t.Fatal(err)
	}

	if cache.Error == "" || len(cache.Buckets) != 4 || !cache.FetchedAt.Equal(now) {
		t.Errorf("failed poll must keep the old reading and note the error, got %+v", cache)
	}
}

func TestReadCacheMissing(t *testing.T) {
	t.Parallel()

	_, err := agy.ReadCache(filepath.Join(t.TempDir(), "none.json"))
	if !errors.Is(err, agy.ErrNoCache) {
		t.Fatalf("got %v, want ErrNoCache", err)
	}
}

func TestDueWaitsOutTheIntervalAfterAFailure(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "agy-usage.json")
	now := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)

	if !agy.Due(path, now, 10*time.Minute) {
		t.Fatal("a missing cache is always due")
	}

	good := func(context.Context) ([]byte, error) { return sample(t), nil }
	bad := func(context.Context) ([]byte, error) { return nil, errors.New("boom") }

	_ = agy.Poll(context.Background(), good, path, now)

	if agy.Due(path, now.Add(5*time.Minute), 10*time.Minute) {
		t.Error("not due five minutes after a success")
	}

	_ = agy.Poll(context.Background(), bad, path, now.Add(20*time.Minute))

	if agy.Due(path, now.Add(25*time.Minute), 10*time.Minute) {
		t.Error("a failure must not be retried before the interval passes")
	}

	if !agy.Due(path, now.Add(31*time.Minute), 10*time.Minute) {
		t.Error("due once the interval has passed since the failed attempt")
	}
}
