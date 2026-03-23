package transport

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"strconv"
	"time"

	"github.com/google/go-querystring/query"
)

const (
	DefaultBaseURL       = "https://api.plivo.com"
	defaultTimeout       = 30 * time.Second
	defaultMaxRetries    = 3
	defaultBackoffFactor = 0.5
	userAgent            = "plivo-agentstack-go/0.1.0"
)

// PlivoError is the base error type for all API errors.
type PlivoError struct {
	StatusCode int
	ApiID      string
	Message    string
}

func (e *PlivoError) Error() string {
	if e.ApiID != "" {
		return fmt.Sprintf("plivo: %d %s (api_id: %s)", e.StatusCode, e.Message, e.ApiID)
	}
	return fmt.Sprintf("plivo: %d %s", e.StatusCode, e.Message)
}

// AuthenticationError represents a 401 response.
type AuthenticationError struct {
	PlivoError
}

// ForbiddenError represents a 403 response.
type ForbiddenError struct {
	PlivoError
}

// ValidationError represents a 400 response.
type ValidationError struct {
	PlivoError
}

// NotFoundError represents a 404 response.
type NotFoundError struct {
	PlivoError
}

// RateLimitError represents a 429 response.
type RateLimitError struct {
	PlivoError
	RetryAfter float64
}

// ServerError represents a 5xx response.
type ServerError struct {
	PlivoError
}

// WebSocketError represents a WebSocket connection or protocol error.
type WebSocketError struct {
	PlivoError
}

// errorResponse is the standard error JSON from the API.
type errorResponse struct {
	ApiID   string `json:"api_id"`
	Error   string `json:"error"`
	Message string `json:"message"`
}

// Transport handles HTTP communication with the Plivo API.
type Transport struct {
	AuthID        string
	AuthToken     string
	BaseURL       string
	HTTPClient    *http.Client
	MaxRetries    int
	BackoffFactor float64
}

// Option configures a Transport.
type Option func(*Transport)

// WithBaseURL sets a custom base URL.
func WithBaseURL(url string) Option {
	return func(t *Transport) {
		t.BaseURL = url
	}
}

// WithHTTPClient sets a custom HTTP client.
func WithHTTPClient(client *http.Client) Option {
	return func(t *Transport) {
		t.HTTPClient = client
	}
}

// WithTimeout sets the HTTP request timeout.
func WithTimeout(timeout time.Duration) Option {
	return func(t *Transport) {
		t.HTTPClient.Timeout = timeout
	}
}

// New creates a new Transport.
func New(authID, authToken string, opts ...Option) *Transport {
	t := &Transport{
		AuthID:    authID,
		AuthToken: authToken,
		BaseURL:   DefaultBaseURL,
		HTTPClient: &http.Client{
			Timeout: defaultTimeout,
		},
		MaxRetries:    defaultMaxRetries,
		BackoffFactor: defaultBackoffFactor,
	}
	for _, opt := range opts {
		opt(t)
	}
	return t
}

// Request performs an HTTP request with retry logic.
func (t *Transport) Request(method, path string, body interface{}, result interface{}) error {
	var lastErr error

	for attempt := 0; attempt <= t.MaxRetries; attempt++ {
		err := t.doRequest(method, path, body, result)
		if err == nil {
			return nil
		}

		switch e := err.(type) {
		case *RateLimitError:
			lastErr = e
			wait := e.RetryAfter
			if wait <= 0 {
				wait = t.BackoffFactor * math.Pow(2, float64(attempt))
			}
			time.Sleep(time.Duration(wait * float64(time.Second)))
			continue

		case *ServerError:
			lastErr = e
			if attempt < t.MaxRetries {
				wait := t.BackoffFactor * math.Pow(2, float64(attempt))
				time.Sleep(time.Duration(wait * float64(time.Second)))
				continue
			}
			return e

		default:
			return err
		}
	}

	return lastErr
}

func (t *Transport) doRequest(method, path string, body interface{}, result interface{}) error {
	url := t.BaseURL + path

	var bodyReader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("plivo: failed to marshal request body: %w", err)
		}
		bodyReader = bytes.NewReader(data)
	}

	req, err := http.NewRequest(method, url, bodyReader)
	if err != nil {
		return fmt.Errorf("plivo: failed to create request: %w", err)
	}

	req.SetBasicAuth(t.AuthID, t.AuthToken)
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Content-Type", "application/json")

	resp, err := t.HTTPClient.Do(req)
	if err != nil {
		return fmt.Errorf("plivo: request failed: %w", err)
	}
	defer resp.Body.Close()

	return t.processResponse(resp, result)
}

// Get performs an HTTP GET request.
func (t *Transport) Get(path string, queryParams interface{}, result interface{}) error {
	if queryParams != nil {
		v, err := query.Values(queryParams)
		if err != nil {
			return fmt.Errorf("plivo: failed to encode query params: %w", err)
		}
		if encoded := v.Encode(); encoded != "" {
			path = path + "?" + encoded
		}
	}
	return t.Request("GET", path, nil, result)
}

// Post performs an HTTP POST request.
func (t *Transport) Post(path string, body interface{}, result interface{}) error {
	return t.Request("POST", path, body, result)
}

// Patch performs an HTTP PATCH request.
func (t *Transport) Patch(path string, body interface{}, result interface{}) error {
	return t.Request("PATCH", path, body, result)
}

// Delete performs an HTTP DELETE request.
func (t *Transport) Delete(path string) error {
	return t.Request("DELETE", path, nil, nil)
}

func (t *Transport) processResponse(resp *http.Response, result interface{}) error {
	status := resp.StatusCode

	if status == 204 {
		return nil
	}

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("plivo: failed to read response: %w", err)
	}

	if status >= 200 && status < 300 {
		if result != nil && len(respBody) > 0 {
			if err := json.Unmarshal(respBody, result); err != nil {
				return fmt.Errorf("plivo: failed to parse response: %w", err)
			}
		}
		return nil
	}

	// Parse error response
	var errResp errorResponse
	if len(respBody) > 0 {
		_ = json.Unmarshal(respBody, &errResp)
	}

	message := errResp.Error
	if message == "" {
		message = errResp.Message
	}
	if message == "" {
		message = fmt.Sprintf("HTTP %d", status)
	}

	baseErr := PlivoError{
		StatusCode: status,
		ApiID:      errResp.ApiID,
		Message:    message,
	}

	switch {
	case status == 400:
		return &ValidationError{PlivoError: baseErr}
	case status == 401:
		return &AuthenticationError{PlivoError: baseErr}
	case status == 403:
		return &ForbiddenError{PlivoError: baseErr}
	case status == 404:
		return &NotFoundError{PlivoError: baseErr}
	case status == 429:
		retryAfter := 0.0
		if ra := resp.Header.Get("Retry-After"); ra != "" {
			retryAfter, _ = strconv.ParseFloat(ra, 64)
		}
		return &RateLimitError{PlivoError: baseErr, RetryAfter: retryAfter}
	case status >= 500:
		return &ServerError{PlivoError: baseErr}
	default:
		return &baseErr
	}
}
