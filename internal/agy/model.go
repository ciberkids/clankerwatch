// Copyright (c) Nicholas Fedor 2026 <nick@nickfedor.com>
// SPDX-License-Identifier: AGPL-3.0-or-later

package agy

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/nicholas-fedor/clankerwatch/internal/usage"
)

// Window names as agy reports them.
const (
	windowFiveHour = "5h"
	windowWeekly   = "weekly"

	// barGroup is the Bar.Group of every Gemini bar.
	barGroup = "gemini"

	// Provider is the Bar.Provider of every agy bar.
	Provider = "antigravity"

	// idPrefix keeps Gemini alert IDs apart from Claude's.
	idPrefix = "agy:"

	// cacheVersion is the cache file's schema version.
	cacheVersion = 1

	// percentScale converts a fraction to a percentage.
	percentScale = 100
)

var (
	// ErrNotSuccess indicates that agy did not report success.
	ErrNotSuccess = errors.New("agy did not report success")

	// ErrNoBuckets indicates output without any usable quota bucket.
	ErrNoBuckets = errors.New("agy reported no quota buckets")
)

// Bucket is one quota limit of one model group.
type Bucket struct {
	// ResetsAt is when the window resets, or zero when agy reports none.
	ResetsAt time.Time `json:"resetsAt"`

	// ID is agy's identifier, such as gemini-5h.
	ID string `json:"id"`

	// Group is the model group's name, such as "Gemini Models".
	Group string `json:"group"`

	// Window is 5h or weekly.
	Window string `json:"window"`

	// Remaining is the fraction left, from 0 to 1.
	Remaining float64 `json:"remaining"`
}

// Cache is the file `clankerwatch agy-poll` writes.
type Cache struct {
	// FetchedAt is when the Buckets were read, which is the last success.
	FetchedAt time.Time `json:"fetchedAt"`

	// AttemptedAt is when agy was last asked, successfully or not. It lets the
	// poller wait out the interval after a failure instead of retrying at once.
	AttemptedAt time.Time `json:"attemptedAt"`

	// Error is why the last attempt failed, or empty. Buckets then hold the
	// last good reading.
	Error string `json:"error"`

	// Buckets are the quota limits.
	Buckets []Bucket `json:"buckets"`

	// V is the schema version.
	V int `json:"v"`
}

// output is the part of agy's JSON output that matters here.
type output struct {
	Command struct {
		Data struct {
			Groups []struct {
				Name    string `json:"name"`
				Buckets []struct {
					ID        string  `json:"id"`
					Window    string  `json:"window"`
					ResetTime string  `json:"reset_time"`
					Remaining float64 `json:"remaining_fraction"`
				} `json:"buckets"`
			} `json:"groups"`
		} `json:"data"`
	} `json:"command"`
	Status string `json:"status"`
}

// Parse reads the output of `agy -p /usage --output-format json`.
//
// Parameters:
//   - raw: agy's standard output.
//
// Returns:
//   - []Bucket: every bucket, with a zero ResetsAt where agy reports the epoch.
//   - error: the decoding error, ErrNotSuccess, or ErrNoBuckets.
func Parse(raw []byte) ([]Bucket, error) {
	var out output

	err := json.Unmarshal(raw, &out)
	if err != nil {
		return nil, fmt.Errorf("decode agy output: %w", err)
	}

	if out.Status != "SUCCESS" {
		return nil, fmt.Errorf("%w: status %q", ErrNotSuccess, out.Status)
	}

	var buckets []Bucket

	for _, group := range out.Command.Data.Groups {
		for _, raw := range group.Buckets {
			if raw.Window != windowFiveHour && raw.Window != windowWeekly {
				continue
			}

			bucket := Bucket{
				ID:        raw.ID,
				Group:     group.Name,
				Window:    raw.Window,
				Remaining: math.Min(math.Max(raw.Remaining, 0), 1),
				ResetsAt:  time.Time{},
			}

			// agy reports the Unix epoch for a window that is not running.
			parsed, err := time.Parse(time.RFC3339, raw.ResetTime)
			if err == nil && parsed.Unix() > 0 {
				bucket.ResetsAt = parsed
			}

			buckets = append(buckets, bucket)
		}
	}

	if len(buckets) == 0 {
		return nil, ErrNoBuckets
	}

	return buckets, nil
}

// Bars turns buckets into display bars.
//
// A bucket without a reset time belongs to a group that is not in use, so it
// is left out rather than shown as a permanent 0%.
//
// Parameters:
//   - buckets: the quota limits.
//
// Returns:
//   - []usage.Bar: the bars, five-hour windows first within each group.
func Bars(buckets []Bucket) []usage.Bar {
	var bars []usage.Bar

	ordered := slices.Clone(buckets)
	slices.SortStableFunc(ordered, func(a, b Bucket) int {
		return cmp.Compare(windowRank(a.Window), windowRank(b.Window))
	})

	for _, bucket := range ordered {
		if bucket.ResetsAt.IsZero() {
			continue
		}

		prefix := groupPrefix(bucket.Group)

		short, label := prefix+"7d", bucket.Group+" · weekly"
		if bucket.Window == windowFiveHour {
			short, label = prefix+"5h", bucket.Group+" · 5-hour"
		}

		bars = append(bars, usage.Bar{
			ResetsAt: bucket.ResetsAt,
			ID:       idPrefix + bucket.ID,
			Kind:     "agy_" + bucket.Window,
			Group:    barGroup,
			Provider: Provider,
			Label:    label,
			Short:    short,
			Severity: "",
			Percent:  math.Round((1-bucket.Remaining)*percentScale*10) / 10, //nolint:mnd // One decimal place.
			Headline: false,
			Credit:   false,
		})
	}

	return bars
}

// windowRank orders five-hour windows before weekly ones.
//
// Parameters:
//   - window: 5h or weekly.
//
// Returns:
//   - int: 0 for 5h, 1 otherwise.
func windowRank(window string) int {
	if window == windowFiveHour {
		return 0
	}

	return 1
}

// groupPrefix is the panel prefix of a model group: none for the Gemini models,
// whose provider icon says enough, and "3P " for the third-party ones (Claude
// and GPT through agy).
//
// Parameters:
//   - group: the group's name.
//
// Returns:
//   - string: the prefix.
func groupPrefix(group string) string {
	if strings.HasPrefix(group, "Gemini") {
		return ""
	}

	return "3P "
}
