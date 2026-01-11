package cors

import "net/http"

// Config holds the configuration for CORS verification
type Config struct {
	URL       string // Target API endpoint
	Host      string // Origin host (for Origin header)
	BasicAuth string // Basic authentication (username:password)
	Bearer    string // Bearer token
	Cookies   string // Cookie string
}

// TestResult contains the results of CORS verification
type TestResult struct {
	PreflightResponse *CORSResponse
	ActualResponse    *CORSResponse
	Issues            []Issue
	Passed            bool
}

// CORSResponse represents a response with parsed CORS headers
type CORSResponse struct {
	StatusCode       int
	AllowOrigin      string
	AllowMethods     []string
	AllowHeaders     []string
	AllowCredentials bool
	MaxAge           int
	ExposeHeaders    []string
	Vary             string
	RawHeaders       http.Header
	Error            error
}

// Issue represents a detected CORS issue
type Issue struct {
	Severity    Severity
	Category    Category
	Title       string
	Description string
	Suggestion  string
}

// Severity levels for issues
type Severity string

const (
	SeverityCritical Severity = "critical"
	SeverityWarning  Severity = "warning"
	SeverityInfo     Severity = "info"
)

// Category types for issues
type Category string

const (
	CategorySecurity       Category = "security"
	CategoryConfiguration  Category = "configuration"
	CategoryCompatibility  Category = "compatibility"
	CategoryInformational  Category = "informational"
)
