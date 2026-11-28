package ai

import (
	"errors"
	"net/http"
	"strconv"
)

// APIError is a non-2xx response. Its text is "<status> <message>", e.g.
// "401 Invalid API key".
type APIError struct {
	StatusCode int
	Message    string
}

func (e *APIError) Error() string {
	return strconv.Itoa(e.StatusCode) + " " + e.Message
}

// shouldRetry applies the openai-node policy: x-should-retry wins, then
// 408/409/429, then any 5xx.
func shouldRetry(resp *http.Response) bool {
	switch resp.Header.Get("x-should-retry") {
	case "false":
		return false
	case "true":
		return true
	}

	switch resp.StatusCode {
	case http.StatusRequestTimeout, http.StatusConflict, http.StatusTooManyRequests:
		return true
	}

	return resp.StatusCode >= http.StatusInternalServerError
}

// Message returns the first meaningful message in err's unwrap chain. The JS
// CLI skipped the SDK's transport placeholders ("Connection error.",
// "fetch failed") by walking error.cause; Go callers get the same filter.
func Message(err error) string {
	for current := err; current != nil; current = errors.Unwrap(current) {
		message := current.Error()
		switch message {
		case "", "Connection error.", "fetch failed":
			continue
		}
		return message
	}

	// Mirrors getErrorMessage: a lone placeholder still wins over "Unknown error".
	if err != nil && err.Error() != "" {
		return err.Error()
	}

	return "Unknown error"
}
