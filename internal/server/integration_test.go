package server

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/muratmirgun/socketeer/internal/config"
)

func TestMiddleware(t *testing.T) {
	opts := &MiddlewareOptions{
		RoutePrefix: "/socketeer",
		Config:      config.DefaultConfig(),
		EnableCORS:  true,
	}

	middleware := Middleware(opts)
	if middleware == nil {
		t.Fatal("Middleware() returned nil")
	}

	// Create test router
	router := gin.New()
	router.Use(middleware)
	router.GET("/test", func(c *gin.Context) {
		c.String(http.StatusOK, "test")
	})

	// Test that Socketeer routes are handled
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/socketeer/health", nil)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	// Test that non-Socketeer routes pass through
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/test", nil)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}
	if w.Body.String() != "test" {
		t.Error("Non-Socketeer route not handled correctly")
	}
}

func TestMiddlewareDefaultPrefix(t *testing.T) {
	opts := &MiddlewareOptions{
		Config: config.DefaultConfig(),
	}

	middleware := Middleware(opts)
	router := gin.New()
	router.Use(middleware)

	// Test default prefix
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/socketeer/health", nil)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200 with default prefix, got %d", w.Code)
	}
}

func TestRegisterRoutes(t *testing.T) {
	router := gin.New()
	opts := &MiddlewareOptions{
		RoutePrefix:       "/docs",
		Config:            config.DefaultConfig(),
		EnableCORS:        true,
		EnableCompression: true,
	}

	RegisterRoutes(router, opts)

	// Test health endpoint
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/docs/health", nil)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	// Test API endpoint
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/docs/api/spec", nil)
	router.ServeHTTP(w, req)

	// Should return 404 since no spec file exists, but route should be registered
	if w.Code != http.StatusNotFound && w.Code != http.StatusOK {
		t.Errorf("Expected status 404 or 200, got %d", w.Code)
	}
}

func TestRegisterRoutesWithPlayground(t *testing.T) {
	router := gin.New()
	cfg := config.DefaultConfig()
	cfg.Server.EnablePlayground = true

	opts := &MiddlewareOptions{
		RoutePrefix: "/api-docs",
		Config:      cfg,
	}

	RegisterRoutes(router, opts)

	// Test playground endpoint
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api-docs/api/playground/rest", nil)
	router.ServeHTTP(w, req)

	// Should return bad request since no body is provided
	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}
}

func TestRegisterRoutesWithoutPlayground(t *testing.T) {
	router := gin.New()
	cfg := config.DefaultConfig()
	cfg.Server.EnablePlayground = false

	opts := &MiddlewareOptions{
		RoutePrefix: "/api-docs",
		Config:      cfg,
	}

	RegisterRoutes(router, opts)

	// Test playground endpoint should not be registered
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api-docs/api/playground/rest", nil)
	router.ServeHTTP(w, req)

	// Should return 404 since playground is disabled
	if w.Code != http.StatusNotFound {
		t.Errorf("Expected status 404, got %d", w.Code)
	}
}
