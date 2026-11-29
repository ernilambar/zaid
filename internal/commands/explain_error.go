package commands

import (
	"github.com/spf13/cobra"

	"github.com/ernilambar/zaid/internal/cli"
)

// ExplainError builds "zaid explain-error".
func ExplainError(s *cli.IO) *cobra.Command {
	return simpleCommand(s, simpleSpec{
		name:  "explain-error",
		short: "Analyze error output and get a concise explanation with a fix.",
		usage: `zaid explain-error "<error output>" [--model <name>] [--temperature <n>] [--reasoning-effort <level>] [--json]`,
		examples: []string{
			`zaid explain-error "npm ERR! code ENOENT"`,
			`zaid explain-error "$(cat error.log)"`,
		},
		system: "You are an expert CLI troubleshooting assistant. Analyze the error output and respond with: " +
			"one sentence explaining what the error is and why it occurred, followed by a concise, copy-pasteable fix.",
		prompt:  func(input string) string { return "Error output:\n" + input },
		temp:    0.1,
		spinner: "Analysing...",
	})
}
