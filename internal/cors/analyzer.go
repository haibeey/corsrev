package cors

import (
	"strings"
)

// AnalyzeResults analyzes CORS test results and detects issues
func AnalyzeResults(config *Config, result *TestResult) []Issue {
	issues := []Issue{}

	preflight := result.PreflightResponse
	actual := result.ActualResponse

	// Check if preflight request failed
	if preflight != nil && preflight.Error != nil {
		issues = append(issues, Issue{
			Severity:    SeverityWarning,
			Category:    CategoryConfiguration,
			Title:       "Preflight Request Failed",
			Description: "The OPTIONS preflight request failed. This will prevent CORS requests from succeeding.",
			Suggestion:  "Ensure the server accepts OPTIONS requests and responds with appropriate CORS headers.",
		})
	}

	// Check if actual request failed
	if actual != nil && actual.Error != nil {
		issues = append(issues, Issue{
			Severity:    SeverityWarning,
			Category:    CategoryConfiguration,
			Title:       "Actual Request Failed",
			Description: "The GET request failed. This indicates a problem with the API endpoint.",
			Suggestion:  "Check the API URL and ensure the endpoint is accessible.",
		})
	}

	// Only analyze CORS headers if we got responses
	if preflight != nil && preflight.Error == nil {
		issues = append(issues, analyzePreflightResponse(config, preflight)...)
	}

	if actual != nil && actual.Error == nil {
		issues = append(issues, analyzeActualResponse(config, actual)...)
	}

	// Compare preflight and actual responses
	if preflight != nil && actual != nil && preflight.Error == nil && actual.Error == nil {
		issues = append(issues, compareResponses(config, preflight, actual)...)
	}

	// If no issues found, add success message
	if len(issues) == 0 {
		issues = append(issues, Issue{
			Severity:    SeverityInfo,
			Category:    CategoryInformational,
			Title:       "CORS Properly Configured",
			Description: "No CORS issues detected. The API correctly handles cross-origin requests.",
			Suggestion:  "No action needed.",
		})
	}

	return issues
}

