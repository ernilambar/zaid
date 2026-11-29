package ai

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"
)

func sseServer(t *testing.T, data []byte, chunkSize int) (*Client, *recorder) {
	t.Helper()

	return newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("content-type", "text/event-stream")
		flusher, _ := w.(http.Flusher)

		for offset := 0; offset < len(data); offset += chunkSize {
			end := min(offset+chunkSize, len(data))
			if _, err := w.Write(data[offset:end]); err != nil {
				return
			}
			if flusher != nil {
				flusher.Flush()
			}
		}
	})
}

func collectDeltas(t *testing.T, client *Client, req Request) (string, int, error) {
	t.Helper()

	var deltas []string
	err := client.Stream(context.Background(), req, func(delta string) error {
		deltas = append(deltas, delta)
		return nil
	})

	return strings.Join(deltas, ""), len(deltas), err
}

func TestStreamFixture(t *testing.T) {
	client, rec := sseServer(t, readFixture(t, "stream.sse"), 16)

	content, deltas, err := collectDeltas(t, client, Request{System: "Be terse.", Prompt: "hello", Temperature: temp(0.3)})
	if err != nil {
		t.Fatalf("Stream() error = %v", err)
	}

	want := "Mock reply: <b>bold</b> & \"quoted\" — नमस्ते"
	if content != want {
		t.Errorf("content = %q, want %q", content, want)
	}
	if deltas == 0 {
		t.Error("no deltas were delivered")
	}

	requests := rec.all()
	if len(requests) != 1 {
		t.Fatalf("requests = %d, want 1", len(requests))
	}
	if requests[0].Header.Get("content-type") != "application/json" {
		t.Errorf("content-type = %q, want application/json", requests[0].Header.Get("content-type"))
	}

	body := decodeBody(t, requests[0].Body)
	if body["stream"] != true {
		t.Errorf("stream = %v, want true", body["stream"])
	}
	if body["temperature"] != 0.3 {
		t.Errorf("temperature = %v, want 0.3", body["temperature"])
	}
	if body["model"] != "test-model" {
		t.Errorf("model = %v, want test-model", body["model"])
	}
}

func TestStreamEdgeFixture(t *testing.T) {
	client, _ := sseServer(t, readFixture(t, "stream-edge.sse"), 4)

	content, _, err := collectDeltas(t, client, Request{Prompt: "hello"})
	if err != nil {
		t.Fatalf("Stream() error = %v", err)
	}
	if want := "Edge case ✓"; content != want {
		t.Errorf("content = %q, want %q", content, want)
	}
}

func TestStreamFrameCases(t *testing.T) {
	tests := []struct {
		name string
		data string
		want string
	}{
		{
			name: "crlf and data without space",
			data: "data:{\"choices\":[{\"delta\":{\"role\":\"assistant\"}}]}\r\n\r\n" +
				"data: {\"choices\":[{\"delta\":{\"content\":\"Hi\"}}]}\r\n\r\n" +
				"data: [DONE]\r\n\r\n",
			want: "Hi",
		},
		{
			name: "multi-line data is joined",
			data: "data: {\"choices\":[{\"delta\":\n" +
				"data: {\"content\":\"Hi\"}}]}\n\n" +
				"data: [DONE]\n\n",
			want: "Hi",
		},
		{
			name: "stops at done",
			data: "data: {\"choices\":[{\"delta\":{\"content\":\"one\"}}]}\n\n" +
				"data: [DONE]\n\n" +
				"data: {\"choices\":[{\"delta\":{\"content\":\"two\"}}]}\n\n",
			want: "one",
		},
		{
			name: "comments and empty choices",
			data: ": keep-alive\n\n" +
				"data: {\"choices\":[]}\n\n" +
				"data: {\"choices\":[{\"delta\":{\"reasoning_content\":\"hmm\"}}]}\n\n" +
				"data: {\"choices\":[{\"delta\":{\"content\":\"answer\"}}]}\n\n" +
				"data: [DONE]\n\n",
			want: "answer",
		},
		{
			name: "untrimmed delta",
			data: "data: {\"choices\":[{\"delta\":{\"content\":\"  padded  \"}}]}\n\n" +
				"data: [DONE]\n\n",
			want: "  padded  ",
		},
		{
			name: "eof without trailing blank line",
			data: "data: {\"choices\":[{\"delta\":{\"content\":\"tail\"}}]}",
			want: "tail",
		},
		{
			name: "no content events",
			data: "data: {\"choices\":[{\"delta\":{\"role\":\"assistant\"}}]}\n\n" +
				"data: [DONE]\n\n",
			want: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, _ := sseServer(t, []byte(tt.data), 5)

			content, _, err := collectDeltas(t, client, Request{Prompt: "hello"})
			if err != nil {
				t.Fatalf("Stream() error = %v", err)
			}
			if content != tt.want {
				t.Errorf("content = %q, want %q", content, tt.want)
			}
		})
	}
}

func TestStreamLargeChunk(t *testing.T) {
	big := strings.Repeat("x", 100_000)
	payload, err := json.Marshal(map[string]any{
		"choices": []any{map[string]any{"delta": map[string]any{"content": big}}},
	})
	if err != nil {
		t.Fatalf("marshal chunk: %v", err)
	}
	data := "data: " + string(payload) + "\n\ndata: [DONE]\n\n"

	client, _ := sseServer(t, []byte(data), 4096)

	content, _, err := collectDeltas(t, client, Request{Prompt: "hello"})
	if err != nil {
		t.Fatalf("Stream() error = %v", err)
	}
	if len(content) != len(big) {
		t.Errorf("content length = %d, want %d", len(content), len(big))
	}
}

func TestStreamMalformedChunk(t *testing.T) {
	data := "data: {\"choices\":[{\"delta\":{\"content\":\"before\"}}]}\n\n" +
		"data: {oops}\n\n"
	client, _ := sseServer(t, []byte(data), 7)

	content, _, err := collectDeltas(t, client, Request{Prompt: "hello"})
	if err == nil || !strings.Contains(err.Error(), "invalid stream chunk") {
		t.Fatalf("Stream() error = %v, want invalid stream chunk", err)
	}
	if content != "before" {
		t.Errorf("content = %q, want delivered deltas before the error", content)
	}
}

func TestStreamDeltaError(t *testing.T) {
	client, _ := sseServer(t, readFixture(t, "stream.sse"), 16)

	wantErr := errors.New("write failed")
	err := client.Stream(context.Background(), Request{Prompt: "hello"}, func(string) error {
		return wantErr
	})
	if !errors.Is(err, wantErr) {
		t.Fatalf("Stream() error = %v, want %v", err, wantErr)
	}
}

func TestStreamUnauthorized(t *testing.T) {
	client, rec := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusUnauthorized, `{"error":{"message":"Invalid API key"}}`)
	})

	err := client.Stream(context.Background(), Request{Prompt: "hello"}, func(string) error { return nil })

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("Stream() error = %v, want *APIError", err)
	}
	if want := "401 Invalid API key"; err.Error() != want {
		t.Errorf("error = %q, want %q", err, want)
	}
	if got := len(rec.all()); got != 1 {
		t.Errorf("attempts = %d, want 1", got)
	}
}
