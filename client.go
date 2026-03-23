package plivoagent

import (
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/plivo/plivo-agentstack-go/agent"
	"github.com/plivo/plivo-agentstack-go/call"
	"github.com/plivo/plivo-agentstack-go/internal/transport"
	"github.com/plivo/plivo-agentstack-go/messaging"
	"github.com/plivo/plivo-agentstack-go/number"
	"github.com/plivo/plivo-agentstack-go/phonenumber"
	"github.com/plivo/plivo-agentstack-go/session"
)

// Client is the entry point for the Plivo Agent SDK.
type Client struct {
	Agents       *agent.Service
	Calls        *call.Service
	Numbers      *number.Service
	Sessions     *session.Service
	Messages     *messaging.Service
	PhoneNumbers *phonenumber.Service

	transport *transport.Transport
}

// ClientOption configures the Client.
type ClientOption func(*clientConfig)

type clientConfig struct {
	baseURL    string
	httpClient *http.Client
	timeout    time.Duration
}

// WithBaseURL sets a custom base URL for the API.
func WithBaseURL(url string) ClientOption {
	return func(c *clientConfig) {
		c.baseURL = url
	}
}

// WithHTTPClient sets a custom HTTP client.
func WithHTTPClient(client *http.Client) ClientOption {
	return func(c *clientConfig) {
		c.httpClient = client
	}
}

// WithTimeout sets the HTTP request timeout.
func WithTimeout(timeout time.Duration) ClientOption {
	return func(c *clientConfig) {
		c.timeout = timeout
	}
}

// NewClient creates a new Plivo Agent client.
// If authID or authToken are empty, falls back to PLIVO_AUTH_ID and
// PLIVO_AUTH_TOKEN environment variables.
func NewClient(authID, authToken string, options ...ClientOption) *Client {
	if authID == "" {
		authID = os.Getenv("PLIVO_AUTH_ID")
	}
	if authToken == "" {
		authToken = os.Getenv("PLIVO_AUTH_TOKEN")
	}

	cfg := &clientConfig{}
	for _, opt := range options {
		opt(cfg)
	}

	var transportOpts []transport.Option
	if cfg.baseURL != "" {
		transportOpts = append(transportOpts, transport.WithBaseURL(cfg.baseURL))
	}
	if cfg.httpClient != nil {
		transportOpts = append(transportOpts, transport.WithHTTPClient(cfg.httpClient))
	}
	if cfg.timeout > 0 {
		transportOpts = append(transportOpts, transport.WithTimeout(cfg.timeout))
	}

	t := transport.New(authID, authToken, transportOpts...)
	prefix := fmt.Sprintf("/v1/Account/%s", authID)

	return &Client{
		Agents:       agent.NewService(t, prefix),
		Calls:        call.NewService(t, prefix),
		Numbers:      number.NewService(t, prefix),
		Sessions:     session.NewService(t, prefix),
		Messages:     messaging.NewService(t, prefix),
		PhoneNumbers: phonenumber.NewService(t, prefix),
		transport:    t,
	}
}
