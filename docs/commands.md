# Commands

All commands run through the single `zaid` binary: `zaid <command> ...`. All AI commands accept `--model <name>`, `--temperature <n>`, `--reasoning-effort <level>`, and `--json` (single-line JSON output, no spinner/streaming); `status` accepts only `--json`. Use `zaid <command> --help` for usage.

`--reasoning-effort` is passed through as `reasoning_effort`; `ZAID_REASONING_EFFORT` provides the default, and the flag overrides it. When an effort is set, the command's default temperature is not sent; an explicit `--temperature` is still sent. `status` reads `ZAID_MODEL` and `ZAID_REASONING_EFFORT` from the environment or the config file (`model`, `reasoning_effort`) and has no `--model`, `--temperature`, or `--reasoning-effort` flag.

Free-text commands (`ask`, `email-writer`, `explain-error`, `function-info`, `man`, `nepali-writer`, `proofread`, `regex`, `shell-cmd`) also accept input piped via stdin when no argument is given. `summarize` reads a URL, a file, or positional text — not stdin. `rename-image` takes one image path, or a path piped via stdin.

## `--json` field reference

Fields that recur across commands mean the same thing everywhere they appear:

- `input` — the exact text sent to the model (positional args joined, stdin, or file/URL content after truncation).
- `output` — the model's response.
- `model` — the model actually used to serve the request (`--model` override or `ZAID_MODEL`).
- `usage` — token usage object as reported by the endpoint (`{ prompt_tokens, completion_tokens, total_tokens }`), or `null` if not reported.

Anything command-specific is called out under that command below.

## ask

Ask a general question, optionally overriding the system prompt.

```bash
zaid ask "What is the difference between TCP and UDP?"
zaid ask "Rewrite this sentence formally: hey can u send the file" --system "You are a concise editor."
```

**JSON output:**

```json
{ "input": "...", "system": null, "output": "...", "model": "gpt-4o-mini", "usage": { "prompt_tokens": 12, "completion_tokens": 34, "total_tokens": 46 } }
```

`system` — the system prompt in effect: the `--system` value, or `null` if the default was used.

## email-writer

Compose a formal email from notes or a rough draft.

```bash
zaid email-writer "tell client the deadline moved to friday, need their assets by wednesday"
cat notes.txt | zaid email-writer
```

**JSON output:**

```json
{ "input": "...", "output": "...", "model": "gpt-4o-mini", "usage": { "prompt_tokens": 12, "completion_tokens": 34, "total_tokens": 46 } }
```

## explain-error

Analyze error output and get a concise explanation with a fix.

```bash
zaid explain-error "npm ERR! code ENOENT"
zaid explain-error "$(cat error.log)"
```

**JSON output:**

```json
{ "input": "...", "output": "...", "model": "gpt-4o-mini", "usage": { "prompt_tokens": 12, "completion_tokens": 34, "total_tokens": 46 } }
```

## function-info

Explain a PHP function or WordPress hook/action/filter.

```bash
zaid function-info array_map
zaid function-info wp_head
```

**JSON output:**

```json
{ "input": "...", "output": "...", "model": "gpt-4o-mini", "usage": { "prompt_tokens": 12, "completion_tokens": 34, "total_tokens": 46 } }
```

## man

Explain a shell command and its common flags.

```bash
zaid man "git log"
zaid man "tar -czf"
```

**JSON output:**

```json
{ "input": "...", "output": "...", "model": "gpt-4o-mini", "usage": { "prompt_tokens": 12, "completion_tokens": 34, "total_tokens": 46 } }
```

## nepali-writer

Translate text into Nepali (Devanagari script).

```bash
zaid nepali-writer "Hello, how are you?"
```

**JSON output:**

```json
{ "input": "...", "output": "...", "model": "gpt-4o-mini", "usage": { "prompt_tokens": 12, "completion_tokens": 34, "total_tokens": 46 } }
```

## pr-summary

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

**JSON output:**

```json
{ "input": "...", "source": "git", "base": "origin/main", "compare": "origin/main..HEAD", "output": "...", "model": "gpt-4o-mini", "usage": { "prompt_tokens": 12, "completion_tokens": 34, "total_tokens": 46 } }
```

