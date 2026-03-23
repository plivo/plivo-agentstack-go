// Full Pipeline Example -- Customer Support Agent with Model Switching
//
// Config: stt + llm + tts (Plivo runs the full AI pipeline)
//
// Your code only handles:
//   - Tool calls (e.g. order lookup, transfers, escalation)
//   - Flow control (update, inject, speak, play, hangup)
//
// Features demonstrated:
//   - VoiceApp server pattern (Plivo connects to you)
//   - Agent tools: server-side sub-agents for data collection (CollectEmail)
//   - Mid-call model switching (fast -> powerful on escalation)
//   - Transfer with parallel/sequential hunt
//   - Outbound calls with async voicemail detection
//   - Pre-recorded audio playback (session.Play)
//   - Per-turn latency metrics (turn.metrics)
//   - DTMF receive (caller keypresses) and send (IVR navigation)
//
// Providers:
//
//	STT:  Deepgram Nova-3
//	LLM:  OpenAI GPT-4o
//	TTS:  ElevenLabs Flash v2.5 (voice: Sarah)
//
// Usage:
//
//	go run ./examples/full_pipeline
package main

import (
	"fmt"
	"log"
	"os"

	plivoagent "github.com/plivo/plivo-agentstack-go"
	"github.com/plivo/plivo-agentstack-go/agent"
	"github.com/plivo/plivo-agentstack-go/call"
	"github.com/plivo/plivo-agentstack-go/voice"
)

var (
	plivoAuthID     = os.Getenv("PLIVO_AUTH_ID")
	plivoAuthToken  = os.Getenv("PLIVO_AUTH_TOKEN")
	deepgramAPIKey  = os.Getenv("DEEPGRAM_API_KEY")
	openaiAPIKey    = os.Getenv("OPENAI_API_KEY")
	elevenLabsKey   = os.Getenv("ELEVENLABS_API_KEY")
	callbackHost    = envOrDefault("CALLBACK_HOST", "http://localhost:9001")
)

func envOrDefault(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

// REST client for mid-call operations (dial, transfer, etc.)
var client = plivoagent.NewClient(plivoAuthID, plivoAuthToken)

// --- Fake order database ---

var orders = map[string]map[string]interface{}{
	"ORD-100": {"status": "shipped", "eta": "Feb 15", "tracking": "1Z999AA10123456784"},
	"ORD-200": {"status": "processing", "eta": "Feb 20", "tracking": nil},
	"ORD-300": {"status": "delivered", "eta": nil, "tracking": "1Z999AA10123456799"},
}

func lookupOrder(orderID string) map[string]interface{} {
	if order, ok := orders[orderID]; ok {
		return order
	}
	return map[string]interface{}{"error": fmt.Sprintf("Order %s not found", orderID)}
}

// --- Tool definitions ---

var lookupOrderTool = map[string]interface{}{
	"name":        "lookup_order",
	"description": "Look up an order by its ID (e.g. ORD-100)",
	"parameters": map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"order_id": map[string]interface{}{"type": "string", "description": "The order ID"},
		},
		"required": []string{"order_id"},
	},
}

var transferTool = map[string]interface{}{
	"name":        "transfer_to_human",
	"description": "Transfer the call to a human agent",
	"parameters": map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"reason": map[string]interface{}{"type": "string", "description": "Reason for transfer"},
		},
		"required": []string{"reason"},
	},
}

var escalateTool = map[string]interface{}{
	"name":        "escalate",
	"description": "Escalate to a more capable model for complex issues",
	"parameters": map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"reason": map[string]interface{}{"type": "string", "description": "Why escalation is needed"},
		},
		"required": []string{"reason"},
	},
}

var playHoldMusicTool = map[string]interface{}{
	"name":        "play_hold_music",
	"description": "Play hold music while the customer waits (cannot be interrupted)",
	"parameters": map[string]interface{}{
		"type":       "object",
		"properties": map[string]interface{}{},
	},
}

// --- Agent tools (server-side sub-agents) ---

var collectEmail = voice.NewCollectEmail()
var endCall = voice.NewEndCall("Thanks for calling Acme Corp. Goodbye!")

func buildSystemPrompt() string {
	return "You are a helpful customer support agent for Acme Corp. " +
		"Be friendly, concise, and professional. When a customer " +
		"asks about an order, use the lookup_order tool.\n\n" +
		collectEmail.PromptHint() + "\n" +
		endCall.Instructions
}

