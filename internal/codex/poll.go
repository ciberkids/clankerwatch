// Copyright (c) Nicholas Fedor 2026 <nick@nickfedor.com>
// SPDX-License-Identifier: AGPL-3.0-or-later

package codex

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

// Runner asks codex for the account's rate limits and returns the JSON result.
type Runner func(ctx context.Context) ([]byte, error)

const (
	// pollTimeout bounds one codex run.
	pollTimeout = 60 * time.Second

	// maxLine bounds one line of the app server's output.
	maxLine = 1 << 20

	// requestID is the JSON-RPC id of the rate-limit request.
	requestID = 2

	// initializeID is the JSON-RPC id of the initialize request.
	initializeID = 1
)

var (
	// ErrNoCodex indicates that no codex binary was found.
	ErrNoCodex = errors.New("codex binary not found")

	// ErrRPC indicates an error answer from the app server.
	ErrRPC = errors.New("codex app server returned an error")

	// ErrClosed indicates that the app server ended before it answered.
	ErrClosed = errors.New("codex app server ended without an answer")
)

// FindBinary locates codex.
//
// Parameters:
//   - home: the user's home directory.
//
// Returns:
//   - string: the path found on PATH, or in the usual npm and local prefixes.
//   - error: ErrNoCodex when none exists.
func FindBinary(home string) (string, error) {
	path, err := exec.LookPath("codex")
	if err == nil {
		return path, nil
	}

	for _, dir := range []string{filepath.Join(home, ".npm-global", "bin"), filepath.Join(home, ".local", "bin")} {
		candidate := filepath.Join(dir, "codex")

		info, statErr := os.Stat(candidate)
		if statErr == nil && !info.IsDir() {
			return candidate, nil
		}
	}

	return "", ErrNoCodex
}

// ExecRunner returns a Runner that starts `codex app-server`, asks it for
// account/rateLimits/read over standard input and output, and stops it.
//
// Parameters:
//   - binary: the codex executable.
//
// Returns:
//   - Runner: the runner.
func ExecRunner(binary string) Runner {
	return func(ctx context.Context) ([]byte, error) {
		ctx, cancel := context.WithTimeout(ctx, pollTimeout)
		defer cancel()

		cmd := exec.CommandContext(ctx, binary, "app-server") //nolint:gosec // The binary is the user's own codex.

		stdin, err := cmd.StdinPipe()
		if err != nil {
			return nil, fmt.Errorf("open codex input: %w", err)
		}

		stdout, err := cmd.StdoutPipe()
		if err != nil {
			return nil, fmt.Errorf("open codex output: %w", err)
		}

		err = cmd.Start()
		if err != nil {
			return nil, fmt.Errorf("start codex: %w", err)
		}

		defer func() {
			cancel()

			_ = cmd.Wait()
		}()

		return converse(stdin, stdout)
	}
}

// converse speaks the app server's line-delimited JSON-RPC.
//
// Parameters:
//   - in: the app server's standard input.
//   - out: the app server's standard output.
//
// Returns:
//   - []byte: the result of the rate-limit request.
//   - error: a transport error, ErrRPC, or ErrClosed.
func converse(in io.WriteCloser, out io.Reader) ([]byte, error) {
	defer func() { _ = in.Close() }()

	type message struct {
		Method string         `json:"method"`
		Params map[string]any `json:"params,omitempty"`
		ID     int            `json:"id,omitempty"`
	}

	for _, msg := range []message{
		{Method: "initialize", ID: initializeID, Params: map[string]any{
			"clientInfo": map[string]any{"name": "clankerwatch", "version": "1"},
		}},
		{Method: "initialized"},
		{Method: "account/rateLimits/read", ID: requestID},
	} {
		line, err := json.Marshal(msg)
		if err != nil {
			return nil, fmt.Errorf("encode request: %w", err)
		}

		_, err = in.Write(append(line, '\n'))
		if err != nil {
			return nil, fmt.Errorf("write request: %w", err)
		}
	}

	scanner := bufio.NewScanner(out)
	scanner.Buffer(nil, maxLine)

	for scanner.Scan() {
		var reply struct {
			Error  *struct{ Message string } `json:"error"`
			Result json.RawMessage           `json:"result"`
			ID     *int                      `json:"id"`
		}

		if json.Unmarshal(bytes.TrimSpace(scanner.Bytes()), &reply) != nil || reply.ID == nil || *reply.ID != requestID {
			continue
		}

		if reply.Error != nil {
			return nil, fmt.Errorf("%w: %s", ErrRPC, reply.Error.Message)
		}

		return reply.Result, nil
	}

	err := scanner.Err()
	if err != nil {
		return nil, fmt.Errorf("read codex output: %w", err)
	}

	return nil, ErrClosed
}

// Poll asks codex once and updates the cache file.
//
// A failed run keeps the last good limits and records the error, so the
// widget can show old numbers as stale instead of dropping them.
//
// Parameters:
//   - ctx: cancellation.
//   - run: asks codex.
//   - path: the cache file.
//   - now: the time of the attempt.
//
// Returns:
//   - error: the failure, after it has been recorded in the cache.
func Poll(ctx context.Context, run Runner, path string, now time.Time) error {
	plan, limits, err := collect(ctx, run)
	if err == nil {
		return WriteCache(path, Cache{V: cacheVersion, FetchedAt: now, AttemptedAt: now, Error: "", Plan: plan, Limits: limits})
	}

	previous, readErr := ReadCache(path)
	if readErr != nil {
		previous = Cache{V: cacheVersion, FetchedAt: time.Time{}, AttemptedAt: time.Time{}, Error: "", Plan: "", Limits: nil}
	}

	previous.Error, previous.AttemptedAt = err.Error(), now

	writeErr := WriteCache(path, previous)
	if writeErr != nil {
		return errors.Join(err, writeErr)
	}

	return err
}

// collect asks codex and parses the answer.
//
// Parameters:
//   - ctx: cancellation.
//   - run: asks codex.
//
// Returns:
//   - string: the plan.
//   - []Limit: the limits.
//   - error: the run or parse error.
func collect(ctx context.Context, run Runner) (string, []Limit, error) {
	raw, err := run(ctx)
	if err != nil {
		return "", nil, err
	}

	return Parse(raw)
}

// Due reports whether codex should be asked now.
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
