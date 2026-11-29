package ai

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
)

// chatMessage is one chat message. Field order is part of the request contract.
type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// Request describes one chat completion. A non-nil Temperature is sent as
// given, so an explicit 0 stays 0; nil omits it. An empty ReasoningEffort is
// omitted.
type Request struct {
	System          string
	Prompt          string
	Model           string
	Temperature     *float64
	ReasoningEffort string
}

// Result is a non-streaming completion. Usage is the raw JSON from the
// response, or nil when the server sent none; it marshals back to null.
type Result struct {
	Content string
	Model   string
	Usage   json.RawMessage
}

// chatRequest is the wire body:
// {model, stream, [temperature], [reasoning_effort], messages}.
type chatRequest struct {
	Model           string        `json:"model"`
	Stream          bool          `json:"stream"`
	Temperature     *float64      `json:"temperature,omitempty"`
	ReasoningEffort string        `json:"reasoning_effort,omitempty"`
	Messages        []chatMessage `json:"messages"`
}

func (c *Client) model(requested string) string {
	if requested != "" {
		return requested
	}
	return c.Model
}

func (c *Client) body(req Request, stream bool) chatRequest {
	messages := make([]chatMessage, 0, 2)
	if req.System != "" {
		messages = append(messages, chatMessage{Role: "system", Content: req.System})
	}
	messages = append(messages, chatMessage{Role: "user", Content: req.Prompt})

	return chatRequest{
		Model:           c.model(req.Model),
		Stream:          stream,
		Temperature:     req.Temperature,
		ReasoningEffort: req.ReasoningEffort,
		Messages:        messages,
	}
}

// Complete performs a non-streaming chat completion.
func (c *Client) Complete(ctx context.Context, req Request) (Result, error) {
	resp, err := c.do(ctx, http.MethodPost, "/chat/completions", c.body(req, false))
	if err != nil {
		return Result{}, err
	}
	defer func() { _ = resp.Body.Close() }()

	var payload struct {
		Choices []struct {
			Message struct {
				Content *string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
		Usage json.RawMessage `json:"usage"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return Result{}, err
	}

	content := ""
	if len(payload.Choices) > 0 && payload.Choices[0].Message.Content != nil {
		content = strings.TrimSpace(*payload.Choices[0].Message.Content)
	}

	return Result{
		Content: content,
		Model:   c.model(req.Model),
		Usage:   normalizeUsage(payload.Usage),
	}, nil
}

func normalizeUsage(raw json.RawMessage) json.RawMessage {
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" || trimmed == "null" {
		return nil
	}
	return raw
}
