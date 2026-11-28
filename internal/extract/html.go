// Package extract pulls readable text out of HTML pages for summarize.
package extract

import (
	"io"
	"net/url"

	"codeberg.org/readeck/go-readability/v2"
	"github.com/go-shiori/dom"
)

// Text returns the DOM textContent of the page's main article, like
// Mozilla Readability's article.textContent. It is "" when no article is found.
func Text(page io.Reader, pageURL *url.URL) string {
	article, err := readability.FromReader(page, pageURL)
	if err != nil || article.Node == nil {
		return ""
	}
	return dom.TextContent(article.Node)
}
