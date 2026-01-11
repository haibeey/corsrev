package cors

import (
	"net/http"
	"testing"
)

func TestAnalyzeResults_NoIssues(t *testing.T) {
	config := &Config{
		URL:    "https://api.example.com/test",
		Host:   "https://example.com",
		Bearer: "token123",
	}

	result := &TestResult{
		PreflightResponse: &CORSResponse{
			StatusCode:       200,
			AllowOrigin:      "https://example.com",
			AllowMethods:     []string{"GET", "POST"},
			AllowHeaders:     []string{"Authorization", "Content-Type"},
			AllowCredentials: true,
			MaxAge:           3600,
			Vary:             "Origin",
			RawHeaders:       http.Header{},
		},
		ActualResponse: &CORSResponse{
			StatusCode:       200,
			AllowOrigin:      "https://example.com",
			AllowCredentials: true,
			Vary:             "Origin",
			RawHeaders:       http.Header{},
		},
	}

	issues := AnalyzeResults(config, result)

	// Should have only informational issues (no critical/warnings)
	hasErrors := false
	for _, issue := range issues {
		if issue.Severity == SeverityCritical || issue.Severity == SeverityWarning {
			hasErrors = true
			t.Errorf("Expected no errors, got: %s - %s", issue.Severity, issue.Title)
		}
	}

	if !hasErrors && len(issues) == 0 {
		t.Error("Expected at least one informational issue (CORS properly configured)")
	}
}

func TestAnalyzeResults_WildcardWithCredentials(t *testing.T) {
	config := &Config{
		URL:    "https://api.example.com/test",
		Host:   "https://example.com",
		Bearer: "token123",
	}

	result := &TestResult{
		PreflightResponse: &CORSResponse{
			StatusCode:       200,
			AllowOrigin:      "*",
			AllowCredentials: true,
			RawHeaders:       http.Header{},
		},
		ActualResponse: &CORSResponse{
			StatusCode:  200,
			AllowOrigin: "*",
			RawHeaders:  http.Header{},
		},
	}

	issues := AnalyzeResults(config, result)

	found := false
	for _, issue := range issues {
		if issue.Severity == SeverityCritical && issue.Title == "Wildcard Origin with Credentials" {
			found = true
			break
		}
	}

	if !found {
		t.Error("Expected to find 'Wildcard Origin with Credentials' critical issue")
	}
}

func TestAnalyzeResults_NullOrigin(t *testing.T) {
	config := &Config{
		URL:  "https://api.example.com/test",
		Host: "https://example.com",
	}

	result := &TestResult{
		PreflightResponse: &CORSResponse{
			StatusCode:  200,
			AllowOrigin: "null",
			RawHeaders:  http.Header{},
		},
		ActualResponse: &CORSResponse{
			StatusCode:  200,
			AllowOrigin: "null",
			RawHeaders:  http.Header{},
		},
	}

	issues := AnalyzeResults(config, result)

	found := false
	for _, issue := range issues {
		if issue.Severity == SeverityCritical && issue.Title == "Null Origin Accepted" {
			found = true
			break
		}
	}

	if !found {
		t.Error("Expected to find 'Null Origin Accepted' critical issue")
	}
}

func TestAnalyzeResults_NoCORSHeaders(t *testing.T) {
	config := &Config{
		URL:  "https://api.example.com/test",
		Host: "https://example.com",
	}

	result := &TestResult{
		PreflightResponse: &CORSResponse{
			StatusCode:  200,
			AllowOrigin: "",
			RawHeaders:  http.Header{},
		},
		ActualResponse: &CORSResponse{
			StatusCode:  200,
			AllowOrigin: "",
			RawHeaders:  http.Header{},
		},
	}

	issues := AnalyzeResults(config, result)

	foundPreflight := false
	foundActual := false
	for _, issue := range issues {
		if issue.Severity == SeverityWarning && issue.Title == "No CORS Headers in Preflight" {
			foundPreflight = true
		}
		if issue.Severity == SeverityWarning && issue.Title == "No CORS Headers in Response" {
			foundActual = true
		}
	}

	if !foundPreflight {
		t.Error("Expected to find 'No CORS Headers in Preflight' warning")
	}
	if !foundActual {
		t.Error("Expected to find 'No CORS Headers in Response' warning")
	}
}

