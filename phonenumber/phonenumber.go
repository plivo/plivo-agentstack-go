package phonenumber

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

// Service handles phone number management operations.
type Service struct {
	client *transport.Transport
	prefix string // /v1/Account/{authID}
	Lookup *LookupService
}

// NewService creates a new phone number Service.
func NewService(client *transport.Transport, prefix string) *Service {
	return &Service{
		client: client,
		prefix: prefix,
		Lookup: &LookupService{client: client},
	}
}

// ListParams holds query parameters for listing owned numbers.
type ListParams struct {
	Limit            int    `url:"limit,omitempty"`
	Offset           int    `url:"offset,omitempty"`
	Type             string `url:"type,omitempty"`
	NumberStartsWith string `url:"number_startswith,omitempty"`
	Subaccount       string `url:"subaccount,omitempty"`
	Alias            string `url:"alias,omitempty"`
	Services         string `url:"services,omitempty"`
}

// Number represents a phone number resource.
type Number struct {
	ApiID                string      `json:"api_id,omitempty"`
	Number               string      `json:"number,omitempty"`
	Alias                string      `json:"alias,omitempty"`
	Application          string      `json:"application,omitempty"`
	Carrier              string      `json:"carrier,omitempty"`
	City                 string      `json:"city,omitempty"`
	Country              string      `json:"country,omitempty"`
	NumberType           string      `json:"number_type,omitempty"`
	MonthlyRentalRate    string      `json:"monthly_rental_rate,omitempty"`
	Region               string      `json:"region,omitempty"`
	ResourceURI          string      `json:"resource_uri,omitempty"`
	SMSEnabled           bool        `json:"sms_enabled,omitempty"`
	SMSRate              string      `json:"sms_rate,omitempty"`
	SubAccount           interface{} `json:"sub_account,omitempty"`
	VoiceEnabled         bool        `json:"voice_enabled,omitempty"`
	VoiceRate            string      `json:"voice_rate,omitempty"`
	AddedOn              string      `json:"added_on,omitempty"`
	RenewalDate          string      `json:"renewal_date,omitempty"`
}

// ListResponse holds a paginated list of owned numbers.
type ListResponse struct {
	ApiID   string   `json:"api_id"`
	Objects []Number `json:"objects"`
	Meta    Meta     `json:"meta"`
}

// BuyParams holds optional parameters for buying a phone number.
type BuyParams struct {
	AppID string `json:"app_id,omitempty"`
}

// BuyResponse holds the response from buying a phone number.
type BuyResponse struct {
	ApiID   string `json:"api_id"`
	Message string `json:"message"`
	Status  string `json:"status"`
	Numbers []struct {
		Number string `json:"number"`
		Status string `json:"status"`
	} `json:"numbers,omitempty"`
}

// UpdateParams holds parameters for updating a phone number.
type UpdateParams struct {
	AppID      string `json:"app_id,omitempty"`
	Subaccount string `json:"subaccount,omitempty"`
	Alias      string `json:"alias,omitempty"`
}

// UpdateResponse holds the response from updating a phone number.
type UpdateResponse struct {
	ApiID   string `json:"api_id"`
	Message string `json:"message"`
}

// SearchParams holds query parameters for searching available numbers.
type SearchParams struct {
	CountryISO string `url:"country_iso"`
	Limit      int    `url:"limit,omitempty"`
	Offset     int    `url:"offset,omitempty"`
	Type       string `url:"type,omitempty"`
	Pattern    string `url:"pattern,omitempty"`
	Region     string `url:"region,omitempty"`
	Services   string `url:"services,omitempty"`
	Lata       int    `url:"lata,omitempty"`
	RateCenter string `url:"rate_center,omitempty"`
	City       string `url:"city,omitempty"`
}

// SearchResult represents an available phone number.
type SearchResult struct {
	Number            string `json:"number"`
	Prefix            string `json:"prefix,omitempty"`
	City              string `json:"city,omitempty"`
	Country           string `json:"country,omitempty"`
	Lata              int    `json:"lata,omitempty"`
	MonthlyRentalRate string `json:"monthly_rental_rate,omitempty"`
	RateCenter        string `json:"rate_center,omitempty"`
	Region            string `json:"region,omitempty"`
	ResourceURI       string `json:"resource_uri,omitempty"`
	Restriction       string `json:"restriction,omitempty"`
	RestrictionText   string `json:"restriction_text,omitempty"`
	SetupRate         string `json:"setup_rate,omitempty"`
	SMSEnabled        bool   `json:"sms_enabled,omitempty"`
	SMSRate           string `json:"sms_rate,omitempty"`
	Type              string `json:"type,omitempty"`
	VoiceEnabled      bool   `json:"voice_enabled,omitempty"`
	VoiceRate         string `json:"voice_rate,omitempty"`
}

// SearchResponse holds a list of available phone numbers.
type SearchResponse struct {
	ApiID   string         `json:"api_id"`
	Objects []SearchResult `json:"objects"`
	Meta    Meta           `json:"meta"`
}

// List retrieves a paginated list of owned phone numbers.
func (s *Service) List(params ListParams) (*ListResponse, error) {
	var result ListResponse
	err := s.client.Get(fmt.Sprintf("%s/Number/", s.prefix), params, &result)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// Get retrieves details for a specific phone number.
func (s *Service) Get(number string) (*Number, error) {
	var result Number
	err := s.client.Get(fmt.Sprintf("%s/Number/%s/", s.prefix, number), nil, &result)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// Buy purchases a phone number.
func (s *Service) Buy(number string, params *BuyParams) (*BuyResponse, error) {
	var result BuyResponse
	err := s.client.Post(fmt.Sprintf("%s/PhoneNumber/%s/", s.prefix, number), params, &result)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// Update updates phone number configuration.
func (s *Service) Update(number string, params UpdateParams) (*UpdateResponse, error) {
	var result UpdateResponse
	err := s.client.Post(fmt.Sprintf("%s/Number/%s/", s.prefix, number), params, &result)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// Delete unrents a phone number.
func (s *Service) Delete(number string) error {
	return s.client.Delete(fmt.Sprintf("%s/Number/%s/", s.prefix, number))
}

// Search searches for available phone numbers.
func (s *Service) Search(params SearchParams) (*SearchResponse, error) {
	var result SearchResponse
	err := s.client.Get(fmt.Sprintf("%s/PhoneNumber/", s.prefix), params, &result)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// LookupService handles number lookup operations.
type LookupService struct {
	client *transport.Transport
}

// LookupParams holds query parameters for number lookup.
type LookupParams struct {
	Type string `url:"type,omitempty"`
}

// LookupResponse holds carrier information for a phone number.
type LookupResponse struct {
	ApiID       string      `json:"api_id,omitempty"`
	PhoneNumber string      `json:"phone_number,omitempty"`
	Country     interface{} `json:"country,omitempty"`
	Carrier     interface{} `json:"carrier,omitempty"`
	Format      interface{} `json:"format,omitempty"`
	ResourceURI string      `json:"resource_uri,omitempty"`
}

// Get looks up carrier information for a phone number.
// The type parameter defaults to "carrier" if empty.
func (l *LookupService) Get(number string, lookupType string) (*LookupResponse, error) {
	if lookupType == "" {
		lookupType = "carrier"
	}
	var result LookupResponse
	params := LookupParams{Type: lookupType}
	// Lookup uses /v1/Number/{number} (no Account prefix)
	err := l.client.Get(fmt.Sprintf("/v1/Number/%s", number), params, &result)
	if err != nil {
		return nil, err
	}
	return &result, nil
}
