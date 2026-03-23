package number_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/plivo/plivo-agentstack-go/internal/transport"
	"github.com/plivo/plivo-agentstack-go/number"
)

func setupTestServer(t *testing.T, handler http.HandlerFunc) *number.Service {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	tr := transport.New("TESTID", "TESTTOKEN", transport.WithBaseURL(server.URL))
	return number.NewService(tr, "/v1/Account/TESTID")
}

func TestNumberAssign(t *testing.T) {
	svc := setupTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if r.URL.Path != "/v1/Account/TESTID/Agent/agent-uuid/Number" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}

		w.WriteHeader(201)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"agent_uuid": "agent-uuid",
			"number":     "+14155551234",
		})
	})

	result, err := svc.Assign("agent-uuid", "+14155551234")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Number != "+14155551234" {
		t.Errorf("expected +14155551234, got %s", result.Number)
	}
}

func TestNumberList(t *testing.T) {
	svc := setupTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			t.Errorf("expected GET, got %s", r.Method)
		}

		json.NewEncoder(w).Encode(map[string]interface{}{
			"agent_uuid": "agent-uuid",
			"numbers":    []string{"+14155551234", "+14155555678"},
		})
	})

	result, err := svc.List("agent-uuid")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.Numbers) != 2 {
		t.Errorf("expected 2 numbers, got %d", len(result.Numbers))
	}
}

func TestNumberUnassign(t *testing.T) {
	svc := setupTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "DELETE" {
			t.Errorf("expected DELETE, got %s", r.Method)
		}
		if r.URL.Path != "/v1/Account/TESTID/Agent/agent-uuid/Number/+14155551234" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.WriteHeader(204)
	})

	err := svc.Unassign("agent-uuid", "+14155551234")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
