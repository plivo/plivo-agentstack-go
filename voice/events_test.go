package voice

import (
	"testing"
)

func TestParseAgentSessionStarted(t *testing.T) {
	data := `{"type":"session.started","agent_session_id":"sess-1","call_id":"call-1","caller":"+14155551234","audio_format":"pcm_16k"}`
	event, err := ParseEvent([]byte(data))
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	e, ok := event.(*AgentSessionStarted)
	if !ok {
		t.Fatalf("expected *AgentSessionStarted, got %T", event)
	}
	if e.AgentSessionID != "sess-1" {
		t.Errorf("expected sess-1, got %s", e.AgentSessionID)
	}
	if e.CallID != "call-1" {
		t.Errorf("expected call-1, got %s", e.CallID)
	}
	if e.Caller != "+14155551234" {
		t.Errorf("expected +14155551234, got %s", e.Caller)
	}
	if e.EventType() != "session.started" {
		t.Errorf("expected event type session.started, got %s", e.EventType())
	}
}

func TestParseToolCall(t *testing.T) {
	data := `{"type":"tool.called","id":"tc-1","name":"get_weather","arguments":{"city":"SF"}}`
	event, err := ParseEvent([]byte(data))
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	e, ok := event.(*ToolCall)
	if !ok {
		t.Fatalf("expected *ToolCall, got %T", event)
	}
	if e.ID != "tc-1" {
		t.Errorf("expected tc-1, got %s", e.ID)
	}
	if e.Name != "get_weather" {
		t.Errorf("expected get_weather, got %s", e.Name)
	}
	if e.Arguments["city"] != "SF" {
		t.Errorf("expected city=SF, got %v", e.Arguments["city"])
	}
}

func TestParseTurnCompleted(t *testing.T) {
	data := `{"type":"turn.completed","user_text":"Hello","agent_text":"Hi there","turn_id":"t-1"}`
	event, err := ParseEvent([]byte(data))
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	e, ok := event.(*TurnCompleted)
	if !ok {
		t.Fatalf("expected *TurnCompleted, got %T", event)
	}
	if e.UserText != "Hello" {
		t.Errorf("expected 'Hello', got %s", e.UserText)
	}
	if e.AgentText != "Hi there" {
		t.Errorf("expected 'Hi there', got %s", e.AgentText)
	}
}

func TestParsePrompt(t *testing.T) {
	data := `{"type":"user.transcription","text":"What is the weather?","is_final":true}`
	event, err := ParseEvent([]byte(data))
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	e, ok := event.(*Prompt)
	if !ok {
		t.Fatalf("expected *Prompt, got %T", event)
	}
	if e.Text != "What is the weather?" {
		t.Errorf("expected 'What is the weather?', got %s", e.Text)
	}
	if !e.IsFinal {
		t.Error("expected is_final=true")
	}
}

func TestParseDtmf(t *testing.T) {
	data := `{"type":"user.dtmf","digit":"5"}`
	event, err := ParseEvent([]byte(data))
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	e, ok := event.(*Dtmf)
	if !ok {
		t.Fatalf("expected *Dtmf, got %T", event)
	}
	if e.Digit != "5" {
		t.Errorf("expected '5', got %s", e.Digit)
	}
}

func TestParseInterruption(t *testing.T) {
	data := `{"type":"agent.speech_interrupted","interrupted_text":"I was saying","turn_id":"t-1"}`
	event, err := ParseEvent([]byte(data))
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	e, ok := event.(*Interruption)
	if !ok {
		t.Fatalf("expected *Interruption, got %T", event)
	}
	if e.InterruptedText != "I was saying" {
		t.Errorf("expected 'I was saying', got %s", e.InterruptedText)
	}
}

func TestParseAgentSessionEnded(t *testing.T) {
	data := `{"type":"session.ended","duration_seconds":120,"turn_count":5}`
	event, err := ParseEvent([]byte(data))
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	e, ok := event.(*AgentSessionEnded)
	if !ok {
		t.Fatalf("expected *AgentSessionEnded, got %T", event)
	}
	if e.DurationSeconds != 120 {
		t.Errorf("expected 120, got %d", e.DurationSeconds)
	}
	if e.TurnCount != 5 {
		t.Errorf("expected 5, got %d", e.TurnCount)
	}
}

