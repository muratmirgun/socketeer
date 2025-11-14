package server

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/muratmirgun/socketeer/internal/config"
)

func TestStaticFileServing(t *testing.T) {
	tmpDir := t.TempDir()

	// Create test files
	testFile := filepath.Join(tmpDir, "test.html")
	testContent := []byte("<html><body>Test</body></html>")
	if err := os.WriteFile(testFile, testContent, 0644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	cfg := config.DefaultConfig()
	cfg.Server.StaticDir = tmpDir
	srv := New(cfg)
	srv.setupRouter()

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/static/test.html", nil)
	srv.router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	if w.Body.String() != string(testContent) {
		t.Error("Response body doesn't match expected content")
	}
}

func TestStaticFileNotFound(t *testing.T) {
	tmpDir := t.TempDir()

	cfg := config.DefaultConfig()
	cfg.Server.StaticDir = tmpDir
	srv := New(cfg)
	srv.setupRouter()

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/static/nonexistent.html", nil)
	srv.router.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("Expected status 404, got %d", w.Code)
	}
}

func TestStaticDirectoryTraversal(t *testing.T) {
	tmpDir := t.TempDir()

	cfg := config.DefaultConfig()
	cfg.Server.StaticDir = tmpDir
	srv := New(cfg)
	srv.setupRouter()

	// Try to access parent directory
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/static/../../../etc/passwd", nil)
	srv.router.ServeHTTP(w, req)

	if w.Code != http.StatusForbidden {
		t.Errorf("Expected status 403, got %d", w.Code)
	}
}

func TestCacheHeaders(t *testing.T) {
	tmpDir := t.TempDir()

	tests := []struct {
		name     string
		filename string
		content  []byte
	}{
		{
			name:     "HTML file",
			filename: "page.html",
			content:  []byte("<html></html>"),
		},
		{
			name:     "CSS file",
			filename: "style.css",
			content:  []byte("body { margin: 0; }"),
		},
		{
			name:     "JS file",
			filename: "app.js",
			content:  []byte("console.log('test');"),
		},
		{
			name:     "Image file",
			filename: "logo.png",
			content:  []byte("fake png data"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			testFile := filepath.Join(tmpDir, tt.filename)
			if err := os.WriteFile(testFile, tt.content, 0644); err != nil {
				t.Fatalf("Failed to create test file: %v", err)
			}

			cfg := config.DefaultConfig()
			cfg.Server.StaticDir = tmpDir
			srv := New(cfg)
			srv.setupRouter()

			w := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "/static/"+tt.filename, nil)
			srv.router.ServeHTTP(w, req)

			if w.Code != http.StatusOK {
				t.Errorf("Expected status 200, got %d", w.Code)
			}

			// Check cache headers are set
			cacheControl := w.Header().Get("Cache-Control")
			if cacheControl == "" {
				t.Error("Cache-Control header not set")
			}

			etag := w.Header().Get("ETag")
			if etag == "" {
				t.Error("ETag header not set")
			}
		})
	}
}

func TestIntToString(t *testing.T) {
	tests := []struct {
		input    int
		expected string
	}{
		{0, "0"},
		{1, "1"},
		{123, "123"},
		{-1, "-1"},
		{-123, "-123"},
	}

	for _, tt := range tests {
		result := intToString(tt.input)
		if result != tt.expected {
			t.Errorf("intToString(%d) = %s, expected %s", tt.input, result, tt.expected)
		}
	}
}

func TestInt64ToString(t *testing.T) {
	tests := []struct {
		input    int64
		expected string
	}{
		{0, "0"},
		{1, "1"},
		{123456789, "123456789"},
		{-1, "-1"},
		{-123456789, "-123456789"},
	}

	for _, tt := range tests {
		result := int64ToString(tt.input)
		if result != tt.expected {
			t.Errorf("int64ToString(%d) = %s, expected %s", tt.input, result, tt.expected)
		}
	}
}

func TestThemeFilesServing(t *testing.T) {
	tmpDir := t.TempDir()

	// Create theme-related test files
	cssDir := filepath.Join(tmpDir, "css")
	jsDir := filepath.Join(tmpDir, "js")

	if err := os.MkdirAll(cssDir, 0755); err != nil {
		t.Fatalf("Failed to create css directory: %v", err)
	}
	if err := os.MkdirAll(jsDir, 0755); err != nil {
		t.Fatalf("Failed to create js directory: %v", err)
	}

	// Create styles.css with theme variables
	stylesContent := []byte(`:root {
		--color-bg: #f8fafc;
		--color-fg: #1e293b;
	}
	[data-theme="dark"] {
		--color-bg: #0f172a;
		--color-fg: #f1f5f9;
	}`)
	if err := os.WriteFile(filepath.Join(cssDir, "styles.css"), stylesContent, 0644); err != nil {
		t.Fatalf("Failed to create styles.css: %v", err)
	}

	// Create theme.js
	themeContent := []byte(`window.ThemeManager = { toggle: function() {} };`)
	if err := os.WriteFile(filepath.Join(jsDir, "theme.js"), themeContent, 0644); err != nil {
		t.Fatalf("Failed to create theme.js: %v", err)
	}

	cfg := config.DefaultConfig()
	cfg.Server.StaticDir = tmpDir
	srv := New(cfg)
	srv.setupRouter()

	tests := []struct {
		name     string
		path     string
		wantCode int
	}{
		{
			name:     "CSS file with theme variables",
			path:     "/static/css/styles.css",
			wantCode: http.StatusOK,
		},
		{
			name:     "Theme JavaScript file",
			path:     "/static/js/theme.js",
			wantCode: http.StatusOK,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, tt.path, nil)
			srv.router.ServeHTTP(w, req)

			if w.Code != tt.wantCode {
				t.Errorf("Expected status %d, got %d", tt.wantCode, w.Code)
			}

			if w.Code == http.StatusOK && w.Body.Len() == 0 {
				t.Error("Expected non-empty response body")
			}
		})
	}
}
