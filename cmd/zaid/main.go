// Command zaid is an AI-powered CLI toolkit.
package main

import (
	"fmt"
	"io"
	"os"
)

// version is injected at build time via -ldflags "-X main.version=<version>".
// It replaces src/lib/meta.mjs and easy-replace.json.
var version = "dev"

const description = "AI-powered CLI toolkit."

const usage = `Usage:
  zaid <command> [args] [options]

Run "zaid --help" to see available commands.`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run dispatches argv. Subcommands are wired in once internal/cli lands.
func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		printBanner(stderr)
		return 1
	}

	switch args[0] {
	case "-v", "--version":
		printLine(stdout, version)
		return 0
	case "-h", "--help":
		printBanner(stdout)
		return 0
	}

	// Errors go to stderr; command output and command errors stay on stdout.
	printLine(stderr, fmt.Sprintf("Unknown argument: %s", args[0]))
	return 1
}

// printBanner writes the description followed by the usage block.
func printBanner(w io.Writer) {
	printLine(w, description, "", usage)
}

// printLine writes each argument as its own line. CLI write errors are not
// actionable, so they are dropped on purpose.
func printLine(w io.Writer, lines ...string) {
	for _, line := range lines {
		_, _ = fmt.Fprintln(w, line)
	}
}
