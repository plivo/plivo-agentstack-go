package messaging_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/plivo/plivo-agentstack-go/internal/transport"
	"github.com/plivo/plivo-agentstack-go/messaging"
)

func setupTestServer(t *testing.T, handler http.HandlerFunc) *messaging.Service {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	tr := transport.New("TESTID", "TESTTOKEN", transport.WithBaseURL(server.URL))
	return messaging.NewService(tr, "/v1/Account/TESTID")
}

func TestCreate(t *testing.T) {
	svc := setupTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if r.URL.Path != "/v1/Account/TESTID/Message/" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		body, _ := io.ReadAll(r.Body)
		var params map[string]interface{}
		json.Unmarshal(body, &params)
		if params["dst"] != "14155551234" {
			t.Errorf("expected dst '14155551234', got %v", params["dst"])
		}
		if params["src"] != "14155554321" {
			t.Errorf("expected src '14155554321', got %v", params["src"])
		}
		if params["text"] != "Hello" {
			t.Errorf("expected text 'Hello', got %v", params["text"])
		}

		w.WriteHeader(202)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"api_id":       "test-api-id",
			"message":      "message(s) queued",
			"message_uuid": []string{"msg-uuid-1"},
		})
	})

	resp, err := svc.Create(messaging.CreateParams{
		Dst:  "14155551234",
		Src:  "14155554321",
		Text: "Hello",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.ApiID != "test-api-id" {
		t.Errorf("expected api_id 'test-api-id', got %s", resp.ApiID)
	}
	if resp.Message != "message(s) queued" {
		t.Errorf("expected message 'message(s) queued', got %s", resp.Message)
	}
	if len(resp.MessageUUID) != 1 || resp.MessageUUID[0] != "msg-uuid-1" {
		t.Errorf("expected message_uuid ['msg-uuid-1'], got %v", resp.MessageUUID)
	}
}

func TestGet(t *testing.T) {
	svc := setupTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			t.Errorf("expected GET, got %s", r.Method)
		}
		if r.URL.Path != "/v1/Account/TESTID/Message/msg-uuid-1/" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}

		json.NewEncoder(w).Encode(map[string]interface{}{
			"api_id":            "get-api-id",
			"from_number":       "14155554321",
			"to_number":         "14155551234",
			"message_direction": "outbound",
			"message_state":     "delivered",
			"message_type":      "sms",
			"message_uuid":      "msg-uuid-1",
			"total_amount":      "0.00500",
			"total_rate":        "0.00500",
			"units":             1,
		})
	})

	resp, err := svc.Get("msg-uuid-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.MessageUUID != "msg-uuid-1" {
		t.Errorf("expected message_uuid 'msg-uuid-1', got %s", resp.MessageUUID)
	}
	if resp.From != "14155554321" {
		t.Errorf("expected from '14155554321', got %s", resp.From)
	}
	if resp.To != "14155551234" {
		t.Errorf("expected to '14155551234', got %s", resp.To)
	}
	if resp.MessageState != "delivered" {
		t.Errorf("expected message_state 'delivered', got %s", resp.MessageState)
	}
	if resp.Units != 1 {
		t.Errorf("expected units 1, got %d", resp.Units)
	}
}

