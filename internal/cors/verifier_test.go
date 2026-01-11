package cors

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNewVerifier(t *testing.T) {
	config := &Config{
		URL:       "https://api.example.com/test",
		Host:      "https://example.com",
		BasicAuth: "user:pass",
	}

	verifier := NewVerifier(config)

	if verifier == nil {
		t.Fatal("NewVerifier returned nil")
	}

	if verifier.config != config {
		t.Error("Verifier config not set correctly")
	}

	if verifier.client == nil {
		t.Error("HTTP client not initialized")
	}
}

func TestVerify_Success(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Set CORS headers
		w.Header().Set("Access-Control-Allow-Origin", "https://example.com")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT")
		w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
		w.Header().Set("Access-Control-Allow-Credentials", "true")
		w.Header().Set("Access-Control-Max-Age", "3600")
		w.Header().Set("Vary", "Origin")

		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	config := &Config{
		URL:    server.URL,
		Host:   "https://example.com",
		Bearer: "token123",
	}

	verifier := NewVerifier(config)
	result, err := verifier.Verify()

	if err != nil {
		t.Fatalf("Verify failed: %v", err)
	}

	if result == nil {
		t.Fatal("Result is nil")
	}

	if result.PreflightResponse == nil {
		t.Error("Preflight response is nil")
	}

	if result.ActualResponse == nil {
		t.Error("Actual response is nil")
	}

	if len(result.Issues) == 0 {
		t.Error("Expected at least one issue (informational)")
	}
}

func TestVerify_WithErrors(t *testing.T) {
	config := &Config{
		URL:  "http://invalid-url-that-does-not-exist-12345.com",
		Host: "https://example.com",
	}

	verifier := NewVerifier(config)
	result, err := verifier.Verify()

	if err != nil {
		t.Fatalf("Verify should not return error: %v", err)
	}

	if result == nil {
		t.Fatal("Result should not be nil even on network errors")
	}

	if result.PreflightResponse == nil {
		t.Error("Preflight response should not be nil")
	}

	if result.PreflightResponse.Error == nil {
		t.Error("Expected error in preflight response")
	}

	if result.ActualResponse == nil {
		t.Error("Actual response should not be nil")
	}

	if result.ActualResponse.Error == nil {
		t.Error("Expected error in actual response")
	}
}

func TestParseCORSResponse(t *testing.T) {
	tests := []struct {
		name             string
		headers          http.Header
		expectedOrigin   string
		expectedMethods  []string
		expectedHeaders  []string
		expectedCreds    bool
		expectedMaxAge   int
		expectedExpose   []string
		expectedVary     string
	}{
		{
			name: "full CORS headers",
			headers: http.Header{
				"Access-Control-Allow-Origin":      []string{"https://example.com"},
				"Access-Control-Allow-Methods":     []string{"GET, POST, PUT"},
				"Access-Control-Allow-Headers":     []string{"Authorization, Content-Type"},
				"Access-Control-Allow-Credentials": []string{"true"},
				"Access-Control-Max-Age":           []string{"3600"},
				"Access-Control-Expose-Headers":    []string{"X-Custom, X-Another"},
				"Vary":                             []string{"Origin"},
			},
			expectedOrigin:  "https://example.com",
			expectedMethods: []string{"GET", "POST", "PUT"},
			expectedHeaders: []string{"Authorization", "Content-Type"},
			expectedCreds:   true,
			expectedMaxAge:  3600,
			expectedExpose:  []string{"X-Custom", "X-Another"},
			expectedVary:    "Origin",
		},
		{
			name: "wildcard origin",
			headers: http.Header{
				"Access-Control-Allow-Origin": []string{"*"},
			},
			expectedOrigin:  "*",
			expectedMethods: []string{},
			expectedHeaders: []string{},
			expectedCreds:   false,
			expectedMaxAge:  0,
			expectedExpose:  []string{},
			expectedVary:    "",
		},
		{
			name:            "no CORS headers",
			headers:         http.Header{},
			expectedOrigin:  "",
			expectedMethods: []string{},
			expectedHeaders: []string{},
			expectedCreds:   false,
			expectedMaxAge:  0,
			expectedExpose:  []string{},
			expectedVary:    "",
		},
		{
			name: "credentials false",
			headers: http.Header{
				"Access-Control-Allow-Origin":      []string{"https://example.com"},
				"Access-Control-Allow-Credentials": []string{"false"},
			},
			expectedOrigin:  "https://example.com",
			expectedMethods: []string{},
			expectedHeaders: []string{},
			expectedCreds:   false,
			expectedMaxAge:  0,
			expectedExpose:  []string{},
			expectedVary:    "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp := &http.Response{
				StatusCode: 200,
				Header:     tt.headers,
			}

			config := &Config{}
			verifier := NewVerifier(config)
			corsResp := verifier.parseCORSResponse(resp)

			if corsResp.AllowOrigin != tt.expectedOrigin {
				t.Errorf("Expected origin %s, got %s", tt.expectedOrigin, corsResp.AllowOrigin)
			}

			if len(corsResp.AllowMethods) != len(tt.expectedMethods) {
				t.Errorf("Expected %d methods, got %d", len(tt.expectedMethods), len(corsResp.AllowMethods))
			}

			if len(corsResp.AllowHeaders) != len(tt.expectedHeaders) {
				t.Errorf("Expected %d headers, got %d", len(tt.expectedHeaders), len(corsResp.AllowHeaders))
			}

			if corsResp.AllowCredentials != tt.expectedCreds {
				t.Errorf("Expected credentials %v, got %v", tt.expectedCreds, corsResp.AllowCredentials)
			}

			if corsResp.MaxAge != tt.expectedMaxAge {
				t.Errorf("Expected MaxAge %d, got %d", tt.expectedMaxAge, corsResp.MaxAge)
			}

			if len(corsResp.ExposeHeaders) != len(tt.expectedExpose) {
				t.Errorf("Expected %d expose headers, got %d", len(tt.expectedExpose), len(corsResp.ExposeHeaders))
			}

			if corsResp.Vary != tt.expectedVary {
				t.Errorf("Expected Vary %s, got %s", tt.expectedVary, corsResp.Vary)
			}
		})
	}
}

