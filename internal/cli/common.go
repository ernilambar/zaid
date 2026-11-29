package cli

import (
	"github.com/spf13/cobra"

	"github.com/ernilambar/zaid/internal/ai"
)

// Common holds the flags every AI command accepts.
type Common struct {
	Model string
	JSON  bool

	temperature     float64
	reasoningEffort string
	cmd             *cobra.Command
}

// AddCommon registers --model, --temperature, --reasoning-effort and --json on cmd.
func AddCommon(cmd *cobra.Command) *Common {
	c := &Common{cmd: cmd}
	flags := cmd.Flags()
	flags.StringVar(&c.Model, "model", "", "Model name to use for this request")
	flags.Float64Var(&c.temperature, "temperature", 0, "Sampling temperature (0-2)")
	flags.StringVar(&c.reasoningEffort, "reasoning-effort", "", "Reasoning effort for reasoning models, e.g. low, medium, high")
	flags.BoolVar(&c.JSON, "json", false, "Print a single-line JSON object instead of formatted output")
	return c
}

// ReasoningEffort returns --reasoning-effort, else ZAID_REASONING_EFFORT.
func (c *Common) ReasoningEffort() string {
	return ai.ReasoningEffort(c.reasoningEffort)
}

// Temperature returns --temperature when it was passed (0 included). Otherwise
// it returns def, or nil when a reasoning effort is set so the model keeps its
// own default.
func (c *Common) Temperature(def float64) *float64 {
	if c.cmd.Flags().Changed("temperature") {
		return &c.temperature
	}
	if c.ReasoningEffort() != "" {
		return nil
	}
	return &def
}
