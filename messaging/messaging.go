package messaging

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

// Service handles messaging operations (SMS, MMS, WhatsApp).
type Service struct {
	client *transport.Transport
	prefix string // /v1/Account/{authID}
}

// NewService creates a new messaging Service.
func NewService(client *transport.Transport, prefix string) *Service {
	return &Service{client: client, prefix: prefix}
}

// CreateParams holds parameters for sending a message.
type CreateParams struct {
	Dst                 string                 `json:"dst"`
	Src                 string                 `json:"src,omitempty"`
	Text                string                 `json:"text,omitempty"`
	Type                string                 `json:"type,omitempty"`
	URL                 string                 `json:"url,omitempty"`
	Method              string                 `json:"method,omitempty"`
	MediaURLs           []string               `json:"media_urls,omitempty"`
	MediaIDs            []string               `json:"media_ids,omitempty"`
	PowerpackUUID       string                 `json:"powerpack_uuid,omitempty"`
	Template            map[string]interface{} `json:"template,omitempty"`
	Interactive         map[string]interface{} `json:"interactive,omitempty"`
	Location            map[string]interface{} `json:"location,omitempty"`
	Log                 *bool                  `json:"log,omitempty"`
	Trackable           *bool                  `json:"trackable,omitempty"`
	MessageExpiry       *int                   `json:"message_expiry,omitempty"`
	DLTEntityID         string                 `json:"dlt_entity_id,omitempty"`
	DLTTemplateID       string                 `json:"dlt_template_id,omitempty"`
	DLTTemplateCategory string                 `json:"dlt_template_category,omitempty"`
}

// CreateResponse holds the response from creating a message.
type CreateResponse struct {
	ApiID      string   `json:"api_id"`
	Message    string   `json:"message"`
	MessageUUID []string `json:"message_uuid"`
}

// MessageResponse holds details of a single message.
type MessageResponse struct {
	ApiID            string      `json:"api_id,omitempty"`
	ErrorCode        string      `json:"error_code,omitempty"`
	From             string      `json:"from_number,omitempty"`
	To               string      `json:"to_number,omitempty"`
	MessageDirection string      `json:"message_direction,omitempty"`
	MessageState     string      `json:"message_state,omitempty"`
	MessageType      string      `json:"message_type,omitempty"`
	MessageUUID      string      `json:"message_uuid,omitempty"`
	MessageTime      string      `json:"message_time,omitempty"`
	ResourceURI      string      `json:"resource_uri,omitempty"`
	TotalAmount      string      `json:"total_amount,omitempty"`
	TotalRate        string      `json:"total_rate,omitempty"`
	Units            int         `json:"units,omitempty"`
	PowerpackID      string      `json:"powerpack_id,omitempty"`
	RequesterIP      interface{} `json:"requester_ip,omitempty"`
}

// ListParams holds query parameters for listing messages.
type ListParams struct {
	Limit              int    `url:"limit,omitempty"`
	Offset             int    `url:"offset,omitempty"`
	MessageDirection   string `url:"message_direction,omitempty"`
	MessageState       string `url:"message_state,omitempty"`
	MessageType        string `url:"message_type,omitempty"`
	MessageTimeGt      string `url:"message_time__gt,omitempty"`
	MessageTimeGte     string `url:"message_time__gte,omitempty"`
	MessageTimeLt      string `url:"message_time__lt,omitempty"`
	MessageTimeLte     string `url:"message_time__lte,omitempty"`
	Subaccount         string `url:"subaccount,omitempty"`
	ErrorCode          int    `url:"error_code,omitempty"`
	PowerpackID        string `url:"powerpack_id,omitempty"`
	FromNumber         string `url:"from_number,omitempty"`
	ToNumber           string `url:"to_number,omitempty"`
	ConversationID     string `url:"conversation_id,omitempty"`
	ConversationOrigin string `url:"conversation_origin,omitempty"`
}

// ListResponse holds a paginated list of messages.
type ListResponse struct {
	ApiID   string            `json:"api_id"`
	Objects []MessageResponse `json:"objects"`
	Meta    Meta              `json:"meta"`
}

// MediaResponse holds media files for a message.
type MediaResponse struct {
	ApiID   string        `json:"api_id"`
	Objects []interface{} `json:"objects"`
}

