# Changelog

## X.X.X - YYYY-MM-DD
- Fixed: status now checks generation when /models is missing, key-protected, or returns non-JSON

## 3.0.4 - 2026-12-09
- Changed: status shows how long each request took, and --json adds serverLatency and generationLatency
- Changed: status shows whether each setting came from the environment, the config file, or the default

## 3.0.3 - 2026-12-01
- Added: render streamed Markdown on color terminals, with aligned tables; piped output stays raw
- Changed: summarize keeps paragraph breaks in the extracted article text

## 3.0.2 - 2026-11-30
- Added: TOML config file support (~/.config/zaid/config.toml), overridden by env and flags
- Changed: `status` shows the config file path and whether it exists
- Changed: `status --json` adds `configPath` and `configExists`

## 3.0.1 - 2026-11-29
- Added: `--reasoning-effort` flag and `ZAID_REASONING_EFFORT` env var for reasoning models
- Changed: the default temperature is not sent when a reasoning effort is set
- Changed: `status` sends a test completion and exits 1 when the model cannot generate
- Changed: `status` treats a `/models` HTTP error as a warning when a model is set

## 3.0.0 - 2026-11-28
- Changed: smaller standalone binary (~10 MB)
- Changed: refreshed `--help` and usage text
- Changed: `zaid completion` now takes a shell argument (`bash`, `zsh`, `fish`, `powershell`)
- Changed: clearer error text for unknown commands, unknown flags and invalid choices

## 2.0.1 - 2026-11-21
- Fixed: requests now send the `x-opencode-session` header required by OpenCode Go/Zen (400 `MissingSessionID`)

## 2.0.0 - 2026-10-14
- Changed: macOS prebuilt releases are now Apple Silicon (arm64) only, dropping Intel (x64) support
- Changed: replaced the `standard` linter with `eslint` and `neostandard`
- Changed: updated dependencies
- Fixed: macOS binaries are built on macOS runners so they are properly signed

## 1.0.5 - 2026-08-26
- Added: `man` command to explain shell commands and common flags
- Added: `proofread --style` flag to rewrite in a specific tone
- Changed: endpoint errors now fail gracefully with the underlying cause instead of a stack trace

## 1.0.4 - 2026-08-22
- Changed: clarify the task for "nepali-writer" command
- Changed: echo command input only on TTY

## 1.0.3 - 2026-08-10
- Added: pr-summary --base flag to override the auto-detected base branch

## 1.0.2 - 2026-08-08
- Fixed: pr-summary and summarize --json output now include the input field

## 1.0.1 - 2026-07-28
- Changed: regex command now generates a pattern from a plain-English description

## 1.0.0 - 2026-07-28
- Initial release
