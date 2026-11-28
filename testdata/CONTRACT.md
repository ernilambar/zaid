# zaid Behavioral Contract

Frozen from v2.0.1 under the Bun runtime (the shipped artifact). Enforced by `test/contract.test.mjs`.

| # | Area | Contract | Evidence |
|---|---|---|---|
| 1 | Runtime | Contract is Bun's behavior. Node gives different transport errors (`bad port` vs `ECONNREFUSED: Unable to connect…`) | `errors/refused-*` |
| 2 | Streams | All command output **and all errors** (`fail()`, usage) go to **stdout**. stderr carries only the spinner and framework (yargs) parse errors | every golden `stderr: ""` |
| 3 | Exit codes | Success `0`. Empty input → usage, **exit 0**. Config, network, and validation errors → exit 1. Framework parse errors → exit 1 | `*/empty-*`, `config/*` |
| 4 | `--json` | One compact line + `\n`. No HTML escaping (`<b>`, `&` stay literal). Non-ASCII stays literal (no `\u` escapes). Key order is fixed per command | `*/json` |
| 5 | `--json` error | `{"error":"<msg>"}`, exit 1. Empty input under `--json` → `{"error":"Usage: …"}` with **exit 0** | `ask/empty-json` |
| 6 | Payload: AI cmds | `{input, [system\|os\|style\|source…], output, model, usage}`. `model` = requested model, not the server's. `usage` passed through verbatim, `null` if absent | `*/json` |
| 7 | Payload: status | `{baseUrl, configuredModel, connected, modelCount, [models]}`. On failure `{baseUrl, configuredModel, connected:false, error}` exit 1, error **not** prefixed | `status/*` |
| 8 | Input | Positional words joined with a space. If empty and stdin is not a TTY, read all of stdin and trim. No clipboard fallback | `ask/stdin-*` |
| 9 | Config | `ZAID_BASE_URL` missing → `ZAID_BASE_URL is not set.` Model missing → `Model is not set. Pass --model or set ZAID_MODEL.` Order: input first, then config, for most commands. `summarize` and `pr-summary` check config **first**. Config is always checked before any network call | `config/*`, `summarize/no-model-json` |
| 10 | Model | `--model` overrides `ZAID_MODEL`. `status` does not require a model | `config/model-flag-*`, `status/no-model-*` |
| 11 | URL join | `baseURL + "/chat/completions"` or `"/models"`, collapsing one trailing `/`. **No `/v1` is injected** | `url/*` |
| 12 | Headers | `Authorization: Bearer <ZAID_API_KEY\|"local">`, `x-opencode-session: ses_<32 hex>` on every API call. `Content-Type: application/json` only on POST. One session id per process, reused across retries. The `summarize` URL fetch sends none of these | `config/api-key-json`, `status/json`, `summarize/url-json` |
| 13 | Request body | `{model, stream, temperature, messages}`. `system` message omitted when empty. `--temperature 0` is sent as `0`, not replaced by the default | `config/temperature-*` |
| 14 | Retries | 2 retries (3 attempts) on 5xx, 408, 409, 429 and connection errors. Exponential backoff 0.5s→8s with jitter. Honors `retry-after-ms`/`retry-after` and `x-should-retry`. Never retries 401 or other 4xx. Timeout 10 min | `errors/server-error-*` (3 requests) |
| 15 | HTTP error text | `failed to reach the endpoint: <status> <error.message>` | `errors/unauthorized-*` |
| 16 | Stream vs non-stream | **Stream** in text mode: `ask`, `man`, `function-info`, `summarize`, `pr-summary`. **Non-stream** always: `shell-cmd`, `regex`, `proofread`, `email-writer`, `nepali-writer`, `explain-error`. `--json` always uses non-stream | request `body.stream` |
| 17 | Streaming output | Skip chunks until the first non-empty `delta.content` (role-only, empty, and `reasoning_content` deltas are dropped). Write deltas raw, untrimmed, then one `\n`. Ignore `:` comments, accept CRLF and `data:` without a space, stop at `[DONE]`, tolerate `choices: []` | `ask/text`, `stream/edge-sse` |
| 18 | Non-stream output | `content` is trimmed. Text mode prints it via `console.log` (shell-cmd in cyan when TTY) | `regex/text` |
| 19 | Echo | Input echoed as bold cyan `\n<text>\n` **only when stdout is a TTY** and never with `--json`. Order: before the reply for `ask`, `man`, `function-info`; **after** the reply for `proofread`, `email-writer`. None for `regex`, `shell-cmd`, `nepali-writer`, `explain-error` | TTY tests |
| 20 | Spinner | Writes to **stderr**, **not TTY-gated**. Disabled when the `CI` env var is set or with `--json`. Clears the line with `\r` when done | spinner tests |
| 21 | Color | chalk auto-detect on stdout: off when piped, off under `CI` unless a known CI vendor is detected, on for TTY + color `TERM` | TTY tests |
| 22 | shell-cmd | `--os` ∈ `macos\|linux\|windows` (case-sensitive), default from platform (`darwin→macos`, `win32→windows`, else `linux`). Labels `macOS`/`Linux`/`Windows` in the prompt | `shell-cmd/*` |
| 23 | proofread | `--style` ∈ `professional\|formal\|friendly\|neutral\|empathetic\|assertive`, case-sensitive. JSON `style` is `null` when unset | `proofread/*` |
| 24 | summarize | One arg matching `^https?://` (case-insensitive) → fetch + Readability `textContent`. One arg that is an existing **file** → read it. Otherwise all args joined = inline text (`source:"text"`). Trim, cap at **8000 UTF-16 units**. Empty → `summarize: no readable text found.` exit 1 (**not** the usage exit 0). Fetch non-2xx → `summarize: failed to fetch: <status> <statusText>` | `summarize/*` |
| 25 | pr-summary: file | An arg that is not a regular file (missing or a directory) → `pr-summary: not a valid file: <arg>` | `pr-summary/*-file-*`, `directory-arg-json` |
| 26 | pr-summary: git | Not a repo → `pr-summary: not inside a git repository.` `--base` that does not resolve → `pr-summary: base branch not found: <b>`. Explicit base with no merge-base → `pr-summary: could not compute merge-base with '<b>' (no shared history?).` | `pr-summary/*-base-json` |
| 27 | pr-summary: base | Auto-detect order: `origin/HEAD` target → `origin/main` → `origin/master` → `main` → `master`. Diff = `git diff <merge-base>` (working tree vs merge-base). No base found → `git diff`, label `working-tree (<reason> — pass --base to diff against a branch)` | `auto-base-*`, `origin-head-json`, `working-tree-fallback-*` |
| 28 | pr-summary: output | Text mode prints `Comparing: <label>` (dim) first. Empty diff → `pr-summary: no diff found.` Cap at **12000 UTF-16 units**. JSON adds `source` (`git`\|path), `base`, `compare` | `pr-summary/*` |
| 29 | Temperatures | 0.2: shell-cmd, regex, man, proofread, nepali-writer, function-info, explain-error. 0.3: ask, summarize, email-writer. 0.4: pr-summary | request `body.temperature` |
| 30 | Prompts | System prompts are part of the contract. Copy them verbatim | request `body.messages` |
| 31 | Lenient | Help, version, completion and framework parse-error text may change. Exit codes may not. Readability whitespace and transport error text may differ | `lenient` in `cases.json` |

