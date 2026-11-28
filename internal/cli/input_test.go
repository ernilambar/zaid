package cli

import (
	"errors"
	"testing"
)

const askUsage = `Usage: zaid ask "<question>" [--json]`

func TestGetInputArgs(t *testing.T) {
	s, out, _ := testIO("ignored stdin")
	got, err := s.GetInput([]string{"hello", " world"}, false, askUsage)
	if err != nil || got != "hello  world" || out.String() != "" {
		t.Errorf("got %q err=%v stdout=%q", got, err, out.String())
	}
}

func TestGetInputStdin(t *testing.T) {
	s, _, _ := testIO("\ufeff\n  piped text \u00a0\n\n")
	got, err := s.GetInput(nil, false, askUsage)
	if err != nil || got != "piped text" {
		t.Errorf("got %q err=%v", got, err)
	}
}

func TestGetInputStdinTTYIgnored(t *testing.T) {
	s, out, _ := testIO("should not be read")
	s.InTTY = true
	_, err := s.GetInput(nil, false, askUsage)
	assertExit(t, err, 0)
	if out.String() != askUsage+"\n" {
		t.Errorf("stdout = %q", out.String())
	}
}

func TestGetInputEmpty(t *testing.T) {
	s, out, errOut := testIO("  \n")
	_, err := s.GetInput(nil, false, askUsage)
	assertExit(t, err, 0)
	if out.String() != askUsage+"\n" || errOut.String() != "" {
		t.Errorf("text: stdout=%q stderr=%q", out.String(), errOut.String())
	}

	s, out, _ = testIO("")
	_, err = s.GetInput(nil, true, askUsage)
	assertExit(t, err, 0)
	if want := `{"error":"Usage: zaid ask \"<question>\" [--json]"}` + "\n"; out.String() != want {
		t.Errorf("json: stdout=%q, want %q", out.String(), want)
	}
}

type failingReader struct{}

func (failingReader) Read([]byte) (int, error) { return 0, errors.New("read boom") }

func TestGetInputStdinError(t *testing.T) {
	s, out, _ := testIO("")
	s.In = failingReader{}
	_, err := s.GetInput(nil, true, askUsage)
	assertExit(t, err, 1)
	if out.String() != `{"error":"read boom"}`+"\n" {
		t.Errorf("stdout = %q", out.String())
	}
}

func TestTrimJS(t *testing.T) {
	cases := map[string]string{
		" \t\n\v\f\r x \u00a0\u2028\u2029\u3000": "x",
		"\ufeffx\ufeff":                          "x",
		"\u0085x\u0085":                          "\u0085x\u0085",
	}
	for in, want := range cases {
		if got := TrimJS(in); got != want {
			t.Errorf("TrimJS(%q) = %q, want %q", in, got, want)
		}
	}
}
