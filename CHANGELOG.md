# Changelog

All notable changes to this project are documented here. Releases are cut with
SemVer tags; binaries ship via GitHub Releases (`oym-ai-jail update`).

## [Unreleased]

## [v0.4.1] - 2026-11-30

### Changed

- `oym-ai-jail shell` now uses a jail-safe minimal zsh startup by default:
  it keeps inherited `PATH`/environment but no longer sources the user's full
  `~/.zshrc`, avoiding noisy permission errors from protected shell state.
  The previous behavior remains available as `oym-ai-jail shell --full-rc`.

## [v0.4.0] - 2026-11-30

### Added

- Devin CLI as a fourth supported agent: `devin` is now a preset wrapper
  with access to its config, session state, caches and plans. Its
  self-updating binary dir (`~/.local/share/devin/cli/_versions`) is
  write-protected inside the jail — update Devin outside the jail. Devin's
  own opt-in `--sandbox` cannot nest inside the outer jail, same as codex.

## [v0.3.0] - 2026-11-30

### Added

- `expose_paths` config option: a deliberate opt-out of the built-in
  credential seals for builds that need plaintext-credential files (e.g.
  `~/.composer/auth.json` for private Packagist). Only affects the built-in
  baseline — your own `deny_read_paths` always win. `oym-ai-jail status`
  now lists all active credential seals and exposures.

### Fixed

- Path inputs in the setup TUI now render typed text consistently white —
  huh's default theme left the text color unset, so cursor lines and
  blurred fields inherited inconsistent colors.

## [v0.2.0] - 2026-11-25

### Changed

- `~/.config/gh` and `~/.config/glab-cli` are no longer unconditionally
  unreadable inside the jail. On macOS these tools keep tokens in the OS
  keychain — beyond Seatbelt's reach either way — so the deny broke `gh`
  and `glab` without protecting anything. The deny now applies only when a
  plaintext token is actually detected in the config file (e.g.
  `--insecure-storage` or missing keyring). Clean config dirs are opened
  read-only instead, so `glab`'s real macOS config location
  (`~/Library/Application Support/glab-cli`) is visible enough for the
  tool to work.

### Added

- Docker's `~/.docker/config.json` gets the same treatment: readable when
  credentials live in a `credsStore` helper, sealed when plaintext `auth`
  entries are found.
- `oym-ai-jail status` now warns about plaintext credentials it seals off,
  with the re-login hint that moves them into the macOS keychain.

## [v0.1.0] - 2026-11-25

### Added

- `oym-ai-jail` CLI: interactive TUI (huh), `run`, `shell`, `shell-init`,
  `status`, `print-profile`, `setup`, `update`, `uninstall`, `version`.
- macOS Seatbelt profiles generated from `~/.config/oym-ai-jail/config.yaml`:
  workspaces, `allow_workspace_read`/`allow_workspace_write`, `read_paths`,
  `write_paths`, `deny_read_paths` and per-agent config dirs — each agent sees
  only its own.
- Filesystem hardening: writable toolchain caches (go-build, npm/pnpm stores,
  cargo/gradle/maven/pub caches, Docker/OrbStack/Colima state) while anything
  on `PATH` or sourced by the shell stays read-only; executable dirs inside
  writable trees get write-denies that survive parent renames; credentials
  (`~/.config/gh` and friends, GPG keys) are not even readable.
- Agent presets for Claude Code (`claude`), Mistral Vibe (`vibe`) and OpenAI
  Codex (`codex`, with nested-sandbox workaround), plus `custom_agents`.
- Managed `~/.zshrc` block (`shell-init`) with migration of hand-installed
  `ai-shell` wrapper functions and `.oym-backup`/`.oym-backup-latest` backups.
- Fail-closed behaviour: a broken config emits blocking wrappers instead of
  running agents unjailed, and `AI_JAIL_ACTIVE` is verified with a real
  `sandbox-exec` probe rather than trusted.
- `install.sh` one-liner and GitHub Releases self-update, both verifying the
  release `CHECKSUM` (SHA-256).
