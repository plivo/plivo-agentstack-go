package plivoagent

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/plivo/plivo-agentstack-go/agent"
	"github.com/plivo/plivo-agentstack-go/session"
)

func setupTestServer(t *testing.T, handler http.HandlerFunc) (*Client, *httptest.Server) {
	t.Helper()
	server := httptest.NewServer(handler)
	client := NewClient("TESTID", "TESTTOKEN", WithBaseURL(server.URL))
	t.Cleanup(server.Close)
	return client, server
}

func TestNotFoundError(t *testing.T) {
	client, _ := setupTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(404)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"api_id": "err-id",
			"error":  "Agent not found",
		})
	})

	_, err := client.Agents.Get("nonexistent")
	if err == nil {
		t.Fatal("expected error")
	}
	var notFound *NotFoundError
	if !errors.As(err, &notFound) {
		t.Fatalf("expected NotFoundError, got %T: %v", err, err)
	}
	if notFound.StatusCode != 404 {
		t.Errorf("expected status 404, got %d", notFound.StatusCode)
	}
}

func TestAuthenticationError(t *testing.T) {
	client, _ := setupTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(401)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"error": "Invalid credentials",
		})
	})

	_, err := client.Agents.List(agent.ListParams{})
	if err == nil {
		t.Fatal("expected error")
	}
	var authErr *AuthenticationError
	if !errors.As(err, &authErr) {
		t.Fatalf("expected AuthenticationError, got %T: %v", err, err)
	}
}

func TestValidationError(t *testing.T) {
	client, _ := setupTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(400)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"error": "agent_name is required",
		})
	})

	_, err := client.Agents.Create(agent.CreateParams{})
	if err == nil {
		t.Fatal("expected error")
	}
	var valErr *ValidationError
	if !errors.As(err, &valErr) {
		t.Fatalf("expected ValidationError, got %T: %v", err, err)
	}
}

func TestServerError(t *testing.T) {
	attempts := 0
	client, _ := setupTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		attempts++
		w.WriteHeader(500)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"error": "Internal server error",
		})
	})

	// Override backoff for faster tests
	client.transport.BackoffFactor = 0.01

	_, err := client.Agents.Get("uuid-123")
	if err == nil {
		t.Fatal("expected error")
	}
	var srvErr *ServerError
	if !errors.As(err, &srvErr) {
		t.Fatalf("expected ServerError, got %T: %v", err, err)
	}
	// Should have retried (1 initial + 3 retries = 4)
	if attempts != 4 {
		t.Errorf("expected 4 attempts (with retries), got %d", attempts)
	}
}

func TestHTTP204ReturnsNoError(t *testing.T) {
	client, _ := setupTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(204)
	})

	err := client.Agents.Delete("any-uuid")
	if err != nil {
		t.Fatalf("expected no error for 204, got %v", err)
	}
}

func TestBasicAuth(t *testing.T) {
	client, _ := setupTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		user, pass, ok := r.BasicAuth()
		if !ok {
			t.Error("expected basic auth")
		}
		if user != "TESTID" || pass != "TESTTOKEN" {
			t.Errorf("expected TESTID:TESTTOKEN, got %s:%s", user, pass)
		}

		json.NewEncoder(w).Encode(map[string]interface{}{
			"agent_uuid": "uuid-123",
			"agent_name": "Test",
		})
	})

	_, err := client.Agents.Get("uuid-123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

// TestClientSubServicesNotNil verifies that all sub-services are initialized.
func TestClientSubServicesNotNil(t *testing.T) {
	client := NewClient("id", "token")
	if client.Agents == nil {
		t.Error("Agents service is nil")
	}
	if client.Calls == nil {
		t.Error("Calls service is nil")
	}
	if client.Numbers == nil {
		t.Error("Numbers service is nil")
	}
	if client.Sessions == nil {
		t.Error("Sessions service is nil")
	}
	if client.Messages == nil {
		t.Error("Messages service is nil")
	}
	if client.PhoneNumbers == nil {
		t.Error("PhoneNumbers service is nil")
	}
}

// TestSessionListFromClient verifies the session service works through the client.
func TestSessionListFromClient(t *testing.T) {
	client, _ := setupTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			t.Errorf("expected GET, got %s", r.Method)
		}
		if r.URL.Path != "/v1/Account/TESTID/AgentSession" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}

		json.NewEncoder(w).Encode(map[string]interface{}{
			"api_id": "list-sessions",
			"objects": []map[string]interface{}{
				{"agent_session_uuid": "session-1", "agent_uuid": "agent-uuid", "duration_seconds": 120},
			},
			"meta": map[string]interface{}{
				"limit":       20,
				"offset":      0,
				"total_count": 1,
			},
		})
	})

	result, err := client.Sessions.List(session.ListParams{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.Objects) != 1 {
		t.Errorf("expected 1 session, got %d", len(result.Objects))
	}
	if result.Objects[0].DurationSeconds != 120 {
		t.Errorf("expected duration 120, got %d", result.Objects[0].DurationSeconds)
	}
}