// analyzePreflightResponse analyzes the OPTIONS preflight response
func analyzePreflightResponse(config *Config, resp *CORSResponse) []Issue {
	issues := []Issue{}

	// Check if CORS headers are present
	if resp.AllowOrigin == "" {
		issues = append(issues, Issue{
			Severity:    SeverityWarning,
			Category:    CategoryConfiguration,
			Title:       "No CORS Headers in Preflight",
			Description: "The OPTIONS preflight response does not include Access-Control-Allow-Origin header.",
			Suggestion:  "Add CORS middleware to your server to include proper CORS headers in OPTIONS responses.",
		})
		return issues // No point checking other headers if origin is missing
	}

	// Check for wildcard with credentials (invalid combination)
	if resp.AllowOrigin == "*" && resp.AllowCredentials {
		issues = append(issues, Issue{
			Severity:    SeverityCritical,
			Category:    CategorySecurity,
			Title:       "Wildcard Origin with Credentials",
			Description: "Access-Control-Allow-Origin is '*' but Allow-Credentials is 'true'. Browsers reject this combination.",
			Suggestion:  "Either set a specific origin or set Allow-Credentials to false.",
		})
	}

	// Check for null origin
	if resp.AllowOrigin == "null" {
		issues = append(issues, Issue{
			Severity:    SeverityCritical,
			Category:    CategorySecurity,
			Title:       "Null Origin Accepted",
			Description: "The server accepts 'null' as an origin, which is a security risk.",
			Suggestion:  "Configure your CORS policy to reject null origins.",
		})
	}

	// Check if origin matches
	if resp.AllowOrigin != "*" && resp.AllowOrigin != config.Host {
		issues = append(issues, Issue{
			Severity:    SeverityWarning,
			Category:    CategoryConfiguration,
			Title:       "Origin Mismatch",
			Description: "The allowed origin does not match the requesting origin.",
			Suggestion:  "Update your CORS configuration to allow requests from " + config.Host,
		})
	}

	// Check if GET method is allowed
	if len(resp.AllowMethods) > 0 && !containsIgnoreCase(resp.AllowMethods, "GET") {
		issues = append(issues, Issue{
			Severity:    SeverityWarning,
			Category:    CategoryConfiguration,
			Title:       "GET Method Not Allowed",
			Description: "GET is not listed in Access-Control-Allow-Methods.",
			Suggestion:  "Add GET to the allowed methods in your CORS configuration.",
		})
	}

	// Check if required headers are allowed (when credentials are used)
	if config.HasCredentials() {
		requiredHeaders := config.GetRequestHeaders()
		for _, header := range requiredHeaders {
			if !containsIgnoreCase(resp.AllowHeaders, header) {
				issues = append(issues, Issue{
					Severity:    SeverityWarning,
					Category:    CategoryConfiguration,
					Title:       "Required Header Not Allowed",
					Description: "The '" + header + "' header is used but not listed in Access-Control-Allow-Headers.",
					Suggestion:  "Add '" + header + "' to the allowed headers in your CORS configuration.",
				})
			}
		}
	}

	// Check credentials configuration
	if config.HasCredentials() && !resp.AllowCredentials {
		issues = append(issues, Issue{
			Severity:    SeverityWarning,
			Category:    CategoryConfiguration,
			Title:       "Credentials Not Allowed",
			Description: "Request includes credentials but Access-Control-Allow-Credentials is not 'true'.",
			Suggestion:  "Set Access-Control-Allow-Credentials to 'true' in your CORS configuration.",
		})
	}

	// Check Max-Age
	if resp.MaxAge == 0 {
		issues = append(issues, Issue{
			Severity:    SeverityInfo,
			Category:    CategoryConfiguration,
			Title:       "Max-Age Not Set",
			Description: "Access-Control-Max-Age is not set, which may lead to excessive preflight requests.",
			Suggestion:  "Set Access-Control-Max-Age to cache preflight responses (e.g., 3600 seconds).",
		})
	} else if resp.MaxAge < 600 {
		issues = append(issues, Issue{
			Severity:    SeverityInfo,
			Category:    CategoryConfiguration,
			Title:       "Low Max-Age Value",
			Description: "Access-Control-Max-Age is set to a low value, which may cause frequent preflight requests.",
			Suggestion:  "Consider increasing Max-Age to at least 600 seconds for better performance.",
		})
	}

	// Check Vary header
	if !strings.Contains(strings.ToLower(resp.Vary), "origin") {
		issues = append(issues, Issue{
			Severity:    SeverityWarning,
			Category:    CategoryCompatibility,
			Title:       "Missing Vary Header",
			Description: "The response does not include 'Vary: Origin' header, which may cause caching issues.",
			Suggestion:  "Add 'Vary: Origin' to your response headers to prevent caching problems with CDNs and proxies.",
		})
	}

	return issues
}

