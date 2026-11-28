package ai

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// errStreamDone ends the SSE loop at a [DONE] event. It never escapes this
// package: decodeSSE converts it to a nil return.
var errStreamDone = errors.New("stream done")

// Stream performs a streaming chat completion. Every content delta after the
// first non-empty one is passed to onDelta in arrival order, untrimmed. The
// caller owns the trailing newline and the spinner.
func (c *Client) Stream(ctx context.Context, req Request, onDelta func(string) error) error {
	resp, err := c.do(ctx, http.MethodPost, "/chat/completions", c.body(req, true))
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()

	return decodeSSE(resp.Body, onDelta)
}

// decodeSSE parses server-sent events. It skips events until the first
// non-empty delta.content (role-only, empty and reasoning-only deltas), ignores
// comments, tolerates CRLF and "data:" without a space, joins multi-line data,
// and stops at [DONE]. bufio.Reader is used instead of Scanner so chunks are not
// capped at 64 KB.
func decodeSSE(body io.Reader, onDelta func(string) error) error {
	reader := bufio.NewReader(body)
	var event []byte
	sawContent := false

	dispatch := func() error {
		if len(event) == 0 {
			return nil
		}
		payload := event
		event = nil

		if strings.TrimSpace(string(payload)) == "[DONE]" {
			return errStreamDone
		}

		var chunk struct {
			Choices []struct {
				Delta struct {
					Content string `json:"content"`
				} `json:"delta"`
			} `json:"choices"`
		}
		if err := json.Unmarshal(payload, &chunk); err != nil {
			return fmt.Errorf("invalid stream chunk: %w", err)
		}

		if len(chunk.Choices) == 0 {
			return nil
		}

		delta := chunk.Choices[0].Delta.Content
		if !sawContent && delta == "" {
			return nil
		}
		sawContent = true

		return onDelta(delta)
	}

	for {
		line, readErr := reader.ReadString('\n')
		if line != "" {
			line = strings.TrimSuffix(line, "\n")
			line = strings.TrimSuffix(line, "\r")

			switch {
			case line == "":
				if err := dispatch(); err != nil {
					if errors.Is(err, errStreamDone) {
						return nil
					}
					return err
				}
			case strings.HasPrefix(line, ":"):
				// Comment / keep-alive.
			default:
				if value, ok := sseValue(line, "data"); ok {
					if len(event) > 0 {
						event = append(event, '\n')
					}
					event = append(event, value...)
				}
			}
		}

		if readErr != nil {
			if errors.Is(readErr, io.EOF) {
				return dispatchEOF(dispatch)
			}
			return readErr
		}
	}
}

// dispatchEOF flushes a final event that had no trailing blank line.
func dispatchEOF(dispatch func() error) error {
	if err := dispatch(); err != nil {
		if errors.Is(err, errStreamDone) {
			return nil
		}
		return err
	}
	return nil
}

// sseValue extracts a field value, accepting "data:" and "data: value".
func sseValue(line, field string) (string, bool) {
	value, ok := strings.CutPrefix(line, field+":")
	if !ok {
		return "", false
	}
	return strings.TrimPrefix(value, " "), true
}
