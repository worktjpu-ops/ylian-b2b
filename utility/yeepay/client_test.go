package yeepay

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

var testKey = "MIIEvgIBADANBgkqhkiG9w0BAQEFAASCBKgwggSkAgEAAoIBAQC+drUtl1/I8dzmSh9khv6GWhWYBMGb9+JAglkWRuy8IbdWtXtzw36w/ctnoU1sYmEiT3CgyTv3ccX0Ddou8YmOw2g4KdVFDYZi9m0BGcaJQLZl9KKRaV053ih3x48jde0O00GN554YqE4THdPsAhU8krowdYzfk4MbQnm+CYJlXCyVFK+oJhA75cJ2j/nvoIaWVshCKPkkQgBnatdPhsEcrHYOnFinGOGhjerwhl73nc4CzjHZjyEjAv45V8fVVdPiqIQ2yCUxRuyvhBXbTNZiLsHXdh5II2TfJU7Am+cOCzb3Xni11QoK7qNN7BBzPX4Y1EQJkEntbZ6vPtQkwkMJAgMBAAECggEAJGsX2Rwa71YZ5jnRl1v9ooxqmRr9tzg2fZ2+8ZTFsvJid1Szwo6ktKyOnmXYI0uLZa9ZapEX44hQcMpOSBAcvJzOGoEbO70qj1Utwhpe3UMvrT6R8Cp8rjI1vDN/AemMVrubywm479+MsDiRm0zJqT+oFNiBQ4XV+ZokI6t3ULBy9UccWeKwOibI6fy1UQA4xcI35IiN+H7XO2Qr/sku9mrN5zvlYpC/8XqMSQmyEYQxJMfA+d4H7d5AK5wNnhqAdNwIdcw7KfQDITBBnzIUOCLg77/OnC17iqERfLZ5iNX6OjEZljRKA7K7aGmlp2rdHJMm3x131GVW/ta/pGBj9QKBgQDSR1j1fiUvR7wrmXTFLjId/EA9JIZPhjK14mSF+BwFptr88RQcd3mre2UUXwHpGt04gvDjYXgsNTOERtWp4oaudPOgtdxya1+zokVM76rr96Wv47CTjAwyS2pdJI5HIz9x5MOyUzrOivv65des96MyDfbf0J8+L5+AUKV9i4q1bQKBgQDn4GgQIQtnBZkqaUL0XpsGX/po4cebsv42hSOVoZH92NospNzS4XvO2cK4AUeEy/BmVGOCVe6vboontVmGccCIfxD4fNDQjLA7SiqpPxIBfxcMuEXEWDjPE2DPGXEQAmv6Lza2pg+zC4dSdDk4eTef7hM3u6TfZJvmxL+0RdXujQKBgQDJQZpGFD74uprBy/T0CBvVkSnWm0+la1a7uHvnsSj4y9MKhp5uBHfCBa8fyTLl7V1QChsONaqz/RNahgVXvMSU0sCez5C3PkdxgVz8nuKjR/oflzfYcBD4Ti/2B9fZBEZj9sTKt1gweNtlLni3Rqi+bpkba+wNs7zgLc/GkjjnHQKBgFDjWan2vRGNRGclHTQ+JHpO1P3tdUJ9aG0AeO9j05foJAPa5yWxfw0jreeemqJaulwYKDZ5X7BXMV60xqw91lpHaVYlxHpb+cZVExjDZbab7SCEz+G0nOyv59+XEnfxQFWgTsfcmjFtXiGHZcarkpn55T5V+Sfs4u3XyMBMdFqpAoGBAJQJ118Zp7hRaC0N1zFbxfLTkgjJ13lOuAXAOLmn28hKdLNZBrJzTCe3kmeFZWHrk+iWIv5R5A1i+uOUUZEVB0JnB7D0l6g5EPaR6Ge4kHiIKZHj56KWWnc8nuB98amSXKaM4EdYCIRqxZXtQebjYq0B9L1J02zuEU0cbjkZ09II"
var testAppId = "app_10090627611"
var merchantNo = "10090627611"

// setup sets up a test HTTP server along with a Client that is
// configured to talk to that test server.  Tests should register handlers on
// mux which provide mock responses for the API method being tested.
func setup(t *testing.T) (*http.ServeMux, *Client) {
	// mux is the HTTP request multiplexer used with the test server.
	mux := http.NewServeMux()

	// server is a test HTTP server used to provide mock API responses.
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)

	client, err := NewClientFromString(testAppId, testKey)
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}
	client.testUrl = server.URL
	return mux, client
}

func testMethod(t *testing.T, r *http.Request, want string) {
	if got := r.Method; got != want {
		t.Errorf("Request method: %s, want %s", got, want)
	}
}

func testBody(t *testing.T, r *http.Request, want string) {
	buffer := new(bytes.Buffer)
	_, err := buffer.ReadFrom(r.Body)
	if err != nil {
		t.Fatalf("Failed to Read Body: %v", err)
	}

	if got := buffer.String(); got != want {
		t.Errorf("Request body: %s, want %s", got, want)
	}
}

func testParams(t *testing.T, r *http.Request, want string) {
	if got := r.URL.RawQuery; got != want {
		t.Errorf("Request query: %s, want %s", got, want)
	}
}

func TestParseYopPrivateKey(t *testing.T) {
	type args struct {
		privateKeyStr string
	}
	tests := []struct {
		name    string
		args    args
		wantErr assert.ErrorAssertionFunc
	}{
		{"test key", args{testKey}, assert.NoError},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotPrivateKey, err := ParseYopPrivateKey(tt.args.privateKeyStr)
			if !tt.wantErr(t, err, fmt.Sprintf("ParseYopPrivateKey(%v)", tt.args.privateKeyStr)) {
				return
			}
			assert.NotNil(t, gotPrivateKey)
		})
	}
}
