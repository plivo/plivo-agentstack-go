package session

import (
	"fmt"

	"github.com/plivo/plivo-agentstack-go/internal/transport"
)

// Meta holds pagination metadata for list responses.
type Meta struct {
	Limit      int     `json:"limit"`
	Offset     int     `json:"offset"`
	TotalCount int     `json:"total_count"`
	Previous   *string `json:"previous"`
	Next       *string `json:"next"`
}

// Service handles session history operations.
type Service struct {
	client *transport.Transport
	prefix string
}

// NewService creates a new session Service.
func NewService(client *transport.Transport, prefix string) *Service {
	return &Service{client: client, prefix: prefix}
}

// ListParams holds query parameters for listing sessions.
type ListParams struct {
	Limit        int    `url:"limit,omitempty"`
	Offset       int    `url:"offset,omitempty"`
	SortBy       string `url:"sort_by,omitempty"`
	SortOrder    string `url:"sort_order,omitempty"`
	AgentID      string `url:"agent_id,omitempty"`
	AgentMode    string `url:"agent_mode,omitempty"`
	CallUUID     string `url:"call_uuid,omitempty"`
	PhoneNumber  string `url:"phone_number,omitempty"`
	EndedAtGte   string `url:"ended_at__gte,omitempty"`
	EndedAtLte   string `url:"ended_at__lte,omitempty"`
	CreatedAtGte string `url:"created_at__gte,omitempty"`
	CreatedAtLte string `url:"created_at__lte,omitempty"`
	DurationGte  int    `url:"duration__gte,omitempty"`
	DurationLte  int    `url:"duration__lte,omitempty"`
}

// Record represents a single session.
type Record struct {
	AgentSessionUUID string      `json:"agent_session_uuid"`
	AgentUUID        string      `json:"agent_uuid"`
	AgentName        string      `json:"agent_name,omitempty"`
	PlivoAuthID      string      `json:"plivo_auth_id,omitempty"`
	PrimaryCallUUID  string      `json:"primary_call_uuid,omitempty"`
	AgentMode        string      `json:"agent_mode,omitempty"`
	ParticipantMode  string      `json:"participant_mode,omitempty"`
	State            string      `json:"state,omitempty"`
	CreatedAt        string      `json:"created_at,omitempty"`
	EndedAt          string      `json:"ended_at,omitempty"`
	DurationSeconds  int         `json:"duration_seconds,omitempty"`
	TurnCount        int         `json:"turn_count,omitempty"`
	HasSTT           bool        `json:"has_stt,omitempty"`
	HasLLM           bool        `json:"has_llm,omitempty"`
	HasTTS           bool        `json:"has_tts,omitempty"`
	HasS2S           bool        `json:"has_s2s,omitempty"`
	TotalCost        string      `json:"total_cost,omitempty"`
	FromNumber       string      `json:"from_number,omitempty"`
	ToNumber         string      `json:"to_number,omitempty"`
	CallLegs         interface{} `json:"call_legs,omitempty"`
	RecordUrl        string      `json:"record_url,omitempty"`
}

// ListResponse holds a paginated list of sessions.
type ListResponse struct {
	ApiID   string   `json:"api_id"`
	Objects []Record `json:"objects"`
	Meta    Meta     `json:"meta"`
}

// List retrieves a paginated list of sessions.
// Use AgentID in ListParams to filter by agent.
func (s *Service) List(params ListParams) (*ListResponse, error) {
	var result ListResponse
	err := s.client.Get(fmt.Sprintf("%s/AgentSession", s.prefix), params, &result)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// Get retrieves a single session by ID.
func (s *Service) Get(sessionID string) (*Record, error) {
	var result Record
	err := s.client.Get(fmt.Sprintf("%s/AgentSession/%s", s.prefix, sessionID), nil, &result)
	if err != nil {
		return nil, err
	}
	return &result, nil
}
