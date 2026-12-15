# Design

This document explains how kiro-imefix is put together and why. The behavioural contract lives in [spec.md](spec.md); if the two ever disagree, the spec wins and this file is wrong.

## The shape of the problem

An IME is a program that watches the keyboard and rewrites text on screen. It does that by sending editing keys: backspaces to remove the letters already on screen, then the corrected letters. It has no idea what is reading those keys, so it assumes the receiver implements a line editor the way a terminal emulator or a shell does.

Programs differ in how much of that assumption they satisfy. OpenKey's rewrite of `chao` into `chào` sends something like:

```
c h a o  U+202F  BS  BS  BS  à o
```

The U+202F exists so that an editor which processes it has a character to delete with the first backspace. A terminal emulator shows U+202F as a zero-width space and deletes it, then deletes `a`, `o` (the rest of the replacement being written over the old text). A program that drops unknown characters before the edit loop runs, but still executes every backspace, loses one character of real text. That is the kiro-cli v3 failure.

Two independent properties matter here:

1. Whether the receiver inserts U+202F. If it drops it, one backspace hits real text.
2. Whether the whole sequence arrives as one read or as separate keys. A receiver that reads one key per event can process each backspace against its own buffer; one that receives a burst may apply a different rule, such as "delete N characters then insert the rest".

kiro-imefix works on the second property directly and on the first by removing the sequence's premise: if the placeholder is gone, no backspace should be spent on it.

## Process model

kiro-imefix is one process that replaces itself with the wrapped program only when there is no terminal to talk to. In the normal case it allocates a pty, starts the program on the slave side, and shuttles bytes between its own stdio and the master side.

```
            ┌──────────── kiro-imefix ─────────────────────────────┐
stdin  ───▶ │ reader goroutine ─▶ tokenizer ─▶ filter ─▶ chan  │ ─▶ pacer goroutine ─▶ pty master ─▶ child
stdout ◀─── │ copier goroutine ◀────────────────────── pty master │ ◀──────────────────────────────┘
            └────────────────────────────────────────────────┘
```

Four goroutines, each with one job:

- The reader blocks on `os.Stdin.Read`, hands the chunk to the tokenizer, applies the placeholder filter, and pushes tokens into a buffered channel of 1024 entries. It never writes to the pty, so a slow program cannot stall the terminal read worse than the channel buffer allows.
- The pacer drains the channel and writes tokens to the pty master. In `split` mode it sleeps when the previous write was less than `KIRO_IMEFIX_DELAY_MS` ago.
- The copier does `io.Copy(os.Stdout, ptmx)`. Output is never inspected, tokenized, or delayed.
- The resize goroutine listens for `SIGWINCH` and calls `pty.InheritSize`, with an initial call so the child starts at the right size.

A separate goroutine forwards `SIGTERM` and `SIGHUP` to the child so that killing kiro-imefix does not orphan the program.

The main goroutine waits on `cmd.Wait()`, gives the output copier up to 200ms to drain, restores the terminal, and turns the wait result into an exit code: the child's code, or `128+N` when the child died from a signal.

## Why the terminal has to be raw

Between `term.MakeRaw` and `term.Restore`, the kernel stops doing line editing and signal generation on stdin. Every keystroke reaches kiro-imefix as bytes with no echo, and `^C` is delivered as byte 0x03 instead of `SIGINT`. That is what the child's own pty expects: the child gets its own line discipline on the slave side and decides what `^C` means there.

Two consequences follow. A crash inside kiro-imefix would leave the terminal in raw mode if the restore were not deferred, which is why the restore runs before `main` returns on every path. And the child cannot be killed by Ctrl-C at the process group level, because raw mode disables `ISIG`; the child handles the byte itself, the way kiro-cli does.

## Tokenizing instead of filtering raw bytes

If the only goal were to drop `U+202F` followed by a backspace, a byte scan would be enough and much simpler. The tokenizer exists because `split` mode has to write keys individually, and "individual key" on a terminal is not the same thing as "byte". Three cases prove it:

- An arrow key is `ESC [ A`. Three bytes, one key. Split into bytes, the program receives a bare ESC, which most programs interpret as `Alt+[` or as an escape timeout, and the cursor jumps elsewhere or nothing happens.
- A terminal colour query reply is `ESC ] 11 ; rgb:... BEL`. Splitting that produces a screen full of garbage.
- A bracketed paste is `ESC [ 200 ~` followed by arbitrary text, including newlines and backspaces, until `ESC [ 201 ~`. Splitting a paste into keys would let a paste type a backspace as an editing key and, worse, let the pacer add 2ms per character to a large paste.

