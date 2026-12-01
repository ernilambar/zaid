package cli

import (
	"bytes"
	"io"
	"regexp"
	"strings"
	"unicode"

	"golang.org/x/text/width"
)

// Markdown returns a writer that renders streamed Markdown for the terminal,
// one complete line at a time. Tables are held until the block ends so their
// columns can be aligned. Without color it passes text through unchanged.
// Close must be called to flush a trailing partial line or table.
func (s *IO) Markdown() io.WriteCloser {
	if !s.Color {
		return nopCloser{s.Out}
	}
	return &markdown{out: s.Out, width: s.Width}
}

type nopCloser struct{ io.Writer }

func (nopCloser) Close() error { return nil }

const (
	italic    = "\x1b[3m"
	unitalic  = "\x1b[23m"
	underline = "\x1b[4m"
	ununder   = "\x1b[24m"
	dim       = "\x1b[2m"
	cyan      = "\x1b[36m"
	yellow    = "\x1b[33m"
)

var (
	mdHeading = regexp.MustCompile(`^#{1,6}\s+(.*?)\s*#*\s*$`)
	mdBullet  = regexp.MustCompile(`^(\s*)[-*+]\s+(.*)$`)
	mdQuote   = regexp.MustCompile(`^\s*>\s?(.*)$`)
	mdRule    = regexp.MustCompile(`^\s*(?:(?:-\s*){3,}|(?:\*\s*){3,}|(?:_\s*){3,})$`)
	mdBold    = regexp.MustCompile(`\*\*([^*]+)\*\*`)
	mdItalic  = regexp.MustCompile(`\*([^*\s](?:[^*]*[^*\s])?)\*`)
	mdLink    = regexp.MustCompile(`\[([^\]]+)\]\(([^)\s]+)\)`)
	mdSep     = regexp.MustCompile(`^:?-+:?$`)
)

type markdown struct {
	out   io.Writer
	width int
	buf   []byte
	fence bool
	table []string
}

func (m *markdown) Write(p []byte) (int, error) {
	m.buf = append(m.buf, p...)
	for {
		i := bytes.IndexByte(m.buf, '\n')
		if i < 0 {
			return len(p), nil
		}
		line := strings.TrimSuffix(string(m.buf[:i]), "\r")
		m.buf = m.buf[i+1:]
		if err := m.line(line, true); err != nil {
			return len(p), err
		}
	}
}

func (m *markdown) Close() error {
	if len(m.buf) > 0 {
		line := string(m.buf)
		m.buf = nil
		if err := m.line(line, false); err != nil {
			return err
		}
	}
	return m.flushTable()
}

func (m *markdown) line(line string, nl bool) error {
	trimmed := strings.TrimSpace(line)

	if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
		if err := m.flushTable(); err != nil {
			return err
		}
		m.fence = !m.fence
		return nil
	}
	if m.fence {
		return m.emit("    "+yellow+line+reset, nl)
	}

	if strings.HasPrefix(trimmed, "|") {
		m.table = append(m.table, trimmed)
		if nl {
			return nil
		}
		return m.flushTable()
	}
	if err := m.flushTable(); err != nil {
		return err
	}

	var out string
	switch {
	case mdHeading.MatchString(line):
		text := mdHeading.FindStringSubmatch(line)[1]
		out = bold + underline + inline(text, false) + ununder + unbold
	case mdRule.MatchString(line):
		out = dim + strings.Repeat("─", m.ruleWidth()) + unbold
	case mdBullet.MatchString(line):
		g := mdBullet.FindStringSubmatch(line)
		out = g[1] + "  • " + inline(g[2], true)
	case mdQuote.MatchString(line):
		out = dim + "│ " + unbold + inline(mdQuote.FindStringSubmatch(line)[1], true)
	default:
		out = inline(line, true)
	}
	return m.emit(out, nl)
}

func (m *markdown) emit(text string, nl bool) error {
	if nl {
		text += "\n"
	}
	_, err := io.WriteString(m.out, text)
	return err
}

func (m *markdown) ruleWidth() int {
	if m.width > 0 && m.width < 40 {
		return m.width
	}
	return 40
}

