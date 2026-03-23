package call_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/plivo/plivo-agentstack-go/call"
	"github.com/plivo/plivo-agentstack-go/internal/transport"
)

func setupTestServer(t *testing.T, handler http.HandlerFunc) *call.Service {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	tr := transport.New("TESTID", "TESTTOKEN", transport.WithBaseURL(server.URL))
	return call.NewService(tr, "/v1/Account/TESTID")
}

func TestCallInitiate(t *testing.T) {
	svc := setupTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if r.URL.Path != "/v1/Account/TESTID/AgentCall" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		body, _ := io.ReadAll(r.Body)
		var params map[string]interface{}
		json.Unmarshal(body, &params)
		if params["agent_id"] != "agent-uuid" {
			t.Errorf("expected agent_id 'agent-uuid', got %v", params["agent_id"])
		}

		w.WriteHeader(201)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"call_uuid": "call-uuid-1",
			"agent_id":  "agent-uuid",
			"status":    "initiated",
			"from":      "+14155551234",
			"to":        []string{"+19876543210"},
		})
	})

	result, err := svc.Initiate(call.InitiateParams{
		AgentID: "agent-uuid",
		From:    "+14155551234",
		To:      []string{"+19876543210"},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.CallUUID != "call-uuid-1" {
		t.Errorf("expected call-uuid-1, got %s", result.CallUUID)
	}
	if result.Status != "initiated" {
		t.Errorf("expected status 'initiated', got %s", result.Status)
	}
}

func TestCallConnect(t *testing.T) {
	svc := setupTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if r.URL.Path != "/v1/Account/TESTID/AgentCall/call-uuid-1/connect" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}

		w.WriteHeader(201)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"agent_session_id": "session-1",
			"status":           "connecting",
		})
	})

	result, err := svc.Connect("call-uuid-1", "agent-uuid")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.AgentSessionID != "session-1" {
		t.Errorf("expected session-1, got %s", result.AgentSessionID)
	}
}

func TestCallDial(t *testing.T) {
	svc := setupTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if r.URL.Path != "/v1/Account/TESTID/AgentCall/call-uuid-1/dial" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}

		json.NewEncoder(w).Encode(map[string]interface{}{
			"status":    "dialing",
			"call_uuid": "call-uuid-2",
		})
	})

	result, err := svc.Dial("call-uuid-1", call.DialParams{
		Targets: []call.DialTarget{{Number: "+19876543210"}},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Status != "dialing" {
		t.Errorf("expected status 'dialing', got %s", result.Status)
	}
}

func TestCallDialVerifyBody(t *testing.T) {
	svc := setupTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if r.URL.Path != "/v1/Account/TESTID/AgentCall/call-uuid-1/dial" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}

		body, _ := io.ReadAll(r.Body)
		var params map[string]interface{}
		json.Unmarshal(body, &params)

		targets, ok := params["targets"].([]interface{})
		if !ok {
			t.Fatalf("expected targets to be a list, got %T", params["targets"])
		}
		if len(targets) != 2 {
			t.Fatalf("expected 2 targets, got %d", len(targets))
		}
		target0, _ := targets[0].(map[string]interface{})
		target1, _ := targets[1].(map[string]interface{})
		if target0["number"] != "+14155551234" {
			t.Errorf("expected first target +14155551234, got %v", target0["number"])
		}
		if target1["number"] != "+14155555678" {
			t.Errorf("expected second target +14155555678, got %v", target1["number"])
		}
		if params["dial_mode"] != "parallel" {
			t.Errorf("expected dial_mode parallel, got %v", params["dial_mode"])
		}
		if params["caller_id"] != "+18005551234" {
			t.Errorf("expected caller_id +18005551234, got %v", params["caller_id"])
		}

		json.NewEncoder(w).Encode(map[string]interface{}{
			"status":    "dialing",
			"call_uuid": "call-uuid-dial",
		})
	})

	result, err := svc.Dial("call-uuid-1", call.DialParams{
		Targets: []call.DialTarget{
			{Number: "+14155551234"},
			{Number: "+14155555678"},
		},
		DialMode: "parallel",
		CallerID: "+18005551234",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Status != "dialing" {
		t.Errorf("expected status 'dialing', got %s", result.Status)
	}
	if result.CallUUID != "call-uuid-dial" {
		t.Errorf("expected call-uuid-dial, got %s", result.CallUUID)
	}
}
