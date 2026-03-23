// Framework integration for Voice AI Agent.
//
// Mounts the VoiceApp WebSocket handler inside a standard net/http mux,
// allowing you to combine voice agent endpoints with REST routes.
// This works with any Go router (chi, gorilla/mux, gin, etc.) since
// VoiceApp implements http.Handler.
//
// Run:
//
//	go run examples/framework_integration/main.go
package main

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/plivo/plivo-agentstack-go/voice"
)

func main() {
	// -- VoiceApp --
	app := voice.NewApp()

	app.OnSetup(func(s *voice.Session, e *voice.AgentSessionStarted) {
		log.Printf("Session started: %s", e.AgentSessionID)
	})

	app.OnToolCall(func(s *voice.Session, e *voice.ToolCall) {
		log.Printf("Tool call: %s(%v)", e.Name, e.Arguments)

		switch e.Name {
		case "check_weather":
			city, _ := e.Arguments["city"].(string)
			s.SendToolResult(e.ID, map[string]interface{}{
				"city": city, "temp_f": 72, "condition": "sunny",
			})
		case "transfer_to_human":
			s.Transfer([]string{"+18005551234"}, "parallel", 30, "")
			s.SendToolResult(e.ID, map[string]interface{}{"status": "transferring"})
		default:
			s.SendToolError(e.ID, "Unknown tool: "+e.Name)
		}
	})

	app.OnSessionEnded(func(s *voice.Session, e *voice.AgentSessionEnded) {
		log.Printf("Session ended: duration=%ds turns=%d", e.DurationSeconds, e.TurnCount)
	})

	// -- HTTP mux with REST + WebSocket routes --
	mux := http.NewServeMux()

	// Health check endpoint
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})

	// Mount VoiceApp on /ws -- it handles WebSocket upgrade internally.
	// Since VoiceApp implements http.Handler, you can mount it on any
	// Go router: chi.Router, gorilla/mux, gin (via gin.WrapH), etc.
	mux.Handle("/ws", app)

	log.Println("Server listening on :9000 (WS: /ws, REST: /health)")
	if err := http.ListenAndServe(":9000", mux); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
