package voice

import "encoding/json"

// Event is the interface implemented by all typed events.
type Event interface {
	EventType() string
}

// AgentSessionStarted is sent when a session starts.
type AgentSessionStarted struct {
	Type           string `json:"type"`
	AgentSessionID string `json:"agent_session_id"`
	CallID         string `json:"call_id"`
	Caller         string `json:"caller,omitempty"`
	Callee         string `json:"callee,omitempty"`
	AgentID        string `json:"agent_id,omitempty"`
	AudioFormat    string `json:"audio_format,omitempty"`
	SampleRate     int    `json:"sample_rate,omitempty"`
	Channels       int    `json:"channels,omitempty"`
	FrameSizeMs    int    `json:"frame_size_ms,omitempty"`
	PLCEnabled     bool   `json:"plc_enabled,omitempty"`
}

func (e *AgentSessionStarted) EventType() string { return "session.started" }

// ToolCall is sent when the LLM invokes a tool.
type ToolCall struct {
	Type      string                 `json:"type"`
	ID        string                 `json:"id"`
	Name      string                 `json:"name"`
	Arguments map[string]interface{} `json:"arguments"`
}

func (e *ToolCall) EventType() string { return "tool.called" }

// TurnCompleted is sent when a conversational turn finishes.
type TurnCompleted struct {
	Type                   string  `json:"type"`
	TurnNumber             int     `json:"turn_number,omitempty"`
	UserText               string  `json:"user_text"`
	AgentText              string  `json:"agent_text"`
	TurnID                 string  `json:"turn_id"`
	AgentFirst             bool    `json:"agent_first,omitempty"`
	AgentToolID            string  `json:"agent_tool_id,omitempty"`
	TurnDecisionS          float64 `json:"turn_decision_s,omitempty"`
	TranscriptionDelayS    float64 `json:"transcription_delay_s,omitempty"`
	LLMTtftS               float64 `json:"llm_ttft_s,omitempty"`
	TTSTtfbS               float64 `json:"tts_ttfb_s,omitempty"`
	RealtimeTtftS          float64 `json:"realtime_ttft_s,omitempty"`
	UserStartedSpeakingAt  string  `json:"user_started_speaking_at,omitempty"`
	UserStoppedSpeakingAt  string  `json:"user_stopped_speaking_at,omitempty"`
	AgentStartedSpeakingAt string  `json:"agent_started_speaking_at,omitempty"`
}

func (e *TurnCompleted) EventType() string { return "turn.completed" }

// Prompt is sent with user speech transcript.
type Prompt struct {
	Type      string `json:"type"`
	Text      string `json:"text"`
	IsFinal   bool   `json:"is_final"`
	Language  string `json:"language,omitempty"`
	SpeakerID string `json:"speaker_id,omitempty"`
}

func (e *Prompt) EventType() string { return "user.transcription" }

// Dtmf is sent when a DTMF digit is detected.
type Dtmf struct {
	Type  string `json:"type"`
	Digit string `json:"digit"`
}

func (e *Dtmf) EventType() string { return "user.dtmf" }

// AgentHandoff is sent when an agent handoff occurs.
type AgentHandoff struct {
	Type     string `json:"type"`
	NewAgent string `json:"new_agent,omitempty"`
}

func (e *AgentHandoff) EventType() string { return "agent.handoff" }

// Interruption is sent when the user interrupts the agent.
type Interruption struct {
	Type              string  `json:"type"`
	InterruptedText   string  `json:"interrupted_text,omitempty"`
	TurnID            string  `json:"turn_id,omitempty"`
	PlaybackPositionS float64 `json:"playback_position_s,omitempty"`
	Timestamp         string  `json:"timestamp,omitempty"`
}

func (e *Interruption) EventType() string { return "agent.speech_interrupted" }

// AgentSessionEnded is sent when a session ends.
type AgentSessionEnded struct {
	Type            string      `json:"type"`
	DurationSeconds int         `json:"duration_seconds"`
	TurnCount       int         `json:"turn_count,omitempty"`
	Reason          string      `json:"reason,omitempty"`
	StartedAt       string      `json:"started_at,omitempty"`
	EndedAt         string      `json:"ended_at,omitempty"`
	Error           string      `json:"error,omitempty"`
	Transcript      interface{} `json:"transcript,omitempty"`
	STTDuration     int         `json:"stt_duration,omitempty"`
	LLMDuration     int         `json:"llm_duration,omitempty"`
	TTSDuration     int         `json:"tts_duration,omitempty"`
}

