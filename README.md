<p align="center">
  <img src="https://github.com/muratmirgun/socketeer/blob/main/internal/templates/logo.png" alt="Socketeer Logo" width="180" />
</p>

# Socketeer

**Modern API Documentation & Testing Tool for REST and WebSocket APIs**

[![Go Version](https://img.shields.io/badge/Go-1.21+-blue.svg)](https://golang.org)
[![License](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)
[![Go Report Card](https://goreportcard.com/badge/github.com/muratmirgun/socketeer)](https://goreportcard.com/report/github.com/muratmirgun/socketeer)
[![Release](https://img.shields.io/github/v/release/muratmirgun/socketeer)](https://github.com/muratmirgun/socketeer/releases)

<p align="center">
  <img src="https://github.com/muratmirgun/socketeer/blob/main/banner.png" alt="Socketeer UI Showcase" width="100%" />
  <br/>
  <em>Modern, interactive API documentation and playground for REST and WebSocket APIs</em>
</p>

Socketeer is a comprehensive API documentation and testing tool that supports both REST and WebSocket APIs. It parses code annotations in your Go projects and generates OpenAPI 3.0 specifications for REST endpoints and custom WebSocket specifications, all visualized in a beautiful, interactive web interface with built-in testing playgrounds.

---

## 📑 Table of Contents

- [Features](#-features)
- [Installation](#-installation)
- [Quick Start](#-quick-start)
- [CLI Commands](#-cli-commands)
- [Configuration](#️-configuration)
- [Annotation Reference](#-annotation-reference)
- [Available Annotations](#️-available-annotations)
- [Advanced Usage](#-advanced-usage)
  - [Authentication and Security](#authentication-and-security)
  - [Gin Middleware Integration](#gin-middleware-integration)
  - [Complex Type Resolution](#complex-type-resolution)
- [Examples](#-examples)
- [Development](#-development)
- [How It Works](#-how-it-works)
- [Migration Guide](#-migration-guide)
- [Contributing](#-contributing)
- [License](#-license)

---

## 🚀 Features

### REST API Support
- **Full OpenAPI 3.0 generation** - Generate standards-compliant OpenAPI specifications
- **Comprehensive HTTP method support** - GET, POST, PUT, PATCH, DELETE, HEAD, OPTIONS
- **Complete parameter handling** - Path, query, header, and cookie parameters
- **Request/response schemas** - Automatic schema generation from Go structs
- **Multiple authentication schemes** - Bearer, Basic, API Key, OAuth2
- **Interactive REST playground** - Test endpoints directly from the documentation

### WebSocket API Support
- **WebSocket endpoint documentation** - Full lifecycle and message flow documentation
- **Bidirectional message flows** - Document client-to-server and server-to-client messages
- **Connection lifecycle events** - OnConnect, OnDisconnect, OnError handlers
- **Subprotocol support** - Document WebSocket subprotocol negotiation
- **Live WebSocket playground** - Test connections and messages in real-time
- **Multi-connection testing** - Test multiple concurrent WebSocket connections

### Developer Experience
- **Code annotation-based** - Document APIs directly in your Go code
- **Automatic type resolution** - Complex Go types automatically converted to JSON schemas
- **Validation and error reporting** - Clear error messages with file locations
- **Flexible configuration** - Configure via CLI flags, environment variables, or YAML files
- **High performance** - Concurrent parsing with configurable worker pools
- **Extensive test coverage** - >80% test coverage for reliability

### Documentation & UI
- **Modern, responsive interface** - Beautiful UI with dark/light theme support
- **No build step required** - Serve documentation instantly
- **Syntax highlighting** - JSON and YAML syntax highlighting
- **Search and filtering** - Quickly find endpoints and messages
- **Request history** - Track and replay previous requests
- **Gin middleware integration** - Embed documentation in your existing Gin applications

---

## 📦 Installation

### From GitHub Releases

Download the latest release for your platform from [GitHub Releases](https://github.com/muratmirgun/socketeer/releases).

### Using Go

```sh
go install github.com/muratmirgun/socketeer@latest
```

---

## 🏃‍♂️ Quick Start

### REST API Example

```go
package main

import "github.com/gin-gonic/gin"

// @title My REST API
// @version 1.0.0
// @description A sample REST API with Socketeer documentation

// User represents a user in the system
type User struct {
    ID    string `json:"id" example:"user_123"`
    Name  string `json:"name" example:"John Doe"`
    Email string `json:"email" example:"john@example.com"`
}

// @GET /api/users/{id}
// @Summary Get user by ID
// @Description Retrieve a user by their unique identifier
// @Tags users
// @PathParam id string required "User ID"
// @Response 200 User "Success"
// @Response 404 {"error": "string"} "User not found"
// @Security BearerAuth
func GetUser(c *gin.Context) {
    // Implementation
}

// @POST /api/users
// @Summary Create a new user
// @Description Create a new user account
// @Tags users
// @Body User
// @Response 201 User "Created"
// @Response 400 {"error": "string"} "Invalid input"
// @Security BearerAuth
func CreateUser(c *gin.Context) {
    // Implementation
}
```

### WebSocket API Example

```go
// @WebSocket ChatSocket
// @Group Chat
// @URL ws://localhost:8080/ws/chat
// @Description Real-time chat functionality
// @Tags chat, messaging
// @ConnectionParam token header string required "JWT authentication token"

// @Message sendMessage
// @Send
// @Description Send a chat message
// @Payload ChatMessage
// @Tags chat

// @Message messageReceived
// @Receive
// @Description Receive a chat message from another user
// @Payload ChatMessage
// @Tags chat

// @OnConnect
// @Description User connected to chat
// @Payload {"user_id": "string", "timestamp": "string"}

// @OnDisconnect
// @Description User disconnected from chat
// @Payload {"user_id": "string", "reason": "string"}

type ChatMessage struct {
    UserID    string `json:"user_id" example:"user_123"`
    Message   string `json:"message" example:"Hello, World!"`
    Timestamp string `json:"timestamp" example:"2024-01-15T10:30:00Z"`
}

func ChatSocketHandler(c *gin.Context) {
    // WebSocket handler implementation
}
```

### Generate and Serve Documentation

```sh
# Install socketeer
go install github.com/muratmirgun/socketeer@latest

# Navigate to your Go project
cd your-go-project

# Initialize socketeer configuration
socketeer init

# Generate OpenAPI and WebSocket specifications
socketeer generate --src ./ --out ./docs

# Serve the interactive documentation
socketeer serve --dir ./docs

# Open http://localhost:8080 in your browser
```

---

## 📋 CLI Commands

### `socketeer init`
Initialize a new socketeer project with default configuration.

```sh
socketeer init

# Creates:
# - .socketeer.yaml (configuration file)
# - docs/ directory (for generated specifications)
```

### `socketeer generate`
Generate OpenAPI and WebSocket specifications from Go source annotations.

```sh
# Basic usage
socketeer generate

# With custom source and output
socketeer generate --src ./internal --out ./docs

# Generate only OpenAPI spec
socketeer generate --format openapi

# Generate only WebSocket spec
socketeer generate --format websocket

# Available flags:
#   --src string      Source directory to scan (default "./")
#   --out string      Output directory (default "./docs")
#   --format string   Output format: openapi, websocket, both (default "both")
#   --config string   Config file path (default ".socketeer.yaml")
```

### `socketeer validate`
Validate annotations and specifications without generating files.

```sh
# Validate annotations in source code
socketeer validate --src ./internal

# Validate existing specification files
socketeer validate --spec ./docs/openapi.yaml

# Available flags:
#   --src string    Source directory to validate
#   --spec string   Specification file to validate
#   --json          Output errors in JSON format
```

### `socketeer serve`
Serve interactive documentation and playground.

```sh
# Basic usage
socketeer serve

# With custom directory and port
socketeer serve --dir ./docs --port 3000

# Available flags:
#   --dir string    Directory containing specifications (default "./docs")
#   --port int      Port to serve on (default 8080)
#   --host string   Host to bind to (default "localhost")
#   --cors          Enable CORS (default false)

# Environment variables:
#   SOCKETEER_PORT  Port to serve on
#   SOCKETEER_HOST  Host to bind to
```

### `socketeer fmt`
Format and fix annotation comments in Go source files.

```sh
# Format annotations in current directory
socketeer fmt

# Dry run (show changes without applying)
socketeer fmt --dry-run

# Format specific directory
socketeer fmt --src ./internal

# Available flags:
#   --src string    Source directory (default "./")
#   --dry-run       Show changes without applying
```

### `socketeer config`
Manage socketeer configuration.

```sh
# Show current configuration
socketeer config show

# Validate configuration file
socketeer config validate

# Generate default configuration
socketeer config init

# Available flags:
#   --config string   Config file path (default ".socketeer.yaml")
```

### `socketeer version`
Show socketeer version information.

```sh
socketeer version
```

---

## 📝 Annotation Reference

### API Info Annotations

Add these annotations above your `main` function or at the top of your main Go file:

```go
// @title My API Documentation
// @version 1.0.0
// @description Comprehensive REST and WebSocket API documentation
// @contact.name Your Name
// @contact.email your.email@example.com
// @contact.url https://yourwebsite.com
// @license.name MIT
// @license.url https://opensource.org/licenses/MIT
// @host localhost:8080
// @basePath /api/v1
func main() {
    // ...
}
```

### REST API Annotations

Document REST endpoints with comprehensive annotations:

```go
// @GET /api/users/{id}
// @Summary Get user by ID
// @Description Retrieve detailed information about a specific user
// @Tags users
// @PathParam id string required "User unique identifier"
// @QueryParam include string optional "Related resources to include (e.g., 'posts,comments')"
// @HeaderParam Authorization string required "Bearer token for authentication"
// @Response 200 User "Successfully retrieved user"
// @Response 404 ErrorResponse "User not found"
// @Response 401 ErrorResponse "Unauthorized"
// @Security BearerAuth
// @Deprecated
func GetUser(c *gin.Context) {
    // Handler implementation
}

// @POST /api/users
// @Summary Create new user
// @Description Create a new user account with the provided information
// @Tags users
// @Body CreateUserRequest
// @Response 201 User "User created successfully"
// @Response 400 ErrorResponse "Invalid request body"
// @Response 409 ErrorResponse "User already exists"
// @Security BearerAuth
func CreateUser(c *gin.Context) {
    // Handler implementation
}

// @PUT /api/users/{id}
// @Summary Update user
// @Description Update an existing user's information
// @Tags users
// @PathParam id string required "User ID"
// @Body UpdateUserRequest
// @Response 200 User "User updated successfully"
// @Response 404 ErrorResponse "User not found"
// @Security BearerAuth
func UpdateUser(c *gin.Context) {
    // Handler implementation
}

// @DELETE /api/users/{id}
// @Summary Delete user
// @Description Permanently delete a user account
// @Tags users
// @PathParam id string required "User ID"
// @Response 204 "User deleted successfully"
// @Response 404 ErrorResponse "User not found"
// @Security BearerAuth
func DeleteUser(c *gin.Context) {
    // Handler implementation
}
```

### WebSocket Endpoint Annotations

```go
// @WebSocket CompanySocket
// @Group Company Management
// @URL ws://localhost:8080/ws/company
// @Description Company management WebSocket channel for real-time operations
// @Tags company, admin, real-time

// @ConnectionParam name query string required User name for authentication
// @ConnectionParam token header string required JWT token

// @Message addCompany
// @Send
// @Description Add a new company to the system
// @Payload dto.ReqAddCompany
// @Tags company, create

// @Message companyAdded
// @Receive
// @Description Company added successfully
// @Payload dto.ResAddCompany
// @Tags company, response

// @Message updateCompany
// @Send
// @Description Update an existing company
// @Payload dto.ReqUpdateCompany
// @Tags company, update

// @Message companyUpdated
// @Receive
// @Description Company updated successfully
// @Payload dto.ResUpdateCompany
// @Tags company, response

// @Message deleteCompany
// @Send
// @Description Delete a company
// @Payload {"id": "string"}
// @Tags company, delete

// @Message companyDeleted
// @Receive
// @Description Company deleted successfully
// @Payload {"id": "string", "success": true}
// @Tags company, response

// @Message companyError
// @Receive
// @Description Error response for company operations
// @Payload {"error": "string", "code": "string"}
// @Error 400 Bad Request
// @Error 404 Company not found
// @Error 500 Internal Server Error
// @Tags company, error

func CompanySocketHandler(c *gin.Context) {
    // WebSocket handler implementation
}
```

### Struct-based Payload Example

```go
package dto

// ReqAddCompany represents a company creation request
type ReqAddCompany struct {
    // Name of the company
    Name string `json:"name" validate:"required,min=2,max=100,alpha_space" Example:"Acme Inc"`
    // Status of the company (1: active, 0: inactive)
    Status int64 `json:"status" validate:"required" Example:1`
    // Company description
    Description string `json:"description" Example:"Leading technology company"`
    // Founded year
    FoundedYear int `json:"founded_year" Example:2020`
}

// ResAddCompany represents a company creation response
type ResAddCompany struct {
    // Company ID
    ID string `json:"id" Example:"comp_123456"`
    // Company name
    Name string `json:"name" Example:"Acme Inc"`
    // Creation timestamp
    CreatedAt string `json:"created_at" Example:"2024-01-15T10:30:00Z"`
    // Success status
    Success bool `json:"success" Example:true`
}
```

---

## 🏷️ Available Annotations

### API Info Annotations
| Annotation | Description | Example |
|------------|-------------|---------|
| `@title` | API title | `@title My API` |
| `@version` | API version | `@version 1.0.0` |
| `@description` | API description | `@description Comprehensive API documentation` |
| `@contact.name` | Contact name | `@contact.name John Doe` |
| `@contact.email` | Contact email | `@contact.email john@example.com` |
| `@contact.url` | Contact URL | `@contact.url https://example.com` |
| `@license.name` | License name | `@license.name MIT` |
| `@license.url` | License URL | `@license.url https://opensource.org/licenses/MIT` |
| `@host` | API host | `@host api.example.com` |
| `@basePath` | Base path | `@basePath /api/v1` |

### REST API Annotations
| Annotation | Description | Example |
|------------|-------------|---------|
| `@GET` | HTTP GET method | `@GET /api/users/{id}` |
| `@POST` | HTTP POST method | `@POST /api/users` |
| `@PUT` | HTTP PUT method | `@PUT /api/users/{id}` |
| `@PATCH` | HTTP PATCH method | `@PATCH /api/users/{id}` |
| `@DELETE` | HTTP DELETE method | `@DELETE /api/users/{id}` |
| `@HEAD` | HTTP HEAD method | `@HEAD /api/users/{id}` |
| `@OPTIONS` | HTTP OPTIONS method | `@OPTIONS /api/users` |
| `@Summary` | Endpoint summary | `@Summary Get user by ID` |
| `@Description` | Detailed description | `@Description Retrieve user information` |
| `@Tags` | Endpoint tags | `@Tags users, admin` |
| `@PathParam` | Path parameter | `@PathParam id string required "User ID"` |
| `@QueryParam` | Query parameter | `@QueryParam page int optional "Page number"` |
| `@HeaderParam` | Header parameter | `@HeaderParam Authorization string required "Auth token"` |
| `@CookieParam` | Cookie parameter | `@CookieParam session string required "Session ID"` |
| `@Body` | Request body | `@Body CreateUserRequest` |
| `@Response` | Response definition | `@Response 200 User "Success"` |
| `@Security` | Security scheme | `@Security BearerAuth` |
| `@Deprecated` | Mark as deprecated | `@Deprecated` |

### WebSocket Annotations
| Annotation | Description | Example |
|------------|-------------|---------|
| `@WebSocket` | WebSocket endpoint name | `@WebSocket ChatSocket` |
| `@Group` | Group/category name | `@Group Chat Management` |
| `@URL` | WebSocket URL | `@URL ws://localhost:8080/ws/chat` |
| `@Description` | Endpoint description | `@Description Real-time chat functionality` |
| `@Tags` | Tags for categorization | `@Tags chat, real-time, messaging` |
| `@ConnectionParam` | Connection parameter | `@ConnectionParam token header string required "JWT token"` |
| `@Subprotocol` | WebSocket subprotocol | `@Subprotocol chat.v1` |
| `@Security` | Security scheme | `@Security BearerAuth` |

### WebSocket Message Annotations
| Annotation | Description | Example |
|------------|-------------|---------|
| `@Message` | Message type name | `@Message sendMessage` |
| `@Send` | Client-to-server message | `@Send` |
| `@Receive` | Server-to-client message | `@Receive` |
| `@Bidirectional` | Bidirectional message | `@Bidirectional` |
| `@Payload` | Message payload schema | `@Payload dto.ChatMessage` |
| `@Error` | Error response | `@Error 400 Bad Request` |
| `@Deprecated` | Mark as deprecated | `@Deprecated` |

### WebSocket Lifecycle Annotations
| Annotation | Description | Example |
|------------|-------------|---------|
| `@OnConnect` | Connection event handler | `@OnConnect` |
| `@OnDisconnect` | Disconnection event handler | `@OnDisconnect` |
| `@OnError` | Error event handler | `@OnError` |

### Security Scheme Annotations
| Annotation | Description | Example |
|------------|-------------|---------|
| `@SecurityScheme` | Define security scheme | `@SecurityScheme BearerAuth` |
| `@Type` | Security type | `@Type http` |
| `@Scheme` | Auth scheme | `@Scheme bearer` |
| `@BearerFormat` | Bearer token format | `@BearerFormat JWT` |
| `@In` | Parameter location | `@In header` |
| `@Name` | Parameter name | `@Name Authorization` |

### Struct Field Tags
| Tag | Description | Example |
|-----|-------------|---------|
| `json` | JSON field name | `json:"user_id"` |
| `example` | Example value | `example:"user_123"` |
| `validate` | Validation rules | `validate:"required,email"` |
| `description` | Field description | `description:"User identifier"` |

---

## ⚙️ Configuration

Socketeer supports configuration via YAML file, environment variables, and CLI flags. Configuration precedence: CLI flags > Environment variables > Config file.

### Configuration File (.socketeer.yaml)

```yaml
# Parser configuration
parser:
  source_dir: "./internal"
  exclude_patterns:
    - "**/vendor/**"
    - "**/node_modules/**"
    - "**/*_test.go"
  include_patterns:
    - "**/*.go"
  concurrency: 4

# Generator configuration
generator:
  format: "both"  # openapi, websocket, or both
  include_examples: true
  servers:
    - url: "http://localhost:8080"
      description: "Development server"
    - url: "https://api.example.com"
      description: "Production server"

# Server configuration
server:
  port: 8080
  host: "localhost"
  enable_cors: true
  enable_playground: true

# Output configuration
output:
  directory: "./docs"
  openapi_file: "openapi.yaml"
  ws_spec_file: "websocket.yaml"
  format: "yaml"  # yaml, json, or both
```

### Environment Variables

```sh
# Server configuration
export SOCKETEER_PORT=3000
export SOCKETEER_HOST=0.0.0.0

# Parser configuration
export SOCKETEER_SOURCE_DIR=./internal
export SOCKETEER_CONCURRENCY=8

# Generator configuration
export SOCKETEER_FORMAT=both
export SOCKETEER_OUTPUT_DIR=./docs
```

### CLI Flags

All configuration options can be overridden via CLI flags:

```sh
socketeer generate \
  --src ./internal \
  --out ./docs \
  --format both \
  --config .socketeer.yaml

socketeer serve \
  --dir ./docs \
  --port 3000 \
  --host 0.0.0.0 \
  --cors
```

## 🔧 Advanced Usage

### Custom Port Configuration

```sh
# Set custom port via environment variable
export SOCKETEER_PORT=3000
socketeer serve

# Or inline
SOCKETEER_PORT=3000 socketeer serve

# Or via CLI flag
socketeer serve --port 3000
```

### Multiple WebSocket Endpoints

```go
// Chat WebSocket
// @WebSocket ChatSocket
// @Group Chat
// @URL ws://localhost:8080/ws/chat
// @Description Real-time chat functionality
// @Tags chat, messaging

// @Message sendMessage
// @Send
// @Description Send a chat message
// @Payload dto.ChatMessage

// @Message messageReceived
// @Receive
// @Description Message received from another user
// @Payload dto.ChatMessage

func ChatSocketHandler(c *gin.Context) {
    // Chat handler
}

// Notification WebSocket
// @WebSocket NotificationSocket
// @Group Notifications
// @URL ws://localhost:8080/ws/notifications
// @Description Real-time notifications
// @Tags notifications, alerts

// @Message subscribe
// @Send
// @Description Subscribe to notifications
// @Payload {"user_id": "string"}

// @Message notification
// @Receive
// @Description Receive notification
// @Payload dto.Notification

func NotificationSocketHandler(c *gin.Context) {
    // Notification handler
}
```

### Error Handling

```go
// @Message userAction
// @Send
// @Description Perform user action
// @Payload dto.UserAction

// @Message actionResult
// @Receive
// @Description Action result
// @Payload dto.ActionResult

// @Message actionError
// @Receive
// @Description Action error
// @Payload {"error": "string", "code": "string"}
// @Error 400 Invalid input
// @Error 401 Unauthorized
// @Error 403 Forbidden
// @Error 404 Not found
// @Error 500 Internal server error
```

### Authentication and Security

Define security schemes and apply them to endpoints:

```go
// Define security schemes in your main file
// @SecurityScheme BearerAuth
// @Type http
// @Scheme bearer
// @BearerFormat JWT

// @SecurityScheme ApiKeyAuth
// @Type apiKey
// @In header
// @Name X-API-Key

// @SecurityScheme OAuth2
// @Type oauth2
// @Flow authorizationCode
// @AuthorizationURL https://example.com/oauth/authorize
// @TokenURL https://example.com/oauth/token
// @Scope read:users Read user information
// @Scope write:users Modify user information

// Apply security to endpoints
// @GET /api/users/{id}
// @Summary Get user
// @Security BearerAuth
func GetUser(c *gin.Context) {
    // Handler implementation
}

// Multiple security schemes (OR logic)
// @POST /api/admin/users
// @Summary Create admin user
// @Security BearerAuth
// @Security ApiKeyAuth
func CreateAdminUser(c *gin.Context) {
    // Handler implementation
}
```

### Gin Middleware Integration

Serve Socketeer documentation and playground directly from your Gin application:

```go
import (
    "github.com/gin-gonic/gin"
    "github.com/muratmirgun/socketeer/pkg/socketeer"
)

func main() {
    r := gin.Default()

    // Serve Socketeer docs at /docs
    r.Use(socketeer.GinMiddleware(&socketeer.Config{
        Path:       "/docs",              // URL path to serve docs
        StaticPath: "docs",               // Directory for static files
        SpecPath:   "docs/openapi.yaml",  // Path to OpenAPI spec
        WSSpecPath: "docs/websocket.yaml", // Path to WebSocket spec
        EnableCORS: true,                 // Enable CORS headers
    }))

    // Your API routes
    r.GET("/api/users/:id", GetUser)
    r.POST("/api/users", CreateUser)
    r.GET("/ws/chat", ChatSocketHandler)

    r.Run(":8080")
}
```

Access documentation at http://localhost:8080/docs

### Complex Type Resolution

Socketeer automatically resolves complex Go types to JSON schemas:

```go
// Nested structs
type Address struct {
    Street  string `json:"street" example:"123 Main St"`
    City    string `json:"city" example:"New York"`
    ZipCode string `json:"zip_code" example:"10001"`
}

type User struct {
    ID      string   `json:"id" example:"user_123"`
    Name    string   `json:"name" example:"John Doe"`
    Address Address  `json:"address"`
    Tags    []string `json:"tags" example:"admin,verified"`
}

// Embedded structs
type BaseModel struct {
    ID        string `json:"id"`
    CreatedAt string `json:"created_at"`
    UpdatedAt string `json:"updated_at"`
}

type Product struct {
    BaseModel
    Name  string  `json:"name"`
    Price float64 `json:"price"`
}

// Type aliases
type UserID string
type Timestamp int64

// Maps and interfaces
type Metadata map[string]interface{}

type Response struct {
    Data     interface{} `json:"data"`
    Metadata Metadata    `json:"metadata"`
}
```

---

## 📚 Examples

Check out the [examples directory](./examples) for complete working examples:

- **[REST API Example](./examples/rest-api)** - Complete REST API with authentication
- **[WebSocket Example](./examples/websocket)** - Real-time chat application
- **[Combined Example](./examples/combined)** - REST + WebSocket in one application
- **[Authentication Example](./examples/auth)** - Multiple authentication schemes

Each example includes:
- Fully annotated Go code
- Generated OpenAPI/WebSocket specifications
- README with setup instructions
- Sample requests and responses

---

## 🛠️ Development

### Building from Source

```sh
git clone https://github.com/muratmirgun/socketeer.git
cd socketeer
go build -o socketeer .
```

### Running Tests

```sh
go test -v ./...
```

### Linting

```sh
golangci-lint run
```

---

## 📖 How It Works

1. **Annotate** your Go code with REST and WebSocket annotations
2. **Parse** - Socketeer scans your code using AST analysis and extracts annotations
3. **Generate** - Creates OpenAPI 3.0 and WebSocket specifications with JSON schemas
4. **Validate** - Ensures specifications are valid and complete
5. **Serve** - Provides interactive documentation with built-in testing playgrounds
6. **Test** - Use the playground to test endpoints and WebSocket connections in real-time

### Architecture

```
┌─────────────────┐
│   Go Source     │
│   + Annotations │
└────────┬────────┘
         │
         ▼
┌─────────────────┐
│  Parser Engine  │
│  (AST Analysis) │
└────────┬────────┘
         │
         ▼
┌─────────────────┐
│ Spec Generator  │
│ (OpenAPI 3.0 +  │
│  WebSocket)     │
└────────┬────────┘
         │
         ▼
┌─────────────────┐
│   Validator     │
└────────┬────────┘
         │
         ▼
┌─────────────────┐
│ Documentation   │
│ Server + UI     │
└─────────────────┘
```

---

## 🔄 Migration Guide

### Migrating from Previous Versions

If you're upgrading from an earlier version of Socketeer, see the [Migration Guide](./docs/MIGRATION.md) for detailed instructions on:

- Breaking changes in annotation syntax
- New features and capabilities
- Automated migration tools
- Step-by-step upgrade process

### Quick Migration

```sh
# Backup your current annotations
git commit -am "Backup before Socketeer upgrade"

# Update Socketeer
go install github.com/muratmirgun/socketeer@latest

# Validate existing annotations
socketeer validate --src ./

# Generate new specifications
socketeer generate --src ./ --out ./docs

# Review and test
socketeer serve --dir ./docs
```

---

## 🤝 Contributing

We welcome contributions! Please see our [Contributing Guide](./CONTRIBUTING.md) for details on:

- Development setup
- Code structure and architecture
- Testing guidelines
- Submitting pull requests
- Code style and conventions

### Quick Start for Contributors

```sh
# Clone the repository
git clone https://github.com/muratmirgun/socketeer.git
cd socketeer

# Install dependencies
go mod download

# Run tests
go test -v ./...

# Build
go build -o socketeer .

# Run linter
golangci-lint run
```

---

## 📄 License

MIT License - see the [LICENSE](LICENSE) file for details.
