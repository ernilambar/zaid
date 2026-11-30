package ai

import (
	"os"
	"testing"
)

// TestMain keeps the suite off the developer's real config file: config lookup
// is redirected to an empty temp dir and ZAID_CONFIG is cleared.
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
