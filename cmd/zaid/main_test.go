package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRunVersion(t *testing.T) {
	for _, arg := range []string{"-v", "--version"} {
		var stdout, stderr bytes.Buffer

		code := run([]string{arg}, &stdout, &stderr)

		if code != 0 {
			t.Errorf("run(%q) exit = %d, want 0", arg, code)
		}
		if want := version + "\n"; stdout.String() != want {
			t.Errorf("run(%q) stdout = %q, want %q", arg, stdout.String(), want)
		}
		if stderr.Len() != 0 {
			t.Errorf("run(%q) stderr = %q, want empty", arg, stderr.String())
		}
	}
}

func TestRunHelp(t *testing.T) {
	for _, arg := range []string{"-h", "--help"} {
		var stdout, stderr bytes.Buffer

		code := run([]string{arg}, &stdout, &stderr)

		if code != 0 {
			t.Errorf("run(%q) exit = %d, want 0", arg, code)
		}
		if !strings.Contains(stdout.String(), description) {
			t.Errorf("run(%q) stdout = %q, want it to contain %q", arg, stdout.String(), description)
		}
		if !strings.Contains(stdout.String(), "Usage:") {
			t.Errorf("run(%q) stdout = %q, want it to contain usage", arg, stdout.String())
		}
		if stderr.Len() != 0 {
			t.Errorf("run(%q) stderr = %q, want empty", arg, stderr.String())
		}
	}
}

func TestRunNoArgs(t *testing.T) {
	var stdout, stderr bytes.Buffer

	code := run(nil, &stdout, &stderr)

	if code != 1 {
		t.Errorf("run(nil) exit = %d, want 1", code)
	}
	if stdout.Len() != 0 {
		t.Errorf("run(nil) stdout = %q, want empty", stdout.String())
	}
	if !strings.Contains(stderr.String(), "Usage:") {
		t.Errorf("run(nil) stderr = %q, want it to contain usage", stderr.String())
	}
}

func TestRunUnknownCommand(t *testing.T) {
	var stdout, stderr bytes.Buffer

	code := run([]string{"bogus-command"}, &stdout, &stderr)

	if code != 1 {
		t.Errorf("unknown command exit = %d, want 1", code)
	}
	if stdout.Len() != 0 {
		t.Errorf("unknown command stdout = %q, want empty", stdout.String())
	}
	if want := "Unknown argument: bogus-command\n"; stderr.String() != want {
		t.Errorf("unknown command stderr = %q, want %q", stderr.String(), want)
	}
}
