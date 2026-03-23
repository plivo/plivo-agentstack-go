package webhook

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"net/url"
	"sort"
	"strings"
	"testing"
)

// computeExpectedSignature replicates the V3 signature computation so we can
// build a known-good signature in tests.
func computeExpectedSignature(method, uri, nonce, authToken string, params map[string]string) string {
	var baseURL string

	if strings.ToUpper(method) == "GET" {
		parsed, _ := url.Parse(uri)
		existing := parsed.Query()
		merged := make(map[string]string)
		for k, v := range existing {
			if len(v) > 0 {
				merged[k] = v[0]
			}
		}
		for k, v := range params {
			merged[k] = v
		}
		sortedParams := testSortedURLEncode(merged)
		baseURL = parsed.Scheme + "://" + parsed.Host + parsed.Path
		if sortedParams != "" {
			baseURL = baseURL + "?" + sortedParams
		}
	} else {
		sortedParams := testSortedURLEncode(params)
		if sortedParams != "" {
			baseURL = uri + "." + sortedParams
		} else {
			baseURL = uri
		}
	}

	payload := baseURL + "." + nonce
	mac := hmac.New(sha256.New, []byte(authToken))
	mac.Write([]byte(payload))
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

func testSortedURLEncode(params map[string]string) string {
	if len(params) == 0 {
		return ""
	}
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, url.QueryEscape(k)+"="+url.QueryEscape(params[k]))
	}
	return strings.Join(parts, "&")
}

func TestValidateSignatureV3Post(t *testing.T) {
	authToken := "my_secret_auth_token"
	uri := "https://example.com/webhook/plivo"
	nonce := "rAnDoMnOnCe123"
	params := map[string]string{
		"CallUUID": "abc-123",
		"From":     "+14155551234",
		"To":       "+19876543210",
	}

	expected := computeExpectedSignature("POST", uri, nonce, authToken, params)

	valid := ValidateSignatureV3("POST", uri, nonce, authToken, expected, params)
	if !valid {
		t.Error("expected valid POST signature to return true")
	}
}

func TestValidateSignatureV3Invalid(t *testing.T) {
	authToken := "my_secret_auth_token"
	uri := "https://example.com/webhook/plivo"
	nonce := "rAnDoMnOnCe123"
	params := map[string]string{
		"CallUUID": "abc-123",
	}

	valid := ValidateSignatureV3("POST", uri, nonce, authToken, "wrongsignature==", params)
	if valid {
		t.Error("expected invalid signature to return false")
	}
}

func TestValidateSignatureV3Get(t *testing.T) {
	authToken := "test_token_456"
	uri := "https://example.com/callback"
	nonce := "nonce-get-test"
	params := map[string]string{
		"status": "completed",
		"id":     "call-789",
	}

	expected := computeExpectedSignature("GET", uri, nonce, authToken, params)

	valid := ValidateSignatureV3("GET", uri, nonce, authToken, expected, params)
	if !valid {
		t.Error("expected valid GET signature to return true")
	}
}

func TestValidateSignatureV3EmptyParams(t *testing.T) {
	authToken := "token-empty"
	uri := "https://example.com/hook"
	nonce := "nonce-empty"
	params := map[string]string{}

	expected := computeExpectedSignature("POST", uri, nonce, authToken, params)

	valid := ValidateSignatureV3("POST", uri, nonce, authToken, expected, params)
	if !valid {
		t.Error("expected valid signature with empty params to return true")
	}
}

func TestValidateSignatureV3MultipleSignatures(t *testing.T) {
	authToken := "multi-sig-token"
	uri := "https://example.com/webhook"
	nonce := "nonce-multi"
	params := map[string]string{"key": "value"}

	expected := computeExpectedSignature("POST", uri, nonce, authToken, params)

	multiSig := "invalidfirstsig==," + expected
	valid := ValidateSignatureV3("POST", uri, nonce, authToken, multiSig, params)
	if !valid {
		t.Error("expected valid signature when correct sig is in comma-separated list")
	}
}
