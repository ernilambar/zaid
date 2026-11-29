package commands

import (
	"runtime"

	"github.com/spf13/cobra"

	"github.com/ernilambar/zaid/internal/ai"
	"github.com/ernilambar/zaid/internal/cli"
)

const shellCmdUsage = `zaid shell-cmd "<description>" [--os <macos|linux|windows>] [--model <name>] [--temperature <n>] [--reasoning-effort <level>] [--json]`

var shellOSes = []string{"macos", "linux", "windows"}

var shellOSLabels = map[string]string{"macos": "macOS", "linux": "Linux", "windows": "Windows"}

func detectOS() string {
	switch runtime.GOOS {
	case "darwin":
		return "macos"
	case "windows":
		return "windows"
	}
	return "linux"
}

// ShellCmd builds "zaid shell-cmd".
func ShellCmd(s *cli.IO) *cobra.Command {
	cmd, c := newCommand("shell-cmd", "Convert a plain-English description into a shell command.",
		`zaid shell-cmd "list all files modified in the last 7 days"`,
		`zaid shell-cmd "find duplicate lines in a file"`,
		`zaid shell-cmd "recursively set file permissions to 644" --os linux`)

	var osFlag string
	cmd.Flags().StringVar(&osFlag, "os", "", "Target OS for the generated command (choices: "+joinChoices(shellOSes)+"; default: auto-detected)")

	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		if err := checkChoice(cmd, "os", osFlag, shellOSes); err != nil {
			return err
		}

		input, err := s.GetInput(args, c.JSON, "Usage: "+shellCmdUsage)
		if err != nil {
			return err
		}

		targetOS := osFlag
		if targetOS == "" {
			targetOS = detectOS()
		}
		label := shellOSLabels[targetOS]

		system := "You are a " + label + " shell command expert. Convert the user description to a single shell command for " + label + ". " +
			"Return ONLY the command — no explanation, no markdown, no backticks."

		result, err := complete(cmd.Context(), s, c, ai.Request{System: system, Prompt: input, Temperature: c.Temperature(0.2)}, defaultSpinner)
		if err != nil {
			return err
		}

		if c.JSON {
			s.PrintJSON(struct {
				Input string `json:"input"`
				OS    string `json:"os"`
				basicOutput
			}{input, targetOS, newOutput(result)})
			return nil
		}

		s.Println(s.Cyan(result.Content))
		return nil
	}
	return cmd
}
