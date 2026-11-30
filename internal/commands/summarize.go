package commands

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/ernilambar/zaid/internal/ai"
	"github.com/ernilambar/zaid/internal/cli"
	"github.com/ernilambar/zaid/internal/extract"
)

const summarizeLimit = 8000

const fetchTimeout = 60 * time.Second

var urlArg = regexp.MustCompile(`(?i)^https?://`)

const summarizeSystem = "Summarize the following content. First line: a short title (3-6 words, no punctuation, no \"Summary:\" prefix). " +
	"Blank line. Then up to 8 concise bullet points, one per distinct key point actually present in the source. " +
	"Use fewer bullets for short or simple content — never pad, repeat, or split a single point just to fill a quota. " +
	"Be specific — avoid vague or generic statements. Ignore site navigation, cookie notices, " +
	"newsletter prompts, and related-link lists. No preamble, no other text."

// Summarize builds "zaid summarize".
func Summarize(s *cli.IO) *cobra.Command {
	cmd, c := newCommand("summarize", "Summarize a URL, local text file, or direct text as bullet points.",
		`zaid summarize https://example.com/article`,
		`zaid summarize notes.txt`,
		`zaid summarize "paste your text here"`)

	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		// Config is checked before any input handling (CONTRACT #9).
		if _, err := ai.RequireAIConfig(c.Model); err != nil {
			return s.Fail(c.JSON, err.Error())
		}

		single := ""
		if len(args) == 1 {
			single = args[0]
		}

		var text, source string
		switch {
		case single != "" && urlArg.MatchString(single):
			source = single
			sp := s.StartSpinner("Fetching...", c.JSON)
			page, err := fetchPage(cmd.Context(), single)
			sp.Stop()
			if err != nil {
				return s.Fail(c.JSON, "summarize: failed to fetch: "+err.Error())
			}
			pageURL, _ := url.Parse(single)
			text = extract.Text(bytes.NewReader(page), pageURL)
		case single != "" && isFile(single):
			source = single
			data, err := os.ReadFile(single)
			if err != nil {
				return s.Fail(c.JSON, "summarize: "+err.Error())
			}
			text = string(data)
		default:
			source = "text"
			text = strings.Join(args, " ")
		}

		text = truncateUTF16(cli.Trim(text), summarizeLimit)
		if text == "" {
			return s.Fail(c.JSON, "summarize: no readable text found.")
		}

		result, err := stream(cmd.Context(), s, c, ai.Request{System: summarizeSystem, Prompt: text, Temperature: c.Temperature(0.3)}, "Summarising...")
		if err != nil {
			return err
		}

		if c.JSON {
			s.PrintJSON(struct {
				Input  string `json:"input"`
				Source string `json:"source"`
				basicOutput
			}{text, source, newOutput(result)})
		}
		return nil
	}
	return cmd
}

// fetchPage GETs rawURL with none of the endpoint headers. Non-2xx responses
// become "<status> <statusText>" errors.
func fetchPage(ctx context.Context, rawURL string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}

	resp, err := (&http.Client{Timeout: fetchTimeout}).Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return nil, errors.New(resp.Status)
	}
	return io.ReadAll(resp.Body)
}

// isFile reports whether path is an existing regular file (symlinks followed).
func isFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}
