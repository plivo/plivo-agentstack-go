package phonenumber_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/plivo/plivo-agentstack-go/internal/transport"
	"github.com/plivo/plivo-agentstack-go/phonenumber"
)

func setupTestServer(t *testing.T, handler http.HandlerFunc) *phonenumber.Service {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	tr := transport.New("TESTID", "TESTTOKEN", transport.WithBaseURL(server.URL))
	return phonenumber.NewService(tr, "/v1/Account/TESTID")
}

func TestList(t *testing.T) {
	svc := setupTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			t.Errorf("expected GET, got %s", r.Method)
		}
		if r.URL.Path != "/v1/Account/TESTID/Number/" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if r.URL.Query().Get("limit") != "5" {
			t.Errorf("expected limit=5, got %s", r.URL.Query().Get("limit"))
		}
		if r.URL.Query().Get("type") != "local" {
			t.Errorf("expected type=local, got %s", r.URL.Query().Get("type"))
		}

		json.NewEncoder(w).Encode(map[string]interface{}{
			"api_id": "list-api-id",
			"objects": []map[string]interface{}{
				{"number": "14155551234", "number_type": "local", "sms_enabled": true},
				{"number": "14155551235", "number_type": "local", "voice_enabled": true},
			},
			"meta": map[string]interface{}{
				"limit":       5,
				"offset":      0,
				"total_count": 2,
			},
		})
	})

	resp, err := svc.List(phonenumber.ListParams{
		Limit: 5,
		Type:  "local",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.ApiID != "list-api-id" {
		t.Errorf("expected api_id 'list-api-id', got %s", resp.ApiID)
	}
	if len(resp.Objects) != 2 {
		t.Errorf("expected 2 numbers, got %d", len(resp.Objects))
	}
	if resp.Objects[0].Number != "14155551234" {
		t.Errorf("expected number '14155551234', got %s", resp.Objects[0].Number)
	}
	if resp.Meta.TotalCount != 2 {
		t.Errorf("expected total_count 2, got %d", resp.Meta.TotalCount)
	}
	if resp.Meta.Limit != 5 {
		t.Errorf("expected limit 5, got %d", resp.Meta.Limit)
	}
}

func TestGet(t *testing.T) {
	svc := setupTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			t.Errorf("expected GET, got %s", r.Method)
		}
		if r.URL.Path != "/v1/Account/TESTID/Number/14155551234/" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}

		json.NewEncoder(w).Encode(map[string]interface{}{
			"api_id":              "get-api-id",
			"number":              "14155551234",
			"alias":               "Main Line",
			"number_type":         "local",
			"country":             "US",
			"city":                "San Francisco",
			"monthly_rental_rate": "0.80000",
			"sms_enabled":         true,
			"voice_enabled":       true,
		})
	})

	resp, err := svc.Get("14155551234")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Number != "14155551234" {
		t.Errorf("expected number '14155551234', got %s", resp.Number)
	}
	if resp.Alias != "Main Line" {
		t.Errorf("expected alias 'Main Line', got %s", resp.Alias)
	}
	if resp.Country != "US" {
		t.Errorf("expected country 'US', got %s", resp.Country)
	}
	if !resp.SMSEnabled {
		t.Errorf("expected sms_enabled true")
	}
	if !resp.VoiceEnabled {
		t.Errorf("expected voice_enabled true")
	}
}

func TestBuy(t *testing.T) {
	svc := setupTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if r.URL.Path != "/v1/Account/TESTID/PhoneNumber/14155551234/" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}

		w.WriteHeader(201)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"api_id":  "buy-api-id",
			"message": "created",
			"status":  "fulfilled",
			"numbers": []map[string]interface{}{
				{"number": "14155551234", "status": "Success"},
			},
		})
	})

	resp, err := svc.Buy("14155551234", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.ApiID != "buy-api-id" {
		t.Errorf("expected api_id 'buy-api-id', got %s", resp.ApiID)
	}
	if resp.Message != "created" {
		t.Errorf("expected message 'created', got %s", resp.Message)
	}
	if resp.Status != "fulfilled" {
		t.Errorf("expected status 'fulfilled', got %s", resp.Status)
	}
	if len(resp.Numbers) != 1 {
		t.Fatalf("expected 1 number in response, got %d", len(resp.Numbers))
	}
	if resp.Numbers[0].Number != "14155551234" {
		t.Errorf("expected number '14155551234', got %s", resp.Numbers[0].Number)
	}
}

