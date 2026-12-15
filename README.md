# kiro-imefix

<p align="center">
  <img src="assets/logo.svg" alt="kiro-imefix logo" width="112">
</p>

<p align="center">
  <a href="https://github.com/luandnh/kiro-imefix/actions/workflows/ci.yml"><img alt="CI" src="https://github.com/luandnh/kiro-imefix/actions/workflows/ci.yml/badge.svg"></a>
  <a href="https://github.com/luandnh/kiro-imefix/releases/latest"><img alt="Latest release" src="https://img.shields.io/github/v/release/luandnh/kiro-imefix"></a>
  <a href="go.mod"><img alt="Go version" src="https://img.shields.io/github/go-mod/go-version/luandnh/kiro-imefix"></a>
  <a href="LICENSE"><img alt="License" src="https://img.shields.io/github/license/luandnh/kiro-imefix"></a>
  <img alt="Platforms" src="https://img.shields.io/badge/platform-linux%20%7C%20macOS-lightgrey">
</p>

<p align="center"><a href="README.vi.md">Đọc bằng tiếng Việt</a></p>

`kiro-imefix` runs [kiro-cli](https://kiro.dev) behind a pseudo-terminal and feeds it keyboard input one key at a time. It exists because Vietnamese input methods and kiro-cli disagree about how a word gets rewritten.

Typing Vietnamese in kiro-cli v3 turns `chào` into `cào`. Nothing is wrong with your keyboard layout or with OpenKey. The IME and the program simply do not agree on a short sequence of bytes, and kiro-imefix sits in the middle to reconcile them.

## The problem

Vietnamese IMEs such as OpenKey work by rewriting words. When you type `chao`, the raw letters have already reached the program. The IME then sends a burst that replaces them: a U+202F placeholder, enough backspaces to erase the word, and the accented replacement (`ào`).

A program with a normal line editor inserts the placeholder, then deletes it, so the burst costs you nothing. kiro-cli v3 does not insert U+202F and still applies every backspace. One real character disappears in the process, which is how `chào` becomes `cào`.

Two things in that burst cause the damage. The program reads the whole thing as one chunk, and the placeholder is treated as nothing while the backspaces are treated as input. kiro-imefix addresses both: it removes the placeholder together with the single backspace that was meant to delete it, and it writes every remaining key separately so the program handles them in order.

## Install

Prebuilt archives are attached to every [release](https://github.com/luandnh/kiro-imefix/releases). Pick the file for your OS and architecture, unpack it, and put the binary somewhere on your `PATH`:

```sh
tar -xzf kiro-imefix_1.0.0_darwin_arm64.tar.gz
install -m 755 kiro-imefix ~/.local/bin/kiro-imefix
```

`checksums.txt` in the same release holds the SHA-256 of each archive.

With Go 1.27.4 or newer installed, you can skip the archive:

```sh
go install github.com/luandnh/kiro-imefix/cmd/kiro-imefix@latest
```

Building from source works the same way as any other Go CLI:

```sh
git clone https://github.com/luandnh/kiro-imefix
cd kiro-imefix
make install
```

`make install` puts the binary in `~/.local/bin`. Set `PREFIX=/usr/local` to install somewhere else.

Linux and macOS are supported on amd64 and arm64. Windows is not: the pty layer relies on `SIGWINCH` and termios, and `cmd/kiro-imefix` does not compile there. A pull request would be welcome if you need it.

## Usage

`kiro-imefix` looks and behaves like the program it wraps. Every argument goes through untouched, so the command line you already know keeps working:

```sh
kiro-imefix                  # kiro-cli
kiro-imefix chat             # kiro-cli chat
kiro-imefix --help           # kiro-cli --help
```

The shortcut most people end up with is an alias:

```sh
alias kiro-cli=kiro-imefix
```

That covers interactive shells. A wrapper script in an earlier `PATH` entry covers the rest. kiro-imefix looks the real `kiro-cli` up on `PATH` and skips any file that is the same binary as itself, so a symlink named `kiro-cli` pointing back at kiro-imefix will not loop. You get a `not found in PATH` error instead.

When stdin or stdout is not a terminal, there is nothing to pace. kiro-imefix replaces its own process with the wrapped program, so pipes, editor hooks and scripts see the program directly with no extra process in between.

To point kiro-imefix at a different program, set `KIRO_IMEFIX_COMMAND`:

```sh
KIRO_IMEFIX_COMMAND=vim kiro-imefix notes.txt
```

### Telling kiro-imefix from the wrapped program

kiro-imefix does not parse its own options, because that would collide with kiro-cli's flags. Two arguments are reserved for kiro-imefix, and only when they are the sole argument on the command line:

```sh
kiro-imefix --kiro-imefix-help      # kiro-imefix's own help
kiro-imefix --kiro-imefix-version   # kiro-imefix version
```

`kiro-imefix --help` with no other arguments prints kiro-cli's help, not kiro-imefix's. `kiro-imefix --kiro-imefix-help chat` passes both arguments to kiro-cli.

## Modes

The input path has three modes. `split` is the default and the one you probably want.

| Mode | What it does | When to use it |
|------|--------------|----------------|
| `split` | Splits every read into keys. Escape sequences, UTF-8 characters and bracketed pastes stay whole. Each key is written to the pty separately, with at least `KIRO_IMEFIX_DELAY_MS` between writes. | kiro-cli, and any TUI that mis-handles IME bursts. This is the mode the original bug report was about. |
| `coalesce` | Drops every "printable character, then backspace" pair found inside a single read, then writes what remains in one go. No delay. | Programs where the burst hurts but the delay does not. It is a blunt instrument: a real backspace that happens to land in the same read as the character before it gets cancelled too. |
| `off` | Passes input through unchanged. The program still runs behind a pty, and `KIRO_IMEFIX_DEBUG` still records what arrived. | Checking whether kiro-imefix itself is the problem, or running a program whose IME handling you trust. |

Split mode keeps a TUI on the happy path: it never sees a burst, so it never has to decide how to apply several backspaces in a row.

Typing a long word in split mode costs the delay per key. At the default of 2ms the overhead is below what a person can notice while typing. Paste is not affected, because bracketed paste sequences stay as one token.

## Configuration

kiro-imefix reads its settings from the environment at startup. Command line flags are never parsed, so nothing here can clash with the wrapped program.

| Variable | Default | Meaning |
|----------|---------|---------|
| `KIRO_IMEFIX_COMMAND` | `kiro-cli` | Program to run. A bare name is looked up on `PATH`; a path containing a slash is used as is. |
| `KIRO_IMEFIX_MODE` | `split` | `split`, `coalesce`, or `off`. |
| `KIRO_IMEFIX_DELAY_MS` | `2` | Minimum time between writes in `split` mode, in milliseconds. Fractions are accepted (`0.5`), and `0` disables the delay. |
| `KIRO_IMEFIX_KEEP_DUMMY` | unset | `1` or `true` disables the U+202F filter, keeping OpenKey's placeholder in the stream. Useful when working out which layer eats a character. |
| `KIRO_IMEFIX_DEBUG` | unset | Path to a file that receives one line per read from stdin. See below. |

Invalid values stop kiro-imefix before it starts the program, with a message on stderr and exit status 2. That covers an unknown mode, a negative or non-numeric delay, and anything that is not a boolean for `KIRO_IMEFIX_KEEP_DUMMY`.

`KIRO_IMEFIX_DEBUG` writes the raw bytes of each read, quoted, with a timestamp:

```
1750000000.1234 in  "c"
1750000000.1342 in  "h"
1750000000.1401 in  "\xe2\x80\xaf\x7f"
```

The log records what you typed, including passwords typed into the wrapped program, and the file is created with mode 0600. Use it for a debugging session and delete it afterwards.

## Exit codes

kiro-imefix returns the wrapped program's exit code, and adds its own for failures that happen before the program starts.

| Code | Meaning |
|------|---------|
| child's code | The wrapped program exited normally. |
| `128+N` | The wrapped program was killed by signal N. |
| `1` | kiro-imefix could not put the terminal into raw mode. |
| `2` | A configuration value failed to parse. |
| `127` | The wrapped program was not found, could not be started, or `exec` failed in the non-terminal path. |

## How it works

```
        stdin            tokenizer           U+202F filter        pacer
terminal ──────▶ raw bytes ──▶ keys ──▶ keys minus placeholder ──▶ one key per write ──▶ pty ──▶ kiro-cli
        ◀───────────────────────────── raw output copied verbatim ◀──────────────────────────── pty
```

The tokenizer understands enough of the escape-sequence grammar to keep arrow keys, OSC replies such as terminal colour queries, and bracketed pastes intact. It also buffers a UTF-8 sequence that arrives split across two reads. The filter is a two-state machine: it remembers that a U+202F was seen and swallows the next backspace only. The pacer enforces the delay and does nothing else.

Two documents go deeper. [docs/design.md](docs/design.md) covers the process layout, the goroutines, and the tradeoffs behind each decision. [docs/spec.md](docs/spec.md) is the normative description of the input pipeline and the command line contract, written so another implementation could match it.

## When you do not need kiro-imefix

If you type without an IME, or your TUI handles OpenKey correctly, there is nothing to fix: run the program directly. If you only want the debug log, `KIRO_IMEFIX_MODE=off` keeps the pty in the loop while passing input through. And if a program misbehaves in the same way without kiro-imefix, the bug is in the program or in the IME and belongs upstream.

## Development

```sh
make test         # go test -race ./...
make lint         # gofmt check + golangci-lint
make build        # bin/kiro-imefix with the version from git describe
make snapshot     # local release archives via GoReleaser, nothing published
```

The code is two packages. `cmd/kiro-imefix` holds the CLI, configuration, pty setup, signal handling, and the goroutines that move bytes. `internal/input` holds the tokenizer, the U+202F filter, and the coalescing used by `coalesce` mode. The input package does not depend on terminals or processes, which is why its tests are plain unit tests.

Releases are cut by pushing a tag such as `v1.0.0`. The release workflow runs vet and the race-enabled tests on Linux, then GoReleaser builds the archives, writes `checksums.txt`, and publishes the release notes taken from `CHANGELOG.md`. CI runs the same checks and also cross-compiles for both macOS architectures. [CONTRIBUTING.md](CONTRIBUTING.md) has the details for contributors.

## Documentation

- [docs/design.md](docs/design.md): process model, goroutines, and why the modes are shaped the way they are.
- [docs/spec.md](docs/spec.md): input pipeline rules, configuration contract, exit codes.
- [docs/troubleshooting.md](docs/troubleshooting.md): characters still dropped, typing feels slow, `kiro-cli not found`, and other symptoms.
- [CHANGELOG.md](CHANGELOG.md): what changed in each release.
- [SECURITY.md](SECURITY.md): how to report a vulnerability.

## License

MIT. See [LICENSE](LICENSE).
