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

// Setting names one endpoint setting by its environment variable.
type Setting string

// Source reports which layer supplied an endpoint setting.
type Source string

// Setting sources. The zero value means the setting was not set; API key
// callers use SourceDefault for the built-in fallback.
const (
	SourceEnv     Source = "env"
	SourceFile    Source = "file"
	SourceDefault Source = "default"
)

// Endpoint settings that Lookup resolves, env first, then the config file.
const (
	SettingBaseURL         Setting = "ZAID_BASE_URL"
	SettingAPIKey          Setting = "ZAID_API_KEY"
	SettingModel           Setting = "ZAID_MODEL"
	SettingReasoningEffort Setting = "ZAID_REASONING_EFFORT"
)

// Lookup returns the environment value for s when non-empty, else the config
// file value for the same setting. File errors are ignored here: every command
// calls RequireBaseURL before any value is used, and that reports them.
func Lookup(s Setting) string {
	value, _ := LookupWithSource(s)
	return value
}

// LookupWithSource is Lookup plus the layer that supplied the value. An unset
// setting returns an empty value and an empty source.
func LookupWithSource(s Setting) (string, Source) {
	if v := os.Getenv(string(s)); v != "" {
		return v, SourceEnv
	}

	cfg, err := loadFile()
	if err != nil {
		return "", ""
	}

	var value string
	switch s {
	case SettingBaseURL:
		value = cfg.BaseURL
	case SettingAPIKey:
		value = cfg.APIKey
	case SettingModel:
		value = cfg.Model
	case SettingReasoningEffort:
		value = cfg.ReasoningEffort
	}
	if value == "" {
		return "", ""
	}
	return value, SourceFile
}

// fileCache holds the last loadFile result, keyed by path, so one run reads and
// decodes the file once however many settings it resolves. A different path
// (ZAID_CONFIG, XDG_CONFIG_HOME or HOME changed) reloads.
var fileCache struct {
	path string
	cfg  fileConfig
	err  error
}

// loadFile returns the decoded config file, read at most once per path.
func loadFile() (fileConfig, error) {
	path, explicit := ConfigPath()
	if path == "" {
		return fileConfig{}, nil
	}
	if fileCache.path != path {
		fileCache.cfg, fileCache.err = readFile(path, explicit)
		fileCache.path = path
	}
	return fileCache.cfg, fileCache.err
}

// readFile reads and strictly decodes the config file. A missing file at the
// default path yields an empty config; a missing ZAID_CONFIG file is an error,
// as is unreadable or invalid content. The cache lives only for one process, so
// an edit takes effect on the next run.
func readFile(path string, explicit bool) (fileConfig, error) {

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
