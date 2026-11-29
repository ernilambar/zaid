package commands

import (
	"github.com/spf13/cobra"

	"github.com/ernilambar/zaid/internal/cli"
)

// Regex builds "zaid regex".
func Regex(s *cli.IO) *cobra.Command {
	return simpleCommand(s, simpleSpec{
		name:  "regex",
		short: "Convert a plain-English description into a regex pattern.",
		usage: `zaid regex "<description>" [--model <name>] [--temperature <n>] [--reasoning-effort <level>] [--json]`,
		examples: []string{
			`zaid regex "a date in YYYY-MM-DD format"`,
			`zaid regex "a valid email address"`,
		},
		system: "You are a regex expert. Convert the user description into a regex pattern. " +
			"Respond with exactly two lines: the regex pattern on the first line, then a one-line note " +
			"explaining what it matches. No markdown, no backticks, no extra sections.",
		temp:    0.2,
		spinner: defaultSpinner,
	})
}
