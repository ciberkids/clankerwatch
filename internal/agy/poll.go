// Copyright (c) Nicholas Fedor 2026 <nick@nickfedor.com>
// SPDX-License-Identifier: AGPL-3.0-or-later

package agy

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

// Runner runs agy and returns what it printed on standard output.
type Runner func(ctx context.Context) ([]byte, error)

// pollTimeout bounds one agy run. A cold start takes about fifteen seconds.
const pollTimeout = 90 * time.Second

// ErrNoAgy indicates that no agy binary was found.
var ErrNoAgy = errors.New("agy binary not found")

// FindBinary locates agy.
//
// Parameters:
//   - home: the user's home directory.
//
// Returns:
//   - string: the path found on PATH, or ~/.local/bin/agy, where its installer puts it.
//   - error: ErrNoAgy when neither exists.
func FindBinary(home string) (string, error) {
	path, err := exec.LookPath("agy")
	if err == nil {
		return path, nil
	}

	fallback := filepath.Join(home, ".local", "bin", "agy")

	info, statErr := os.Stat(fallback)
	if statErr == nil && !info.IsDir() {
		return fallback, nil
	}

	return "", ErrNoAgy
}

// ExecRunner returns a Runner that runs agy's /usage command.
//
// agy's own log goes to logFile, because it otherwise leaves a new log under
// ~/.gemini on every run.
//
// Parameters:
//   - binary: the agy executable.
//   - logFile: where agy writes its log.
//
// Returns:
//   - Runner: the runner.
func ExecRunner(binary, logFile string) Runner {
	return func(ctx context.Context) ([]byte, error) {
		ctx, cancel := context.WithTimeout(ctx, pollTimeout)
		defer cancel()

		var stdout bytes.Buffer

		cmd := exec.CommandContext(ctx, binary, "-p", "/usage", "--output-format", "json", "--log-file", logFile) //nolint:gosec // The binary is the user's own agy.
		cmd.Stdout = &stdout
		cmd.Stdin = nil

		err := cmd.Run()
		if err != nil {
			return nil, fmt.Errorf("run agy: %w", err)
		}

		return stdout.Bytes(), nil
	}
}

// Poll runs agy once and updates the cache file.
//
// A failed run keeps the last good buckets and records the error, so the
// widget can show old numbers as stale instead of dropping them.
//
// Parameters:
//   - ctx: cancellation.
//   - run: runs agy.
//   - path: the cache file.
//   - now: the time of the attempt.
//
// Returns:
//   - error: the failure, after it has been recorded in the cache.
func Poll(ctx context.Context, run Runner, path string, now time.Time) error {
	buckets, err := collect(ctx, run)
	if err == nil {
		return WriteCache(path, Cache{V: cacheVersion, FetchedAt: now, AttemptedAt: now, Error: "", Buckets: buckets})
	}

	previous, readErr := ReadCache(path)
	if readErr != nil {
		previous = Cache{V: cacheVersion, FetchedAt: time.Time{}, AttemptedAt: time.Time{}, Error: "", Buckets: nil}
	}

	previous.Error, previous.AttemptedAt = err.Error(), now

	writeErr := WriteCache(path, previous)
	if writeErr != nil {
		return errors.Join(err, writeErr)
	}

	return err
}

// collect runs agy and parses its output.
//
// Parameters:
//   - ctx: cancellation.
//   - run: runs agy.
//
// Returns:
//   - []Bucket: the quota limits.
//   - error: the run or parse error.
func collect(ctx context.Context, run Runner) ([]Bucket, error) {
	raw, err := run(ctx)
	if err != nil {
		return nil, err
	}

	return Parse(raw)
}

// Due reports whether agy should be asked now.
//
// Parameters:
//   - path: the cache file.
//   - now: the current time.
//   - interval: how long to wait after the last attempt.
//
// Returns:
//   - bool: true without a readable cache, or once interval has passed since
//     the last attempt, successful or not.
func Due(path string, now time.Time, interval time.Duration) bool {
	cache, err := ReadCache(path)
	if err != nil {
		return true
	}

	last := cache.AttemptedAt
	if last.IsZero() {
		last = cache.FetchedAt
	}

	return now.Sub(last) >= interval
}
