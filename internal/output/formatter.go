package output

import (
	"fmt"
	"strings"

	"github.com/fatih/color"
	"github.com/haibeey/corsrev/internal/cors"
)

var (
	// Colors for different severity levels
	criticalColor = color.New(color.FgRed, color.Bold)
	warningColor  = color.New(color.FgYellow)
	infoColor     = color.New(color.FgCyan)
	successColor  = color.New(color.FgGreen)
	headerColor   = color.New(color.FgWhite, color.Bold)
	dimColor      = color.New(color.Faint)
)

// PrintResults formats and displays the CORS verification results
func PrintResults(config *cors.Config, result *cors.TestResult) {
	printHeader(config)
	fmt.Println()

	if result.PreflightResponse != nil {
		printPreflightResults(result.PreflightResponse)
		fmt.Println()
	}

	if result.ActualResponse != nil {
		printActualResults(result.ActualResponse)
		fmt.Println()
	}

	printIssues(result.Issues)
	fmt.Println()

	printSummary(result)
}

// printHeader prints the test header with configuration
func printHeader(config *cors.Config) {
	headerColor.Println("CORS Configuration Verifier")
	fmt.Println(strings.Repeat("━", 70))
	fmt.Println()

	fmt.Printf("Target URL:  %s\n", config.URL)
	fmt.Printf("Origin Host: %s\n", config.Host)

	if config.HasCredentials() {
		fmt.Println()
		dimColor.Println("Credentials:")
		if config.BasicAuth != "" {
			dimColor.Println("  - Basic Auth: [configured]")
		}
		if config.Bearer != "" {
			dimColor.Println("  - Bearer Token: [configured]")
		}
		if config.Cookies != "" {
			dimColor.Println("  - Cookies: [configured]")
		}
	}

	fmt.Println()
	fmt.Println("Testing CORS Configuration...")
	fmt.Println()
}

// printPreflightResults prints the preflight request results
func printPreflightResults(resp *cors.CORSResponse) {
	headerColor.Println("┌─ PREFLIGHT REQUEST (OPTIONS)")

	if resp.Error != nil {
		criticalColor.Printf("│ Status: Error ✗\n")
		criticalColor.Printf("│ %v\n", resp.Error)
		fmt.Println("│")
		fmt.Println("└─ Result: FAILED ✗")
		return
	}

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		successColor.Printf("│ Status: %s ✓\n", resp.StatusDescription())
	} else {
		warningColor.Printf("│ Status: %s\n", resp.StatusDescription())
	}

	fmt.Println("│")
	fmt.Println("│ CORS Headers:")

	if resp.AllowOrigin != "" {
		printHeaderLine("Access-Control-Allow-Origin", resp.AllowOrigin, true)
	} else {
		printHeaderLine("Access-Control-Allow-Origin", "[not set]", false)
	}

	if len(resp.AllowMethods) > 0 {
		printHeaderLine("Access-Control-Allow-Methods", strings.Join(resp.AllowMethods, ", "), true)
	}

	if len(resp.AllowHeaders) > 0 {
		printHeaderLine("Access-Control-Allow-Headers", strings.Join(resp.AllowHeaders, ", "), true)
	}

	if resp.AllowCredentials {
		printHeaderLine("Access-Control-Allow-Credentials", "true", true)
	}

	if resp.MaxAge > 0 {
		printHeaderLine("Access-Control-Max-Age", fmt.Sprintf("%d", resp.MaxAge), true)
	}

	fmt.Println("│")
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		fmt.Println("└─ Result: PASSED ✓")
	} else {
		fmt.Println("└─ Result: FAILED ✗")
	}
}

