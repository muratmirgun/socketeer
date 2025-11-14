package commands

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/cobra"
)

// executeCommand executes a command and returns the output
func executeCommand(root *cobra.Command, args ...string) (output string, err error) {
	buf := new(bytes.Buffer)
	root.SetOut(buf)
	root.SetErr(buf)
	root.SetArgs(args)

	err = root.Execute()
	return buf.String(), err
}

// setupTestDir creates a temporary test directory
func setupTestDir(t *testing.T) string {
	t.Helper()
	dir, err := os.MkdirTemp("", "socketeer-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	return dir
}

// cleanupTestDir removes the test directory
func cleanupTestDir(t *testing.T, dir string) {
	t.Helper()
	if err := os.RemoveAll(dir); err != nil {
		t.Errorf("Failed to cleanup test dir: %v", err)
	}
}

// TestGenerateCommand tests the generate command
func TestGenerateCommand(t *testing.T) {
	testDir := setupTestDir(t)
	defer cleanupTestDir(t, testDir)

	// Create a test Go file with annotations
	testFile := filepath.Join(testDir, "test.go")
	testCode := `package main

// @title Test API
// @version 1.0.0

// @WebSocket chat
// @URL /ws/chat
// @Description Chat WebSocket endpoint
func handleChat() {}
`
	if err := os.WriteFile(testFile, []byte(testCode), 0644); err != nil {
		t.Fatalf("Failed to write test file: %v", err)
	}

	// Create output directory
	outDir := filepath.Join(testDir, "output")
	if err := os.MkdirAll(outDir, 0755); err != nil {
		t.Fatalf("Failed to create output dir: %v", err)
	}

	// Execute generate command
	root := &cobra.Command{}
	root.AddCommand(generateCmd)

	_, err := executeCommand(root, "generate", "--src", testDir, "--out", outDir, "--progress=false")
	if err != nil {
		t.Errorf("Generate command failed: %v", err)
	}

	// Verify output files were created
	expectedFiles := []string{
		filepath.Join(outDir, "wsapi.yaml"),
	}

	for _, file := range expectedFiles {
		if _, err := os.Stat(file); os.IsNotExist(err) {
			t.Errorf("Expected output file not created: %s", file)
		}
	}
}

// TestValidateCommand tests the validate command
func TestValidateCommand(t *testing.T) {
	testDir := setupTestDir(t)
	defer cleanupTestDir(t, testDir)

	// Create a test Go file with valid annotations
	testFile := filepath.Join(testDir, "test.go")
	testCode := `package main

// @title Test API
// @version 1.0.0

// @WebSocket chat
// @URL /ws/chat
func handleChat() {}
`
	if err := os.WriteFile(testFile, []byte(testCode), 0644); err != nil {
		t.Fatalf("Failed to write test file: %v", err)
	}

	// Execute validate command
	root := &cobra.Command{}
	root.AddCommand(validateCmd)

	_, err := executeCommand(root, "validate", "--src", testDir)
	if err != nil {
		t.Errorf("Validate command failed: %v", err)
	}
}

// TestValidateCommandWithErrors tests validation with errors
func TestValidateCommandWithErrors(t *testing.T) {
	testDir := setupTestDir(t)
	defer cleanupTestDir(t, testDir)

	// Create a test Go file with invalid annotations (missing required fields)
	testFile := filepath.Join(testDir, "test.go")
	testCode := `package main

// @WebSocket
// Missing URL and other required fields
func handleChat() {}
`
	if err := os.WriteFile(testFile, []byte(testCode), 0644); err != nil {
		t.Fatalf("Failed to write test file: %v", err)
	}

	// Execute validate command - should fail
	root := &cobra.Command{}
	root.AddCommand(validateCmd)

	_, err := executeCommand(root, "validate", "--src", testDir)
	// We expect this to fail due to validation errors
	if err == nil {
		t.Error("Expected validate command to fail with validation errors")
	}
}

// TestFmtCommand tests the fmt command
func TestFmtCommand(t *testing.T) {
	testDir := setupTestDir(t)
	defer cleanupTestDir(t, testDir)

	// Create a test Go file with poorly formatted annotations
	testFile := filepath.Join(testDir, "test.go")
	testCode := `package main

//@Websocket chat
//@URL  /ws/chat
func handleChat() {}
`
	if err := os.WriteFile(testFile, []byte(testCode), 0644); err != nil {
		t.Fatalf("Failed to write test file: %v", err)
	}

	// Execute fmt command with write flag
	root := &cobra.Command{}
	root.AddCommand(fmtCmd)

	_, err := executeCommand(root, "fmt", "--src", testDir, "--write")
	if err != nil {
		t.Errorf("Fmt command failed: %v", err)
	}

	// Read the file and verify it was formatted
	content, err := os.ReadFile(testFile)
	if err != nil {
		t.Fatalf("Failed to read formatted file: %v", err)
	}

	// Check that formatting was applied
	contentStr := string(content)
	if !contains(contentStr, "// @WebSocket") {
		t.Error("Expected annotation to be formatted with proper spacing")
	}
}

// TestFmtCommandDryRun tests the fmt command in dry-run mode
func TestFmtCommandDryRun(t *testing.T) {
	testDir := setupTestDir(t)
	defer cleanupTestDir(t, testDir)

	// Create a test Go file with poorly formatted annotations
	testFile := filepath.Join(testDir, "test.go")
	originalCode := `//@Websocket chat`
	testCode := `package main

` + originalCode + `
func handleChat() {}
`
	if err := os.WriteFile(testFile, []byte(testCode), 0644); err != nil {
		t.Fatalf("Failed to write test file: %v", err)
	}

	// Execute fmt command in dry-run mode
	root := &cobra.Command{}
	root.AddCommand(fmtCmd)

	_, err := executeCommand(root, "fmt", "--src", testDir, "--dry-run")
	if err != nil {
		t.Errorf("Fmt command failed: %v", err)
	}

	// Read the file and verify it was NOT modified
	content, err := os.ReadFile(testFile)
	if err != nil {
		t.Fatalf("Failed to read file: %v", err)
	}

	// File should still contain the original poorly formatted annotation
	if !contains(string(content), originalCode) {
		t.Error("File should not be modified in dry-run mode")
	}
}

// TestConfigCommand tests the config command
func TestConfigCommand(t *testing.T) {
	testDir := setupTestDir(t)
	defer cleanupTestDir(t, testDir)

	// Change to test directory
	oldDir, err := os.Getwd()
	if err != nil {
		t.Fatalf("Failed to get working directory: %v", err)
	}
	defer os.Chdir(oldDir)

	if err := os.Chdir(testDir); err != nil {
		t.Fatalf("Failed to change to test directory: %v", err)
	}

	// Execute config init command
	root := &cobra.Command{}
	root.AddCommand(configCmd)

	// Test config init
	_, err = executeCommand(root, "config", "--init", "--format", "yaml")
	if err != nil {
		t.Errorf("Config init command failed: %v", err)
	}

	// Verify config file was created
	configFile := filepath.Join(testDir, ".socketeer.yaml")
	if _, err := os.Stat(configFile); os.IsNotExist(err) {
		t.Error("Expected config file to be created")
	}

	// Test config show
	_, err = executeCommand(root, "config", "--show")
	if err != nil {
		t.Errorf("Config show command failed: %v", err)
	}

	// Test config validate
	_, err = executeCommand(root, "config", "--validate")
	if err != nil {
		t.Errorf("Config validate command failed: %v", err)
	}
}

// TestErrorReporter tests the error reporter
func TestErrorReporter(t *testing.T) {
	reporter := NewErrorReporter()

	// Test error reporting
	reporter.Error("Test error")
	if !reporter.HasErrors() {
		t.Error("Expected reporter to have errors")
	}

	if reporter.ErrorCount() != 1 {
		t.Errorf("Expected 1 error, got %d", reporter.ErrorCount())
	}

	// Test warning reporting
	reporter.Warning("Test warning")
	if reporter.WarningCount() != 1 {
		t.Errorf("Expected 1 warning, got %d", reporter.WarningCount())
	}
}

// TestErrorReporterJSON tests JSON output
func TestErrorReporterJSON(t *testing.T) {
	// Set JSON output mode
	jsonOutput = true
	defer func() { jsonOutput = false }()

	reporter := NewErrorReporter()
	reporter.Error("Test error")
	reporter.Warning("Test warning")

	// Flush should not error
	if err := reporter.Flush(); err != nil {
		t.Errorf("Flush failed: %v", err)
	}
}

// TestFormatError tests error formatting
func TestFormatError(t *testing.T) {
	err := os.ErrNotExist
	formatted := FormatError(err, "Check the file path", "Ensure the file exists")

	if !contains(formatted, "file does not exist") {
		t.Error("Expected formatted error to contain error message")
	}

	if !contains(formatted, "Suggestions") {
		t.Error("Expected formatted error to contain suggestions")
	}
}

// TestValidationErrorFormat tests validation error formatting
func TestValidationErrorFormat(t *testing.T) {
	formatted := FormatValidationError("field.name", "is required", nil)

	if !contains(formatted, "field.name") {
		t.Error("Expected formatted error to contain field name")
	}

	if !contains(formatted, "is required") {
		t.Error("Expected formatted error to contain message")
	}
}

// TestParseErrorFormat tests parse error formatting
func TestParseErrorFormat(t *testing.T) {
	formatted := FormatParseError("test.go", 10, 5, "syntax error")

	if !contains(formatted, "test.go:10:5") {
		t.Error("Expected formatted error to contain location")
	}

	if !contains(formatted, "syntax error") {
		t.Error("Expected formatted error to contain message")
	}
}

// Helper function to check if a string contains a substring
func contains(s, substr string) bool {
	return bytes.Contains([]byte(s), []byte(substr))
}