func TestList(t *testing.T) {
	svc := setupTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			t.Errorf("expected GET, got %s", r.Method)
		}
		if r.URL.Path != "/v1/Account/TESTID/Message/" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if r.URL.Query().Get("limit") != "10" {
			t.Errorf("expected limit=10, got %s", r.URL.Query().Get("limit"))
		}
		if r.URL.Query().Get("message_direction") != "outbound" {
			t.Errorf("expected message_direction=outbound, got %s", r.URL.Query().Get("message_direction"))
		}

		json.NewEncoder(w).Encode(map[string]interface{}{
			"api_id": "list-api-id",
			"objects": []map[string]interface{}{
				{"message_uuid": "msg-1", "message_state": "delivered"},
				{"message_uuid": "msg-2", "message_state": "sent"},
			},
			"meta": map[string]interface{}{
				"limit":       10,
				"offset":      0,
				"total_count": 2,
			},
		})
	})

	resp, err := svc.List(messaging.ListParams{
		Limit:            10,
		MessageDirection: "outbound",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.ApiID != "list-api-id" {
		t.Errorf("expected api_id 'list-api-id', got %s", resp.ApiID)
	}
	if len(resp.Objects) != 2 {
		t.Errorf("expected 2 messages, got %d", len(resp.Objects))
	}
	if resp.Meta.TotalCount != 2 {
		t.Errorf("expected total_count 2, got %d", resp.Meta.TotalCount)
	}
	if resp.Meta.Limit != 10 {
		t.Errorf("expected limit 10, got %d", resp.Meta.Limit)
	}
}

func TestListMedia(t *testing.T) {
	svc := setupTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			t.Errorf("expected GET, got %s", r.Method)
		}
		if r.URL.Path != "/v1/Account/TESTID/Message/msg-uuid-1/Media/" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}

		json.NewEncoder(w).Encode(map[string]interface{}{
			"api_id": "media-api-id",
			"objects": []interface{}{
				map[string]interface{}{
					"media_id":  "media-1",
					"media_url": "https://media.plivo.com/media-1.jpg",
				},
			},
		})
	})

	resp, err := svc.ListMedia("msg-uuid-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.ApiID != "media-api-id" {
		t.Errorf("expected api_id 'media-api-id', got %s", resp.ApiID)
	}
	if len(resp.Objects) != 1 {
		t.Errorf("expected 1 media object, got %d", len(resp.Objects))
	}
}

func TestTemplateBuild(t *testing.T) {
	tmpl := messaging.NewTemplate("order_update", "en_US").
		AddHeaderParam("Order #1234").
		AddBodyParam("John").
		AddBodyParam("shipped").
		AddButtonParam("url", 0, "track123")

	result := tmpl.Build()

	if result["name"] != "order_update" {
		t.Errorf("expected name 'order_update', got %v", result["name"])
	}
	if result["language"] != "en_US" {
		t.Errorf("expected language 'en_US', got %v", result["language"])
	}

	components, ok := result["components"].([]map[string]interface{})
	if !ok {
		t.Fatalf("expected components to be []map[string]interface{}, got %T", result["components"])
	}

	// Should have: header, body, and one button component
	if len(components) != 3 {
		t.Fatalf("expected 3 components, got %d", len(components))
	}

	// Header component
	if components[0]["type"] != "header" {
		t.Errorf("expected first component type 'header', got %v", components[0]["type"])
	}
	headerParams := components[0]["parameters"].([]map[string]interface{})
	if len(headerParams) != 1 {
		t.Errorf("expected 1 header param, got %d", len(headerParams))
	}
	if headerParams[0]["text"] != "Order #1234" {
		t.Errorf("expected header text 'Order #1234', got %v", headerParams[0]["text"])
	}

	// Body component
	if components[1]["type"] != "body" {
		t.Errorf("expected second component type 'body', got %v", components[1]["type"])
	}
	bodyParams := components[1]["parameters"].([]map[string]interface{})
	if len(bodyParams) != 2 {
		t.Errorf("expected 2 body params, got %d", len(bodyParams))
	}
	if bodyParams[0]["text"] != "John" {
		t.Errorf("expected first body param 'John', got %v", bodyParams[0]["text"])
	}
	if bodyParams[1]["text"] != "shipped" {
		t.Errorf("expected second body param 'shipped', got %v", bodyParams[1]["text"])
	}

	// Button component
	if components[2]["type"] != "button" {
		t.Errorf("expected third component type 'button', got %v", components[2]["type"])
	}
	if components[2]["sub_type"] != "url" {
		t.Errorf("expected button sub_type 'url', got %v", components[2]["sub_type"])
	}
	if components[2]["index"] != "0" {
		t.Errorf("expected button index '0', got %v", components[2]["index"])
	}
}