`input` — the diff actually sent, truncated to 12000 chars.
`source` — where the diff came from: a file path, or `"git"` when read from `git diff`.
`base` — the resolved base branch, or `null` when using a file, or when no base could be auto-detected (falls back to working-tree diff).
`compare` — the comparison performed, e.g. `"origin/main..HEAD"`, or `"working-tree (no base branch detected — pass --base to diff against a branch)"` when auto-detection found nothing; `null` when using a file.

## proofread

Proofread text and return corrected output, preserving format. Optionally rewrite the tone with `--style <professional|formal|friendly|neutral|empathetic|assertive>`.

```bash
zaid proofread "Their are many reasons why this is importent."
zaid proofread "hey sorry i missed your email" --style formal
cat draft.md | zaid proofread
```

**JSON output:**

```json
{ "input": "...", "style": null, "output": "...", "model": "gpt-4o-mini", "usage": { "prompt_tokens": 12, "completion_tokens": 34, "total_tokens": 46 } }
```

`style` — the `--style` value, or `null` when no style was requested.

## regex

Convert a plain-English description into a regex pattern.

```bash
zaid regex "a date in YYYY-MM-DD format"
zaid regex "a valid email address"
```

**JSON output:**

```json
{ "input": "...", "output": "...", "model": "gpt-4o-mini", "usage": { "prompt_tokens": 12, "completion_tokens": 34, "total_tokens": 46 } }
```

## rename-image

Rename an image file to a kebab-case name suggested by a vision-capable model.

```bash
zaid rename-image DCIM/IMG_2043.JPG
zaid rename-image DCIM/IMG_2043.JPG --dry-run
zaid rename-image "Screenshot 2026-12-13 at 10.20.46 PM.png" --json
zaid rename-image DCIM/IMG_2043.JPG --model deepseek-v4.1-flash
```

The new name keeps the original extension and stays in the same directory. If the name is taken, `-2`, `-3`, and so on is appended; an existing file is never replaced. Requires a model that accepts images; when the configured model is text-only, pass a vision-capable one with `--model`.

`--dry-run` prints the target path and exits without renaming; the model is still called.

**JSON output:**

```json
{ "path": "DCIM/IMG_2043.JPG", "target": "DCIM/golden-gate-sunset.JPG", "renamed": true, "output": "golden-gate-sunset", "model": "gpt-4o-mini", "usage": { "prompt_tokens": 12, "completion_tokens": 5, "total_tokens": 17 } }
```

`path` — the original file path.
`target` — the final path, with the original extension and any conflict suffix.
`renamed` — `true` when the file was moved; `false` with `--dry-run` or when the suggested name matches the current one.
`output` — the filename stem returned by the model.

## shell-cmd

Convert a plain-English description into a shell command. Targets the OS you're running on by default; override with `--os <macos|linux|windows>`.

```bash
zaid shell-cmd "list all files modified in the last 7 days"
zaid shell-cmd "recursively set file permissions to 644" --os linux
```

**JSON output:**

```json
{ "input": "...", "os": "macos", "output": "...", "model": "gpt-4o-mini", "usage": { "prompt_tokens": 12, "completion_tokens": 34, "total_tokens": 46 } }
```

`os` — target OS used for generation: `macos`, `linux`, or `windows` (`--os`, or auto-detected).

## summarize

Summarize a URL, local text file, or direct text as bullet points.

```bash
zaid summarize https://example.com/article
zaid summarize notes.txt
zaid summarize "paste your text here"
```

**JSON output:**

```json
{ "input": "...", "source": "https://example.com/article", "output": "...", "model": "gpt-4o-mini", "usage": { "prompt_tokens": 12, "completion_tokens": 34, "total_tokens": 46 } }
```

`input` — the extracted text actually sent, truncated to 8000 chars.
`source` — where `input` came from: a URL, a file path, or `"text"` for direct positional text.

## status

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

