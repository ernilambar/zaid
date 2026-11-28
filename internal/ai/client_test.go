package ai

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"regexp"
	"strings"
	"testing"
	"time"
)

var sessionPattern = regexp.MustCompile(`^ses_[0-9a-f]{32}$`)

func TestEndpointJoin(t *testing.T) {
	tests := []struct {
		base string
		want string
	}{
		{"http://127.0.0.1:8080", "http://127.0.0.1:8080/chat/completions"},
		{"http://127.0.0.1:8080/", "http://127.0.0.1:8080/chat/completions"},
		{"http://127.0.0.1:8080/v1", "http://127.0.0.1:8080/v1/chat/completions"},
		{"http://127.0.0.1:8080/v1/", "http://127.0.0.1:8080/v1/chat/completions"},
	}

	for _, tt := range tests {
		if got := endpoint(tt.base, "/chat/completions"); got != tt.want {
			t.Errorf("endpoint(%q) = %q, want %q", tt.base, got, tt.want)
		}
	}
}

func TestNewSessionID(t *testing.T) {
	first := NewSessionID()
	second := NewSessionID()

	if !sessionPattern.MatchString(first) {
		t.Errorf("NewSessionID() = %q, want ses_<32 lowercase hex>", first)
	}
	if first == second {
		t.Errorf("NewSessionID() returned the same id twice: %q", first)
	}
}

func TestRequestHeadersAndURLJoin(t *testing.T) {
	client, rec := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, `{"choices":[{"message":{"content":"ok"}}]}`)
	})
	client.BaseURL += "/v1/"

	if _, err := client.Complete(context.Background(), Request{Prompt: "hello", Temperature: 0.3}); err != nil {
		t.Fatalf("Complete() error = %v", err)
	}

	requests := rec.all()
	if len(requests) != 1 {
		t.Fatalf("requests = %d, want 1", len(requests))
	}

	got := requests[0]
	if got.Method != http.MethodPost {
		t.Errorf("method = %q, want POST", got.Method)
	}
	if got.Path != "/v1/chat/completions" {
		t.Errorf("path = %q, want /v1/chat/completions", got.Path)
	}
	if auth := got.Header.Get("authorization"); auth != "Bearer test-key" {
		t.Errorf("authorization = %q, want Bearer test-key", auth)
	}
	if contentType := got.Header.Get("content-type"); contentType != "application/json" {
		t.Errorf("content-type = %q, want application/json", contentType)
	}
	if session := got.Header.Get("x-opencode-session"); !sessionPattern.MatchString(session) {
		t.Errorf("x-opencode-session = %q, want ses_<32 lowercase hex>", session)
	}
}

func TestClientDefaultsAPIKey(t *testing.T) {
	client := NewClient(Config{BaseURL: "http://example.test"})
	if client.APIKey != DefaultAPIKey {
		t.Errorf("APIKey = %q, want %q", client.APIKey, DefaultAPIKey)
	}
}

func TestRetryPolicy(t *testing.T) {
	tests := []struct {
		name         string
		status       int
		header       http.Header
		wantAttempts int
	}{
		{name: "server error", status: http.StatusInternalServerError, wantAttempts: 3},
		{name: "bad gateway", status: http.StatusBadGateway, wantAttempts: 3},
		{name: "request timeout", status: http.StatusRequestTimeout, wantAttempts: 3},
		{name: "conflict", status: http.StatusConflict, wantAttempts: 3},
		{name: "rate limited", status: http.StatusTooManyRequests, wantAttempts: 3},
		{name: "unauthorized", status: http.StatusUnauthorized, wantAttempts: 1},
		{name: "not found", status: http.StatusNotFound, wantAttempts: 1},
		{name: "bad request", status: http.StatusBadRequest, wantAttempts: 1},
		{
			name:         "server error with retry disabled",
			status:       http.StatusInternalServerError,
			header:       http.Header{"X-Should-Retry": {"false"}},
			wantAttempts: 1,
		},
		{
			name:         "bad request with retry forced",
			status:       http.StatusBadRequest,
			header:       http.Header{"X-Should-Retry": {"true"}},
			wantAttempts: 3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, rec := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
				for name, values := range tt.header {
					w.Header()[name] = values
				}
				w.Header().Set("Retry-After-Ms", "1")
				writeJSON(w, tt.status, `{"error":{"message":"boom"}}`)
			})

			_, err := client.Complete(context.Background(), Request{Prompt: "hello"})

			var apiErr *APIError
			if !errors.As(err, &apiErr) {
				t.Fatalf("Complete() error = %v, want *APIError", err)
			}
			if apiErr.StatusCode != tt.status {
				t.Errorf("status = %d, want %d", apiErr.StatusCode, tt.status)
			}
			if got := err.Error(); got != fmt.Sprintf("%d boom", tt.status) {
				t.Errorf("error = %q, want %q", got, fmt.Sprintf("%d boom", tt.status))
			}
			if got := len(rec.all()); got != tt.wantAttempts {
				t.Errorf("attempts = %d, want %d", got, tt.wantAttempts)
			}
		})
	}
}

