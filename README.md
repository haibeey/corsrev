# corsrev - CORS Configuration Verifier

A command-line tool that verifies CORS (Cross-Origin Resource Sharing) configuration for APIs by testing both preflight OPTIONS and actual GET requests, then reporting potential CORS issues with colored, human-readable output.

## Features

- Tests both OPTIONS (preflight) and GET (actual) requests
- Supports multiple authentication methods:
  - Basic Authentication
  - Bearer Token
  - Cookies
- Detects 15+ common CORS issues including:
  - Security vulnerabilities (wildcard with credentials, null origin, etc.)
  - Configuration problems (missing headers, method restrictions, etc.)
  - Compatibility issues (missing Vary header, caching problems, etc.)
- Colored terminal output for easy reading
- Clear exit codes for CI/CD integration
- Works with or without credentials

## Installation

### From Source

```bash
git clone https://github.com/haibeey/corsrev.git
cd corsrev
go build -o corsrev
```

Or install directly:

```bash
go install github.com/haibeey/corsrev@latest
```

## Usage

### Basic Usage

```bash
corsrev --url <API_URL> --host <ORIGIN>
```

### Examples

#### Test API without credentials

```bash
corsrev --url https://api.example.com/users --host https://myapp.com
```

#### Test API with Bearer token

```bash
corsrev --url https://api.example.com/users \
        --host https://myapp.com \
        --bearer "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
```

#### Test API with Basic Auth

```bash
corsrev --url https://api.example.com/users \
        --host https://myapp.com \
        --basic-auth admin:password
```

#### Test API with cookies

```bash
corsrev --url https://api.example.com/users \
        --host https://myapp.com \
        --cookies "session=xyz123; token=abc456"
```

## CLI Flags

### Required

- `--url` - Target API endpoint URL to test
- `--host` - Origin host that HTTP requests would come from (e.g., `https://myapp.com`)

### Optional

- `--basic-auth` - Basic authentication credentials (format: `username:password`)
- `--bearer` - Bearer token for Authorization header
- `--cookies` - Cookie string to send with requests
- `--version` - Show version information
- `--help` - Show help message

## Output

The tool provides colored, structured output showing:

1. **Test Configuration**: URL, origin, and credentials used
2. **Preflight Results**: OPTIONS request status and CORS headers
3. **Actual Request Results**: GET request status and CORS headers
4. **Issues Detected**: List of CORS issues with severity, description, and suggestions
5. **Summary**: Overall CORS configuration status

### Example Output

```
CORS Configuration Verifier
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

Target URL:  https://api.example.com/users
Origin Host: https://myapp.com

Testing CORS Configuration...

┌─ PREFLIGHT REQUEST (OPTIONS)
│ Status: 200 OK ✓
│
│ CORS Headers:
│   Access-Control-Allow-Origin:      https://myapp.com ✓
│   Access-Control-Allow-Methods:     GET, POST, PUT, DELETE ✓
│   Access-Control-Allow-Headers:     Authorization, Content-Type ✓
│   Access-Control-Allow-Credentials: true ✓
│   Access-Control-Max-Age:           3600 ✓
│
└─ Result: PASSED ✓

┌─ ACTUAL REQUEST (GET)
│ Status: 200 OK ✓
│
│ CORS Headers:
│   Access-Control-Allow-Origin:      https://myapp.com ✓
│   Access-Control-Allow-Credentials: true ✓
│
└─ Result: PASSED ✓

━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

ISSUES DETECTED: 1

⚠ WARNING - compatibility
  Missing Vary Header

  The response does not include 'Vary: Origin' header, which may cause
  caching issues.

  Suggestion: Add 'Vary: Origin' to prevent caching issues.

━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

SUMMARY: CORS is properly configured ✓
```

## Exit Codes

- `0` - CORS properly configured, no issues detected
- `1` - CORS issues detected (warnings or critical)
- `2` - Runtime error (invalid input, network failure, etc.)

## CORS Issues Detected

### Critical Issues (Security)

- **Wildcard Origin with Credentials**: `Access-Control-Allow-Origin: *` with `Access-Control-Allow-Credentials: true` (browsers reject this)
- **Null Origin Accepted**: Server accepts `null` as origin (security risk)
- **Overly Permissive Origin**: Server reflects any origin without validation

### Warnings (Configuration)

- **No CORS Headers**: No CORS headers present in response
- **Origin Mismatch**: Allowed origin doesn't match requesting origin
- **Method Not Allowed**: Required method not in Allow-Methods
- **Missing Required Headers**: Required headers not in Allow-Headers
- **Credentials Not Allowed**: Credentials sent but not allowed by server
- **Preflight Fails**: OPTIONS fails but GET succeeds (browser will block)
- **Max-Age Issues**: Missing or too-low Max-Age value

### Informational

- **CORS Properly Configured**: No issues detected
- **Strict Origin Policy**: Server uses exact origin matching (good security)
- **Custom Headers Exposed**: Server exposes custom headers to client
- **Missing Vary Header**: May cause caching issues with CDNs/proxies

## How CORS Works

CORS (Cross-Origin Resource Sharing) is a security mechanism that allows browsers to make cross-origin requests safely. Here's how it works:

1. **Simple Requests**: For simple GET requests, the browser sends the request with an `Origin` header
2. **Preflight Requests**: For requests with credentials or custom headers, the browser first sends an OPTIONS request (preflight) to check if the actual request is allowed
3. **Server Response**: The server responds with `Access-Control-*` headers indicating what's allowed
4. **Browser Decision**: The browser allows or blocks the request based on the CORS headers

This tool tests both scenarios to ensure your API is properly configured.

## Use Cases

- **API Development**: Verify CORS configuration during development
- **Debugging**: Diagnose CORS issues in production
- **CI/CD Integration**: Automated CORS testing in deployment pipelines
- **Security Audits**: Check for CORS security vulnerabilities
- **Documentation**: Generate CORS configuration reports

## Common CORS Problems

### Problem: "No 'Access-Control-Allow-Origin' header present"

**Solution**: Add CORS middleware to your server that includes the `Access-Control-Allow-Origin` header in responses.

### Problem: "Credentials mode is 'include' but CORS doesn't allow credentials"

**Solution**: Set `Access-Control-Allow-Credentials: true` in your server's CORS configuration.

### Problem: "Method GET is not allowed by Access-Control-Allow-Methods"

**Solution**: Add GET to the list of allowed methods in your CORS configuration.

### Problem: "Request header Authorization is not allowed"

**Solution**: Add Authorization to `Access-Control-Allow-Headers` in your preflight response.

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## License

MIT License - see LICENSE file for details

## Author

Created by [haibeey](https://github.com/haibeey)

## Links

- GitHub: https://github.com/haibeey/corsrev
- Issues: https://github.com/haibeey/corsrev/issues
