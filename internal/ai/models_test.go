package ai

import (
	"context"
	"net/http"
	"testing"
)

func TestModels(t *testing.T) {
	client, rec := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, string(readFixture(t, "models.json")))
	})
	client.BaseURL += "/v1"

	ids, err := client.Models(context.Background())
	if err != nil {
		t.Fatalf("Models() error = %v", err)
	}

	if len(ids) != 3 || ids[0] != "model-alpha" || ids[1] != "model-beta" || ids[2] != "test-model" {
		t.Errorf("Models() = %v, want [model-alpha model-beta test-model]", ids)
	}

	requests := rec.all()
	if len(requests) != 1 {
		t.Fatalf("requests = %d, want 1", len(requests))
	}

	got := requests[0]
	if got.Method != http.MethodGet {
		t.Errorf("method = %q, want GET", got.Method)
	}
	if got.Path != "/v1/models" {
		t.Errorf("path = %q, want /v1/models", got.Path)
	}
	if auth := got.Header.Get("authorization"); auth != "Bearer test-key" {
		t.Errorf("authorization = %q, want Bearer test-key", auth)
	}
	if contentType := got.Header.Get("content-type"); contentType != "" {
		t.Errorf("content-type = %q, want empty for GET", contentType)
	}
	if session := got.Header.Get("x-opencode-session"); !sessionPattern.MatchString(session) {
		t.Errorf("x-opencode-session = %q, want ses_<32 lowercase hex>", session)
	}
	if len(got.Body) != 0 {
		t.Errorf("body = %q, want empty", got.Body)
	}
}

func TestModelsEmpty(t *testing.T) {
	client, _ := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, `{"object":"list","data":[]}`)
	})

	ids, err := client.Models(context.Background())
	if err != nil {
		t.Fatalf("Models() error = %v", err)
	}
	if ids == nil {
		t.Fatal("Models() = nil, want empty slice (JSON must emit [])")
	}
	if len(ids) != 0 {
		t.Errorf("Models() = %v, want empty", ids)
	}
}

func TestModelsErrors(t *testing.T) {
	t.Run("http error", func(t *testing.T) {
		client, _ := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
			writeJSON(w, http.StatusUnauthorized, `{"error":{"message":"Invalid API key"}}`)
		})

		_, err := client.Models(context.Background())
		if err == nil || err.Error() != "401 Invalid API key" {
			t.Fatalf("Models() error = %v, want 401 Invalid API key", err)
		}
	})

	t.Run("invalid json", func(t *testing.T) {
		client, _ := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
			writeJSON(w, http.StatusOK, "not json")
		})

		if _, err := client.Models(context.Background()); err == nil {
			t.Fatal("Models() error = nil, want JSON decode error")
		}
	})
}
