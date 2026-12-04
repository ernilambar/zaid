package ai

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// isolate clears every config source: ZAID_CONFIG is unset, XDG_CONFIG_HOME and
// HOME point at empty temp dirs, and the ZAID_* settings are empty.
func isolate(t *testing.T) {
	t.Helper()

	t.Setenv("ZAID_CONFIG", "")
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	for _, name := range []string{"ZAID_BASE_URL", "ZAID_API_KEY", "ZAID_MODEL", "ZAID_REASONING_EFFORT"} {
		t.Setenv(name, "")
	}
}

// writeConfig writes body to a temp config file and returns its path.
func writeConfig(t *testing.T, body string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "config.toml")
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestConfigPath(t *testing.T) {
	t.Run("ZAID_CONFIG wins", func(t *testing.T) {
		isolate(t)
		t.Setenv("ZAID_CONFIG", "/tmp/explicit.toml")

		path, explicit := ConfigPath()
		if path != "/tmp/explicit.toml" || !explicit {
			t.Errorf("ConfigPath() = %q, %v, want /tmp/explicit.toml, true", path, explicit)
		}
	})

	t.Run("XDG_CONFIG_HOME", func(t *testing.T) {
		isolate(t)

		path, explicit := ConfigPath()
		want := filepath.Join(os.Getenv("XDG_CONFIG_HOME"), "zaid", "config.toml")
		if path != want || explicit {
			t.Errorf("ConfigPath() = %q, %v, want %q, false", path, explicit, want)
		}
	})

	t.Run("relative XDG falls back to home", func(t *testing.T) {
		isolate(t)
		t.Setenv("XDG_CONFIG_HOME", "relative/dir")

		path, explicit := ConfigPath()
		want := filepath.Join(os.Getenv("HOME"), ".config", "zaid", "config.toml")
		if path != want || explicit {
			t.Errorf("ConfigPath() = %q, %v, want %q, false", path, explicit, want)
		}
	})

	t.Run("no home", func(t *testing.T) {
		isolate(t)
		t.Setenv("XDG_CONFIG_HOME", "")
		t.Setenv("HOME", "")

		path, explicit := ConfigPath()
		if path != "" || explicit {
			t.Errorf("ConfigPath() = %q, %v, want empty, false", path, explicit)
		}
	})
}

func TestConfigFile(t *testing.T) {
	t.Run("missing default file", func(t *testing.T) {
		isolate(t)

		path, exists := ConfigFile()
		want := filepath.Join(os.Getenv("XDG_CONFIG_HOME"), "zaid", "config.toml")
		if path != want || exists {
			t.Errorf("ConfigFile() = %q, %v, want %q, false", path, exists, want)
		}
	})

	t.Run("existing file", func(t *testing.T) {
		isolate(t)
		path := writeConfig(t, validBody)
		t.Setenv("ZAID_CONFIG", path)

		got, exists := ConfigFile()
		if got != path || !exists {
			t.Errorf("ConfigFile() = %q, %v, want %q, true", got, exists, path)
		}
	})

	t.Run("directory is not a file", func(t *testing.T) {
		isolate(t)
		dir := t.TempDir()
		t.Setenv("ZAID_CONFIG", dir)

		if _, exists := ConfigFile(); exists {
			t.Errorf("ConfigFile() exists = true, want false for a directory")
		}
	})

	t.Run("no home", func(t *testing.T) {
		isolate(t)
		t.Setenv("XDG_CONFIG_HOME", "")
		t.Setenv("HOME", "")

		path, exists := ConfigFile()
		if path != "" || exists {
			t.Errorf("ConfigFile() = %q, %v, want empty, false", path, exists)
		}
	})
}

// validBody is the TOML config used by the tests that expect the file to load.
const validBody = `
base_url = "http://file:1/v1"
api_key = "sk-file"
model = "file-model"
reasoning_effort = "low"
`