// printActualResults prints the actual request results
func printActualResults(resp *cors.CORSResponse) {
	headerColor.Println("┌─ ACTUAL REQUEST (GET)")

	if resp.Error != nil {
		criticalColor.Printf("│ Status: Error ✗\n")
		criticalColor.Printf("│ %v\n", resp.Error)
		fmt.Println("│")
		fmt.Println("└─ Result: FAILED ✗")
		return
	}

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		successColor.Printf("│ Status: %s ✓\n", resp.StatusDescription())
	} else {
		warningColor.Printf("│ Status: %s\n", resp.StatusDescription())
	}

	fmt.Println("│")
	fmt.Println("│ CORS Headers:")

	if resp.AllowOrigin != "" {
		printHeaderLine("Access-Control-Allow-Origin", resp.AllowOrigin, true)
	} else {
		printHeaderLine("Access-Control-Allow-Origin", "[not set]", false)
	}

	if resp.AllowCredentials {
		printHeaderLine("Access-Control-Allow-Credentials", "true", true)
	}

	if len(resp.ExposeHeaders) > 0 {
		printHeaderLine("Access-Control-Expose-Headers", strings.Join(resp.ExposeHeaders, ", "), true)
	}

	fmt.Println("│")
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		fmt.Println("└─ Result: PASSED ✓")
	} else {
		fmt.Println("└─ Result: FAILED ✗")
	}
}

// printHeaderLine prints a single header line with appropriate formatting
func printHeaderLine(name, value string, present bool) {
	formatted := fmt.Sprintf("│   %-40s %s", name+":", value)
	if present {
		if value != "[not set]" {
			successColor.Print(formatted)
			fmt.Println(" ✓")
		} else {
			dimColor.Println(formatted)
		}
	} else {
		warningColor.Print(formatted)
		fmt.Println(" ✗")
	}
}

// printIssues prints the detected issues
func printIssues(issues []cors.Issue) {
	fmt.Println(strings.Repeat("━", 70))
	fmt.Println()

	criticalCount := 0
	warningCount := 0

	for _, issue := range issues {
		if issue.Severity == cors.SeverityCritical {
			criticalCount++
		} else if issue.Severity == cors.SeverityWarning {
			warningCount++
		}
	}

	if criticalCount > 0 || warningCount > 0 {
		headerColor.Printf("ISSUES DETECTED: %d\n", criticalCount+warningCount)
		fmt.Println()
	} else {
		successColor.Println("NO ISSUES DETECTED ✓")
		fmt.Println()
	}

	for _, issue := range issues {
		printIssue(issue)
	}
}

// printIssue prints a single issue with appropriate formatting
func printIssue(issue cors.Issue) {
	var icon string
	var severityText string
	var printer *color.Color

	switch issue.Severity {
	case cors.SeverityCritical:
		icon = "✗"
		severityText = "CRITICAL"
		printer = criticalColor
	case cors.SeverityWarning:
		icon = "⚠"
		severityText = "WARNING"
		printer = warningColor
	case cors.SeverityInfo:
		icon = "ℹ"
		severityText = "INFO"
		printer = infoColor
	}

	printer.Printf("%s %s - %s\n", icon, severityText, issue.Category)
	fmt.Printf("  %s\n", issue.Title)
	fmt.Println()
	fmt.Printf("  %s\n", issue.Description)
	fmt.Println()
	dimColor.Printf("  Suggestion: %s\n", issue.Suggestion)
	fmt.Println()
}

// printSummary prints the overall summary
func printSummary(result *cors.TestResult) {
	fmt.Println(strings.Repeat("━", 70))
	fmt.Println()

	if result.Passed {
		successColor.Print("SUMMARY: ")
		fmt.Println("CORS is properly configured ✓")
	} else {
		criticalCount := 0
		for _, issue := range result.Issues {
			if issue.Severity == cors.SeverityCritical {
				criticalCount++
			}
		}

		if criticalCount > 0 {
			criticalColor.Print("SUMMARY: ")
			fmt.Println("Critical CORS issues detected ✗")
		} else {
			warningColor.Print("SUMMARY: ")
			fmt.Println("CORS issues detected that may prevent proper functionality ⚠")
		}
	}
}
