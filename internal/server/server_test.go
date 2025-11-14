package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/muratmirgun/socketeer/internal/config"
)

func init() {
	gin.SetMode(gin.TestMode)
}

func TestNew(t *testing.T) {
	cfg := config.DefaultConfig()
	srv := New(cfg)

	if srv == nil {
		t.Fatal("New() returned nil")
	}
	if srv.config != cfg {
		t.Error("Server config not set correctly")
	}
	if srv.specHandler == nil {
		t.Error("SpecHandler not initialized")
	}
}

func TestServerStartStop(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.Server.Port = 0 // Use random port
	cfg.Server.Host = "localhost"

	srv := New(cfg)
	srv.setupRouter()

	// Create a context with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	// Start server in goroutine
	errChan := make(chan error, 1)
	go func() {
		// We expect context cancellation, not an error
		if err := srv.Start(ctx); err != nil && err != context.Canceled {
			errChan <- err
		}
	}()

	// Give server time to start
	time.Sleep(100 * time.Millisecond)

	// Cancel context to stop server
	cancel()

	// Wait for server to stop or error
	select {
	case err := <-errChan:
		t.Fatalf("Server error: %v", err)
	case <-time.After(3 * time.Second):
		// Server stopped gracefully
	}
}

func TestHealthEndpoint(t *testing.T) {
	cfg := config.DefaultConfig()
	srv := New(cfg)
	srv.setupRouter()

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	srv.router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	if w.Header().Get("Content-Type") != "application/json; charset=utf-8" {
		t.Errorf("Expected JSON content type, got %s", w.Header().Get("Content-Type"))
	}
}

func TestCORSMiddleware(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.Server.EnableCORS = true
	srv := New(cfg)
	srv.setupRouter()

	tests := []struct {
		name           string
		method         string
		origin         string
		expectedStatus int
		checkHeaders   bool
	}{
		{
			name:           "OPTIONS request",
			method:         http.MethodOptions,
			origin:         "http://example.com",
			expectedStatus: http.StatusNoContent,
			checkHeaders:   true,
		},
		{
			name:           "GET request with origin",
			method:         http.MethodGet,
			origin:         "http://example.com",
			expectedStatus: http.StatusOK,
			checkHeaders:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			req := httptest.NewRequest(tt.method, "/health", nil)
			if tt.origin != "" {
				req.Header.Set("Origin", tt.origin)
			}

			srv.router.ServeHTTP(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, w.Code)
			}

			if tt.checkHeaders {
				if w.Header().Get("Access-Control-Allow-Origin") == "" {
					t.Error("CORS headers not set")
				}
			}
		})
	}
}

func TestCompressionMiddleware(t *testing.T) {
	cfg := config.DefaultConfig()
	srv := New(cfg)
	srv.setupRouter()

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	req.Header.Set("Accept-Encoding", "gzip")

	srv.router.ServeHTTP(w, req)

	if w.Header().Get("Content-Encoding") != "gzip" {
		t.Error("Gzip compression not applied")
	}
}

func TestPlaygroundEndpoints(t *testing.T) {
	tests := []struct {
		name             string
		enablePlayground bool
		path             string
		method           string
		expectedStatus   int
	}{
		{
			name:             "REST playground enabled",
			enablePlayground: true,
			path:             "/api/playground/rest",
			method:           http.MethodPost,
			expectedStatus:   http.StatusBadRequest, // Expects valid JSON body
		},
		{
			name:             "WS playground enabled",
			enablePlayground: true,
			path:             "/api/playground/ws",
			method:           http.MethodGet,
			expectedStatus:   http.StatusBadRequest, // Expects target URL parameter
		},
		{
			name:             "History endpoint enabled",
			enablePlayground: true,
			path:             "/api/playground/history",
			method:           http.MethodGet,
			expectedStatus:   http.StatusOK,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := config.DefaultConfig()
			cfg.Server.EnablePlayground = tt.enablePlayground
			srv := New(cfg)
			srv.setupRouter()

			w := httptest.NewRecorder()
			req := httptest.NewRequest(tt.method, tt.path, nil)
			srv.router.ServeHTTP(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, w.Code)
			}
		})
	}
}
