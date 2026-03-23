package voice

import (
	"encoding/json"
	"log"
	"sync"

	"github.com/gorilla/websocket"
)

// Session is the per-connection handle passed to every event handler.
// All methods are goroutine-safe — they enqueue messages to a buffered channel.
type Session struct {
	CallUUID       string
	AgentSessionID string
	StreamID       string
	Data           map[string]interface{}

	conn   *websocket.Conn
	sendCh chan []byte
	done   chan struct{}
	once   sync.Once
}

func newSession(conn *websocket.Conn) *Session {
	s := &Session{
		Data:   make(map[string]interface{}),
		conn:   conn,
		sendCh: make(chan []byte, 256),
		done:   make(chan struct{}),
	}
	go s.writePump()
	return s
}

func (s *Session) writePump() {
	defer s.once.Do(func() { close(s.done) })
	for {
		select {
		case msg, ok := <-s.sendCh:
			if !ok {
				return
			}
			if err := s.conn.WriteMessage(websocket.TextMessage, msg); err != nil {
				log.Printf("plivo-agent: write error for session %s: %v", s.AgentSessionID, err)
				return
			}
		case <-s.done:
			return
		}
	}
}

func (s *Session) enqueue(msg interface{}) {
	data, err := json.Marshal(msg)
	if err != nil {
		log.Printf("plivo-agent: marshal error: %v", err)
		return
	}
	select {
	case s.sendCh <- data:
	default:
		log.Printf("plivo-agent: send buffer full for session %s, dropping message", s.AgentSessionID)
	}
}

func (s *Session) close() {
	s.once.Do(func() { close(s.done) })
}

// --- Managed mode (pipeline) ---

// SendToolResult sends a tool.result response.
func (s *Session) SendToolResult(toolCallID string, result interface{}) {
	s.enqueue(map[string]interface{}{
		"type":   "tool.result",
		"id":     toolCallID,
		"result": result,
	})
}

// SendToolError sends a tool.error response.
func (s *Session) SendToolError(toolCallID string, errMsg string) {
	s.enqueue(map[string]interface{}{
		"type":  "tool.error",
		"id":    toolCallID,
		"error": errMsg,
	})
}

// --- Text mode (BYOLLM) ---

// SendText streams an LLM token to the platform for TTS.
func (s *Session) SendText(token string, last bool) {
	s.enqueue(map[string]interface{}{
		"type":  "text",
		"token": token,
		"last":  last,
	})
}

// ExtendWait extends the idle timeout.
func (s *Session) ExtendWait() {
	s.enqueue(map[string]interface{}{
		"type": "agent_session.extend_wait",
	})
}

// SendRaw sends an arbitrary JSON message.
func (s *Session) SendRaw(msg map[string]interface{}) {
	s.enqueue(msg)
}

// --- Audio mode (Plivo audio streaming protocol) ---

// SendMedia sends audio data to the caller.
func (s *Session) SendMedia(payloadB64 string, contentType string, sampleRate int) {
	if contentType == "" {
		contentType = "audio/x-mulaw"
	}
	if sampleRate == 0 {
		sampleRate = 8000
	}
	s.enqueue(map[string]interface{}{
		"event": "playAudio",
		"media": map[string]interface{}{
			"contentType": contentType,
			"sampleRate":  sampleRate,
			"payload":     payloadB64,
		},
	})
}

// SendCheckpoint marks a playback position in the audio queue.
func (s *Session) SendCheckpoint(name string) {
	s.enqueue(map[string]interface{}{
		"event":    "checkpoint",
		"streamId": s.StreamID,
		"name":     name,
	})
}

// ClearAudio clears all queued audio on the Plivo side.
func (s *Session) ClearAudio() {
	s.enqueue(map[string]interface{}{
		"event":    "clearAudio",
		"streamId": s.StreamID,
	})
}

// --- Session control (all modes) ---

// Update updates session config mid-call.
func (s *Session) Update(config map[string]interface{}) {
	msg := map[string]interface{}{"type": "agent_session.update"}
	for k, v := range config {
		msg[k] = v
	}
	s.enqueue(msg)
}

// Inject injects context into the LLM conversation.
func (s *Session) Inject(content string) {
	s.enqueue(map[string]interface{}{
		"type":    "agent_session.inject",
		"content": content,
	})
}

// Handoff hands off to a different agent persona mid-call.
// Atomically updates system_prompt, tools, and optionally the LLM model.
// If summary is provided, it's injected as context for the new agent.
func (s *Session) Handoff(systemPrompt string, tools []interface{}, llm map[string]interface{}, summary string) {
	config := map[string]interface{}{
		"system_prompt": systemPrompt,
	}
	if tools != nil {
		config["tools"] = tools
	}
	if llm != nil {
		config["llm"] = llm
	}
	s.Update(config)
	if summary != "" {
		s.Inject(summary)
	}
}

// Speak synthesizes text to the caller via the session's TTS provider.
func (s *Session) Speak(text string) {
	s.enqueue(map[string]interface{}{
		"type": "agent_session.speak",
		"text": text,
	})
}

// Play plays base64-encoded audio data through the call.
// Set allowInterruption to true to let user speech interrupt playback (default behavior).
// The platform defaults to allowing interruption, so pass true for normal usage.
func (s *Session) Play(audioDataB64 string, allowInterruption bool) {
	msg := map[string]interface{}{
		"type":       "agent_session.play",
		"audio_data": audioDataB64,
	}
	if !allowInterruption {
		msg["allow_interruption"] = false
	}
	s.enqueue(msg)
}

// Transfer transfers the call to one or more destinations.
// Pass an empty callerID to omit it from the message.
func (s *Session) Transfer(destination []string, dialMode string, timeout int, callerID string) {
	if dialMode == "" {
		dialMode = "parallel"
	}
	if timeout == 0 {
		timeout = 30
	}
	msg := map[string]interface{}{
		"type":        "agent_session.transfer",
		"destination": destination,
		"dial_mode":   dialMode,
		"timeout":     timeout,
	}
	if callerID != "" {
		msg["caller_id"] = callerID
	}
	s.enqueue(msg)
}

// SendDtmf sends DTMF digits to the call (e.g., for IVR navigation).
func (s *Session) SendDtmf(digits string) {
	s.enqueue(map[string]interface{}{
		"type":   "agent_session.send_dtmf",
		"digits": digits,
	})
}

// Hangup ends the call.
func (s *Session) Hangup() {
	s.enqueue(map[string]interface{}{
		"type": "agent_session.hangup",
	})
}

// --- Background audio ---

// PlayBackground plays or switches background audio.
func (s *Session) PlayBackground(sound string, volume float64, loop bool) {
	if volume == 0 {
		volume = 0.5
	}
	s.enqueue(map[string]interface{}{
		"type":   "audio.mix",
		"sound":  sound,
		"volume": volume,
		"loop":   loop,
	})
}

// StopBackground stops background audio mixing.
func (s *Session) StopBackground() {
	s.enqueue(map[string]interface{}{
		"type":    "audio.mix_enable",
		"enabled": false,
	})
}
