package cors

import "testing"

func TestSeverityConstants(t *testing.T) {
	tests := []struct {
		name     string
		severity Severity
		expected string
	}{
		{
			name:     "critical severity",
			severity: SeverityCritical,
			expected: "critical",
		},
		{
			name:     "warning severity",
			severity: SeverityWarning,
			expected: "warning",
		},
		{
			name:     "info severity",
			severity: SeverityInfo,
			expected: "info",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if string(tt.severity) != tt.expected {
				t.Errorf("Expected %s, got %s", tt.expected, string(tt.severity))
			}
		})
	}
}

func TestCategoryConstants(t *testing.T) {
	tests := []struct {
		name     string
		category Category
		expected string
	}{
		{
			name:     "security category",
			category: CategorySecurity,
			expected: "security",
		},
		{
			name:     "configuration category",
			category: CategoryConfiguration,
			expected: "configuration",
		},
		{
			name:     "compatibility category",
			category: CategoryCompatibility,
			expected: "compatibility",
		},
		{
			name:     "informational category",
			category: CategoryInformational,
			expected: "informational",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if string(tt.category) != tt.expected {
				t.Errorf("Expected %s, got %s", tt.expected, string(tt.category))
			}
		})
	}
}

func TestConfigStructure(t *testing.T) {
	config := &Config{
		URL:       "https://api.example.com/test",
		Host:      "https://example.com",
		BasicAuth: "user:pass",
		Bearer:    "token123",
		Cookies:   "session=abc",
	}

	if config.URL != "https://api.example.com/test" {
		t.Error("Config URL not set correctly")
	}

	if config.Host != "https://example.com" {
		t.Error("Config Host not set correctly")
	}

	if config.BasicAuth != "user:pass" {
		t.Error("Config BasicAuth not set correctly")
	}

	if config.Bearer != "token123" {
		t.Error("Config Bearer not set correctly")
	}

	if config.Cookies != "session=abc" {
		t.Error("Config Cookies not set correctly")
	}
}

func TestTestResultStructure(t *testing.T) {
	result := &TestResult{
		PreflightResponse: &CORSResponse{
			StatusCode: 200,
		},
		ActualResponse: &CORSResponse{
			StatusCode: 200,
		},
		Issues: []Issue{
			{
				Severity: SeverityInfo,
				Category: CategoryInformational,
				Title:    "Test Issue",
			},
		},
		Passed: true,
	}

	if result.PreflightResponse == nil {
		t.Error("PreflightResponse should not be nil")
	}

	if result.ActualResponse == nil {
		t.Error("ActualResponse should not be nil")
	}

	if len(result.Issues) != 1 {
		t.Error("Expected 1 issue")
	}

	if !result.Passed {
		t.Error("Expected Passed to be true")
	}
}

func TestCORSResponseStructure(t *testing.T) {
	resp := &CORSResponse{
		StatusCode:       200,
		AllowOrigin:      "https://example.com",
		AllowMethods:     []string{"GET", "POST"},
		AllowHeaders:     []string{"Authorization"},
		AllowCredentials: true,
		MaxAge:           3600,
		ExposeHeaders:    []string{"X-Custom"},
		Vary:             "Origin",
	}

	if resp.StatusCode != 200 {
		t.Error("StatusCode not set correctly")
	}

	if resp.AllowOrigin != "https://example.com" {
		t.Error("AllowOrigin not set correctly")
	}

	if len(resp.AllowMethods) != 2 {
		t.Error("Expected 2 AllowMethods")
	}

	if len(resp.AllowHeaders) != 1 {
		t.Error("Expected 1 AllowHeader")
	}

	if !resp.AllowCredentials {
		t.Error("AllowCredentials should be true")
	}

	if resp.MaxAge != 3600 {
		t.Error("MaxAge not set correctly")
	}

	if len(resp.ExposeHeaders) != 1 {
		t.Error("Expected 1 ExposeHeader")
	}

	if resp.Vary != "Origin" {
		t.Error("Vary not set correctly")
	}
}

func TestIssueStructure(t *testing.T) {
	issue := Issue{
		Severity:    SeverityCritical,
		Category:    CategorySecurity,
		Title:       "Test Issue",
		Description: "This is a test issue",
		Suggestion:  "Fix the issue",
	}

	if issue.Severity != SeverityCritical {
		t.Error("Severity not set correctly")
	}

	if issue.Category != CategorySecurity {
		t.Error("Category not set correctly")
	}

	if issue.Title != "Test Issue" {
		t.Error("Title not set correctly")
	}

	if issue.Description != "This is a test issue" {
		t.Error("Description not set correctly")
	}

	if issue.Suggestion != "Fix the issue" {
		t.Error("Suggestion not set correctly")
	}
}
