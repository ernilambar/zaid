// Package commands holds one file per zaid subcommand.
package commands

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/ernilambar/zaid/internal/ai"
	"github.com/ernilambar/zaid/internal/cli"
)

// All returns every subcommand bound to s.
func All(s *cli.IO) []*cobra.Command {
	return []*cobra.Command{
		Ask(s), ShellCmd(s), FunctionInfo(s), PRSummary(s), Proofread(s), EmailWriter(s),
		Regex(s), NepaliWriter(s), Summarize(s), ExplainError(s), Man(s), Status(s),
	}
}

const defaultSpinner = "Thinking..."

const endpointError = "failed to reach the endpoint: "

// basicOutput is the tail of every AI command's --json payload. Embedded
// structs flatten in place, so key order stays fixed.
type basicOutput struct {
	Output string          `json:"output"`
	Model  string          `json:"model"`
	Usage  json.RawMessage `json:"usage"`
}

func newOutput(r ai.Result) basicOutput {
	return basicOutput{Output: r.Content, Model: r.Model, Usage: r.Usage}
}

// basicPayload is {input, output, model, usage}.
type basicPayload struct {
	Input string `json:"input"`
	basicOutput
}

// newCommand builds a free-text command ("<name> [text..]") with the common
// flags.
func newCommand(name, short string, examples ...string) (*cobra.Command, *cli.Common) {
	cmd := &cobra.Command{
		Use:     name + " [text..]",
		Short:   short,
		Args:    cobra.ArbitraryArgs,
		Example: "  " + strings.Join(examples, "\n  "),
	}
	return cmd, cli.AddCommon(cmd)
}

// client resolves config (printing the contract error on failure) and builds
// an endpoint client.
func client(s *cli.IO, jsonOut bool, model string) (*ai.Client, error) {
	cfg, err := ai.RequireAIConfig(model)
	if err != nil {
		return nil, s.Fail(jsonOut, err.Error())
	}
	return ai.NewClient(cfg), nil
}

// complete mirrors aiRequest: a non-streaming call behind a spinner.
func complete(ctx context.Context, s *cli.IO, c *cli.Common, req ai.Request, spinnerText string) (ai.Result, error) {
	cl, err := client(s, c.JSON, c.Model)
	if err != nil {
		return ai.Result{}, err
	}

	sp := s.StartSpinner(spinnerText, c.JSON)
	result, err := cl.Complete(ctx, req)
	sp.Stop()
	if err != nil {
		return ai.Result{}, s.Fail(c.JSON, endpointError+ai.Message(err))
	}
	return result, nil
}

// stream mirrors aiStreamRequest: under --json it is a non-streaming call;
// otherwise deltas go straight to stdout and the spinner runs until the first.
func stream(ctx context.Context, s *cli.IO, c *cli.Common, req ai.Request, spinnerText string) (ai.Result, error) {
	if c.JSON {
		return complete(ctx, s, c, req, spinnerText)
	}

	cl, err := client(s, false, c.Model)
	if err != nil {
		return ai.Result{}, err
	}

	sp := s.StartSpinner(spinnerText, false)
	err = cl.Stream(ctx, req, func(delta string) error {
		sp.Stop()
		_, werr := fmt.Fprint(s.Out, delta)
		return werr
	})
	sp.Stop()
	if err != nil {
		return ai.Result{}, s.Fail(false, endpointError+ai.Message(err))
	}

	_, _ = fmt.Fprintln(s.Out)
	return ai.Result{}, nil
}

// checkChoice validates a string flag against its allowed values, like yargs
// choices. Unset flags pass.
func checkChoice(cmd *cobra.Command, flag, value string, choices []string) error {
	if !cmd.Flags().Changed(flag) || slices.Contains(choices, value) {
		return nil
	}
	return fmt.Errorf("invalid value %q for --%s: choices are %s", value, flag, strings.Join(choices, ", "))
}

// truncateUTF16 keeps at most n UTF-16 code units, like JS String.slice(0, n).
// A surrogate pair that would be split is dropped whole: Go strings cannot
// hold the lone high surrogate JS would keep.
func truncateUTF16(s string, n int) string {
	units := 0
	for i, r := range s {
		size := 1
		if r > 0xFFFF {
			size = 2
		}
		if units+size > n {
			return s[:i]
		}
		units += size
	}
	return s
}

func joinChoices(choices []string) string {
	return strings.Join(choices, "|")
}
