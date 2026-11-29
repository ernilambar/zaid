package commands

import (
	"context"
	"os"
	"strconv"
	"time"

	"github.com/spf13/cobra"

	"github.com/ernilambar/zaid/internal/ai"
	"github.com/ernilambar/zaid/internal/cli"
)

// statusPayload is the --json success shape. Models is only set by --models.
type statusPayload struct {
	BaseURL         string    `json:"baseUrl"`
	ConfiguredModel *string   `json:"configuredModel"`
	Connected       bool      `json:"connected"`
	ModelCount      int       `json:"modelCount"`
	Models          *[]string `json:"models,omitempty"`
}

// statusErrorPayload is the --json failure shape; error is not prefixed.
type statusErrorPayload struct {
	BaseURL         string  `json:"baseUrl"`
	ConfiguredModel *string `json:"configuredModel"`
	Connected       bool    `json:"connected"`
	Error           string  `json:"error"`
}

// modelsTimeout bounds GET /models, retries included.
const modelsTimeout = 5 * time.Second

// Status builds "zaid status".
func Status(s *cli.IO) *cobra.Command {
	var jsonOut, showModels bool
	var modelFlag string

	cmd := &cobra.Command{
		Use:     "status",
		Short:   "Check that the configured endpoint is reachable.",
		Args:    cobra.NoArgs,
		Example: "  zaid status\n  zaid status --models\n  zaid status --model gpt-4o-mini",
	}
	cmd.Flags().BoolVar(&jsonOut, "json", false, "Print a single-line JSON object instead of formatted output")
	cmd.Flags().BoolVar(&showModels, "models", false, "Also list available model IDs")
	cmd.Flags().StringVar(&modelFlag, "model", "", "Model name to check instead of ZAID_MODEL")

	cmd.RunE = func(cmd *cobra.Command, _ []string) error {
		cfg, err := ai.RequireBaseURL()
		if err != nil {
			return s.Fail(jsonOut, err.Error())
		}

		cfg.Model = modelFlag
		if cfg.Model == "" {
			cfg.Model = os.Getenv("ZAID_MODEL")
		}
		var configured *string
		if cfg.Model != "" {
			configured = &cfg.Model
		}

		if !jsonOut {
			s.Println("Base URL: " + cfg.BaseURL)
			model := cfg.Model
			if model == "" {
				model = s.Dim("not set")
			}
			s.Println("Model:    " + model)
			apiKey := "set"
			if os.Getenv("ZAID_API_KEY") == "" {
				apiKey = "default (" + ai.DefaultAPIKey + ")"
			}
			s.Println("API key:  " + apiKey)
		}

		// One client for the whole run: one session id per process.
		client := ai.NewClient(cfg)

		sp := s.StartSpinner("Connecting...", jsonOut)
		modelsCtx, cancelModels := context.WithTimeout(cmd.Context(), modelsTimeout)
		models, err := client.Models(modelsCtx)
		cancelModels()
		sp.Stop()

		if err != nil {
			if jsonOut {
				s.PrintJSON(statusErrorPayload{cfg.BaseURL, configured, false, ai.Message(err)})
			} else {
				s.Println(s.Red("zaid status: failed to reach " + cfg.BaseURL + ": " + ai.Message(err)))
			}
			return &cli.ExitError{Code: 1}
		}

		if jsonOut {
			payload := statusPayload{BaseURL: cfg.BaseURL, ConfiguredModel: configured, Connected: true, ModelCount: len(models)}
			if showModels {
				payload.Models = &models
			}
			s.PrintJSON(payload)
			return nil
		}

		s.Println(s.Green("Connected. " + strconv.Itoa(len(models)) + " model(s) available."))
		if showModels {
			for _, id := range models {
				s.Println(id)
			}
		}
		return nil
	}
	return cmd
}
