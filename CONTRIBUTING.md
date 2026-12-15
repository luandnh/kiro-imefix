# Contributing

Bug reports, fixes, and documentation patches are all welcome. This file covers what you need to build the project and what a pull request is expected to contain.

## Getting set up

You need Go 1.27.4 or newer, which is the version in `go.mod`. The module has two dependencies, `github.com/creack/pty` and `golang.org/x/term`, and both build without cgo.

```sh
git clone https://github.com/luandnh/kiro-imefix
cd kiro-imefix
make test
```

The Makefile targets you will use most:

| Target | What it runs |
|--------|--------------|
| `make build` | `go build` into `bin/kiro-imefix`, with the version from `git describe` |
| `make test` | `go test -race ./...` |
| `make cover` | tests with a coverage profile, printing the total |
| `make lint` | `golangci-lint run ./...` with the config in `.golangci.yml` |
| `make fmt-check` | fails when a file is not gofmt clean |
| `make vet` | `go vet ./...` |
| `make install` | builds and installs to `PREFIX/bin`, default `~/.local/bin` |
| `make snapshot` | runs GoReleaser locally and writes archives into `dist/`, nothing is published |

`make snapshot` is the way to check that the release configuration still works before tagging. It needs GoReleaser v2 on your `PATH`; CI installs its own copy.

## Where the code lives

`cmd/kiro-imefix` is the thin part: flag-free argument handling, environment parsing in `config.go`, pty setup, terminal modes, signal forwarding, and the goroutines that move bytes. Anything worth testing belongs outside this package when it can reasonably live elsewhere.

`internal/input` is the input pipeline: the `Tokenizer`, the `DummyFilter`, and `Coalesce`. It imports nothing from `cmd/kiro-imefix` and nothing that touches a terminal, so its tests run anywhere. Most behaviour changes belong here, with table-driven tests that feed byte slices and compare token slices.

If you change the pipeline, read [docs/spec.md](docs/spec.md) first. It is the contract, and a change that contradicts it is a change to the spec as well. Update the spec in the same pull request rather than afterwards.

## Style

Run `gofmt` before committing; `make fmt` does it. `make lint` runs golangci-lint with the standard linter set, so errcheck and staticcheck failures are worth fixing rather than silencing.

A few conventions that have held up:

- Environment variable names are `KIRO_IMEFIX_*`, and new ones need defaults that keep the current behaviour.
- Error messages read `kiro-imefix: <what went wrong>`. Configuration errors name the variable and quote the value, as in `KIRO_IMEFIX_MODE: want split, coalesce or off, got "fast"`.
- New behaviour on the input path gets a test that feeds bytes the way a terminal would, including cases where the interesting bytes arrive split across two reads.
- No new dependency unless the standard library genuinely cannot do the job. This is a small tool and it should stay easy to audit.

## Commits and pull requests

Branch from `main` and keep the change focused. One topic per pull request makes review quick and makes a revert possible without side effects.

Release notes are generated from commit messages by GoReleaser, which filters out commits starting with `docs:`, `test:`, `chore:`, and `ci:`. A user-visible fix or feature should therefore start with `fix:` or `feat:`, for example:

```
fix: keep the placeholder filter state across reads
feat: add KIRO_IMEFIX_DELAY_MS=0 support for no sleep
```

In the pull request body, say what the symptom was and how you verified the fix. "Ran `make test`, then typed `chào`, `tiếng`, and `người` in kiro-cli with OpenKey on" is more useful than a list of files changed.

Add an entry to the `Unreleased` section of [CHANGELOG.md](CHANGELOG.md) when the change is visible to users. Internal refactors do not need one. The pull request template has the checklist.

## Releases

Maintainers cut releases from `main`:

1. Move the `Unreleased` entries in `CHANGELOG.md` under a new version heading with today's date, and update the compare links at the bottom of the file.
2. Commit that change, then tag it: `git tag -a v1.0.1 -m "v1.0.1"`.
3. Push the commit and the tag: `git push origin main v1.0.1`.

The tag push triggers the release workflow. It runs `go vet` and the race-enabled tests on Linux, then GoReleaser builds the four platform archives, writes `checksums.txt`, and publishes the GitHub release with the `CHANGELOG.md` section for that version as its notes. If the CHANGELOG has no section for the tag, the workflow fails before GoReleaser runs. On failure, fix the problem on `main`, delete the tag locally and on the remote, and tag again. Never move a published tag; ship a new patch version instead. The macOS matrix entry in `ci.yml` is disabled for now while GitHub's hosted macOS runners are unreliable; the cross-compile job still builds `darwin/amd64` and `darwin/arm64` on every push. Add `macos-latest` back to the `test` matrix once the runners behave.

## Reporting bugs

Use the issue templates. The bug report form asks for the kiro-imefix version, the wrapped program, your terminal and input method, and a debug log excerpt. That is enough to reproduce most reports without a follow-up round.

Security problems go through [SECURITY.md](SECURITY.md), not the public issue tracker.
