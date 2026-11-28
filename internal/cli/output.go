// Package cli holds the cobra root, shared flags, input handling, output
// helpers and the spinner used by every zaid command.
package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"

	"golang.org/x/term"
)

// IO is the process environment a command runs against. Tests build one by
// hand; SystemIO wires the real streams.
type IO struct {
	In  io.Reader
	Out io.Writer
	Err io.Writer

	InTTY  bool // stdin is a terminal: no piped input to read
	OutTTY bool // stdout is a terminal: echo input
	Color  bool // ANSI styling on stdout
	Spin   bool // spinner allowed (CI unset)
	Width  int  // stdout columns; 0 when stdout is not a terminal

	mu      sync.Mutex
	spinner *Spinner
}

// SystemIO returns an IO bound to the process streams and environment.
func SystemIO() *IO {
	outTTY := term.IsTerminal(int(os.Stdout.Fd()))

	width := 0
	if outTTY {
		if w, _, err := term.GetSize(int(os.Stdout.Fd())); err == nil {
			width = w
		}
	}

	return &IO{
		In:     os.Stdin,
		Out:    os.Stdout,
		Err:    os.Stderr,
		InTTY:  term.IsTerminal(int(os.Stdin.Fd())),
		OutTTY: outTTY,
		Color:  supportsColor(outTTY, os.LookupEnv),
		Spin:   !envSet(os.LookupEnv, "CI"),
		Width:  width,
	}
}

func envSet(lookup func(string) (string, bool), key string) bool {
	_, ok := lookup(key)
	return ok
}

var colorTerm = regexp.MustCompile(`(?i)^screen|^xterm|^vt100|^vt220|^rxvt|color|ansi|cygwin|linux`)

// supportsColor mirrors chalk's supports-color detection for stdout (CONTRACT
// #21): off when piped or TERM=dumb, off under CI unless a known vendor is
// detected, otherwise on for a color-capable TERM or when COLORTERM is set.
func supportsColor(tty bool, lookup func(string) (string, bool)) bool {
	if !tty {
		return false
	}

	termName, _ := lookup("TERM")
	if termName == "dumb" {
		return false
	}

	if envSet(lookup, "CI") {
		for _, vendor := range []string{"GITHUB_ACTIONS", "GITEA_ACTIONS", "CIRCLECI", "TRAVIS", "APPVEYOR", "GITLAB_CI", "BUILDKITE", "DRONE"} {
			if envSet(lookup, vendor) {
				return true
			}
		}
		name, _ := lookup("CI_NAME")
		return name == "codeship"
	}

	return colorTerm.MatchString(termName) || envSet(lookup, "COLORTERM")
}

// ANSI open/close pairs, matching chalk's.
const (
	bold   = "\x1b[1m"
	unbold = "\x1b[22m"
	reset  = "\x1b[39m"
)

// paint wraps text the way chalk does: styles are closed before and reopened
// after every line break so each line is styled on its own.
func (s *IO) paint(text, open, close string) string {
	if !s.Color || text == "" {
		return text
	}

	var b strings.Builder
	b.WriteString(open)
	for {
		i := strings.IndexByte(text, '\n')
		if i < 0 {
			break
		}
		lineEnd, brk := i, "\n"
		if i > 0 && text[i-1] == '\r' {
			lineEnd, brk = i-1, "\r\n"
		}
		b.WriteString(text[:lineEnd])
		b.WriteString(close)
		b.WriteString(brk)
		b.WriteString(open)
		text = text[i+1:]
	}
	b.WriteString(text)
	b.WriteString(close)
	return b.String()
}

// Styles used by zaid commands.
func (s *IO) Yellow(text string) string   { return s.paint(text, "\x1b[33m", reset) }
func (s *IO) Cyan(text string) string     { return s.paint(text, "\x1b[36m", reset) }
func (s *IO) Green(text string) string    { return s.paint(text, "\x1b[32m", reset) }
func (s *IO) Red(text string) string      { return s.paint(text, "\x1b[31m", reset) }
func (s *IO) Dim(text string) string      { return s.paint(text, "\x1b[2m", unbold) }
func (s *IO) BoldCyan(text string) string { return s.paint(text, bold+"\x1b[36m", reset+unbold) }

// Println writes one line to stdout, like console.log. Write errors on a CLI
// stream are not actionable, so they are dropped.
func (s *IO) Println(text string) {
	_, _ = fmt.Fprintln(s.Out, text)
}

// PrintJSON writes v as one compact line. HTML characters stay literal to match
// JSON.stringify (CONTRACT #4).
func (s *IO) PrintJSON(v any) {
	enc := json.NewEncoder(s.Out)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(v)
}

// errorPayload is the --json error shape: {"error":"<msg>"}.
type errorPayload struct {
	Error string `json:"error"`
}

// ExitError carries a process exit code for output that was already printed.
type ExitError struct {
	Code int
}

func (e *ExitError) Error() string {
	return "exit status " + strconv.Itoa(e.Code)
}

// Fail prints msg to stdout (yellow, or as {"error":msg} under --json) and
// returns an exit-1 error for the command to return.
func (s *IO) Fail(jsonOut bool, msg string) error {
	if jsonOut {
		s.PrintJSON(errorPayload{Error: msg})
	} else {
		s.Println(s.Yellow(msg))
	}
	return &ExitError{Code: 1}
}

// EchoInput prints the input in bold cyan, only when stdout is a terminal.
func (s *IO) EchoInput(text string) {
	if s.OutTTY {
		s.Println(s.BoldCyan("\n" + text + "\n"))
	}
}
