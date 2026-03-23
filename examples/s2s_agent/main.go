// Speech-to-Speech Example -- OpenAI Realtime / Gemini Live
//
// Config: s2s only (no stt, llm, or tts)
//
// Speech-to-speech is a separate pipeline where a single provider handles
// STT + LLM + TTS natively. Audio goes directly to the S2S provider
// (e.g. OpenAI Realtime API) and synthesized audio comes back.
//
// S2S is mutually exclusive with stt/llm/tts configs.
//
// Usage:
//
//	go run ./examples/s2s_agent
package main

import (
	"fmt"
	"log"
	"os"

	plivoagent "github.com/plivo/plivo-agentstack-go"
	"github.com/plivo/plivo-agentstack-go/agent"
	"github.com/plivo/plivo-agentstack-go/voice"
)

var openaiAPIKey = os.Getenv("OPENAI_API_KEY")

var plivoClient = plivoagent.NewClient("", "")

var checkWeatherTool = map[string]interface{}{
	"name":        "check_weather",
	"description": "Get the current weather for a city",
	"parameters": map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"city": map[string]interface{}{"type": "string", "description": "City name"},
		},
		"required": []string{"city"},
	},
}

var endCall = voice.NewEndCall("Thanks for calling. Goodbye!")

func initAgent() {
	tools := []interface{}{checkWeatherTool, endCall.Tool}

	systemPrompt := "You are a helpful voice assistant. Be concise -- this is a phone call. " +
		"When the user asks about weather, use the check_weather tool. " +
		endCall.Instructions

	a, err := plivoClient.Agents.Create(agent.CreateParams{
		AgentName: "S2S Voice Agent",
		S2S: map[string]interface{}{
			"provider":      "openai_realtime",
			"model":         "gpt-4o-realtime",
			"voice":         "alloy",
			"api_key":       openaiAPIKey,
			"system_prompt": systemPrompt,
			"tools":         tools,
		},
		WebsocketURL: "ws://localhost:9000/ws",
	})
	if err != nil {
		log.Fatalf("Failed to create agent: %v", err)
	}
	fmt.Printf("Agent created: %s\n", a.AgentUUID)
}

func main() {
	initAgent()

	app := voice.NewApp()

	app.On("session.started", func(s *voice.Session, e voice.Event) {
		fmt.Printf("Session started: %s\n", s.AgentSessionID)
	})

	// Handle tool calls from the S2S realtime model
	app.On("tool.called", func(s *voice.Session, e voice.Event) {
		evt := e.(*voice.ToolCall)
		fmt.Printf("  Tool call: %s(%v)\n", evt.Name, evt.Arguments)

		switch evt.Name {
		case "check_weather":
			city, _ := evt.Arguments["city"].(string)
			s.SendToolResult(evt.ID, map[string]interface{}{
				"city":        city,
				"temperature": "72F",
				"condition":   "sunny",
			})
		default:
			if endCall.Match(evt) {
				endCall.Handle(s, evt)
			} else {
				s.SendToolError(evt.ID, fmt.Sprintf("Unknown tool: %s", evt.Name))
			}
		}
	})

	app.On("user.dtmf", func(s *voice.Session, e voice.Event) {
		evt := e.(*voice.Dtmf)
		fmt.Printf("  DTMF: %s\n", evt.Digit)
		if evt.Digit == "#" {
			s.Hangup()
		}
	})

	app.On("session.error", func(s *voice.Session, e voice.Event) {
		evt := e.(*voice.ErrorEvent)
		fmt.Printf("  Error [%s]: %s\n", evt.Code, evt.Message)
	})

	app.On("session.ended", func(s *voice.Session, e voice.Event) {
		evt := e.(*voice.AgentSessionEnded)
		fmt.Printf("Session ended: %ds\n", evt.DurationSeconds)
	})

	log.Printf("Starting VoiceApp on :9000")
	if err := app.Run(":9000"); err != nil {
		log.Fatal(err)
	}
}
