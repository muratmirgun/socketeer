# Socketeer Annotation Reference

Complete reference guide for all Socketeer annotations with examples and best practices.

## Table of Contents

- [API Info Annotations](#api-info-annotations)
- [REST API Annotations](#rest-api-annotations)
- [WebSocket Annotations](#websocket-annotations)
- [Security Annotations](#security-annotations)
- [Struct Field Tags](#struct-field-tags)
- [Best Practices](#best-practices)
- [Common Patterns](#common-patterns)

---

## API Info Annotations

Define global API information at the package or main function level.

### @title

**Description:** Sets the API title displayed in documentation.

**Syntax:** `@title <API Title>`

**Example:**
```go
// @title User Management API
// @version 1.0.0
func main() {
    // ...
}
```

---

### @version

**Description:** Specifies the API version.

**Syntax:** `@version <version>`

**Example:**
```go
// @version 2.1.0
```

---

### @description

**Description:** Provides a detailed description of the API.

**Syntax:** `@description <description text>`

**Example:**
```go
// @description Comprehensive API for managing users, posts, and comments
// @description Supports both REST and WebSocket protocols
```

**Note:** Multiple `@description` lines are concatenated.

---

### @contact.name, @contact.email, @contact.url

**Description:** Contact information for API maintainers.

**Syntax:**
- `@contact.name <name>`
- `@contact.email <email>`
- `@contact.url <url>`

**Example:**
```go
// @contact.name API Support Team
// @contact.email support@example.com
// @contact.url https://example.com/support
```

---

### @license.name, @license.url

**Description:** License information for the API.

**Syntax:**
- `@license.name <license name>`
- `@license.url <license url>`

**Example:**
```go
// @license.name MIT
// @license.url https://opensource.org/licenses/MIT
```

---

### @host

**Description:** Default host for API requests.

**Syntax:** `@host <hostname[:port]>`

**Example:**
```go
// @host api.example.com
// @host localhost:8080
```

---

### @basePath

**Description:** Base path for all API endpoints.

**Syntax:** `@basePath <path>`

**Example:**
```go
// @basePath /api/v1
```

---

## REST API Annotations

Document REST endpoints with comprehensive annotations.

### HTTP Method Annotations

Define the HTTP method and path for an endpoint.

#### @GET, @POST, @PUT, @PATCH, @DELETE, @HEAD, @OPTIONS

**Syntax:** `@<METHOD> <path>`

**Examples:**
```go
// @GET /api/users
// @Summary List all users
func ListUsers(c *gin.Context) {}

// @POST /api/users
// @Summary Create a new user
func CreateUser(c *gin.Context) {}

// @PUT /api/users/{id}
// @Summary Update user
func UpdateUser(c *gin.Context) {}

// @PATCH /api/users/{id}
// @Summary Partially update user
func PatchUser(c *gin.Context) {}

// @DELETE /api/users/{id}
// @Summary Delete user
func DeleteUser(c *gin.Context) {}

// @HEAD /api/users/{id}
// @Summary Check if user exists
func HeadUser(c *gin.Context) {}

// @OPTIONS /api/users
// @Summary Get allowed methods
func OptionsUsers(c *gin.Context) {}
```

**Path Parameters:** Use `{paramName}` syntax for path parameters.

---

### @Summary

**Description:** Brief summary of the endpoint (appears in endpoint list).

**Syntax:** `@Summary <short description>`

**Example:**
```go
// @GET /api/users/{id}
// @Summary Get user by ID
func GetUser(c *gin.Context) {}
```

**Best Practice:** Keep summaries under 50 characters.

---

### @Description

**Description:** Detailed description of the endpoint functionality.

**Syntax:** `@Description <detailed description>`

**Example:**
```go
// @GET /api/users/{id}
// @Summary Get user by ID
// @Description Retrieves detailed information about a specific user including
// @Description their profile, preferences, and activity history
func GetUser(c *gin.Context) {}
```

---

### @Tags

**Description:** Categorize endpoints with tags for organization.

**Syntax:** `@Tags <tag1>, <tag2>, ...`

**Example:**
```go
// @GET /api/users/{id}
// @Summary Get user by ID
// @Tags users, profiles
func GetUser(c *gin.Context) {}
```

---

### Parameter Annotations

#### @PathParam

**Description:** Define path parameters in the URL.

**Syntax:** `@PathParam <name> <type> <required|optional> "<description>"`

**Types:** `string`, `integer`, `number`, `boolean`

**Example:**
```go
// @GET /api/users/{id}/posts/{postId}
// @Summary Get user post
// @PathParam id string required "User unique identifier"
// @PathParam postId integer required "Post ID"
func GetUserPost(c *gin.Context) {}
```

---

#### @QueryParam

**Description:** Define query string parameters.

**Syntax:** `@QueryParam <name> <type> <required|optional> "<description>"`

**Example:**
```go
// @GET /api/users
// @Summary List users
// @QueryParam page integer optional "Page number (default: 1)"
// @QueryParam limit integer optional "Items per page (default: 20)"
// @QueryParam sort string optional "Sort field (e.g., 'name', 'created_at')"
// @QueryParam order string optional "Sort order: 'asc' or 'desc'"
// @QueryParam search string optional "Search query"
func ListUsers(c *gin.Context) {}
```

---

#### @HeaderParam

**Description:** Define required or optional headers.

**Syntax:** `@HeaderParam <name> <type> <required|optional> "<description>"`

**Example:**
```go
// @GET /api/users/{id}
// @Summary Get user
// @HeaderParam Authorization string required "Bearer token"
// @HeaderParam X-Request-ID string optional "Request tracking ID"
// @HeaderParam Accept-Language string optional "Preferred language"
func GetUser(c *gin.Context) {}
```

---

#### @CookieParam

**Description:** Define cookie parameters.

**Syntax:** `@CookieParam <name> <type> <required|optional> "<description>"`

**Example:**
```go
// @GET /api/profile
// @Summary Get current user profile
// @CookieParam session string required "Session identifier"
func GetProfile(c *gin.Context) {}
```

---

### @Body

**Description:** Define request body schema using a Go struct or inline JSON.

**Syntax:**
- `@Body <StructType>`
- `@Body <package.StructType>`
- `@Body {"field": "type", ...}`

**Examples:**

**Using Struct:**
```go
type CreateUserRequest struct {
    Name  string `json:"name" validate:"required"`
    Email string `json:"email" validate:"required,email"`
}

// @POST /api/users
// @Summary Create user
// @Body CreateUserRequest
func CreateUser(c *gin.Context) {}
```

**Using Package-Qualified Struct:**
```go
// @POST /api/users
// @Summary Create user
// @Body dto.CreateUserRequest
func CreateUser(c *gin.Context) {}
```

**Using Inline JSON:**
```go
// @POST /api/users
// @Summary Create user
// @Body {"name": "string", "email": "string", "age": "integer"}
func CreateUser(c *gin.Context) {}
```

---

### @Response

**Description:** Define response schemas for different status codes.

**Syntax:**
- `@Response <code> <Type> "<description>"`
- `@Response <code> {"field": "type"} "<description>"`

**Examples:**
```go
// @GET /api/users/{id}
// @Summary Get user
// @Response 200 User "Successfully retrieved user"
// @Response 404 ErrorResponse "User not found"
// @Response 401 ErrorResponse "Unauthorized"
// @Response 500 ErrorResponse "Internal server error"
func GetUser(c *gin.Context) {}

// With inline schema
// @POST /api/users
// @Summary Create user
// @Body CreateUserRequest
// @Response 201 User "User created successfully"
// @Response 400 {"error": "string", "details": "object"} "Validation error"
func CreateUser(c *gin.Context) {}
```

**Common Status Codes:**
- `200` - OK
- `201` - Created
- `204` - No Content
- `400` - Bad Request
- `401` - Unauthorized
- `403` - Forbidden
- `404` - Not Found
- `409` - Conflict
- `422` - Unprocessable Entity
- `500` - Internal Server Error

---

### @Security

**Description:** Apply security schemes to an endpoint.

**Syntax:** `@Security <SchemeName>`

**Example:**
```go
// @GET /api/users/{id}
// @Summary Get user
// @Security BearerAuth
func GetUser(c *gin.Context) {}

// Multiple security schemes (OR logic)
// @POST /api/admin/users
// @Summary Create admin user
// @Security BearerAuth
// @Security ApiKeyAuth
func CreateAdminUser(c *gin.Context) {}
```

---

### @Deprecated

**Description:** Mark an endpoint as deprecated.

**Syntax:** `@Deprecated`

**Example:**
```go
// @GET /api/v1/users
// @Summary List users (deprecated)
// @Description Use /api/v2/users instead
// @Deprecated
func ListUsersV1(c *gin.Context) {}
```

---

## WebSocket Annotations

Document WebSocket endpoints and message flows.

### @WebSocket

**Description:** Define a WebSocket endpoint name.

**Syntax:** `@WebSocket <EndpointName>`

**Example:**
```go
// @WebSocket ChatSocket
// @Group Chat
// @URL ws://localhost:8080/ws/chat
func ChatHandler(c *gin.Context) {}
```

---

### @Group

**Description:** Categorize WebSocket endpoints into groups.

**Syntax:** `@Group <group name>`

**Example:**
```go
// @WebSocket NotificationSocket
// @Group Notifications
func NotificationHandler(c *gin.Context) {}
```

---

### @URL

**Description:** Specify the WebSocket connection URL.

**Syntax:** `@URL <websocket-url>`

**Example:**
```go
// @WebSocket ChatSocket
// @URL ws://localhost:8080/ws/chat
// @URL wss://api.example.com/ws/chat
func ChatHandler(c *gin.Context) {}
```

---

### @ConnectionParam

**Description:** Define parameters required for WebSocket connection.

**Syntax:** `@ConnectionParam <name> <location> <type> <required|optional> "<description>"`

**Locations:** `query`, `header`, `cookie`

**Example:**
```go
// @WebSocket ChatSocket
// @ConnectionParam token header string required "JWT authentication token"
// @ConnectionParam room query string required "Chat room ID"
// @ConnectionParam user_id query string required "User identifier"
func ChatHandler(c *gin.Context) {}
```

---

### @Subprotocol

**Description:** Specify WebSocket subprotocols.

**Syntax:** `@Subprotocol <protocol-name>`

**Example:**
```go
// @WebSocket ChatSocket
// @Subprotocol chat.v1
// @Subprotocol chat.v2
func ChatHandler(c *gin.Context) {}
```

---

### Message Annotations

#### @Message

**Description:** Define a message type name.

**Syntax:** `@Message <messageName>`

**Example:**
```go
// @WebSocket ChatSocket
// @Message sendMessage
// @Send
// @Payload ChatMessage
```

---

#### @Send

**Description:** Indicates a client-to-server message.

**Syntax:** `@Send`

**Example:**
```go
// @Message sendMessage
// @Send
// @Description Client sends a chat message
// @Payload ChatMessage
```

---

#### @Receive

**Description:** Indicates a server-to-client message.

**Syntax:** `@Receive`

**Example:**
```go
// @Message messageReceived
// @Receive
// @Description Server broadcasts message to clients
// @Payload ChatMessage
```

---

#### @Bidirectional

**Description:** Indicates a message that can flow in both directions.

**Syntax:** `@Bidirectional`

**Example:**
```go
// @Message ping
// @Bidirectional
// @Description Heartbeat message
// @Payload {"timestamp": "integer"}
```

---

#### @Payload

**Description:** Define message payload schema.

**Syntax:**
- `@Payload <StructType>`
- `@Payload <package.StructType>`
- `@Payload {"field": "type", ...}`

**Example:**
```go
type ChatMessage struct {
    UserID    string `json:"user_id"`
    Message   string `json:"message"`
    Timestamp int64  `json:"timestamp"`
}

// @Message sendMessage
// @Send
// @Payload ChatMessage

// Or inline
// @Message error
// @Receive
// @Payload {"error": "string", "code": "integer"}
```

---

### Lifecycle Event Annotations

#### @OnConnect

**Description:** Document connection event handler.

**Syntax:** `@OnConnect`

**Example:**
```go
// @WebSocket ChatSocket
// @OnConnect
// @Description User successfully connected to chat
// @Payload {"user_id": "string", "timestamp": "integer"}
```

---

#### @OnDisconnect

**Description:** Document disconnection event handler.

**Syntax:** `@OnDisconnect`

**Example:**
```go
// @WebSocket ChatSocket
// @OnDisconnect
// @Description User disconnected from chat
// @Payload {"user_id": "string", "reason": "string"}
```

---

#### @OnError

**Description:** Document error event handler.

**Syntax:** `@OnError`

**Example:**
```go
// @WebSocket ChatSocket
// @OnError
// @Description WebSocket error occurred
// @Payload {"error": "string", "code": "integer", "details": "object"}
```

---

## Security Annotations

Define security schemes for authentication and authorization.

### @SecurityScheme

**Description:** Define a reusable security scheme.

**Syntax:** `@SecurityScheme <SchemeName>`

**Example:**
```go
// @SecurityScheme BearerAuth
// @Type http
// @Scheme bearer
// @BearerFormat JWT
```

---

### HTTP Authentication

#### Bearer Token

```go
// @SecurityScheme BearerAuth
// @Type http
// @Scheme bearer
// @BearerFormat JWT
// @Description JWT token authentication
```

#### Basic Authentication

```go
// @SecurityScheme BasicAuth
// @Type http
// @Scheme basic
// @Description HTTP Basic authentication
```

---

### API Key Authentication

```go
// @SecurityScheme ApiKeyAuth
// @Type apiKey
// @In header
// @Name X-API-Key
// @Description API key authentication
```

**Locations:** `header`, `query`, `cookie`

---

### OAuth2 Authentication

```go
// @SecurityScheme OAuth2
// @Type oauth2
// @Flow authorizationCode
// @AuthorizationURL https://example.com/oauth/authorize
// @TokenURL https://example.com/oauth/token
// @Scope read:users Read user information
// @Scope write:users Modify user information
// @Scope admin Full administrative access
```

**Flows:** `authorizationCode`, `implicit`, `password`, `clientCredentials`

---

## Struct Field Tags

Enhance struct fields with metadata for better documentation.

### json

**Description:** JSON field name.

**Example:**
```go
type User struct {
    ID   string `json:"id"`
    Name string `json:"name"`
}
```

---

### example

**Description:** Example value for the field.

**Example:**
```go
type User struct {
    ID    string `json:"id" example:"user_123"`
    Name  string `json:"name" example:"John Doe"`
    Email string `json:"email" example:"john@example.com"`
    Age   int    `json:"age" example:"30"`
}
```

---

### validate

**Description:** Validation rules (informational for documentation).

**Example:**
```go
type CreateUserRequest struct {
    Name  string `json:"name" validate:"required,min=2,max=100"`
    Email string `json:"email" validate:"required,email"`
    Age   int    `json:"age" validate:"min=18,max=120"`
}
```

---

### description

**Description:** Field description.

**Example:**
```go
type User struct {
    ID   string `json:"id" description:"Unique user identifier"`
    Name string `json:"name" description:"User's full name"`
}
```

---

## Best Practices

### 1. Consistent Naming

Use consistent naming conventions for endpoints, parameters, and types:

```go
// Good
// @GET /api/users/{id}
// @PathParam id string required "User ID"

// Avoid
// @GET /api/users/{userId}
// @PathParam user_id string required "User ID"
```

---

### 2. Comprehensive Descriptions

Provide clear, detailed descriptions:

```go
// Good
// @GET /api/users/{id}
// @Summary Get user by ID
// @Description Retrieves detailed user information including profile data,
// @Description preferences, and account status. Requires authentication.
// @PathParam id string required "Unique user identifier (UUID format)"

// Avoid
// @GET /api/users/{id}
// @Summary Get user
```

---

### 3. Document All Responses

Include all possible response codes:

```go
// Good
// @GET /api/users/{id}
// @Response 200 User "Success"
// @Response 401 ErrorResponse "Unauthorized"
// @Response 404 ErrorResponse "User not found"
// @Response 500 ErrorResponse "Internal server error"

// Avoid
// @GET /api/users/{id}
// @Response 200 User "Success"
```

---

### 4. Use Struct Types

Prefer struct types over inline JSON for reusability:

```go
// Good
type CreateUserRequest struct {
    Name  string `json:"name" example:"John Doe"`
    Email string `json:"email" example:"john@example.com"`
}

// @POST /api/users
// @Body CreateUserRequest

// Avoid
// @POST /api/users
// @Body {"name": "string", "email": "string"}
```

---

### 5. Group Related Endpoints

Use tags to organize related endpoints:

```go
// @GET /api/users
// @Tags users, public

// @POST /api/users
// @Tags users, admin

// @GET /api/posts
// @Tags posts, public
```

---

### 6. Security First

Always document security requirements:

```go
// @GET /api/admin/users
// @Summary List all users (admin only)
// @Security BearerAuth
// @Response 401 ErrorResponse "Unauthorized"
// @Response 403 ErrorResponse "Forbidden - Admin access required"
```

---

## Common Patterns

### CRUD Operations

```go
// List
// @GET /api/users
// @Summary List users
// @QueryParam page integer optional "Page number"
// @QueryParam limit integer optional "Items per page"
// @Response 200 []User "Success"
func ListUsers(c *gin.Context) {}

// Get
// @GET /api/users/{id}
// @Summary Get user
// @PathParam id string required "User ID"
// @Response 200 User "Success"
// @Response 404 ErrorResponse "Not found"
func GetUser(c *gin.Context) {}

// Create
// @POST /api/users
// @Summary Create user
// @Body CreateUserRequest
// @Response 201 User "Created"
// @Response 400 ErrorResponse "Invalid input"
func CreateUser(c *gin.Context) {}

// Update
// @PUT /api/users/{id}
// @Summary Update user
// @PathParam id string required "User ID"
// @Body UpdateUserRequest
// @Response 200 User "Updated"
// @Response 404 ErrorResponse "Not found"
func UpdateUser(c *gin.Context) {}

// Delete
// @DELETE /api/users/{id}
// @Summary Delete user
// @PathParam id string required "User ID"
// @Response 204 "Deleted"
// @Response 404 ErrorResponse "Not found"
func DeleteUser(c *gin.Context) {}
```

---

### Pagination

```go
type PaginatedResponse struct {
    Data       []User `json:"data"`
    Page       int    `json:"page"`
    Limit      int    `json:"limit"`
    TotalPages int    `json:"total_pages"`
    TotalItems int    `json:"total_items"`
}

// @GET /api/users
// @Summary List users with pagination
// @QueryParam page integer optional "Page number (default: 1)"
// @QueryParam limit integer optional "Items per page (default: 20, max: 100)"
// @Response 200 PaginatedResponse "Success"
func ListUsers(c *gin.Context) {}
```

---

### File Upload

```go
// @POST /api/users/{id}/avatar
// @Summary Upload user avatar
// @PathParam id string required "User ID"
// @HeaderParam Content-Type string required "multipart/form-data"
// @Body {"file": "binary"}
// @Response 200 {"url": "string"} "Upload successful"
// @Response 400 ErrorResponse "Invalid file"
func UploadAvatar(c *gin.Context) {}
```

---

### WebSocket Chat Pattern

```go
// @WebSocket ChatSocket
// @Group Chat
// @URL ws://localhost:8080/ws/chat
// @ConnectionParam token header string required "JWT token"
// @ConnectionParam room query string required "Room ID"

// @OnConnect
// @Payload {"user_id": "string", "room_id": "string"}

// @Message sendMessage
// @Send
// @Payload {"message": "string", "timestamp": "integer"}

// @Message messageReceived
// @Receive
// @Payload {"user_id": "string", "message": "string", "timestamp": "integer"}

// @Message userJoined
// @Receive
// @Payload {"user_id": "string", "username": "string"}

// @Message userLeft
// @Receive
// @Payload {"user_id": "string"}

// @OnDisconnect
// @Payload {"user_id": "string", "reason": "string"}

// @OnError
// @Payload {"error": "string", "code": "integer"}
func ChatHandler(c *gin.Context) {}
```

---

## Additional Resources

- [OpenAPI 3.0 Specification](https://swagger.io/specification/)
- [JSON Schema](https://json-schema.org/)
- [WebSocket Protocol](https://tools.ietf.org/html/rfc6455)
- [Socketeer Examples](../examples/)
- [Migration Guide](./MIGRATION.md)
- [Contributing Guide](../CONTRIBUTING.md)