## Harness

| Task | Command |
|---|---|
| Run | `bun test` or `node --test` (the CLI is always spawned under Bun) |
| Regenerate goldens | `UPDATE_GOLDEN=1 node --test test/contract.test.mjs` |
| Check another binary | `ZAID_BIN=/path/to/zaid node --test test/contract.test.mjs` (`lenient` cases compare exit code only) |
| Differential (JS vs Go) | `make diff` or `ZAID_GO_BIN=/path/to/zaid node --test test/differential.mjs`. Every command × {arg, piped stdin, empty} × {text, `--json`} × {success, 401, 500, refused}; compares stdout, stderr, exit code and requests. Allowlisted diffs: CONTRACT #1 (transport text), #31 (help/usage/completion/framework parse errors) |
| Mock routing | `ZAID_BASE_URL={{BASE}}/<scenario>`. Scenarios: `ok`, `sse-edge`, `unauthorized`, `server-error`, `not-found`, `slow`. `{{REFUSED}}` = closed port |
| Repo setups | `empty`, `unrelated`, `feature`, `origin-head`, `trunk-dirty`, defined in `setupRepo()` |
| Normalization | `{{BASE}}`, `{{REFUSED}}`, `{{FIXTURES}}`, `{{CWD}}`; session ids → `ses_<hex32 #n>` |
