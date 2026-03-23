package session_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/plivo/plivo-agentstack-go/internal/transport"
	"github.com/plivo/plivo-agentstack-go/session"
)

func setupTestServer(t *testing.T, handler http.HandlerFunc) *session.Service {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	tr := transport.New("TESTID", "TESTTOKEN", transport.WithBaseURL(server.URL))
	return session.NewService(tr, "/v1/Account/TESTID")
}

func TestSessionList(t *testing.T) {
	svc := setupTestServer(t, func(w http.ResponseWriter, r *http.Request) {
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

	result, err := svc.List(session.ListParams{})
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

func TestSessionGet(t *testing.T) {
	svc := setupTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			t.Errorf("expected GET, got %s", r.Method)
		}
		if r.URL.Path != "/v1/Account/TESTID/AgentSession/session-1" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}

		json.NewEncoder(w).Encode(map[string]interface{}{
			"agent_session_uuid": "session-1",
			"agent_uuid":         "agent-uuid",
			"duration_seconds":   120,
			"state":              "completed",
		})
	})

	result, err := svc.Get("session-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.AgentSessionUUID != "session-1" {
		t.Errorf("expected session-1, got %s", result.AgentSessionUUID)
	}
	if result.State != "completed" {
		t.Errorf("expected state 'completed', got %s", result.State)
	}
}
