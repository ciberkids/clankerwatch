// Copyright (c) Nicholas Fedor 2026 <nick@nickfedor.com>
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package agypoll implements `clankerwatch agy-poll`.
package agypoll

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/spf13/cobra"

	"github.com/nicholas-fedor/clankerwatch/internal/agy"
	"github.com/nicholas-fedor/clankerwatch/internal/cmd/options"
	"github.com/nicholas-fedor/clankerwatch/internal/config"
)

const (
	// stateDirMode is the mode of the state directory, if it has to be created.
	stateDirMode = 0o700

	// logFileMode is the mode of agy's log file.
	logFileMode = 0o600

	// logFileName is where agy's own log goes, so it does not pile up under ~/.gemini.
	logFileName = "agy.log"
)

// NewCommand returns the agy-poll command.
//
// Parameters:
//   - ctx: cancellation.
//   - resolve: resolves the settings.
//   - stdout: where the summary is written.
//
// Returns:
//   - *cobra.Command: the command.
func NewCommand(ctx context.Context, resolve options.Resolve, stdout io.Writer) *cobra.Command {
	force := false

	command := &cobra.Command{
		Use:   "agy-poll",
		Short: "Collect Antigravity (agy) usage for the daemon",
		Long: `Run agy once, read its quota, and write the result where the daemon reads it.

The daemon never starts agy itself: agy starts a language server and may
rewrite its own login, which the daemon's sandbox forbids. Run this from the
clankerwatch-agy.timer user unit, which wakes it every couple of minutes. It
runs agy only once geminiInterval has passed since the last attempt, and does
nothing, successfully, while gemini is off or geminiMode is cache-only.`,
		Example: `# Collect once, by hand.
clankerwatch agy-poll --gemini

# Run it every ten minutes.
systemctl --user enable --now clankerwatch-agy.timer`,
		Args: cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			cfg, err := resolve()
			if err != nil {
				return err
			}

			if !cfg.Gemini {
				_, _ = fmt.Fprintln(stdout, "gemini is off; nothing to collect")

				return nil
			}

			if cfg.GeminiMode == config.ModeCacheOnly && !force {
				_, _ = fmt.Fprintln(stdout, "gemini mode is cache-only; not running agy (use --force to run it once)")

				return nil
			}

			if !force && !agy.Due(cfg.GeminiFile(), time.Now(), cfg.GeminiInterval) {
				return nil
			}

			binary, err := agy.FindBinary(cfg.Home)
			if err != nil {
				return err
			}

			err = os.MkdirAll(cfg.StateDir, stateDirMode)
			if err != nil {
				return fmt.Errorf("create state directory: %w", err)
			}

			// agy appends to its log, so start each run with an empty file.
			logFile := filepath.Join(cfg.StateDir, logFileName)

			err = os.WriteFile(logFile, nil, logFileMode)
			if err != nil {
				return fmt.Errorf("reset agy log: %w", err)
			}

			run := agy.ExecRunner(binary, logFile)

			err = agy.Poll(ctx, run, cfg.GeminiFile(), time.Now())
			if err != nil {
				return err
			}

			_, _ = fmt.Fprintln(stdout, "wrote", cfg.GeminiFile())

			return nil
		},
	}
	command.Flags().BoolVar(&force, "force", false, "run agy now, ignoring the interval and the cache-only mode")

	return command
}