func TestLookup(t *testing.T) {
	body := validBody

	t.Run("file supplies every key", func(t *testing.T) {
		isolate(t)
		t.Setenv("ZAID_CONFIG", writeConfig(t, body))

		want := map[Setting]string{
			SettingBaseURL:         "http://file:1/v1",
			SettingAPIKey:          "sk-file",
			SettingModel:           "file-model",
			SettingReasoningEffort: "low",
		}
		for name, wantValue := range want {
			if got := Lookup(name); got != wantValue {
				t.Errorf("Lookup(%q) = %q, want %q", name, got, wantValue)
			}
		}
	})

	t.Run("env beats file", func(t *testing.T) {
		isolate(t)
		t.Setenv("ZAID_CONFIG", writeConfig(t, body))
		t.Setenv("ZAID_MODEL", "env-model")

		if got := Lookup(SettingModel); got != "env-model" {
			t.Errorf("Lookup(SettingModel) = %q, want env-model", got)
		}
	})

	t.Run("empty env falls through to file", func(t *testing.T) {
		isolate(t)
		t.Setenv("ZAID_CONFIG", writeConfig(t, body))
		t.Setenv("ZAID_MODEL", "")

		if got := Lookup(SettingModel); got != "file-model" {
			t.Errorf("Lookup(SettingModel) = %q, want file-model", got)
		}
	})

	t.Run("unknown name", func(t *testing.T) {
		isolate(t)
		t.Setenv("ZAID_CONFIG", writeConfig(t, body))

		if got := Lookup(Setting("ZAID_OTHER")); got != "" {
			t.Errorf("Lookup(ZAID_OTHER) = %q, want empty", got)
		}
	})
}

func TestLookupWithSource(t *testing.T) {
	body := validBody

	tests := []struct {
		name       string
		setup      func(t *testing.T)
		setting    Setting
		wantValue  string
		wantSource Source
	}{
		{
			name:    "unset",
			setup:   func(t *testing.T) { t.Helper(); isolate(t) },
			setting: SettingModel,
		},
		{
			name: "env",
			setup: func(t *testing.T) {
				t.Helper()
				isolate(t)
				t.Setenv("ZAID_MODEL", "env-model")
			},
			setting:    SettingModel,
			wantValue:  "env-model",
			wantSource: SourceEnv,
		},
		{
			name: "file",
			setup: func(t *testing.T) {
				t.Helper()
				isolate(t)
				t.Setenv("ZAID_CONFIG", writeConfig(t, body))
			},
			setting:    SettingModel,
			wantValue:  "file-model",
			wantSource: SourceFile,
		},
		{
			name: "env beats file",
			setup: func(t *testing.T) {
				t.Helper()
				isolate(t)
				t.Setenv("ZAID_CONFIG", writeConfig(t, body))
				t.Setenv("ZAID_MODEL", "env-model")
			},
			setting:    SettingModel,
			wantValue:  "env-model",
			wantSource: SourceEnv,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.setup(t)

			gotValue, gotSource := LookupWithSource(tt.setting)
			if gotValue != tt.wantValue || gotSource != tt.wantSource {
				t.Errorf("LookupWithSource(%q) = %q, %q, want %q, %q", tt.setting, gotValue, gotSource, tt.wantValue, tt.wantSource)
			}
		})
	}
}

func TestLoadFile(t *testing.T) {
	found := fileConfig{BaseURL: "http://file:1/v1", APIKey: "sk-file", Model: "file-model", ReasoningEffort: "low"}

	tests := []struct {
		name    string
		setup   func(t *testing.T)
		want    fileConfig
		wantErr string
	}{
		{
			name:  "missing default file",
			setup: func(t *testing.T) { t.Helper(); isolate(t) },
		},
		{
			name: "default file under XDG",
			setup: func(t *testing.T) {
				t.Helper()
				isolate(t)
				dir := filepath.Join(os.Getenv("XDG_CONFIG_HOME"), "zaid")
				if err := os.MkdirAll(dir, 0o700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(dir, "config.toml"), []byte(validBody), 0o600); err != nil {
					t.Fatal(err)
				}
			},
			want: found,
		},
		{
			name:  "empty file",
			setup: func(t *testing.T) { t.Helper(); isolate(t); t.Setenv("ZAID_CONFIG", writeConfig(t, "")) },
		},
		{
			name:  "whitespace only file",
			setup: func(t *testing.T) { t.Helper(); isolate(t); t.Setenv("ZAID_CONFIG", writeConfig(t, "\n")) },
		},
		{
			name:  "explicit file",
			setup: func(t *testing.T) { t.Helper(); isolate(t); t.Setenv("ZAID_CONFIG", writeConfig(t, validBody)) },
			want:  found,
		},
		{
			name: "missing ZAID_CONFIG file",
			setup: func(t *testing.T) {
				t.Helper()
				isolate(t)
				t.Setenv("ZAID_CONFIG", filepath.Join(t.TempDir(), "absent.toml"))
			},
			wantErr: "config file:",
		},
		{
			name: "malformed toml",
			setup: func(t *testing.T) {
				t.Helper()
				isolate(t)
				t.Setenv("ZAID_CONFIG", writeConfig(t, "base_url = \"x\"\n["))
			},
			wantErr: "config file ",
		},
		{
			name:    "unknown key",
			setup:   func(t *testing.T) { t.Helper(); isolate(t); t.Setenv("ZAID_CONFIG", writeConfig(t, `baseUrl = "x"`)) },
			wantErr: `unknown key "baseUrl"`,
		},
		{
			name: "unknown table",
			setup: func(t *testing.T) {
				t.Helper()
				isolate(t)
				t.Setenv("ZAID_CONFIG", writeConfig(t, "[server]\nbase_url = \"x\"\n"))
			},
			wantErr: `unknown key "server"`,
		},
		{
			name: "duplicate key",
			setup: func(t *testing.T) {
				t.Helper()
				isolate(t)
				t.Setenv("ZAID_CONFIG", writeConfig(t, "base_url = \"x\"\nbase_url = \"y\"\n"))
			},
			wantErr: "config file ",
		},
		{
			name: "wrong value type",
			setup: func(t *testing.T) {
				t.Helper()
				isolate(t)
				t.Setenv("ZAID_CONFIG", writeConfig(t, "model = 1\n"))
			},
			wantErr: "config file ",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.setup(t)

			got, err := loadFile()

			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("loadFile() error = %v", err)
				}
				if got != tt.want {
					t.Errorf("loadFile() = %+v, want %+v", got, tt.want)
				}
				return
			}
			if err == nil {
				t.Fatalf("loadFile() error = nil, want %q", tt.wantErr)
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("loadFile() error = %q, want it to contain %q", err, tt.wantErr)
			}
		})
	}
}

