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

// shouldRetry decides whether a response is retried: x-should-retry wins, then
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

// Message returns the first non-empty message in err's unwrap chain.
func Message(err error) string {
	for current := err; current != nil; current = errors.Unwrap(current) {
		if message := current.Error(); message != "" {
			return message
		}
	}

	return "Unknown error"
}
