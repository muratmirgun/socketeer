package commands

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

// ANSI color codes
const (
	colorReset  = "\033[0m"
	colorRed    = "\033[31m"
	colorGreen  = "\033[32m"
	colorYellow = "\033[33m"
	colorCyan   = "\033[36m"
	colorGray   = "\033[90m"
	colorBold   = "\033[1m"
)

var (
	// Global flags for error reporting
	silentMode bool
	jsonOutput bool
	noColor    bool
)

// ErrorReporter handles error reporting with various output formats
type ErrorReporter struct {
	silent     bool
	jsonOutput bool
	noColor    bool
	errors     []ReportedError
}

// ReportedError represents an error with context
type ReportedError struct {
	Type     string            `json:"type"`
	Message  string            `json:"message"`
	Location string            `json:"location,omitempty"`
	Context  map[string]string `json:"context,omitempty"`
	Severity string            `json:"severity"`
}

// NewErrorReporter creates a new error reporter
func NewErrorReporter() *ErrorReporter {
	// Check if NO_COLOR environment variable is set
	if os.Getenv("NO_COLOR") != "" {
		noColor = true
	}

	return &ErrorReporter{
		silent:     silentMode,
		jsonOutput: jsonOutput,
		noColor:    noColor,
		errors:     []ReportedError{},
	}
}

// colorize applies color to text if colors are enabled
func (r *ErrorReporter) colorize(text, color string) string {
	if r.noColor {
		return text
	}
	return color + text + colorReset
}

// Error reports an error message
func (r *ErrorReporter) Error(message string) {
	r.report("error", message, "")
}

// ErrorWithLocation reports an error with location information
func (r *ErrorReporter) ErrorWithLocation(message, location string) {
	r.report("error", message, location)
}

// ErrorWithContext reports an error with additional context
func (r *ErrorReporter) ErrorWithContext(message string, context map[string]string) {
	err := ReportedError{
		Type:     "error",
		Message:  message,
		Context:  context,
		Severity: "error",
	}
	r.errors = append(r.errors, err)
	r.printError(err)
}

// Warning reports a warning message
func (r *ErrorReporter) Warning(message string) {
	r.report("warning", message, "")
}

// WarningWithLocation reports a warning with location information
func (r *ErrorReporter) WarningWithLocation(message, location string) {
	r.report("warning", message, location)
}

// Success reports a success message
func (r *ErrorReporter) Success(message string) {
	if r.silent {
		return
	}

	if r.jsonOutput {
		return // Don't output success messages in JSON mode
	}

	fmt.Print(r.colorize("✅ ", colorGreen))
	fmt.Println(message)
}

// Info reports an informational message
func (r *ErrorReporter) Info(message string) {
	if r.silent {
		return
	}

	if r.jsonOutput {
		return // Don't output info messages in JSON mode
	}

	fmt.Print(r.colorize("ℹ️  ", colorCyan))
	fmt.Println(message)
}

// Progress reports progress information
func (r *ErrorReporter) Progress(message string) {
	if r.silent {
		return
	}

	if r.jsonOutput {
		return // Don't output progress in JSON mode
	}

	fmt.Println(r.colorize(message, colorGray))
}

// report is the internal method for reporting errors and warnings
func (r *ErrorReporter) report(severity, message, location string) {
	err := ReportedError{
		Type:     severity,
		Message:  message,
		Location: location,
		Severity: severity,
	}
	r.errors = append(r.errors, err)
	r.printError(err)
}

// printError prints an error to the console
func (r *ErrorReporter) printError(err ReportedError) {
	if r.silent {
		return
	}

	if r.jsonOutput {
		return // JSON output is handled by Flush()
	}

	var prefix string
	var colorCode string

	switch err.Severity {
	case "error":
		prefix = "❌"
		colorCode = colorRed
	case "warning":
		prefix = "⚠️ "
		colorCode = colorYellow
	default:
		prefix = "ℹ️ "
		colorCode = colorCyan
	}

	fmt.Print(r.colorize(prefix+" ", colorCode))
	fmt.Print(err.Message)

	if err.Location != "" {
		fmt.Printf(r.colorize(" [%s]", colorGray), err.Location)
	}

	if len(err.Context) > 0 {
		fmt.Println()
		for key, value := range err.Context {
			fmt.Printf(r.colorize("    %s: %s\n", colorGray), key, value)
		}
	} else {
		fmt.Println()
	}
}

// Flush outputs all collected errors (used for JSON output)
func (r *ErrorReporter) Flush() error {
	if !r.jsonOutput {
		return nil
	}

	output := map[string]interface{}{
		"errors": r.errors,
		"count":  len(r.errors),
	}

	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	return encoder.Encode(output)
}

// HasErrors returns true if any errors were reported
func (r *ErrorReporter) HasErrors() bool {
	for _, err := range r.errors {
		if err.Severity == "error" {
			return true
		}
	}
	return false
}

// ErrorCount returns the number of errors reported
func (r *ErrorReporter) ErrorCount() int {
	count := 0
	for _, err := range r.errors {
		if err.Severity == "error" {
			count++
		}
	}
	return count
}

// WarningCount returns the number of warnings reported
func (r *ErrorReporter) WarningCount() int {
	count := 0
	for _, err := range r.errors {
		if err.Severity == "warning" {
			count++
		}
	}
	return count
}

// ExitIfErrors exits with code 1 if any errors were reported
func (r *ErrorReporter) ExitIfErrors() {
	if r.HasErrors() {
		if r.jsonOutput {
			r.Flush()
		}
		os.Exit(1)
	}
}

// FormatError formats an error with suggestions
func FormatError(err error, suggestions ...string) string {
	var sb strings.Builder
	sb.WriteString(err.Error())

	if len(suggestions) > 0 {
		sb.WriteString("\n\n💡 Suggestions:\n")
		for _, suggestion := range suggestions {
			sb.WriteString(fmt.Sprintf("   • %s\n", suggestion))
		}
	}

	return sb.String()
}

// FormatValidationError formats a validation error with context
func FormatValidationError(field, message string, value interface{}) string {
	return fmt.Sprintf("Validation error in '%s': %s (value: %v)", field, message, value)
}

// FormatParseError formats a parse error with file location
func FormatParseError(file string, line, column int, message string) string {
	return fmt.Sprintf("%s:%d:%d: %s", file, line, column, message)
}

// PrintSummary prints a summary of errors and warnings
func PrintSummary(errorCount, warningCount int) {
	reporter := NewErrorReporter()

	if errorCount == 0 && warningCount == 0 {
		fmt.Println(reporter.colorize("\n✅ No issues found", colorGreen))
		return
	}

	fmt.Println("\n📊 Summary:")
	if errorCount > 0 {
		fmt.Printf(reporter.colorize("   Errors:   %d\n", colorRed), errorCount)
	}
	if warningCount > 0 {
		fmt.Printf(reporter.colorize("   Warnings: %d\n", colorYellow), warningCount)
	}

	if errorCount > 0 {
		fmt.Println(reporter.colorize("\n❌ Operation failed", colorRed))
	} else {
		fmt.Println(reporter.colorize("\n⚠️  Operation completed with warnings", colorYellow))
	}
}

// AddGlobalErrorFlags adds error reporting flags to a command
func AddGlobalErrorFlags(cmd *cobra.Command) {
	cmd.PersistentFlags().BoolVar(&silentMode, "silent", false, "Suppress informational output")
	cmd.PersistentFlags().BoolVar(&jsonOutput, "json", false, "Output errors in JSON format")
	cmd.PersistentFlags().BoolVar(&noColor, "no-color", false, "Disable colored output")
}
