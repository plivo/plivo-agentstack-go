// Config Examples -- All Pipeline Configurations
//
// There is no `mode` field. Behavior is determined entirely by which configs
// (stt, llm, tts) you include when creating the agent:
//
//	+------------------------+------------------------+-----------------+
//	| Config provided        | Pipeline behavior      | You handle      |
//	+------------------------+------------------------+-----------------+
//	| stt + llm + tts        | Full AI pipeline       | Tool calls      |
//	| stt + tts              | Plivo STT + TTS        | Your own LLM    |
//	| stt only               | Plivo STT              | LLM + TTS       |
//	| tts only               | Plivo TTS              | STT + LLM       |
//	| nothing                | Raw audio relay        | Everything      |
//	+------------------------+------------------------+-----------------+
//
// Usage:
//
//	go run ./examples/pipeline_modes [full-ai|customer-llm|stt-only|tts-only|raw-audio]
package main

import (
	"encoding/base64"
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

// =========================================================================
// Example 1: Full AI Pipeline (stt + llm + tts)
// =========================================================================

func createFullAIAgent() (*agent.Agent, error) {
	return plivoClient.Agents.Create(agent.CreateParams{
		AgentName: "Full AI Support Agent",
		STT: map[string]interface{}{
			"provider": "deepgram", "model": "nova-3",
			"language": "en", "api_key": deepgramAPIKey,
		},
		LLM: map[string]interface{}{
			"provider":      "openai",
			"model":         "gpt-4o",
			"api_key":       openaiAPIKey,
			"system_prompt": "You are a helpful support agent.",
			"tools": []interface{}{
				map[string]interface{}{
					"name":        "lookup_order",
					"description": "Look up an order by ID",
					"parameters": map[string]interface{}{
						"type": "object",
						"properties": map[string]interface{}{
							"order_id": map[string]interface{}{"type": "string"},
						},
						"required": []string{"order_id"},
					},
				},
			},
		},
		TTS: map[string]interface{}{
			"provider": "elevenlabs", "voice": "EXAVITQu4vr4xnSDxMaL",
			"api_key": elevenLabsKey,
		},
		WelcomeGreeting: "Hi! How can I help you?",
		WebsocketURL:    "ws://localhost:9000/ws",
	})
}

func fullAIApp() *voice.App {
	app := voice.NewApp()

	app.On("tool.called", func(s *voice.Session, e voice.Event) {
		evt := e.(*voice.ToolCall)
		s.SendToolResult(evt.ID, map[string]interface{}{"status": "shipped", "eta": "Feb 20"})
	})

	app.On("play.completed", func(s *voice.Session, e voice.Event) {
		s.Speak("Thanks for waiting.")
	})

	app.On("turn.completed", func(s *voice.Session, e voice.Event) {
		evt := e.(*voice.TurnCompleted)
		fmt.Printf("  User:  %s\n", evt.UserText)
		fmt.Printf("  Agent: %s\n", evt.AgentText)
	})

	return app
}

// =========================================================================
// Example 2: Customer LLM (stt + tts, no llm)
// =========================================================================

func createCustomerLLMAgent() (*agent.Agent, error) {
	return plivoClient.Agents.Create(agent.CreateParams{
		AgentName: "Customer LLM Agent",
		STT: map[string]interface{}{
			"provider": "deepgram", "model": "nova-3",
			"language": "en", "api_key": deepgramAPIKey,
		},
		// llm: omitted -- you run your own
		TTS: map[string]interface{}{
			"provider": "elevenlabs", "voice": "EXAVITQu4vr4xnSDxMaL",
			"api_key": elevenLabsKey,
		},
		WelcomeGreeting: "Hi! How can I help you?",
		WebsocketURL:    "ws://localhost:9000/ws",
	})
}

func customerLLMApp() *voice.App {
	app := voice.NewApp()

	app.On("user.transcription", func(s *voice.Session, e voice.Event) {
		evt := e.(*voice.Prompt)
		if !evt.IsFinal {
			return
		}
		fmt.Printf("  User said: %s\n", evt.Text)

		// --- YOUR LLM GOES HERE ---
		// Stream each token back via s.SendText(token, false)
		// Signal end: s.SendText("", true)

		reply := fmt.Sprintf("You said: %s", evt.Text)
		s.SendText(reply, true)
	})

	return app
}

// =========================================================================
// Example 3: STT Only (stt, no llm, no tts)
// =========================================================================

func createSTTOnlyAgent() (*agent.Agent, error) {
	return plivoClient.Agents.Create(agent.CreateParams{
		AgentName: "STT Relay Agent",
		STT: map[string]interface{}{
			"provider": "deepgram", "model": "nova-3",
			"language": "en", "api_key": deepgramAPIKey,
		},
		WebsocketURL: "ws://localhost:9000/ws",
	})
}

func sttOnlyApp() *voice.App {
	app := voice.NewApp()

	app.On("user.transcription", func(s *voice.Session, e voice.Event) {
		evt := e.(*voice.Prompt)
		if evt.IsFinal {
			fmt.Printf("  Transcript: %s\n", evt.Text)
		}
	})

	app.On("user.speech_started", func(s *voice.Session, e voice.Event) {
		evt := e.(*voice.VadSpeechStarted)
		fmt.Printf("  Speech started at %dms\n", evt.TimestampMs)
	})

	app.On("user.speech_stopped", func(s *voice.Session, e voice.Event) {
		evt := e.(*voice.VadSpeechStopped)
		fmt.Printf("  Speech stopped after %dms\n", evt.DurationMs)
	})

	return app
}

// =========================================================================
// Example 4: TTS Only (tts, no stt, no llm)
// =========================================================================

func createTTSOnlyAgent() (*agent.Agent, error) {
	return plivoClient.Agents.Create(agent.CreateParams{
		AgentName: "Notification Agent",
		TTS: map[string]interface{}{
			"provider": "elevenlabs", "voice": "EXAVITQu4vr4xnSDxMaL",
			"api_key": elevenLabsKey,
		},
		WelcomeGreeting: "Hello, you have a new notification.",
		WebsocketURL:    "ws://localhost:9000/ws",
	})
}

func ttsOnlyApp() *voice.App {
	app := voice.NewApp()

	app.On("session.started", func(s *voice.Session, e voice.Event) {
		fmt.Printf("  Session started: %s\n", s.AgentSessionID)
	})

	app.On("user.dtmf", func(s *voice.Session, e voice.Event) {
		evt := e.(*voice.Dtmf)
		fmt.Printf("  DTMF: %s\n", evt.Digit)
		switch evt.Digit {
		case "1":
			s.Speak("Your balance is forty two dollars and seventeen cents.")
		case "2":
			s.Speak("Transferring you to an agent.")
			s.Transfer([]string{"+18005551234"}, "parallel", 30, "")
		case "#":
			s.Speak("Goodbye.")
			s.Hangup()
		}
	})

	app.On("session.ended", func(s *voice.Session, e voice.Event) {
		evt := e.(*voice.AgentSessionEnded)
		fmt.Printf("  Session ended: %ds\n", evt.DurationSeconds)
	})

	return app
}

// =========================================================================
// Example 5: Raw Audio Relay (no stt, no llm, no tts)
// =========================================================================

func createRawAudioAgent() (*agent.Agent, error) {
	return plivoClient.Agents.Create(agent.CreateParams{
		AgentName:    "Raw Audio Relay",
		WebsocketURL: "ws://localhost:9000/ws",
	})
}

func rawAudioApp() *voice.App {
	app := voice.NewApp()

	app.On("start", func(s *voice.Session, e voice.Event) {
		evt := e.(*voice.StreamStart)
		s.Data["frames"] = [][]byte{}
		fmt.Printf("  Raw audio: format=%s rate=%d\n", evt.ContentType, evt.SampleRate)
	})

	app.On("media", func(s *voice.Session, e voice.Event) {
		evt := e.(*voice.StreamMedia)
		audioBytes, _ := base64.StdEncoding.DecodeString(evt.Payload)
		frames, _ := s.Data["frames"].([][]byte)
		frames = append(frames, audioBytes)
		s.Data["frames"] = frames
	})

	app.On("dtmf", func(s *voice.Session, e voice.Event) {
		evt := e.(*voice.StreamDtmf)
		fmt.Printf("  DTMF: %s\n", evt.Digit)
		if evt.Digit == "#" {
			s.Hangup()
		}
	})

	return app
}

// =========================================================================
// Run whichever example you want
// =========================================================================

func main() {
	type example struct {
		create func() (*agent.Agent, error)
		app    func() *voice.App
	}

	examples := map[string]example{
		"full-ai":      {createFullAIAgent, fullAIApp},
		"customer-llm": {createCustomerLLMAgent, customerLLMApp},
		"stt-only":     {createSTTOnlyAgent, sttOnlyApp},
		"tts-only":     {createTTSOnlyAgent, ttsOnlyApp},
		"raw-audio":    {createRawAudioAgent, rawAudioApp},
	}

	choice := "full-ai"
	if len(os.Args) > 1 {
		choice = os.Args[1]
	}

	ex, ok := examples[choice]
	if !ok {
		fmt.Println("Usage: go run ./examples/pipeline_modes [full-ai | customer-llm | stt-only | tts-only | raw-audio]")
		os.Exit(1)
	}

	a, err := ex.create()
	if err != nil {
		log.Fatalf("Failed to create agent: %v", err)
	}
	fmt.Printf("Agent created: %s  (example: %s)\n", a.AgentUUID, choice)

	voiceApp := ex.app()
	log.Printf("Starting VoiceApp on :9000")
	if err := voiceApp.Run(":9000"); err != nil {
		log.Fatal(err)
	}
}
