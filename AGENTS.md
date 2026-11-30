# AGENTS.md

## Overview

zaid is an AI-powered CLI toolkit for everyday tasks — a single Go binary that dispatches subcommands (ask, shell-cmd, summarize, regex, etc.) to an OpenAI-compatible endpoint via cobra.

## Setup

Requires Go (version in `go.mod`). Configure an endpoint — settings come from flags, then environment variables, then the config file at `~/.config/zaid/config.toml` (`$XDG_CONFIG_HOME/zaid/config.toml` when that is absolute, or the path in `ZAID_CONFIG`):

```bash
export ZAID_BASE_URL="<endpoint-url>"
export ZAID_API_KEY="<api-key>"    # optional, defaults to "local"
export ZAID_MODEL="<model-name>"   # optional if --model is passed per command
```

`internal/ai/file.go` holds the file fallback (`base_url`, `api_key`, `model`, `reasoning_effort`); the file is TOML and a broken file errors on every run that resolves config.

## Commands

```bash
make build                     # build ./zaid (version from git describe)
make test                      # go test ./... (includes golden contract suite)
make lint                      # go vet + gofmt check + golangci-lint
make fmt                       # gofmt -w
make tools                     # install pinned golangci-lint into .bin/
make changelog                 # validate CHANGELOG.md via npx flatlog
go run ./cmd/zaid <command> ...   # run CLI from source
```

## Layout

- `cmd/zaid` — entry point; `main.version` set via `-ldflags "-X main.version=…"`. `contract_test.go` replays `testdata/cases.json` against a built binary and a mock OpenAI server.
- `internal/ai` — hand-rolled OpenAI-compatible client: config, URL join, headers, retries, non-stream `Complete`, SSE `Stream`, `GET /models`.
- `internal/cli` — cobra root, common flags, input resolution, output (`PrintJSON`, `Fail`, `EchoInput`), spinner.
- `internal/commands` — one file per command.
- `internal/extract` — readability wrapper for `summarize`.
- `testdata/` — `CONTRACT.md` (behavioral contract), `cases.json`, `fixtures/`, `golden/`.

## Conventions

- One command per file in `internal/commands/*.go`, registered in `All()` (`internal/commands/ai.go`).
- Every command MUST support `--json` for single-line machine-readable output — this is a hard contract.
- `--json` payloads use structs, not maps, so key order is fixed. No HTML escaping.
- Errors and usage go to stdout; stderr carries only the spinner and parse errors (see `testdata/CONTRACT.md`).
- Changelog edits go through flatlog (`npx --yes @nilambar/flatlog@2`), never by hand. If the top entry is a released version, run `next` first to add the `X.X.X - YYYY-MM-DD` placeholder, then `bullet "Changed: …"` (only `Added`, `Changed`, `Fixed` are allowed; a removal is `Changed: removed …`). `release <version>` turns the placeholder into a version. Run `validate` after every change (`--fix` reorders bullets by prefix; `validate <version>` checks the top version matches). `make changelog` must pass.
- System prompts are part of the contract — change them only deliberately and regenerate goldens (`UPDATE_GOLDEN=1 go test ./cmd/zaid -run TestContract`).

## Quality gate

Run before declaring any task complete — must exit 0:

```bash
make lint && make test
```