func TestAnalyzeResults_OriginMismatch(t *testing.T) {
	config := &Config{
		URL:  "https://api.example.com/test",
		Host: "https://example.com",
	}

	result := &TestResult{
		PreflightResponse: &CORSResponse{
			StatusCode:  200,
			AllowOrigin: "https://different.com",
			RawHeaders:  http.Header{},
		},
		ActualResponse: &CORSResponse{
			StatusCode:  200,
			AllowOrigin: "https://different.com",
			RawHeaders:  http.Header{},
		},
	}

	issues := AnalyzeResults(config, result)

	found := false
	for _, issue := range issues {
		if issue.Severity == SeverityWarning && issue.Title == "Origin Mismatch" {
			found = true
			break
		}
	}

	if !found {
		t.Error("Expected to find 'Origin Mismatch' warning")
	}
}

func TestAnalyzeResults_MethodNotAllowed(t *testing.T) {
	config := &Config{
		URL:  "https://api.example.com/test",
		Host: "https://example.com",
	}

	result := &TestResult{
		PreflightResponse: &CORSResponse{
			StatusCode:   200,
			AllowOrigin:  "https://example.com",
			AllowMethods: []string{"POST", "PUT"},
			RawHeaders:   http.Header{},
		},
		ActualResponse: &CORSResponse{
			StatusCode:  200,
			AllowOrigin: "https://example.com",
			RawHeaders:  http.Header{},
		},
	}

	issues := AnalyzeResults(config, result)

	found := false
	for _, issue := range issues {
		if issue.Severity == SeverityWarning && issue.Title == "GET Method Not Allowed" {
			found = true
			break
		}
	}

	if !found {
		t.Error("Expected to find 'GET Method Not Allowed' warning")
	}
}

func TestAnalyzeResults_MissingRequiredHeaders(t *testing.T) {
	config := &Config{
		URL:    "https://api.example.com/test",
		Host:   "https://example.com",
		Bearer: "token123",
	}

	result := &TestResult{
		PreflightResponse: &CORSResponse{
			StatusCode:   200,
			AllowOrigin:  "https://example.com",
			AllowMethods: []string{"GET"},
			AllowHeaders: []string{"Content-Type"},
			RawHeaders:   http.Header{},
		},
		ActualResponse: &CORSResponse{
			StatusCode:  200,
			AllowOrigin: "https://example.com",
			RawHeaders:  http.Header{},
		},
	}

	issues := AnalyzeResults(config, result)

	found := false
	for _, issue := range issues {
		if issue.Severity == SeverityWarning && issue.Title == "Required Header Not Allowed" {
			found = true
			break
		}
	}

	if !found {
		t.Error("Expected to find 'Required Header Not Allowed' warning for Authorization header")
	}
}

func TestAnalyzeResults_CredentialsNotAllowed(t *testing.T) {
	config := &Config{
		URL:     "https://api.example.com/test",
		Host:    "https://example.com",
		Cookies: "session=abc",
	}

	result := &TestResult{
		PreflightResponse: &CORSResponse{
			StatusCode:       200,
			AllowOrigin:      "https://example.com",
			AllowCredentials: false,
			RawHeaders:       http.Header{},
		},
		ActualResponse: &CORSResponse{
			StatusCode:       200,
			AllowOrigin:      "https://example.com",
			AllowCredentials: false,
			RawHeaders:       http.Header{},
		},
	}

	issues := AnalyzeResults(config, result)

	found := false
	for _, issue := range issues {
		if issue.Severity == SeverityWarning && issue.Title == "Credentials Not Allowed" {
			found = true
			break
		}
	}

	if !found {
		t.Error("Expected to find 'Credentials Not Allowed' warning")
	}
}