// analyzeActualResponse analyzes the actual GET response
func analyzeActualResponse(config *Config, resp *CORSResponse) []Issue {
	issues := []Issue{}

	// Check if CORS headers are present
	if resp.AllowOrigin == "" {
		issues = append(issues, Issue{
			Severity:    SeverityWarning,
			Category:    CategoryConfiguration,
			Title:       "No CORS Headers in Response",
			Description: "The actual response does not include Access-Control-Allow-Origin header.",
			Suggestion:  "Add CORS middleware to include proper CORS headers in all responses.",
		})
		return issues
	}

	// Check for wildcard with credentials
	if resp.AllowOrigin == "*" && resp.AllowCredentials {
		issues = append(issues, Issue{
			Severity:    SeverityCritical,
			Category:    CategorySecurity,
			Title:       "Wildcard Origin with Credentials in Actual Response",
			Description: "Access-Control-Allow-Origin is '*' but Allow-Credentials is 'true' in the actual response.",
			Suggestion:  "Set a specific origin instead of wildcard when using credentials.",
		})
	}

	// Check if origin matches
	if resp.AllowOrigin != "*" && resp.AllowOrigin != config.Host {
		issues = append(issues, Issue{
			Severity:    SeverityWarning,
			Category:    CategoryConfiguration,
			Title:       "Origin Mismatch in Actual Response",
			Description: "The allowed origin in the actual response does not match the requesting origin.",
			Suggestion:  "Ensure CORS configuration is consistent across all endpoints.",
		})
	}

	// Check credentials configuration
	if config.HasCredentials() && !resp.AllowCredentials {
		issues = append(issues, Issue{
			Severity:    SeverityWarning,
			Category:    CategoryConfiguration,
			Title:       "Credentials Not Allowed in Actual Response",
			Description: "Credentials were sent but Access-Control-Allow-Credentials is not 'true'.",
			Suggestion:  "Enable credentials in your CORS configuration if authentication is required.",
		})
	}

	// Informational: Expose-Headers present
	if len(resp.ExposeHeaders) > 0 {
		issues = append(issues, Issue{
			Severity:    SeverityInfo,
			Category:    CategoryInformational,
			Title:       "Custom Headers Exposed",
			Description: "The server exposes custom headers via Access-Control-Expose-Headers.",
			Suggestion:  "This is informational - custom headers are available to the client.",
		})
	}

	// Check Vary header
	if !strings.Contains(strings.ToLower(resp.Vary), "origin") {
		issues = append(issues, Issue{
			Severity:    SeverityWarning,
			Category:    CategoryCompatibility,
			Title:       "Missing Vary Header in Actual Response",
			Description: "The response does not include 'Vary: Origin' header.",
			Suggestion:  "Add 'Vary: Origin' to prevent caching issues.",
		})
	}

	return issues
}

// compareResponses compares preflight and actual responses
func compareResponses(config *Config, preflight, actual *CORSResponse) []Issue {
	issues := []Issue{}

	// Check if preflight succeeded but actual response has different origin
	if preflight.StatusCode >= 200 && preflight.StatusCode < 300 &&
		actual.StatusCode >= 200 && actual.StatusCode < 300 {

		if preflight.AllowOrigin != actual.AllowOrigin {
			issues = append(issues, Issue{
				Severity:    SeverityWarning,
				Category:    CategoryConfiguration,
				Title:       "Inconsistent Origin Headers",
				Description: "Preflight and actual responses have different Access-Control-Allow-Origin values.",
				Suggestion:  "Ensure consistent CORS configuration across OPTIONS and GET endpoints.",
			})
		}

		// Check credentials consistency
		if preflight.AllowCredentials != actual.AllowCredentials {
			issues = append(issues, Issue{
				Severity:    SeverityWarning,
				Category:    CategoryConfiguration,
				Title:       "Inconsistent Credentials Headers",
				Description: "Preflight and actual responses have different Allow-Credentials values.",
				Suggestion:  "Ensure consistent credentials handling in your CORS middleware.",
			})
		}
	}

	// Check if preflight failed but actual succeeded
	if preflight.StatusCode >= 400 && actual.StatusCode >= 200 && actual.StatusCode < 300 {
		issues = append(issues, Issue{
			Severity:    SeverityWarning,
			Category:    CategoryConfiguration,
			Title:       "Preflight Fails But Actual Succeeds",
			Description: "OPTIONS request failed but GET succeeded. Browsers will block the actual request.",
			Suggestion:  "Fix your server to properly handle OPTIONS preflight requests.",
		})
	}

	// Informational: Strict origin policy
	if preflight.AllowOrigin == config.Host && actual.AllowOrigin == config.Host {
		issues = append(issues, Issue{
			Severity:    SeverityInfo,
			Category:    CategoryInformational,
			Title:       "Strict Origin Policy",
			Description: "The server uses a strict origin policy, matching exactly the requesting origin.",
			Suggestion:  "This is a good security practice.",
		})
	}

	return issues
}

// containsIgnoreCase checks if a slice contains a string (case-insensitive)
func containsIgnoreCase(slice []string, item string) bool {
	itemLower := strings.ToLower(item)
	for _, s := range slice {
		if strings.ToLower(s) == itemLower {
			return true
		}
	}
	return false
}