func TestRequireBaseURLFileError(t *testing.T) {
	tests := []struct {
		name  string
		setup func(t *testing.T)
	}{
		{
			name:  "malformed file",
			setup: func(t *testing.T) { t.Helper(); t.Setenv("ZAID_CONFIG", writeConfig(t, "{")) },
		},
		{
			name: "missing ZAID_CONFIG file",
			setup: func(t *testing.T) {
				t.Helper()
				t.Setenv("ZAID_CONFIG", filepath.Join(t.TempDir(), "absent.toml"))
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isolate(t)
			t.Setenv("ZAID_BASE_URL", "http://127.0.0.1:1")
			tt.setup(t)

			_, err := RequireBaseURL()
			if err == nil {
				t.Fatal("RequireBaseURL() error = nil, want a config file error")
			}
			if errors.Is(err, ErrBaseURLNotSet) {
				t.Fatalf("RequireBaseURL() error = %v, want a config file error", err)
			}
			if !strings.HasPrefix(err.Error(), "config file") {
				t.Errorf("RequireBaseURL() error = %q, want a config file error", err)
			}
		})
	}
}

func TestConfigFileValues(t *testing.T) {
	isolate(t)
	t.Setenv("ZAID_CONFIG", writeConfig(t, validBody))

	cfg, err := RequireAIConfig("")
	if err != nil {
		t.Fatalf("RequireAIConfig() error = %v", err)
	}
	if cfg.BaseURL != "http://file:1/v1" || cfg.APIKey != "sk-file" || cfg.Model != "file-model" {
		t.Errorf("RequireAIConfig() = %+v, want values from the file", cfg)
	}
	if got := ReasoningEffort(""); got != "low" {
		t.Errorf("ReasoningEffort() = %q, want low", got)
	}
	if got := ReasoningEffort("high"); got != "high" {
		t.Errorf("ReasoningEffort(high) = %q, want high", got)
	}

	flagged, err := RequireAIConfig("flag-model")
	if err != nil {
		t.Fatalf("RequireAIConfig() error = %v", err)
	}
	if flagged.Model != "flag-model" {
		t.Errorf("RequireAIConfig(flag) model = %q, want flag-model", flagged.Model)
	}
}

func TestLoadFileReadsOncePerPath(t *testing.T) {
	isolate(t)
	path := writeConfig(t, `model = "first"`)
	t.Setenv("ZAID_CONFIG", path)

	if got := Lookup(SettingModel); got != "first" {
		t.Fatalf("Lookup(SettingModel) = %q, want first", got)
	}
	if err := os.WriteFile(path, []byte(`model = "second"`), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := Lookup(SettingModel); got != "first" {
		t.Errorf("Lookup(SettingModel) after rewrite = %q, want cached first", got)
	}

	t.Setenv("ZAID_CONFIG", writeConfig(t, `model = "other"`))
	if got := Lookup(SettingModel); got != "other" {
		t.Errorf("Lookup(SettingModel) for a new path = %q, want other", got)
	}
}
