// Audio Stream Example -- Full DIY Pipeline (Plivo Audio Streaming Protocol)
//
// Config: no stt/llm/tts (raw audio relay, you handle everything)
//
// Plivo is just the telephony bridge. You get raw audio frames and handle
// everything yourself: STT, LLM, TTS, VAD, turn detection.
//
// Features demonstrated:
//   - Full Plivo Audio Streaming protocol compatibility
//   - Audio echo bot (buffers audio, plays it back)
//   - Checkpoint events for playback tracking
//   - clearAudio for interruption
//
// Usage:
//
//	go run ./examples/audio_stream
package main

import (
	"fmt"
	"log"
	"os"
	"time"

	plivoagent "github.com/plivo/plivo-agentstack-go"
	"github.com/plivo/plivo-agentstack-go/agent"
	"github.com/plivo/plivo-agentstack-go/voice"
)

var callbackHost = envOrDefault("CALLBACK_HOST", "http://localhost:9001")

func envOrDefault(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

var plivoClient = plivoagent.NewClient("", "")

func initAgent() {
	a, err := plivoClient.Agents.Create(agent.CreateParams{
		AgentName:    "Audio Echo Bot",
		AudioFormat:  "mulaw_8k",
		WebsocketURL: "ws://localhost:9000/ws",
		Stream: map[string]interface{}{
			"extra_headers": map[string]interface{}{"userId": "12345", "tenant": "acme"},
		},
		Callbacks: map[string]interface{}{
			"hangup":    map[string]interface{}{"url": callbackHost + "/callbacks/hangup", "method": "POST"},
			"recording": map[string]interface{}{"url": callbackHost + "/callbacks/recording", "method": "POST"},
			"ring":      map[string]interface{}{"url": callbackHost + "/callbacks/ring", "method": "POST"},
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

	// Platform session started
	app.On("session.started", func(s *voice.Session, e voice.Event) {
		fmt.Printf("Session started: %s\n", s.AgentSessionID)
	})

	// Plivo stream started -- receive audio stream metadata
	app.On("start", func(s *voice.Session, e voice.Event) {
		evt := e.(*voice.StreamStart)
		s.Data["echo_buffer"] = []string{}
		s.Data["echo_playing"] = false
		s.Data["encoding"] = evt.ContentType
		s.Data["sample_rate"] = evt.SampleRate

		fmt.Printf("Stream started: streamId=%s callId=%s format=%s rate=%d\n",
			evt.StreamID, evt.CallID, evt.ContentType, evt.SampleRate)
	})

	// Audio chunk received (~20ms of audio)
	app.On("media", func(s *voice.Session, e voice.Event) {
		evt := e.(*voice.StreamMedia)

		// Buffer incoming audio chunks
		buffer, _ := s.Data["echo_buffer"].([]string)
		buffer = append(buffer, evt.Payload)
		s.Data["echo_buffer"] = buffer

		playing, _ := s.Data["echo_playing"].(bool)

		// After collecting enough chunks (~2 seconds), play them back
		if len(buffer) >= 100 && !playing {
			s.Data["echo_playing"] = true
			fmt.Printf("  Playing echo: %d chunks\n", len(buffer))

			encoding, _ := s.Data["encoding"].(string)
			if encoding == "" {
				encoding = "audio/x-mulaw"
			}
			sampleRate, _ := s.Data["sample_rate"].(int)
			if sampleRate == 0 {
				sampleRate = 8000
			}

			for _, chunkB64 := range buffer {
				s.SendMedia(chunkB64, encoding, sampleRate)
				time.Sleep(20 * time.Millisecond) // 20ms pacing
			}

			// Place a checkpoint so we know when echo playback is done
			s.SendCheckpoint("echo-complete")
			s.Data["echo_buffer"] = []string{}
			s.Data["echo_playing"] = false
		}
	})

	// DTMF digit detected
	app.On("dtmf", func(s *voice.Session, e voice.Event) {
		evt := e.(*voice.StreamDtmf)
		fmt.Printf("  DTMF: %s\n", evt.Digit)

		switch evt.Digit {
		case "*":
			fmt.Println("  Clearing audio queue...")
			s.ClearAudio()
		case "#":
			s.Hangup()
		}
	})

	// Checkpoint reached
	app.On("playedStream", func(s *voice.Session, e voice.Event) {
		evt := e.(*voice.PlayedStream)
		fmt.Printf("  Checkpoint reached: %s\n", evt.Name)
	})

	// Audio queue cleared
	app.On("clearedAudio", func(s *voice.Session, e voice.Event) {
		fmt.Println("  Audio cleared")
	})

	// Session error
	app.On("session.error", func(s *voice.Session, e voice.Event) {
		evt := e.(*voice.ErrorEvent)
		fmt.Printf("  Error [%s]: %s\n", evt.Code, evt.Message)
	})

	// Plivo stream stopped
	app.On("stop", func(s *voice.Session, e voice.Event) {
		fmt.Println("Stream stopped")
	})

	// Platform session ended
	app.On("session.ended", func(s *voice.Session, e voice.Event) {
		evt := e.(*voice.AgentSessionEnded)
		fmt.Printf("Session ended: %ds\n", evt.DurationSeconds)
	})

	log.Printf("Starting VoiceApp on :9000")
	if err := app.Run(":9000"); err != nil {
		log.Fatal(err)
	}
}
