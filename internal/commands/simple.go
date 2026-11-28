package commands

import (
	"github.com/spf13/cobra"

	"github.com/ernilambar/zaid/internal/ai"
	"github.com/ernilambar/zaid/internal/cli"
)

type echoMode int

const (
	echoNone   echoMode = iota
	echoBefore          // before the reply: ask, man, function-info
	echoAfter           // after the reply: proofread, email-writer
)

// simpleSpec describes a command whose only input is free text and whose
// --json payload is {input, output, model, usage}.
type simpleSpec struct {
	name     string
	short    string
	usage    string
	examples []string
	system   string
	prompt   func(input string) string // nil sends the input as-is
	temp     float64
	spinner  string
	stream   bool
	echo     echoMode
}

func simpleCommand(s *cli.IO, spec simpleSpec) *cobra.Command {
	cmd, c := newCommand(spec.name, spec.short, spec.examples...)

	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		input, err := s.GetInput(args, c.JSON, "Usage: "+spec.usage)
		if err != nil {
			return err
		}

		if spec.echo == echoBefore && !c.JSON {
			s.EchoInput(input)
		}

		prompt := input
		if spec.prompt != nil {
			prompt = spec.prompt(input)
		}

		call := complete
		if spec.stream {
			call = stream
		}
		result, err := call(cmd.Context(), s, c, ai.Request{System: spec.system, Prompt: prompt, Temperature: c.Temperature(spec.temp)}, spec.spinner)
		if err != nil {
			return err
		}

		switch {
		case c.JSON:
			s.PrintJSON(basicPayload{input, newOutput(result)})
		case !spec.stream:
			if spec.echo == echoAfter {
				s.EchoInput(input)
			}
			s.Println(result.Content)
		}
		return nil
	}
	return cmd
}
