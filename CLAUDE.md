# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

corsrev is a CLI tool that verifies CORS (Cross-Origin Resource Sharing) configuration for APIs. It tests both preflight OPTIONS and actual GET requests, then reports potential CORS issues with severity levels (critical, warning, info) and colored terminal output.

## Build and Development Commands

```bash
# Build the binary
go build -o corsrev

# Run tests
go test ./...

# Run a specific test
go test -v ./internal/cors -run TestAnalyzeResults

# Run tests with coverage
go test -cover ./...

# Install locally
go install

# Run the tool
./corsrev --url <API_URL> --host <ORIGIN>
```

## Architecture

### Core Data Flow

1. **main.go** - CLI entry point that validates flags and orchestrates the verification flow
2. **internal/http/client.go** - Creates and executes both preflight OPTIONS and actual GET requests
3. **internal/cors/verifier.go** - Orchestrates verification by calling the HTTP client and parsing CORS headers
4. **internal/cors/analyzer.go** - Analyzes the parsed responses and generates a list of CORS issues
5. **internal/output/formatter.go** - Formats and prints results with color-coded output

### Key Architectural Patterns

**Request Flow:**
```
main → Verifier.Verify() → Client.MakePreflightRequest()
                         → Client.MakeActualRequest()
                         → parseCORSResponse()
                         → AnalyzeResults()
                         → output.PrintResults()
```

**Type System:**
- `cors.Config` - User input configuration (URL, host, credentials)
- `cors.TestResult` - Contains both responses and detected issues
- `cors.CORSResponse` - Parsed CORS headers from HTTP response
- `cors.Issue` - A detected problem with Severity and Category

### Module Responsibilities

**internal/cors/types.go** - Defines all core data structures including Config, TestResult, CORSResponse, Issue, Severity, and Category types.

**internal/cors/verifier.go** - The Verifier orchestrates CORS testing by:
- Converting cors.Config to http.Config
- Making preflight OPTIONS and actual GET requests via the HTTP client
- Parsing raw HTTP responses into CORSResponse structs
- Calling AnalyzeResults() to detect issues
- Determining pass/fail based on critical issue count

**internal/cors/analyzer.go** - The analysis engine that detects 15+ CORS issues by:
- Checking preflight responses (`analyzePreflightResponse`) for missing headers, origin mismatches, wildcard+credentials, method restrictions, etc.
- Checking actual responses (`analyzeActualResponse`) for similar issues
- Comparing preflight vs actual responses (`compareResponses`) for inconsistencies
- Categorizing issues by Severity (critical/warning/info) and Category (security/configuration/compatibility/informational)

**internal/http/client.go** - HTTP client wrapper that:
- Constructs preflight OPTIONS requests with `Access-Control-Request-Method` and `Access-Control-Request-Headers`
- Constructs actual GET requests with credentials (Basic Auth, Bearer, Cookies)
- Sets Origin header on all requests
- Disables redirect following to test exact endpoint behavior

**internal/output/formatter.go** - Terminal output formatter using github.com/fatih/color that:
- Prints structured output with Unicode box characters (┌─, │, └─)
- Color-codes by severity (red=critical, yellow=warning, cyan=info, green=success)
- Displays both preflight and actual request results side-by-side
- Shows CORS headers with checkmarks/X marks
- Provides detailed issue descriptions with suggestions

### Exit Codes

- 0: CORS properly configured, no issues
- 1: CORS issues detected (warnings or critical)
- 2: Runtime error (invalid input, network failure)

## Testing Strategy

Tests are organized by module:
- `internal/cors/*_test.go` - Tests for verifier and analyzer logic
- `internal/http/client_test.go` - Tests for HTTP client request construction

When testing CORS logic, the analyzer categorizes issues by severity. Critical issues include security problems like wildcard origin with credentials, while warnings include configuration issues like missing headers.

## Important Implementation Details

**Credential Handling**: The tool supports three authentication methods (Basic Auth, Bearer, Cookies). When credentials are present, the preflight request must include `Access-Control-Request-Headers` to indicate which headers will be sent. This is handled automatically by the HTTP client in `MakePreflightRequest()`.

**Response Parsing**: CORS headers are parsed in `verifier.go:parseCORSResponse()`. This function handles comma-separated values (methods, headers) and converts string values to appropriate types (MaxAge to int, Allow-Credentials to bool).

**Issue Detection**: The analyzer uses three separate functions to analyze different aspects:
- `analyzePreflightResponse()` - Checks if preflight will succeed
- `analyzeActualResponse()` - Checks if actual request will succeed
- `compareResponses()` - Checks for consistency between preflight and actual

**Wildcard Origin**: The most critical issue is `Access-Control-Allow-Origin: *` combined with `Access-Control-Allow-Credentials: true`, which browsers always reject. This is checked in both preflight and actual response analysis.