Each setting shows where its value came from: `env` or `file`. An API key that is not configured shows `default (local)` instead. The `Config` line shows the config file path that was resolved (see the lookup order in [install.md](install.md#config-file)) and whether a file exists there. The path is printed even when the settings come from environment variables and the file is absent.

The checklist also shows how long each request took, as whole units with no decimal part: milliseconds under a second, seconds at or above it (for example `1s`). Failed checks show their duration too, in parentheses after the error.

**Exit code:**

| `/models` | `ZAID_MODEL` set | Exit |
|---|---|---|
| 2xx | no | 0 |
| any failure | no | 1 |
| any failure | yes | 0 if the completion works, else 1 |

Anything `/models` does — a connection error, timeout, HTTP error (401, 404, …), or a non-JSON body — is only a warning when `ZAID_MODEL` is set, because some providers omit the endpoint or protect it with an API key. The completion probe decides. Without a model, `/models` is the only check and its failure is fatal.

**JSON output:**

```json
{ "baseUrl": "http://localhost:1234/v1", "baseUrlSource": "env", "configuredModel": "gpt-4o-mini", "configuredModelSource": "file", "apiKey": "set", "apiKeySource": "env", "configPath": "/home/you/.config/zaid/config.toml", "configExists": true, "connected": true, "modelCount": 12, "modelListed": true, "generationWorks": true, "serverLatency": 12.3, "generationLatency": 48.7 }
```

| Field | Type | Meaning |
|---|---|---|
| `baseUrl` | string | `ZAID_BASE_URL`. |
| `baseUrlSource` | string | Where `baseUrl` came from: `"env"` or `"file"`. |
| `configuredModel` | string \| null | `ZAID_MODEL`, else `null`. |
| `configuredModelSource` | string \| null | Where `configuredModel` came from: `"env"`, `"file"`, or `null` when no model is set. |
| `apiKey` | string | `"set"` when `ZAID_API_KEY` is set, `"default"` when zaid sends `local`. Never the key itself. |
| `apiKeySource` | string | Where the API key came from: `"env"`, `"file"`, or `"default"`. |
| `configPath` | string | Resolved config file path. Empty when `HOME` is unset and no `ZAID_CONFIG`/`XDG_CONFIG_HOME` applies. |
| `configExists` | boolean | Whether a regular file exists at `configPath`. |
| `connected` | boolean | Whether `GET /models` returned 2xx. |
| `modelCount` | number \| null | `null` when `connected: false`. |
| `modelListed` | boolean \| null | Whether the model is in `/models`. `null` when no model is set or `connected: false`. |
| `generationWorks` | boolean \| null | Whether the completion succeeded. `null` when not attempted. |
| `serverLatency` | number \| null | Total elapsed milliseconds (one decimal, retries included) for `GET /models`. |
| `generationLatency` | number \| null | Total elapsed milliseconds (one decimal, retries included) for the completion probe. `null` when not attempted. |
| `error` | string | Only present when exit code is 1. |

`connected: false` with exit 0 is valid: the endpoint lacks `/models` but completions work. Check the exit code or `generationWorks`, not `connected`.

## Errors

Any command that fails validation before hitting the network emits:

```json
{ "error": "pr-summary: not a valid file: /nonexistent/path.diff" }
```

and exits with status **1**. This is the universal error shape — always exactly `{ "error": string }`, no other keys. The one exception is `status`: once config resolves, its failures use the full status payload above.

This contract covers errors raised *after* argv has parsed successfully (inside a command's handler). It does not cover argument-syntax errors — an unknown command, an unknown flag, or an invalid choice value (e.g. `--os bogus`) — which are parse-time failures, not command-level errors. Those print a plain-text error to stderr and exit **1** regardless of `--json`. This matches how other `--json`/`--output json` CLIs (`gh`, `aws`) behave: a mistyped flag is a syntax error the parser catches before it knows what output format was requested, not something the command gets a chance to format.

## Exit code 0 with an `error`-shaped payload

One deliberate exception: if a free-text command (`ask`, `email-writer`, `explain-error`, `function-info`, `man`, `nepali-writer`, `proofread`, `regex`, `shell-cmd`) is invoked with no positional args and no piped stdin, it prints `{ "error": "<usage string>" }` and exits **0**. This is usage-hint behavior (equivalent to `--help`), not a failure — the command was not given enough to run, but nothing went wrong. Don't treat exit code 0 as proof the `error` key is absent; check the key itself.

`rename-image` also uses this path: with no path argument and no piped stdin it prints the usage payload and exits **0**.

`pr-summary` and `summarize` do not use this path: with no usable input they emit a normal command error and exit **1** (`pr-summary: no diff found.` in an empty repo; `summarize: no readable text found.`).