func TestParseErrorEvent(t *testing.T) {
	data := `{"type":"session.error","code":"E001","message":"Pipeline failed"}`
	event, err := ParseEvent([]byte(data))
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	e, ok := event.(*ErrorEvent)
	if !ok {
		t.Fatalf("expected *ErrorEvent, got %T", event)
	}
	if e.Code != "E001" {
		t.Errorf("expected E001, got %s", e.Code)
	}
	if e.Message != "Pipeline failed" {
		t.Errorf("expected 'Pipeline failed', got %s", e.Message)
	}
}

func TestParseVoicemailDetected(t *testing.T) {
	data := `{"type":"voicemail.detected","result":"machine","method":"audio"}`
	event, err := ParseEvent([]byte(data))
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	e, ok := event.(*VoicemailDetected)
	if !ok {
		t.Fatalf("expected *VoicemailDetected, got %T", event)
	}
	if e.Result != "machine" {
		t.Errorf("expected 'machine', got %s", e.Result)
	}
}

func TestParseTurnMetrics(t *testing.T) {
	data := `{"type":"turn.metrics","turn_number":1,"interrupted":false,"user_perceived_ms":500,"llm_prompt_tokens":100}`
	event, err := ParseEvent([]byte(data))
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	e, ok := event.(*TurnMetrics)
	if !ok {
		t.Fatalf("expected *TurnMetrics, got %T", event)
	}
	if e.TurnNumber != 1 {
		t.Errorf("expected 1, got %d", e.TurnNumber)
	}
	if e.UserPerceivedMs != 500 {
		t.Errorf("expected 500, got %d", e.UserPerceivedMs)
	}
}

func TestParseStreamStart(t *testing.T) {
	data := `{"event":"start","streamId":"stream-1","start":{"callId":"call-1","streamId":"stream-1","mediaFormat":{"type":"audio/x-mulaw","rate":8000}}}`
	event, err := ParseEvent([]byte(data))
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	e, ok := event.(*StreamStart)
	if !ok {
		t.Fatalf("expected *StreamStart, got %T", event)
	}
	if e.StreamID != "stream-1" {
		t.Errorf("expected stream-1, got %s", e.StreamID)
	}
	if e.CallID != "call-1" {
		t.Errorf("expected call-1, got %s", e.CallID)
	}
	if e.ContentType != "audio/x-mulaw" {
		t.Errorf("expected audio/x-mulaw, got %s", e.ContentType)
	}
	if e.SampleRate != 8000 {
		t.Errorf("expected 8000, got %d", e.SampleRate)
	}
}

func TestParseStreamMedia(t *testing.T) {
	data := `{"event":"media","media":{"payload":"base64data","contentType":"audio/x-mulaw","sampleRate":8000,"timestamp":"0.0"}}`
	event, err := ParseEvent([]byte(data))
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	e, ok := event.(*StreamMedia)
	if !ok {
		t.Fatalf("expected *StreamMedia, got %T", event)
	}
	if e.Payload != "base64data" {
		t.Errorf("expected base64data, got %s", e.Payload)
	}
}

func TestParseUnknownEvent(t *testing.T) {
	data := `{"type":"future.event","some_field":"value"}`
	event, err := ParseEvent([]byte(data))
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	e, ok := event.(*UnknownEvent)
	if !ok {
		t.Fatalf("expected *UnknownEvent, got %T", event)
	}
	if e.EventType() != "future.event" {
		t.Errorf("expected 'future.event', got %s", e.EventType())
	}
}

func TestParseUserIdle(t *testing.T) {
	data := `{"type":"user.idle","retry_count":2,"reason":"no_response"}`
	event, err := ParseEvent([]byte(data))
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	e, ok := event.(*UserIdle)
	if !ok {
		t.Fatalf("expected *UserIdle, got %T", event)
	}
	if e.RetryCount != 2 {
		t.Errorf("expected 2, got %d", e.RetryCount)
	}
	if e.Reason != "no_response" {
		t.Errorf("expected 'no_response', got %s", e.Reason)
	}
}

