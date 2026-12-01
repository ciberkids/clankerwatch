// Copyright (c) Nicholas Fedor 2026 <nick@nickfedor.com>
// SPDX-License-Identifier: AGPL-3.0-or-later

package codex

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// maxCacheSize bounds the cache file. Real files are under a kilobyte.
const maxCacheSize = 64 << 10

// ErrNoCache indicates that the cache file does not exist yet.
var ErrNoCache = errors.New("codex usage has not been collected yet")

// ReadCache reads the cache file.
//
// Parameters:
//   - path: the cache file.
//
// Returns:
//   - Cache: the content.
//   - error: ErrNoCache for a missing file, otherwise the read or decode error.
func ReadCache(path string) (Cache, error) {
	file, err := os.Open(path) //nolint:gosec // The path is the daemon's own state directory.
	if errors.Is(err, os.ErrNotExist) {
		return Cache{}, ErrNoCache
	}

	if err != nil {
		return Cache{}, fmt.Errorf("open: %w", err)
	}

	defer func() { _ = file.Close() }()

	data, err := io.ReadAll(io.LimitReader(file, maxCacheSize))
	if err != nil {
		return Cache{}, fmt.Errorf("read: %w", err)
	}

	var cache Cache

	err = json.Unmarshal(data, &cache)
	if err != nil {
		return Cache{}, fmt.Errorf("decode: %w", err)
	}

	if cache.V != cacheVersion {
		return Cache{}, fmt.Errorf("%w: schema version %d", ErrNoCache, cache.V)
	}

	return cache, nil
}

// WriteCache replaces the cache file atomically.
//
// Parameters:
//   - path: the cache file.
//   - cache: the content.
//
// Returns:
//   - error: the write or rename error.
func WriteCache(path string, cache Cache) error {
	cache.V = cacheVersion

	data, err := json.Marshal(cache)
	if err != nil {
		return fmt.Errorf("encode: %w", err)
	}

	tmp, err := os.CreateTemp(filepath.Dir(path), ".codex-usage-*")
	if err != nil {
		return fmt.Errorf("create: %w", err)
	}

	_, err = tmp.Write(data)
	if err == nil {
		err = tmp.Close()
	} else {
		_ = tmp.Close()
	}

	if err == nil {
		err = os.Rename(tmp.Name(), path)
	}

	if err != nil {
		_ = os.Remove(tmp.Name())

		return fmt.Errorf("write: %w", err)
	}

	return nil
}

// FileSource reads the cache file, so the daemon can use it as a source.
type FileSource struct {
	// Path is the cache file.
	Path string
}

// Read returns the current cache content.
//
// Returns:
//   - Cache: the content.
//   - error: ErrNoCache for a missing file, otherwise the read or decode error.
func (s FileSource) Read() (Cache, error) { return ReadCache(s.Path) }
