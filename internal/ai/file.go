package ai

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// fileConfig is the on-disk shape of the zaid config file. Every key is
// optional; unknown keys are rejected so typos surface instead of being
// silently ignored.
type fileConfig struct {
	BaseURL         string `json:"base_url"`
	APIKey          string `json:"api_key"`
	Model           string `json:"model"`
	ReasoningEffort string `json:"reasoning_effort"`
}

// ConfigPath returns the config file path and whether it came from ZAID_CONFIG.
// An explicit path that is missing is an error; the default path is optional.
// A relative XDG_CONFIG_HOME is ignored per the XDG spec. The config lives in
// ~/.config on macOS too, unlike os.UserConfigDir.
func ConfigPath() (path string, explicit bool) {
	if p := os.Getenv("ZAID_CONFIG"); p != "" {
		return p, true
	}

	if dir := os.Getenv("XDG_CONFIG_HOME"); filepath.IsAbs(dir) {
		return filepath.Join(dir, "zaid", "config.json"), false
	}

	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return "", false
	}

	return filepath.Join(home, ".config", "zaid", "config.json"), false
}

// Getenv returns the environment value for name when non-empty, else the
// config file value for the same setting. File errors are ignored here: every
// command calls RequireBaseURL before any value is used, and that reports them.
func Getenv(name string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}

	cfg, err := loadFile()
	if err != nil {
		return ""
	}

	switch name {
	case "ZAID_BASE_URL":
		return cfg.BaseURL
	case "ZAID_API_KEY":
		return cfg.APIKey
	case "ZAID_MODEL":
		return cfg.Model
	case "ZAID_REASONING_EFFORT":
		return cfg.ReasoningEffort
	}

	return ""
}

// loadFile reads and strictly decodes the config file. A missing file at the
// default path yields an empty config; a missing ZAID_CONFIG file is an error,
// as is unreadable or invalid content. The file is not cached, so an edit takes
// effect on the next run.
func loadFile() (fileConfig, error) {
	path, explicit := ConfigPath()
	if path == "" {
		return fileConfig{}, nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if !explicit && errors.Is(err, fs.ErrNotExist) {
			return fileConfig{}, nil
		}
		return fileConfig{}, fmt.Errorf("config file: %w", err)
	}

	if len(bytes.TrimSpace(data)) == 0 {
		return fileConfig{}, nil
	}

	var cfg fileConfig
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&cfg); err != nil {
		return fileConfig{}, fmt.Errorf("config file %s: %w", path, err)
	}
	if dec.More() {
		return fileConfig{}, fmt.Errorf("config file %s: unexpected data after JSON object", path)
	}

	return cfg, nil
}