func TestAnalyzeResults_MaxAgeNotSet(t *testing.T) {
	config := &Config{
		URL:  "https://api.example.com/test",
		Host: "https://example.com",
	}

	result := &TestResult{
		PreflightResponse: &CORSResponse{
			StatusCode:  200,
			AllowOrigin: "https://example.com",
			MaxAge:      0,
			RawHeaders:  http.Header{},
		},
		ActualResponse: &CORSResponse{
			StatusCode:  200,
			AllowOrigin: "https://example.com",
			RawHeaders:  http.Header{},
		},
	}

	issues := AnalyzeResults(config, result)

	found := false
	for _, issue := range issues {
		if issue.Severity == SeverityInfo && issue.Title == "Max-Age Not Set" {
			found = true
			break
		}
	}

	if !found {
		t.Error("Expected to find 'Max-Age Not Set' info issue")
	}
}

func TestAnalyzeResults_LowMaxAge(t *testing.T) {
	config := &Config{
		URL:  "https://api.example.com/test",
		Host: "https://example.com",
	}

	result := &TestResult{
		PreflightResponse: &CORSResponse{
			StatusCode:  200,
			AllowOrigin: "https://example.com",
			MaxAge:      300,
			RawHeaders:  http.Header{},
		},
		ActualResponse: &CORSResponse{
			StatusCode:  200,
			AllowOrigin: "https://example.com",
			RawHeaders:  http.Header{},
		},
	}

	issues := AnalyzeResults(config, result)

	found := false
	for _, issue := range issues {
		if issue.Severity == SeverityInfo && issue.Title == "Low Max-Age Value" {
			found = true
			break
		}
	}

	if !found {
		t.Error("Expected to find 'Low Max-Age Value' info issue")
	}
}

func TestAnalyzeResults_MissingVaryHeader(t *testing.T) {
	config := &Config{
		URL:  "https://api.example.com/test",
		Host: "https://example.com",
	}

	result := &TestResult{
		PreflightResponse: &CORSResponse{
			StatusCode:  200,
			AllowOrigin: "https://example.com",
			Vary:        "",
			RawHeaders:  http.Header{},
		},
		ActualResponse: &CORSResponse{
			StatusCode:  200,
			AllowOrigin: "https://example.com",
			Vary:        "",
			RawHeaders:  http.Header{},
		},
	}

	issues := AnalyzeResults(config, result)

	foundCount := 0
	for _, issue := range issues {
		if issue.Severity == SeverityWarning && (issue.Title == "Missing Vary Header" || issue.Title == "Missing Vary Header in Actual Response") {
			foundCount++
		}
	}

	if foundCount < 2 {
		t.Errorf("Expected to find 2 'Missing Vary Header' warnings, found %d", foundCount)
	}
}

func TestAnalyzeResults_InconsistentHeaders(t *testing.T) {
	config := &Config{
		URL:  "https://api.example.com/test",
		Host: "https://example.com",
	}

	result := &TestResult{
		PreflightResponse: &CORSResponse{
			StatusCode:       200,
			AllowOrigin:      "https://example.com",
			AllowCredentials: true,
			RawHeaders:       http.Header{},
		},
		ActualResponse: &CORSResponse{
			StatusCode:       200,
			AllowOrigin:      "https://different.com",
			AllowCredentials: false,
			RawHeaders:       http.Header{},
		},
	}

	issues := AnalyzeResults(config, result)

	foundOrigin := false
	foundCredentials := false
	for _, issue := range issues {
		if issue.Title == "Inconsistent Origin Headers" {
			foundOrigin = true
		}
		if issue.Title == "Inconsistent Credentials Headers" {
			foundCredentials = true
		}
	}

	if !foundOrigin {
		t.Error("Expected to find 'Inconsistent Origin Headers' warning")
	}
	if !foundCredentials {
		t.Error("Expected to find 'Inconsistent Credentials Headers' warning")
	}
}

