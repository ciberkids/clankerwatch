// Copyright (c) Nicholas Fedor 2026 <nick@nickfedor.com>
// SPDX-License-Identifier: AGPL-3.0-or-later

package codex

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/nicholas-fedor/clankerwatch/internal/usage"
)

const (
	// Provider is the Bar.Provider of every Codex bar.
	Provider = "codex"

	// idPrefix keeps Codex alert IDs apart from the other providers'.
	idPrefix = "codex:"

	// cacheVersion is the cache file's schema version.
	cacheVersion = 1

	// primaryID is the limit ID of the account's own limits.
	primaryID = "codex"

	// percentScale converts a fraction to a percentage.
	percentScale = 100

	// minutesPerHour and minutesPerDay convert window lengths for labels.
	minutesPerHour = 60
	minutesPerDay  = 24 * minutesPerHour

	// weeklyMinutes is the length of the weekly window.
	weeklyMinutes = 7 * minutesPerDay

	// hundredth rounds to one decimal place.
	decimalScale = 10
)

// ErrNoLimits indicates a response without any usable limit, which is what an
// account with neither rate-limit windows nor a spend limit returns.
var ErrNoLimits = errors.New("codex reported no usage limits for this account")

// Limit is one limit of the account, already reduced to what the widget shows.
type Limit struct {
	// ResetsAt is when the limit resets, or zero when unknown.
	ResetsAt time.Time `json:"resetsAt"`

	// ID identifies the limit, such as codex:primary or codex:spend.
	ID string `json:"id"`

	// Kind is primary, secondary or spend.
	Kind string `json:"kind"`

	// Label is the popup's name for the limit.
	Label string `json:"label"`

	// Short is the panel's name for the limit.
	Short string `json:"short"`

	// Percent is how much is used, from 0 to 100.
	Percent float64 `json:"percent"`
}

// Cache is the file `clankerwatch codex-poll` writes.
type Cache struct {
	// FetchedAt is when the Limits were read, which is the last success.
	FetchedAt time.Time `json:"fetchedAt"`

	// AttemptedAt is when codex was last asked, successfully or not. It lets the
	// poller wait out the interval after a failure instead of retrying at once.
	AttemptedAt time.Time `json:"attemptedAt"`

	// Error is why the last attempt failed, or empty. Limits then hold the
	// last good reading.
	Error string `json:"error"`

	// Plan is the account's plan, such as plus or business.
	Plan string `json:"plan"`

	// Limits are the usage limits.
	Limits []Limit `json:"limits"`

	// V is the schema version.
	V int `json:"v"`
}

// window is a rate-limit window as codex reports it.
type window struct {
	UsedPercent        float64 `json:"usedPercent"`
	WindowDurationMins *int64  `json:"windowDurationMins"`
	ResetsAt           *int64  `json:"resetsAt"`
}

// spend is a spend limit as codex reports it. Its amounts are strings.
type spend struct {
	Limit            string   `json:"limit"`
	Used             string   `json:"used"`
	RemainingPercent *float64 `json:"remainingPercent"`
	ResetsAt         *int64   `json:"resetsAt"`
}

// snapshot is one limit family of the response.
type snapshot struct {
	LimitID         *string `json:"limitId"`
	LimitName       *string `json:"limitName"`
	PlanType        *string `json:"planType"`
	Primary         *window `json:"primary"`
	Secondary       *window `json:"secondary"`
	IndividualLimit *spend  `json:"individualLimit"`
}

// response is the part of account/rateLimits/read's result that matters here.
// It deliberately has no field for the account id, so that it can never reach
// the cache file.
type response struct {
	RateLimits        *snapshot           `json:"rateLimits"`
	RateLimitsByLimit map[string]snapshot `json:"rateLimitsByLimitId"`
}

// Parse reads the result of codex's account/rateLimits/read call.
//
// Parameters:
//   - raw: the JSON result object.
//
// Returns:
//   - string: the plan name, possibly empty.
//   - []Limit: the limits, the account's own first.
//   - error: the decoding error or ErrNoLimits.
func Parse(raw []byte) (string, []Limit, error) {
	var resp response

	err := json.Unmarshal(raw, &resp)
	if err != nil {
		return "", nil, fmt.Errorf("decode codex output: %w", err)
	}

	families := resp.RateLimitsByLimit
	if len(families) == 0 && resp.RateLimits != nil {
		families = map[string]snapshot{primaryID: *resp.RateLimits}
	}

	ids := make([]string, 0, len(families))
	for id := range families {
		ids = append(ids, id)
	}

	// The account's own limits come first, the others by name.
	slices.SortFunc(ids, func(a, b string) int {
		switch {
		case a == b:
			return 0
		case a == primaryID:
			return -1
		case b == primaryID:
			return 1
		}

		return strings.Compare(a, b)
	})

	var (
		plan   string
		limits []Limit
	)

	for _, id := range ids {
		family := families[id]

		if plan == "" && family.PlanType != nil {
			plan = *family.PlanType
		}

		limits = append(limits, familyLimits(id, family)...)
	}

	if len(limits) == 0 {
		return plan, nil, ErrNoLimits
	}

	return plan, limits, nil
}

