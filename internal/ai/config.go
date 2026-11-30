// Package ai is the OpenAI-compatible endpoint client shared by every zaid
// command: URL join, headers, retries, SSE parsing and error messages.
package ai

import (
	"errors"
)

// DefaultAPIKey is sent when ZAID_API_KEY is unset.
const DefaultAPIKey = "local"

var (
	// ErrBaseURLNotSet is returned when neither ZAID_BASE_URL nor base_url set a
	// base URL.
	ErrBaseURLNotSet = errors.New("ZAID_BASE_URL is not set. Set it or add base_url to the config file.") //nolint:staticcheck // contract message
	// ErrModelNotSet is returned when neither --model, ZAID_MODEL nor model set a
	// model.
	ErrModelNotSet = errors.New("Model is not set. Pass --model, set ZAID_MODEL, or add model to the config file.") //nolint:staticcheck // contract message
)

// Config is the resolved endpoint configuration.
type Config struct {
	BaseURL string
	APIKey  string
	Model   string
}

// RequireBaseURL resolves ZAID_BASE_URL and the API key. Model is left empty:
// commands such as status do not need one. The config file is always loaded
// first so a broken file is never silently ignored, even when env vars supply
// every value.
func RequireBaseURL() (Config, error) {
	if _, err := loadFile(); err != nil {
		return Config{}, err
	}

	baseURL := Lookup(SettingBaseURL)
	if baseURL == "" {
		return Config{}, ErrBaseURLNotSet
	}

	apiKey := Lookup(SettingAPIKey)
	if apiKey == "" {
		apiKey = DefaultAPIKey
	}

	return Config{BaseURL: baseURL, APIKey: apiKey}, nil
}

// RequireAIConfig resolves the base URL and the effective model. The flag wins
// over ZAID_MODEL; an empty flag value counts as unset.
func RequireAIConfig(modelOverride string) (Config, error) {
	cfg, err := RequireBaseURL()
	if err != nil {
		return Config{}, err
	}

	model := modelOverride
	if model == "" {
		model = Lookup(SettingModel)
	}
	if model == "" {
		return Config{}, ErrModelNotSet
	}

	cfg.Model = model
	return cfg, nil
}

// ReasoningEffort returns flag when non-empty, else ZAID_REASONING_EFFORT
// (env, then config file). The value is passed through unchecked; empty means
// unset.
func ReasoningEffort(flag string) string {
	if flag != "" {
		return flag
	}
	return Lookup(SettingReasoningEffort)
}
