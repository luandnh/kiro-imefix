# Specification

This document describes what kiro-imefix does, precisely enough that a second implementation could be checked against it. The key words MUST, MUST NOT, SHOULD, and MAY are used as in RFC 2119.

The reference implementation is `cmd/kiro-imefix` plus `internal/input` in this repository. Where the two disagree, the code is the bug.

## 1. Purpose

kiro-imefix MUST run a child program with a pseudo-terminal as its controlling terminal, forward the child's output to kiro-imefix's stdout unchanged, and transform keyboard input from kiro-imefix's stdin before writing it to the child.

The transformation exists to neutralize the U+202F placeholder used by Vietnamese input methods and to prevent a burst of keys from arriving as a single read. kiro-imefix MUST NOT modify, reorder, or delay the child's output.

## 2. Command line contract

kiro-imefix MUST treat every command-line argument as an argument for the child program, with two exceptions. When the argument list has exactly one element and that element is:

- `--kiro-imefix-help`: kiro-imefix MUST print its own usage text to stdout and exit 0 without starting the child.
- `--kiro-imefix-version`: kiro-imefix MUST print `kiro-imefix <version>` and a newline to stdout and exit 0 without starting the child.

In every other case, including when `--kiro-imefix-help` or `--kiro-imefix-version` appears alongside other arguments, kiro-imefix MUST NOT interpret the arguments and MUST pass all of them to the child in the same order.

kiro-imefix MUST NOT read any configuration from command-line flags.

The value printed by `--kiro-imefix-version` MUST be the build-time variable `main.version`, set with `-ldflags "-X main.version=..."`. When the variable is unset, it MUST be `dev`.

## 3. Configuration

kiro-imefix MUST read its configuration once, after handling the reserved arguments and before starting the child. The source of configuration is the process environment, using the following variables.

| Variable | Type | Default | Validation |
|----------|------|---------|------------|
| `KIRO_IMEFIX_COMMAND` | string | `kiro-cli` | Non-empty string. Empty is treated as unset. |
| `KIRO_IMEFIX_MODE` | enum | `split` | One of `split`, `coalesce`, `off`. Any other value is an error. |
| `KIRO_IMEFIX_DELAY_MS` | float | `2` | Non-negative decimal number, milliseconds. Fractions MUST be accepted. Negative or unparseable values are an error. |
| `KIRO_IMEFIX_KEEP_DUMMY` | bool | unset (filter on) | Parsed with Go's `strconv.ParseBool` rules: `1`, `t`, `T`, `TRUE`, `true`, `True`, `0`, `f`, `F`, `FALSE`, `false`, `False`. Anything else is an error. When true, the U+202F filter MUST be disabled. |
| `KIRO_IMEFIX_DEBUG` | path | unset | Empty means no debug log. |

An invalid value MUST produce a diagnostic on stderr that names the offending variable and the value, and kiro-imefix MUST exit with status 2 without starting the child.

Unknown environment variables MUST be ignored. kiro-imefix MUST NOT read any configuration file.

The delay MUST be converted from milliseconds to a duration with microsecond precision or better. `KIRO_IMEFIX_DELAY_MS=0.5` therefore means 500µs, not 0.

## 4. Program resolution

Let `command` be `KIRO_IMEFIX_COMMAND` or its default.

