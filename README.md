# zaid

AI-powered CLI toolkit for everyday tasks, using any OpenAI-compatible model.

## Quick start

```bash
brew tap ernilambar/tap
brew trust ernilambar/tap
brew install ernilambar/tap/zaid

export ZAID_BASE_URL="<endpoint-url>"
export ZAID_MODEL="<model-name>"
```

`ZAID_API_KEY` is optional and defaults to `"local"`. Prebuilt binaries, building from source, OpenAI/Ollama examples, endpoint checks, and shell completion: [docs/install.md](docs/install.md).

## Commands

All commands run through the single `zaid` binary: `zaid <command> ...`. Run `zaid --help` to list them, or `zaid <command> --help` for usage and examples.

| Command | Description |
| --- | --- |
| `zaid ask "<question>" [--system "<prompt>"]` | Ask a general question, optionally overriding the system prompt |
| `zaid shell-cmd "<description>" [--os <macos\|linux\|windows>]` | Convert plain English into a shell command, targeting your OS by default |
| `zaid man "<command>"` | Explain a shell command and its common flags |
| `zaid function-info <name>` | Explain a PHP function or WordPress hook/action/filter |
| `zaid pr-summary [diff-file]` | Generate a PR title and summary from a git diff |
| `zaid proofread "<text>"` | Proofread text and return corrected output, preserving format |
| `zaid email-writer "<notes or draft>"` | Compose a formal email from notes or a rough draft |
| `zaid regex "<description>"` | Convert a plain-English description into a regex pattern |
| `zaid nepali-writer "<text>"` | Translate text into Nepali (Devanagari script) |
| `zaid summarize <url\|file\|"text">` | Summarize a URL, local text file, or direct text as bullet points |
| `zaid explain-error "<error output>"` | Analyze error output and get a concise explanation with a fix |
| `zaid status [--models] [--model <name>]` | Check that the configured endpoint and model work, optionally listing model IDs |

All AI commands accept `--model <name>`, `--temperature <n>` and `--reasoning-effort <level>`. Reasoning effort (e.g. `low`, `medium`, `high`) is passed through to the endpoint as `reasoning_effort`; set `ZAID_REASONING_EFFORT` to apply it to every command, including the `status` probe. When an effort is set, the command's default temperature is not sent (reasoning models reject or ignore it); an explicit `--temperature` is still sent. All commands accept `--json` to print a single-line JSON object (no spinner, no streaming) instead of formatted output.

Commands that take free-text input also accept it piped via stdin when no argument is given, e.g. `cat error.log | zaid explain-error`.

See [docs/commands.md](docs/commands.md) for examples, flags, and the `--json` output reference for every command.

## Examples

```bash
# Diagnose a failing build from its log
cat build.log | zaid explain-error

# Get a shell command for what you want to do, targeting this OS
zaid shell-cmd "find the 10 largest files under this directory"

# Learn a command and its useful flags before running it
zaid man "rsync -av"

# Fix grammar and typos without changing the formatting
zaid proofread "Their are many reasons why this is importent."

# Draft a PR title and description from your branch diff
zaid pr-summary --base main

# Check a WordPress hook's signature and usage
zaid function-info "wp_enqueue_script"

# Generate a regex, then use it
zaid regex "a semantic version like v1.2.3"

# Summarize an article's main points
zaid summarize https://example.com/article

# Script against the endpoint: list available models as plain lines
zaid status --json --models | jq -r '.models[]'
```

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for local setup, the quality gate, test conventions, and the release process.

## License

[MIT](LICENSE) © [Nilambar Sharma](https://www.nilambar.net)
