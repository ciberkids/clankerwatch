<!-- markdownlint-disable MD024 -->
# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- ChatGPT (Codex) usage source and a user-chosen panel selection
- Per-provider settings for Antigravity (geminiMode, geminiInterval)
- Add Antigravity (agy) as a second usage source with per-provider UI

### Fixed

- No horizontal scroll bar in the popup
- Popup sections scroll instead of being cut off with three providers
- Panel picker never strands slots; synthetic Codex test data

### Changed

- Merge feature/gemini-source: Antigravity (agy) usage source with per-provider UI

### Documentation

- Document every feature in the README
- Publish the Hugo site to GitHub Pages from the fork
- Rewrite README for the multi-provider fork

### Chores

- **deps:** Update sigstore/cosign-installer action to v4.1.4 by @renovate[bot]
- **deps:** Update github/codeql-action action to v4.39.5 by @renovate[bot]
- **deps:** Update anchore/sbom-action action to v0.24.4 by @renovate[bot]
- **deps:** Update github/codeql-action action to v4.39.4 by @renovate[bot]
- **deps:** Update ossf/scorecard-action action to v2.6.0 by @renovate[bot]
- **deps:** Update step-security/harden-runner action to v2.23.0 by @renovate[bot]

### New Contributors

- @ made their first contribution

## [0.1.4] - 2026-11-18

### Documentation

- Add a contributing guide by @nicholas-fedor

### Chores

- **task:** Add a task that tags the next release by @nicholas-fedor
- **deps:** Update actions/setup-go action to v7.1.0 by @renovate[bot]
- **deps:** Update go module directive to v1.27.4 by @renovate[bot]
- **deps:** Update peter-evans/create-pull-request action to v8.1.3 by @renovate[bot]
- **deps:** Update go module directive to v1.27.4 by @renovate[bot]
- **deps:** Update module golang.org/x/sys to v0.50.0 by @renovate[bot]
- **deps:** Update peter-evans/create-pull-request action to v8.1.2 by @renovate[bot]
- **deps:** Update step-security/harden-runner action to v2.22.4 by @renovate[bot]

## [0.1.3] - 2026-11-06

### Fixed

- **engine:** Use the current plan names by @nicholas-fedor
- **plasmoid:** Show the limits the account has in the panel by @nicholas-fedor

### Chores

- **deps:** Update module github.com/spf13/pflag to v1.1.0 by @renovate[bot]
- **deps:** Update module go.yaml.in/yaml/v4 to v4.0.0 by @renovate[bot]
- **deps:** Update sigstore/cosign-installer action to v4.1.3 by @renovate[bot]
- **deps:** Update github/codeql-action action to v4.39.3 by @renovate[bot]
- **deps:** Update github/codeql-action action to v4.39.2 by @renovate[bot]
- **deps:** Update module go.yaml.in/yaml/v4 to v4.0.0-rc.9 by @renovate[bot]
- **deps:** Update module go.yaml.in/yaml/v4 to v4.0.0-rc.8 by @renovate[bot]
- **deps:** Update module go.yaml.in/yaml/v4 to v4.0.0-rc.7 by @renovate[bot]
- **deps:** Update module go.yaml.in/yaml/v3 to v3.0.6 by @renovate[bot]
- **deps:** Update step-security/harden-runner action to v2.22.3 by @renovate[bot]

## [0.1.2] - 2026-10-25

### Fixed

- **claudecode:** Redact secrets used as json map keys by @nicholas-fedor

### Chores

- **deps:** Update securego/gosec action to v2.30.0 by @renovate[bot]
- **deps:** Update nicholas-fedor/govulncheck-action action to v1.1.2 by @renovate[bot]
- **deps:** Update github/codeql-action action to v4.39.1 by @renovate[bot]
- **deps:** Update go module directive to v1.27.3 by @renovate[bot]
- **deps:** Update go module directive to v1.27.3 by @renovate[bot]
- **deps:** Update step-security/harden-runner action to v2.22.2 by @renovate[bot]
- **deps:** Update github/codeql-action action to v4.39.0 by @renovate[bot]
- **deps:** Update module github.com/stretchr/objx to v0.8.0 by @renovate[bot]
- **deps:** Update module github.com/godbus/dbus/v5 to v5.2.4 by @renovate[bot]
- **deps:** Update module github.com/stretchr/objx to v0.7.0 by @renovate[bot]
- **deps:** Update goreleaser/goreleaser-action action to v7.3.0 by @renovate[bot]
- **deps:** Update nicholas-fedor/govulncheck-action action to v1.1.1 by @renovate[bot]
- **deps:** Update ossf/scorecard-action action to v2.5.0 by @renovate[bot]
- **deps:** Update module github.com/godbus/dbus/v5 to v5.2.3 by @renovate[bot]
- **deps:** Update nicholas-fedor/govulncheck-action action to v1.1.0 by @renovate[bot]
- **deps:** Update module golang.org/x/sys to v0.49.0 by @renovate[bot]
- **deps:** Update go module directive to v1.27.2 by @renovate[bot]
- **deps:** Update step-security/harden-runner action to v2.22.1 by @renovate[bot]
- **deps:** Update go module directive to v1.27.2 by @renovate[bot]
- **deps:** Update nicholas-fedor/actionlint-action action to v1.0.19 by @renovate[bot]
- **deps:** Update github/codeql-action action to v4.38.3 by @renovate[bot]
- **deps:** Update actions/upload-artifact action to v7.0.2 by @renovate[bot]

### New Contributors

- @renovate[bot] made their first contribution

## [0.1.1] - 2026-10-07

### Fixed

- **systemd:** Stop restarting on an invalid settings file by @nicholas-fedor

### New Contributors

- @github-actions[bot] made their first contribution

## [0.1.0] - 2026-10-07

### Added

- Add claude code usage monitoring for kde plasma by @nicholas-fedor

### Documentation

- **changelog:** Consolidate changelog for initial release by @nicholas-fedor

### New Contributors

- @nicholas-fedor made their first contribution

## Compare Releases

- [unreleased](https://github.com/ciberkids/clankerwatch/compare/v0.1.4...HEAD)
- [0.1.4](https://github.com/ciberkids/clankerwatch/compare/v0.1.3...v0.1.4)
- [0.1.3](https://github.com/ciberkids/clankerwatch/compare/v0.1.2...v0.1.3)
- [0.1.2](https://github.com/ciberkids/clankerwatch/compare/v0.1.1...v0.1.2)
- [0.1.1](https://github.com/ciberkids/clankerwatch/compare/v0.1.0...v0.1.1)

<!-- generated by git-cliff -->