- If `command` contains the path separator of the platform (`/`), kiro-imefix MUST resolve it with the platform's usual executable lookup for paths, and MUST NOT search `PATH`.
- Otherwise kiro-imefix MUST search each directory of `PATH` in order. Entries that are empty MUST be interpreted as the current directory. A candidate is usable when it exists, is not a directory, has the execute bit of user, group, or other set, and is not the same file as the running kiro-imefix executable. Same-file comparison MUST be by device and inode (Go's `os.SameFile`), so symlinks and hard links to kiro-imefix are both rejected. The first usable candidate wins.
- If no candidate is usable, kiro-imefix MUST print a diagnostic and exit 127.

The child MUST be started with `argv[0]` equal to the unresolved `command` string, followed by the arguments from section 2.

## 5. Terminal detection

Kiro-imefix MUST check whether both stdin and stdout are terminals.

If either is not a terminal, kiro-imefix MUST NOT allocate a pty, MUST NOT filter or pace input, and MUST replace its own process image with the resolved program, inheriting argv and environment. If the replacement fails, kiro-imefix MUST print a diagnostic and exit 127.

## 6. Input pipeline

When a terminal is present, input from stdin MUST pass through the stages below in order.

### 6.1 Tokenization

The tokenizer consumes a byte stream and produces zero or more tokens. A token is a slice of the original bytes. Bytes MUST NOT be duplicated, reordered, or dropped by the tokenizer. Every input byte MUST appear in exactly one token, except for bytes held in the carry buffer at the end of a read (section 6.1.5).

The tokenizer has two pieces of state that persist across reads: whether it is inside a bracketed paste, and the carry buffer.

Rules, applied at the current position in the stream:

1. **Paste in progress.** If the tokenizer is inside a bracketed paste, it MUST copy bytes up to and including the next `ESC [ 201 ~` into a single token, and the paste is then closed. If the end marker is not present, the remainder of the read becomes one token and the paste remains open.
2. **Paste start.** If the bytes at the current position are `ESC [ 200 ~`, that 6-byte sequence becomes its own token and the paste state opens. This rule takes precedence over CSI matching.
3. **Escape sequence.** If the current byte is ESC, the tokenizer MUST try the following patterns in this order and emit the longest match that starts at this position:
   - CSI: `ESC [`, then zero or more parameter bytes in `0x30-0x3f`, zero or more intermediate bytes in `0x20-0x2f`, then one final byte in `0x40-0x7e`.
   - SS3: `ESC O` followed by one byte in `0x20-0x7e`.
   - String: `ESC` followed by one of `]`, `P`, `_`, `^`, `X`, then any bytes (including newlines) up to the first `BEL` (`0x07`) or ST (`ESC \`), including the terminator.
4. **Alt+key.** If the current byte is ESC, no pattern above matched, and the next byte exists and is not ESC, the token is `ESC` followed by one complete UTF-8 rune.
5. **Lone escape.** Otherwise a single ESC byte is its own token.
6. **Control bytes.** A byte below `0x20` or equal to `0x7f` is its own token.
7. **Printable text.** A rune at or above `0x20` other than `0x7f` is a token on its own. If the bytes from the current position form an incomplete UTF-8 sequence, they are moved to the carry buffer and the read ends.

**6.1.5 Carry buffer.** Bytes held in the carry buffer MUST be prepended to the next read before any rule is applied. At most three bytes are ever held, since UTF-8 sequences are at most four bytes long.

### 6.2 Placeholder filter

The filter is applied to each token produced by the tokenizer, in order, unless `KIRO_IMEFIX_KEEP_DUMMY` is true. It has one state bit, initially clear, which persists across reads.

For each token:

- If the token equals the three UTF-8 bytes of U+202F (`E2 80 AF`), the filter MUST drop it and set the bit. The token counts as dropped, not as "seen".
- If the bit is set and the token is a single byte `0x7f` or `0x08`, the filter MUST drop that token and clear the bit.
- Otherwise the filter MUST clear the bit and pass the token through.

The filter MUST drop at most one backspace per U+202F. Consecutive backspaces after the first MUST pass through. A U+202F inside a larger token (for example inside a bracketed paste) MUST pass through untouched.

### 6.3 Coalescing

Coalescing applies only when `KIRO_IMEFIX_MODE=coalesce`. It operates on the tokens of a single read, after the placeholder filter.

Starting from an empty output list, for each token: if the token is a single byte `0x7f` or `0x08` and the last token in the output list starts with a printable byte (at least `0x20`, not `0x7f`, and not ESC), remove the last token from the output list. Otherwise append the token to the output list. After processing all tokens, join the remaining tokens into a single token. If the list is empty, emit no token.

Coalescing MUST NOT apply across reads: tokens from an earlier read cannot be cancelled by a backspace in a later read.

### 6.4 Pacing

The child receives one write per token in `split` and `coalesce` modes, and one write per read in `off` mode.

In `split` mode, if the time since the previous completed write is less than `KIRO_IMEFIX_DELAY_MS`, kiro-imefix MUST wait for the remainder before writing. This is a minimum interval between consecutive writes, not a fixed sleep per key. With `KIRO_IMEFIX_DELAY_MS=0` no waiting occurs.

In `coalesce` and `off` modes kiro-imefix MUST NOT wait between writes.

The tokenizer, filter, and coalescing MUST NOT reorder tokens.

## 7. Output

Bytes read from the pty master MUST be written to stdout unchanged, without tokenization, filtering, or added latency. kiro-imefix MUST continue copying output until either end of stream or until 200ms after the child has exited, whichever comes first.

## 8. Signals, terminal state, and exit status

Before starting the child, kiro-imefix MUST put its stdin into raw mode. It MUST restore the terminal state on every exit path after the child starts or fails to start.

kiro-imefix MUST respond to `SIGWINCH` by copying the current terminal size from its stdin to the child's pty. It MUST apply the size once at startup, in case the signal arrives before the handler is installed.

kiro-imefix MUST forward `SIGTERM` and `SIGHUP` to the child. It MUST NOT install a handler for `SIGINT`; in raw mode `^C` reaches kiro-imefix as byte `0x03` and is forwarded to the child as input.

Exit status:

- If the child exits normally, kiro-imefix MUST exit with the child's status.
- If the child is killed by signal N, kiro-imefix MUST exit with `128 + N`.
- If kiro-imefix cannot put the terminal into raw mode, it MUST exit 1 and terminate the child.
- Configuration failure MUST exit 2 (section 3).
- Failure to find or start the child MUST exit 127.

## 9. Debug log

When `KIRO_IMEFIX_DEBUG` names a path, kiro-imefix MUST append to that file, creating it with mode 0600 when absent. A file that cannot be opened MUST disable the log without failing the run.

For every read from stdin (before tokenization, after the raw read), kiro-imefix MUST write one line:

```
<seconds>.<fraction> in  <quoted bytes>
```

where `<seconds>.<fraction>` is the Unix time in seconds with four decimal places, the text `in` is followed by exactly two spaces, and `<quoted bytes>` is the byte slice formatted the way Go's `%q` verb formats a string: printable characters as themselves, non-printable bytes as `\xNN` escapes. Lines MUST end with a newline. Output is not logged.

Because the log contains keystrokes typed into the child, including passwords, kiro-imefix MUST NOT enable logging by default and MUST NOT write the log to stdout or stderr.

## 10. Worked examples

These are normative examples for the tokenizer and filter.

**Example A, plain typing.** Input `abc` in one read produces tokens `a`, `b`, `c`.

**Example B, arrow key.** Input `ESC [ A` produces one token, the three bytes `ESC [ A`.

**Example C, OpenKey rewrite.** Input `chao` then `E2 80 AF 7F 7F 7F` then `C3 A0 6F` (that is `ào`) in three separate reads produces:

- from read 1: `c`, `h`, `a`, `o`
- from read 2: the U+202F token is dropped together with the first `7F`; the remaining two `7F` tokens pass
- from read 3: `à`, `o`

The child sees `c h a o BS BS à o`, which any line editor turns into `chào`.

**Example D, brace of backspaces after one placeholder.** Input `U+202F 7F 7F x 7F` produces `7F`, `x`, `7F`. Only the first backspace is attributed to the placeholder.

**Example E, coalesce.** Input `c h BS BS BS à` with `KIRO_IMEFIX_MODE=coalesce` produces a single token containing `BS à`: the first two backspaces cancel `h` and `c`, the third has nothing printable left to cancel and survives.

**Example F, paste.** Input `ESC [ 200 ~ x 7F y ESC [ 201 ~ z` produces the tokens `ESC [ 200 ~`, `x 7F y ESC [ 201 ~`, `z`. The filter does not touch bytes inside the paste, and split mode writes the paste in one write.

**Example G, split UTF-8.** Two reads, first ending with byte `C3`, second starting with byte `A0`: read 1 produces the tokens before `C3`; read 2 begins with a token for `à` formed from `C3 A0`.

## 11. Platforms

The reference implementation targets Linux and macOS on amd64 and arm64, with cgo disabled. It MUST be buildable with the Go toolchain version recorded in `go.mod` or newer. Windows is not supported.