func TestTemplateBuildDefaultLanguage(t *testing.T) {
	tmpl := messaging.NewTemplate("hello", "")
	result := tmpl.Build()

	if result["language"] != "en" {
		t.Errorf("expected default language 'en', got %v", result["language"])
	}
	// No components when none are added
	if _, ok := result["components"]; ok {
		t.Errorf("expected no components key when none are added")
	}
}

func TestInteractiveButton(t *testing.T) {
	buttons := []map[string]string{
		{"id": "btn-1", "title": "Yes"},
		{"id": "btn-2", "title": "No"},
	}
	header := map[string]interface{}{"type": "text", "text": "Confirm?"}

	result := messaging.InteractiveButton("Do you accept?", buttons, header, "Reply quickly")

	if result["type"] != "button" {
		t.Errorf("expected type 'button', got %v", result["type"])
	}

	body := result["body"].(map[string]interface{})
	if body["text"] != "Do you accept?" {
		t.Errorf("expected body text 'Do you accept?', got %v", body["text"])
	}

	action := result["action"].(map[string]interface{})
	actionButtons := action["buttons"].([]map[string]interface{})
	if len(actionButtons) != 2 {
		t.Fatalf("expected 2 action buttons, got %d", len(actionButtons))
	}
	if actionButtons[0]["type"] != "reply" {
		t.Errorf("expected action button type 'reply', got %v", actionButtons[0]["type"])
	}
	reply := actionButtons[0]["reply"].(map[string]interface{})
	if reply["id"] != "btn-1" {
		t.Errorf("expected reply id 'btn-1', got %v", reply["id"])
	}
	if reply["title"] != "Yes" {
		t.Errorf("expected reply title 'Yes', got %v", reply["title"])
	}

	headerOut := result["header"].(map[string]interface{})
	if headerOut["text"] != "Confirm?" {
		t.Errorf("expected header text 'Confirm?', got %v", headerOut["text"])
	}

	footer := result["footer"].(map[string]interface{})
	if footer["text"] != "Reply quickly" {
		t.Errorf("expected footer text 'Reply quickly', got %v", footer["text"])
	}
}

func TestInteractiveButtonNoHeaderNoFooter(t *testing.T) {
	buttons := []map[string]string{
		{"id": "btn-1", "title": "OK"},
	}

	result := messaging.InteractiveButton("Tap OK", buttons, nil, "")

	if _, ok := result["header"]; ok {
		t.Errorf("expected no header when nil is passed")
	}
	if _, ok := result["footer"]; ok {
		t.Errorf("expected no footer when empty string is passed")
	}
}

func TestInteractiveList(t *testing.T) {
	sections := []map[string]interface{}{
		{
			"title": "Section 1",
			"rows": []map[string]interface{}{
				{"id": "row-1", "title": "Option A"},
				{"id": "row-2", "title": "Option B"},
			},
		},
	}

	result := messaging.InteractiveList("Pick one", "View Options", sections, "Menu", "Powered by Plivo")

	if result["type"] != "list" {
		t.Errorf("expected type 'list', got %v", result["type"])
	}

	body := result["body"].(map[string]interface{})
	if body["text"] != "Pick one" {
		t.Errorf("expected body text 'Pick one', got %v", body["text"])
	}

	action := result["action"].(map[string]interface{})
	if action["button"] != "View Options" {
		t.Errorf("expected action button 'View Options', got %v", action["button"])
	}
	actionSections := action["sections"].([]map[string]interface{})
	if len(actionSections) != 1 {
		t.Fatalf("expected 1 section, got %d", len(actionSections))
	}
	if actionSections[0]["title"] != "Section 1" {
		t.Errorf("expected section title 'Section 1', got %v", actionSections[0]["title"])
	}

	header := result["header"].(map[string]interface{})
	if header["type"] != "text" {
		t.Errorf("expected header type 'text', got %v", header["type"])
	}
	if header["text"] != "Menu" {
		t.Errorf("expected header text 'Menu', got %v", header["text"])
	}

	footer := result["footer"].(map[string]interface{})
	if footer["text"] != "Powered by Plivo" {
		t.Errorf("expected footer text 'Powered by Plivo', got %v", footer["text"])
	}
}

