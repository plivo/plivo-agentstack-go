// Full Pipeline with Provider Fallback -- Resilient Voice Agent
//
// Config: stt + llm + tts with fallback providers for each component
//
// Demonstrates automatic failover between providers:
//   - STT: Deepgram -> OpenAI Whisper (if Deepgram fails)
//   - LLM: OpenAI GPT-4o -> Anthropic Claude -> Groq (if OpenAI fails)
//   - TTS: ElevenLabs -> OpenAI TTS (if ElevenLabs fails)
//
// Usage:
//
//	go run ./examples/full_pipeline_fallback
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
	deepgramAPIKey  = os.Getenv("DEEPGRAM_API_KEY")
	openaiAPIKey    = os.Getenv("OPENAI_API_KEY")
	anthropicAPIKey = os.Getenv("ANTHROPIC_API_KEY")
	groqAPIKey      = os.Getenv("GROQ_API_KEY")
	elevenLabsKey   = os.Getenv("ELEVENLABS_API_KEY")
)

var client = plivoagent.NewClient("", "")

var checkBalanceTool = map[string]interface{}{
	"name":        "check_balance",
	"description": "Check the customer's account balance",
	"parameters": map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"account_id": map[string]interface{}{"type": "string", "description": "The account ID"},
		},
		"required": []string{"account_id"},
	},
}

func initAgent() {
	a, err := client.Agents.Create(agent.CreateParams{
		AgentName: "Resilient Banking Agent",

		// --- Primary STT ---
		STT: map[string]interface{}{
			"provider": "deepgram",
			"model":    "nova-3",
			"language": "en",
			"api_key":  deepgramAPIKey,
		},
		// --- STT Fallback: tried in order if Deepgram fails ---
		STTFallback: []interface{}{
			map[string]interface{}{
				"provider": "openai",
				"model":    "gpt-4o-transcribe",
				"api_key":  openaiAPIKey,
			},
		},

		// --- Primary LLM ---
		LLM: map[string]interface{}{
			"provider":      "openai",
			"model":         "gpt-4o",
			"temperature":   0.2,
			"api_key":       openaiAPIKey,
			"system_prompt": "You are a helpful banking assistant. Be concise and professional. When the customer asks about their balance, use the check_balance tool.",
			"tools":         []interface{}{checkBalanceTool},
		},
		// --- LLM Fallback: tried in order if OpenAI fails ---
		LLMFallback: []interface{}{
			map[string]interface{}{
				"provider": "anthropic",
				"model":    "claude-sonnet-4-20250514",
				"api_key":  os.Getenv("ANTHROPIC_API_KEY"),
			},
			map[string]interface{}{
				"provider": "groq",
				"model":    "llama-3.3-70b-versatile",
				"api_key":  os.Getenv("GROQ_API_KEY"),
			},
		},

		// --- Primary TTS ---
		TTS: map[string]interface{}{
			"provider": "elevenlabs",
			"voice":    "EXAVITQu4vr4xnSDxMaL",
			"model":    "eleven_flash_v2_5",
			"api_key":  elevenLabsKey,
		},
		// --- TTS Fallback: tried in order if ElevenLabs fails ---
		TTSFallback: []interface{}{
			map[string]interface{}{
				"provider": "openai",
				"model":    "tts-1",
				"voice":    "alloy",
				"api_key":  openaiAPIKey,
			},
		},

		WelcomeGreeting: "Hello! Welcome to Acme Bank. How can I help you today?",
		WebsocketURL:    "ws://localhost:9000/ws",
		SpeaksFirst:     "agent",
		SemanticVAD: map[string]interface{}{
			"completed_turn_delay_ms":      250,
			"incomplete_turn_delay_ms":     1200,
			"min_interruption_duration_ms": 200,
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
		s.Update(map[string]interface{}{"events": map[string]interface{}{"metrics_events": true}})
	})

	app.On("tool.called", func(s *voice.Session, e voice.Event) {
		evt := e.(*voice.ToolCall)
		fmt.Printf("  Tool call: %s(%v)\n", evt.Name, evt.Arguments)

		if evt.Name == "check_balance" {
			s.SendToolResult(evt.ID, map[string]interface{}{
				"balance":          "$12,345.67",
				"account_type":     "checking",
				"last_transaction": "Feb 14 -- $45.00 at Coffee Shop",
			})
		} else {
			s.SendToolError(evt.ID, fmt.Sprintf("Unknown tool: %s", evt.Name))
		}
	})

	app.On("turn.metrics", func(s *voice.Session, e voice.Event) {
		evt := e.(*voice.TurnMetrics)
		fmt.Printf("  Metrics [turn %d]: perceived=%dms stt=%s llm=%s tts=%s\n",
			evt.TurnNumber, evt.UserPerceivedMs, evt.STTProvider, evt.LLMProvider, evt.TTSProvider)
	})

	app.On("turn.completed", func(s *voice.Session, e voice.Event) {
		evt := e.(*voice.TurnCompleted)
		fmt.Printf("  User:  %s\n", evt.UserText)
		fmt.Printf("  Agent: %s\n", evt.AgentText)
	})

	app.On("agent.speech_interrupted", func(s *voice.Session, e voice.Event) {
		evt := e.(*voice.Interruption)
		fmt.Printf("  Interrupted: '%s'\n", evt.InterruptedText)
	})

	app.On("session.ended", func(s *voice.Session, e voice.Event) {
		evt := e.(*voice.AgentSessionEnded)
		fmt.Printf("Session ended: %ds, %d turns\n", evt.DurationSeconds, evt.TurnCount)
	})

	log.Printf("Starting VoiceApp on :9000")
	if err := app.Run(":9000"); err != nil {
		log.Fatal(err)
	}
}