func TestParseCallTransferred(t *testing.T) {
	data := `{"type":"call.transferred","destination":["+14155551234","+14155555678"]}`
	event, err := ParseEvent([]byte(data))
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	e, ok := event.(*CallTransferred)
	if !ok {
		t.Fatalf("expected *CallTransferred, got %T", event)
	}
	if len(e.Destination) != 2 {
		t.Errorf("expected 2 destinations, got %d", len(e.Destination))
	}
}

func TestParsePlayCompleted(t *testing.T) {
	data := `{"type":"play.completed"}`
	event, err := ParseEvent([]byte(data))
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	_, ok := event.(*PlayCompleted)
	if !ok {
		t.Fatalf("expected *PlayCompleted, got %T", event)
	}
}

func TestParseParticipantAdded(t *testing.T) {
	data := `{"type":"participant.added","member_id":"m-1","role":"customer","target":"+14155551234"}`
	event, err := ParseEvent([]byte(data))
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	e, ok := event.(*ParticipantAdded)
	if !ok {
		t.Fatalf("expected *ParticipantAdded, got %T", event)
	}
	if e.MemberID != "m-1" {
		t.Errorf("expected m-1, got %s", e.MemberID)
	}
	if e.Role != "customer" {
		t.Errorf("expected customer, got %s", e.Role)
	}
}

func TestParseInvalidJSON(t *testing.T) {
	_, err := ParseEvent([]byte("not json"))
	if err == nil {
		t.Error("expected error for invalid JSON")
	}
}

func TestParseExtraFieldsIgnored(t *testing.T) {
	data := `{"type":"user.transcription","text":"hello","is_final":true,"unknown_field":"extra","another_new_thing":42}`
	event, err := ParseEvent([]byte(data))
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	e, ok := event.(*Prompt)
	if !ok {
		t.Fatalf("expected *Prompt, got %T", event)
	}
	if e.Text != "hello" {
		t.Errorf("expected 'hello', got %s", e.Text)
	}
	if !e.IsFinal {
		t.Error("expected is_final=true")
	}
}

func TestParseAgentSessionStartedFullFields(t *testing.T) {
	data := `{
		"type":"session.started",
		"agent_session_id":"sess-full",
		"call_id":"call-full",
		"caller":"+14155551234",
		"callee":"+19876543210",
		"agent_id":"agent-007",
		"audio_format":"pcm_16k",
		"sample_rate":16000,
		"channels":1,
		"frame_size_ms":20,
		"plc_enabled":true
	}`
	event, err := ParseEvent([]byte(data))
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	e, ok := event.(*AgentSessionStarted)
	if !ok {
		t.Fatalf("expected *AgentSessionStarted, got %T", event)
	}
	if e.AgentSessionID != "sess-full" {
		t.Errorf("expected sess-full, got %s", e.AgentSessionID)
	}
	if e.CallID != "call-full" {
		t.Errorf("expected call-full, got %s", e.CallID)
	}
	if e.Caller != "+14155551234" {
		t.Errorf("expected +14155551234, got %s", e.Caller)
	}
	if e.Callee != "+19876543210" {
		t.Errorf("expected +19876543210, got %s", e.Callee)
	}
	if e.AgentID != "agent-007" {
		t.Errorf("expected agent-007, got %s", e.AgentID)
	}
	if e.AudioFormat != "pcm_16k" {
		t.Errorf("expected pcm_16k, got %s", e.AudioFormat)
	}
	if e.SampleRate != 16000 {
		t.Errorf("expected 16000, got %d", e.SampleRate)
	}
	if e.Channels != 1 {
		t.Errorf("expected 1, got %d", e.Channels)
	}
	if e.FrameSizeMs != 20 {
		t.Errorf("expected 20, got %d", e.FrameSizeMs)
	}
	if !e.PLCEnabled {
		t.Error("expected plc_enabled=true")
	}
}

