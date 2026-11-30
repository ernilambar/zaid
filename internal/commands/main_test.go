package commands

import (
	"os"
	"testing"
)

// TestMain keeps the suite off the developer's real config file: commands
// resolve endpoint settings through the ai config lookup.
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "zaid-config-")
	if err != nil {
		panic(err)
	}
	_ = os.Setenv("XDG_CONFIG_HOME", dir)
	_ = os.Unsetenv("ZAID_CONFIG")

	code := m.Run()

	_ = os.RemoveAll(dir)
	os.Exit(code)
}