func initAgent() {
	tools := []interface{}{lookupOrderTool, transferTool, escalateTool, playHoldMusicTool, endCall.Tool}

	a, err := client.Agents.Create(agent.CreateParams{
		AgentName: "Acme Support Agent",
		STT: map[string]interface{}{
			"provider": "deepgram",
			"model":    "nova-3",
			"language": "en",
			"api_key":  deepgramAPIKey,
		},
		LLM: map[string]interface{}{
			"provider":      "openai",
			"model":         "gpt-4o",
			"temperature":   0.2,
			"api_key":       openaiAPIKey,
			"system_prompt": buildSystemPrompt(),
			"tools":         tools,
		},
		TTS: map[string]interface{}{
			"provider":        "elevenlabs",
			"voice":           "EXAVITQu4vr4xnSDxMaL",
			"model":           "eleven_flash_v2_5",
			"api_key":         elevenLabsKey,
			"output_format":   "pcm_16000",
			"stability":       0.5,
			"similarity_boost": 0.75,
		},
		SemanticVAD:     "high",
		WelcomeGreeting: "Hi there! Thanks for calling Acme Corp. How can I help you today?",
		WebsocketURL:    "ws://localhost:9000/ws",
		SpeaksFirst:     "agent",
		IdleTimeout: map[string]interface{}{
			"no_response_timeout_ms": 15000,
			"extended_wait_time_ms":  30000,
			"max_retries":           3,
			"hangup_message":        "I haven't heard from you, so I'll end the call. Goodbye.",
		},
		Callbacks: map[string]interface{}{
			"hangup":    map[string]interface{}{"url": callbackHost + "/callbacks/hangup", "method": "POST"},
			"recording": map[string]interface{}{"url": callbackHost + "/callbacks/recording", "method": "POST"},
		},
	})
	if err != nil {
		log.Fatalf("Failed to create agent: %v", err)
	}
	fmt.Printf("Agent created: %s\n", a.AgentUUID)
}

func initiateOutboundCall(agentUUID, to string) {
	c, err := client.Calls.Initiate(call.InitiateParams{
		AgentID:     agentUUID,
		From:        "+14155551234",
		To:          []string{to},
		RingTimeout: 30,
	})
	if err != nil {
		log.Fatalf("Failed to initiate call: %v", err)
	}
	fmt.Printf("Outbound call: %s\n", c.CallUUID)
}

