// Package extract pulls readable text out of HTML pages for summarize.
package extract

import (
	"bytes"
	"io"
	"net/url"
	"regexp"

	"codeberg.org/readeck/go-readability/v2"
)

var blankLines = regexp.MustCompile(`\n{3,}`)

// Text returns the page's main article as reader-view text: one block per
// line, blank line between blocks. It is "" when no article is found.
func Text(page io.Reader, pageURL *url.URL) string {
	article, err := readability.FromReader(page, pageURL)
	if err != nil || article.Node == nil {
		return ""
	}

	var buf bytes.Buffer
	if err := article.RenderText(&buf); err != nil {
		return ""
	}
	return blankLines.ReplaceAllString(buf.String(), "\n\n")
}
