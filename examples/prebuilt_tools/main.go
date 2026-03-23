// Prebuilt Tools Example -- Agent Tools + Simple Tools
//
// Config: stt + llm + tts (full pipeline)
//
// Demonstrates all prebuilt tools that ship with the SDK:
//
// Agent tools (server-side sub-agents for multi-turn collection):
//   - CollectEmail, CollectAddress, CollectPhone, CollectName,
//     CollectDOB, CollectDigits, CollectCreditCard
//
// Simple tools (single-shot, customer-side):
//   - EndCall, SendDtmfTool, WarmTransfer
//
// Usage:
//
//	go run ./examples/prebuilt_tools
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

var client = plivoagent.NewClient("", "")

// --- Initialize tools ---

// Agent tools: server handles multi-turn collection automatically.
var (
	collectEmail   = voice.NewCollectEmail()
	collectAddress = voice.NewCollectAddress()
	collectPhone   = voice.NewCollectPhone()
	collectName    = voice.NewCollectName(true, true, false, false)
	collectDOB     = voice.NewCollectDOB(false)
	collectPIN     = voice.NewCollectDigits(4, "PIN")
	collectCard    = voice.NewCollectCreditCard()
)

// Simple tools: customer handles tool calls directly.
var (
	endCall  = voice.NewEndCall("Thanks for calling Acme Corp. Have a great day!")
	sendDtmf = voice.NewSendDtmfTool()
	transfer = voice.NewWarmTransfer("+18005551234",
		voice.WithHoldMessage("Connecting you now. One moment."))
)

func buildSystemPrompt() string {
	return "You are a customer service agent for Acme Corp. " +
		"You help customers with orders, account updates, and general inquiries.\n\n" +
		collectEmail.PromptHint() + "\n" +
		collectAddress.PromptHint() + "\n" +
		collectPhone.PromptHint() + "\n" +
		collectName.PromptHint() + "\n" +
		collectDOB.PromptHint() + "\n" +
		collectPIN.PromptHint() + "\n" +
		collectCard.PromptHint() + "\n\n" +
		transfer.Instructions + "\n\n" +
		endCall.Instructions
}

func initAgent() {
	a, err := client.Agents.Create(agent.CreateParams{
		AgentName: "Prebuilt Tools Demo",
		STT: map[string]interface{}{
			"provider": "deepgram", "model": "nova-3",
			"language": "en", "api_key": deepgramAPIKey,
		},
		LLM: map[string]interface{}{
			"provider":      "openai",
			"model":         "gpt-4o",
			"api_key":       openaiAPIKey,
			"system_prompt": buildSystemPrompt(),
			"tools":         []interface{}{endCall.Tool, sendDtmf.Tool, transfer.Tool},
		},
		TTS: map[string]interface{}{
			"provider": "elevenlabs", "voice": "EXAVITQu4vr4xnSDxMaL",
			"model": "eleven_flash_v2_5", "api_key": elevenLabsKey,
		},
		WelcomeGreeting: "Hi! Welcome to Acme Corp. How can I help you today?",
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

	// Agent tool started
	app.On("agent_tool.started", func(s *voice.Session, e voice.Event) {
		evt := e.(*voice.AgentToolStarted)
		fmt.Printf("  Agent tool started: %s (%s)\n", evt.AgentToolType, evt.AgentToolID)
	})

	// Agent tool completed
	app.On("agent_tool.completed", func(s *voice.Session, e voice.Event) {
		evt := e.(*voice.AgentToolCompleted)
		toolType := evt.AgentToolType
		result := evt.Result
		fmt.Printf("  Agent tool completed: %s (%s)\n", toolType, evt.AgentToolID)

		if timedOut, _ := result["timed_out"].(bool); timedOut {
			fmt.Println("    Timed out")
			return
		}
		if declined, _ := result["declined"].(bool); declined {
			fmt.Printf("    Declined: %s\n", result["decline_reason"])
			return
		}

		switch toolType {
		case "collect_email":
			fmt.Printf("    Email: %s\n", result["email_address"])
		case "collect_address":
			fmt.Printf("    Address: %s, %s\n", result["street_address"], result["locality"])
		case "collect_phone":
			fmt.Printf("    Phone: %s\n", result["phone_number"])
		case "collect_name":
			fmt.Printf("    Name: %s %s\n", result["first_name"], result["last_name"])
		case "collect_dob":
			fmt.Printf("    DOB: %s\n", result["date_of_birth"])
		case "collect_digits":
			fmt.Printf("    Digits: %s\n", result["digits"])
		case "collect_credit_card":
			cardNum, _ := result["card_number"].(string)
			last4 := ""
			if len(cardNum) >= 4 {
				last4 = cardNum[len(cardNum)-4:]
			}
			fmt.Printf("    Card: %s ****%s, exp %s\n", result["issuer"], last4, result["expiration_date"])
		}
	})

	// Agent tool failed
	app.On("agent_tool.failed", func(s *voice.Session, e voice.Event) {
		evt := e.(*voice.AgentToolFailed)
		fmt.Printf("  Agent tool failed: %s -- %s\n", evt.AgentToolType, evt.Error)
	})

	// Simple tool calls
	app.On("tool.called", func(s *voice.Session, e voice.Event) {
		evt := e.(*voice.ToolCall)

		if endCall.Match(evt) {
			reason := endCall.Handle(s, evt)
			fmt.Printf("  Call ending: %s\n", reason)
		} else if sendDtmf.Match(evt) {
			digits := sendDtmf.Handle(s, evt)
			fmt.Printf("  DTMF sent: %s\n", digits)
		} else if transfer.Match(evt) {
			reason := transfer.Handle(s, evt)
			fmt.Printf("  Transferring: %s\n", reason)
		} else {
			s.SendToolError(evt.ID, fmt.Sprintf("Unknown tool: %s", evt.Name))
			fmt.Printf("  Unknown tool: %s\n", evt.Name)
		}
	})

	app.On("turn.completed", func(s *voice.Session, e voice.Event) {
		evt := e.(*voice.TurnCompleted)
		fmt.Printf("  User:  %s\n", evt.UserText)
		fmt.Printf("  Agent: %s\n", evt.AgentText)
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
