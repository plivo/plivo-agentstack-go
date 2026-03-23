package agent_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/plivo/plivo-agentstack-go/agent"
	"github.com/plivo/plivo-agentstack-go/internal/transport"
)

func setupTestServer(t *testing.T, handler http.HandlerFunc) *agent.Service {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	tr := transport.New("TESTID", "TESTTOKEN", transport.WithBaseURL(server.URL))
	return agent.NewService(tr, "/v1/Account/TESTID")
}

func TestAgentCreate(t *testing.T) {
	svc := setupTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if r.URL.Path != "/v1/Account/TESTID/Agent" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		body, _ := io.ReadAll(r.Body)
		var params map[string]interface{}
		json.Unmarshal(body, &params)
		if params["agent_name"] != "Test Agent" {
			t.Errorf("expected agent_name 'Test Agent', got %v", params["agent_name"])
		}

		w.WriteHeader(201)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"api_id":     "test-api-id",
			"message":    "Agent created",
			"agent_uuid": "uuid-123",
			"agent_name": "Test Agent",
		})
	})

	a, err := svc.Create(agent.CreateParams{
		AgentName:    "Test Agent",
		WebsocketURL: "wss://example.com/ws",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if a.AgentUUID != "uuid-123" {
		t.Errorf("expected uuid-123, got %s", a.AgentUUID)
	}
	if a.AgentName != "Test Agent" {
		t.Errorf("expected 'Test Agent', got %s", a.AgentName)
	}
}

func TestAgentGet(t *testing.T) {
	svc := setupTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			t.Errorf("expected GET, got %s", r.Method)
		}
		if r.URL.Path != "/v1/Account/TESTID/Agent/uuid-123" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}

		json.NewEncoder(w).Encode(map[string]interface{}{
			"agent_uuid": "uuid-123",
			"agent_name": "Test Agent",
		})
	})

	a, err := svc.Get("uuid-123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if a.AgentUUID != "uuid-123" {
		t.Errorf("expected uuid-123, got %s", a.AgentUUID)
	}
}

func TestAgentList(t *testing.T) {
	svc := setupTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			t.Errorf("expected GET, got %s", r.Method)
		}
		if r.URL.Path != "/v1/Account/TESTID/Agent" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}

		json.NewEncoder(w).Encode(map[string]interface{}{
			"api_id": "list-api-id",
			"objects": []map[string]interface{}{
				{"agent_uuid": "uuid-1", "agent_name": "Agent 1"},
				{"agent_uuid": "uuid-2", "agent_name": "Agent 2"},
			},
			"meta": map[string]interface{}{
				"limit":       20,
				"offset":      0,
				"total_count": 2,
			},
		})
	})

	result, err := svc.List(agent.ListParams{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.Objects) != 2 {
		t.Errorf("expected 2 agents, got %d", len(result.Objects))
	}
	if result.Meta.TotalCount != 2 {
		t.Errorf("expected total_count 2, got %d", result.Meta.TotalCount)
	}
}

func TestAgentUpdate(t *testing.T) {
	svc := setupTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "PATCH" {
			t.Errorf("expected PATCH, got %s", r.Method)
		}
		if r.URL.Path != "/v1/Account/TESTID/Agent/uuid-123" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}

		json.NewEncoder(w).Encode(map[string]interface{}{
			"agent_uuid": "uuid-123",
			"agent_name": "Updated Agent",
		})
	})

	a, err := svc.Update("uuid-123", agent.UpdateParams{
		AgentName: "Updated Agent",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if a.AgentName != "Updated Agent" {
		t.Errorf("expected 'Updated Agent', got %s", a.AgentName)
	}
}

func TestAgentDelete(t *testing.T) {
	svc := setupTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "DELETE" {
			t.Errorf("expected DELETE, got %s", r.Method)
		}
		if r.URL.Path != "/v1/Account/TESTID/Agent/uuid-123" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.WriteHeader(204)
	})

	err := svc.Delete("uuid-123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
