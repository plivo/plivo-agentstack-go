package plivoagent

import (
	"errors"
	"testing"
)

func TestPlivoErrorHasStatusAndMessage(t *testing.T) {
	err := &PlivoError{
		StatusCode: 400,
		ApiID:      "api-123",
		Message:    "Bad request",
	}
	if err.StatusCode != 400 {
		t.Errorf("expected StatusCode 400, got %d", err.StatusCode)
	}
	if err.Message != "Bad request" {
		t.Errorf("expected message 'Bad request', got %s", err.Message)
	}
	if err.ApiID != "api-123" {
		t.Errorf("expected ApiID 'api-123', got %s", err.ApiID)
	}
	// Error() string should contain all parts
	errStr := err.Error()
	if errStr == "" {
		t.Error("expected non-empty error string")
	}
}

func TestRateLimitErrorHasRetryAfter(t *testing.T) {
	err := &RateLimitError{
		PlivoError: PlivoError{
			StatusCode: 429,
			Message:    "Too many requests",
		},
		RetryAfter: 5.0,
	}
	if err.StatusCode != 429 {
		t.Errorf("expected StatusCode 429, got %d", err.StatusCode)
	}
	if err.RetryAfter != 5.0 {
		t.Errorf("expected RetryAfter 5.0, got %f", err.RetryAfter)
	}
	if err.Message != "Too many requests" {
		t.Errorf("expected message 'Too many requests', got %s", err.Message)
	}
}

// extractPlivoError is a helper to extract the embedded PlivoError from any error type.
func extractPlivoError(err error) (PlivoError, bool) {
	switch e := err.(type) {
	case *AuthenticationError:
		return e.PlivoError, true
	case *ForbiddenError:
		return e.PlivoError, true
	case *ValidationError:
		return e.PlivoError, true
	case *NotFoundError:
		return e.PlivoError, true
	case *RateLimitError:
		return e.PlivoError, true
	case *ServerError:
		return e.PlivoError, true
	case *WebSocketError:
		return e.PlivoError, true
	case *PlivoError:
		return *e, true
	default:
		return PlivoError{}, false
	}
}

func TestErrorHierarchy(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		statusCode int
		message    string
	}{
		{
			name:       "AuthenticationError",
			err:        &AuthenticationError{PlivoError: PlivoError{StatusCode: 401, Message: "Invalid credentials"}},
			statusCode: 401,
			message:    "Invalid credentials",
		},
		{
			name:       "ForbiddenError",
			err:        &ForbiddenError{PlivoError: PlivoError{StatusCode: 403, Message: "Forbidden"}},
			statusCode: 403,
			message:    "Forbidden",
		},
		{
			name:       "ValidationError",
			err:        &ValidationError{PlivoError: PlivoError{StatusCode: 400, Message: "Bad field"}},
			statusCode: 400,
			message:    "Bad field",
		},
		{
			name:       "NotFoundError",
			err:        &NotFoundError{PlivoError: PlivoError{StatusCode: 404, Message: "Not found"}},
			statusCode: 404,
			message:    "Not found",
		},
		{
			name:       "RateLimitError",
			err:        &RateLimitError{PlivoError: PlivoError{StatusCode: 429, Message: "Rate limited"}},
			statusCode: 429,
			message:    "Rate limited",
		},
		{
			name:       "ServerError",
			err:        &ServerError{PlivoError: PlivoError{StatusCode: 500, Message: "Internal error"}},
			statusCode: 500,
			message:    "Internal error",
		},
		{
			name:       "WebSocketError",
			err:        &WebSocketError{PlivoError: PlivoError{StatusCode: 0, Message: "WS closed"}},
			statusCode: 0,
			message:    "WS closed",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if tc.err.Error() == "" {
				t.Error("expected non-empty error string")
			}
			base, ok := extractPlivoError(tc.err)
			if !ok {
				t.Fatalf("could not extract PlivoError from %s", tc.name)
			}
			if base.StatusCode != tc.statusCode {
				t.Errorf("expected StatusCode %d, got %d", tc.statusCode, base.StatusCode)
			}
			if base.Message != tc.message {
				t.Errorf("expected message %q, got %q", tc.message, base.Message)
			}
		})
	}
}

func TestErrorsAs(t *testing.T) {
	t.Run("AuthenticationError", func(t *testing.T) {
		var err error = &AuthenticationError{PlivoError: PlivoError{StatusCode: 401, Message: "Unauthorized"}}
		var target *AuthenticationError
		if !errors.As(err, &target) {
			t.Fatal("errors.As failed for AuthenticationError")
		}
		if target.StatusCode != 401 {
			t.Errorf("expected 401, got %d", target.StatusCode)
		}
	})

	t.Run("ForbiddenError", func(t *testing.T) {
		var err error = &ForbiddenError{PlivoError: PlivoError{StatusCode: 403, Message: "Forbidden"}}
		var target *ForbiddenError
		if !errors.As(err, &target) {
			t.Fatal("errors.As failed for ForbiddenError")
		}
		if target.StatusCode != 403 {
			t.Errorf("expected 403, got %d", target.StatusCode)
		}
	})

	t.Run("ValidationError", func(t *testing.T) {
		var err error = &ValidationError{PlivoError: PlivoError{StatusCode: 400, Message: "Invalid"}}
		var target *ValidationError
		if !errors.As(err, &target) {
			t.Fatal("errors.As failed for ValidationError")
		}
		if target.StatusCode != 400 {
			t.Errorf("expected 400, got %d", target.StatusCode)
		}
	})

	t.Run("NotFoundError", func(t *testing.T) {
		var err error = &NotFoundError{PlivoError: PlivoError{StatusCode: 404, Message: "Missing"}}
		var target *NotFoundError
		if !errors.As(err, &target) {
			t.Fatal("errors.As failed for NotFoundError")
		}
		if target.StatusCode != 404 {
			t.Errorf("expected 404, got %d", target.StatusCode)
		}
	})

	t.Run("RateLimitError", func(t *testing.T) {
		var err error = &RateLimitError{
			PlivoError: PlivoError{StatusCode: 429, Message: "Throttled"},
			RetryAfter: 3.5,
		}
		var target *RateLimitError
		if !errors.As(err, &target) {
			t.Fatal("errors.As failed for RateLimitError")
		}
		if target.StatusCode != 429 {
			t.Errorf("expected 429, got %d", target.StatusCode)
		}
		if target.RetryAfter != 3.5 {
			t.Errorf("expected RetryAfter 3.5, got %f", target.RetryAfter)
		}
	})

	t.Run("ServerError", func(t *testing.T) {
		var err error = &ServerError{PlivoError: PlivoError{StatusCode: 502, Message: "Bad gateway"}}
		var target *ServerError
		if !errors.As(err, &target) {
			t.Fatal("errors.As failed for ServerError")
		}
		if target.StatusCode != 502 {
			t.Errorf("expected 502, got %d", target.StatusCode)
		}
	})

	t.Run("WebSocketError", func(t *testing.T) {
		var err error = &WebSocketError{PlivoError: PlivoError{StatusCode: 0, Message: "Connection lost"}}
		var target *WebSocketError
		if !errors.As(err, &target) {
			t.Fatal("errors.As failed for WebSocketError")
		}
		if target.Message != "Connection lost" {
			t.Errorf("expected 'Connection lost', got %s", target.Message)
		}
	})
}
