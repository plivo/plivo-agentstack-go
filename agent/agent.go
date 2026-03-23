package agent

import (
	"fmt"
	"strings"

	"github.com/plivo/plivo-agentstack-go/internal/transport"
)

// EagernessPresets maps preset names to their semantic VAD configuration values.
var EagernessPresets = map[string]map[string]interface{}{
	"low": {
		"completed_turn_delay_ms":       500,
		"incomplete_turn_delay_ms":      2500,
		"uncertain_turn_delay_ms":       1000,
		"min_interruption_duration_ms":  600,
		"false_interruption_timeout_ms": 1200,
	},
	"medium": {
		"completed_turn_delay_ms":       250,
		"incomplete_turn_delay_ms":      1800,
		"uncertain_turn_delay_ms":       900,
		"min_interruption_duration_ms":  500,
		"false_interruption_timeout_ms": 1000,
	},
	"high": {
		"completed_turn_delay_ms":       150,
		"incomplete_turn_delay_ms":      1400,
		"uncertain_turn_delay_ms":       700,
		"min_interruption_duration_ms":  300,
		"false_interruption_timeout_ms": 750,
	},
	"auto": {},
}

// ExpandSemanticVAD expands a semantic_vad value into a full config map.
//
// Accepted inputs:
//   - string: a preset name ("high", "medium", "low", "auto")
//   - map with "eagerness" key: preset + explicit overrides
//   - map without "eagerness": raw values, passed through unchanged
//   - nil: returns nil, nil
func ExpandSemanticVAD(value interface{}) (map[string]interface{}, error) {
	if value == nil {
		return nil, nil
	}

	switch v := value.(type) {
	case string:
		preset, ok := EagernessPresets[v]
		if !ok {
			return nil, fmt.Errorf("unknown semantic_vad preset: %q. Use one of: %s", v, presetNames())
		}
		return copyMap(preset), nil

	case map[string]interface{}:
		eagerness, hasEagerness := v["eagerness"]
		if hasEagerness {
			eagStr, ok := eagerness.(string)
			if !ok {
				return nil, fmt.Errorf("eagerness must be a string, got %T", eagerness)
			}
			preset, ok := EagernessPresets[eagStr]
			if !ok {
				return nil, fmt.Errorf("unknown eagerness: %q. Use one of: %s", eagStr, presetNames())
			}
			base := copyMap(preset)
			for k, val := range v {
				if k != "eagerness" {
					base[k] = val
				}
			}
			return base, nil
		}
		return v, nil

	default:
		return nil, fmt.Errorf("semantic_vad must be string, map, or nil -- got %T", value)
	}
}

func copyMap(m map[string]interface{}) map[string]interface{} {
	cp := make(map[string]interface{}, len(m))
	for k, v := range m {
		cp[k] = v
	}
	return cp
}

func presetNames() string {
	names := make([]string, 0, len(EagernessPresets))
	for k := range EagernessPresets {
		names = append(names, k)
	}
	return strings.Join(names, ", ")
}

// Meta holds pagination metadata for list responses.
type Meta struct {
	Limit      int     `json:"limit"`
	Offset     int     `json:"offset"`
	TotalCount int     `json:"total_count"`
	Previous   *string `json:"previous"`
	Next       *string `json:"next"`
}

// Service handles agent CRUD operations.
type Service struct {
	client *transport.Transport
	prefix string
}

// NewService creates a new agent Service.
func NewService(client *transport.Transport, prefix string) *Service {
	return &Service{client: client, prefix: prefix}
}

// CreateParams holds parameters for creating an agent.
type CreateParams struct {
	AgentName    string      `json:"agent_name"`
	WebsocketURL string      `json:"websocket_url"`
	STT            interface{}   `json:"stt,omitempty"`
	STTFallback    []interface{} `json:"stt_fallback,omitempty"`
	LLM            interface{}   `json:"llm,omitempty"`
	LLMFallback    []interface{} `json:"llm_fallback,omitempty"`
	TTS            interface{}   `json:"tts,omitempty"`
	TTSFallback    []interface{} `json:"tts_fallback,omitempty"`
	S2S            interface{}   `json:"s2s,omitempty"`

	WelcomeGreeting     string        `json:"welcome_greeting,omitempty"`
	SpeaksFirst         string        `json:"speaks_first,omitempty"`
	AudioFormat         string        `json:"audio_format,omitempty"`
	InterruptionEnabled *bool         `json:"interruption_enabled,omitempty"`
	Stream              interface{}   `json:"stream,omitempty"`
	Callbacks           interface{}   `json:"callbacks,omitempty"`
	VAD                 interface{}   `json:"vad,omitempty"`
	SemanticVAD         interface{}   `json:"semantic_vad,omitempty"`
	TurnDetector        interface{}   `json:"turn_detector,omitempty"`
	BackgroundAudio     interface{}   `json:"background_audio,omitempty"`
	IdleTimeout         interface{}   `json:"idle_timeout,omitempty"`
	AgentTools          []interface{} `json:"agent_tools,omitempty"`
	McpServers          []interface{} `json:"mcp_servers,omitempty"`
	ParticipantMode     string        `json:"participant_mode,omitempty"`
	DetectionMethod     string        `json:"detection_method,omitempty"`
}