// Create sends a message (SMS, MMS, or WhatsApp).
func (s *Service) Create(params CreateParams) (*CreateResponse, error) {
	var result CreateResponse
	err := s.client.Post(fmt.Sprintf("%s/Message/", s.prefix), params, &result)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// Get retrieves message details.
func (s *Service) Get(messageUUID string) (*MessageResponse, error) {
	var result MessageResponse
	err := s.client.Get(fmt.Sprintf("%s/Message/%s/", s.prefix, messageUUID), nil, &result)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// List retrieves a paginated list of messages.
func (s *Service) List(params ListParams) (*ListResponse, error) {
	var result ListResponse
	err := s.client.Get(fmt.Sprintf("%s/Message/", s.prefix), params, &result)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// ListMedia retrieves media files for a message.
func (s *Service) ListMedia(messageUUID string) (*MediaResponse, error) {
	var result MediaResponse
	err := s.client.Get(fmt.Sprintf("%s/Message/%s/Media/", s.prefix, messageUUID), nil, &result)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// Template is a fluent builder for WhatsApp template payloads.
type Template struct {
	name         string
	language     string
	headerParams []map[string]interface{}
	bodyParams   []map[string]interface{}
	buttonParams []map[string]interface{}
}

// NewTemplate creates a new WhatsApp template builder.
func NewTemplate(name, language string) *Template {
	if language == "" {
		language = "en"
	}
	return &Template{name: name, language: language}
}

// AddHeaderParam adds a text parameter to the header component.
func (t *Template) AddHeaderParam(value string) *Template {
	t.headerParams = append(t.headerParams, map[string]interface{}{
		"type": "text",
		"text": value,
	})
	return t
}

// AddHeaderMedia adds a media header (image, video, or document URL).
func (t *Template) AddHeaderMedia(url string) *Template {
	t.headerParams = append(t.headerParams, map[string]interface{}{
		"type":  "media",
		"media": url,
	})
	return t
}

// AddBodyParam adds a text parameter to the body component.
func (t *Template) AddBodyParam(value string) *Template {
	t.bodyParams = append(t.bodyParams, map[string]interface{}{
		"type": "text",
		"text": value,
	})
	return t
}

// AddBodyCurrency adds a currency parameter to the body component.
func (t *Template) AddBodyCurrency(fallback, code string, amount1000 int) *Template {
	t.bodyParams = append(t.bodyParams, map[string]interface{}{
		"type": "currency",
		"currency": map[string]interface{}{
			"fallback_value": fallback,
			"code":           code,
			"amount_1000":    amount1000,
		},
	})
	return t
}

// AddBodyDatetime adds a date-time parameter to the body component.
func (t *Template) AddBodyDatetime(fallback string) *Template {
	t.bodyParams = append(t.bodyParams, map[string]interface{}{
		"type": "date_time",
		"date_time": map[string]interface{}{
			"fallback_value": fallback,
		},
	})
	return t
}

// AddButtonParam adds a button parameter.
func (t *Template) AddButtonParam(subType string, index int, value string) *Template {
	t.buttonParams = append(t.buttonParams, map[string]interface{}{
		"type":     "button",
		"sub_type": subType,
		"index":    fmt.Sprintf("%d", index),
		"parameters": []map[string]interface{}{
			{"type": "text", "text": value},
		},
	})
	return t
}

// Build returns the template dict ready for CreateParams.Template.
func (t *Template) Build() map[string]interface{} {
	var components []map[string]interface{}

	if len(t.headerParams) > 0 {
		components = append(components, map[string]interface{}{
			"type":       "header",
			"parameters": t.headerParams,
		})
	}

	if len(t.bodyParams) > 0 {
		components = append(components, map[string]interface{}{
			"type":       "body",
			"parameters": t.bodyParams,
		})
	}

	components = append(components, t.buttonParams...)

	payload := map[string]interface{}{
		"name":     t.name,
		"language": t.language,
	}
	if len(components) > 0 {
		payload["components"] = components
	}

	return payload
}

// InteractiveButton builds a WhatsApp interactive button message payload.
func InteractiveButton(bodyText string, buttons []map[string]string, header map[string]interface{}, footerText string) map[string]interface{} {
	actionButtons := make([]map[string]interface{}, len(buttons))
	for i, b := range buttons {
		actionButtons[i] = map[string]interface{}{
			"type": "reply",
			"reply": map[string]interface{}{
				"id":    b["id"],
				"title": b["title"],
			},
		}
	}

	payload := map[string]interface{}{
		"type": "button",
		"body": map[string]interface{}{"text": bodyText},
		"action": map[string]interface{}{
			"buttons": actionButtons,
		},
	}

	if header != nil {
		payload["header"] = header
	}
	if footerText != "" {
		payload["footer"] = map[string]interface{}{"text": footerText}
	}

	return payload
}

// InteractiveList builds a WhatsApp interactive list message payload.
func InteractiveList(bodyText, buttonText string, sections []map[string]interface{}, headerText, footerText string) map[string]interface{} {
	payload := map[string]interface{}{
		"type": "list",
		"body": map[string]interface{}{"text": bodyText},
		"action": map[string]interface{}{
			"button":   buttonText,
			"sections": sections,
		},
	}

	if headerText != "" {
		payload["header"] = map[string]interface{}{"type": "text", "text": headerText}
	}
	if footerText != "" {
		payload["footer"] = map[string]interface{}{"text": footerText}
	}

	return payload
}

// InteractiveCtaURL builds a WhatsApp interactive CTA URL message payload.
func InteractiveCtaURL(bodyText, buttonTitle, url string, header map[string]interface{}, footerText string) map[string]interface{} {
	payload := map[string]interface{}{
		"type": "cta_url",
		"body": map[string]interface{}{"text": bodyText},
		"action": map[string]interface{}{
			"buttons": []map[string]interface{}{
				{
					"type":  "cta_url",
					"title": buttonTitle,
					"url":   url,
				},
			},
		},
	}

	if header != nil {
		payload["header"] = header
	}
	if footerText != "" {
		payload["footer"] = map[string]interface{}{"text": footerText}
	}

	return payload
}

// BuildLocation builds a location payload for CreateParams.Location.
func BuildLocation(latitude, longitude float64, name, address string) map[string]interface{} {
	payload := map[string]interface{}{
		"latitude":  latitude,
		"longitude": longitude,
	}
	if name != "" {
		payload["name"] = name
	}
	if address != "" {
		payload["address"] = address
	}
	return payload
}
