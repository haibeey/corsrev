package main

import (
	"flag"
	"fmt"
	"net/url"
	"os"

	"github.com/haibeey/corsrev/internal/cors"
	"github.com/haibeey/corsrev/internal/output"
)

const version = "1.0.0"

func main() {
	// Define CLI flags
	urlFlag := flag.String("url", "", "Target API endpoint URL (required)")
	hostFlag := flag.String("host", "", "Origin host that requests would come from (required)")
	basicAuthFlag := flag.String("basic-auth", "", "Basic authentication credentials (format: username:password)")
	bearerFlag := flag.String("bearer", "", "Bearer token for Authorization header")
	cookiesFlag := flag.String("cookies", "", "Cookie string to send with requests")
	versionFlag := flag.Bool("version", false, "Show version information")
	helpFlag := flag.Bool("help", false, "Show help information")

	flag.Parse()

	// Show version
	if *versionFlag {
		fmt.Printf("corsrev version %s\n", version)
		os.Exit(0)
	}

	// Show help
	if *helpFlag || (*urlFlag == "" && *hostFlag == "") {
		printHelp()
		os.Exit(0)
	}

	// Validate required flags
	if *urlFlag == "" {
		fmt.Fprintln(os.Stderr, "Error: --url flag is required")
		fmt.Fprintln(os.Stderr, "Use --help for usage information")
		os.Exit(2)
	}

	if *hostFlag == "" {
		fmt.Fprintln(os.Stderr, "Error: --host flag is required")
		fmt.Fprintln(os.Stderr, "Use --help for usage information")
		os.Exit(2)
	}

	// Validate URL format
	if err := validateURL(*urlFlag); err != nil {
		fmt.Fprintf(os.Stderr, "Error: Invalid URL: %v\n", err)
		os.Exit(2)
	}

	// Validate host format (should be a valid origin)
	if err := validateHost(*hostFlag); err != nil {
		fmt.Fprintf(os.Stderr, "Error: Invalid host: %v\n", err)
		os.Exit(2)
	}

	// Create configuration
	config := &cors.Config{
		URL:       *urlFlag,
		Host:      *hostFlag,
		BasicAuth: *basicAuthFlag,
		Bearer:    *bearerFlag,
		Cookies:   *cookiesFlag,
	}

	// Create verifier and run tests
	verifier := cors.NewVerifier(config)
	result, err := verifier.Verify()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error during verification: %v\n", err)
		os.Exit(2)
	}

	// Display results
	output.PrintResults(config, result)

	// Exit with appropriate code
	if result.Passed {
		os.Exit(0) // Success - no issues
	} else {
		// Check if there are critical issues
		hasCritical := false
		for _, issue := range result.Issues {
			if issue.Severity == cors.SeverityCritical {
				hasCritical = true
				break
			}
		}
		if hasCritical {
			os.Exit(1) // Critical issues found
		} else {
			os.Exit(1) // Warnings found
		}
	}
}

// validateURL checks if the URL is valid
func validateURL(urlStr string) error {
	u, err := url.Parse(urlStr)
	if err != nil {
		return fmt.Errorf("invalid URL format: %w", err)
	}

	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("URL must use http or https scheme")
	}

	if u.Host == "" {
		return fmt.Errorf("URL must include a host")
	}

	return nil
}

// validateHost checks if the host is a valid origin
func validateHost(host string) error {
	// Host should be a full origin (e.g., https://example.com)
	u, err := url.Parse(host)
	if err != nil {
		return fmt.Errorf("invalid host format: %w", err)
	}

	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("host must use http or https scheme (e.g., https://example.com)")
	}

	if u.Host == "" {
		return fmt.Errorf("host must include a domain")
	}

	// Origin should not have a path
	if u.Path != "" && u.Path != "/" {
		return fmt.Errorf("host should be just the origin without path (e.g., https://example.com)")
	}

	return nil
}

// printHelp displays usage information
func printHelp() {
	fmt.Println("corsrev - CORS Configuration Verifier")
	fmt.Println()
	fmt.Println("Verifies that an API is CORS-acceptable by testing both preflight OPTIONS")
	fmt.Println("and actual GET requests, then reports potential CORS issues.")
	fmt.Println()
	fmt.Println("USAGE:")
	fmt.Println("  corsrev --url <API_URL> --host <ORIGIN> [OPTIONS]")
	fmt.Println()
	fmt.Println("REQUIRED FLAGS:")
	fmt.Println("  --url string")
	fmt.Println("        Target API endpoint URL to test")
	fmt.Println("        Example: --url https://api.example.com/users")
	fmt.Println()
	fmt.Println("  --host string")
	fmt.Println("        Origin host that HTTP requests would come from")
	fmt.Println("        Example: --host https://myapp.com")
	fmt.Println()
	fmt.Println("OPTIONAL FLAGS:")
	fmt.Println("  --basic-auth string")
	fmt.Println("        Basic authentication credentials (format: username:password)")
	fmt.Println("        Example: --basic-auth admin:secret123")
	fmt.Println()
	fmt.Println("  --bearer string")
	fmt.Println("        Bearer token for Authorization header")
	fmt.Println("        Example: --bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...")
	fmt.Println()
	fmt.Println("  --cookies string")
	fmt.Println("        Cookie string to send with requests")
	fmt.Println("        Example: --cookies \"session=abc123; user=john\"")
	fmt.Println()
	fmt.Println("  --version")
	fmt.Println("        Show version information")
	fmt.Println()
	fmt.Println("  --help")
	fmt.Println("        Show this help message")
	fmt.Println()
	fmt.Println("EXAMPLES:")
	fmt.Println()
	fmt.Println("  # Test API without credentials")
	fmt.Println("  corsrev --url https://api.example.com/users --host https://myapp.com")
	fmt.Println()
	fmt.Println("  # Test API with Bearer token")
	fmt.Println("  corsrev --url https://api.example.com/users \\")
	fmt.Println("          --host https://myapp.com \\")
	fmt.Println("          --bearer \"your-token-here\"")
	fmt.Println()
	fmt.Println("  # Test API with Basic Auth")
	fmt.Println("  corsrev --url https://api.example.com/users \\")
	fmt.Println("          --host https://myapp.com \\")
	fmt.Println("          --basic-auth admin:password")
	fmt.Println()
	fmt.Println("  # Test API with cookies")
	fmt.Println("  corsrev --url https://api.example.com/users \\")
	fmt.Println("          --host https://myapp.com \\")
	fmt.Println("          --cookies \"session=xyz; token=abc\"")
	fmt.Println()
	fmt.Println("EXIT CODES:")
	fmt.Println("  0  CORS properly configured, no issues detected")
	fmt.Println("  1  CORS issues detected (warnings or critical)")
	fmt.Println("  2  Runtime error (invalid input, network failure, etc.)")
	fmt.Println()
	fmt.Println("For more information, visit: https://github.com/haibeey/corsrev")
}
