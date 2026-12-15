# Troubleshooting

Start with the error message. kiro-imefix prints one line on stderr for most failures, and the exit status narrows it down further: 2 is a configuration problem, 127 means the program was not found or could not be started, 1 means the terminal refused to go into raw mode.

For anything that looks like a keyboard problem rather than a startup problem, the debug log answers most questions. Run once with it enabled, reproduce the bad text, then read the bytes:

```sh
KIRO_IMEFIX_DEBUG=/tmp/kiro-imefix.log kiro-imefix
```

Each line is one read from your terminal. If the U+202F sequence shows up as a line like `"\xe2\x80\xaf\x7f"` right after the letters of a word, the IME is sending what kiro-imefix expects and the filter is doing its job. If the bytes never reach the log, the IME is not talking to the terminal kiro-imefix is reading from.

Remember to delete the file afterwards. It contains everything you typed, password prompts included.

## `kiro-imefix: "kiro-cli" not found in PATH`

The `kiro-cli` binary is not on the `PATH` that kiro-imefix sees. Shell aliases do not help here, because kiro-imefix looks for a real executable, so if your only `kiro-cli` is an alias, use the full path or set the command explicitly:

```sh
KIRO_IMEFIX_COMMAND=$HOME/.local/bin/kiro-cli kiro-imefix
```

This error also appears when the only `kiro-cli` on `PATH` is a symlink to kiro-imefix. kiro-imefix skips itself on purpose, because running itself recursively would fork until the process table filled. Point the symlink at the real binary instead, or drop the symlink and keep the alias.

## `chào` still arrives as `cào`

Confirm which mode is active. The default is `split`, but an exported `KIRO_IMEFIX_MODE` from an earlier experiment overrides it:

```sh
echo "$KIRO_IMEFIX_MODE"          # should be empty, or split
KIRO_IMEFIX_MODE=split kiro-imefix     # try explicitly
```

If split mode is active and characters are still lost, look at the debug log around the rewrite. A few patterns are common:

- **The placeholder and the backspaces arrive in the same read as the letters.** That is normal, and split mode handles it. What matters is whether the filter dropped the placeholder and one backspace, so you should see the U+202F token missing from the child's input.
- **`KIRO_IMEFIX_KEEP_DUMMY=1` is exported somewhere.** The filter would be off. Check with `env | grep KIRO_IMEFIX`.
- **The program coalesces reads anyway.** Some TUIs poll faster than the 2ms default. Raise the delay: `KIRO_IMEFIX_DELAY_MS=5 kiro-imefix`. If 5ms fixes it and 0 makes it worse, that confirms the cause, and you can settle on the smallest value that works.
- **The program needs a different rewrite handling entirely.** Try `KIRO_IMEFIX_MODE=coalesce`. It cancels the char-then-backspace pairs inside a read instead of separating keys. It is coarser, but on some programs it is the only thing that works.

## Typing feels slow or sticky

Every key in split mode waits up to `KIRO_IMEFIX_DELAY_MS`. The default 2ms is usually invisible, but if you set it higher while debugging, put it back:

```sh
KIRO_IMEFIX_DELAY_MS=1 kiro-imefix     # or 0 to disable the wait entirely
```

A delay of 0 still tokenizes and still runs the filter, so it is safe to try. If lag remains at 0, the delay is not the cause. Check the timestamps in the debug log: if a line appears long after the key was pressed, the terminal or the wrapped program is slow, not kiro-imefix.

Pasting large text should feel the same as before. If it does not, your terminal might not be using bracketed paste, in which case the pasted text is split into keys like typed text. kiro-imefix cannot tell a paste from typing when neither side negotiates bracketed paste.

## Nothing appears, or the screen is garbled

kiro-imefix only sets up the pty when both stdin and stdout are terminals. Inside a pipeline, a cron job, or under `ssh host command`, it replaces itself with the wrapped program instead, and no filtering happens. That is intentional: a program reading from a pipe cannot be paced into behaving, and injecting a pty would break the output.

If the screen is left in a weird state after kiro-imefix crashes or is killed with `SIGKILL`, the terminal is still raw. Restore it with:

```sh
reset
```

or `stty sane` if `reset` is not available.

## `kiro-imefix --help` shows kiro-cli's help

That is the design. All arguments go to the wrapped program, so `--help` is kiro-cli's. Use `kiro-imefix --kiro-imefix-help` for kiro-imefix's own usage text and `kiro-imefix --kiro-imefix-version` for the version. Both only take effect when they are the only argument.

## `kiro-imefix: KIRO_IMEFIX_MODE: want split, coalesce or off, got "..."`

A configuration value failed validation, and kiro-imefix exited 2 before starting the program. The message names the variable and quotes the bad value. Common causes: a typo in the mode, a negative delay such as `KIRO_IMEFIX_DELAY_MS=-1`, or `KIRO_IMEFIX_KEEP_DUMMY=yes` (only Go boolean spellings are accepted: `1`, `0`, `true`, `false`, and their capitalised variants).

Note that `KIRO_IMEFIX_DELAY_MS=""` is not an error, it is the same as unset. An empty value counts as unset for every `KIRO_IMEFIX_*` variable.

## `^C` does not kill the program

kiro-imefix puts the terminal in raw mode, which turns off the kernel's signal generation for the foreground process group. Ctrl-C reaches kiro-imefix as byte `0x03` and is forwarded to the wrapped program, which decides what to do with it. Most TUIs treat it as a key and exit on their own. If the program ignores it, send a real signal from another terminal:

```sh
kill -TERM "$(pgrep -f 'kiro-cli')"
```

`SIGTERM` and `SIGHUP` are forwarded to the child, so this shuts down cleanly.

## Exit status 127 from a script

In the non-terminal path kiro-imefix calls `execve` on the resolved program. If that fails, the script sees 127. The same status is used when the program could not be started at all. Run the command by hand to see the message, since the stderr text explains which of the two happened.

## Reporting the problem

Open an issue with:

- output of `kiro-imefix --kiro-imefix-version`
- the wrapped program and its version
- your OS, terminal, and input method with versions
- the smallest debug log excerpt that shows the problem, with anything private removed

The bug report template asks for the same fields. A log where the bad word appears in one or two lines is worth more than a screenshot of the corrupted text.
