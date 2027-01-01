# AGENTS.md

## Overview

zaid is an AI-powered CLI toolkit for everyday tasks. It is a single Go binary built with cobra that sends subcommands such as `ask`, `shell-cmd`, and `summarize` to an OpenAI-compatible endpoint.

## Setup

Use Go 1.26.0, `make`, and `git`. Node.js with `npx` is only needed for changelog validation. From the repository root:

```bash
go mod download
make tools
export ZAID_BASE_URL="<endpoint-url>"
export ZAID_API_KEY="<api-key>"
export ZAID_MODEL="<model-name>"
```

`ZAID_API_KEY` is optional and defaults to `local`. A model can also be supplied per command with `--model`. Settings resolve as flag, then environment variable, then the TOML file at `ZAID_CONFIG`, `$XDG_CONFIG_HOME/zaid/config.toml`, or `~/.config/zaid/config.toml`; a broken file is an error on every run that resolves config.

## Commands

- Build: `make build`
- Test: `make test`
- Lint: `make lint`
- Format: `make fmt`
- Markdown format: `npx prettier@3 --write "**/*.md"` after editing any Markdown file
- Typecheck: `go vet ./...`

## Conventions

- Add one command per file in `internal/commands/*.go`, register it in `All()` in `internal/commands/ai.go`, and reuse the input, output, and spinner helpers in `internal/cli`.
- Every command must support `--json` with exactly one compact JSON line plus `\n`. Use structs, not maps, so key order is fixed; do not HTML-escape or Unicode-escape output.
- Send successful command output, command errors, and usage text to stdout. stderr is only for the spinner and framework parse errors for unknown commands, flags, or invalid choices.
- Preserve the behavioral contract in `testdata/CONTRACT.md`: exit codes, config precedence, headers, retries, URL joining (no automatic `/v1`), streaming rules, and system prompts. Change user-visible behavior deliberately and regenerate goldens with `UPDATE_GOLDEN=1 go test ./cmd/zaid -run TestContract`.
- Edit `CHANGELOG.md` through flatlog (`npx --yes @nilambar/flatlog@3.4.0`), not by hand, and run `make changelog` after changelog changes. Only `Added`, `Changed`, and `Fixed` bullets are allowed.

## Quality gate

Run this exact sequence from the repository root before declaring any task complete. Every command must exit 0:

```bash
make lint && make test
npx prettier@3 --check "**/*.md"
```
