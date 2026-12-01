package cli

import (
	"io"
	"strings"
	"testing"
)

// render feeds input in small chunks to exercise line buffering.
func render(t *testing.T, input string, width int) string {
	t.Helper()
	s, out, _ := testIO("")
	s.Color, s.Width = true, width
	w := s.Markdown()
	for len(input) > 0 {
		n := min(3, len(input))
		if _, err := io.WriteString(w, input[:n]); err != nil {
			t.Fatal(err)
		}
		input = input[n:]
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

func TestMarkdownPassthroughWithoutColor(t *testing.T) {
	s, out, _ := testIO("")
	w := s.Markdown()
	in := "## Title\n**bold** `x`\n| a | b |\n|---|---|\n| 1 | 2 |"
	_, _ = io.WriteString(w, in)
	_ = w.Close()
	if out.String() != in {
		t.Fatalf("got %q", out.String())
	}
}

func TestMarkdownLines(t *testing.T) {
	cases := []struct{ in, want string }{
		{"## Over `view`\n", bold + underline + "Over view" + ununder + unbold + "\n"},
		{"a **b** *c* `d`\n", "a " + bold + "b" + unbold + " " + italic + "c" + unitalic + " " + cyan + "d" + reset + "\n"},
		{"- item\n", "  • item\n"},
		{"  * nested\n", "    • nested\n"},
		{"> quote\n", dim + "│ " + unbold + "quote\n"},
		{"---\n", dim + strings.Repeat("─", 40) + unbold + "\n"},
		{"see [docs](https://x.y)\n", "see docs " + dim + "(https://x.y)" + unbold + "\n"},
		{"2 * 3 * 4\n", "2 * 3 * 4\n"},
		{"odd ` tick\n", "odd ` tick\n"},
		{"```go\nx := 1\n```\n", "    " + yellow + "x := 1" + reset + "\n"},
		{"no newline", "no newline"},
	}
	for _, c := range cases {
		if got := render(t, c.in, 0); got != c.want {
			t.Errorf("%q:\n got %q\nwant %q", c.in, got, c.want)
		}
	}
}

func TestMarkdownTableAligned(t *testing.T) {
	in := "| Flag | Purpose |\n|---|:-:|\n| `-a` | archive |\n| --delete | remove \\| prune |\nafter\n"
	want := "  " + bold + "Flag" + unbold + "      " + bold + "Purpose" + unbold + "\n" +
		"  " + dim + "────────  ──────────────" + unbold + "\n" +
		"  " + cyan + "-a" + reset + "        archive\n" +
		"  --delete  remove | prune\n" +
		"after\n"
	if got := render(t, in, 0); got != want {
		t.Fatalf("got\n%q\nwant\n%q", got, want)
	}
}

func TestMarkdownTableAtEOF(t *testing.T) {
	got := render(t, "| a |\n|---|\n| 1 |", 0)
	want := "  " + bold + "a" + unbold + "\n  " + dim + "─" + unbold + "\n  1\n"
	if got != want {
		t.Fatalf("got %q", got)
	}
}

func TestMarkdownTableFallback(t *testing.T) {
	cases := map[string]struct {
		in    string
		width int
	}{
		"ragged":       {"| a | b |\n|---|---|\n| 1 |\n", 0},
		"no separator": {"| a | b |\n| 1 | 2 |\n", 0},
		"too wide":     {"| aaaaaaaa | bbbbbbbb |\n|---|---|\n| 1 | 2 |\n", 10},
	}
	for name, c := range cases {
		if got := render(t, c.in, c.width); got != c.in {
			t.Errorf("%s: got %q", name, got)
		}
	}
}

func TestDisplayWidth(t *testing.T) {
	cases := map[string]int{"abc": 3, "नमस्ते": 4, "日本": 4, "": 0}
	for in, want := range cases {
		if got := displayWidth(in); got != want {
			t.Errorf("%q: got %d want %d", in, got, want)
		}
	}
}
