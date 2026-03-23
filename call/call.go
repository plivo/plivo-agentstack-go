package call

import (
	"fmt"

	"github.com/plivo/plivo-agentstack-go/internal/transport"
)

// Service handles call management operations.
type Service struct {
	client *transport.Transport
	prefix string
}

// NewService creates a new call Service.
func NewService(client *transport.Transport, prefix string) *Service {
	return &Service{client: client, prefix: prefix}
}

// InitiateParams holds parameters for initiating an outbound call.
type InitiateParams struct {
	AgentID          string   `json:"agent_id"`
	From             string   `json:"from"`
	To               []string `json:"to"`
	DialMode         string   `json:"dial_mode,omitempty"`
	CallerName       string   `json:"caller_name,omitempty"`
	TimeLimit        int      `json:"time_limit,omitempty"`
	RingTimeout      int      `json:"ring_timeout,omitempty"`
	MachineDetection string   `json:"machine_detection,omitempty"`
	SendDigits       string   `json:"send_digits,omitempty"`
	VoicemailDetect  bool     `json:"voicemail_detect,omitempty"`
}

// InitiateResponse holds the response from initiating a call.
type InitiateResponse struct {
	ApiID           string   `json:"api_id,omitempty"`
	Message         string   `json:"message,omitempty"`
	CallUUID        string   `json:"call_uuid"`
	AgentID         string   `json:"agent_id"`
	Status          string   `json:"status"`
	From            string   `json:"from"`
	To              []string `json:"to"`
	ParticipantMode string   `json:"participant_mode,omitempty"`
	MPCName         string   `json:"mpc_name,omitempty"`
}

// ConnectParams holds parameters for connecting a call to an agent.
type ConnectParams struct {
	AgentID string `json:"agent_id"`
}

// ConnectResponse holds the response from connecting a call.
type ConnectResponse struct {
	ApiID          string `json:"api_id,omitempty"`
	Message        string `json:"message,omitempty"`
	AgentSessionID string `json:"agent_session_id"`
	Status         string `json:"status"`
}

// DialTarget represents a target for the dial operation.
type DialTarget struct {
	Number     string `json:"number"`
	SendDigits string `json:"send_digits,omitempty"`
}

// DialParams holds parameters for dialing out from an active call.
type DialParams struct {
	AgentID      string       `json:"agent_id,omitempty"`
	Targets      []DialTarget `json:"targets"`
	DialMode     string       `json:"dial_mode,omitempty"`
	CallerID     string       `json:"caller_id,omitempty"`
	Timeout      int          `json:"timeout,omitempty"`
	TimeLimit    int          `json:"time_limit,omitempty"`
	HangupOnStar bool         `json:"hangup_on_star,omitempty"`
	DialMusic    string       `json:"dial_music,omitempty"`
	ConfirmSound string       `json:"confirm_sound,omitempty"`
	ConfirmKey   string       `json:"confirm_key,omitempty"`
	SipHeaders   string       `json:"sip_headers,omitempty"`
}

// DialResponse holds the response from a dial operation.
type DialResponse struct {
	ApiID    string `json:"api_id,omitempty"`
	Message  string `json:"message,omitempty"`
	Status   string `json:"status"`
	CallUUID string `json:"call_uuid"`
}

// Initiate starts an outbound call.
func (s *Service) Initiate(params InitiateParams) (*InitiateResponse, error) {
	var result InitiateResponse
	err := s.client.Post(fmt.Sprintf("%s/AgentCall", s.prefix), params, &result)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// Connect connects an active call to an agent.
func (s *Service) Connect(callUUID, agentUUID string) (*ConnectResponse, error) {
	var result ConnectResponse
	body := ConnectParams{AgentID: agentUUID}
	err := s.client.Post(fmt.Sprintf("%s/AgentCall/%s/connect", s.prefix, callUUID), body, &result)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// Dial dials out to one or more targets from an active call.
func (s *Service) Dial(callUUID string, params DialParams) (*DialResponse, error) {
	var result DialResponse
	err := s.client.Post(fmt.Sprintf("%s/AgentCall/%s/dial", s.prefix, callUUID), params, &result)
	if err != nil {
		return nil, err
	}
	return &result, nil
}
