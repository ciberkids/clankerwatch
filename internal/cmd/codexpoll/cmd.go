// Copyright (c) Nicholas Fedor 2026 <nick@nickfedor.com>
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package codexpoll implements `clankerwatch codex-poll`.
package codexpoll

import (
	"context"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/spf13/cobra"

	"github.com/nicholas-fedor/clankerwatch/internal/cmd/options"
	"github.com/nicholas-fedor/clankerwatch/internal/codex"
	"github.com/nicholas-fedor/clankerwatch/internal/config"
)

const (
	// stateDirMode is the mode of the state directory, if it has to be created.
	stateDirMode = 0o700
)

// NewCommand returns the codex-poll command.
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
		Use:   "codex-poll",
		Short: "Collect ChatGPT (Codex) usage for the daemon",
		Long: `Ask codex once for the account's rate limits and write them where the daemon reads them.

The daemon never starts codex itself: codex may rewrite its own login, which
the daemon's sandbox forbids. Run this from the clankerwatch-codex.timer user
unit, which wakes it every couple of minutes. It asks codex only once
codexInterval has passed since the last attempt, and does nothing,
successfully, while codex is off or codexMode is cache-only.`,
		Example: `# Collect once, by hand.
clankerwatch codex-poll --codex

# Run it every ten minutes.
systemctl --user enable --now clankerwatch-codex.timer`,
		Args: cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			cfg, err := resolve()
			if err != nil {
				return err
			}

			if !cfg.Codex {
				_, _ = fmt.Fprintln(stdout, "codex is off; nothing to collect")

				return nil
			}

			if cfg.CodexMode == config.ModeCacheOnly && !force {
				_, _ = fmt.Fprintln(stdout, "codex mode is cache-only; not running codex (use --force to run it once)")

				return nil
			}

			if !force && !codex.Due(cfg.CodexFile(), time.Now(), cfg.CodexInterval) {
				return nil
			}

			binary, err := codex.FindBinary(cfg.Home)
			if err != nil {
				return err
			}

			err = os.MkdirAll(cfg.StateDir, stateDirMode)
			if err != nil {
				return fmt.Errorf("create state directory: %w", err)
			}

			run := codex.ExecRunner(binary)

			err = codex.Poll(ctx, run, cfg.CodexFile(), time.Now())
			if err != nil {
				return err
			}

			_, _ = fmt.Fprintln(stdout, "wrote", cfg.CodexFile())

			return nil
		},
	}
	command.Flags().BoolVar(&force, "force", false, "run codex now, ignoring the interval and the cache-only mode")

	return command
}