func TestParseCommaSeparated(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected []string
	}{
		{
			name:     "single value",
			input:    "GET",
			expected: []string{"GET"},
		},
		{
			name:     "multiple values",
			input:    "GET, POST, PUT",
			expected: []string{"GET", "POST", "PUT"},
		},
		{
			name:     "values without spaces",
			input:    "GET,POST,PUT",
			expected: []string{"GET", "POST", "PUT"},
		},
		{
			name:     "empty string",
			input:    "",
			expected: []string{},
		},
		{
			name:     "extra spaces",
			input:    " GET , POST , PUT ",
			expected: []string{"GET", "POST", "PUT"},
		},
		{
			name:     "trailing comma",
			input:    "GET, POST,",
			expected: []string{"GET", "POST"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := parseCommaSeparated(tt.input)

			if len(result) != len(tt.expected) {
				t.Errorf("Expected %d items, got %d", len(tt.expected), len(result))
				return
			}

			for i, v := range result {
				if v != tt.expected[i] {
					t.Errorf("Expected %s at index %d, got %s", tt.expected[i], i, v)
				}
			}
		})
	}
}

func TestCountCriticalIssues(t *testing.T) {
	issues := []Issue{
		{Severity: SeverityCritical, Title: "Critical 1"},
		{Severity: SeverityWarning, Title: "Warning 1"},
		{Severity: SeverityCritical, Title: "Critical 2"},
		{Severity: SeverityInfo, Title: "Info 1"},
		{Severity: SeverityCritical, Title: "Critical 3"},
	}

	count := countCriticalIssues(issues)

	if count != 3 {
		t.Errorf("Expected 3 critical issues, got %d", count)
	}
}

func TestConfigHasCredentials(t *testing.T) {
	tests := []struct {
		name     string
		config   *Config
		expected bool
	}{
		{
			name: "basic auth",
			config: &Config{
				BasicAuth: "user:pass",
			},
			expected: true,
		},
		{
			name: "bearer token",
			config: &Config{
				Bearer: "token123",
			},
			expected: true,
		},
		{
			name: "cookies",
			config: &Config{
				Cookies: "session=abc",
			},
			expected: true,
		},
		{
			name: "all credentials",
			config: &Config{
				BasicAuth: "user:pass",
				Bearer:    "token123",
				Cookies:   "session=abc",
			},
			expected: true,
		},
		{
			name:     "no credentials",
			config:   &Config{},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.config.HasCredentials()
			if result != tt.expected {
				t.Errorf("Expected %v, got %v", tt.expected, result)
			}
		})
	}
}

func TestConfigGetRequestHeaders(t *testing.T) {
	tests := []struct {
		name     string
		config   *Config
		expected []string
	}{
		{
			name: "basic auth",
			config: &Config{
				BasicAuth: "user:pass",
			},
			expected: []string{"Authorization"},
		},
		{
			name: "bearer token",
			config: &Config{
				Bearer: "token123",
			},
			expected: []string{"Authorization"},
		},
		{
			name: "cookies",
			config: &Config{
				Cookies: "session=abc",
			},
			expected: []string{"Cookie"},
		},
		{
			name: "auth and cookies",
			config: &Config{
				Bearer:  "token123",
				Cookies: "session=abc",
			},
			expected: []string{"Authorization", "Cookie"},
		},
		{
			name:     "no credentials",
			config:   &Config{},
			expected: []string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.config.GetRequestHeaders()
			if len(result) != len(tt.expected) {
				t.Errorf("Expected %d headers, got %d", len(tt.expected), len(result))
				return
			}

			for i, v := range result {
				if v != tt.expected[i] {
					t.Errorf("Expected %s at index %d, got %s", tt.expected[i], i, v)
				}
			}
		})
	}
}

func TestCORSResponseStatusDescription(t *testing.T) {
	tests := []struct {
		name     string
		resp     *CORSResponse
		expected string
	}{
		{
			name: "success 200",
			resp: &CORSResponse{
				StatusCode: 200,
			},
			expected: "200 OK",
		},
		{
			name: "success 204",
			resp: &CORSResponse{
				StatusCode: 204,
			},
			expected: "204 OK",
		},
		{
			name: "error 404",
			resp: &CORSResponse{
				StatusCode: 404,
			},
			expected: "404",
		},
		{
			name: "error 500",
			resp: &CORSResponse{
				StatusCode: 500,
			},
			expected: "500",
		},
		{
			name: "with error",
			resp: &CORSResponse{
				StatusCode: 0,
				Error:      http.ErrHandlerTimeout,
			},
			expected: "Error: http: Handler timeout",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.resp.StatusDescription()
			if result != tt.expected {
				t.Errorf("Expected %s, got %s", tt.expected, result)
			}
		})
	}
}
