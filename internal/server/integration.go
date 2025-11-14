package server

import (
	"github.com/gin-gonic/gin"
	"github.com/muratmirgun/socketeer/internal/config"
)

// MiddlewareOptions configures the Socketeer middleware
type MiddlewareOptions struct {
	// RoutePrefix is the prefix for all Socketeer routes (default: "/socketeer")
	RoutePrefix string

	// Config is the Socketeer configuration
	Config *config.Config

	// EnableCORS enables CORS middleware
	EnableCORS bool

	// EnableCompression enables gzip compression
	EnableCompression bool
}

// Middleware returns a Gin middleware for embedding Socketeer in existing apps
func Middleware(opts *MiddlewareOptions) gin.HandlerFunc {
	// Set defaults
	if opts.RoutePrefix == "" {
		opts.RoutePrefix = "/socketeer"
	}
	if opts.Config == nil {
		opts.Config = config.DefaultConfig()
	}

	// Create server instance
	srv := New(opts.Config)
	srv.setupRouter()

	return func(c *gin.Context) {
		// Only handle requests with the configured prefix
		if len(c.Request.URL.Path) >= len(opts.RoutePrefix) &&
			c.Request.URL.Path[:len(opts.RoutePrefix)] == opts.RoutePrefix {

			// Strip prefix and handle request
			c.Request.URL.Path = c.Request.URL.Path[len(opts.RoutePrefix):]
			if c.Request.URL.Path == "" {
				c.Request.URL.Path = "/"
			}

			srv.router.HandleContext(c)
			c.Abort()
			return
		}

		c.Next()
	}
}

// RegisterRoutes registers Socketeer routes on an existing Gin router
func RegisterRoutes(router *gin.Engine, opts *MiddlewareOptions) {
	// Set defaults
	if opts.RoutePrefix == "" {
		opts.RoutePrefix = "/socketeer"
	}
	if opts.Config == nil {
		opts.Config = config.DefaultConfig()
	}

	// Create server instance
	srv := New(opts.Config)

	// Create route group
	group := router.Group(opts.RoutePrefix)

	// Apply middleware
	if opts.EnableCORS {
		group.Use(srv.corsMiddleware())
	}
	if opts.EnableCompression {
		group.Use(srv.compressionMiddleware())
	}

	// Register routes
	registerServerRoutes(group, srv)
}

// registerServerRoutes registers all server routes on a route group
func registerServerRoutes(group *gin.RouterGroup, srv *Server) {
	// Health check
	group.GET("/health", srv.handleHealth)

	// API routes
	api := group.Group("/api")
	{
		// Spec endpoints
		api.GET("/spec", srv.specHandler.HandleCombinedSpec)
		api.GET("/spec/openapi", srv.specHandler.HandleOpenAPISpec)
		api.GET("/spec/websocket", srv.specHandler.HandleWSSpec)

		// Playground endpoints (if enabled)
		if srv.config.Server.EnablePlayground {
			// REST playground
			api.POST("/playground/rest", srv.playgroundHandler.HandleRESTRequest)
			api.GET("/playground/history", srv.playgroundHandler.HandleGetHistory)
			api.GET("/playground/history/:id", srv.playgroundHandler.HandleGetHistoryEntry)
			api.DELETE("/playground/history", srv.playgroundHandler.HandleClearHistory)

			// WebSocket playground
			api.GET("/playground/ws", srv.wsPlaygroundHandler.HandleWSProxy)
			api.GET("/playground/ws/connections", srv.wsPlaygroundHandler.HandleGetConnections)
			api.GET("/playground/ws/connections/:id", srv.wsPlaygroundHandler.HandleGetConnection)
			api.DELETE("/playground/ws/connections/:id", srv.wsPlaygroundHandler.HandleCloseConnection)
		}
	}

	// Static files
	if srv.config.Server.StaticDir != "" {
		group.GET("/static/*filepath", srv.handleStaticFile)
		group.GET("/", func(c *gin.Context) {
			srv.handleStaticFile(c)
		})
	}
}
