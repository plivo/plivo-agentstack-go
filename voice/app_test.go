package voice

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func TestAppSessionSetup(t *testing.T) {
	app := NewApp()

	var receivedSession *Session
	var receivedEvent *AgentSessionStarted
	var wg sync.WaitGroup
	wg.Add(1)

	app.OnSetup(func(s *Session, e *AgentSessionStarted) {
		receivedSession = s
		receivedEvent = e
		wg.Done()
	})

	server := httptest.NewServer(app)
	defer server.Close()

	url := "ws" + strings.TrimPrefix(server.URL, "http")
	conn, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		t.Fatalf("dial failed: %v", err)
	}

	msg := map[string]interface{}{
		"type":             "session.started",
		"agent_session_id": "sess-123",
		"call_id":          "call-456",
	}
	data, _ := json.Marshal(msg)
	conn.WriteMessage(websocket.TextMessage, data)

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("timeout waiting for handler")
	}

	if receivedSession.AgentSessionID != "sess-123" {
		t.Errorf("expected sess-123, got %s", receivedSession.AgentSessionID)
	}
	if receivedSession.CallUUID != "call-456" {
		t.Errorf("expected call-456, got %s", receivedSession.CallUUID)
	}
	if receivedEvent.AgentSessionID != "sess-123" {
		t.Errorf("expected event session id sess-123, got %s", receivedEvent.AgentSessionID)
	}

	endMsg, _ := json.Marshal(map[string]interface{}{"type": "session.ended", "duration_seconds": 0})
	conn.WriteMessage(websocket.TextMessage, endMsg)
	conn.Close()
}

func TestAppToolCallHandler(t *testing.T) {
	app := NewApp()

	var receivedToolCall *ToolCall
	var wg sync.WaitGroup
	wg.Add(1)

	app.OnToolCall(func(s *Session, e *ToolCall) {
		receivedToolCall = e
		s.SendToolResult(e.ID, map[string]interface{}{"temp": 72})
		wg.Done()
	})

	server := httptest.NewServer(app)
	defer server.Close()

	url := "ws" + strings.TrimPrefix(server.URL, "http")
	conn, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		t.Fatalf("dial failed: %v", err)
	}

	msg, _ := json.Marshal(map[string]interface{}{
		"type":      "tool.called",
		"id":        "tc-1",
		"name":      "get_weather",
		"arguments": map[string]interface{}{"city": "SF"},
	})
	conn.WriteMessage(websocket.TextMessage, msg)

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("timeout waiting for tool call handler")
	}

	if receivedToolCall.Name != "get_weather" {
		t.Errorf("expected get_weather, got %s", receivedToolCall.Name)
	}
	if receivedToolCall.ID != "tc-1" {
		t.Errorf("expected tc-1, got %s", receivedToolCall.ID)
	}

	_, response, err := conn.ReadMessage()
	if err != nil {
		t.Fatalf("read error: %v", err)
	}
	var result map[string]interface{}
	json.Unmarshal(response, &result)
	if result["type"] != "tool.result" {
		t.Errorf("expected tool_result, got %v", result["type"])
	}
	if result["id"] != "tc-1" {
		t.Errorf("expected id tc-1, got %v", result["id"])
	}

	endMsg, _ := json.Marshal(map[string]interface{}{"type": "session.ended", "duration_seconds": 0})
	conn.WriteMessage(websocket.TextMessage, endMsg)
	conn.Close()
}

func TestAppConnectDisconnect(t *testing.T) {
	app := NewApp()

	var connectCalled, disconnectCalled bool
	var mu sync.Mutex
	var wg sync.WaitGroup
	wg.Add(2)

	app.OnConnect(func(s *Session) {
		mu.Lock()
		connectCalled = true
		mu.Unlock()
		wg.Done()
	})

	app.OnDisconnect(func(s *Session) {
		mu.Lock()
		disconnectCalled = true
		mu.Unlock()
		wg.Done()
	})

	server := httptest.NewServer(app)
	defer server.Close()

	url := "ws" + strings.TrimPrefix(server.URL, "http")
	conn, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		t.Fatalf("dial failed: %v", err)
	}

	time.Sleep(100 * time.Millisecond)

	endMsg, _ := json.Marshal(map[string]interface{}{"type": "session.ended", "duration_seconds": 0})
	conn.WriteMessage(websocket.TextMessage, endMsg)

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("timeout waiting for lifecycle handlers")
	}

	mu.Lock()
	if !connectCalled {
		t.Error("on_connect was not called")
	}
	if !disconnectCalled {
		t.Error("on_disconnect was not called")
	}
	mu.Unlock()

	conn.Close()
}

func TestAppCatchAllHandler(t *testing.T) {
	app := NewApp()

	var events []string
	var mu sync.Mutex
	var wg sync.WaitGroup
	wg.Add(2)

	app.OnEvent(func(s *Session, e Event) {
		mu.Lock()
		events = append(events, e.EventType())
		mu.Unlock()
		wg.Done()
	})

	server := httptest.NewServer(app)
	defer server.Close()

	url := "ws" + strings.TrimPrefix(server.URL, "http")
	conn, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		t.Fatalf("dial failed: %v", err)
	}

	msg1, _ := json.Marshal(map[string]interface{}{"type": "user.transcription", "text": "hello", "is_final": true})
	conn.WriteMessage(websocket.TextMessage, msg1)

	msg2, _ := json.Marshal(map[string]interface{}{"type": "session.ended", "duration_seconds": 0})
	conn.WriteMessage(websocket.TextMessage, msg2)

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("timeout waiting for catch-all handler")
	}

	mu.Lock()
	if len(events) != 2 {
		t.Errorf("expected 2 events, got %d", len(events))
	}
	mu.Unlock()

	conn.Close()
}

func TestAppHandlerPanicRecovery(t *testing.T) {
	app := NewApp()

	var errorCaught bool
	var mu sync.Mutex
	var wg sync.WaitGroup
	wg.Add(1)

	app.On("user.transcription", func(s *Session, e Event) {
		panic("test panic")
	})

	app.OnHandlerError(func(s *Session, e Event, err interface{}) {
		mu.Lock()
		errorCaught = true
		mu.Unlock()
		wg.Done()
	})

	server := httptest.NewServer(app)
	defer server.Close()

	url := "ws" + strings.TrimPrefix(server.URL, "http")
	conn, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		t.Fatalf("dial failed: %v", err)
	}

	msg, _ := json.Marshal(map[string]interface{}{"type": "user.transcription", "text": "hello"})
	conn.WriteMessage(websocket.TextMessage, msg)

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("timeout waiting for error handler")
	}

	mu.Lock()
	if !errorCaught {
		t.Error("error handler was not called on panic")
	}
	mu.Unlock()

	endMsg, _ := json.Marshal(map[string]interface{}{"type": "session.ended", "duration_seconds": 0})
	conn.WriteMessage(websocket.TextMessage, endMsg)
	conn.Close()
}

func TestAppServeHTTP(t *testing.T) {
	app := NewApp()

	var handler http.Handler = app
	_ = handler

	server := httptest.NewServer(app)
	defer server.Close()

	url := "ws" + strings.TrimPrefix(server.URL, "http")
	conn, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		t.Fatalf("dial failed: %v", err)
	}

	endMsg, _ := json.Marshal(map[string]interface{}{"type": "session.ended"})
	conn.WriteMessage(websocket.TextMessage, endMsg)
	conn.Close()
}