func main() {
	initAgent()

	app := voice.NewApp()

	// Session started
	app.On("session.started", func(s *voice.Session, e voice.Event) {
		evt := e.(*voice.AgentSessionStarted)
		fmt.Printf("Session started: %s\n", evt.AgentSessionID)
		s.Update(map[string]interface{}{"events": map[string]interface{}{"metrics_events": true}})
	})

	// Agent tool completed
	app.On("agent_tool.completed", func(s *voice.Session, e voice.Event) {
		evt := e.(*voice.AgentToolCompleted)
		fmt.Printf("  Agent tool completed: %s (%s)\n", evt.AgentToolType, evt.AgentToolID)
		if timedOut, _ := evt.Result["timed_out"].(bool); timedOut {
			fmt.Println("    Timed out -- agent will handle gracefully")
		} else if declined, _ := evt.Result["declined"].(bool); declined {
			fmt.Printf("    User declined: %s\n", evt.Result["decline_reason"])
		} else if evt.AgentToolType == "collect_email" {
			fmt.Printf("    Email collected: %s\n", evt.Result["email_address"])
		}
	})

	// Agent tool failed
	app.On("agent_tool.failed", func(s *voice.Session, e voice.Event) {
		evt := e.(*voice.AgentToolFailed)
		fmt.Printf("  Agent tool failed: %s -- %s\n", evt.AgentToolType, evt.Error)
	})

	// Tool calls
	app.On("tool.called", func(s *voice.Session, e voice.Event) {
		evt := e.(*voice.ToolCall)
		fmt.Printf("  Tool call: %s(%v)\n", evt.Name, evt.Arguments)

		switch evt.Name {
		case "lookup_order":
			orderID, _ := evt.Arguments["order_id"].(string)
			result := lookupOrder(orderID)
			s.SendToolResult(evt.ID, result)

		case "transfer_to_human":
			s.Speak("Let me transfer you to a specialist. One moment please.")
			s.Transfer([]string{"+18005551234"}, "parallel", 30, "")

		case "play_hold_music":
			// In production, read a WAV file and base64-encode it:
			//   data, _ := os.ReadFile("hold_music.wav")
			//   b64 := base64.StdEncoding.EncodeToString(data)
			//   s.Play(b64, false)
			s.Speak("Playing hold music now.")
			s.SendToolResult(evt.ID, map[string]interface{}{"status": "playing_hold_music"})
			fmt.Println("  Playing hold music (non-interruptible)")

		case "escalate":
			reason, _ := evt.Arguments["reason"].(string)
			s.Speak("Let me connect you with a specialist. One moment please.")
			s.Handoff(
				"You are a senior support specialist at Acme Corp. "+
					"You have access to refund and exchange tools. "+
					"Be empathetic and resolve the issue.",
				[]interface{}{lookupOrderTool, transferTool},
				map[string]interface{}{"model": "gpt-4o"},
				fmt.Sprintf("Customer escalated: %s. Review conversation history above.", reason),
			)
			s.SendToolResult(evt.ID, map[string]interface{}{"status": "escalated"})
			fmt.Printf("  Agent handoff: escalated to specialist -- %s\n", reason)

		default:
			if endCall.Match(evt) {
				endCall.Handle(s, evt)
				fmt.Println("  Call ending")
			} else {
				s.SendToolError(evt.ID, fmt.Sprintf("Unknown tool: %s", evt.Name))
			}
		}
	})

	// Voicemail detection
	app.On("voicemail.detected", func(s *voice.Session, e voice.Event) {
		evt := e.(*voice.VoicemailDetected)
		if evt.Result == "machine" {
			fmt.Printf("  Machine detected -- waiting for beep: %s\n", s.CallUUID)
		} else {
			fmt.Printf("  Human answered: %s\n", s.CallUUID)
		}
	})

	// Voicemail beep
	app.On("voicemail.beep", func(s *voice.Session, e voice.Event) {
		evt := e.(*voice.VoicemailBeep)
		fmt.Printf("  Beep detected: freq=%.0fHz\n", evt.FrequencyHz)
		s.Speak("Hi, this is Acme Corp returning your call. Please call us back.")
		s.Hangup()
	})

	// Play completed
	app.On("play.completed", func(s *voice.Session, e voice.Event) {
		fmt.Println("  Play completed -- resuming conversation")
		s.Speak("Thank you for waiting. I'm back.")
	})

	// Agent handoff
	app.On("agent.handoff", func(s *voice.Session, e voice.Event) {
		evt := e.(*voice.AgentHandoff)
		fmt.Printf("  Agent handoff: new agent = %s\n", evt.NewAgent)
	})

	// User idle
	app.On("user.idle", func(s *voice.Session, e voice.Event) {
		evt := e.(*voice.UserIdle)
		fmt.Printf("  User idle: retry=%d, reason=%s\n", evt.RetryCount, evt.Reason)
	})

	// Turn metrics
	app.On("turn.metrics", func(s *voice.Session, e voice.Event) {
		evt := e.(*voice.TurnMetrics)
		fmt.Printf("  Metrics [turn %d]: perceived=%dms stt=%dms turn=%dms llm_ttft=%dms tts_ttfb=%dms method=%s\n",
			evt.TurnNumber, evt.UserPerceivedMs, evt.STTDelayMs, evt.TurnDecisionMs,
			evt.LLMTtftMs, evt.TTSTtfbMs, evt.TurnMethod)
	})

	// Turn completed
	app.On("turn.completed", func(s *voice.Session, e voice.Event) {
		evt := e.(*voice.TurnCompleted)
		prefix := ""
		if evt.AgentFirst {
			prefix = "[agent-first] "
		}
		fmt.Printf("  %sUser:  %s\n", prefix, evt.UserText)
		fmt.Printf("  %sAgent: %s\n", prefix, evt.AgentText)
	})

	// DTMF received
	app.On("user.dtmf", func(s *voice.Session, e voice.Event) {
		evt := e.(*voice.Dtmf)
		fmt.Printf("  DTMF: %s\n", evt.Digit)
		switch evt.Digit {
		case "0":
			s.Speak("Transferring you to an agent.")
			s.Transfer([]string{"+18005551234"}, "parallel", 30, "")
		case "#":
			s.Speak("Goodbye.")
			s.Hangup()
		}
	})

	// DTMF sent
	app.On("dtmf.sent", func(s *voice.Session, e voice.Event) {
		evt := e.(*voice.DtmfSent)
		fmt.Printf("  DTMF sent: %s\n", evt.Digits)
	})

	// Interruption
	app.On("agent.speech_interrupted", func(s *voice.Session, e voice.Event) {
		evt := e.(*voice.Interruption)
		fmt.Printf("  User interrupted: '%s'\n", evt.InterruptedText)
	})

	// User state changed
	app.On("user.state_changed", func(s *voice.Session, e voice.Event) {
		evt := e.(*voice.UserStateChanged)
		fmt.Printf("  User: %s -> %s\n", evt.OldState, evt.NewState)
	})

	// Agent state changed
	app.On("agent.state_changed", func(s *voice.Session, e voice.Event) {
		evt := e.(*voice.AgentStateChanged)
		fmt.Printf("  Agent: %s -> %s\n", evt.OldState, evt.NewState)
	})

	// Session error
	app.On("session.error", func(s *voice.Session, e voice.Event) {
		evt := e.(*voice.ErrorEvent)
		fmt.Printf("  Error [%s]: %s\n", evt.Code, evt.Message)
	})

	// Session ended
	app.On("session.ended", func(s *voice.Session, e voice.Event) {
		evt := e.(*voice.AgentSessionEnded)
		fmt.Printf("Session ended: %ds, %d turns\n", evt.DurationSeconds, evt.TurnCount)
	})

	// Handler errors
	app.OnHandlerError(func(s *voice.Session, e voice.Event, err interface{}) {
		fmt.Printf("  Handler error: %v\n", err)
	})

	log.Printf("Starting VoiceApp on :9000")
	if err := app.Run(":9000"); err != nil {
		log.Fatal(err)
	}
}