func TestUpdate(t *testing.T) {
	svc := setupTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if r.URL.Path != "/v1/Account/TESTID/Number/14155551234/" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		body, _ := io.ReadAll(r.Body)
		var params map[string]interface{}
		json.Unmarshal(body, &params)
		if params["alias"] != "Updated Line" {
			t.Errorf("expected alias 'Updated Line', got %v", params["alias"])
		}
		if params["app_id"] != "app-123" {
			t.Errorf("expected app_id 'app-123', got %v", params["app_id"])
		}

		json.NewEncoder(w).Encode(map[string]interface{}{
			"api_id":  "update-api-id",
			"message": "changed",
		})
	})

	resp, err := svc.Update("14155551234", phonenumber.UpdateParams{
		Alias: "Updated Line",
		AppID: "app-123",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.ApiID != "update-api-id" {
		t.Errorf("expected api_id 'update-api-id', got %s", resp.ApiID)
	}
	if resp.Message != "changed" {
		t.Errorf("expected message 'changed', got %s", resp.Message)
	}
}

func TestDelete(t *testing.T) {
	svc := setupTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "DELETE" {
			t.Errorf("expected DELETE, got %s", r.Method)
		}
		if r.URL.Path != "/v1/Account/TESTID/Number/14155551234/" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.WriteHeader(204)
	})

	err := svc.Delete("14155551234")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestSearch(t *testing.T) {
	svc := setupTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			t.Errorf("expected GET, got %s", r.Method)
		}
		if r.URL.Path != "/v1/Account/TESTID/PhoneNumber/" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if r.URL.Query().Get("country_iso") != "US" {
			t.Errorf("expected country_iso=US, got %s", r.URL.Query().Get("country_iso"))
		}
		if r.URL.Query().Get("type") != "local" {
			t.Errorf("expected type=local, got %s", r.URL.Query().Get("type"))
		}
		if r.URL.Query().Get("limit") != "3" {
			t.Errorf("expected limit=3, got %s", r.URL.Query().Get("limit"))
		}

		json.NewEncoder(w).Encode(map[string]interface{}{
			"api_id": "search-api-id",
			"objects": []map[string]interface{}{
				{
					"number":              "14155559000",
					"type":                "local",
					"country":             "US",
					"region":              "California",
					"monthly_rental_rate": "0.80000",
					"sms_enabled":         true,
					"voice_enabled":       true,
				},
				{
					"number":              "14155559001",
					"type":                "local",
					"country":             "US",
					"region":              "California",
					"monthly_rental_rate": "0.80000",
				},
			},
			"meta": map[string]interface{}{
				"limit":       3,
				"offset":      0,
				"total_count": 2,
			},
		})
	})

	resp, err := svc.Search(phonenumber.SearchParams{
		CountryISO: "US",
		Type:       "local",
		Limit:      3,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.ApiID != "search-api-id" {
		t.Errorf("expected api_id 'search-api-id', got %s", resp.ApiID)
	}
	if len(resp.Objects) != 2 {
		t.Errorf("expected 2 search results, got %d", len(resp.Objects))
	}
	if resp.Objects[0].Number != "14155559000" {
		t.Errorf("expected number '14155559000', got %s", resp.Objects[0].Number)
	}
	if resp.Objects[0].Region != "California" {
		t.Errorf("expected region 'California', got %s", resp.Objects[0].Region)
	}
	if resp.Meta.TotalCount != 2 {
		t.Errorf("expected total_count 2, got %d", resp.Meta.TotalCount)
	}
}

func TestLookupGet(t *testing.T) {
	// Lookup uses /v1/Number/{number} (no Account prefix), so we need
	// to handle that path in the mock server.
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			t.Errorf("expected GET, got %s", r.Method)
		}
		if r.URL.Path != "/v1/Number/14155551234" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if r.URL.Query().Get("type") != "carrier" {
			t.Errorf("expected type=carrier, got %s", r.URL.Query().Get("type"))
		}

		json.NewEncoder(w).Encode(map[string]interface{}{
			"api_id":       "lookup-api-id",
			"phone_number": "14155551234",
			"country": map[string]interface{}{
				"iso2": "US",
				"name": "United States",
			},
			"carrier": map[string]interface{}{
				"mobile_country_code": "310",
				"mobile_network_code": "120",
				"name":                "Sprint",
				"type":                "mobile",
			},
			"format": map[string]interface{}{
				"e164":          "+14155551234",
				"international": "+1 415-555-1234",
				"national":      "(415) 555-1234",
			},
			"resource_uri": "/v1/Number/14155551234",
		})
	}))
	t.Cleanup(server.Close)
	tr := transport.New("TESTID", "TESTTOKEN", transport.WithBaseURL(server.URL))
	svc := phonenumber.NewService(tr, "/v1/Account/TESTID")

	resp, err := svc.Lookup.Get("14155551234", "carrier")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.ApiID != "lookup-api-id" {
		t.Errorf("expected api_id 'lookup-api-id', got %s", resp.ApiID)
	}
	if resp.PhoneNumber != "14155551234" {
		t.Errorf("expected phone_number '14155551234', got %s", resp.PhoneNumber)
	}
	if resp.ResourceURI != "/v1/Number/14155551234" {
		t.Errorf("expected resource_uri '/v1/Number/14155551234', got %s", resp.ResourceURI)
	}
	// Verify carrier is populated (it's interface{}, so check non-nil)
	if resp.Carrier == nil {
		t.Errorf("expected carrier to be non-nil")
	}
	// Verify country is populated
	if resp.Country == nil {
		t.Errorf("expected country to be non-nil")
	}
}

func TestLookupGetDefaultType(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// When empty string is passed, it should default to "carrier"
		if r.URL.Query().Get("type") != "carrier" {
			t.Errorf("expected type=carrier (default), got %s", r.URL.Query().Get("type"))
		}

		json.NewEncoder(w).Encode(map[string]interface{}{
			"api_id":       "lookup-default-api-id",
			"phone_number": "14155551234",
		})
	}))
	t.Cleanup(server.Close)
	tr := transport.New("TESTID", "TESTTOKEN", transport.WithBaseURL(server.URL))
	svc := phonenumber.NewService(tr, "/v1/Account/TESTID")

	resp, err := svc.Lookup.Get("14155551234", "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.ApiID != "lookup-default-api-id" {
		t.Errorf("expected api_id 'lookup-default-api-id', got %s", resp.ApiID)
	}
}
