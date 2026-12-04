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

Settings resolve in three layers, highest priority first: a command flag, an environment variable, then the config file. Per setting, the first non-empty value wins; an empty value counts as unset at every layer.

| Setting | Flag | Environment variable | Config file key | Default |
| --- | --- | --- | --- | --- |
| Base URL | — | `ZAID_BASE_URL` | `base_url` | required |
| API key | — | `ZAID_API_KEY` | `api_key` | `local` |
| Model | `--model` | `ZAID_MODEL` | `model` | required by AI commands; `status` only reports it |
| Reasoning effort | `--reasoning-effort` | `ZAID_REASONING_EFFORT` | `reasoning_effort` | unset |

### Config file

The config file is read on every run, so an edit takes effect in every open terminal on the next command — no re-sourcing needed. It is TOML; JSON is not supported.

Lookup order:

1. `ZAID_CONFIG` — an explicit path. A missing or unreadable file is an error.
2. `$XDG_CONFIG_HOME/zaid/config.toml` — only when `XDG_CONFIG_HOME` is an absolute path; a relative value is ignored.
3. `~/.config/zaid/config.toml` — on macOS too, not `~/Library/Application Support`.

A missing file at either default path is not an error: zaid falls back to the environment. With no home directory, only the environment is used.

```bash
mkdir -p ~/.config/zaid
$EDITOR ~/.config/zaid/config.toml
```

```toml
base_url = "http://localhost:11434/v1"
api_key = "sk-..."
model = "llama3.1"
reasoning_effort = "low"
```

Every key is optional, and unknown keys are rejected (`config file <path>: unknown key "baseUrl"`) so a typo surfaces immediately instead of being ignored. The file is plain text and may hold an API key:

```bash
chmod 600 ~/.config/zaid/config.toml
```

**Remove old exports.** Environment variables override the file, so a stale `export ZAID_*` line in `~/.zshrc` or `~/.bashrc` keeps the original problem: edits to the file appear to do nothing. Delete those lines once the file is in place.

**Not-set errors cover every layer.** `ZAID_BASE_URL is not set. Set it or add base_url to the config file.` means no base URL was found in any layer — flag, environment, or file. The model message behaves the same way.

### Environment variables

Still supported, useful for one-off overrides and CI:

| Variable | Required | Meaning |
| --- | --- | --- |
| `ZAID_CONFIG` | No | Path to the config file. Replaces the default lookup, and the file must exist. |
| `ZAID_BASE_URL` | Yes | Base URL of the OpenAI-compatible endpoint. No `/v1` is added — include it if your endpoint uses one. |
| `ZAID_API_KEY` | No | Sent as `Authorization: Bearer <key>`. Defaults to `local`. |
| `ZAID_MODEL` | No | Default model. Pass `--model` per AI command to override it; `zaid status` has no `--model` flag and reads the configured model directly. |
| `ZAID_REASONING_EFFORT` | No | Default reasoning effort (e.g. `low`, `medium`, `high`), sent as `reasoning_effort`. Applies to every AI command and the `status` probe; `--reasoning-effort` overrides it per command. |

```bash
export ZAID_BASE_URL="<endpoint-url>"
export ZAID_API_KEY="<api-key>"                 # optional, defaults to "local"
export ZAID_MODEL="<model-name>"                # optional if passing --model per command
export ZAID_REASONING_EFFORT="<level>"          # optional, e.g. low, medium, high
```

When `ZAID_REASONING_EFFORT` is set, AI commands omit their default temperature unless `--temperature` is passed explicitly.

Keep these in your shell profile (`~/.zshrc`, `~/.bashrc`) only if you want the environment to win over the config file.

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

`zaid status` reports the configured model from the environment or the config file and does not take a `--model` flag — change the configured model to probe a different one. It labels each setting with its source (`env` or `file`).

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
