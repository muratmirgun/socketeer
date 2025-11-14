package parser

import (
	"context"
	"go/ast"
	"go/token"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestFileScanner_Scan(t *testing.T) {
	// Create temporary directory with test files
	tmpDir := t.TempDir()

	// Create test files
	testFiles := []string{
		"main.go",
		"handler.go",
		"subdir/service.go",
	}

	for _, file := range testFiles {
		path := filepath.Join(tmpDir, file)
		dir := filepath.Dir(path)
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatalf("failed to create directory: %v", err)
		}
		if err := os.WriteFile(path, []byte("package main\n"), 0644); err != nil {
			t.Fatalf("failed to create file: %v", err)
		}
	}

	// Create test file (should be excluded)
	testFile := filepath.Join(tmpDir, "main_test.go")
	if err := os.WriteFile(testFile, []byte("package main\n"), 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	config := ParseConfig{
		SourceDir:   tmpDir,
		Concurrency: 2,
	}

	scanner := NewFileScanner(config)
	files, err := scanner.Scan(context.Background())
	if err != nil {
		t.Fatalf("Scan() error = %v", err)
	}

	// Should find 3 files (excluding test file)
	if len(files) != 3 {
		t.Errorf("Scan() found %d files, want 3", len(files))
	}
}

func TestFileScanner_ScanWithExclude(t *testing.T) {
	tmpDir := t.TempDir()

	// Create test files
	files := []string{"main.go", "vendor/lib.go"}
	for _, file := range files {
		path := filepath.Join(tmpDir, file)
		dir := filepath.Dir(path)
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatalf("failed to create directory: %v", err)
		}
		if err := os.WriteFile(path, []byte("package main\n"), 0644); err != nil {
			t.Fatalf("failed to create file: %v", err)
		}
	}

	config := ParseConfig{
		SourceDir:       tmpDir,
		ExcludePatterns: []string{"vendor"},
		Concurrency:     2,
	}

	scanner := NewFileScanner(config)
	result, err := scanner.Scan(context.Background())
	if err != nil {
		t.Fatalf("Scan() error = %v", err)
	}

	// Should find only main.go
	if len(result) != 1 {
		t.Errorf("Scan() found %d files, want 1", len(result))
	}
}

func TestFileScanner_ScanWithContext(t *testing.T) {
	tmpDir := t.TempDir()

	// Create test file
	testFile := filepath.Join(tmpDir, "main.go")
	if err := os.WriteFile(testFile, []byte("package main\n"), 0644); err != nil {
		t.Fatalf("failed to create file: %v", err)
	}

	config := ParseConfig{
		SourceDir:   tmpDir,
		Concurrency: 1,
	}

	scanner := NewFileScanner(config)

	// Create context with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()

	// This should complete before timeout
	_, err := scanner.Scan(ctx)
	if err != nil && err != context.DeadlineExceeded {
		t.Fatalf("Scan() error = %v", err)
	}
}

func TestFileScanner_ProcessFiles(t *testing.T) {
	tmpDir := t.TempDir()

	// Create test file
	testFile := filepath.Join(tmpDir, "main.go")
	content := `package main

// @GET /api/test
func TestHandler() {}
`
	if err := os.WriteFile(testFile, []byte(content), 0644); err != nil {
		t.Fatalf("failed to create file: %v", err)
	}

	config := ParseConfig{
		SourceDir:   tmpDir,
		Concurrency: 2,
	}

	scanner := NewFileScanner(config)
	files, err := scanner.Scan(context.Background())
	if err != nil {
		t.Fatalf("Scan() error = %v", err)
	}

	// Create mock processor
	processor := &mockFileProcessor{}

	results, err := scanner.ProcessFiles(context.Background(), files, processor)
	if err != nil {
		t.Fatalf("ProcessFiles() error = %v", err)
	}

	if len(results) != len(files) {
		t.Errorf("ProcessFiles() returned %d results, want %d", len(results), len(files))
	}

	if !processor.called {
		t.Error("Processor was not called")
	}
}

// mockFileProcessor is a mock implementation of FileProcessor
type mockFileProcessor struct {
	called bool
}

func (p *mockFileProcessor) Process(ctx context.Context, path string, file *ast.File, fset *token.FileSet) (*FileResult, error) {
	p.called = true
	return &FileResult{
		Path:          path,
		RESTEndpoints: []RESTEndpoint{},
		WSEndpoints:   []WSEndpoint{},
		Schemas:       make(map[string]Schema),
		Errors:        []ParseError{},
	}, nil
}

func TestFileScanner_ConcurrentProcessing(t *testing.T) {
	tmpDir := t.TempDir()

	// Create multiple test files
	numFiles := 10
	for i := 0; i < numFiles; i++ {
		testFile := filepath.Join(tmpDir, "file_"+string(rune('0'+i))+".go")
		if err := os.WriteFile(testFile, []byte("package main\n"), 0644); err != nil {
			t.Fatalf("failed to create file: %v", err)
		}
	}

	config := ParseConfig{
		SourceDir:   tmpDir,
		Concurrency: 4,
	}

	scanner := NewFileScanner(config)
	files, err := scanner.Scan(context.Background())
	if err != nil {
		t.Fatalf("Scan() error = %v", err)
	}

	processor := &mockFileProcessor{}
	start := time.Now()
	results, err := scanner.ProcessFiles(context.Background(), files, processor)
	duration := time.Since(start)

	if err != nil {
		t.Fatalf("ProcessFiles() error = %v", err)
	}

	if len(results) != len(files) {
		t.Errorf("ProcessFiles() returned %d results, want %d", len(results), len(files))
	}

	t.Logf("Processed %d files in %v", len(files), duration)
}
