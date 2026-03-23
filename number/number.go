package number

import (
	"fmt"

	"github.com/plivo/plivo-agentstack-go/internal/transport"
)

// Service handles phone number assignment operations.
type Service struct {
	client *transport.Transport
	prefix string
}

// NewService creates a new number Service.
func NewService(client *transport.Transport, prefix string) *Service {
	return &Service{client: client, prefix: prefix}
}

// AssignParams holds parameters for assigning a number to an agent.
type AssignParams struct {
	Number string `json:"number"`
}

// AssignResponse holds the response from assigning a number.
type AssignResponse struct {
	ApiID     string `json:"api_id,omitempty"`
	Message   string `json:"message,omitempty"`
	AgentUUID string `json:"agent_uuid"`
	Number    string `json:"number"`
}

// ListResponse holds the response from listing numbers.
type ListResponse struct {
	ApiID     string   `json:"api_id,omitempty"`
	AgentUUID string   `json:"agent_uuid"`
	Numbers   []string `json:"numbers"`
}

// Assign assigns a phone number to an agent.
func (s *Service) Assign(agentUUID, number string) (*AssignResponse, error) {
	var result AssignResponse
	body := AssignParams{Number: number}
	err := s.client.Post(fmt.Sprintf("%s/Agent/%s/Number", s.prefix, agentUUID), body, &result)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// List retrieves all phone numbers assigned to an agent.
func (s *Service) List(agentUUID string) (*ListResponse, error) {
	var result ListResponse
	err := s.client.Get(fmt.Sprintf("%s/Agent/%s/Number", s.prefix, agentUUID), nil, &result)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// Unassign removes a phone number from an agent.
func (s *Service) Unassign(agentUUID, number string) error {
	return s.client.Delete(fmt.Sprintf("%s/Agent/%s/Number/%s", s.prefix, agentUUID, number))
}