func (e *AgentSessionEnded) EventType() string { return "session.ended" }

// ErrorEvent is sent when an error occurs in the pipeline.
type ErrorEvent struct {
	Type    string `json:"type"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (e *ErrorEvent) EventType() string { return "session.error" }

// VadSpeechStarted is sent when VAD detects speech onset.
type VadSpeechStarted struct {
	Type                        string  `json:"type"`
	TimestampMs                 int     `json:"timestamp_ms"`
	Timestamp                   string  `json:"timestamp,omitempty"`
	VadIdleTimeS                float64 `json:"vad_idle_time_s,omitempty"`
	VadInferenceCount           int     `json:"vad_inference_count,omitempty"`
	VadInferenceDurationTotalMs int     `json:"vad_inference_duration_total_ms,omitempty"`
}

func (e *VadSpeechStarted) EventType() string { return "user.speech_started" }

// VadSpeechStopped is sent when VAD detects speech offset.
type VadSpeechStopped struct {
	Type                        string  `json:"type"`
	TimestampMs                 int     `json:"timestamp_ms"`
	DurationMs                  int     `json:"duration_ms"`
	Timestamp                   string  `json:"timestamp,omitempty"`
	VadIdleTimeS                float64 `json:"vad_idle_time_s,omitempty"`
	VadInferenceCount           int     `json:"vad_inference_count,omitempty"`
	VadInferenceDurationTotalMs int     `json:"vad_inference_duration_total_ms,omitempty"`
}

func (e *VadSpeechStopped) EventType() string { return "user.speech_stopped" }

// TurnDetected is sent when a semantic turn end is detected.
type TurnDetected struct {
	Type            string  `json:"type"`
	TurnID          string  `json:"turn_id"`
	Trigger         string  `json:"trigger"`
	DurationMs      int     `json:"duration_ms"`
	Timestamp       string  `json:"timestamp,omitempty"`
	TurnMethod      string  `json:"turn_method,omitempty"`
	TurnProbability float64 `json:"turn_probability,omitempty"`
}

func (e *TurnDetected) EventType() string { return "user.turn_completed" }

// VoicemailDetected is sent with AMD detection results.
type VoicemailDetected struct {
	Type       string `json:"type"`
	Result     string `json:"result"`
	Method     string `json:"method"`
	Transcript string `json:"transcript,omitempty"`
}

func (e *VoicemailDetected) EventType() string { return "voicemail.detected" }

// VoicemailBeep is sent when a voicemail beep is detected.
type VoicemailBeep struct {
	Type        string  `json:"type"`
	FrequencyHz float64 `json:"frequency_hz"`
	DurationMs  int     `json:"duration_ms"`
}

func (e *VoicemailBeep) EventType() string { return "voicemail.beep" }

// ParticipantAdded is sent when a participant joins a multi-party call.
type ParticipantAdded struct {
	Type     string `json:"type"`
	MemberID string `json:"member_id"`
	Role     string `json:"role"`
	Target   string `json:"target"`
}

func (e *ParticipantAdded) EventType() string { return "participant.added" }

// ParticipantRemoved is sent when a participant leaves a multi-party call.
type ParticipantRemoved struct {
	Type     string `json:"type"`
	MemberID string `json:"member_id"`
	Role     string `json:"role"`
}

func (e *ParticipantRemoved) EventType() string { return "participant.removed" }

// CallTransferred is sent when a call is transferred.
type CallTransferred struct {
	Type        string   `json:"type"`
	Destination []string `json:"destination"`
}

func (e *CallTransferred) EventType() string { return "call.transferred" }

// PlayCompleted is sent when audio playback finishes.
type PlayCompleted struct {
	Type string `json:"type"`
}

func (e *PlayCompleted) EventType() string { return "play.completed" }

// UserIdle is sent when the user is idle.
type UserIdle struct {
	Type       string `json:"type"`
	RetryCount int    `json:"retry_count"`
	Reason     string `json:"reason"`
}

func (e *UserIdle) EventType() string { return "user.idle" }

// TurnMetrics contains per-turn latency and usage metrics.
type TurnMetrics struct {
	Type        string `json:"type"`
	TurnNumber  int    `json:"turn_number"`
	Interrupted bool   `json:"interrupted"`
	AgentFirst  bool   `json:"agent_first,omitempty"`
	AgentToolID string `json:"agent_tool_id,omitempty"`
	UserText    string `json:"user_text,omitempty"`
	AgentText   string `json:"agent_text,omitempty"`
	Pipeline    string `json:"pipeline,omitempty"`

	// SDK-measured latency
	UserPerceivedMs              int     `json:"user_perceived_ms,omitempty"`
	SDKLlmTtftMs                int     `json:"sdk_llm_ttft_ms,omitempty"`
	SDKTtsTtfbMs                int     `json:"sdk_tts_ttfb_ms,omitempty"`
	SDKTranscriptionDelayMs     int     `json:"sdk_transcription_delay_ms,omitempty"`
	SDKEndOfTurnDelayMs         int     `json:"sdk_end_of_turn_delay_ms,omitempty"`
	SDKTurnCompletedCallbackMs  int     `json:"sdk_turn_completed_callback_ms,omitempty"`
	SDKStartedSpeakingAt        float64 `json:"sdk_started_speaking_at,omitempty"`
	SDKStoppedSpeakingAt        float64 `json:"sdk_stopped_speaking_at,omitempty"`

	// Turn detection
	STTDelayMs              int     `json:"stt_delay_ms,omitempty"`
	TurnDecisionMs          int     `json:"turn_decision_ms,omitempty"`
	TurnCompletedCallbackMs int     `json:"turn_completed_callback_ms,omitempty"`
	EouSpeechID             string  `json:"eou_speech_id,omitempty"`
	TurnMethod              string  `json:"turn_method,omitempty"`
	TurnProbability         float64 `json:"turn_probability,omitempty"`
	TurnUnlikelyThreshold   float64 `json:"turn_unlikely_threshold,omitempty"`

	// Dynamic endpointing
	EndpointingMinDelayMs int `json:"endpointing_min_delay_ms,omitempty"`
	EndpointingMaxDelayMs int `json:"endpointing_max_delay_ms,omitempty"`

	// VAD
	VadIdleTimeS                float64 `json:"vad_idle_time_s,omitempty"`
	VadInferenceCount           int     `json:"vad_inference_count,omitempty"`
	VadInferenceDurationTotalMs int     `json:"vad_inference_duration_total_ms,omitempty"`
	VadLabel                    string  `json:"vad_label,omitempty"`

	// LLM
	LLMTtftMs           int     `json:"llm_ttft_ms,omitempty"`
	LLMDurationMs       int     `json:"llm_duration_ms,omitempty"`
	LLMCancelled        bool    `json:"llm_cancelled,omitempty"`
	LLMPromptTokens     int     `json:"llm_prompt_tokens,omitempty"`
	LLMCompletionTokens int     `json:"llm_completion_tokens,omitempty"`
	LLMTotalTokens      int     `json:"llm_total_tokens,omitempty"`
	LLMTokensPerSecond  float64 `json:"llm_tokens_per_second,omitempty"`
	LLMCacheReadTokens  int     `json:"llm_cache_read_tokens,omitempty"`
	LLMCacheHitRatio    float64 `json:"llm_cache_hit_ratio,omitempty"`
	LLMModel            string  `json:"llm_model,omitempty"`
	LLMProvider         string  `json:"llm_provider,omitempty"`
	LLMLabel            string  `json:"llm_label,omitempty"`
	LLMRequestID        string  `json:"llm_request_id,omitempty"`
	LLMTimestamp        float64 `json:"llm_timestamp,omitempty"`
	LLMSpeechID         string  `json:"llm_speech_id,omitempty"`

	// TTS
	TTSTtfbMs          int     `json:"tts_ttfb_ms,omitempty"`
	TTSDurationMs      int     `json:"tts_duration_ms,omitempty"`
	TTSAudioDurationMs int     `json:"tts_audio_duration_ms,omitempty"`
	TTSCancelled       bool    `json:"tts_cancelled,omitempty"`
	TTSCharacters      int     `json:"tts_characters,omitempty"`
	TTSStreamed        bool    `json:"tts_streamed,omitempty"`
	TTSInputTokens    int     `json:"tts_input_tokens,omitempty"`
	TTSOutputTokens   int     `json:"tts_output_tokens,omitempty"`
	TTSModel          string  `json:"tts_model,omitempty"`
	TTSProvider       string  `json:"tts_provider,omitempty"`
	TTSLabel          string  `json:"tts_label,omitempty"`
	TTSRequestID      string  `json:"tts_request_id,omitempty"`
	TTSTimestamp      float64 `json:"tts_timestamp,omitempty"`
	TTSSpeechID       string  `json:"tts_speech_id,omitempty"`
	TTSSegmentID      string  `json:"tts_segment_id,omitempty"`

	// STT
	STTDurationMs      int     `json:"stt_duration_ms,omitempty"`
	STTAudioDurationMs int     `json:"stt_audio_duration_ms,omitempty"`
	STTStreamed        bool    `json:"stt_streamed,omitempty"`
	STTInputTokens    int     `json:"stt_input_tokens,omitempty"`
	STTOutputTokens   int     `json:"stt_output_tokens,omitempty"`
	STTModel          string  `json:"stt_model,omitempty"`
	STTProvider       string  `json:"stt_provider,omitempty"`
	STTConfidence     float64 `json:"stt_confidence,omitempty"`
	STTLabel          string  `json:"stt_label,omitempty"`
	STTRequestID      string  `json:"stt_request_id,omitempty"`
	STTTimestamp      float64 `json:"stt_timestamp,omitempty"`

	// Adaptive interruption
	InterruptionTotalDurationMs  int `json:"interruption_total_duration_ms,omitempty"`
	InterruptionPredictionMs     int `json:"interruption_prediction_ms,omitempty"`
	InterruptionDetectionDelayMs int `json:"interruption_detection_delay_ms,omitempty"`
	NumInterruptions             int `json:"num_interruptions,omitempty"`
	NumBackchannels              int `json:"num_backchannels,omitempty"`
	InterruptionNumRequests      int `json:"interruption_num_requests,omitempty"`

	// S2S / Realtime
	RealtimeTtftMs            int     `json:"realtime_ttft_ms,omitempty"`
	RealtimeDurationMs        int     `json:"realtime_duration_ms,omitempty"`
	RealtimeSessionDurationMs int     `json:"realtime_session_duration_ms,omitempty"`
	RealtimeCancelled         bool    `json:"realtime_cancelled,omitempty"`
	RealtimeInputTokens       int     `json:"realtime_input_tokens,omitempty"`
	RealtimeOutputTokens      int     `json:"realtime_output_tokens,omitempty"`
	RealtimeTotalTokens       int     `json:"realtime_total_tokens,omitempty"`
	RealtimeTokensPerSecond   float64 `json:"realtime_tokens_per_second,omitempty"`
	RealtimeLabel             string  `json:"realtime_label,omitempty"`
	RealtimeRequestID         string  `json:"realtime_request_id,omitempty"`
	RealtimeModel             string  `json:"realtime_model,omitempty"`
	RealtimeProvider          string  `json:"realtime_provider,omitempty"`
	RealtimeInputAudioTokens  int     `json:"realtime_input_audio_tokens,omitempty"`
	RealtimeInputTextTokens   int     `json:"realtime_input_text_tokens,omitempty"`
	RealtimeInputImageTokens  int     `json:"realtime_input_image_tokens,omitempty"`
	RealtimeOutputAudioTokens int     `json:"realtime_output_audio_tokens,omitempty"`
	RealtimeOutputTextTokens  int     `json:"realtime_output_text_tokens,omitempty"`
	RealtimeOutputImageTokens int     `json:"realtime_output_image_tokens,omitempty"`
	RealtimeCachedTokens      int     `json:"realtime_cached_tokens,omitempty"`
	RealtimeCachedAudioTokens int     `json:"realtime_cached_audio_tokens,omitempty"`
	RealtimeCachedTextTokens  int     `json:"realtime_cached_text_tokens,omitempty"`
	RealtimeCachedImageTokens int     `json:"realtime_cached_image_tokens,omitempty"`
	RealtimeCacheHitRatio     float64 `json:"realtime_cache_hit_ratio,omitempty"`

	// Wall-clock timestamps
	UserStartedSpeakingAt  string `json:"user_started_speaking_at,omitempty"`
	UserStoppedSpeakingAt  string `json:"user_stopped_speaking_at,omitempty"`
	AgentStartedSpeakingAt string `json:"agent_started_speaking_at,omitempty"`
	AgentStoppedSpeakingAt string `json:"agent_stopped_speaking_at,omitempty"`

	// Other
	SpeakingRate    float64                `json:"speaking_rate,omitempty"`
	ErrorSource     string                 `json:"error_source,omitempty"`
	LLMAvailability map[string]interface{} `json:"llm_availability,omitempty"`
}

func (e *TurnMetrics) EventType() string { return "turn.metrics" }

// --- New event types ---

// DtmfSent is sent when DTMF digits were sent on the call.
type DtmfSent struct {
	Type   string `json:"type"`
	Digits string `json:"digits"`
}

func (e *DtmfSent) EventType() string { return "dtmf.sent" }

// ToolExecuted is sent when a server-side tool execution completes (e.g. MCP tools).
type ToolExecuted struct {
	Type      string        `json:"type"`
	Calls     []interface{} `json:"calls,omitempty"`
	Timestamp string        `json:"timestamp,omitempty"`
}

func (e *ToolExecuted) EventType() string { return "tool.executed" }

// UserStateChanged is sent on user state transitions.
type UserStateChanged struct {
	Type      string `json:"type"`
	OldState  string `json:"old_state,omitempty"`
	NewState  string `json:"new_state,omitempty"`
	Timestamp string `json:"timestamp,omitempty"`
}

func (e *UserStateChanged) EventType() string { return "user.state_changed" }

// AgentStateChanged is sent on agent state transitions.
type AgentStateChanged struct {
	Type      string `json:"type"`
	OldState  string `json:"old_state,omitempty"`
	NewState  string `json:"new_state,omitempty"`
	Timestamp string `json:"timestamp,omitempty"`
}

func (e *AgentStateChanged) EventType() string { return "agent.state_changed" }

// AgentSpeechStarted is sent when the agent starts speaking.
type AgentSpeechStarted struct {
	Type      string `json:"type"`
	Timestamp string `json:"timestamp,omitempty"`
}

func (e *AgentSpeechStarted) EventType() string { return "agent.speech_started" }

// AgentSpeechCompleted is sent when the agent finishes speaking.
type AgentSpeechCompleted struct {
	Type              string  `json:"type"`
	PlaybackPositionS float64 `json:"playback_position_s,omitempty"`
	Timestamp         string  `json:"timestamp,omitempty"`
	Transcript        string  `json:"transcript,omitempty"`
}

func (e *AgentSpeechCompleted) EventType() string { return "agent.speech_completed" }

// AgentSpeechCreated is sent when the LLM starts generating a response.
type AgentSpeechCreated struct {
	Type          string `json:"type"`
	Source        string `json:"source,omitempty"`
	UserInitiated bool   `json:"user_initiated,omitempty"`
	Timestamp     string `json:"timestamp,omitempty"`
}

func (e *AgentSpeechCreated) EventType() string { return "agent.speech_created" }

// AgentFalseInterruption is sent when a false interruption is detected.
type AgentFalseInterruption struct {
	Type      string `json:"type"`
	Resumed   bool   `json:"resumed,omitempty"`
	Timestamp string `json:"timestamp,omitempty"`
}

func (e *AgentFalseInterruption) EventType() string { return "agent.false_interruption" }

// LlmAvailabilityChanged is sent when the LLM becomes available or unavailable.
type LlmAvailabilityChanged struct {
	Type      string `json:"type"`
	LLM       string `json:"llm,omitempty"`
	Available bool   `json:"available,omitempty"`
	Timestamp string `json:"timestamp,omitempty"`
}

func (e *LlmAvailabilityChanged) EventType() string { return "llm.availability_changed" }

// AgentToolStarted is sent when a server-side agent tool sub-agent starts.
type AgentToolStarted struct {
	Type          string `json:"type"`
	AgentToolType string `json:"agent_tool_type"`
	AgentToolID   string `json:"agent_tool_id"`
}

func (e *AgentToolStarted) EventType() string { return "agent_tool.started" }

// AgentToolCompleted is sent when a server-side agent tool sub-agent completes.
type AgentToolCompleted struct {
	Type          string                 `json:"type"`
	AgentToolType string                 `json:"agent_tool_type"`
	AgentToolID   string                 `json:"agent_tool_id"`
	Result        map[string]interface{} `json:"result"`
}

func (e *AgentToolCompleted) EventType() string { return "agent_tool.completed" }

// AgentToolFailed is sent when a server-side agent tool sub-agent fails.
type AgentToolFailed struct {
	Type          string `json:"type"`
	AgentToolType string `json:"agent_tool_type"`
	AgentToolID   string `json:"agent_tool_id"`
	Error         string `json:"error"`
}

func (e *AgentToolFailed) EventType() string { return "agent_tool.failed" }

// UserBackchannel is sent when overlapping speech is detected.
// Only emitted when interruption_mode="adaptive".
type UserBackchannel struct {
	Type                 string        `json:"type"`
	IsInterruption       bool          `json:"is_interruption"`
	Probability          float64       `json:"probability,omitempty"`
	DetectionDelayMs     float64       `json:"detection_delay_ms,omitempty"`
	TotalDurationMs      float64       `json:"total_duration_ms,omitempty"`
	PredictionDurationMs float64       `json:"prediction_duration_ms,omitempty"`
	OverlapStartedAt     string        `json:"overlap_started_at,omitempty"`
	NumRequests          int           `json:"num_requests,omitempty"`
	Timestamp            string        `json:"timestamp,omitempty"`
	SpeechInputB64       string        `json:"speech_input_b64,omitempty"`
	Probabilities        []interface{} `json:"probabilities,omitempty"`
}

func (e *UserBackchannel) EventType() string { return "user.backchannel" }

// SessionUsage contains cumulative session usage updated periodically.
type SessionUsage struct {
	Type   string        `json:"type"`
	Models []interface{} `json:"models,omitempty"`
}

func (e *SessionUsage) EventType() string { return "session.usage" }

// --- Audio stream events (Plivo Audio Streaming protocol) ---

// StreamStart is sent when a Plivo audio stream starts.
type StreamStart struct {
	EventField  string `json:"event"`
	StreamID    string `json:"stream_id"`
	CallID      string `json:"call_id"`
	ContentType string `json:"content_type"`
	SampleRate  int    `json:"sample_rate"`
}

func (e *StreamStart) EventType() string { return "start" }

// StreamMedia contains audio data from the caller.
type StreamMedia struct {
	EventField  string `json:"event"`
	Payload     string `json:"payload"`
	ContentType string `json:"content_type"`
	SampleRate  int    `json:"sample_rate"`
	Timestamp   string `json:"timestamp"`
}

func (e *StreamMedia) EventType() string { return "media" }

// StreamDtmf contains a DTMF digit from the audio stream.
type StreamDtmf struct {
	EventField string `json:"event"`
	Digit      string `json:"digit"`
}

func (e *StreamDtmf) EventType() string { return "dtmf" }

// PlayedStream is sent when Plivo finishes playing audio to a checkpoint.
type PlayedStream struct {
	EventField string `json:"event"`
	Name       string `json:"name"`
}

func (e *PlayedStream) EventType() string { return "playedStream" }

// ClearedAudio is sent when Plivo clears queued audio.
type ClearedAudio struct {
	EventField string `json:"event"`
}

func (e *ClearedAudio) EventType() string { return "clearedAudio" }

// StreamStop is sent when a Plivo audio stream ends.
type StreamStop struct {
	EventField string `json:"event"`
}

func (e *StreamStop) EventType() string { return "stop" }

// UnknownEvent wraps an unrecognized event.
type UnknownEvent struct {
	RawData map[string]interface{}
}

func (e *UnknownEvent) EventType() string {
	if t, ok := e.RawData["type"].(string); ok {
		return t
	}
	if t, ok := e.RawData["event"].(string); ok {
		return t
	}
	return "unknown"
}

// ParseEvent parses raw JSON bytes into a typed Event.
// Unknown event types return *UnknownEvent for forward compatibility.
func ParseEvent(data []byte) (Event, error) {
	var raw map[string]interface{}
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, err
	}

	eventType, _ := raw["type"].(string)
	if eventType == "" {
		eventType, _ = raw["event"].(string)
	}

	switch eventType {
	case "session.started":
		var e AgentSessionStarted
		if err := json.Unmarshal(data, &e); err != nil {
			return nil, err
		}
		return &e, nil
	case "tool.called":
		var e ToolCall
		if err := json.Unmarshal(data, &e); err != nil {
			return nil, err
		}
		return &e, nil
	case "turn.completed":
		var e TurnCompleted
		if err := json.Unmarshal(data, &e); err != nil {
			return nil, err
		}
		return &e, nil
	case "user.transcription":
		var e Prompt
		if err := json.Unmarshal(data, &e); err != nil {
			return nil, err
		}
		return &e, nil
	case "user.dtmf":
		var e Dtmf
		if err := json.Unmarshal(data, &e); err != nil {
			return nil, err
		}
		return &e, nil
	case "dtmf":
		// Audio stream DTMF
		if _, ok := raw["digit"]; ok && raw["type"] == nil {
			var e StreamDtmf
			if err := json.Unmarshal(data, &e); err != nil {
				return nil, err
			}
			return &e, nil
		}
		var e StreamDtmf
		if err := json.Unmarshal(data, &e); err != nil {
			return nil, err
		}
		return &e, nil
	case "dtmf.sent":
		var e DtmfSent
		if err := json.Unmarshal(data, &e); err != nil {
			return nil, err
		}
		return &e, nil
	case "agent.handoff":
		var e AgentHandoff
		if err := json.Unmarshal(data, &e); err != nil {
			return nil, err
		}
		return &e, nil
	case "agent.speech_interrupted":
		var e Interruption
		if err := json.Unmarshal(data, &e); err != nil {
			return nil, err
		}
		return &e, nil
	case "session.ended":
		var e AgentSessionEnded
		if err := json.Unmarshal(data, &e); err != nil {
			return nil, err
		}
		return &e, nil
	case "session.error":
		var e ErrorEvent
		if err := json.Unmarshal(data, &e); err != nil {
			return nil, err
		}
		return &e, nil
	case "user.speech_started":
		var e VadSpeechStarted
		if err := json.Unmarshal(data, &e); err != nil {
			return nil, err
		}
		return &e, nil
	case "user.speech_stopped":
		var e VadSpeechStopped
		if err := json.Unmarshal(data, &e); err != nil {
			return nil, err
		}
		return &e, nil
	case "user.turn_completed":
		var e TurnDetected
		if err := json.Unmarshal(data, &e); err != nil {
			return nil, err
		}
		return &e, nil
	case "user.state_changed":
		var e UserStateChanged
		if err := json.Unmarshal(data, &e); err != nil {
			return nil, err
		}
		return &e, nil
	case "agent.state_changed":
		var e AgentStateChanged
		if err := json.Unmarshal(data, &e); err != nil {
			return nil, err
		}
		return &e, nil
	case "agent.speech_started":
		var e AgentSpeechStarted
		if err := json.Unmarshal(data, &e); err != nil {
			return nil, err
		}
		return &e, nil
	case "agent.speech_completed":
		var e AgentSpeechCompleted
		if err := json.Unmarshal(data, &e); err != nil {
			return nil, err
		}
		return &e, nil
	case "agent.speech_created":
		var e AgentSpeechCreated
		if err := json.Unmarshal(data, &e); err != nil {
			return nil, err
		}
		return &e, nil
	case "agent.false_interruption":
		var e AgentFalseInterruption
		if err := json.Unmarshal(data, &e); err != nil {
			return nil, err
		}
		return &e, nil
	case "tool.executed":
		var e ToolExecuted
		if err := json.Unmarshal(data, &e); err != nil {
			return nil, err
		}
		return &e, nil
	case "llm.availability_changed":
		var e LlmAvailabilityChanged
		if err := json.Unmarshal(data, &e); err != nil {
			return nil, err
		}
		return &e, nil
	case "agent_tool.started":
		var e AgentToolStarted
		if err := json.Unmarshal(data, &e); err != nil {
			return nil, err
		}
		return &e, nil
	case "agent_tool.completed":
		var e AgentToolCompleted
		if err := json.Unmarshal(data, &e); err != nil {
			return nil, err
		}
		return &e, nil
	case "agent_tool.failed":
		var e AgentToolFailed
		if err := json.Unmarshal(data, &e); err != nil {
			return nil, err
		}
		return &e, nil
	case "voicemail.detected":
		var e VoicemailDetected
		if err := json.Unmarshal(data, &e); err != nil {
			return nil, err
		}
		return &e, nil
	case "voicemail.beep":
		var e VoicemailBeep
		if err := json.Unmarshal(data, &e); err != nil {
			return nil, err
		}
		return &e, nil
	case "participant.added":
		var e ParticipantAdded
		if err := json.Unmarshal(data, &e); err != nil {
			return nil, err
		}
		return &e, nil
	case "participant.removed":
		var e ParticipantRemoved
		if err := json.Unmarshal(data, &e); err != nil {
			return nil, err
		}
		return &e, nil
	case "call.transferred":
		var e CallTransferred
		if err := json.Unmarshal(data, &e); err != nil {
			return nil, err
		}
		return &e, nil
	case "play.completed":
		var e PlayCompleted
		if err := json.Unmarshal(data, &e); err != nil {
			return nil, err
		}
		return &e, nil
	case "user.idle":
		var e UserIdle
		if err := json.Unmarshal(data, &e); err != nil {
			return nil, err
		}
		return &e, nil
	case "turn.metrics":
		var e TurnMetrics
		if err := json.Unmarshal(data, &e); err != nil {
			return nil, err
		}
		return &e, nil
	case "user.backchannel":
		var e UserBackchannel
		if err := json.Unmarshal(data, &e); err != nil {
			return nil, err
		}
		return &e, nil
	case "session.usage":
		var e SessionUsage
		if err := json.Unmarshal(data, &e); err != nil {
			return nil, err
		}
		return &e, nil
	case "start":
		return parseStreamStart(raw, data)
	case "media":
		return parseStreamMedia(raw, data)
	case "playedStream":
		var e PlayedStream
		if err := json.Unmarshal(data, &e); err != nil {
			return nil, err
		}
		return &e, nil
	case "clearedAudio":
		var e ClearedAudio
		if err := json.Unmarshal(data, &e); err != nil {
			return nil, err
		}
		return &e, nil
	case "stop":
		var e StreamStop
		if err := json.Unmarshal(data, &e); err != nil {
			return nil, err
		}
		return &e, nil
	default:
		return &UnknownEvent{RawData: raw}, nil
	}
}

func parseStreamStart(raw map[string]interface{}, data []byte) (Event, error) {
	e := &StreamStart{EventField: "start"}
	if startData, ok := raw["start"].(map[string]interface{}); ok {
		if streamID, ok := raw["streamId"].(string); ok {
			e.StreamID = streamID
		} else if streamID, ok := startData["streamId"].(string); ok {
			e.StreamID = streamID
		}
		if callID, ok := startData["callId"].(string); ok {
			e.CallID = callID
		}
		if mf, ok := startData["mediaFormat"].(map[string]interface{}); ok {
			if ct, ok := mf["type"].(string); ok {
				e.ContentType = ct
			}
			if rate, ok := mf["rate"].(float64); ok {
				e.SampleRate = int(rate)
			}
		}
	} else {
		if err := json.Unmarshal(data, e); err != nil {
			return nil, err
		}
	}
	return e, nil
}

func parseStreamMedia(raw map[string]interface{}, data []byte) (Event, error) {
	e := &StreamMedia{EventField: "media"}
	if mediaData, ok := raw["media"].(map[string]interface{}); ok {
		if payload, ok := mediaData["payload"].(string); ok {
			e.Payload = payload
		}
		if ct, ok := mediaData["contentType"].(string); ok {
			e.ContentType = ct
		}
		if rate, ok := mediaData["sampleRate"].(float64); ok {
			e.SampleRate = int(rate)
		}
		if ts, ok := mediaData["timestamp"].(string); ok {
			e.Timestamp = ts
		}
	} else {
		if err := json.Unmarshal(data, e); err != nil {
			return nil, err
		}
	}
	return e, nil
}