func TestParseNestedStreamDtmf(t *testing.T) {
	// Pipeline DTMF uses "user.dtmf" type now
	data := `{"type":"user.dtmf","digit":"5"}`
	event, err := ParseEvent([]byte(data))
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	e, ok := event.(*Dtmf)
	if !ok {
		t.Fatalf("expected *Dtmf, got %T", event)
	}
	if e.Digit != "5" {
		t.Errorf("expected '5', got %s", e.Digit)
	}

	// Audio stream DTMF uses "event":"dtmf"
	streamData := `{"event":"dtmf","digit":"9"}`
	streamEvent, err := ParseEvent([]byte(streamData))
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	se, ok := streamEvent.(*StreamDtmf)
	if !ok {
		t.Fatalf("expected *StreamDtmf, got %T", streamEvent)
	}
	if se.Digit != "9" {
		t.Errorf("expected '9', got %s", se.Digit)
	}
}

func TestParseTurnMetricsDetailed(t *testing.T) {
	data := `{
		"type":"turn.metrics",
		"turn_number":3,
		"interrupted":true,
		"user_perceived_ms":850,
		"stt_delay_ms":120,
		"llm_ttft_ms":200,
		"llm_model":"gpt-4o",
		"tts_ttfb_ms":150,
		"llm_prompt_tokens":500,
		"llm_completion_tokens":80,
		"llm_total_tokens":580,
		"llm_cache_read_tokens":100,
		"stt_provider":"deepgram",
		"llm_provider":"openai",
		"tts_provider":"elevenlabs",
		"tts_characters":200,
		"tts_audio_duration_ms":3000,
		"turn_method":"semantic",
		"turn_probability":0.95
	}`
	event, err := ParseEvent([]byte(data))
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	e, ok := event.(*TurnMetrics)
	if !ok {
		t.Fatalf("expected *TurnMetrics, got %T", event)
	}
	if e.TurnNumber != 3 {
		t.Errorf("expected 3, got %d", e.TurnNumber)
	}
	if !e.Interrupted {
		t.Error("expected interrupted=true")
	}
	if e.UserPerceivedMs != 850 {
		t.Errorf("expected 850, got %d", e.UserPerceivedMs)
	}
	if e.STTDelayMs != 120 {
		t.Errorf("expected stt_delay_ms=120, got %d", e.STTDelayMs)
	}
	if e.LLMTtftMs != 200 {
		t.Errorf("expected llm_ttft_ms=200, got %d", e.LLMTtftMs)
	}
	if e.LLMModel != "gpt-4o" {
		t.Errorf("expected llm_model=gpt-4o, got %s", e.LLMModel)
	}
	if e.TTSTtfbMs != 150 {
		t.Errorf("expected tts_ttfb_ms=150, got %d", e.TTSTtfbMs)
	}
	if e.LLMPromptTokens != 500 {
		t.Errorf("expected 500, got %d", e.LLMPromptTokens)
	}
	if e.LLMCompletionTokens != 80 {
		t.Errorf("expected 80, got %d", e.LLMCompletionTokens)
	}
	if e.LLMTotalTokens != 580 {
		t.Errorf("expected 580, got %d", e.LLMTotalTokens)
	}
	if e.LLMCacheReadTokens != 100 {
		t.Errorf("expected 100, got %d", e.LLMCacheReadTokens)
	}
	if e.STTProvider != "deepgram" {
		t.Errorf("expected deepgram, got %s", e.STTProvider)
	}
	if e.LLMProvider != "openai" {
		t.Errorf("expected openai, got %s", e.LLMProvider)
	}
	if e.TTSProvider != "elevenlabs" {
		t.Errorf("expected elevenlabs, got %s", e.TTSProvider)
	}
	if e.TTSCharacters != 200 {
		t.Errorf("expected 200, got %d", e.TTSCharacters)
	}
	if e.TTSAudioDurationMs != 3000 {
		t.Errorf("expected 3000, got %d", e.TTSAudioDurationMs)
	}
	if e.TurnMethod != "semantic" {
		t.Errorf("expected semantic, got %s", e.TurnMethod)
	}
	if e.TurnProbability != 0.95 {
		t.Errorf("expected 0.95, got %f", e.TurnProbability)
	}
}
