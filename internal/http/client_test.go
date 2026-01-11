package http

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNewClient(t *testing.T) {
	config := &Config{
		URL:       "https://api.example.com/test",
		Host:      "https://example.com",
		BasicAuth: "user:pass",
		Bearer:    "token123",
		Cookies:   "session=abc",
	}

	client := NewClient(config)

	if client == nil {
		t.Fatal("NewClient returned nil")
	}

	if client.config != config {
		t.Error("Client config not set correctly")
	}

	if client.httpClient == nil {
		t.Error("HTTP client not initialized")
	}
}

func TestMakePreflightRequest(t *testing.T) {
	tests := []struct {
		name           string
		config         *Config
		wantOrigin     string
		wantMethod     string
		wantReqHeaders string
	}{
		{
			name: "basic preflight without credentials",
			config: &Config{
				URL:  "test-url",
				Host: "https://example.com",
			},
			wantOrigin:     "https://example.com",
			wantMethod:     "GET",
			wantReqHeaders: "",
		},
		{
			name: "preflight with basic auth",
			config: &Config{
				URL:       "test-url",
				Host:      "https://example.com",
				BasicAuth: "user:pass",
			},
			wantOrigin:     "https://example.com",
			wantMethod:     "GET",
			wantReqHeaders: "Authorization",
		},
		{
			name: "preflight with bearer token",
			config: &Config{
				URL:    "test-url",
				Host:   "https://example.com",
				Bearer: "token123",
			},
			wantOrigin:     "https://example.com",
			wantMethod:     "GET",
			wantReqHeaders: "Authorization",
		},
		{
			name: "preflight with cookies",
			config: &Config{
				URL:     "test-url",
				Host:    "https://example.com",
				Cookies: "session=abc",
			},
			wantOrigin:     "https://example.com",
			wantMethod:     "GET",
			wantReqHeaders: "Cookie",
		},
		{
			name: "preflight with all credentials",
			config: &Config{
				URL:       "test-url",
				Host:      "https://example.com",
				BasicAuth: "user:pass",
				Cookies:   "session=abc",
			},
			wantOrigin:     "https://example.com",
			wantMethod:     "GET",
			wantReqHeaders: "Authorization, Cookie",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				// Verify request headers
				if r.Method != "OPTIONS" {
					t.Errorf("Expected OPTIONS method, got %s", r.Method)
				}

				origin := r.Header.Get("Origin")
				if origin != tt.wantOrigin {
					t.Errorf("Expected Origin %s, got %s", tt.wantOrigin, origin)
				}

				method := r.Header.Get("Access-Control-Request-Method")
				if method != tt.wantMethod {
					t.Errorf("Expected Access-Control-Request-Method %s, got %s", tt.wantMethod, method)
				}

				if tt.wantReqHeaders != "" {
					reqHeaders := r.Header.Get("Access-Control-Request-Headers")
					if reqHeaders != tt.wantReqHeaders {
						t.Errorf("Expected Access-Control-Request-Headers %s, got %s", tt.wantReqHeaders, reqHeaders)
					}
				}

				w.WriteHeader(http.StatusOK)
			}))
			defer server.Close()

			tt.config.URL = server.URL
			client := NewClient(tt.config)

			resp, err := client.MakePreflightRequest()
			if err != nil {
				t.Fatalf("MakePreflightRequest failed: %v", err)
			}
			defer resp.Body.Close()

			if resp.StatusCode != http.StatusOK {
				t.Errorf("Expected status 200, got %d", resp.StatusCode)
			}
		})
	}
}

func TestMakeActualRequest(t *testing.T) {
	tests := []struct {
		name       string
		config     *Config
		wantOrigin string
		wantAuth   string
		wantCookie string
	}{
		{
			name: "request without credentials",
			config: &Config{
				URL:  "test-url",
				Host: "https://example.com",
			},
			wantOrigin: "https://example.com",
			wantAuth:   "",
			wantCookie: "",
		},
		{
			name: "request with basic auth",
			config: &Config{
				URL:       "test-url",
				Host:      "https://example.com",
				BasicAuth: "user:pass",
			},
			wantOrigin: "https://example.com",
			wantAuth:   "Basic dXNlcjpwYXNz", // base64 encoded "user:pass"
			wantCookie: "",
		},
		{
			name: "request with bearer token",
			config: &Config{
				URL:    "test-url",
				Host:   "https://example.com",
				Bearer: "token123",
			},
			wantOrigin: "https://example.com",
			wantAuth:   "Bearer token123",
			wantCookie: "",
		},
		{
			name: "request with cookies",
			config: &Config{
				URL:     "test-url",
				Host:    "https://example.com",
				Cookies: "session=abc; token=xyz",
			},
			wantOrigin: "https://example.com",
			wantAuth:   "",
			wantCookie: "session=abc; token=xyz",
		},
		{
			name: "bearer overrides basic auth",
			config: &Config{
				URL:       "test-url",
				Host:      "https://example.com",
				BasicAuth: "user:pass",
				Bearer:    "token123",
			},
			wantOrigin: "https://example.com",
			wantAuth:   "Bearer token123", // Bearer should override
			wantCookie: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				// Verify request headers
				if r.Method != "GET" {
					t.Errorf("Expected GET method, got %s", r.Method)
				}

				origin := r.Header.Get("Origin")
				if origin != tt.wantOrigin {
					t.Errorf("Expected Origin %s, got %s", tt.wantOrigin, origin)
				}

				auth := r.Header.Get("Authorization")
				if auth != tt.wantAuth {
					t.Errorf("Expected Authorization %s, got %s", tt.wantAuth, auth)
				}

				cookie := r.Header.Get("Cookie")
				if cookie != tt.wantCookie {
					t.Errorf("Expected Cookie %s, got %s", tt.wantCookie, cookie)
				}

				w.WriteHeader(http.StatusOK)
			}))
			defer server.Close()

			tt.config.URL = server.URL
			client := NewClient(tt.config)

			resp, err := client.MakeActualRequest()
			if err != nil {
				t.Fatalf("MakeActualRequest failed: %v", err)
			}
			defer resp.Body.Close()

			if resp.StatusCode != http.StatusOK {
				t.Errorf("Expected status 200, got %d", resp.StatusCode)
			}
		})
	}
}

func TestMakeRequestErrors(t *testing.T) {
	tests := []struct {
		name   string
		config *Config
	}{
		{
			name: "invalid URL for preflight",
			config: &Config{
				URL:  "://invalid-url",
				Host: "https://example.com",
			},
		},
		{
			name: "invalid URL for actual request",
			config: &Config{
				URL:  "://invalid-url",
				Host: "https://example.com",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := NewClient(tt.config)

			_, err := client.MakePreflightRequest()
			if err == nil {
				t.Error("Expected error for invalid URL in preflight, got nil")
			}

			_, err = client.MakeActualRequest()
			if err == nil {
				t.Error("Expected error for invalid URL in actual request, got nil")
			}
		})
	}
}

func TestJoinHeaders(t *testing.T) {
	tests := []struct {
		name     string
		headers  []string
		expected string
	}{
		{
			name:     "single header",
			headers:  []string{"Authorization"},
			expected: "Authorization",
		},
		{
			name:     "multiple headers",
			headers:  []string{"Authorization", "Cookie", "Content-Type"},
			expected: "Authorization, Cookie, Content-Type",
		},
		{
			name:     "empty slice",
			headers:  []string{},
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := joinHeaders(tt.headers)
			if result != tt.expected {
				t.Errorf("Expected %s, got %s", tt.expected, result)
			}
		})
	}
}
