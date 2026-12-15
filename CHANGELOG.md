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
- `IMEFIX_COMMAND`, `IMEFIX_MODE`, `IMEFIX_DELAY_MS`, `IMEFIX_KEEP_DUMMY`, and
  `IMEFIX_DEBUG` environment variables for configuration.
- `--imefix-help` and `--imefix-version` for imefix's own help and version.
- `IMEFIX_DEBUG` writes one line per read from stdin to a file created with
  mode 0600, for diagnosing input problems.
- When stdin or stdout is not a terminal, imefix replaces itself with the
  wrapped program instead of allocating a pty, so pipes and scripts are
  unaffected.
- CI on Linux and macOS (build, vet, race tests, lint, cross-compilation) and a
  tag-driven release workflow using GoReleaser.

### Changed

- Breaking: imefix no longer parses command-line options. All arguments are
  passed to the wrapped program, so `imefix --help` prints kiro-cli's help.
  Configuration moved to the `IMEFIX_*` environment variables.
- Restructured into `cmd/imefix` (CLI, pty handling, configuration) and
  `internal/input` (tokenizer, U+202F filter, coalescing).

### Fixed

- imefix refuses to run itself when a symlink or binary named `kiro-cli` on
  `PATH` points at the imefix executable.

[Unreleased]: https://github.com/luandnh/kiro-imefix/compare/v1.0.0...HEAD
[1.0.0]: https://github.com/luandnh/kiro-imefix/releases/tag/v1.0.0
