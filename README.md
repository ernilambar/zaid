# zaid

AI-powered CLI toolkit for everyday tasks, using any OpenAI-compatible model.

[![Latest release](https://img.shields.io/github/v/release/ernilambar/zaid?label=release&color=blue)](https://github.com/ernilambar/zaid/releases/latest)
[![CI status](https://img.shields.io/github/actions/workflow/status/ernilambar/zaid/ci.yml?branch=main&label=CI)](https://github.com/ernilambar/zaid/actions/workflows/ci.yml)
[![Supported platforms](https://img.shields.io/badge/platform-macOS-blue?logo=apple)](#requirements)
[![License](https://img.shields.io/github/license/ernilambar/zaid?label=license&color=blue)](LICENSE)

## Requirements

- An OpenAI-compatible endpoint: OpenAI, Ollama, LM Studio, OpenRouter, or similar.
- macOS Apple Silicon for the prebuilt binary and Homebrew formula; any platform when building from source.

See [CONTRIBUTING.md](CONTRIBUTING.md#requirements) for build toolchain requirements.

## Quick start

```bash
brew tap ernilambar/tap
brew trust ernilambar/tap
brew install ernilambar/tap/zaid

export ZAID_BASE_URL="<endpoint-url>"
export ZAID_MODEL="<model-name>"
```

`ZAID_API_KEY` is optional and defaults to `"local"`. See [Configure](#configure) for the config file, which applies to every open terminal without re-sourcing.

## Install

### macOS — Homebrew

```bash
brew tap ernilambar/tap
brew trust ernilambar/tap
brew install ernilambar/tap/zaid
```

Upgrade later with `brew upgrade zaid`.

### macOS — prebuilt binary (Apple Silicon)

```bash
curl -fL -o zaid https://github.com/ernilambar/zaid/releases/latest/download/zaid-darwin-arm64
xattr -d com.apple.quarantine zaid 2>/dev/null || true
chmod +x zaid
sudo mv zaid /usr/local/bin/
zaid --version
```

The official release artifact is `zaid-darwin-arm64` only. On Linux, Windows, or Intel macOS, build from source.

### From source

```bash
go install github.com/ernilambar/zaid/cmd/zaid@latest
```

To clone and build with `make` instead, see [CONTRIBUTING.md](CONTRIBUTING.md#setup).

### Verify

```bash
zaid --version
zaid --help
```

### Uninstall

```bash
brew uninstall zaid
brew untap ernilambar/tap   # optional
```

Manual binary: `sudo rm /usr/local/bin/zaid`.

## Configure

Settings resolve in three layers, highest priority first: a command flag, an environment variable, then the config file. Per setting, the first non-empty value wins; an empty value counts as unset at every layer.

| Setting          | Flag                 | Environment variable    | Config file key    | Default                                           |
| ---------------- | -------------------- | ----------------------- | ------------------ | ------------------------------------------------- |
| Base URL         | —                    | `ZAID_BASE_URL`         | `base_url`         | required                                          |
| API key          | —                    | `ZAID_API_KEY`          | `api_key`          | `local`                                           |
| Model            | `--model`            | `ZAID_MODEL`            | `model`            | required by AI commands; `status` only reports it |
| Reasoning effort | `--reasoning-effort` | `ZAID_REASONING_EFFORT` | `reasoning_effort` | unset                                             |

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

| Variable                | Required | Meaning                                                                                                                                                                                 |
| ----------------------- | -------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `ZAID_CONFIG`           | No       | Path to the config file. Replaces the default lookup, and the file must exist.                                                                                                          |
| `ZAID_BASE_URL`         | Yes      | Base URL of the OpenAI-compatible endpoint. No `/v1` is added — include it if your endpoint uses one.                                                                                   |
| `ZAID_API_KEY`          | No       | Sent as `Authorization: Bearer <key>`. Defaults to `local`.                                                                                                                             |
| `ZAID_MODEL`            | No       | Default model. Pass `--model` per AI command to override it; `zaid status` has no `--model` flag and reads the configured model directly.                                               |
| `ZAID_REASONING_EFFORT` | No       | Default reasoning effort (e.g. `low`, `medium`, `high`), sent as `reasoning_effort`. Applies to every AI command and the `status` probe; `--reasoning-effort` overrides it per command. |

```bash
export ZAID_BASE_URL="<endpoint-url>"
export ZAID_API_KEY="<api-key>"                 # optional, defaults to "local"
export ZAID_MODEL="<model-name>"                # optional if passing --model per command
export ZAID_REASONING_EFFORT="<level>"          # optional, e.g. low, medium, high
```

When `ZAID_REASONING_EFFORT` is set, AI commands omit their default temperature unless `--temperature` is passed explicitly.

Keep these in your shell profile (`~/.zshrc`, `~/.bashrc`) only if you want the environment to win over the config file.

### Examples

OpenAI:

```bash
export ZAID_BASE_URL="https://api.openai.com/v1"
export ZAID_API_KEY="<openai-api-key>"
export ZAID_MODEL="gpt-4o-mini"
```

Ollama (local):

```bash
export ZAID_BASE_URL="http://localhost:11434/v1"
export ZAID_MODEL="llama3.1"
```

### Check the endpoint

```bash
zaid status
```

`zaid status` reports the configured model from the environment or the config file and does not take a `--model` flag — change the configured model to probe a different one. It labels each setting with its source (`env` or `file`). See [`status`](#status) for details.

## Commands

All commands run through the single `zaid` binary: `zaid <command> ...`. Run `zaid --help` to list them, or `zaid <command> --help` for usage and examples.

| Command                                                         | Description                                                              |
| --------------------------------------------------------------- | ------------------------------------------------------------------------ |
| `zaid ask "<question>" [--system "<prompt>"]`                   | Ask a general question, optionally overriding the system prompt          |
| `zaid shell-cmd "<description>" [--os <macos\|linux\|windows>]` | Convert plain English into a shell command, targeting your OS by default |
| `zaid man "<command>"`                                          | Explain a shell command and its common flags                             |
| `zaid function-info <name>`                                     | Explain a PHP function or WordPress hook/action/filter                   |
| `zaid pr-summary [diff-file]`                                   | Generate a PR title and summary from a git diff                          |
| `zaid rename-image <file> [--dry-run]`                          | Rename an image file to an AI-suggested kebab-case name                  |
| `zaid proofread "<text>" [--style <style>]`                     | Proofread text and return corrected output, preserving format            |
| `zaid email-writer "<notes or draft>"`                          | Compose a formal email from notes or a rough draft                       |
| `zaid regex "<description>"`                                    | Convert a plain-English description into a regex pattern                 |
| `zaid nepali-writer "<text>"`                                   | Translate text into Nepali (Devanagari script)                           |
| `zaid summarize <url\|file\|"text">`                            | Summarize a URL, local text file, or direct text as bullet points        |
| `zaid explain-error "<error output>"`                           | Analyze error output and get a concise explanation with a fix            |
| `zaid status`                                                   | Check that the configured endpoint and model work                        |

All AI commands accept `--model <name>`, `--temperature <n>`, `--reasoning-effort <level>`, and `--json` (single-line JSON output, no spinner/streaming); `status` accepts only `--json`.

`--reasoning-effort` is passed through as `reasoning_effort`; `ZAID_REASONING_EFFORT` provides the default, and the flag overrides it. When an effort is set, the command's default temperature is not sent; an explicit `--temperature` is still sent. `status` reads `ZAID_MODEL` and `ZAID_REASONING_EFFORT` from the environment or the config file (`model`, `reasoning_effort`) and has no `--model`, `--temperature`, or `--reasoning-effort` flag.

Free-text commands (`ask`, `email-writer`, `explain-error`, `function-info`, `man`, `nepali-writer`, `proofread`, `regex`, `shell-cmd`) also accept input piped via stdin when no argument is given. `summarize` reads a URL, a file, or positional text — not stdin. `rename-image` takes one image path, or a path piped via stdin.

### JSON output and errors

Every `--json` run prints exactly one compact JSON line. Fields that recur across commands mean the same thing everywhere they appear:

- `input` — the exact text sent to the model (positional args joined, stdin, or file/URL content after truncation).
- `output` — the model's response.
- `model` — the model actually used to serve the request (`--model` override or `ZAID_MODEL`).
- `usage` — token usage object as reported by the endpoint (`{ prompt_tokens, completion_tokens, total_tokens }`), or `null` if not reported.

Anything command-specific is called out under that command below.

Any command that fails validation before hitting the network emits `{ "error": "..." }` and exits with status **1** — always exactly `{ "error": string }`, no other keys. The exception is `status`, whose failures use the full payload below once config resolves. Parse-time failures — an unknown command, an unknown flag, or an invalid choice value (e.g. `--os bogus`) — print plain text to stderr and exit **1** regardless of `--json`.

**Usage hints exit 0:** a free-text command (listed above) or `rename-image` invoked with no argument and no piped stdin prints `{ "error": "<usage string>" }` and exits **0** — equivalent to `--help`, not a failure. `pr-summary` and `summarize` instead emit a normal error and exit **1**. See [testdata/CONTRACT.md](testdata/CONTRACT.md) for the full error contract.

### Command reference

Each command below emits the shared JSON fields described above.

#### `ask`

Ask a general question, optionally overriding the system prompt.

```bash
zaid ask "What is the difference between TCP and UDP?"
zaid ask "Rewrite this sentence formally: hey can u send the file" --system "You are a concise editor."
```

Extra JSON field: `system` — the system prompt in effect: the `--system` value, or `null` if the default was used.

#### `shell-cmd`

Convert a plain-English description into a shell command. Targets the OS you're running on by default; override with `--os <macos|linux|windows>`.

```bash
zaid shell-cmd "list all files modified in the last 7 days"
zaid shell-cmd "recursively set file permissions to 644" --os linux
```

Extra JSON field: `os` — target OS used for generation: `macos`, `linux`, or `windows` (`--os`, or auto-detected).

#### `man`

Explain a shell command and its common flags.

```bash
zaid man "git log"
zaid man "tar -czf"
```

#### `function-info`

Explain a PHP function or WordPress hook/action/filter.

```bash
zaid function-info array_map
zaid function-info wp_head
zaid function-info "wp_enqueue_script"
```

#### `pr-summary`

Generate a PR title and summary from a git diff.

```bash
zaid pr-summary                       # diff against auto-detected base branch
zaid pr-summary changes.diff          # diff from a file instead of git
zaid pr-summary --base trunk          # diff against a specific local base branch
zaid pr-summary --base origin/trunk   # diff against the remote's current state, not your local branch
zaid pr-summary --json                # machine-readable output, e.g. for piping into a PR-creation script
```

Diffs from the merge-base of the current branch and the base branch, so committed and uncommitted changes are both picked up.

The base branch is auto-detected from `origin/HEAD` (falling back to `origin/main`/`origin/master`/`main`/`master`); pass `--base <branch>` to override.

- **No `--base`, standard repo:** works out of the box — auto-detection resolves `origin/HEAD` and diffs your branch against it. Nothing to configure.
- **`--base <local-branch>` (e.g. `trunk`, `develop`):** use when your default branch isn't `main`/`master`, or you want to diff against something other than the default (a release branch, a parent feature branch, etc.). Diffs against your local copy of that branch — if it's behind the remote, the diff will be too.
- **`--base origin/<branch>`:** use when your local branch tracking the base might be stale (haven't pulled recently) but you don't want to `git pull` first — diffs against the remote's current state directly.
- **Unrelated-history base:** if `--base` names a branch with no shared history with `HEAD` (e.g. a different orphan branch), the command fails with an error rather than silently falling back to an uncommitted-only diff — you'll know immediately the base you gave doesn't make sense here.
- **`--json`:** suppresses the `Comparing: <base>..HEAD` status line and streaming output, printing a single JSON object instead — for scripting (CI, git hooks, PR-description generators).

Extra JSON fields:

```json
{
  "input": "...",
  "source": "git",
  "base": "origin/main",
  "compare": "origin/main..HEAD",
  "output": "...",
  "model": "gpt-4o-mini",
  "usage": { "prompt_tokens": 12, "completion_tokens": 34, "total_tokens": 46 }
}
```

- `input` — the diff actually sent, truncated to 12000 chars.
- `source` — where the diff came from: a file path, or `"git"` when read from `git diff`.
- `base` — the resolved base branch, or `null` when using a file, or when no base could be auto-detected (falls back to working-tree diff).
- `compare` — the comparison performed, e.g. `"origin/main..HEAD"`, or `"working-tree (no base branch detected — pass --base to diff against a branch)"` when auto-detection found nothing; `null` when using a file.

#### `rename-image`

Rename an image file to a kebab-case name suggested by a vision-capable model.

```bash
zaid rename-image DCIM/IMG_2043.JPG
zaid rename-image DCIM/IMG_2043.JPG --dry-run
zaid rename-image "Screenshot 2026-12-13 at 10.20.46 PM.png" --json
zaid rename-image DCIM/IMG_2043.JPG --model deepseek-v4.1-flash
```

The new name keeps the original extension and stays in the same directory. If the name is taken, `-2`, `-3`, and so on is appended; an existing file is never replaced. Requires a model that accepts images; when the configured model is text-only, pass a vision-capable one with `--model`. `--dry-run` prints the target path and exits without renaming; the model is still called.

Extra JSON fields:

```json
{
  "path": "DCIM/IMG_2043.JPG",
  "target": "DCIM/golden-gate-sunset.JPG",
  "renamed": true,
  "output": "golden-gate-sunset",
  "model": "gpt-4o-mini",
  "usage": { "prompt_tokens": 12, "completion_tokens": 5, "total_tokens": 17 }
}
```

- `path` — the original file path.
- `target` — the final path, with the original extension and any conflict suffix.
- `renamed` — `true` when the file was moved; `false` with `--dry-run` or when the suggested name matches the current one.
- `output` — the filename stem returned by the model.

#### `proofread`

Proofread text and return corrected output, preserving format. Optionally rewrite the tone with `--style <professional|formal|friendly|neutral|empathetic|assertive>`.

```bash
zaid proofread "Their are many reasons why this is importent."
zaid proofread "hey sorry i missed your email" --style formal
cat draft.md | zaid proofread
```

Extra JSON field: `style` — the `--style` value, or `null` when no style was requested.

#### `email-writer`

Compose a formal email from notes or a rough draft.

```bash
zaid email-writer "tell client the deadline moved to friday, need their assets by wednesday"
cat notes.txt | zaid email-writer
```

#### `regex`

Convert a plain-English description into a regex pattern.

```bash
zaid regex "a date in YYYY-MM-DD format"
zaid regex "a valid email address"
```

#### `nepali-writer`

Translate text into Nepali (Devanagari script).

```bash
zaid nepali-writer "Hello, how are you?"
```

#### `summarize`

Summarize a URL, local text file, or direct text as bullet points.

```bash
zaid summarize https://example.com/article
zaid summarize notes.txt
zaid summarize "paste your text here"
```

Extra JSON fields:

```json
{
  "input": "...",
  "source": "https://example.com/article",
  "output": "...",
  "model": "gpt-4o-mini",
  "usage": { "prompt_tokens": 12, "completion_tokens": 34, "total_tokens": 46 }
}
```

- `input` — the extracted text actually sent, truncated to 8000 chars.
- `source` — where `input` came from: a URL, a file path, or `"text"` for direct positional text.

#### `explain-error`

Analyze error output and get a concise explanation with a fix.

```bash
zaid explain-error "npm ERR! code ENOENT"
zaid explain-error "$(cat error.log)"
cat build.log | zaid explain-error
```

#### `status`

Check that the configured endpoint and model work.

```bash
zaid status
ZAID_MODEL=gpt-4o-mini zaid status
```

`status` has no `--model` flag; it checks `ZAID_MODEL` from the environment or the config file and does not require one. Runs `GET /models` (5s limit), then, when a model is set, sends one short completion (`"Reply with OK"`, 60s limit). With `ZAID_REASONING_EFFORT` set, the probe sends that effort and no temperature. It uses a handful of tokens.

```
Base URL: http://localhost:1234/v1 (env)
Model:    gpt-4o-mini (file)
API key:  set (env)
Config:   /home/you/.config/zaid/config.toml (exists)

✓ Server reachable       12ms
✓ Model listed
✓ Generation works       1s
```

Each setting shows where its value came from: `env` or `file`. An API key that is not configured shows `default (local)` instead. The `Config` line shows the config file path that was resolved (see the lookup order in [Config file](#config-file)) and whether a file exists there. The path is printed even when the settings come from environment variables and the file is absent.

The checklist also shows how long each request took, as whole units with no decimal part: milliseconds under a second, seconds at or above it (for example `1s`). Failed checks show their duration too, in parentheses after the error.

**Exit code:**

| `/models`   | `ZAID_MODEL` set | Exit                              |
| ----------- | ---------------- | --------------------------------- |
| 2xx         | no               | 0                                 |
| any failure | no               | 1                                 |
| any failure | yes              | 0 if the completion works, else 1 |

Anything `/models` does — a connection error, timeout, HTTP error (401, 404, …), or a non-JSON body — is only a warning when `ZAID_MODEL` is set, because some providers omit the endpoint or protect it with an API key. The completion probe decides. Without a model, `/models` is the only check and its failure is fatal.

**JSON output:**

```json
{
  "baseUrl": "http://localhost:1234/v1",
  "baseUrlSource": "env",
  "configuredModel": "gpt-4o-mini",
  "configuredModelSource": "file",
  "apiKey": "set",
  "apiKeySource": "env",
  "configPath": "/home/you/.config/zaid/config.toml",
  "configExists": true,
  "connected": true,
  "modelCount": 12,
  "modelListed": true,
  "generationWorks": true,
  "serverLatency": 12.3,
  "generationLatency": 48.7
}
```

| Field                   | Type            | Meaning                                                                                                         |
| ----------------------- | --------------- | --------------------------------------------------------------------------------------------------------------- |
| `baseUrl`               | string          | `ZAID_BASE_URL`.                                                                                                |
| `baseUrlSource`         | string          | Where `baseUrl` came from: `"env"` or `"file"`.                                                                 |
| `configuredModel`       | string \| null  | `ZAID_MODEL`, else `null`.                                                                                      |
| `configuredModelSource` | string \| null  | Where `configuredModel` came from: `"env"`, `"file"`, or `null` when no model is set.                           |
| `apiKey`                | string          | `"set"` when `ZAID_API_KEY` is set, `"default"` when zaid sends `local`. Never the key itself.                  |
| `apiKeySource`          | string          | Where the API key came from: `"env"`, `"file"`, or `"default"`.                                                 |
| `configPath`            | string          | Resolved config file path. Empty when `HOME` is unset and no `ZAID_CONFIG`/`XDG_CONFIG_HOME` applies.           |
| `configExists`          | boolean         | Whether a regular file exists at `configPath`.                                                                  |
| `connected`             | boolean         | Whether `GET /models` returned 2xx.                                                                             |
| `modelCount`            | number \| null  | `null` when `connected: false`.                                                                                 |
| `modelListed`           | boolean \| null | Whether the model is in `/models`. `null` when no model is set or `connected: false`.                           |
| `generationWorks`       | boolean \| null | Whether the completion succeeded. `null` when not attempted.                                                    |
| `serverLatency`         | number \| null  | Total elapsed milliseconds (one decimal, retries included) for `GET /models`.                                   |
| `generationLatency`     | number \| null  | Total elapsed milliseconds (one decimal, retries included) for the completion probe. `null` when not attempted. |
| `error`                 | string          | Only present when exit code is 1.                                                                               |

`connected: false` with exit 0 is valid: the endpoint lacks `/models` but completions work. Check the exit code or `generationWorks`, not `connected`.

## Shell completion

```bash
zaid completion bash
zaid completion zsh
zaid completion fish
zaid completion powershell
```

Each subcommand writes the completion script for that shell to stdout. Redirect or source it wherever your shell loads completions, or run `zaid completion <shell> --help` for the generated usage text.

## License

[MIT](LICENSE) © [Nilambar Sharma](https://www.nilambar.net)
