// Metrics & Observability Example -- Comprehensive Latency Monitoring
//
// Config: stt + llm + tts (full pipeline)
//
// Demonstrates all diagnostic events and metrics fields available for
// monitoring pipeline performance.
//
// Events shown:
//   - turn.metrics         -- per-turn latency chain + full provider stats
//   - turn.completed       -- transcript snapshot per turn
//   - user.turn_completed  -- turn detection trigger
//   - user.speech_started / user.speech_stopped -- VAD with inference stats
//   - user.idle            -- user silence detection
//   - user.backchannel     -- adaptive interruption classification
//   - session.usage        -- cumulative per-model usage breakdown
//
// Usage:
//
//	go run ./examples/metrics
package main

import (
	"fmt"
	"log"
	"os"
	"strings"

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

func initAgent() {
	a, err := plivoClient.Agents.Create(agent.CreateParams{
		AgentName: "Metrics Observer",
		STT: map[string]interface{}{
			"provider": "deepgram", "model": "nova-3",
			"language": "en", "api_key": deepgramAPIKey,
		},
		LLM: map[string]interface{}{
			"provider":      "openai",
			"model":         "gpt-4o",
			"api_key":       openaiAPIKey,
			"system_prompt": "You are a helpful assistant. Keep responses brief.",
			"tools":         []interface{}{},
		},
		TTS: map[string]interface{}{
			"provider": "elevenlabs", "voice": "EXAVITQu4vr4xnSDxMaL",
			"model": "eleven_flash_v2_5", "api_key": elevenLabsKey,
		},
		WelcomeGreeting: "Hi! Say something and I'll show you the latency breakdown.",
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
		fmt.Println("Enabling all diagnostic events...")
		s.Update(map[string]interface{}{
			"events": map[string]interface{}{
				"metrics_events": true,
				"vad_events":     true,
				"turn_events":    true,
			},
		})
	})

	// Per-turn latency breakdown
	app.On("turn.metrics", func(s *voice.Session, e voice.Event) {
		evt := e.(*voice.TurnMetrics)
		perceived := evt.UserPerceivedMs
		stt := evt.STTDelayMs
		turn := evt.TurnDecisionMs
		llm := evt.LLMTtftMs
		tts := evt.TTSTtfbMs

		separator := strings.Repeat("=", 60)
		fmt.Printf("\n%s\n", separator)
		interrupted := ""
		if evt.Interrupted {
			interrupted = " (interrupted)"
		}
		fmt.Printf("  TURN %d METRICS%s\n", evt.TurnNumber, interrupted)
		fmt.Printf("%s\n", separator)

		fmt.Printf("  User perceived latency:  %dms\n", perceived)
		fmt.Println("\n  Server latency chain:")
		fmt.Printf("  +- STT delay:            %dms\n", stt)
		fmt.Printf("  +- Turn decision:        %dms\n", turn)
		fmt.Printf("  +- LLM TTFT:             %dms\n", llm)
		fmt.Printf("  +- TTS pipeline:         %dms\n", tts)

		if perceived > 0 {
			fmt.Println("\n  Budget breakdown:")
			fmt.Printf("    STT:  %5.1f%%\n", float64(stt)/float64(perceived)*100)
			fmt.Printf("    Turn: %5.1f%%\n", float64(turn)/float64(perceived)*100)
			fmt.Printf("    LLM:  %5.1f%%\n", float64(llm)/float64(perceived)*100)
			fmt.Printf("    TTS:  %5.1f%%\n", float64(tts)/float64(perceived)*100)
		}

		if evt.TurnMethod != "" {
			fmt.Printf("\n  Turn method:     %s\n", evt.TurnMethod)
		}
		if evt.TurnProbability > 0 {
			fmt.Printf("  Turn confidence: %.2f\n", evt.TurnProbability)
		}

		if evt.LLMModel != "" {
			fmt.Printf("\n  LLM (%s/%s):\n", evt.LLMProvider, evt.LLMModel)
			fmt.Printf("    Tokens:        %dp / %dc (%d total)\n",
				evt.LLMPromptTokens, evt.LLMCompletionTokens, evt.LLMTotalTokens)
			if evt.LLMTokensPerSecond > 0 {
				fmt.Printf("    Throughput:    %.1f tok/s\n", evt.LLMTokensPerSecond)
			}
			if evt.LLMCacheHitRatio > 0 {
				fmt.Printf("    Cache ratio:   %.2f\n", evt.LLMCacheHitRatio)
			}
		}

		if evt.NumInterruptions > 0 {
			fmt.Printf("\n  Interruptions:   %d\n", evt.NumInterruptions)
		}

		fmt.Printf("%s\n\n", separator)
	})

	// Turn completed
	app.On("turn.completed", func(s *voice.Session, e voice.Event) {
		evt := e.(*voice.TurnCompleted)
		prefix := ""
		if evt.AgentFirst {
			prefix = "[agent-first] "
		}
		fmt.Printf("  %sTurn %d:\n", prefix, evt.TurnNumber)
		fmt.Printf("    User:  %s\n", evt.UserText)
		fmt.Printf("    Agent: %s\n", evt.AgentText)
	})

	// Turn detection
	app.On("user.turn_completed", func(s *voice.Session, e voice.Event) {
		evt := e.(*voice.TurnDetected)
		fmt.Printf("  Turn detected: trigger=%s duration=%dms\n", evt.Trigger, evt.DurationMs)
	})

	// VAD speech started
	app.On("user.speech_started", func(s *voice.Session, e voice.Event) {
		evt := e.(*voice.VadSpeechStarted)
		fmt.Printf("  VAD started: at %dms\n", evt.TimestampMs)
	})

	// VAD speech stopped
	app.On("user.speech_stopped", func(s *voice.Session, e voice.Event) {
		evt := e.(*voice.VadSpeechStopped)
		fmt.Printf("  VAD stopped: at %dms spoke=%dms\n", evt.TimestampMs, evt.DurationMs)
	})

	// User idle
	app.On("user.idle", func(s *voice.Session, e voice.Event) {
		evt := e.(*voice.UserIdle)
		fmt.Printf("  User idle: retry=%d, reason=%s\n", evt.RetryCount, evt.Reason)
	})

	// Backchannel
	app.On("user.backchannel", func(s *voice.Session, e voice.Event) {
		evt := e.(*voice.UserBackchannel)
		label := "backchannel"
		if evt.IsInterruption {
			label = "INTERRUPTION"
		}
		fmt.Printf("  Backchannel: %s prob=%.2f delay=%.0fms\n",
			label, evt.Probability, evt.DetectionDelayMs)
	})

	// Session usage
	app.On("session.usage", func(s *voice.Session, e voice.Event) {
		evt := e.(*voice.SessionUsage)
		if len(evt.Models) == 0 {
			return
		}
		var parts []string
		for _, m := range evt.Models {
			model, _ := m.(map[string]interface{})
			if model == nil {
				continue
			}
			t, _ := model["type"].(string)
			provider, _ := model["provider"].(string)
			modelName, _ := model["model"].(string)
			switch t {
			case "llm_usage":
				inputTokens, _ := model["input_tokens"].(float64)
				outputTokens, _ := model["output_tokens"].(float64)
				parts = append(parts, fmt.Sprintf("LLM(%s/%s): %.0fin/%.0fout",
					provider, modelName, inputTokens, outputTokens))
			case "tts_usage":
				chars, _ := model["characters_count"].(float64)
				parts = append(parts, fmt.Sprintf("TTS(%s/%s): %.0f chars",
					provider, modelName, chars))
			case "stt_usage":
				audioDur, _ := model["audio_duration"].(float64)
				parts = append(parts, fmt.Sprintf("STT(%s/%s): %.1fs",
					provider, modelName, audioDur))
			}
		}
		if len(parts) > 0 {
			fmt.Printf("  Usage: %s\n", strings.Join(parts, " | "))
		}
	})

	// Interruption
	app.On("agent.speech_interrupted", func(s *voice.Session, e voice.Event) {
		evt := e.(*voice.Interruption)
		fmt.Printf("  Interruption: '%s'\n", evt.InterruptedText)
	})

	// State changes
	app.On("user.state_changed", func(s *voice.Session, e voice.Event) {
		evt := e.(*voice.UserStateChanged)
		fmt.Printf("  User state: %s -> %s\n", evt.OldState, evt.NewState)
	})

	app.On("agent.state_changed", func(s *voice.Session, e voice.Event) {
		evt := e.(*voice.AgentStateChanged)
		fmt.Printf("  Agent state: %s -> %s\n", evt.OldState, evt.NewState)
	})

	app.On("session.error", func(s *voice.Session, e voice.Event) {
		evt := e.(*voice.ErrorEvent)
		fmt.Printf("  Error [%s]: %s\n", evt.Code, evt.Message)
	})

	app.On("session.ended", func(s *voice.Session, e voice.Event) {
		evt := e.(*voice.AgentSessionEnded)
		fmt.Printf("\nSession ended: %ds, %d turns\n", evt.DurationSeconds, evt.TurnCount)
	})

	log.Printf("Starting VoiceApp on :9000")
	if err := app.Run(":9000"); err != nil {
		log.Fatal(err)
	}
}
