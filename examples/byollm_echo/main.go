// Minimal BYOLLM echo test -- no external LLM needed.
//
// Receives transcription prompts from Plivo, echoes them back as text tokens.
// This lets you trace the full STT -> customer WS -> TTS flow with fake API keys.
//
// Usage:
//
//	go run ./examples/byollm_echo
package main

import (
	"fmt"
	"log"

	"github.com/plivo/plivo-agentstack-go/voice"
)

func main() {
	app := voice.NewApp()

	app.On("session.started", func(s *voice.Session, e voice.Event) {
		evt := e.(*voice.AgentSessionStarted)
		fmt.Printf("[STARTED] session=%s call=%s\n", evt.AgentSessionID, evt.CallID)
	})

	app.On("user.transcription", func(s *voice.Session, e voice.Event) {
		evt := e.(*voice.Prompt)
		fmt.Printf("[PROMPT] text='%s' is_final=%v\n", evt.Text, evt.IsFinal)

		if evt.IsFinal && evt.Text != "" {
			reply := fmt.Sprintf("You said: %s", evt.Text)
			s.SendText(reply, true)
			fmt.Printf("[REPLY] %s\n", reply)
		}
	})

	app.On("agent.speech_interrupted", func(s *voice.Session, e voice.Event) {
		evt := e.(*voice.Interruption)
		fmt.Printf("[INTERRUPTION] text='%s'\n", evt.InterruptedText)
	})

	app.On("session.error", func(s *voice.Session, e voice.Event) {
		evt := e.(*voice.ErrorEvent)
		fmt.Printf("[ERROR] code=%s message=%s\n", evt.Code, evt.Message)
	})

	app.On("session.ended", func(s *voice.Session, e voice.Event) {
		evt := e.(*voice.AgentSessionEnded)
		fmt.Printf("[ENDED] duration=%ds\n", evt.DurationSeconds)
	})

	fmt.Println("Starting BYOLLM echo server on ws://0.0.0.0:9000")
	if err := app.Run(":9000"); err != nil {
		log.Fatal(err)
	}
}
