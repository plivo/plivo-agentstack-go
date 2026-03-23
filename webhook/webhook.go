package webhook

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"net/url"
	"sort"
	"strings"
)

// ValidateSignatureV3 validates a Plivo webhook signature (v3).
//
// Parameters:
//   - method: HTTP method ("GET" or "POST")
//   - uri: Full callback URL
//   - nonce: Value of X-Plivo-Signature-V3-Nonce header
//   - authToken: Your Plivo auth token
//   - v3Signature: Value of X-Plivo-Signature-V3 header
//   - params: Callback parameters (query params for GET, body for POST)
func ValidateSignatureV3(method, uri, nonce, authToken, v3Signature string, params map[string]string) bool {
	var baseURL string

	if strings.ToUpper(method) == "GET" {
		parsed, err := url.Parse(uri)
		if err != nil {
			return false
		}
		// Merge existing query params with provided params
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
		sortedParams := sortedURLEncode(merged)
		baseURL = parsed.Scheme + "://" + parsed.Host + parsed.Path
		if sortedParams != "" {
			baseURL = baseURL + "?" + sortedParams
		}
	} else {
		sortedParams := sortedURLEncode(params)
		if sortedParams != "" {
			baseURL = uri + "." + sortedParams
		} else {
			baseURL = uri
		}
	}

	payload := baseURL + "." + nonce
	mac := hmac.New(sha256.New, []byte(authToken))
	mac.Write([]byte(payload))
	computed := base64.StdEncoding.EncodeToString(mac.Sum(nil))

	// The signature header may contain multiple comma-separated signatures
	signatures := strings.Split(v3Signature, ",")
	for _, sig := range signatures {
		if strings.TrimSpace(sig) == computed {
			return true
		}
	}
	return false
}

func sortedURLEncode(params map[string]string) string {
	if len(params) == 0 {
		return ""
	}
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	values := url.Values{}
	for _, k := range keys {
		values.Set(k, params[k])
	}

	// Build in sorted order
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, url.QueryEscape(k)+"="+url.QueryEscape(params[k]))
	}
	return strings.Join(parts, "&")
}
