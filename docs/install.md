# Install & Configure

## Requirements

- A macOS Apple Silicon machine for the prebuilt binary and Homebrew formula.
- [Go](https://go.dev) — the version pinned in `go.mod` — to build from source on any platform.
- An OpenAI-compatible endpoint: OpenAI, Ollama, LM Studio, OpenRouter, or similar.

## macOS — Homebrew

```bash
brew tap ernilambar/tap
brew trust ernilambar/tap
brew install ernilambar/tap/zaid
```

Upgrade later with `brew upgrade zaid`.

## macOS — prebuilt binary (Apple Silicon)

```bash
curl -fL -o zaid https://github.com/ernilambar/zaid/releases/latest/download/zaid-darwin-arm64
xattr -d com.apple.quarantine zaid 2>/dev/null || true
chmod +x zaid
sudo mv zaid /usr/local/bin/
zaid --version
```

The official release artifact is `zaid-darwin-arm64` only. On Linux, Windows, or Intel macOS, build from source.

## From source

```bash
git clone https://github.com/ernilambar/zaid.git
cd zaid
make build
sudo mv zaid /usr/local/bin/
```

`make build` stamps the binary with the version from `git describe`. To install with `go install` instead:

```bash
go install github.com/ernilambar/zaid/cmd/zaid@latest
```

## Verify

```bash
zaid --version
zaid --help
```

## Configure

zaid reads four environment variables:

| Variable | Required | Meaning |
| --- | --- | --- |
| `ZAID_BASE_URL` | Yes | Base URL of the OpenAI-compatible endpoint. No `/v1` is added — include it if your endpoint uses one. |
| `ZAID_API_KEY` | No | Sent as `Authorization: Bearer <key>`. Defaults to `local`. |
| `ZAID_MODEL` | No | Default model. Pass `--model` per AI command to override it; `zaid status` has no `--model` flag and reads this variable directly. |
| `ZAID_REASONING_EFFORT` | No | Default reasoning effort (e.g. `low`, `medium`, `high`), sent as `reasoning_effort`. Applies to every AI command and the `status` probe; `--reasoning-effort` overrides it per command. |

```bash
export ZAID_BASE_URL="<endpoint-url>"
export ZAID_API_KEY="<api-key>"                 # optional, defaults to "local"
export ZAID_MODEL="<model-name>"                # optional if passing --model per command
export ZAID_REASONING_EFFORT="<level>"          # optional, e.g. low, medium, high
```

When `ZAID_REASONING_EFFORT` is set, AI commands omit their default temperature unless `--temperature` is passed explicitly.

Put these in your shell profile (`~/.zshrc`, `~/.bashrc`) to persist them.

### OpenAI

```bash
export ZAID_BASE_URL="https://api.openai.com/v1"
export ZAID_API_KEY="<openai-api-key>"
export ZAID_MODEL="gpt-4o-mini"
```

### Ollama (local)

```bash
export ZAID_BASE_URL="http://localhost:11434/v1"
export ZAID_MODEL="llama3.1"
```

### Check the endpoint

```bash
zaid status
```

`zaid status` checks `ZAID_MODEL` and does not take a `--model` flag — set the variable to probe a different model.

## Shell completion

```bash
zaid completion bash
zaid completion zsh
zaid completion fish
zaid completion powershell
```

Each subcommand writes the completion script for that shell to stdout. Redirect or source it wherever your shell loads completions, or run `zaid completion <shell> --help` for the generated usage text.

## Uninstall

Homebrew:

```bash
brew uninstall zaid
brew untap ernilambar/tap   # optional
```

Manual binary:

```bash
sudo rm /usr/local/bin/zaid
```