func TestAnalyzeResults_PreflightFailsActualSucceeds(t *testing.T) {
	config := &Config{
		URL:  "https://api.example.com/test",
		Host: "https://example.com",
	}

	result := &TestResult{
		PreflightResponse: &CORSResponse{
			StatusCode:  404,
			AllowOrigin: "",
			RawHeaders:  http.Header{},
		},
		ActualResponse: &CORSResponse{
			StatusCode:  200,
			AllowOrigin: "https://example.com",
			RawHeaders:  http.Header{},
		},
	}

	issues := AnalyzeResults(config, result)

	found := false
	for _, issue := range issues {
		if issue.Title == "Preflight Fails But Actual Succeeds" {
			found = true
			break
		}
	}

	if !found {
		t.Error("Expected to find 'Preflight Fails But Actual Succeeds' warning")
	}
}

func TestAnalyzeResults_StrictOriginPolicy(t *testing.T) {
	config := &Config{
		URL:  "https://api.example.com/test",
		Host: "https://example.com",
	}

	result := &TestResult{
		PreflightResponse: &CORSResponse{
			StatusCode:  200,
			AllowOrigin: "https://example.com",
			Vary:        "Origin",
			RawHeaders:  http.Header{},
		},
		ActualResponse: &CORSResponse{
			StatusCode:  200,
			AllowOrigin: "https://example.com",
			Vary:        "Origin",
			RawHeaders:  http.Header{},
		},
	}

	issues := AnalyzeResults(config, result)

	found := false
	for _, issue := range issues {
		if issue.Severity == SeverityInfo && issue.Title == "Strict Origin Policy" {
			found = true
			break
		}
	}

	if !found {
		t.Error("Expected to find 'Strict Origin Policy' info issue")
	}
}

func TestAnalyzeResults_ExposeHeaders(t *testing.T) {
	config := &Config{
		URL:  "https://api.example.com/test",
		Host: "https://example.com",
	}

	result := &TestResult{
		PreflightResponse: &CORSResponse{
			StatusCode:  200,
			AllowOrigin: "https://example.com",
			Vary:        "Origin",
			RawHeaders:  http.Header{},
		},
		ActualResponse: &CORSResponse{
			StatusCode:    200,
			AllowOrigin:   "https://example.com",
			ExposeHeaders: []string{"X-Custom-Header", "X-Another"},
			Vary:          "Origin",
			RawHeaders:    http.Header{},
		},
	}

	issues := AnalyzeResults(config, result)

	found := false
	for _, issue := range issues {
		if issue.Severity == SeverityInfo && issue.Title == "Custom Headers Exposed" {
			found = true
			break
		}
	}

	if !found {
		t.Error("Expected to find 'Custom Headers Exposed' info issue")
	}
}

func TestAnalyzeResults_RequestErrors(t *testing.T) {
	config := &Config{
		URL:  "https://api.example.com/test",
		Host: "https://example.com",
	}

	result := &TestResult{
		PreflightResponse: &CORSResponse{
			Error: http.ErrHandlerTimeout,
		},
		ActualResponse: &CORSResponse{
			Error: http.ErrHandlerTimeout,
		},
	}

	issues := AnalyzeResults(config, result)

	foundPreflight := false
	foundActual := false
	for _, issue := range issues {
		if issue.Title == "Preflight Request Failed" {
			foundPreflight = true
		}
		if issue.Title == "Actual Request Failed" {
			foundActual = true
		}
	}

	if !foundPreflight {
		t.Error("Expected to find 'Preflight Request Failed' warning")
	}
	if !foundActual {
		t.Error("Expected to find 'Actual Request Failed' warning")
	}
}

func TestContainsIgnoreCase(t *testing.T) {
	tests := []struct {
		name     string
		slice    []string
		item     string
		expected bool
	}{
		{
			name:     "exact match",
			slice:    []string{"Authorization", "Content-Type"},
			item:     "Authorization",
			expected: true,
		},
		{
			name:     "case insensitive match",
			slice:    []string{"Authorization", "Content-Type"},
			item:     "authorization",
			expected: true,
		},
		{
			name:     "no match",
			slice:    []string{"Authorization", "Content-Type"},
			item:     "Cookie",
			expected: false,
		},
		{
			name:     "empty slice",
			slice:    []string{},
			item:     "Authorization",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := containsIgnoreCase(tt.slice, tt.item)
			if result != tt.expected {
				t.Errorf("Expected %v, got %v", tt.expected, result)
			}
		})
	}
}
