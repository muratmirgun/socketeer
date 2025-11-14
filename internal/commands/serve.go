package commands

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/muratmirgun/socketeer/internal/config"
	"github.com/spf13/cobra"
)

var (
	serveDir        string
	servePort       int
	serveHost       string
	serveSpecPath   string
	serveCORS       bool
	servePlayground bool
)

var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Start documentation server with playground",
	Long:  `Starts an HTTP server to serve API documentation and interactive playground.`,
	Example: `  socketeer serve
  socketeer serve --port 3000
  socketeer serve --dir ./docs --cors
  socketeer serve --no-playground`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return runServe(cmd, args)
	},
}

func runServe(cmd *cobra.Command, args []string) error {
	// Load configuration
	mgr := config.NewManager()
	flags := buildServeFlags()
	cfg, err := mgr.Load(flags)
	if err != nil {
		return fmt.Errorf("failed to load configuration: %w", err)
	}

	// Set Gin mode
	if os.Getenv("DEBUG") != "true" {
		gin.SetMode(gin.ReleaseMode)
	}

	// Create router
	router := gin.Default()

	// Setup CORS if enabled
	if cfg.Server.EnableCORS {
		router.Use(corsMiddleware())
	}

	// Setup routes
	setupRoutes(router, cfg)

	// Create server
	addr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)
	srv := &http.Server{
		Addr:         addr,
		Handler:      router,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
	}

	// Start server in goroutine
	go func() {
		fmt.Printf("🚀 Socketeer server starting...\n")
		fmt.Printf("📁 Serving files from: %s\n", cfg.Server.StaticDir)
		if cfg.Server.SpecPath != "" {
			fmt.Printf("📄 Spec file: %s\n", cfg.Server.SpecPath)
		}
		fmt.Printf("🌐 Server running at: http://%s\n", addr)
		if cfg.Server.EnablePlayground {
			fmt.Printf("🎮 Playground enabled\n")
		}
		fmt.Printf("\n✨ Press Ctrl+C to stop\n\n")

		var err error
		if cfg.Server.TLS != nil && cfg.Server.TLS.Enabled {
			fmt.Printf("🔒 TLS enabled\n")
			err = srv.ListenAndServeTLS(cfg.Server.TLS.CertFile, cfg.Server.TLS.KeyFile)
		} else {
			err = srv.ListenAndServe()
		}

		if err != nil && err != http.ErrServerClosed {
			fmt.Printf("❌ Server error: %v\n", err)
			os.Exit(1)
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	fmt.Println("\n🛑 Shutting down server...")

	// Graceful shutdown with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		return fmt.Errorf("server forced to shutdown: %w", err)
	}

	fmt.Println("✅ Server stopped gracefully")
	return nil
}

func setupRoutes(router *gin.Engine, cfg *config.Config) {
	// API routes
	api := router.Group("/api")
	{
		// Spec endpoints
		api.GET("/spec", func(c *gin.Context) {
			serveSpec(c, cfg)
		})
		api.GET("/spec/openapi", func(c *gin.Context) {
			serveOpenAPISpec(c, cfg)
		})
		api.GET("/spec/websocket", func(c *gin.Context) {
			serveWSSpec(c, cfg)
		})

		// Playground endpoints (if enabled)
		if cfg.Server.EnablePlayground {
			api.POST("/playground/rest", handleRESTPlayground)
			api.GET("/playground/ws", handleWSPlayground)
		}
	}

	// Static files
	if cfg.Server.StaticDir != "" {
		router.Static("/static", cfg.Server.StaticDir)
		router.StaticFile("/", filepath.Join(cfg.Server.StaticDir, "index.html"))
	}

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
			"time":   time.Now().Format(time.RFC3339),
		})
	})
}

func serveSpec(c *gin.Context, cfg *config.Config) {
	// Serve combined spec or redirect to specific spec
	if cfg.Server.SpecPath != "" {
		c.File(cfg.Server.SpecPath)
		return
	}

	// Try to serve OpenAPI spec by default
	openapiPath := filepath.Join(cfg.Output.Directory, cfg.Output.OpenAPIFile)
	if _, err := os.Stat(openapiPath); err == nil {
		c.File(openapiPath)
		return
	}

	// Try WebSocket spec
	wsPath := filepath.Join(cfg.Output.Directory, cfg.Output.WSSpecFile)
	if _, err := os.Stat(wsPath); err == nil {
		c.File(wsPath)
		return
	}

	c.JSON(http.StatusNotFound, gin.H{
		"error": "No specification file found",
	})
}

func serveOpenAPISpec(c *gin.Context, cfg *config.Config) {
	specPath := filepath.Join(cfg.Output.Directory, cfg.Output.OpenAPIFile)
	if _, err := os.Stat(specPath); err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "OpenAPI specification not found",
		})
		return
	}
	c.File(specPath)
}

func serveWSSpec(c *gin.Context, cfg *config.Config) {
	specPath := filepath.Join(cfg.Output.Directory, cfg.Output.WSSpecFile)
	if _, err := os.Stat(specPath); err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "WebSocket specification not found",
		})
		return
	}
	c.File(specPath)
}

func handleRESTPlayground(c *gin.Context) {
	// Placeholder for REST playground handler
	c.JSON(http.StatusNotImplemented, gin.H{
		"error": "REST playground not yet implemented",
	})
}

func handleWSPlayground(c *gin.Context) {
	// Placeholder for WebSocket playground handler
	c.JSON(http.StatusNotImplemented, gin.H{
		"error": "WebSocket playground not yet implemented",
	})
}

func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE, PATCH")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}

func buildServeFlags() *config.FlagConfig {
	flags := config.NewFlagConfig()

	if serveDir != "" {
		flags.Server.StaticDir = &serveDir
	}
	if servePort > 0 {
		flags.Server.Port = &servePort
	}
	if serveHost != "" {
		flags.Server.Host = &serveHost
	}
	if serveSpecPath != "" {
		flags.Server.SpecPath = &serveSpecPath
	}
	flags.Server.EnableCORS = &serveCORS
	flags.Server.EnablePlayground = &servePlayground

	return flags
}

func init() {
	serveCmd.Flags().StringVar(&serveDir, "dir", "", "Directory to serve static files from")
	serveCmd.Flags().IntVar(&servePort, "port", 0, "Port to listen on")
	serveCmd.Flags().StringVar(&serveHost, "host", "", "Host to bind to")
	serveCmd.Flags().StringVar(&serveSpecPath, "spec", "", "Path to specification file")
	serveCmd.Flags().BoolVar(&serveCORS, "cors", true, "Enable CORS")
	serveCmd.Flags().BoolVar(&servePlayground, "playground", true, "Enable playground")

	rootCmd.AddCommand(serveCmd)
}
