package ai

import (
	"bytes"
	"context"
	cryptorand "crypto/rand"
	"encoding/hex"
	"encoding/json"
	"io"
	mrand "math/rand/v2"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const (
	defaultTimeout    = 10 * time.Minute
	defaultMaxRetries = 2
	defaultRetryBase  = 500 * time.Millisecond
	defaultRetryMax   = 8 * time.Second
	errorBodyLimit    = 1 << 20
)

// Client talks to an OpenAI-compatible endpoint.
type Client struct {
	BaseURL   string
	APIKey    string
	Model     string
	SessionID string
	HTTP      *http.Client

	maxRetries int
	retryBase  time.Duration
	retryMax   time.Duration
	sleep      func(context.Context, time.Duration) error
}

// NewClient builds a client from cfg. The session id is created once per
// client (i.e. once per process) and reused across retries, matching the JS
// CLI's defaultHeaders().
func NewClient(cfg Config) *Client {
	apiKey := cfg.APIKey
	if apiKey == "" {
		apiKey = DefaultAPIKey
	}

	return &Client{
		BaseURL:    cfg.BaseURL,
		APIKey:     apiKey,
		Model:      cfg.Model,
		SessionID:  NewSessionID(),
		HTTP:       &http.Client{Timeout: defaultTimeout},
		maxRetries: defaultMaxRetries,
		retryBase:  defaultRetryBase,
		retryMax:   defaultRetryMax,
		sleep:      sleepContext,
	}
}

// NewSessionID returns "ses_" plus 32 lowercase hex characters.
func NewSessionID() string {
	var buf [16]byte
	// crypto/rand.Read never fails; it panics or fills buf.
	_, _ = cryptorand.Read(buf[:])
	return "ses_" + hex.EncodeToString(buf[:])
}

// endpoint joins the base URL and a path the way openai-node does: all
// trailing slashes are trimmed and no version prefix is injected.
func endpoint(baseURL, path string) string {
	return strings.TrimRight(baseURL, "/") + path
}

// do sends the request, retrying transient failures like the JS SDK: two
// retries on 408/409/429/5xx and connection errors, never on other 4xx.
func (c *Client) do(ctx context.Context, method, path string, payload any) (*http.Response, error) {
	var body []byte
	if payload != nil {
		encoded, err := json.Marshal(payload)
		if err != nil {
			return nil, err
		}
		body = encoded
	}

	target := endpoint(c.BaseURL, path)

	for attempt := 0; ; attempt++ {
		req, err := http.NewRequestWithContext(ctx, method, target, bytes.NewReader(body))
		if err != nil {
			return nil, err
		}
		req.Header.Set("authorization", "Bearer "+c.APIKey)
		req.Header.Set("x-opencode-session", c.SessionID)
		if method == http.MethodPost {
			req.Header.Set("content-type", "application/json")
		}

		resp, err := c.HTTP.Do(req)
		if err != nil {
			if ctxErr := ctx.Err(); ctxErr != nil {
				return nil, ctxErr
			}
			if attempt >= c.maxRetries {
				return nil, err
			}
			if sleepErr := c.sleep(ctx, c.backoff(attempt)); sleepErr != nil {
				return nil, sleepErr
			}
			continue
		}

		if resp.StatusCode >= http.StatusOK && resp.StatusCode < http.StatusMultipleChoices {
			return resp, nil
		}

		apiErr := readAPIError(resp)
		if !shouldRetry(resp) || attempt >= c.maxRetries {
			return nil, apiErr
		}
		if sleepErr := c.sleep(ctx, c.retryDelay(resp, attempt)); sleepErr != nil {
			return nil, sleepErr
		}
	}
}

// backoff returns the exponential delay for attempt, capped at retryMax and
// jittered down to half.
func (c *Client) backoff(attempt int) time.Duration {
	base := c.retryBase
	if base <= 0 {
		base = defaultRetryBase
	}
	maxDelay := c.retryMax
	if maxDelay <= 0 {
		maxDelay = defaultRetryMax
	}

	delay := base << attempt
	if delay <= 0 || delay > maxDelay {
		delay = maxDelay
	}

	half := delay / 2
	if half <= 0 {
		return delay
	}
	return half + time.Duration(mrand.Int64N(int64(half)+1))
}

// retryDelay honors retry-after-ms then retry-after, falling back to backoff.
func (c *Client) retryDelay(resp *http.Response, attempt int) time.Duration {
	if raw := resp.Header.Get("retry-after-ms"); raw != "" {
		if ms, err := strconv.ParseFloat(raw, 64); err == nil && ms > 0 {
			return milliseconds(ms)
		}
	}

	if raw := resp.Header.Get("retry-after"); raw != "" {
		if seconds, err := strconv.ParseFloat(raw, 64); err == nil && seconds > 0 {
			return milliseconds(seconds * 1000)
		}
		if when, err := http.ParseTime(raw); err == nil {
			if delay := time.Until(when); delay > 0 {
				return delay
			}
		}
	}

	return c.backoff(attempt)
}

func milliseconds(ms float64) time.Duration {
	return time.Duration(ms * float64(time.Millisecond))
}

func sleepContext(ctx context.Context, delay time.Duration) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	timer := time.NewTimer(delay)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

// readAPIError consumes and closes the response body.
func readAPIError(resp *http.Response) *APIError {
	defer func() { _ = resp.Body.Close() }()

	apiErr := &APIError{StatusCode: resp.StatusCode}
	data, err := io.ReadAll(io.LimitReader(resp.Body, errorBodyLimit))
	if err != nil {
		apiErr.Message = http.StatusText(resp.StatusCode)
		return apiErr
	}

	var payload struct {
		Error struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if json.Unmarshal(data, &payload) == nil && payload.Error.Message != "" {
		apiErr.Message = payload.Error.Message
	} else if text := strings.TrimSpace(string(data)); text != "" {
		apiErr.Message = text
	} else if text := http.StatusText(resp.StatusCode); text != "" {
		apiErr.Message = text
	} else {
		apiErr.Message = "unknown error"
	}

	return apiErr
}
