// Command zaid is an AI-powered CLI toolkit.
package main

import (
	"os"

	"github.com/ernilambar/zaid/internal/cli"
)

// version is injected at build time via -ldflags "-X main.version=<version>".
// It replaces src/lib/meta.mjs and easy-replace.json.
var version = "dev"

func main() {
	s := cli.SystemIO()
	os.Exit(cli.Main(s, cli.NewRoot(s, version)))
}
