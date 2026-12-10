package commands

import (
	"context"
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
	"time"

	"github.com/spf13/cobra"

	"github.com/ernilambar/zaid/internal/ai"
	"github.com/ernilambar/zaid/internal/cli"
)

// statusPayload is the --json shape for every outcome after config resolution.
// Nullable fields are null when their check did not run. Error (not prefixed)
// is present iff the exit code is 1.
type statusPayload struct {
	BaseURL               string     `json:"baseUrl"`
	BaseURLSource         ai.Source  `json:"baseUrlSource"`
	ConfiguredModel       *string    `json:"configuredModel"`
	ConfiguredModelSource *ai.Source `json:"configuredModelSource"`
	APIKey                string     `json:"apiKey"`
	APIKeySource          ai.Source  `json:"apiKeySource"`
	ConfigPath            string     `json:"configPath"`
	ConfigExists          bool       `json:"configExists"`
	Connected             bool       `json:"connected"`
	ModelCount            *int       `json:"modelCount"`
	ModelListed           *bool      `json:"modelListed"`
	GenerationWorks       *bool      `json:"generationWorks"`
	ServerLatency         *float64   `json:"serverLatency"`
	GenerationLatency     *float64   `json:"generationLatency"`
	Error                 string     `json:"error,omitempty"`
}

// elapsedMS returns d in milliseconds, rounded to one decimal.
func elapsedMS(d time.Duration) float64 {
	return math.Round(float64(d)/float64(time.Millisecond)*10) / 10
}

// latencyText renders milliseconds for the text checklist as whole units,
// with no decimal part: milliseconds under a second, seconds otherwise, so
// a slow generation reads as "13s" instead of "12500.0ms".
func latencyText(ms float64) string {
	rounded := math.Round(ms)
	if rounded >= 1000 {
		return strconv.FormatFloat(math.Round(rounded/1000), 'f', 0, 64) + "s"
	}
	return strconv.FormatFloat(rounded, 'f', 0, 64) + "ms"
}

// withLatency appends the measured duration to a checklist detail.
func withLatency(msg string, ms float64) string {
	return msg + " (" + latencyText(ms) + ")"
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
	var jsonOut bool

	cmd := &cobra.Command{
		Use:     "status",
		Short:   "Check that the configured endpoint and model work.",
		Args:    cobra.NoArgs,
		Example: "  zaid status",
	}
	cmd.Flags().BoolVar(&jsonOut, "json", false, "Print a single-line JSON object instead of formatted output")

	cmd.RunE = func(cmd *cobra.Command, _ []string) error {
		cfg, err := ai.RequireBaseURL()
		if err != nil {
			return s.Fail(jsonOut, err.Error())
		}

		model, modelSource := ai.LookupWithSource(ai.SettingModel)
		cfg.Model = model

		_, baseURLSource := ai.LookupWithSource(ai.SettingBaseURL)
		apiKey, apiKeySource := ai.LookupWithSource(ai.SettingAPIKey)
		if apiKey == "" {
			apiKeySource = ai.SourceDefault
		}

		payload := statusPayload{
			BaseURL:       cfg.BaseURL,
			BaseURLSource: baseURLSource,
			APIKey:        "set",
			APIKeySource:  apiKeySource,
		}
		payload.ConfigPath, payload.ConfigExists = ai.ConfigFile()
		if cfg.Model != "" {
			payload.ConfiguredModel = &cfg.Model
			payload.ConfiguredModelSource = &modelSource
		}
		if apiKey == "" {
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
			source := func(source ai.Source) string {
				if source == "" {
					return ""
				}
				return " " + s.Dim("("+string(source)+")")
			}
			s.Println("Base URL: " + cfg.BaseURL + source(baseURLSource))
			model := cfg.Model
			if model == "" {
				model = s.Dim("not set")
			} else {
				model += source(modelSource)
			}
			s.Println("Model:    " + model)
			apiKeyText := "set" + source(apiKeySource)
			if payload.APIKey == "default" {
				apiKeyText = "default (" + ai.DefaultAPIKey + ")"
			}
			s.Println("API key:  " + apiKeyText)
			config := s.Dim("unavailable")
			if payload.ConfigPath != "" {
				state := s.Yellow("not found")
				if payload.ConfigExists {
					state = s.Green("exists")
				}
				config = payload.ConfigPath + " (" + state + ")"
			}
			s.Println("Config:   " + config)
			s.Println("")
		}

		// One client for the whole run: one session id per process.
		client := ai.NewClient(cfg)

		sp := s.StartSpinner("Connecting...", jsonOut)
		modelsCtx, cancelModels := context.WithTimeout(cmd.Context(), modelsTimeout)
		modelStart := time.Now()
		models, err := client.Models(modelsCtx)
		cancelModels()
		serverLatency := elapsedMS(time.Since(modelStart))
		payload.ServerLatency = &serverLatency
		sp.Stop()

		switch {
		case err == nil:
			payload.Connected = true
			count := len(models)
			payload.ModelCount = &count
			check(s.Green, "✓", "Server reachable", latencyText(serverLatency))
			if cfg.Model != "" {
				listed := slices.Contains(models, cfg.Model)
				payload.ModelListed = &listed
				if listed {
					check(s.Green, "✓", "Model listed", "")
				} else {
					check(s.Yellow, "⚠", "Model not listed", cfg.Model+" is not in /models")
				}
			}
		case cfg.Model != "":
			// /models is optional: some providers omit it, protect it with an
			// API key, or return non-JSON. Any failure here is a warning; the
			// generation probe decides whether the endpoint works.
			msg := timeoutMessage(err, modelsTimeout, "")
			check(s.Yellow, "⚠", "Models request failed", withLatency(msg, serverLatency))
		default:
			msg := timeoutMessage(err, modelsTimeout, "")
			label := "Server unreachable"
			var apiErr *ai.APIError
			if errors.As(err, &apiErr) {
				label = "Models request failed"
			}
			check(s.Red, "✗", label, withLatency(msg, serverLatency))
			return finish(msg)
		}

		if cfg.Model != "" {
			sp = s.StartSpinner("Generating...", jsonOut)
			probeCtx, cancelProbe := context.WithTimeout(cmd.Context(), probeTimeout)
			probeStart := time.Now()
			res, err := client.Complete(probeCtx, probeRequest())
			cancelProbe()
			sp.Stop()
			generationLatency := elapsedMS(time.Since(probeStart))
			payload.GenerationLatency = &generationLatency

			works := err == nil && res.Content != ""
			payload.GenerationWorks = &works
			if !works {
				msg := "empty response"
				if err != nil {
					msg = timeoutMessage(err, probeTimeout, "; a local server may still be loading the model")
				}
				check(s.Red, "✗", "Generation failed", withLatency(msg, generationLatency))
				return finish(msg)
			}
			check(s.Green, "✓", "Generation works", latencyText(generationLatency))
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
