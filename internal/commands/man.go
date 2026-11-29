package commands

import (
	"github.com/spf13/cobra"

	"github.com/ernilambar/zaid/internal/cli"
)

// Man builds "zaid man".
func Man(s *cli.IO) *cobra.Command {
	return simpleCommand(s, simpleSpec{
		name:  "man",
		short: "Explain a shell command and its common flags.",
		usage: `zaid man "<command>" [--model <name>] [--temperature <n>] [--reasoning-effort <level>] [--json]`,
		examples: []string{
			`zaid man "git log"`,
			`zaid man "tar -czf"`,
		},
		system: "You are an expert Unix/Linux and macOS shell tutor. The user gives a command, optionally with a subcommand or flags. " +
			"Explain exactly that command using this structure:\n\n" +
			"## Overview\n1-2 sentences on what it does.\n\n" +
			"## Syntax\n<command> [options] <args>\n\n" +
			"## Options\n- `-x, --xxx`: one-line description. List only the 5-10 most useful flags.\n\n" +
			"## Examples\n2-4 realistic, copy-pasteable examples, each with a one-line explanation.\n\n" +
			"If the name is not a real shell command, do not guess. Instead respond with:\n\n" +
			"## Suggestions\nOne sentence stating it was not found, then 3-5 real, similar commands with a one-line description each.\n\n" +
			"No preamble, no extra sections. Code in fenced blocks.",
		temp:    0.2,
		spinner: "Looking up...",
		stream:  true,
		echo:    echoBefore,
	})
}
