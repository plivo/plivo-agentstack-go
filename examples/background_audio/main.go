// Background Audio Example -- Ambient Sound During Calls
//
// Demonstrates built-in background sounds to make AI agent calls
// feel more natural. Background audio plays continuously (mixed with
// agent speech) and can be switched or stopped at runtime.
//
// Built-in sounds: "office", "city-street", "crowded-room",
// "call-center", "typing", "typing-short"
//
// Usage:
//
//	go run ./examples/background_audio
package main

import (
	"fmt"
	"log"
	"os"

	plivoagent "github.com/plivo/plivo-agentstack-go"
	"github.com/plivo/plivo-agentstack-go/agent"
	"github.com/plivo/plivo-agentstack-go/voice"
)

var (
	deepgramAPIKey = os.Getenv("DEEPGRAM_API_KEY")
	openaiAPIKey   = os.Getenv("OPENAI_API_KEY")
	elevenLabsKey  = os.Getenv("ELEVENLABS_API_KEY")
)

var plivoClient = plivoagent.NewClient("", "")

var checkStatusTool = map[string]interface{}{
	"name":        "check_status",
	"description": "Check order status",
	"parameters": map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"order_id": map[string]interface{}{"type": "string"},
		},
		"required": []string{"order_id"},
	},
}

func initAgent() {
	a, err := plivoClient.Agents.Create(agent.CreateParams{
		AgentName: "Office Support Agent",
		STT: map[string]interface{}{
			"provider": "deepgram", "model": "nova-3",
			"language": "en", "api_key": deepgramAPIKey,
		},
		LLM: map[string]interface{}{
			"provider":      "openai",
			"model":         "gpt-4o",
			"api_key":       openaiAPIKey,
			"system_prompt": "You are a helpful office support agent. Be friendly, professional, and concise.",
			"tools":         []interface{}{checkStatusTool},
		},
		TTS: map[string]interface{}{
			"provider": "elevenlabs", "voice": "EXAVITQu4vr4xnSDxMaL",
			"model": "eleven_flash_v2_5", "api_key": elevenLabsKey,
			"output_format": "pcm_16000",
		},
		WelcomeGreeting: "Hi! Thanks for calling support. How can I help?",
		WebsocketURL:    "ws://localhost:9000/ws",
		BackgroundAudio: map[string]interface{}{
			"sound":  "office",
			"volume": 0.3,
			"loop":   true,
		},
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
		// Background audio is already playing (configured at agent creation).
		// You can still switch sounds at runtime:
		//   s.PlayBackground("crowded-room", 0.4, true)
	})

	app.On("tool.called", func(s *voice.Session, e voice.Event) {
		evt := e.(*voice.ToolCall)
		fmt.Printf("  Tool call: %s\n", evt.Name)

		if evt.Name == "check_status" {
			// Switch to typing sound while "looking up" the order
			s.PlayBackground("typing", 0.5, true)

			result := map[string]interface{}{"status": "shipped", "eta": "March 5"}
			s.SendToolResult(evt.ID, result)

			// Switch back to office ambience after responding
			s.PlayBackground("office", 0.3, true)
		} else {
			s.SendToolError(evt.ID, fmt.Sprintf("Unknown tool: %s", evt.Name))
		}
	})

	app.On("user.dtmf", func(s *voice.Session, e voice.Event) {
		evt := e.(*voice.Dtmf)
		fmt.Printf("  DTMF: %s\n", evt.Digit)
		switch evt.Digit {
		case "1":
			s.PlayBackground("office", 0.3, true)
		case "2":
			s.PlayBackground("call-center", 0.4, true)
		case "0":
			s.StopBackground()
		}
	})

	app.On("turn.completed", func(s *voice.Session, e voice.Event) {
		evt := e.(*voice.TurnCompleted)
		fmt.Printf("  User:  %s\n", evt.UserText)
		fmt.Printf("  Agent: %s\n", evt.AgentText)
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
