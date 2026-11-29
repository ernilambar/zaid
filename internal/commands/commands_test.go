package commands

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/ernilambar/zaid/internal/cli"
)

func run(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var out, errOut bytes.Buffer
	s := &cli.IO{In: strings.NewReader(""), Out: &out, Err: &errOut}
	code := cli.Execute(context.Background(), s, cli.NewRoot(s, "dev", All(s)...), args)
	return code, out.String(), errOut.String()
}

var names = []string{
	"ask", "shell-cmd", "function-info", "pr-summary", "proofread", "email-writer",
	"regex", "nepali-writer", "summarize", "explain-error", "man", "status",
}

func TestEveryCommandHelpAndJSONFlag(t *testing.T) {
	if got := len(All(&cli.IO{})); got != len(names) {
		t.Fatalf("All() has %d commands, want %d", got, len(names))
	}
	_, rootHelp, _ := run(t, "--help")
	for _, name := range names {
		if !strings.Contains(rootHelp, "  "+name+" ") {
			t.Errorf("root help does not list %q", name)
		}
		code, out, errOut := run(t, name, "--help")
		if code != 0 || errOut != "" || !strings.Contains(out, "Usage:") {
			t.Errorf("%s --help: code=%d stderr=%q", name, code, errOut)
		}
		// --json is a hard contract for every command.
		if !strings.Contains(out, "--json") {
			t.Errorf("%s does not accept --json", name)
		}
	}
}

func TestStatusFlags(t *testing.T) {
	_, out, _ := run(t, "status", "--help")
	if !strings.Contains(out, "--model") {
		t.Error("status does not accept --model")
	}
	if strings.Contains(out, "--temperature") {
		t.Error("status accepts --temperature")
	}
}

func TestInvalidChoices(t *testing.T) {
	cases := [][]string{
		{"shell-cmd", "list files", "--os", "beos"},
		{"proofread", "hello", "--style", "Formal"},
	}
	for _, args := range cases {
		code, out, errOut := run(t, args...)
		if code != 1 || out != "" || !strings.Contains(errOut, "invalid value") {
			t.Errorf("%v: code=%d stdout=%q stderr=%q", args, code, out, errOut)
		}
	}
}

func TestPRSummaryRejectsExtraArgs(t *testing.T) {
	if code, _, errOut := run(t, "pr-summary", "a.diff", "b.diff"); code != 1 || errOut == "" {
		t.Errorf("code=%d stderr=%q", code, errOut)
	}
}

func TestTruncateUTF16(t *testing.T) {
	cases := []struct {
		in   string
		n    int
		want string
	}{
		{"hello", 3, "hel"},
		{"hello", 10, "hello"},
		{"नमस्ते", 2, "नम"}, // BMP runes count as one unit each
		{"a🙏b", 3, "a🙏"},    // astral rune counts as two
		{"a🙏b", 2, "a"},     // a split surrogate pair is dropped whole
		{"", 5, ""},
	}
	for _, tc := range cases {
		if got := truncateUTF16(tc.in, tc.n); got != tc.want {
			t.Errorf("truncateUTF16(%q, %d) = %q, want %q", tc.in, tc.n, got, tc.want)
		}
	}
}

func TestDetectOS(t *testing.T) {
	if got := detectOS(); shellOSLabels[got] == "" {
		t.Errorf("detectOS() = %q, not a known OS", got)
	}
}
