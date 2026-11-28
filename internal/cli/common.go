package cli

import "github.com/spf13/cobra"

// Common holds the flags every AI command accepts.
type Common struct {
	Model string
	JSON  bool

	temperature float64
	cmd         *cobra.Command
}

// AddCommon registers --model, --temperature and --json on cmd.
func AddCommon(cmd *cobra.Command) *Common {
	c := &Common{cmd: cmd}
	flags := cmd.Flags()
	flags.StringVar(&c.Model, "model", "", "Model name to use for this request")
	flags.Float64Var(&c.temperature, "temperature", 0, "Sampling temperature (0-2)")
	flags.BoolVar(&c.JSON, "json", false, "Print a single-line JSON object instead of formatted output")
	return c
}

// Temperature returns --temperature when it was passed (0 included), else def.
func (c *Common) Temperature(def float64) float64 {
	if c.cmd.Flags().Changed("temperature") {
		return c.temperature
	}
	return def
}
