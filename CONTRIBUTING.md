# Contributing to zaid

Thanks for helping improve zaid. This guide covers local setup, the checks your change must pass, and the conventions the codebase follows.

## Requirements

- [Go](https://go.dev) — the version pinned in `go.mod`.
- `make`.
- Node.js with `npx` (only for `make changelog`).

## Setup

```bash
git clone https://github.com/ernilambar/zaid.git
cd zaid
make tools   # install pinned golangci-lint into .bin/
make build   # build ./zaid
```

To try the CLI without installing it, use `go run ./cmd/zaid <command> ...`.

## Quality gate

Run this before opening a pull request; it must exit 0:

```bash
make lint && make test
```

| Target           | What it runs                                              |
| ---------------- | --------------------------------------------------------- |
| `make build`     | Build `./zaid`, version from `git describe`               |
| `make test`      | `go test ./...`, including the golden contract suite      |
| `make contract`  | `cmd/zaid` only: contract, spinner, and TTY tests         |
| `make lint`      | `go vet`, `gofmt -l` check, `golangci-lint run`           |
| `make fmt`       | `gofmt -w` on tracked Go files                            |
| `make tools`     | Install pinned `golangci-lint` into `.bin/`               |
| `make changelog` | Validate `CHANGELOG.md` via `npx @nilambar/flatlog@3.4.0` |
| `make check`     | `make lint && make test`                                  |

CI runs the same checks plus a version-injection smoke test (`-ldflags "-X main.version=v9.9.9"` must produce `zaid --version` output of `v9.9.9`).

## Tests and the behavioral contract

`testdata/CONTRACT.md` is the authoritative description of CLI behavior: exit codes, `--json` shapes and key order, stream vs non-stream, stdout/stderr split, retries, headers, and input handling. `testdata/cases.json` and `testdata/fixtures/` replay those cases against a built binary and a mock OpenAI server, comparing against `testdata/golden/`.

If you deliberately change user-visible behavior, update the contract and the expectations together. Goldens are regenerated with:

```bash
UPDATE_GOLDEN=1 go test ./cmd/zaid -run TestContract
```

Review the regenerated diffs before committing — a golden update should reflect the behavior you meant to change, not hide an accidental one.

System prompts are part of the contract. Change them only deliberately, and regenerate goldens in the same commit.

## Code conventions

- One command per file in `internal/commands/*.go`, registered in `All()` in `internal/commands/ai.go`.
- Every command must support `--json` for single-line machine-readable output. This is a hard contract.
- `--json` payloads use structs, not maps, so key order is fixed. No HTML escaping.
- Errors and usage go to stdout; stderr carries only the spinner and parse errors (see `testdata/CONTRACT.md`).
- Reuse existing helpers in `internal/cli` (input resolution, output, spinner) instead of adding parallel conventions.
- Keep changes surgical. Preserve existing comments, docblocks, and file headers; follow the project's formatting and naming.

## Manual smoke test

Before opening a PR, exercise the key commands against the real CLI (requires a configured endpoint):

```bash
go run ./cmd/zaid ask "What is the capital of Nepal?"
go run ./cmd/zaid shell-cmd "list files ordered by file size"
go run ./cmd/zaid function-info "wp_head()"
go run ./cmd/zaid pr-summary
go run ./cmd/zaid proofread "Their are many reasons why this is importent."
go run ./cmd/zaid proofread "hey sorry i missed your email" --style formal
go run ./cmd/zaid email-writer "tell client the deadline moved to friday"
go run ./cmd/zaid regex "a date in YYYY-MM-DD format"
go run ./cmd/zaid nepali-writer "Hello, how are you? Nice to meet you."
go run ./cmd/zaid summarize https://example.com/article
go run ./cmd/zaid rename-image DCIM/IMG_2043.JPG
go run ./cmd/zaid rename-image "Screenshot 2026-12-13 at 10.20.46 PM.png" --dry-run
go run ./cmd/zaid explain-error "npm ERR! code ENOENT"
go run ./cmd/zaid man "git log"
go run ./cmd/zaid status
```

## Changelog

Add user-facing changes to `CHANGELOG.md` under the current unreleased version, using the existing format:

```markdown
## 3.1.0 - 2026-12-01

- Added: what is new
- Changed: what behaves differently
- Fixed: what was broken
```

Validate with `make changelog`.

## Release

Tags must be prefixed with `v` (e.g. `v1.0.1`). The release workflow triggers on `v*` tags only — an unprefixed tag like `1.0.1` will not build or publish binaries.

```bash
git tag v1.0.1
git push origin v1.0.1
```

## License

By contributing, you agree that your contributions are licensed under the [MIT License](LICENSE).
