package ai

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"testing"
)

func readFixture(t *testing.T, name string) []byte {
	t.Helper()

	data, err := os.ReadFile("../../testdata/fixtures/" + name)
	if err != nil {
		t.Fatalf("read fixture %s: %v", name, err)
	}

	return data
}

func decodeBody(t *testing.T, body []byte) map[string]any {
	t.Helper()

	var payload map[string]any
	if err := json.Unmarshal(body, &payload); err != nil {
		t.Fatalf("decode request body %q: %v", body, err)
	}

	return payload
}

func TestComplete(t *testing.T) {
	client, rec := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, string(readFixture(t, "chat.json")))
	})

	result, err := client.Complete(context.Background(), Request{
		System:      "Be terse.",
		Prompt:      "hello",
		Temperature: temp(0.3),
	})
	if err != nil {
		t.Fatalf("Complete() error = %v", err)
	}

	wantContent := "Mock reply: <b>bold</b> & \"quoted\" — नमस्ते"
	if result.Content != wantContent {
		t.Errorf("Content = %q, want %q", result.Content, wantContent)
	}
	if result.Model != "test-model" {
		t.Errorf("Model = %q, want test-model", result.Model)
	}
	wantUsage := `{"prompt_tokens":3,"completion_tokens":5,"total_tokens":8}`
	if string(result.Usage) != wantUsage {
		t.Errorf("Usage = %s, want %s", result.Usage, wantUsage)
	}

	requests := rec.all()
	if len(requests) != 1 {
		t.Fatalf("requests = %d, want 1", len(requests))
	}

	body := decodeBody(t, requests[0].Body)
	if got, want := len(body), 4; got != want {
		t.Errorf("body keys = %d (%v), want %d", got, body, want)
	}
	if body["model"] != "test-model" {
		t.Errorf("model = %v, want test-model", body["model"])
	}
	if body["stream"] != false {
		t.Errorf("stream = %v, want false", body["stream"])
	}
	if body["temperature"] != 0.3 {
		t.Errorf("temperature = %v, want 0.3", body["temperature"])
	}

	messages, ok := body["messages"].([]any)
	if !ok || len(messages) != 2 {
		t.Fatalf("messages = %v, want 2 entries", body["messages"])
	}
	if first := messages[0].(map[string]any); first["role"] != "system" || first["content"] != "Be terse." {
		t.Errorf("messages[0] = %v, want system/Be terse.", first)
	}
	if second := messages[1].(map[string]any); second["role"] != "user" || second["content"] != "hello" {
		t.Errorf("messages[1] = %v, want user/hello", second)
	}
}

func TestCompleteSendsInlineImage(t *testing.T) {
	client, rec := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, `{"choices":[{"message":{"content":"ok"}}]}`)
	})

	image := []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a}
	req := Request{
		System: "Be terse.",
		Prompt: "name this",
		Images: []Image{{MediaType: "image/png", Data: image}},
	}
	if _, err := client.Complete(context.Background(), req); err != nil {
		t.Fatalf("Complete() error = %v", err)
	}

	messages := decodeBody(t, rec.all()[0].Body)["messages"].([]any)
	parts, ok := messages[1].(map[string]any)["content"].([]any)
	if !ok || len(parts) != 2 {
		t.Fatalf("content = %v, want text and image parts", messages[1])
	}

	text := parts[0].(map[string]any)
	if text["type"] != "text" || text["text"] != "name this" {
		t.Errorf("text part = %v", text)
	}

	imagePart := parts[1].(map[string]any)
	if imagePart["type"] != "image_url" {
		t.Errorf("image part = %v", imagePart)
	}
	wantURL := "data:image/png;base64," + base64.StdEncoding.EncodeToString(image)
	if got := imagePart["image_url"].(map[string]any)["url"]; got != wantURL {
		t.Errorf("image url = %v, want %q", got, wantURL)
	}
}

func TestCompleteOmitsEmptySystem(t *testing.T) {
	client, rec := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, `{"choices":[{"message":{"content":"ok"}}]}`)
	})

	if _, err := client.Complete(context.Background(), Request{Prompt: "hello"}); err != nil {
		t.Fatalf("Complete() error = %v", err)
	}

	messages := decodeBody(t, rec.all()[0].Body)["messages"].([]any)
	if len(messages) != 1 {
		t.Fatalf("messages = %v, want only the user message", messages)
	}
	if role := messages[0].(map[string]any)["role"]; role != "user" {
		t.Errorf("messages[0].role = %v, want user", role)
	}
}

