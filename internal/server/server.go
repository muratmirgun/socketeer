package server

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/muratmirgun/socketeer/internal/config"
)

// Server represents the documentation server
type Server struct {
	router              *gin.Engine
	httpServer          *http.Server
	config              *config.Config
	specHandler         *SpecHandler
	playgroundHandler   *PlaygroundHandler
	wsPlaygroundHandler *WSPlaygroundHandler
	staticHandler       http.Handler
}

// New creates a new Server instance
func New(cfg *config.Config) *Server {
	return &Server{
		config:              cfg,
		specHandler:         NewSpecHandler(cfg),
		playgroundHandler:   NewPlaygroundHandler(),
		wsPlaygroundHandler: NewWSPlaygroundHandler(),
	}
}

// Start starts the HTTP server
func Start(ctx context.Context, cfg *config.Config) error {
	srv := New(cfg)
	return srv.Start(ctx)
}

// Start starts the server with the given context
func (s *Server) Start(ctx context.Context) error {
	// Setup router
	s.setupRouter()

	// Create HTTP server
	addr := fmt.Sprintf("%s:%d", s.config.Server.Host, s.config.Server.Port)
	s.httpServer = &http.Server{
		Addr:         addr,
		Handler:      s.router,
		ReadTimeout:  s.config.Server.ReadTimeout,
		WriteTimeout: s.config.Server.WriteTimeout,
	}

	// Start server in goroutine
	errChan := make(chan error, 1)
	go func() {
		var err error
		if s.config.Server.TLS != nil && s.config.Server.TLS.Enabled {
			err = s.httpServer.ListenAndServeTLS(
				s.config.Server.TLS.CertFile,
				s.config.Server.TLS.KeyFile,
			)
		} else {
			err = s.httpServer.ListenAndServe()
		}

		if err != nil && err != http.ErrServerClosed {
			errChan <- err
		}
	}()

	// Wait for context cancellation or error
	select {
	case <-ctx.Done():
		return s.Stop(context.Background())
	case err := <-errChan:
		return fmt.Errorf("server error: %w", err)
	}
}

// Stop gracefully stops the server
func (s *Server) Stop(ctx context.Context) error {
	if s.httpServer == nil {
		return nil
	}

	// Create shutdown context with timeout if not provided
	shutdownCtx := ctx
	if _, ok := ctx.Deadline(); !ok {
		var cancel context.CancelFunc
		shutdownCtx, cancel = context.WithTimeout(ctx, 10*time.Second)
		defer cancel()
	}

	return s.httpServer.Shutdown(shutdownCtx)
}

// setupRouter configures the Gin router with all routes and middleware
func (s *Server) setupRouter() {
	// Create router
	s.router = gin.New()

	// Add recovery middleware
	s.router.Use(gin.Recovery())

	// Add logger middleware in debug mode
	if gin.Mode() != gin.ReleaseMode {
		s.router.Use(gin.Logger())
	}

	// Add CORS middleware if enabled
	if s.config.Server.EnableCORS {
		s.router.Use(s.corsMiddleware())
	}

	// Add compression middleware
	s.router.Use(s.compressionMiddleware())

	// Setup routes
	s.setupRoutes()
}

// setupRoutes configures all server routes
func (s *Server) setupRoutes() {
	// Health check endpoint
	s.router.GET("/health", s.handleHealth)

	// API routes
	api := s.router.Group("/api")
	{
		// Spec endpoints
		api.GET("/spec", s.specHandler.HandleCombinedSpec)
		api.GET("/spec/openapi", s.specHandler.HandleOpenAPISpec)
		api.GET("/spec/websocket", s.specHandler.HandleWSSpec)

		// Playground endpoints (if enabled)
		if s.config.Server.EnablePlayground {
			// REST playground
			api.POST("/playground/rest", s.playgroundHandler.HandleRESTRequest)
			api.GET("/playground/history", s.playgroundHandler.HandleGetHistory)
			api.GET("/playground/history/:id", s.playgroundHandler.HandleGetHistoryEntry)
			api.DELETE("/playground/history", s.playgroundHandler.HandleClearHistory)

			// WebSocket playground
			api.GET("/playground/ws", s.wsPlaygroundHandler.HandleWSProxy)
			api.GET("/playground/ws/connections", s.wsPlaygroundHandler.HandleGetConnections)
			api.GET("/playground/ws/connections/:id", s.wsPlaygroundHandler.HandleGetConnection)
			api.DELETE("/playground/ws/connections/:id", s.wsPlaygroundHandler.HandleCloseConnection)
		}
	}

	// Static file serving
	if s.config.Server.StaticDir != "" {
		s.setupStaticRoutes()
	}
}

// handleHealth handles health check requests
func (s *Server) handleHealth(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "ok",
		"time":   time.Now().Format(time.RFC3339),
	})
}
