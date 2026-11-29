package cli

import (
	"context"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

// subcommands registers stand-ins with the same names as the real commands so
// root behavior (help listing, suggestions, completion) is exercised now.
var subcommandNames = []string{
	"ask", "shell-cmd", "function-info", "pr-summary", "proofread", "email-writer",
	"regex", "nepali-writer", "summarize", "explain-error", "man", "status",
}

func stubCommands(s *IO) []*cobra.Command {
	cmds := make([]*cobra.Command, 0, len(subcommandNames))
	for _, name := range subcommandNames {
		cmd := &cobra.Command{
			Use:   name + " [text..]",
			Short: "stub " + name,
			RunE: func(cmd *cobra.Command, args []string) error {
				s.Println("ran " + cmd.Name())
				return nil
			},
		}
		AddCommon(cmd)
		cmds = append(cmds, cmd)
	}
	return cmds
}

func execRoot(t *testing.T, withCommands bool, args ...string) (int, string, string) {
	t.Helper()
	s, out, errOut := testIO("")
	var cmds []*cobra.Command
	if withCommands {
		cmds = stubCommands(s)
	}
	code := Execute(context.Background(), s, NewRoot(s, "v1.2.3", cmds...), args)
	return code, out.String(), errOut.String()
}

func TestVersion(t *testing.T) {
	for _, arg := range []string{"-v", "--version"} {
		code, out, errOut := execRoot(t, true, arg)
		if code != 0 || out != "v1.2.3\n" || errOut != "" {
			t.Errorf("%s: code=%d stdout=%q stderr=%q", arg, code, out, errOut)
		}
	}
}

func TestHelp(t *testing.T) {
	for _, arg := range []string{"-h", "--help"} {
		code, out, errOut := execRoot(t, true, arg)
		if code != 0 || errOut != "" {
			t.Errorf("%s: code=%d stderr=%q", arg, code, errOut)
		}
		if !strings.Contains(out, Description) || !strings.Contains(out, "Usage:") {
			t.Errorf("%s: stdout = %q, want description and usage", arg, out)
		}
		for _, name := range subcommandNames {
			if !strings.Contains(out, "  "+name+" ") {
				t.Errorf("%s: help does not list %q", arg, name)
			}
		}
	}
}

func TestSubcommandHelp(t *testing.T) {
	for _, name := range subcommandNames {
		for _, arg := range []string{"-h", "--help"} {
			code, out, errOut := execRoot(t, true, name, arg)
			if code != 0 || errOut != "" {
				t.Errorf("%s %s: code=%d stderr=%q", name, arg, code, errOut)
			}
			if !strings.Contains(out, "Usage:") || !strings.Contains(out, "--json") {
				t.Errorf("%s %s: stdout = %q, want usage with --json", name, arg, out)
			}
		}
	}
}

func TestNoArgs(t *testing.T) {
	for _, withCommands := range []bool{false, true} {
		code, out, errOut := execRoot(t, withCommands)
		if code != 1 || out != "" {
			t.Errorf("commands=%v: code=%d stdout=%q", withCommands, code, out)
		}
		if !strings.Contains(errOut, "Usage:") || !strings.Contains(errOut, `Run "zaid --help"`) {
			t.Errorf("commands=%v: stderr = %q", withCommands, errOut)
		}
	}
}

func TestUnknownCommand(t *testing.T) {
	for _, withCommands := range []bool{false, true} {
		code, out, errOut := execRoot(t, withCommands, "bogus-command")
		if code != 1 || out != "" {
			t.Errorf("commands=%v: code=%d stdout=%q", withCommands, code, out)
		}
		if !strings.Contains(errOut, `unknown command "bogus-command" for "zaid"`) {
			t.Errorf("commands=%v: stderr = %q", withCommands, errOut)
		}
	}
}

func TestUnknownCommandSuggestion(t *testing.T) {
	code, _, errOut := execRoot(t, true, "aks")
	if code != 1 || !strings.Contains(errOut, "Did you mean this?") || !strings.Contains(errOut, "ask") {
		t.Errorf("code=%d stderr=%q", code, errOut)
	}
}

func TestUnknownFlag(t *testing.T) {
	code, out, errOut := execRoot(t, true, "ask", "hi", "--bogus")
	if code != 1 || out != "" || !strings.Contains(errOut, "unknown flag: --bogus") {
		t.Errorf("code=%d stdout=%q stderr=%q", code, out, errOut)
	}
}

func TestSubcommandRuns(t *testing.T) {
	code, out, errOut := execRoot(t, true, "ask", "hello", "world")
	if code != 0 || out != "ran ask\n" || errOut != "" {
		t.Errorf("code=%d stdout=%q stderr=%q", code, out, errOut)
	}
}

func TestCompletion(t *testing.T) {
	for _, shell := range []string{"bash", "zsh", "fish", "powershell"} {
		code, out, errOut := execRoot(t, true, "completion", shell)
		if code != 0 || errOut != "" || !strings.Contains(out, "zaid") {
			t.Errorf("%s: code=%d stderr=%q", shell, code, errOut)
		}
	}
}

func TestExitErrorPassthrough(t *testing.T) {
	for _, want := range []int{0, 1} {
		s, out, errOut := testIO("")
		cmd := &cobra.Command{
			Use: "x",
			RunE: func(*cobra.Command, []string) error {
				s.Println("printed")
				return &ExitError{Code: want}
			},
		}
		code := Execute(context.Background(), s, NewRoot(s, "dev", cmd), []string{"x"})
		if code != want || out.String() != "printed\n" || errOut.String() != "" {
			t.Errorf("want %d: code=%d stdout=%q stderr=%q", want, code, out.String(), errOut.String())
		}
	}
}

func TestTemperature(t *testing.T) {
	cases := []struct {
		args []string
		env  string
		want *float64
	}{
		{nil, "", ptr(0.3)},
		{[]string{"--temperature", "0"}, "", ptr(0)},
		{[]string{"--temperature=1.5"}, "", ptr(1.5)},
		{[]string{"--reasoning-effort", "low"}, "", nil},
		{nil, "low", nil},
		{[]string{"--reasoning-effort", "low", "--temperature", "0.7"}, "", ptr(0.7)},
	}
	for _, tc := range cases {
		t.Setenv("ZAID_REASONING_EFFORT", tc.env)
		cmd := &cobra.Command{Use: "x", RunE: func(*cobra.Command, []string) error { return nil }}
		common := AddCommon(cmd)
		cmd.SetArgs(tc.args)
		if err := cmd.Execute(); err != nil {
			t.Fatalf("%v: %v", tc.args, err)
		}
		got := common.Temperature(0.3)
		if (got == nil) != (tc.want == nil) || (got != nil && *got != *tc.want) {
			t.Errorf("%v env=%q: Temperature = %v, want %v", tc.args, tc.env, got, tc.want)
		}
	}
}

func TestReasoningEffortFlagOverridesEnv(t *testing.T) {
	t.Setenv("ZAID_REASONING_EFFORT", "medium")
	cmd := &cobra.Command{Use: "x", RunE: func(*cobra.Command, []string) error { return nil }}
	common := AddCommon(cmd)
	cmd.SetArgs([]string{"--reasoning-effort", "high"})
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}
	if got := common.ReasoningEffort(); got != "high" {
		t.Errorf("ReasoningEffort = %q, want high", got)
	}
}

func ptr(v float64) *float64 { return &v }

func TestCommonModelAndJSON(t *testing.T) {
	cmd := &cobra.Command{Use: "x", RunE: func(*cobra.Command, []string) error { return nil }}
	common := AddCommon(cmd)
	cmd.SetArgs([]string{"--model", "m1", "--json"})
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}
	if common.Model != "m1" || !common.JSON {
		t.Errorf("Model=%q JSON=%v", common.Model, common.JSON)
	}
}