// UpdateParams holds parameters for updating an agent.
type UpdateParams struct {
	AgentName      string      `json:"agent_name,omitempty"`
	WebsocketURL   string      `json:"websocket_url,omitempty"`
	STT            interface{}   `json:"stt,omitempty"`
	STTFallback    []interface{} `json:"stt_fallback,omitempty"`
	LLM            interface{}   `json:"llm,omitempty"`
	LLMFallback    []interface{} `json:"llm_fallback,omitempty"`
	TTS            interface{}   `json:"tts,omitempty"`
	TTSFallback    []interface{} `json:"tts_fallback,omitempty"`
	S2S            interface{}   `json:"s2s,omitempty"`

	WelcomeGreeting     string        `json:"welcome_greeting,omitempty"`
	SpeaksFirst         string        `json:"speaks_first,omitempty"`
	AudioFormat         string        `json:"audio_format,omitempty"`
	InterruptionEnabled *bool         `json:"interruption_enabled,omitempty"`
	Stream              interface{}   `json:"stream,omitempty"`
	Callbacks           interface{}   `json:"callbacks,omitempty"`
	VAD                 interface{}   `json:"vad,omitempty"`
	SemanticVAD         interface{}   `json:"semantic_vad,omitempty"`
	TurnDetector        interface{}   `json:"turn_detector,omitempty"`
	BackgroundAudio     interface{}   `json:"background_audio,omitempty"`
	IdleTimeout         interface{}   `json:"idle_timeout,omitempty"`
	AgentTools          []interface{} `json:"agent_tools,omitempty"`
	McpServers          []interface{} `json:"mcp_servers,omitempty"`
	ParticipantMode     string        `json:"participant_mode,omitempty"`
	DetectionMethod     string        `json:"detection_method,omitempty"`
}

// ListParams holds query parameters for listing agents.
type ListParams struct {
	Limit           int    `url:"limit,omitempty"`
	Offset          int    `url:"offset,omitempty"`
	SortBy          string `url:"sort_by,omitempty"`
	SortOrder       string `url:"sort_order,omitempty"`
	AgentMode       string `url:"agent_mode,omitempty"`
	ParticipantMode string `url:"participant_mode,omitempty"`
}

// Agent represents an agent resource.
type Agent struct {
	ApiID     string `json:"api_id,omitempty"`
	Message   string `json:"message,omitempty"`
	AgentUUID string `json:"agent_uuid"`
	AgentName string `json:"agent_name"`

	WebsocketURL        string      `json:"websocket_url,omitempty"`
	CreatedAt           string      `json:"created_at,omitempty"`
	BYOK                bool        `json:"byok,omitempty"`
	STT                 interface{} `json:"stt,omitempty"`
	LLM                 interface{} `json:"llm,omitempty"`
	TTS                 interface{} `json:"tts,omitempty"`
	S2S                 interface{} `json:"s2s,omitempty"`
	WelcomeGreeting     string      `json:"welcome_greeting,omitempty"`
	SpeaksFirst         string      `json:"speaks_first,omitempty"`
	AudioFormat         string      `json:"audio_format,omitempty"`
	InterruptionEnabled *bool       `json:"interruption_enabled,omitempty"`
	Stream              interface{} `json:"stream,omitempty"`
	Callbacks           interface{} `json:"callbacks,omitempty"`
	VAD                 interface{} `json:"vad,omitempty"`
	SemanticVAD         interface{} `json:"semantic_vad,omitempty"`
	TurnDetector        interface{} `json:"turn_detector,omitempty"`
	BackgroundAudio     interface{} `json:"background_audio,omitempty"`
	IdleTimeout         interface{} `json:"idle_timeout,omitempty"`
	ParticipantMode     string      `json:"participant_mode,omitempty"`
	DetectionMethod     string      `json:"detection_method,omitempty"`
	PlivoNumber         string      `json:"plivo_number,omitempty"`
}

// ListResponse holds a paginated list of agents.
type ListResponse struct {
	ApiID   string  `json:"api_id"`
	Objects []Agent `json:"objects"`
	Meta    Meta    `json:"meta"`
}

// Create creates a new agent.
//
// If SemanticVAD is a string preset or a map with an "eagerness" key, it is
// automatically expanded to the full configuration before sending the request.
func (s *Service) Create(params CreateParams) (*Agent, error) {
	if params.SemanticVAD != nil {
		expanded, err := ExpandSemanticVAD(params.SemanticVAD)
		if err != nil {
			return nil, err
		}
		params.SemanticVAD = expanded
	}
	var result Agent
	err := s.client.Post(fmt.Sprintf("%s/Agent", s.prefix), params, &result)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// Get retrieves an agent by UUID.
func (s *Service) Get(agentUUID string) (*Agent, error) {
	var result Agent
	err := s.client.Get(fmt.Sprintf("%s/Agent/%s", s.prefix, agentUUID), nil, &result)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// List retrieves a paginated list of agents.
func (s *Service) List(params ListParams) (*ListResponse, error) {
	var result ListResponse
	err := s.client.Get(fmt.Sprintf("%s/Agent", s.prefix), params, &result)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// Update updates an existing agent.
//
// If SemanticVAD is a string preset or a map with an "eagerness" key, it is
// automatically expanded to the full configuration before sending the request.
func (s *Service) Update(agentUUID string, params UpdateParams) (*Agent, error) {
	if params.SemanticVAD != nil {
		expanded, err := ExpandSemanticVAD(params.SemanticVAD)
		if err != nil {
			return nil, err
		}
		params.SemanticVAD = expanded
	}
	var result Agent
	err := s.client.Patch(fmt.Sprintf("%s/Agent/%s", s.prefix, agentUUID), params, &result)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// Delete deletes an agent.
func (s *Service) Delete(agentUUID string) error {
	return s.client.Delete(fmt.Sprintf("%s/Agent/%s", s.prefix, agentUUID))
}
