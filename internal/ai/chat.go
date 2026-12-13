package ai

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"strings"
)

// chatMessage is one chat message. Field order is part of the request contract.
// Content is a plain string, or content parts when the request carries images.
type chatMessage struct {
	Role    string `json:"role"`
	Content any    `json:"content"`
}

// contentPart is one entry of a multimodal user message.
type contentPart struct {
	Type     string           `json:"type"`
	Text     string           `json:"text,omitempty"`
	ImageURL *imageURLContent `json:"image_url,omitempty"`
}

// imageURLContent is the inline data URL of an attached image.
type imageURLContent struct {
	URL string `json:"url"`
}

// Image is an image attached to a request, sent inline as a data URL.
type Image struct {
	MediaType string
	Data      []byte
}

// Request describes one chat completion. A non-nil Temperature is sent as
// given, so an explicit 0 stays 0; nil omits it. An empty ReasoningEffort is
// omitted. Images are attached to the user message after the prompt.
type Request struct {
	System          string
	Prompt          string
	Images          []Image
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
	messages = append(messages, chatMessage{Role: "user", Content: userContent(req)})

	return chatRequest{
		Model:           c.model(req.Model),
		Stream:          stream,
		Temperature:     req.Temperature,
		ReasoningEffort: req.ReasoningEffort,
		Messages:        messages,
	}
}

// userContent keeps text-only requests as a plain string and builds content
// parts only when an image is attached.
func userContent(req Request) any {
	if len(req.Images) == 0 {
		return req.Prompt
	}

	parts := make([]contentPart, 0, 1+len(req.Images))
	if req.Prompt != "" {
		parts = append(parts, contentPart{Type: "text", Text: req.Prompt})
	}
	for _, img := range req.Images {
		parts = append(parts, contentPart{
			Type:     "image_url",
			ImageURL: &imageURLContent{URL: "data:" + img.MediaType + ";base64," + base64.StdEncoding.EncodeToString(img.Data)},
		})
	}
	return parts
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
