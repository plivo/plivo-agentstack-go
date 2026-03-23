// Multi-Party Example -- Conference Calls with AI Agent
//
// Config: stt + llm + tts, participant_mode="multi"
//
// Uses Plivo Multi-Party Conferences (MPC) to support 3+ participants.
// The AI agent joins as a conference participant alongside human callers.
//
// Features demonstrated:
//   - Multi-party agent creation
//   - Adding participants mid-call via Dial
//   - Warm transfer pattern (add human agent, AI drops)
//   - DTMF send via LLM tool call (IVR navigation in MPC)
//
// Usage:
//
//	go run ./examples/multi_party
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
	plivoAuthID    = os.Getenv("PLIVO_AUTH_ID")
	plivoAuthToken = os.Getenv("PLIVO_AUTH_TOKEN")
	deepgramAPIKey = os.Getenv("DEEPGRAM_API_KEY")
	openaiAPIKey   = os.Getenv("OPENAI_API_KEY")
	elevenLabsKey  = os.Getenv("ELEVENLABS_API_KEY")
)

var client = plivoagent.NewClient(plivoAuthID, plivoAuthToken)

var sendDtmfTool = map[string]interface{}{
	"name":        "send_dtmf",
	"description": "Send DTMF digits on the call (e.g. to navigate an IVR menu)",
	"parameters": map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"digits": map[string]interface{}{"type": "string", "description": "DTMF digits to send (0-9, *, #)"},
		},
		"required": []string{"digits"},
	},
}

var transferToHumanTool = map[string]interface{}{
	"name":        "transfer_to_human",
	"description": "Add a human agent to the conference for a warm transfer",
	"parameters": map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"reason": map[string]interface{}{"type": "string", "description": "Reason for transfer"},
		},
		"required": []string{"reason"},
	},
}

var addParticipantTool = map[string]interface{}{
	"name":        "add_participant",
	"description": "Add another person to the conference call",
	"parameters": map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"number": map[string]interface{}{"type": "string", "description": "Phone number to dial"},
		},
		"required": []string{"number"},
	},
}

func initAgent() {
	a, err := client.Agents.Create(agent.CreateParams{
		AgentName:       "Acme Conference Agent",
		ParticipantMode: "multi",
		STT: map[string]interface{}{
			"provider": "deepgram", "model": "nova-3",
			"language": "en", "api_key": deepgramAPIKey,
		},
		LLM: map[string]interface{}{
			"provider":      "openai",
			"model":         "gpt-4o",
			"api_key":       openaiAPIKey,
			"system_prompt": "You are a conference call moderator for Acme Corp. You can add participants to the call and transfer to human agents. Be concise -- this is a phone call.",
			"tools":         []interface{}{transferToHumanTool, addParticipantTool, sendDtmfTool},
		},
		TTS: map[string]interface{}{
			"provider": "elevenlabs", "voice": "EXAVITQu4vr4xnSDxMaL",
			"model": "eleven_flash_v2_5", "api_key": elevenLabsKey,
		},
		WelcomeGreeting: "Welcome to the Acme conference line. How can I help?",
		WebsocketURL:    "ws://localhost:9000/ws",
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

	app.On("tool.called", func(s *voice.Session, e voice.Event) {
		evt := e.(*voice.ToolCall)
		fmt.Printf("  Tool call: %s(%v)\n", evt.Name, evt.Arguments)

		switch evt.Name {
		case "add_participant":
			number, _ := evt.Arguments["number"].(string)
			_, err := client.Calls.Dial(s.CallUUID, call.DialParams{
				Targets: []call.DialTarget{{Number: number}},
			})
			if err != nil {
				s.SendToolError(evt.ID, fmt.Sprintf("Dial failed: %v", err))
				return
			}
			s.SendToolResult(evt.ID, map[string]interface{}{"status": "dialing", "number": number})
			fmt.Printf("  Dialing %s into conference\n", number)

		case "transfer_to_human":
			s.Speak("Let me connect you with a human agent. One moment.")
			_, err := client.Calls.Dial(s.CallUUID, call.DialParams{
				Targets: []call.DialTarget{{Number: "+18005551234"}},
			})
			if err != nil {
				s.SendToolError(evt.ID, fmt.Sprintf("Dial failed: %v", err))
				return
			}
			s.SendToolResult(evt.ID, map[string]interface{}{"status": "transferring"})
			fmt.Println("  Warm transfer: dialing human agent into conference")

		case "send_dtmf":
			digits, _ := evt.Arguments["digits"].(string)
			s.SendDtmf(digits)
			s.SendToolResult(evt.ID, map[string]interface{}{"status": "sent", "digits": digits})
			fmt.Printf("  Sending DTMF: %s\n", digits)

		default:
			s.SendToolError(evt.ID, fmt.Sprintf("Unknown tool: %s", evt.Name))
		}
	})

	app.On("participant.added", func(s *voice.Session, e voice.Event) {
		evt := e.(*voice.ParticipantAdded)
		fmt.Printf("  Participant joined: member=%s role=%s target=%s\n",
			evt.MemberID, evt.Role, evt.Target)

		if evt.Role == "agent" {
			s.Speak("I've connected you with a specialist. I'll leave you to it. Goodbye!")
			s.Hangup()
		}
	})

	app.On("participant.removed", func(s *voice.Session, e voice.Event) {
		evt := e.(*voice.ParticipantRemoved)
		fmt.Printf("  Participant left: member=%s role=%s\n", evt.MemberID, evt.Role)
	})

	app.On("turn.completed", func(s *voice.Session, e voice.Event) {
		evt := e.(*voice.TurnCompleted)
		fmt.Printf("  User:  %s\n", evt.UserText)
		fmt.Printf("  Agent: %s\n", evt.AgentText)
	})

	app.On("user.dtmf", func(s *voice.Session, e voice.Event) {
		evt := e.(*voice.Dtmf)
		fmt.Printf("  DTMF: %s\n", evt.Digit)
	})

	app.On("dtmf.sent", func(s *voice.Session, e voice.Event) {
		evt := e.(*voice.DtmfSent)
		fmt.Printf("  DTMF sent: %s\n", evt.Digits)
	})

	app.On("agent.speech_interrupted", func(s *voice.Session, e voice.Event) {
		evt := e.(*voice.Interruption)
		fmt.Printf("  User interrupted: '%s'\n", evt.InterruptedText)
	})

	app.On("session.error", func(s *voice.Session, e voice.Event) {
		evt := e.(*voice.ErrorEvent)
		fmt.Printf("  Error [%s]: %s\n", evt.Code, evt.Message)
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
