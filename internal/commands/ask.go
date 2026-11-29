package commands

import (
	"github.com/spf13/cobra"

	"github.com/ernilambar/zaid/internal/ai"
	"github.com/ernilambar/zaid/internal/cli"
)

const askUsage = `zaid ask "<question>" [--system "<prompt>"] [--model <name>] [--temperature <n>] [--reasoning-effort <level>] [--json]`

const askSystem = "Answer directly and concisely. No preamble, no filler, no unnecessary hedging. " +
	"Use short paragraphs or bullet points when it aids clarity. Stay on topic."

// Ask builds "zaid ask".
func Ask(s *cli.IO) *cobra.Command {
	cmd, c := newCommand("ask", "Ask a general question and get an AI response.",
		`zaid ask "What is the difference between TCP and UDP?"`,
		`zaid ask "Rewrite this sentence formally: hey can u send the file" --system "You are a concise editor."`)
	var system string
	cmd.Flags().StringVar(&system, "system", "", "Override the default system prompt")

	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		input, err := s.GetInput(args, c.JSON, "Usage: "+askUsage)
		if err != nil {
			return err
		}

		if !c.JSON {
			s.EchoInput(input)
		}

		prompt := system
		if prompt == "" {
			prompt = askSystem
		}

		result, err := stream(cmd.Context(), s, c, ai.Request{System: prompt, Prompt: input, Temperature: c.Temperature(0.3)}, defaultSpinner)
		if err != nil {
			return err
		}

		if c.JSON {
			var systemOut *string
			if system != "" {
				systemOut = &system
			}
			s.PrintJSON(struct {
				Input  string  `json:"input"`
				System *string `json:"system"`
				basicOutput
			}{input, systemOut, newOutput(result)})
		}
		return nil
	}
	return cmd
}
