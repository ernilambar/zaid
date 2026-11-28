package cli

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestPrintJSON(t *testing.T) {
	s, out, _ := testIO("")
	s.PrintJSON(struct {
		Input  string          `json:"input"`
		Output string          `json:"output"`
		Usage  json.RawMessage `json:"usage"`
	}{"<b>", `a & "b" — नमस्ते`, json.RawMessage(`{ "total_tokens": 3 }`)})

	want := `{"input":"<b>","output":"a & \"b\" — नमस्ते","usage":{"total_tokens":3}}` + "\n"
	if out.String() != want {
		t.Errorf("got  %q\nwant %q", out.String(), want)
	}
}

func TestFail(t *testing.T) {
	s, out, errOut := testIO("")
	err := s.Fail(false, "ZAID_BASE_URL is not set.")
	assertExit(t, err, 1)
	if out.String() != "ZAID_BASE_URL is not set.\n" || errOut.String() != "" {
		t.Errorf("text: stdout=%q stderr=%q", out.String(), errOut.String())
	}

	s, out, _ = testIO("")
	assertExit(t, s.Fail(true, "a <b>"), 1)
	if out.String() != `{"error":"a <b>"}`+"\n" {
		t.Errorf("json: stdout=%q", out.String())
	}

	s, out, _ = testIO("")
	s.Color = true
	_ = s.Fail(false, "warn")
	if out.String() != "\x1b[33mwarn\x1b[39m\n" {
		t.Errorf("color: stdout=%q", out.String())
	}
}

func TestEchoInput(t *testing.T) {
	s, out, _ := testIO("")
	s.EchoInput("hi")
	if out.String() != "" {
		t.Errorf("non-TTY echo = %q, want none", out.String())
	}

	s.OutTTY, s.Color = true, true
	s.EchoInput("hi")
	// chalk closes and reopens styles around every line break.
	want := "\x1b[1m\x1b[36m\x1b[39m\x1b[22m\n\x1b[1m\x1b[36mhi\x1b[39m\x1b[22m\n\x1b[1m\x1b[36m\x1b[39m\x1b[22m\n"
	if out.String() != want {
		t.Errorf("got  %q\nwant %q", out.String(), want)
	}
}

func TestPaintCRLFAndNoColor(t *testing.T) {
	s, _, _ := testIO("")
	if got := s.Dim("a\r\nb"); got != "a\r\nb" {
		t.Errorf("no color: %q", got)
	}
	s.Color = true
	if got, want := s.Dim("a\r\nb"), "\x1b[2ma\x1b[22m\r\n\x1b[2mb\x1b[22m"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	if got := s.Cyan(""); got != "" {
		t.Errorf("empty: %q", got)
	}
	for name, got := range map[string]string{"green": s.Green("x"), "red": s.Red("x"), "cyan": s.Cyan("x")} {
		if !strings.HasPrefix(got, "\x1b[3") || !strings.HasSuffix(got, "x\x1b[39m") {
			t.Errorf("%s: %q", name, got)
		}
	}
}

func TestSupportsColor(t *testing.T) {
	cases := []struct {
		tty  bool
		env  map[string]string
		want bool
	}{
		{false, map[string]string{"TERM": "xterm-256color"}, false},
		{true, map[string]string{"TERM": "xterm-256color"}, true},
		{true, map[string]string{"TERM": "dumb", "COLORTERM": "1"}, false},
		{true, map[string]string{"TERM": "unknown"}, false},
		{true, map[string]string{"TERM": "unknown", "COLORTERM": "truecolor"}, true},
		{true, map[string]string{"TERM": "xterm", "CI": "1"}, false},
		{true, map[string]string{"TERM": "xterm", "CI": "1", "GITHUB_ACTIONS": "true"}, true},
		{true, map[string]string{"CI": "1", "CI_NAME": "codeship"}, true},
	}
	for _, tc := range cases {
		lookup := func(k string) (string, bool) { v, ok := tc.env[k]; return v, ok }
		if got := supportsColor(tc.tty, lookup); got != tc.want {
			t.Errorf("tty=%v env=%v: got %v, want %v", tc.tty, tc.env, got, tc.want)
		}
	}
}

func TestSpinnerDisabled(t *testing.T) {
	s, _, errOut := testIO("")
	s.StartSpinner("Thinking...", false).Stop() // Spin=false, i.e. CI set

	s.Spin = true
	sp := s.StartSpinner("Thinking...", true) // --json
	time.Sleep(3 * spinnerInterval)
	sp.Stop()

	if errOut.String() != "" {
		t.Errorf("stderr = %q, want empty", errOut.String())
	}
}

func TestSpinner(t *testing.T) {
	s, out, errOut := testIO("")
	s.Spin, s.Width = true, 4
	sp := s.StartSpinner("Thinking...", false)
	time.Sleep(3 * spinnerInterval)
	sp.Stop()
	sp.Stop()
	s.stopSpinner()

	got := errOut.String()
	if !strings.HasPrefix(got, "  ⠋ Thinking...\r") || !strings.HasSuffix(got, "...\r   \r") {
		t.Errorf("stderr = %q", got)
	}
	if out.String() != "" {
		t.Errorf("stdout = %q, want empty", out.String())
	}
}

func TestStopSpinnerOnSignalPath(t *testing.T) {
	s, _, errOut := testIO("")
	s.Spin = true
	s.StartSpinner("x", false)
	s.stopSpinner()
	if !strings.HasSuffix(errOut.String(), "\r") || s.spinner != nil {
		t.Errorf("stderr=%q active=%v", errOut.String(), s.spinner)
	}
}

func assertExit(t *testing.T, err error, code int) {
	t.Helper()
	var exit *ExitError
	if !errors.As(err, &exit) || exit.Code != code {
		t.Fatalf("err = %v, want exit %d", err, code)
	}
}