func TestInteractiveListNoHeaderNoFooter(t *testing.T) {
	sections := []map[string]interface{}{
		{"title": "S1", "rows": []map[string]interface{}{{"id": "r1", "title": "R1"}}},
	}

	result := messaging.InteractiveList("Body", "Go", sections, "", "")

	if _, ok := result["header"]; ok {
		t.Errorf("expected no header when empty string is passed")
	}
	if _, ok := result["footer"]; ok {
		t.Errorf("expected no footer when empty string is passed")
	}
}

func TestInteractiveCtaURL(t *testing.T) {
	header := map[string]interface{}{"type": "text", "text": "Visit Us"}

	result := messaging.InteractiveCtaURL("Check our website", "Open", "https://example.com", header, "Plivo")

	if result["type"] != "cta_url" {
		t.Errorf("expected type 'cta_url', got %v", result["type"])
	}

	body := result["body"].(map[string]interface{})
	if body["text"] != "Check our website" {
		t.Errorf("expected body text 'Check our website', got %v", body["text"])
	}

	action := result["action"].(map[string]interface{})
	actionButtons := action["buttons"].([]map[string]interface{})
	if len(actionButtons) != 1 {
		t.Fatalf("expected 1 CTA button, got %d", len(actionButtons))
	}
	if actionButtons[0]["type"] != "cta_url" {
		t.Errorf("expected button type 'cta_url', got %v", actionButtons[0]["type"])
	}
	if actionButtons[0]["title"] != "Open" {
		t.Errorf("expected button title 'Open', got %v", actionButtons[0]["title"])
	}
	if actionButtons[0]["url"] != "https://example.com" {
		t.Errorf("expected button url 'https://example.com', got %v", actionButtons[0]["url"])
	}

	headerOut := result["header"].(map[string]interface{})
	if headerOut["text"] != "Visit Us" {
		t.Errorf("expected header text 'Visit Us', got %v", headerOut["text"])
	}

	footer := result["footer"].(map[string]interface{})
	if footer["text"] != "Plivo" {
		t.Errorf("expected footer text 'Plivo', got %v", footer["text"])
	}
}

func TestInteractiveCtaURLNoHeaderNoFooter(t *testing.T) {
	result := messaging.InteractiveCtaURL("Body", "Click", "https://example.com", nil, "")

	if _, ok := result["header"]; ok {
		t.Errorf("expected no header when nil is passed")
	}
	if _, ok := result["footer"]; ok {
		t.Errorf("expected no footer when empty string is passed")
	}
}

func TestBuildLocation(t *testing.T) {
	result := messaging.BuildLocation(37.7749, -122.4194, "Plivo HQ", "123 Market St")

	if result["latitude"] != 37.7749 {
		t.Errorf("expected latitude 37.7749, got %v", result["latitude"])
	}
	if result["longitude"] != -122.4194 {
		t.Errorf("expected longitude -122.4194, got %v", result["longitude"])
	}
	if result["name"] != "Plivo HQ" {
		t.Errorf("expected name 'Plivo HQ', got %v", result["name"])
	}
	if result["address"] != "123 Market St" {
		t.Errorf("expected address '123 Market St', got %v", result["address"])
	}
}

func TestBuildLocationWithoutNameAndAddress(t *testing.T) {
	result := messaging.BuildLocation(40.7128, -74.0060, "", "")

	if result["latitude"] != 40.7128 {
		t.Errorf("expected latitude 40.7128, got %v", result["latitude"])
	}
	if result["longitude"] != -74.0060 {
		t.Errorf("expected longitude -74.0060, got %v", result["longitude"])
	}
	if _, ok := result["name"]; ok {
		t.Errorf("expected no name when empty string is passed")
	}
	if _, ok := result["address"]; ok {
		t.Errorf("expected no address when empty string is passed")
	}
}
