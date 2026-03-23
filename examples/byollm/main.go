// BYOLLM Example -- Bring Your Own LLM
//
// Config: stt + tts (Plivo runs STT + TTS, you run the LLM)
//
// Plivo handles: audio transport, VAD, turn detection, STT, TTS, barge-in.
// You handle: everything text-based (LLM inference, tool calling, context).
//
// Note: Agent tools (CollectEmail, etc.) do NOT work in BYOLLM mode.
// They require a server-side LLM.
//
// Usage:
//
//	go run ./examples/byollm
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
	elevenLabsKey  = os.Getenv("ELEVENLABS_API_KEY")
)

var plivoClient = plivoagent.NewClient("", "")

func initAgent() {
	a, err := plivoClient.Agents.Create(agent.CreateParams{
		AgentName: "Mario's Pizza Bot",
		STT: map[string]interface{}{
			"provider": "deepgram", "model": "nova-3",
			"language": "en", "api_key": deepgramAPIKey,
		},
		TTS: map[string]interface{}{
			"provider": "elevenlabs", "voice": "EXAVITQu4vr4xnSDxMaL",
			"model": "eleven_turbo_v2", "api_key": elevenLabsKey,
		},
		SemanticVAD: map[string]interface{}{
			"speech_activation_threshold": 0.5,
			"completed_turn_delay_ms":     250,
		},
		WelcomeGreeting: "Welcome to Mario's Pizza! What can I get for you today?",
		WebsocketURL:    "ws://localhost:9000/ws",
		IdleTimeout: map[string]interface{}{
			"no_response_timeout_ms": 15000,
			"reminder_message":       "Are you still there? Would you like to place an order?",
			"extended_wait_time_ms":  30000,
			"max_retries":           3,
			"hangup_message":        "I haven't heard from you. Goodbye!",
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
		// Initialize per-session conversation history using session.Data.
		s.Data["messages"] = []map[string]string{
			{
				"role": "system",
				"content": "You are a friendly pizza ordering assistant for Mario's Pizza. " +
					"Help the customer place an order. Be concise -- this is a phone call, " +
					"not a chat. Keep responses under 2 sentences when possible.",
			},
		}
		s.Data["order_items"] = []string{}
		fmt.Printf("Session started: %s\n", s.AgentSessionID)
	})

	// Handle user transcription -- run your own LLM, stream tokens back
	app.On("user.transcription", func(s *voice.Session, e voice.Event) {
		evt := e.(*voice.Prompt)
		if !evt.IsFinal || evt.Text == "" {
			return
		}

		fmt.Printf("  User said: '%s'\n", evt.Text)

		// Append user message to conversation history
		messages, _ := s.Data["messages"].([]map[string]string)
		messages = append(messages, map[string]string{"role": "user", "content": evt.Text})
		s.Data["messages"] = messages

		// --- YOUR LLM GOES HERE ---
		// In a real implementation, you would:
		// 1. Call your LLM (OpenAI, Anthropic, local model, etc.) with the messages
		// 2. Stream tokens back via s.SendText(token, false) for each chunk
		// 3. Send s.SendText("", true) to signal end of response
		//
		// Example (pseudocode):
		//   stream := openaiClient.ChatCompletions(messages, streaming=true)
		//   for chunk := range stream {
		//       s.SendText(chunk.Content, false)
		//   }
		//   s.SendText("", true)

		// For demo: echo back
		reply := fmt.Sprintf("You said: %s", evt.Text)
		s.SendText(reply, true)

		// Append assistant response to history
		messages = append(messages, map[string]string{"role": "assistant", "content": reply})
		s.Data["messages"] = messages
		fmt.Printf("  LLM response: '%s'\n", reply)
	})

	app.On("turn.completed", func(s *voice.Session, e voice.Event) {
		// Track conversation state and update context dynamically
		messages, _ := s.Data["messages"].([]map[string]string)
		userTurns := 0
		for _, m := range messages {
			if m["role"] == "user" {
				userTurns++
			}
		}
		if userTurns >= 3 {
			fmt.Printf("  Context updated: returning customer after %d turns\n", userTurns)
		}
	})

	app.On("agent.speech_interrupted", func(s *voice.Session, e voice.Event) {
		fmt.Println("  User interrupted -- TTS was cut")
	})

	app.On("user.dtmf", func(s *voice.Session, e voice.Event) {
		evt := e.(*voice.Dtmf)
		fmt.Printf("  DTMF: %s\n", evt.Digit)
		if evt.Digit == "0" {
			s.Transfer([]string{"+18005551234"}, "parallel", 30, "")
		}
	})

	app.On("user.idle", func(s *voice.Session, e voice.Event) {
		evt := e.(*voice.UserIdle)
		fmt.Printf("  User idle: retry=%d, reason=%s\n", evt.RetryCount, evt.Reason)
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
