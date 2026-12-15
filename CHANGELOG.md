# Changelog

All notable changes to this project are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow
[Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [1.0.0] - 2026-12-15

First public release. Prebuilt archives for Linux and macOS (amd64, arm64) are
attached to the tag, with a `checksums.txt` holding their SHA-256 digests.

### Added

- `split` mode, the default: stdin is tokenized into keys, OpenKey's U+202F
  placeholder and the single backspace paired with it are dropped, and each
  remaining key is written to the wrapped program's pty separately with a
  minimum delay between writes.
- `coalesce` mode: cancels "printable character then backspace" pairs inside a
  read and writes the remainder in one go, without the per-key delay.
- `off` mode: keeps the pty, resize handling, and debug logging, and passes
  input through unchanged.
- `KIRO_IMEFIX_COMMAND`, `KIRO_IMEFIX_MODE`, `KIRO_IMEFIX_DELAY_MS`,
  `KIRO_IMEFIX_KEEP_DUMMY`, and `KIRO_IMEFIX_DEBUG` environment variables for
  configuration.
- `--kiro-imefix-help` and `--kiro-imefix-version` for the tool's own help and
  version output.
- `KIRO_IMEFIX_DEBUG` writes one line per read from stdin to a file created with
  mode 0600, for diagnosing input problems.
- When stdin or stdout is not a terminal, kiro-imefix replaces itself with the
  wrapped program instead of allocating a pty, so pipes and scripts are
  unaffected.
- CI on Linux and macOS (build, vet, race tests, lint, cross-compilation) and a
  tag-driven release workflow using GoReleaser.

### Changed

- Breaking: kiro-imefix no longer parses command-line options. All arguments are
  passed to the wrapped program, so `kiro-imefix --help` prints kiro-cli's help.
  Configuration moved to the `KIRO_IMEFIX_*` environment variables.
- Restructured into `cmd/kiro-imefix` (CLI, pty handling, configuration) and
  `internal/input` (tokenizer, U+202F filter, coalescing).
- Binary, archives, module path, and environment variables all use the
  `kiro-imefix` name (`KIRO_IMEFIX_*`).

### Fixed

- kiro-imefix refuses to run itself when a symlink or binary named `kiro-cli` on
  `PATH` points at the kiro-imefix executable.

[Unreleased]: https://github.com/luandnh/kiro-imefix/compare/v1.0.0...HEAD
[1.0.0]: https://github.com/luandnh/kiro-imefix/releases/tag/v1.0.0
