package plivoagent

import "github.com/plivo/plivo-agentstack-go/internal/transport"

// Error type aliases — these are identical types (not wrappers), so
// errors.As works seamlessly across package boundaries.

// PlivoError is the base error type for all API errors.
type PlivoError = transport.PlivoError

// AuthenticationError represents a 401 response.
type AuthenticationError = transport.AuthenticationError

// ForbiddenError represents a 403 response.
type ForbiddenError = transport.ForbiddenError

// ValidationError represents a 400 response.
type ValidationError = transport.ValidationError

// NotFoundError represents a 404 response.
type NotFoundError = transport.NotFoundError

// RateLimitError represents a 429 response.
type RateLimitError = transport.RateLimitError

// ServerError represents a 5xx response.
type ServerError = transport.ServerError

// WebSocketError represents a WebSocket connection or protocol error.
type WebSocketError = transport.WebSocketError
