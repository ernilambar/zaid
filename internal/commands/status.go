package commands

import (
	"context"
	"errors"
	"fmt"
	"os"
	"slices"
	"time"

	"github.com/spf13/cobra"

	"github.com/ernilambar/zaid/internal/ai"
	"github.com/ernilambar/zaid/internal/cli"
)

// statusPayload is the --json shape for every outcome after config resolution.
// Nullable fields are null when their check did not run. Models is only set by
// --models; Error (not prefixed) is present iff the exit code is 1.
type statusPayload struct {
	BaseURL         string    `json:"baseUrl"`
	ConfiguredModel *string   `json:"configuredModel"`
	APIKey          string    `json:"apiKey"`
	Connected       bool      `json:"connected"`
	ModelCount      *int      `json:"modelCount"`
	ModelListed     *bool     `json:"modelListed"`
	GenerationWorks *bool     `json:"generationWorks"`
	Models          *[]string `json:"models,omitempty"`
	Error           string    `json:"error,omitempty"`
}

// modelsTimeout bounds GET /models, retries included.
const modelsTimeout = 5 * time.Second

// probeTimeout bounds the generation probe, retries included.
const probeTimeout = 60 * time.Second

// probePrompt is the generation probe; part of the request contract.
const probePrompt = "Reply with OK"

// probeRequest is the generation probe at temperature 0, or with
// ZAID_REASONING_EFFORT and no temperature when that is set.
func probeRequest() ai.Request {
	if effort := ai.ReasoningEffort(""); effort != "" {
		return ai.Request{Prompt: probePrompt, ReasoningEffort: effort}
	}
	zero := 0.0
	return ai.Request{Prompt: probePrompt, Temperature: &zero}
}

// Status builds "zaid status".
func Status(s *cli.IO) *cobra.Command {
	var jsonOut, showModels bool
	var modelFlag string

	cmd := &cobra.Command{
		Use:     "status",
		Short:   "Check that the configured endpoint and model work.",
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

		payload := statusPayload{BaseURL: cfg.BaseURL, APIKey: "set"}
		if cfg.Model != "" {
			payload.ConfiguredModel = &cfg.Model
		}
		if os.Getenv("ZAID_API_KEY") == "" {
			payload.APIKey = "default"
		}

		// check prints one checklist line in text mode.
		check := func(paint func(string) string, mark, label, detail string) {
			if jsonOut {
				return
			}
			line := mark + " " + label
			if detail != "" {
				line = fmt.Sprintf("%s %-22s %s", mark, label, detail)
			}
			s.Println(paint(line))
		}
		finish := func(msg string) error {
			if jsonOut {
				payload.Error = msg
				s.PrintJSON(payload)
			}
			return &cli.ExitError{Code: 1}
		}

		if !jsonOut {
			s.Println("Base URL: " + cfg.BaseURL)
			model := cfg.Model
			if model == "" {
				model = s.Dim("not set")
			}
			s.Println("Model:    " + model)
			apiKey := "set"
			if payload.APIKey == "default" {
				apiKey = "default (" + ai.DefaultAPIKey + ")"
			}
			s.Println("API key:  " + apiKey)
			s.Println("")
		}

		// One client for the whole run: one session id per process.
		client := ai.NewClient(cfg)

		sp := s.StartSpinner("Connecting...", jsonOut)
		modelsCtx, cancelModels := context.WithTimeout(cmd.Context(), modelsTimeout)
		models, err := client.Models(modelsCtx)
		cancelModels()
		sp.Stop()

		var apiErr *ai.APIError
		switch {
		case err == nil:
			payload.Connected = true
			count := len(models)
			payload.ModelCount = &count
			check(s.Green, "✓", "Server reachable", "")
			if cfg.Model != "" {
				listed := slices.Contains(models, cfg.Model)
				payload.ModelListed = &listed
				if listed {
					check(s.Green, "✓", "Model listed", "")
				} else {
					check(s.Yellow, "⚠", "Model not listed", cfg.Model+" is not in /models")
				}
			}
		case errors.As(err, &apiErr) && cfg.Model != "":
			// /models is optional for many providers; the probe decides.
			check(s.Yellow, "⚠", "Models request failed", ai.Message(err))
		case errors.As(err, &apiErr):
			msg := ai.Message(err)
			check(s.Red, "✗", "Models request failed", msg)
			return finish(msg)
		default:
			msg := timeoutMessage(err, modelsTimeout, "")
			check(s.Red, "✗", "Server unreachable", msg)
			return finish(msg)
		}

		if cfg.Model != "" {
			sp = s.StartSpinner("Generating...", jsonOut)
			probeCtx, cancelProbe := context.WithTimeout(cmd.Context(), probeTimeout)
			res, err := client.Complete(probeCtx, probeRequest())
			cancelProbe()
			sp.Stop()

			works := err == nil && res.Content != ""
			payload.GenerationWorks = &works
			if !works {
				msg := "empty response"
				if err != nil {
					msg = timeoutMessage(err, probeTimeout, "; a local server may still be loading the model")
				}
				check(s.Red, "✗", "Generation failed", msg)
				return finish(msg)
			}
			check(s.Green, "✓", "Generation works", "")
		}

		if showModels && payload.Connected {
			payload.Models = &models
			if !jsonOut {
				for _, id := range models {
					s.Println(id)
				}
			}
		}
		if jsonOut {
			s.PrintJSON(payload)
		}
		return nil
	}
	return cmd
}

// timeoutMessage replaces a context deadline error with a readable message.
func timeoutMessage(err error, limit time.Duration, hint string) string {
	if errors.Is(err, context.DeadlineExceeded) {
		return "timed out after " + limit.String() + hint
	}
	return ai.Message(err)
}
