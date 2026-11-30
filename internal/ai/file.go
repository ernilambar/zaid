package ai

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
)

// fileConfig is the on-disk shape of the zaid config file. Every key is
// optional; unknown keys are rejected so typos surface instead of being
// silently ignored.
type fileConfig struct {
	BaseURL         string `toml:"base_url"`
	APIKey          string `toml:"api_key"`
	Model           string `toml:"model"`
	ReasoningEffort string `toml:"reasoning_effort"`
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
		return filepath.Join(dir, "zaid", "config.toml"), false
	}

	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return "", false
	}

	return filepath.Join(home, ".config", "zaid", "config.toml"), false
}

// ConfigFile reports the config file path and whether a regular file exists
// there. An unset path (no HOME) reports empty and false.
func ConfigFile() (path string, exists bool) {
	path, _ = ConfigPath()
	if path == "" {
		return "", false
	}

	info, err := os.Stat(path)
	return path, err == nil && !info.IsDir()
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
	md, err := toml.Decode(string(data), &cfg)
	if err != nil {
		return fileConfig{}, fmt.Errorf("config file %s: %w", path, err)
	}
	if undecoded := md.Undecoded(); len(undecoded) > 0 {
		return fileConfig{}, fmt.Errorf("config file %s: unknown key %q", path, undecoded[0].String())
	}

	return cfg, nil
}