// flushTable writes the held table block, aligned when it is well formed and
// fits the terminal, otherwise line by line with inline styling only.
func (m *markdown) flushTable() error {
	if len(m.table) == 0 {
		return nil
	}
	lines := m.table
	m.table = nil

	if out, ok := m.alignTable(lines); ok {
		_, err := io.WriteString(m.out, out)
		return err
	}
	for _, l := range lines {
		if err := m.emit(inline(l, true), true); err != nil {
			return err
		}
	}
	return nil
}

func (m *markdown) alignTable(lines []string) (string, bool) {
	if len(lines) < 2 {
		return "", false
	}
	rows := make([][]string, 0, len(lines)-1)
	for i, l := range lines {
		cells := splitRow(l)
		if i == 1 {
			for _, c := range cells {
				if !mdSep.MatchString(c) {
					return "", false
				}
			}
			if len(cells) != len(splitRow(lines[0])) {
				return "", false
			}
			continue
		}
		rows = append(rows, cells)
	}

	cols := len(rows[0])
	widths := make([]int, cols)
	for _, r := range rows {
		if len(r) != cols {
			return "", false
		}
		for j, c := range r {
			widths[j] = max(widths[j], displayWidth(inline(c, false)))
		}
	}

	total := 2 + 2*(cols-1)
	for _, w := range widths {
		total += w
	}
	if m.width > 0 && total > m.width {
		return "", false
	}

	var b strings.Builder
	for i, r := range rows {
		b.WriteString("  ")
		for j, c := range r {
			text := inline(c, i > 0)
			if i == 0 {
				text = bold + text + unbold
			}
			b.WriteString(text)
			if j < cols-1 {
				b.WriteString(strings.Repeat(" ", widths[j]-displayWidth(inline(c, false))+2))
			}
		}
		b.WriteString("\n")
		if i == 0 {
			b.WriteString("  " + dim)
			for j, w := range widths {
				b.WriteString(strings.Repeat("─", w))
				if j < cols-1 {
					b.WriteString("  ")
				}
			}
			b.WriteString(unbold + "\n")
		}
	}
	return b.String(), true
}

// splitRow splits a table row on unescaped pipes, dropping the outer ones.
func splitRow(line string) []string {
	line = strings.TrimSpace(line)
	line = strings.TrimPrefix(line, "|")
	if strings.HasSuffix(line, "|") && !strings.HasSuffix(line, `\|`) {
		line = line[:len(line)-1]
	}

	var cells []string
	var cur strings.Builder
	for i := 0; i < len(line); i++ {
		switch {
		case line[i] == '\\' && i+1 < len(line) && line[i+1] == '|':
			cur.WriteByte('|')
			i++
		case line[i] == '|':
			cells = append(cells, strings.TrimSpace(cur.String()))
			cur.Reset()
		default:
			cur.WriteByte(line[i])
		}
	}
	return append(cells, strings.TrimSpace(cur.String()))
}

// inline renders code spans, bold, italic and links. With styled false it
// returns the same visible text without escape codes, for width measurement.
func inline(text string, styled bool) string {
	if strings.Count(text, "`")%2 == 1 {
		// Unbalanced backtick: no code spans, show it as typed.
		return emphasis(text, styled)
	}
	var b strings.Builder
	for i, part := range strings.Split(text, "`") {
		if i%2 == 1 {
			if styled {
				b.WriteString(cyan + part + reset)
			} else {
				b.WriteString(part)
			}
			continue
		}
		b.WriteString(emphasis(part, styled))
	}
	return b.String()
}

func emphasis(text string, styled bool) string {
	boldRepl, italicRepl, linkRepl := "$1", "$1", "$1 ($2)"
	if styled {
		boldRepl = bold + "$1" + unbold
		italicRepl = italic + "$1" + unitalic
		linkRepl = "$1 " + dim + "($2)" + unbold
	}
	text = mdLink.ReplaceAllString(text, linkRepl)
	text = mdBold.ReplaceAllString(text, boldRepl)
	return mdItalic.ReplaceAllString(text, italicRepl)
}

// displayWidth counts terminal columns: combining marks take none, East Asian
// wide and fullwidth runes take two.
func displayWidth(s string) int {
	n := 0
	for _, r := range s {
		switch {
		case unicode.In(r, unicode.Mn, unicode.Me, unicode.Cf):
		case width.LookupRune(r).Kind() == width.EastAsianWide, width.LookupRune(r).Kind() == width.EastAsianFullwidth:
			n += 2
		default:
			n++
		}
	}
	return n
}