So the tokenizer recognizes:

- CSI sequences: `ESC [`, parameter bytes `0x30-0x3f`, intermediate bytes `0x20-0x2f`, final byte `0x40-0x7e`.
- SS3 sequences: `ESC O` plus one byte.
- String sequences: `ESC ]`, `ESC P`, `ESC _`, `ESC ^`, `ESC X` up to `BEL` or `ST` (`ESC \`).
- Bracketed paste, tracked with a flag so the closing marker is recognized even when it arrives in a later read.
- `Alt+key`: a lone `ESC` followed by a character.
- Single control bytes and single printable UTF-8 runes.

UTF-8 runes that are cut off at the end of a read go into a carry buffer and are combined with the next read. Without that, typing a Vietnamese character whose bytes arrive across two reads would produce two broken tokens, and the second one could look like an invalid rune to the child.

## The placeholder filter

The filter is a two-state machine with one bit of memory. Seeing a token equal to U+202F sets `pending`. The next token, if it is a single 0x7f or 0x08, is swallowed and `pending` clears. Any other token clears `pending` and passes through.

The bit survives across reads, because OpenKey routinely sends U+202F in one write and the backspaces in the next. It swallows exactly one backspace, not all consecutive backspaces: the remaining backspaces are part of the rewrite and must reach the program. When the wrapped program is one that handles U+202F properly, `KIRO_IMEFIX_KEEP_DUMMY=1` turns the filter off and lets the original sequence through untouched.

Paste is safe by construction. A paste token is the whole pasted region, so it is not equal to U+202F and the filter ignores it. A literal U+202F inside pasted text therefore stays.

## Modes and their tradeoffs

`split` is the mode that mirrors a human typing as closely as a pty can. Every key reaches the child in its own `read(2)`. The cost is latency: at most `KIRO_IMEFIX_DELAY_MS` per key, so 200ms for a 100 character word at the default 2ms. The default is a compromise. With a delay of 0 the pacing depends entirely on the kernel delivering each write as a separate read, which is not guaranteed on every platform and load, and values above 5ms start to feel sticky while typing fast.

`coalesce` is the cheap approximation. It cancels printable-then-backspace pairs within a single read, which removes the rewrite entirely and leaves the accented letters to arrive as typed text. It edits the stream in a way that could remove a real backspace if the user types a character and backspace fast enough for both to land in the same read. That is fine for the case it was written for (the IME burst) and wrong as a default, so it is not one.

`off` exists for isolation. It keeps the pty, the resize handling, and the debug log, and passes input through unchanged. When a bug report arrives, comparing `off` against `split` says immediately whether the pty layer or the input transformation is involved.

`KIRO_IMEFIX_DELAY_MS=0` in `split` mode is not a no-op. The tokenizer still splits, the filter still runs, and each token is still a separate write; only the sleep is skipped. It is a reasonable choice on Linux, where consecutive pty writes usually arrive as separate events anyway.

## Reading `PATH` safely

`resolve` reimplements `exec.LookPath` for one reason: a `kiro-cli` symlink pointing at kiro-imefix, or an alias that resolves to the same inode, would otherwise start kiro-imefix again, and the chain would only end when the process table filled up. Both the found candidate and kiro-imefix's own executable are `os.Stat`ed and compared with `os.SameFile`. The matching candidate is skipped and the search continues. If nothing else matches, the error is the same `not found in PATH` a user would see for a missing program, which is honest: no real kiro-cli exists in that setup.

Names containing a path separator are not searched at all, which matches what users expect from `./kiro-cli` and avoids silently picking a different file from `PATH`.

## Deliberate non-goals

kiro-imefix does not interpret output, does not translate or rewrite Vietnamese text itself, and does not know which IME you use. It cannot fix an IME that sends no placeholder at all, and it does not try to synthesize one. It does not implement the terminal emulator side of line editing: if a program misbehaves when it receives a backspace one key at a time, that is the program's problem, and kiro-imefix will not pretend to be a line editor on its behalf.

Windows support is out of scope for now. The child side needs a ConPTY implementation rather than a Unix pty, and `SIGWINCH` has no equivalent; the code is written against the Unix model on purpose so the Linux and macOS paths stay simple.

Configuration is environment-only by design. Anything that parses `argv` has to decide which flags are its own, and every such decision breaks some invocation of the wrapped program. Environment variables cost a little convenience and remove a whole category of bug reports.