// familyLimits turns one limit family into limits.
//
// Parameters:
//   - id: the family's id, "codex" for the account's own.
//   - family: the family.
//
// Returns:
//   - []Limit: the family's windows and spend limit.
func familyLimits(id string, family snapshot) []Limit {
	var (
		limits []Limit
		prefix string
		name   string
	)

	if id != primaryID {
		prefix = id + ":"
		name = id

		if family.LimitName != nil && *family.LimitName != "" {
			name = *family.LimitName
		}

		name += " · "
	}

	for _, entry := range []struct {
		window *window
		kind   string
	}{{family.Primary, "primary"}, {family.Secondary, "secondary"}} {
		if entry.window == nil {
			continue
		}

		label, short := windowNames(entry.window.WindowDurationMins, entry.kind)

		limits = append(limits, Limit{
			ResetsAt: epoch(entry.window.ResetsAt),
			ID:       idPrefix + prefix + entry.kind,
			Kind:     entry.kind,
			Label:    name + label,
			Short:    short,
			Percent:  clampPercent(entry.window.UsedPercent),
		})
	}

	if limit := family.IndividualLimit; limit != nil {
		percent, ok := spendPercent(limit)
		if ok {
			limits = append(limits, Limit{
				ResetsAt: epoch(limit.ResetsAt),
				ID:       idPrefix + prefix + "spend",
				Kind:     "spend",
				Label:    name + "Credit limit",
				Short:    "Cr",
				Percent:  percent,
			})
		}
	}

	return limits
}

// spendPercent computes how much of a spend limit is used.
//
// Parameters:
//   - limit: the spend limit.
//
// Returns:
//   - float64: the used percentage.
//   - bool: false when the limit says nothing usable.
func spendPercent(limit *spend) (float64, bool) {
	total, totalErr := strconv.ParseFloat(limit.Limit, 64)
	used, usedErr := strconv.ParseFloat(limit.Used, 64)

	if totalErr == nil && usedErr == nil && total > 0 {
		return clampPercent(used / total * percentScale), true
	}

	if limit.RemainingPercent != nil {
		return clampPercent(percentScale - *limit.RemainingPercent), true
	}

	return 0, false
}

// windowNames names a rate-limit window by its length.
//
// Parameters:
//   - minutes: the window length, nil when unknown.
//   - kind: primary or secondary.
//
// Returns:
//   - string: the popup label.
//   - string: the panel label.
func windowNames(minutes *int64, kind string) (string, string) {
	if minutes == nil || *minutes <= 0 {
		if kind == "primary" {
			return "Usage limit", "Cx"
		}

		return "Weekly usage limit", "Cx 7d"
	}

	switch mins := *minutes; {
	case mins == weeklyMinutes:
		return "Weekly", "7d"
	case mins%minutesPerDay == 0:
		days := mins / minutesPerDay

		return fmt.Sprintf("%d-day", days), fmt.Sprintf("%dd", days)
	case mins%minutesPerHour == 0:
		hours := mins / minutesPerHour

		return fmt.Sprintf("%d-hour", hours), fmt.Sprintf("%dh", hours)
	default:
		return fmt.Sprintf("%d-minute", mins), fmt.Sprintf("%dm", mins)
	}
}

// epoch converts a Unix time, nil or not positive for none.
//
// Parameters:
//   - seconds: the Unix time.
//
// Returns:
//   - time.Time: the time, zero for none.
func epoch(seconds *int64) time.Time {
	if seconds == nil || *seconds <= 0 {
		return time.Time{}
	}

	return time.Unix(*seconds, 0)
}

// clampPercent keeps a percentage in range and rounds it to one decimal.
//
// Parameters:
//   - percent: the raw percentage.
//
// Returns:
//   - float64: the clamped, rounded percentage.
func clampPercent(percent float64) float64 {
	return math.Round(math.Min(math.Max(percent, 0), percentScale)*decimalScale) / decimalScale
}

// Bars turns limits into display bars.
//
// Parameters:
//   - limits: the limits.
//
// Returns:
//   - []usage.Bar: the bars, in the order given.
func Bars(limits []Limit) []usage.Bar {
	bars := make([]usage.Bar, 0, len(limits))

	for _, limit := range limits {
		bars = append(bars, usage.Bar{
			ResetsAt: limit.ResetsAt,
			ID:       limit.ID,
			Kind:     "codex_" + limit.Kind,
			Group:    Provider,
			Provider: Provider,
			Label:    limit.Label,
			Short:    limit.Short,
			Severity: "",
			Percent:  limit.Percent,
			Headline: false,
			Credit:   false,
		})
	}

	return bars
}
