package cli

import (
	"io"
	"strings"
	"unicode"
)

// GetInput joins the positional words with a space. When that is empty and
// stdin is not a terminal, it reads all of stdin and trims it. When the input
// is still empty it prints usage and returns an exit-0 error (CONTRACT #3, #5).
func (s *IO) GetInput(args []string, jsonOut bool, usage string) (string, error) {
	text := strings.Join(args, " ")

	if text == "" && !s.InTTY && s.In != nil {
		data, err := io.ReadAll(s.In)
		if err != nil {
			return "", s.Fail(jsonOut, err.Error())
		}
		text = Trim(string(data))
	}

	if text == "" {
		if jsonOut {
			s.PrintJSON(errorPayload{Error: usage})
		} else {
			s.Println(s.Yellow(usage))
		}
		return "", &ExitError{Code: 0}
	}

	return text, nil
}

// Trim strips Unicode White_Space and U+FEFF from both ends, but not U+0085,
// which unicode.IsSpace includes.
func Trim(s string) string {
	return strings.TrimFunc(s, func(r rune) bool {
		return r == '\ufeff' || (unicode.IsSpace(r) && r != '\u0085')
	})
}
