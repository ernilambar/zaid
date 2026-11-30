# zaid Behavioral Contract

Enforced by `cmd/zaid/contract_test.go` against a built binary.

| # | Area | Contract | Evidence |
|---|---|---|---|
| 1 | Transport errors | Connection failures surface the underlying net error, e.g. `dial tcp <addr>: connect: connection refused` | `errors/refused-*` |
| 2 | Streams | All command output **and all errors** (command failures, usage) go to **stdout**. stderr carries only the spinner and parse errors (unknown command or flag, invalid choice) | every golden `stderr: ""` |
| 3 | Exit codes | Success `0`. Empty input → usage, **exit 0**. Config, network, and validation errors → exit 1. Framework parse errors → exit 1 | `*/empty-*`, `config/*` |
| 4 | `--json` | One compact line + `\n`. No HTML escaping (`<b>`, `&` stay literal). Non-ASCII stays literal (no `\u` escapes). Key order is fixed per command | `*/json` |
| 5 | `--json` error | `{"error":"<msg>"}`, exit 1. Empty input under `--json` → `{"error":"Usage: …"}` with **exit 0** | `ask/empty-json` |
| 6 | Payload: AI cmds | `{input, [system\|os\|style\|source…], output, model, usage}`. `model` = requested model, not the server's. `usage` passed through verbatim, `null` if absent | `*/json` |
| 7 | Payload: status | One shape: `{baseUrl, configuredModel, apiKey, configPath, configExists, connected, modelCount, modelListed, generationWorks, [error]}`. `apiKey` is `"set"`/`"default"`, never the value. `configPath` is the resolved config file path (empty when HOME is unset), `configExists` = a regular file exists there. `connected` = `/models` returned 2xx. `modelCount`/`modelListed`/`generationWorks` are `null` when their check did not run. `error` present iff exit 1, **not** prefixed. Config errors keep the rule-5 shape | `status/*` |
| 8 | Input | Positional words joined with a space. If empty and stdin is not a TTY, read all of stdin and trim. No clipboard fallback | `ask/stdin-*` |
| 9 | Config | `ZAID_BASE_URL` missing → `ZAID_BASE_URL is not set. Set it or add base_url to the config file.` Model missing → `Model is not set. Pass --model, set ZAID_MODEL, or add model to the config file.` Precedence per setting, first non-empty value wins: flag where one exists, then env, then the config file (`base_url`, `api_key`, `model`, `reasoning_effort`). File path: `ZAID_CONFIG`, else `$XDG_CONFIG_HOME/zaid/config.toml` (absolute values only), else `~/.config/zaid/config.toml`; a missing file at the default paths is not an error. Unknown keys are rejected and syntax errors are reported — nothing after a table header, no duplicate keys. Read failure → `config file: <os error>`; invalid TOML → `config file <path>: <toml error>`; unknown key → `config file <path>: unknown key "<key>"`. File errors are reported on **every** run that resolves config, even when env and flags supply every value; the not-set messages name the config key, never the file path. Order: input first, then config, for most commands. `summarize` and `pr-summary` check config **first**. Config is always checked before any network call | `config/*`, `summarize/no-model-json` |
| 10 | Model | `--model` overrides `ZAID_MODEL`. `status` has no `--model` flag; it checks `ZAID_MODEL` and does not require one. `status` sends `GET /models` (5s limit) then, if a model is set, a non-stream probe `"Reply with OK"` at temperature `0` (60s limit); with `ZAID_REASONING_EFFORT` set, the probe sends that effort and no temperature. Exit 1 when: `/models` has a connection error; `/models` returns an HTTP error and no model is set; the probe errors or returns empty content. A model missing from `/models`, or a `/models` HTTP error with a model set, is only a warning | `config/model-flag-*`, `status/no-model-*`, `status/model-*`, `status/models-404-*`, `status/generation-fails-json`, `status/reasoning-effort-json` |
| 11 | URL join | `baseURL + "/chat/completions"` or `"/models"`, collapsing one trailing `/`. **No `/v1` is injected** | `url/*` |
| 12 | Headers | `Authorization: Bearer <ZAID_API_KEY\|"local">`, `x-opencode-session: ses_<32 hex>` on every API call. `Content-Type: application/json` only on POST. One session id per process, reused across retries. The `summarize` URL fetch sends none of these | `config/api-key-json`, `status/json`, `summarize/url-json` |
| 13 | Request body | `{model, stream, [temperature], [reasoning_effort], messages}`. `system` message omitted when empty. `--temperature 0` is sent as `0`, not replaced by the default. `--reasoning-effort` overrides `ZAID_REASONING_EFFORT`; the value is passed through unchecked and omitted when empty. When an effort is set, `temperature` is omitted unless `--temperature` is passed | `config/temperature-*`, `config/reasoning-effort-*` |
| 14 | Retries | 2 retries (3 attempts) on 5xx, 408, 409, 429 and connection errors. Exponential backoff 0.5s→8s with jitter. Honors `retry-after-ms`/`retry-after` and `x-should-retry`. Never retries 401 or other 4xx. Timeout 10 min | `errors/server-error-*` (3 requests) |
| 15 | HTTP error text | `failed to reach the endpoint: <status> <error.message>` | `errors/unauthorized-*` |
| 16 | Stream vs non-stream | **Stream** in text mode: `ask`, `man`, `function-info`, `summarize`, `pr-summary`. **Non-stream** always: `shell-cmd`, `regex`, `proofread`, `email-writer`, `nepali-writer`, `explain-error`. `--json` always uses non-stream | request `body.stream` |
| 17 | Streaming output | Skip chunks until the first non-empty `delta.content` (role-only, empty, and `reasoning_content` deltas are dropped). Write deltas raw, untrimmed, then one `\n`. Ignore `:` comments, accept CRLF and `data:` without a space, stop at `[DONE]`, tolerate `choices: []` | `ask/text`, `stream/edge-sse` |
| 18 | Non-stream output | `content` is trimmed. Text mode prints it plus `\n` (shell-cmd in cyan when TTY) | `regex/text` |
| 19 | Echo | Input echoed as bold cyan `\n<text>\n` **only when stdout is a TTY** and never with `--json`. Order: before the reply for `ask`, `man`, `function-info`; **after** the reply for `proofread`, `email-writer`. None for `regex`, `shell-cmd`, `nepali-writer`, `explain-error` | TTY tests |
| 20 | Spinner | Writes to **stderr**, **not TTY-gated**. Disabled when the `CI` env var is set or with `--json`. Clears the line with `\r` when done | spinner tests |
| 21 | Color | Auto-detected on stdout: off when piped or `TERM=dumb`, off under `CI` unless a known CI vendor is detected, on for TTY + color `TERM` | TTY tests |
| 22 | shell-cmd | `--os` ∈ `macos\|linux\|windows` (case-sensitive), default from platform (`darwin→macos`, `win32→windows`, else `linux`). Labels `macOS`/`Linux`/`Windows` in the prompt | `shell-cmd/*` |
| 23 | proofread | `--style` ∈ `professional\|formal\|friendly\|neutral\|empathetic\|assertive`, case-sensitive. JSON `style` is `null` when unset | `proofread/*` |
| 24 | summarize | One arg matching `^https?://` (case-insensitive) → fetch + Readability `textContent`. One arg that is an existing **file** → read it. Otherwise all args joined = inline text (`source:"text"`). Trim, cap at **8000 UTF-16 units**. Empty → `summarize: no readable text found.` exit 1 (**not** the usage exit 0). Fetch non-2xx → `summarize: failed to fetch: <status> <statusText>` | `summarize/*` |
| 25 | pr-summary: file | An arg that is not a regular file (missing or a directory) → `pr-summary: not a valid file: <arg>` | `pr-summary/*-file-*`, `directory-arg-json` |
| 26 | pr-summary: git | Not a repo → `pr-summary: not inside a git repository.` `--base` that does not resolve → `pr-summary: base branch not found: <b>`. Explicit base with no merge-base → `pr-summary: could not compute merge-base with '<b>' (no shared history?).` | `pr-summary/*-base-json` |
| 27 | pr-summary: base | Auto-detect order: `origin/HEAD` target → `origin/main` → `origin/master` → `main` → `master`. Diff = `git diff <merge-base>` (working tree vs merge-base). No base found → `git diff`, label `working-tree (<reason> — pass --base to diff against a branch)` | `auto-base-*`, `origin-head-json`, `working-tree-fallback-*` |
| 28 | pr-summary: output | Text mode prints `Comparing: <label>` (dim) first. Empty diff → `pr-summary: no diff found.` Cap at **12000 UTF-16 units**. JSON adds `source` (`git`\|path), `base`, `compare` | `pr-summary/*` |
| 29 | Temperatures | Defaults, sent unless a reasoning effort is set. 0.2: shell-cmd, regex, man, proofread, nepali-writer, function-info, explain-error. 0.3: ask, summarize, email-writer. 0.4: pr-summary | request `body.temperature` |
| 30 | Prompts | System prompts are part of the contract. Change them only deliberately and regenerate goldens | request `body.messages` |
| 31 | Lenient | Version is injected at build time, so only its exit code is compared | `lenient` in `cases.json` |

## Harness

| Task | Command |
|---|---|
| Run | `make test` or `go test ./cmd/zaid` (builds the binary into a temp dir) |
| Regenerate goldens | `UPDATE_GOLDEN=1 go test ./cmd/zaid -run TestContract` |
| Check another binary | `ZAID_BIN=/path/to/zaid go test ./cmd/zaid` (`lenient` cases compare exit code only) |
| Mock routing | `ZAID_BASE_URL={{BASE}}/<scenario>`. Scenarios: `ok`, `sse-edge`, `unauthorized`, `server-error`, `not-found`, `slow`. `{{REFUSED}}` = closed port |
| Repo setups | `empty`, `unrelated`, `feature`, `origin-head`, `trunk-dirty`, defined in `setupRepo()` (`cmd/zaid/contract_test.go`) |
| Config file | `config` in `cases.json` writes `<cwd>/.config/zaid/config.toml` (after `{{BASE}}` substitution). `HOME` is `cwd`, so it is the default path; a case with `config` must not set `repo` |
| Normalization | `{{BASE}}`, `{{REFUSED}}`, `{{REFUSED_ADDR}}`, `{{FIXTURES}}`, `{{CWD}}`; session ids → `ses_<hex32 #n>` |
