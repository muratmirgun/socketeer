package server

import (
	"net/http"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"
	"github.com/muratmirgun/socketeer/internal/config"
)

// SpecHandler handles specification serving endpoints
type SpecHandler struct {
	config *config.Config
}

// NewSpecHandler creates a new SpecHandler
func NewSpecHandler(cfg *config.Config) *SpecHandler {
	return &SpecHandler{
		config: cfg,
	}
}

// HandleCombinedSpec serves the combined specification or redirects to a specific spec
func (h *SpecHandler) HandleCombinedSpec(c *gin.Context) {
	// If a specific spec path is configured, serve it
	if h.config.Server.SpecPath != "" {
		h.serveFile(c, h.config.Server.SpecPath)
		return
	}

	// Try to serve OpenAPI spec by default
	openapiPath := filepath.Join(h.config.Output.Directory, h.config.Output.OpenAPIFile)
	if _, err := os.Stat(openapiPath); err == nil {
		h.serveFile(c, openapiPath)
		return
	}

	// Try WebSocket spec
	wsPath := filepath.Join(h.config.Output.Directory, h.config.Output.WSSpecFile)
	if _, err := os.Stat(wsPath); err == nil {
		h.serveFile(c, wsPath)
		return
	}

	c.JSON(http.StatusNotFound, gin.H{
		"error": "No specification file found",
	})
}

// HandleOpenAPISpec serves the OpenAPI specification
func (h *SpecHandler) HandleOpenAPISpec(c *gin.Context) {
	specPath := filepath.Join(h.config.Output.Directory, h.config.Output.OpenAPIFile)
	if _, err := os.Stat(specPath); err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "OpenAPI specification not found",
		})
		return
	}
	h.serveFile(c, specPath)
}

// HandleWSSpec serves the WebSocket specification
func (h *SpecHandler) HandleWSSpec(c *gin.Context) {
	specPath := filepath.Join(h.config.Output.Directory, h.config.Output.WSSpecFile)
	if _, err := os.Stat(specPath); err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "WebSocket specification not found",
		})
		return
	}
	h.serveFile(c, specPath)
}

// serveFile serves a file with content negotiation for YAML/JSON
func (h *SpecHandler) serveFile(c *gin.Context, path string) {
	// Read file content
	data, err := os.ReadFile(path)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to read specification file",
		})
		return
	}

	// Determine content type based on file extension and Accept header
	ext := filepath.Ext(path)
	accept := c.GetHeader("Accept")

	// Content negotiation
	var contentType string
	switch {
	case accept == "application/json" || ext == ".json":
		contentType = "application/json"
	case accept == "application/yaml" || accept == "text/yaml" || ext == ".yaml" || ext == ".yml":
		contentType = "application/yaml"
	default:
		// Default to YAML for spec files
		contentType = "application/yaml"
	}

	c.Data(http.StatusOK, contentType, data)
}
