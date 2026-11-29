# zaid

AI-powered CLI toolkit.

## Install / Upgrade

**macOS** — Homebrew:

```bash
brew tap ernilambar/tap
brew trust ernilambar/tap
brew install ernilambar/tap/zaid
```

**macOS** — prebuilt binary (Apple Silicon):

```bash
curl -fL -o zaid https://github.com/ernilambar/zaid/releases/latest/download/zaid-darwin-arm64
xattr -d com.apple.quarantine zaid 2>/dev/null || true
chmod +x zaid
sudo mv zaid /usr/local/bin/
zaid --version
```

**From source** (requires [Go](https://go.dev), version in `go.mod`):

```bash
git clone https://github.com/ernilambar/zaid.git
cd zaid
make build
sudo mv zaid /usr/local/bin/
```

## Configure

Uses an OpenAI-compatible endpoint.

```bash
export ZAID_BASE_URL="<endpoint-url>"
export ZAID_API_KEY="<api-key>"   # optional, defaults to "local"
export ZAID_MODEL="<model-name>"  # optional if passing --model per command
```

**OpenAI:**

```bash
export ZAID_BASE_URL="https://api.openai.com/v1"
export ZAID_API_KEY="<openai-api-key>"
export ZAID_MODEL="gpt-4o-mini"
```

**Ollama** (local):

```bash
export ZAID_BASE_URL="http://localhost:11434/v1"
export ZAID_MODEL="llama3.1"
```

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
| `zaid status [--models]` | Check that the configured endpoint is reachable, optionally listing model IDs |

All commands accept `--model <name>` and `--temperature <n>`. All commands accept `--json` to print a single-line JSON object (no spinner, no streaming) instead of formatted output.

Commands that take free-text input also accept it piped via stdin when no argument is given, e.g. `cat error.log | zaid explain-error`.

See [docs/DOCS.md](docs/DOCS.md) for examples, flags, and the `--json` output reference for every command.

Shell completion: `zaid completion <bash|zsh|fish|powershell> --help`.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for local setup, the quality gate, test conventions, and the release process.

## License

[MIT](LICENSE) © [Nilambar Sharma](https://www.nilambar.net)