func TestRetriesReuseSessionID(t *testing.T) {
	client, rec := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Retry-After-Ms", "1")
		writeJSON(w, http.StatusInternalServerError, `{"error":{"message":"boom"}}`)
	})

	_, err := client.Complete(context.Background(), Request{Prompt: "hello"})
	if err == nil {
		t.Fatal("Complete() error = nil, want failure")
	}

	requests := rec.all()
	if len(requests) != 3 {
		t.Fatalf("attempts = %d, want 3", len(requests))
	}

	session := requests[0].Header.Get("x-opencode-session")
	for _, request := range requests[1:] {
		if got := request.Header.Get("x-opencode-session"); got != session {
			t.Errorf("retry session = %q, want %q", got, session)
		}
	}

	other := NewClient(Config{BaseURL: client.BaseURL})
	if other.SessionID == client.SessionID {
		t.Error("two clients share a session id")
	}
}

func TestAPIErrorBodies(t *testing.T) {
	tests := []struct {
		name       string
		status     int
		body       string
		header     http.Header
		wantDetail string
	}{
		{
			name:       "json error message",
			status:     http.StatusUnauthorized,
			body:       `{"error":{"message":"Invalid API key","type":"mock_error"}}`,
			wantDetail: "Invalid API key",
		},
		{
			name:       "plain text body",
			status:     http.StatusBadGateway,
			body:       "upstream is down\n",
			wantDetail: "upstream is down",
		},
		{
			name:       "empty body",
			status:     http.StatusBadGateway,
			wantDetail: http.StatusText(http.StatusBadGateway),
		},
		{
			name:       "non-json error object",
			status:     http.StatusBadGateway,
			header:     http.Header{"Content-Type": {"text/plain"}},
			body:       `{"error":"plain"}`,
			wantDetail: `{"error":"plain"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, _ := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
				for name, values := range tt.header {
					w.Header()[name] = values
				}
				w.Header().Set("Retry-After-Ms", "1")
				w.WriteHeader(tt.status)
				_, _ = io.WriteString(w, tt.body)
			})

			_, err := client.Complete(context.Background(), Request{Prompt: "hello"})

			want := fmt.Sprintf("%d %s", tt.status, tt.wantDetail)
			if err == nil || err.Error() != want {
				t.Fatalf("Complete() error = %v, want %q", err, want)
			}
		})
	}
}

func TestRetryDelay(t *testing.T) {
	client := &Client{retryBase: time.Second, retryMax: 8 * time.Second}

	t.Run("retry-after-ms", func(t *testing.T) {
		resp := &http.Response{Header: http.Header{"Retry-After-Ms": {"250"}}}
		if got := client.retryDelay(resp, 0); got != 250*time.Millisecond {
			t.Errorf("retryDelay() = %v, want 250ms", got)
		}
	})

	t.Run("retry-after seconds", func(t *testing.T) {
		resp := &http.Response{Header: http.Header{"Retry-After": {"2"}}}
		if got := client.retryDelay(resp, 0); got != 2*time.Second {
			t.Errorf("retryDelay() = %v, want 2s", got)
		}
	})

	t.Run("retry-after http date", func(t *testing.T) {
		resp := &http.Response{Header: http.Header{
			"Retry-After": {time.Now().Add(5 * time.Second).UTC().Format(http.TimeFormat)},
		}}
		got := client.retryDelay(resp, 0)
		if got <= 0 || got > 5*time.Second {
			t.Errorf("retryDelay() = %v, want (0, 5s]", got)
		}
	})

	t.Run("invalid retry-after falls back to backoff", func(t *testing.T) {
		resp := &http.Response{Header: http.Header{"Retry-After": {"soon"}}}
		got := client.retryDelay(resp, 0)
		if got < 500*time.Millisecond || got > time.Second {
			t.Errorf("retryDelay() = %v, want within [500ms, 1s]", got)
		}
	})
}

func TestBackoff(t *testing.T) {
	client := &Client{retryBase: 500 * time.Millisecond, retryMax: 8 * time.Second}

	for attempt := range 6 {
		delay := client.backoff(attempt)
		ceiling := min(500*time.Millisecond<<attempt, 8*time.Second)
		if delay < ceiling/2 || delay > ceiling {
			t.Errorf("backoff(%d) = %v, want within [%v, %v]", attempt, delay, ceiling/2, ceiling)
		}
	}

	t.Run("defaults when unset", func(t *testing.T) {
		bare := &Client{}
		if got := bare.backoff(2); got <= 0 || got > defaultRetryMax {
			t.Errorf("backoff(2) = %v, want (0, %v]", got, defaultRetryMax)
		}
	})
}

func TestConnectionRefused(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	addr := listener.Addr().String()
	if err := listener.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}

	client := NewClient(Config{BaseURL: "http://" + addr, APIKey: "test-key"})
	client.retryBase = time.Millisecond
	client.retryMax = 2 * time.Millisecond

	_, err = client.Complete(context.Background(), Request{Prompt: "hello"})
	if err == nil {
		t.Fatal("Complete() error = nil, want connection error")
	}
	if message := Message(err); message == "" || message == "Unknown error" {
		t.Errorf("Message(%v) = %q, want transport detail", err, message)
	}
}

func TestContextCancellation(t *testing.T) {
	t.Run("during request", func(t *testing.T) {
		client, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			select {
			case <-r.Context().Done():
			case <-time.After(5 * time.Second):
			}
		})

		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
		defer cancel()

		_, err := client.Complete(ctx, Request{Prompt: "hello"})
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("Complete() error = %v, want context.DeadlineExceeded", err)
		}
	})

	t.Run("during backoff", func(t *testing.T) {
		client, rec := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
			writeJSON(w, http.StatusInternalServerError, `{"error":{"message":"boom"}}`)
		})
		client.retryBase = time.Minute
		client.retryMax = time.Minute

		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
		defer cancel()

		_, err := client.Complete(ctx, Request{Prompt: "hello"})
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("Complete() error = %v, want context.DeadlineExceeded", err)
		}
		if got := len(rec.all()); got != 1 {
			t.Errorf("attempts = %d, want 1", got)
		}
	})
}

func TestMessage(t *testing.T) {
	placeholder := "fetch failed"
	wrapped := &testWrapError{message: placeholder, err: errors.New("dial tcp: refused")}

	tests := []struct {
		name string
		err  error
		want string
	}{
		{name: "nil", want: "Unknown error"},
		{name: "plain", err: errors.New("boom"), want: "boom"},
		{name: "api error", err: &APIError{StatusCode: 401, Message: "Invalid API key"}, want: "401 Invalid API key"},
		{name: "skips placeholder cause", err: wrapped, want: "dial tcp: refused"},
		{name: "placeholder only", err: errors.New("Connection error."), want: "Connection error."},
		{name: "empty message", err: &testWrapError{message: "", err: errors.New("inner")}, want: "inner"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Message(tt.err); got != tt.want {
				t.Errorf("Message(%v) = %q, want %q", tt.err, got, tt.want)
			}
		})
	}
}

type testWrapError struct {
	message string
	err     error
}

func (e *testWrapError) Error() string { return e.message }
func (e *testWrapError) Unwrap() error { return e.err }

func TestReadAPIErrorBodyFailure(t *testing.T) {
	resp := &http.Response{
		StatusCode: http.StatusServiceUnavailable,
		Header:     http.Header{},
		Body:       io.NopCloser(errorReader{}),
	}

	apiErr := readAPIError(resp)
	if got, want := apiErr.Error(), "503 Service Unavailable"; got != want {
		t.Errorf("readAPIError() = %q, want %q", got, want)
	}
}

type errorReader struct{}

func (errorReader) Read([]byte) (int, error) { return 0, errors.New("read failure") }

func TestErrorMessagePrefixFree(t *testing.T) {
	// The "failed to reach the endpoint: " prefix belongs to the CLI layer.
	err := &APIError{StatusCode: 500, Message: "Upstream exploded"}
	if strings.Contains(err.Error(), "failed to reach") {
		t.Errorf("error = %q, want no CLI prefix", err.Error())
	}
}
