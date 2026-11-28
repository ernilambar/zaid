package extract

import (
	"net/url"
	"os"
	"strings"
	"testing"
)

func TestTextArticle(t *testing.T) {
	page, err := os.Open("../../testdata/fixtures/article.html")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = page.Close() }()

	pageURL, _ := url.Parse("http://example.test/article.html")
	text := Text(page, pageURL)

	for _, want := range []string{"Command-line tools survive for decades", "those habits are what keep a tool alive."} {
		if !strings.Contains(text, want) {
			t.Errorf("text missing %q:\n%s", want, text)
		}
	}
	for _, chrome := range []string{"Subscribe now", "All rights reserved"} {
		if strings.Contains(text, chrome) {
			t.Errorf("text contains page chrome %q", chrome)
		}
	}
}

func TestTextNoArticle(t *testing.T) {
	if got := Text(strings.NewReader(""), nil); strings.TrimSpace(got) != "" {
		t.Errorf("Text(empty) = %q, want empty", got)
	}
}
