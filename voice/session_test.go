package voice

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

// setupSessionPair creates a WS client+server pair and returns a Session (server-side)
// and the client-side connection for reading back messages.
func setupSessionPair(t *testing.T) (*Session, *websocket.Conn) {
	t.Helper()

	upgrader := websocket.Upgrader{CheckOrigin: func(r *http.Request) bool { return true }}
	sessionCh := make(chan *Session, 1)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			t.Fatalf("upgrade failed: %v", err)
		}
		s := newSession(conn)
		sessionCh <- s
	}))
	t.Cleanup(server.Close)

	url := "ws" + strings.TrimPrefix(server.URL, "http")
	clientConn, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		t.Fatalf("dial failed: %v", err)
	}
	t.Cleanup(func() { clientConn.Close() })

	var session *Session
	select {
	case session = <-sessionCh:
	case <-time.After(2 * time.Second):
		t.Fatal("timeout waiting for session")
	}

	return session, clientConn
}

// readJSON reads the next text message from conn and unmarshals it.
func readJSON(t *testing.T, conn *websocket.Conn) map[string]interface{} {
	t.Helper()
	conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	_, data, err := conn.ReadMessage()
	if err != nil {
		t.Fatalf("read message: %v", err)
	}
	var msg map[string]interface{}
	if err := json.Unmarshal(data, &msg); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	return msg
}

func TestSendToolResult(t *testing.T) {
	session, clientConn := setupSessionPair(t)

	session.SendToolResult("tc-42", map[string]interface{}{"temp": 72})
	msg := readJSON(t, clientConn)

	if msg["type"] != "tool.result" {
		t.Errorf("expected type tool.result, got %v", msg["type"])
	}
	if msg["id"] != "tc-42" {
		t.Errorf("expected id tc-42, got %v", msg["id"])
	}
	result, ok := msg["result"].(map[string]interface{})
	if !ok {
		t.Fatalf("expected result to be a map, got %T", msg["result"])
	}
	if result["temp"] != float64(72) {
		t.Errorf("expected temp=72, got %v", result["temp"])
	}
}

func TestSendToolError(t *testing.T) {
	session, clientConn := setupSessionPair(t)

	session.SendToolError("tc-99", "something went wrong")
	msg := readJSON(t, clientConn)

	if msg["type"] != "tool.error" {
		t.Errorf("expected type tool.error, got %v", msg["type"])
	}
	if msg["id"] != "tc-99" {
		t.Errorf("expected id tc-99, got %v", msg["id"])
	}
	if msg["error"] != "something went wrong" {
		t.Errorf("expected error message, got %v", msg["error"])
	}
}

func TestSendText(t *testing.T) {
	session, clientConn := setupSessionPair(t)

	session.SendText("Hello world", true)
	msg := readJSON(t, clientConn)

	if msg["type"] != "text" {
		t.Errorf("expected type text, got %v", msg["type"])
	}
	if msg["token"] != "Hello world" {
		t.Errorf("expected token 'Hello world', got %v", msg["token"])
	}
	if msg["last"] != true {
		t.Errorf("expected last=true, got %v", msg["last"])
	}
}

func TestHangup(t *testing.T) {
	session, clientConn := setupSessionPair(t)

	session.Hangup()
	msg := readJSON(t, clientConn)

	if msg["type"] != "agent_session.hangup" {
		t.Errorf("expected type agent_session.hangup, got %v", msg["type"])
	}
}

func TestTransferSingle(t *testing.T) {
	session, clientConn := setupSessionPair(t)

	session.Transfer([]string{"+14155551234"}, "", 0, "")
	msg := readJSON(t, clientConn)

	if msg["type"] != "agent_session.transfer" {
		t.Errorf("expected type agent_session.transfer, got %v", msg["type"])
	}
	dest, ok := msg["destination"].([]interface{})
	if !ok {
		t.Fatalf("expected destination to be a list, got %T", msg["destination"])
	}
	if len(dest) != 1 {
		t.Errorf("expected 1 destination, got %d", len(dest))
	}
	if dest[0] != "+14155551234" {
		t.Errorf("expected +14155551234, got %v", dest[0])
	}
	if msg["dial_mode"] != "parallel" {
		t.Errorf("expected dial_mode parallel, got %v", msg["dial_mode"])
	}
	if msg["timeout"] != float64(30) {
		t.Errorf("expected timeout 30, got %v", msg["timeout"])
	}
}

func TestTransferMultiple(t *testing.T) {
	session, clientConn := setupSessionPair(t)

	session.Transfer([]string{"+14155551234", "+14155555678"}, "sequential", 45, "")
	msg := readJSON(t, clientConn)

	if msg["type"] != "agent_session.transfer" {
		t.Errorf("expected type agent_session.transfer, got %v", msg["type"])
	}
	dest, ok := msg["destination"].([]interface{})
	if !ok {
		t.Fatalf("expected destination to be a list, got %T", msg["destination"])
	}
	if len(dest) != 2 {
		t.Errorf("expected 2 destinations, got %d", len(dest))
	}
	if msg["dial_mode"] != "sequential" {
		t.Errorf("expected dial_mode sequential, got %v", msg["dial_mode"])
	}
	if msg["timeout"] != float64(45) {
		t.Errorf("expected timeout 45, got %v", msg["timeout"])
	}
}

func TestSendDtmf(t *testing.T) {
	session, clientConn := setupSessionPair(t)

	session.SendDtmf("123#")
	msg := readJSON(t, clientConn)

	if msg["type"] != "agent_session.send_dtmf" {
		t.Errorf("expected type agent_session.send_dtmf, got %v", msg["type"])
	}
	if msg["digits"] != "123#" {
		t.Errorf("expected digits 123#, got %v", msg["digits"])
	}
}

func TestPlayBackground(t *testing.T) {
	session, clientConn := setupSessionPair(t)

	session.PlayBackground("office_ambiance", 0.3, true)
	msg := readJSON(t, clientConn)

	if msg["type"] != "audio.mix" {
		t.Errorf("expected type audio.mix, got %v", msg["type"])
	}
	if msg["sound"] != "office_ambiance" {
		t.Errorf("expected sound office_ambiance, got %v", msg["sound"])
	}
	if msg["volume"] != 0.3 {
		t.Errorf("expected volume 0.3, got %v", msg["volume"])
	}
	if msg["loop"] != true {
		t.Errorf("expected loop=true, got %v", msg["loop"])
	}
}

func TestSessionDataMap(t *testing.T) {
	session, _ := setupSessionPair(t)

	if session.Data == nil {
		t.Fatal("expected Data map to be initialized")
	}

	session.Data["user_id"] = "u-123"
	session.Data["plan"] = "enterprise"

	if session.Data["user_id"] != "u-123" {
		t.Errorf("expected user_id u-123, got %v", session.Data["user_id"])
	}
	if session.Data["plan"] != "enterprise" {
		t.Errorf("expected plan enterprise, got %v", session.Data["plan"])
	}
}
