package parser

import (
	"context"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strings"
	"sync"
)

// FileScanner scans directory trees for Go files and processes them concurrently
type FileScanner struct {
	config   ParseConfig
	fset     *token.FileSet
	progress ProgressTracker
}

// NewFileScanner creates a new file scanner with the given configuration
func NewFileScanner(config ParseConfig) *FileScanner {
	if config.Concurrency <= 0 {
		config.Concurrency = 4 // default worker count
	}
	if config.MaxDepth <= 0 {
		config.MaxDepth = 100 // default max depth
	}
	return &FileScanner{
		config:   config,
		fset:     token.NewFileSet(),
		progress: &defaultProgressTracker{},
	}
}

// SetProgressTracker sets a custom progress tracker
func (s *FileScanner) SetProgressTracker(tracker ProgressTracker) {
	s.progress = tracker
}

// Scan walks the directory tree and returns all Go files matching the patterns
func (s *FileScanner) Scan(ctx context.Context) ([]string, error) {
	var files []string
	var mu sync.Mutex

	err := filepath.WalkDir(s.config.SourceDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		// Check context cancellation
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		// Skip directories based on depth
		if d.IsDir() {
			relPath, _ := filepath.Rel(s.config.SourceDir, path)
			depth := strings.Count(relPath, string(filepath.Separator))
			if depth > s.config.MaxDepth {
				return filepath.SkipDir
			}
			return nil
		}

		// Only process Go files
		if !strings.HasSuffix(path, ".go") {
			return nil
		}

		// Skip test files
		if strings.HasSuffix(path, "_test.go") {
			return nil
		}

		// Check exclude patterns
		if s.shouldExclude(path) {
			return nil
		}

		// Check include patterns
		if !s.shouldInclude(path) {
			return nil
		}

		mu.Lock()
		files = append(files, path)
		mu.Unlock()

		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to scan directory: %w", err)
	}

	return files, nil
}

// ProcessFiles processes files concurrently using a worker pool
func (s *FileScanner) ProcessFiles(ctx context.Context, files []string, processor FileProcessor) ([]*FileResult, error) {
	results := make([]*FileResult, len(files))
	errors := make([]error, 0)
	var mu sync.Mutex
	var wg sync.WaitGroup

	// Create worker pool
	jobs := make(chan int, len(files))
	workers := s.config.Concurrency

	// Start workers
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for idx := range jobs {
				// Check context cancellation
				select {
				case <-ctx.Done():
					return
				default:
				}

				file := files[idx]
				result, err := s.processFile(ctx, file, processor)

				mu.Lock()
				if err != nil {
					errors = append(errors, fmt.Errorf("error processing %s: %w", file, err))
				} else {
					results[idx] = result
				}
				s.progress.Update(idx+1, len(files))
				mu.Unlock()
			}
		}()
	}

	// Send jobs to workers
	for i := range files {
		select {
		case <-ctx.Done():
			close(jobs)
			return nil, ctx.Err()
		case jobs <- i:
		}
	}
	close(jobs)

	// Wait for all workers to complete
	wg.Wait()

	// Check for context cancellation
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}

	// Filter out nil results
	validResults := make([]*FileResult, 0, len(results))
	for _, r := range results {
		if r != nil {
			validResults = append(validResults, r)
		}
	}

	if len(errors) > 0 {
		return validResults, fmt.Errorf("encountered %d errors during processing", len(errors))
	}

	return validResults, nil
}

// processFile processes a single file
func (s *FileScanner) processFile(ctx context.Context, path string, processor FileProcessor) (*FileResult, error) {
	// Parse the file
	file, err := parser.ParseFile(s.fset, path, nil, parser.ParseComments)
	if err != nil {
		return nil, fmt.Errorf("failed to parse file: %w", err)
	}

	// Process the file
	result, err := processor.Process(ctx, path, file, s.fset)
	if err != nil {
		return nil, fmt.Errorf("failed to process file: %w", err)
	}

	return result, nil
}

// shouldExclude checks if a path matches any exclude pattern
func (s *FileScanner) shouldExclude(path string) bool {
	for _, pattern := range s.config.ExcludePatterns {
		matched, err := filepath.Match(pattern, filepath.Base(path))
		if err == nil && matched {
			return true
		}
		// Also check full path
		if strings.Contains(path, pattern) {
			return true
		}
	}
	return false
}

// shouldInclude checks if a path matches any include pattern
func (s *FileScanner) shouldInclude(path string) bool {
	// If no include patterns specified, include all
	if len(s.config.IncludePatterns) == 0 {
		return true
	}

	for _, pattern := range s.config.IncludePatterns {
		matched, err := filepath.Match(pattern, filepath.Base(path))
		if err == nil && matched {
			return true
		}
		// Also check full path
		if strings.Contains(path, pattern) {
			return true
		}
	}
	return false
}

// FileProcessor processes a parsed Go file
type FileProcessor interface {
	Process(ctx context.Context, path string, file *ast.File, fset *token.FileSet) (*FileResult, error)
}

// ProgressTracker tracks scanning progress
type ProgressTracker interface {
	Update(current, total int)
	Complete()
}

// defaultProgressTracker is a no-op progress tracker
type defaultProgressTracker struct{}

func (t *defaultProgressTracker) Update(current, total int) {}
func (t *defaultProgressTracker) Complete()                 {}
