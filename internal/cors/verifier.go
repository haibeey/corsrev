package cors

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	httpclient "github.com/haibeey/corsrev/internal/http"
)

// Verifier handles CORS verification
type Verifier struct {
	client *httpclient.Client
	config *Config
}

// NewVerifier creates a new CORS verifier
func NewVerifier(config *Config) *Verifier {
	// Convert cors.Config to http.Config
	httpConfig := &httpclient.Config{
		URL:       config.URL,
		Host:      config.Host,
		BasicAuth: config.BasicAuth,
		Bearer:    config.Bearer,
		Cookies:   config.Cookies,
	}

	return &Verifier{
		client: httpclient.NewClient(httpConfig),
		config: config,
	}
}

// Verify executes CORS verification tests
func (v *Verifier) Verify() (*TestResult, error) {
	result := &TestResult{}

	// Test 1: OPTIONS preflight request
	preflightResp, err := v.client.MakePreflightRequest()
	if err != nil {
		result.PreflightResponse = &CORSResponse{Error: err}
	} else {
		result.PreflightResponse = v.parseCORSResponse(preflightResp)
		preflightResp.Body.Close()
	}

	// Test 2: Actual GET request
	actualResp, err := v.client.MakeActualRequest()
	if err != nil {
		result.ActualResponse = &CORSResponse{Error: err}
	} else {
		result.ActualResponse = v.parseCORSResponse(actualResp)
		actualResp.Body.Close()
	}

	// Analyze results and detect issues
	result.Issues = AnalyzeResults(v.config, result)
	result.Passed = countCriticalIssues(result.Issues) == 0

	return result, nil
}

// parseCORSResponse extracts CORS headers from an HTTP response
func (v *Verifier) parseCORSResponse(resp *http.Response) *CORSResponse {
	headers := resp.Header

	corsResp := &CORSResponse{
		StatusCode:       resp.StatusCode,
		AllowOrigin:      headers.Get("Access-Control-Allow-Origin"),
		AllowMethods:     parseCommaSeparated(headers.Get("Access-Control-Allow-Methods")),
		AllowHeaders:     parseCommaSeparated(headers.Get("Access-Control-Allow-Headers")),
		AllowCredentials: strings.ToLower(headers.Get("Access-Control-Allow-Credentials")) == "true",
		ExposeHeaders:    parseCommaSeparated(headers.Get("Access-Control-Expose-Headers")),
		Vary:             headers.Get("Vary"),
		RawHeaders:       headers,
	}

	// Parse Max-Age
	if maxAge := headers.Get("Access-Control-Max-Age"); maxAge != "" {
		if age, err := strconv.Atoi(maxAge); err == nil {
			corsResp.MaxAge = age
		}
	}

	return corsResp
}

// parseCommaSeparated splits a comma-separated string into a slice
func parseCommaSeparated(value string) []string {
	if value == "" {
		return []string{}
	}

	parts := strings.Split(value, ",")
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}

// countCriticalIssues counts the number of critical issues
func countCriticalIssues(issues []Issue) int {
	count := 0
	for _, issue := range issues {
		if issue.Severity == SeverityCritical {
			count++
		}
	}
	return count
}

// HasCredentials checks if the config includes any credentials
func (c *Config) HasCredentials() bool {
	return c.BasicAuth != "" || c.Bearer != "" || c.Cookies != ""
}

// GetRequestHeaders returns the headers that will be sent with credentials
func (c *Config) GetRequestHeaders() []string {
	headers := []string{}
	if c.BasicAuth != "" || c.Bearer != "" {
		headers = append(headers, "Authorization")
	}
	if c.Cookies != "" {
		headers = append(headers, "Cookie")
	}
	return headers
}

// StatusDescription returns a human-readable status description
func (r *CORSResponse) StatusDescription() string {
	if r.Error != nil {
		return fmt.Sprintf("Error: %v", r.Error)
	}
	if r.StatusCode >= 200 && r.StatusCode < 300 {
		return fmt.Sprintf("%d OK", r.StatusCode)
	}
	return fmt.Sprintf("%d", r.StatusCode)
}
