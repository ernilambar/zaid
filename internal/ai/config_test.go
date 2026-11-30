package ai

import (
	"errors"
	"testing"
)

func TestRequireBaseURL(t *testing.T) {
	tests := []struct {
		name    string
		baseURL string
		apiKey  string
		want    Config
		wantErr error
	}{
		{
			name:    "missing base url",
			wantErr: ErrBaseURLNotSet,
		},
		{
			name:    "default api key",
			baseURL: "http://127.0.0.1:1",
			want:    Config{BaseURL: "http://127.0.0.1:1", APIKey: DefaultAPIKey},
		},
		{
			name:    "explicit api key",
			baseURL: "http://127.0.0.1:1/v1",
			apiKey:  "sk-test",
			want:    Config{BaseURL: "http://127.0.0.1:1/v1", APIKey: "sk-test"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("ZAID_BASE_URL", tt.baseURL)
			t.Setenv("ZAID_API_KEY", tt.apiKey)

			got, err := RequireBaseURL()

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("RequireBaseURL() error = %v, want %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("RequireBaseURL() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestRequireAIConfig(t *testing.T) {
	tests := []struct {
		name       string
		baseURL    string
		envModel   string
		override   string
		wantModel  string
		wantErr    error
		wantAPIKey string
	}{
		{
			name:    "base url checked first",
			wantErr: ErrBaseURLNotSet,
		},
		{
			name:    "model missing",
			baseURL: "http://127.0.0.1:1",
			wantErr: ErrModelNotSet,
		},
		{
			name:      "env model",
			baseURL:   "http://127.0.0.1:1",
			envModel:  "env-model",
			wantModel: "env-model",
		},
		{
			name:      "flag overrides env",
			baseURL:   "http://127.0.0.1:1",
			envModel:  "env-model",
			override:  "flag-model",
			wantModel: "flag-model",
		},
		{
			name:      "empty flag falls back to env",
			baseURL:   "http://127.0.0.1:1",
			envModel:  "env-model",
			wantModel: "env-model",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("ZAID_BASE_URL", tt.baseURL)
			t.Setenv("ZAID_MODEL", tt.envModel)
			t.Setenv("ZAID_API_KEY", "")

			got, err := RequireAIConfig(tt.override)

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("RequireAIConfig() error = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr != nil {
				return
			}
			if got.Model != tt.wantModel {
				t.Errorf("RequireAIConfig() model = %q, want %q", got.Model, tt.wantModel)
			}
			if got.APIKey != DefaultAPIKey {
				t.Errorf("RequireAIConfig() api key = %q, want %q", got.APIKey, DefaultAPIKey)
			}
		})
	}
}

func TestConfigErrorMessages(t *testing.T) {
	if got, want := ErrBaseURLNotSet.Error(), "ZAID_BASE_URL is not set. Set it or add base_url to the config file."; got != want {
		t.Errorf("ErrBaseURLNotSet = %q, want %q", got, want)
	}
	if got, want := ErrModelNotSet.Error(), "Model is not set. Pass --model, set ZAID_MODEL, or add model to the config file."; got != want {
		t.Errorf("ErrModelNotSet = %q, want %q", got, want)
	}
}

func TestReasoningEffort(t *testing.T) {
	t.Setenv("ZAID_REASONING_EFFORT", "")
	if got := ReasoningEffort(""); got != "" {
		t.Errorf("unset = %q, want empty", got)
	}
	t.Setenv("ZAID_REASONING_EFFORT", "medium")
	if got := ReasoningEffort(""); got != "medium" {
		t.Errorf("env = %q, want medium", got)
	}
	if got := ReasoningEffort("high"); got != "high" {
		t.Errorf("flag = %q, want high", got)
	}
}
