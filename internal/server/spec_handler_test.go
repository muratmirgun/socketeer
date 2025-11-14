package server

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/muratmirgun/socketeer/internal/config"
)

func TestSpecHandler_HandleCombinedSpec(t *testing.T) {
	// Create temp directory for test files
	tmpDir := t.TempDir()

	// Create test spec file
	openapiFile := filepath.Join(tmpDir, "openapi.yaml")
	testContent := []byte("openapi: 3.0.0\ninfo:\n  title: Test API\n  version: 1.0.0\n")
	if err := os.WriteFile(openapiFile, testContent, 0644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	cfg := config.DefaultConfig()
	cfg.Output.Directory = tmpDir
	cfg.Output.OpenAPIFile = "openapi.yaml"

	handler := NewSpecHandler(cfg)
	router := gin.New()
	router.GET("/api/spec", handler.HandleCombinedSpec)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/spec", nil)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	if w.Body.String() != string(testContent) {
		t.Error("Response body doesn't match expected content")
	}
}

func TestSpecHandler_HandleOpenAPISpec(t *testing.T) {
	tmpDir := t.TempDir()

	openapiFile := filepath.Join(tmpDir, "openapi.yaml")
	testContent := []byte("openapi: 3.0.0\n")
	if err := os.WriteFile(openapiFile, testContent, 0644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	cfg := config.DefaultConfig()
	cfg.Output.Directory = tmpDir
	cfg.Output.OpenAPIFile = "openapi.yaml"

	handler := NewSpecHandler(cfg)
	router := gin.New()
	router.GET("/api/spec/openapi", handler.HandleOpenAPISpec)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/spec/openapi", nil)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}
}

func TestSpecHandler_HandleWSSpec(t *testing.T) {
	tmpDir := t.TempDir()

	wsFile := filepath.Join(tmpDir, "wsapi.yaml")
	testContent := []byte("websocket: 1.0.0\n")
	if err := os.WriteFile(wsFile, testContent, 0644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	cfg := config.DefaultConfig()
	cfg.Output.Directory = tmpDir
	cfg.Output.WSSpecFile = "wsapi.yaml"

	handler := NewSpecHandler(cfg)
	router := gin.New()
	router.GET("/api/spec/websocket", handler.HandleWSSpec)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/spec/websocket", nil)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}
}

func TestSpecHandler_NotFound(t *testing.T) {
	tmpDir := t.TempDir()

	cfg := config.DefaultConfig()
	cfg.Output.Directory = tmpDir
	cfg.Output.OpenAPIFile = "nonexistent.yaml"

	handler := NewSpecHandler(cfg)
	router := gin.New()
	router.GET("/api/spec/openapi", handler.HandleOpenAPISpec)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/spec/openapi", nil)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("Expected status 404, got %d", w.Code)
	}
}

func TestSpecHandler_ContentNegotiation(t *testing.T) {
	tmpDir := t.TempDir()

	yamlFile := filepath.Join(tmpDir, "spec.yaml")
	testContent := []byte("test: content\n")
	if err := os.WriteFile(yamlFile, testContent, 0644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	cfg := config.DefaultConfig()
	cfg.Output.Directory = tmpDir
	cfg.Output.OpenAPIFile = "spec.yaml"

	handler := NewSpecHandler(cfg)
	router := gin.New()
	router.GET("/api/spec/openapi", handler.HandleOpenAPISpec)

	tests := []struct {
		name                string
		acceptHeader        string
		expectedContentType string
	}{
		{
			name:                "YAML accept header",
			acceptHeader:        "application/yaml",
			expectedContentType: "application/yaml",
		},
		{
			name:                "JSON accept header",
			acceptHeader:        "application/json",
			expectedContentType: "application/json",
		},
		{
			name:                "No accept header",
			acceptHeader:        "",
			expectedContentType: "application/yaml",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "/api/spec/openapi", nil)
			if tt.acceptHeader != "" {
				req.Header.Set("Accept", tt.acceptHeader)
			}
			router.ServeHTTP(w, req)

			if w.Code != http.StatusOK {
				t.Errorf("Expected status 200, got %d", w.Code)
			}

			contentType := w.Header().Get("Content-Type")
			if contentType != tt.expectedContentType {
				t.Errorf("Expected content type %s, got %s", tt.expectedContentType, contentType)
			}
		})
	}
}
