package server

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// setupStaticRoutes configures static file serving with caching
func (s *Server) setupStaticRoutes() {
	// Serve static files with caching headers
	s.router.GET("/static/*filepath", s.handleStaticFile)

	// Serve docs.html at root (new documentation UI)
	docsPath := filepath.Join(s.config.Server.StaticDir, "docs.html")
	if _, err := os.Stat(docsPath); err == nil {
		s.router.GET("/", func(c *gin.Context) {
			c.File(docsPath)
		})
	} else {
		// Fallback to index.html for backward compatibility
		indexPath := filepath.Join(s.config.Server.StaticDir, "index.html")
		if _, err := os.Stat(indexPath); err == nil {
			s.router.GET("/", func(c *gin.Context) {
				c.File(indexPath)
			})
		}
	}
}

// handleStaticFile serves static files with appropriate caching headers
func (s *Server) handleStaticFile(c *gin.Context) {
	// Get the requested file path
	requestPath := c.Param("filepath")
	filePath := filepath.Join(s.config.Server.StaticDir, requestPath)

	// Security check: prevent directory traversal
	cleanPath := filepath.Clean(filePath)
	if !strings.HasPrefix(cleanPath, filepath.Clean(s.config.Server.StaticDir)) {
		c.JSON(http.StatusForbidden, gin.H{
			"error": "Access denied",
		})
		return
	}

	// Check if file exists
	fileInfo, err := os.Stat(cleanPath)
	if err != nil {
		if os.IsNotExist(err) {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "File not found",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to access file",
		})
		return
	}

	// Don't serve directories
	if fileInfo.IsDir() {
		c.JSON(http.StatusForbidden, gin.H{
			"error": "Cannot serve directory",
		})
		return
	}

	// Set caching headers based on file type
	s.setCacheHeaders(c, cleanPath)

	// Serve the file
	c.File(cleanPath)
}

// setCacheHeaders sets appropriate cache headers based on file type
func (s *Server) setCacheHeaders(c *gin.Context, filePath string) {
	ext := strings.ToLower(filepath.Ext(filePath))

	// Determine cache duration based on file type
	var maxAge int
	switch ext {
	case ".html":
		// HTML files: short cache (5 minutes)
		maxAge = 300
	case ".css", ".js":
		// CSS and JS: medium cache (1 hour)
		maxAge = 3600
	case ".png", ".jpg", ".jpeg", ".gif", ".svg", ".ico", ".woff", ".woff2", ".ttf", ".eot":
		// Images and fonts: long cache (1 day)
		maxAge = 86400
	case ".yaml", ".yml", ".json":
		// Spec files: short cache (1 minute)
		maxAge = 60
	default:
		// Default: medium cache (10 minutes)
		maxAge = 600
	}

	// Set cache control headers
	c.Header("Cache-Control", formatCacheControl(maxAge))
	c.Header("Vary", "Accept-Encoding")

	// Set ETag based on file modification time
	fileInfo, err := os.Stat(filePath)
	if err == nil {
		etag := generateETag(fileInfo)
		c.Header("ETag", etag)

		// Check If-None-Match header
		if match := c.GetHeader("If-None-Match"); match == etag {
			c.Status(http.StatusNotModified)
			c.Abort()
		}
	}
}

// formatCacheControl formats cache control header value
func formatCacheControl(maxAge int) string {
	if maxAge <= 0 {
		return "no-cache, no-store, must-revalidate"
	}
	return "public, max-age=" + intToString(maxAge)
}

// generateETag generates an ETag from file info
func generateETag(info os.FileInfo) string {
	modTime := info.ModTime().Unix()
	size := info.Size()
	return "\"" + int64ToString(modTime) + "-" + int64ToString(size) + "\""
}

// intToString converts int to string
func intToString(n int) string {
	if n == 0 {
		return "0"
	}

	negative := n < 0
	if negative {
		n = -n
	}

	var buf [20]byte
	i := len(buf) - 1
	for n > 0 {
		buf[i] = byte('0' + n%10)
		n /= 10
		i--
	}

	if negative {
		buf[i] = '-'
		i--
	}

	return string(buf[i+1:])
}

// int64ToString converts int64 to string
func int64ToString(n int64) string {
	if n == 0 {
		return "0"
	}

	negative := n < 0
	if negative {
		n = -n
	}

	var buf [20]byte
	i := len(buf) - 1
	for n > 0 {
		buf[i] = byte('0' + n%10)
		n /= 10
		i--
	}

	if negative {
		buf[i] = '-'
		i--
	}

	return string(buf[i+1:])
}

// GetModTime returns the modification time formatted for HTTP headers
func getModTime(info os.FileInfo) string {
	return info.ModTime().UTC().Format(time.RFC1123)
}
