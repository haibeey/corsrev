package http

import (
	"encoding/base64"
	"fmt"
	"net/http"
	"time"
)

// Config holds the HTTP client configuration
type Config struct {
	URL       string
	Host      string
	BasicAuth string
	Bearer    string
	Cookies   string
}

// Client handles HTTP requests for CORS verification
type Client struct {
	httpClient *http.Client
	config     *Config
}

// NewClient creates a new HTTP client
func NewClient(config *Config) *Client {
	return &Client{
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				return http.ErrUseLastResponse // Don't follow redirects
			},
		},
		config: config,
	}
}

// MakePreflightRequest creates and executes an OPTIONS preflight request
func (c *Client) MakePreflightRequest() (*http.Response, error) {
	req, err := http.NewRequest("OPTIONS", c.config.URL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create preflight request: %w", err)
	}

	// Set Origin header
	req.Header.Set("Origin", c.config.Host)

	// Set preflight-specific headers
	req.Header.Set("Access-Control-Request-Method", "GET")

	// If credentials are being used, indicate which headers will be sent
	requestHeaders := []string{}
	if c.config.BasicAuth != "" || c.config.Bearer != "" {
		requestHeaders = append(requestHeaders, "Authorization")
	}
	if c.config.Cookies != "" {
		requestHeaders = append(requestHeaders, "Cookie")
	}
	if len(requestHeaders) > 0 {
		req.Header.Set("Access-Control-Request-Headers", joinHeaders(requestHeaders))
	}

	return c.httpClient.Do(req)
}

// MakeActualRequest creates and executes the actual GET request
func (c *Client) MakeActualRequest() (*http.Response, error) {
	req, err := http.NewRequest("GET", c.config.URL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create actual request: %w", err)
	}

	// Set Origin header
	req.Header.Set("Origin", c.config.Host)

	// Add authentication headers
	if err := c.addAuthHeaders(req); err != nil {
		return nil, err
	}

	return c.httpClient.Do(req)
}

// addAuthHeaders adds authentication headers to the request
func (c *Client) addAuthHeaders(req *http.Request) error {
	// Add Basic Auth
	if c.config.BasicAuth != "" {
		encoded := base64.StdEncoding.EncodeToString([]byte(c.config.BasicAuth))
		req.Header.Set("Authorization", "Basic "+encoded)
	}

	// Add Bearer token (overrides Basic Auth if both provided)
	if c.config.Bearer != "" {
		req.Header.Set("Authorization", "Bearer "+c.config.Bearer)
	}

	// Add cookies
	if c.config.Cookies != "" {
		req.Header.Set("Cookie", c.config.Cookies)
	}

	return nil
}

// joinHeaders joins header names with commas
func joinHeaders(headers []string) string {
	result := ""
	for i, h := range headers {
		if i > 0 {
			result += ", "
		}
		result += h
	}
	return result
}
