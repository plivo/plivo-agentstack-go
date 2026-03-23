package main

import (
	"fmt"
	"log"

	"github.com/plivo/plivo-agentstack-go/voice"
)

func main() {
	// Create a VoiceApp to handle incoming WebSocket connections
	app := voice.NewApp()

	// Handle session start
	app.OnSetup(func(session *voice.Session, event *voice.AgentSessionStarted) {
		fmt.Printf("Session started: %s (call: %s)\n", event.AgentSessionID, event.CallID)
	})

	// Handle tool calls from the LLM
	app.OnToolCall(func(session *voice.Session, event *voice.ToolCall) {
		fmt.Printf("Tool call: %s(%v)\n", event.Name, event.Arguments)

		switch event.Name {
		case "get_weather":
			city, _ := event.Arguments["city"].(string)
			session.SendToolResult(event.ID, map[string]interface{}{
				"temperature": 72,
				"condition":   "sunny",
				"city":        city,
			})
		default:
			session.SendToolError(event.ID, fmt.Sprintf("unknown tool: %s", event.Name))
		}
	})

	// Handle session end
	app.OnSessionEnded(func(session *voice.Session, event *voice.AgentSessionEnded) {
		fmt.Printf("Session ended: %s (duration: %ds, turns: %d)\n",
			session.AgentSessionID, event.DurationSeconds, event.TurnCount)
	})

	// Handle errors
	app.OnError(func(session *voice.Session, event *voice.ErrorEvent) {
		fmt.Printf("Error: [%s] %s\n", event.Code, event.Message)
	})

	// Start the WebSocket server
	log.Printf("Starting VoiceApp on :9000")
	if err := app.Run(":9000"); err != nil {
		log.Fatal(err)
	}
}