func TestCompleteModelOverride(t *testing.T) {
	client, rec := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, `{"choices":[{"message":{"content":"ok"}}]}`)
	})

	result, err := client.Complete(context.Background(), Request{Prompt: "hello", Model: "flag-model"})
	if err != nil {
		t.Fatalf("Complete() error = %v", err)
	}

	if result.Model != "flag-model" {
		t.Errorf("Model = %q, want flag-model", result.Model)
	}
	if model := decodeBody(t, rec.all()[0].Body)["model"]; model != "flag-model" {
		t.Errorf("request model = %v, want flag-model", model)
	}
}

func TestCompleteTemperatureZeroIsSent(t *testing.T) {
	client, rec := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, `{"choices":[{"message":{"content":"ok"}}]}`)
	})

	if _, err := client.Complete(context.Background(), Request{Prompt: "hello", Temperature: temp(0)}); err != nil {
		t.Fatalf("Complete() error = %v", err)
	}

	if body := string(rec.all()[0].Body); !strings.Contains(body, `"temperature":0`) {
		t.Errorf("body = %s, want temperature 0", body)
	}
}

func TestCompleteUsageNormalization(t *testing.T) {
	tests := []struct {
		name  string
		body  string
		wants bool
	}{
		{name: "absent", body: `{"choices":[{"message":{"content":"ok"}}]}`, wants: false},
		{name: "null", body: `{"choices":[{"message":{"content":"ok"}}],"usage":null}`, wants: false},
		{name: "present", body: `{"choices":[{"message":{"content":"ok"}}],"usage":{"total_tokens":1}}`, wants: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, _ := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
				writeJSON(w, http.StatusOK, tt.body)
			})

			result, err := client.Complete(context.Background(), Request{Prompt: "hello"})
			if err != nil {
				t.Fatalf("Complete() error = %v", err)
			}
			if got := result.Usage != nil; got != tt.wants {
				t.Errorf("Usage present = %t, want %t", got, tt.wants)
			}
		})
	}
}

func TestCompleteContentEdgeCases(t *testing.T) {
	tests := []struct {
		name string
		body string
		want string
	}{
		{name: "null content", body: `{"choices":[{"message":{"content":null}}]}`, want: ""},
		{name: "no choices", body: `{"choices":[]}`, want: ""},
		{name: "whitespace trimmed", body: `{"choices":[{"message":{"content":"  spaced  \n"}}]}`, want: "spaced"},
		{name: "unicode untouched", body: `{"choices":[{"message":{"content":"नमस्ते"}}]}`, want: "नमस्ते"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, _ := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
				writeJSON(w, http.StatusOK, tt.body)
			})

			result, err := client.Complete(context.Background(), Request{Prompt: "hello"})
			if err != nil {
				t.Fatalf("Complete() error = %v", err)
			}
			if result.Content != tt.want {
				t.Errorf("Content = %q, want %q", result.Content, tt.want)
			}
		})
	}
}

func TestCompleteInvalidResponse(t *testing.T) {
	client, _ := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, "not json")
	})

	if _, err := client.Complete(context.Background(), Request{Prompt: "hello"}); err == nil {
		t.Fatal("Complete() error = nil, want JSON decode error")
	}
}

func TestCompleteOmitsUnsetFields(t *testing.T) {
	client, rec := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, `{"choices":[{"message":{"content":"ok"}}]}`)
	})

	if _, err := client.Complete(context.Background(), Request{Prompt: "hello"}); err != nil {
		t.Fatalf("Complete() error = %v", err)
	}

	body := decodeBody(t, rec.all()[0].Body)
	for _, key := range []string{"temperature", "reasoning_effort"} {
		if _, ok := body[key]; ok {
			t.Errorf("body has %q, want it omitted", key)
		}
	}
}

func TestCompleteSendsReasoningEffort(t *testing.T) {
	client, rec := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, `{"choices":[{"message":{"content":"ok"}}]}`)
	})

	if _, err := client.Complete(context.Background(), Request{Prompt: "hello", ReasoningEffort: "low"}); err != nil {
		t.Fatalf("Complete() error = %v", err)
	}

	if got := decodeBody(t, rec.all()[0].Body)["reasoning_effort"]; got != "low" {
		t.Errorf("reasoning_effort = %v, want low", got)
	}
}
