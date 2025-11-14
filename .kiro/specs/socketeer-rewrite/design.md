# Design Document

## Overview

Socketeer will be redesigned as a comprehensive API documentation and testing platform supporting both REST and WebSocket APIs. The system follows a modular architecture with clear separation between parsing, specification generation, validation, and serving components. The design prioritizes extensibility, performance, and maintainability while adhering to open-source quality standards.

### Core Design Principles

1. **Separation of Concerns**: Each component has a single, well-defined responsibility
2. **Extensibility**: Plugin architecture for custom annotation handlers and output formats
3. **Performance**: Concurrent processing with configurable parallelism
4. **Testability**: Dependency injection and interface-based design for comprehensive testing
5. **Standards Compliance**: Full OpenAPI 3.0 support with extensibility for future standards

## Architecture

### High-Level Architecture

```mermaid
graph TB
    CLI[CLI Layer] --> Parser[Parser Engine]
    CLI --> Generator[Spec Generator]
    CLI --> Validator[Validator]
    CLI --> Server[Documentation Server]
    
    Parser --> AST[AST Analyzer]
    Parser --> AnnotationExtractor[Annotation Extractor]
    Parser --> TypeResolver[Type Resolver]
    
    Generator --> RESTGen[REST Spec Generator]
    Generator --> WSGen[WebSocket Spec Generator]
    Generator --> OpenAPIGen[OpenAPI 3.0 Generator]
    
    Server --> StaticServer[Static File Server]
    Server --> APIServer[API Spec Server]
    Server --> PlaygroundServer[Playground Server]
    
    Validator --> SchemaValidator[Schema Validator]
    Validator --> AnnotationValidator[Annotation Validator]
```

### Component Architecture

```mermaid
graph LR
    subgraph "Parser Package"
        FileScanner[File Scanner]
        ASTParser[AST Parser]
        AnnotationParser[Annotation Parser]
        StructAnalyzer[Struct Analyzer]
    end
    
    subgraph "Generator Package"
        SpecBuilder[Spec Builder]
        OpenAPIWriter[OpenAPI Writer]
        WSSpecWriter[WS Spec Writer]
        SchemaGenerator[Schema Generator]
    end
    
    subgraph "Server Package"
        HTTPServer[HTTP Server]
        WebSocketProxy[WebSocket Proxy]
        UIRenderer[UI Renderer]
    end
    
    FileScanner --> ASTParser
    ASTParser --> AnnotationParser
    AnnotationParser --> StructAnalyzer
    StructAnalyzer --> SpecBuilder
    SpecBuilder --> OpenAPIWriter
    SpecBuilder --> WSSpecWriter
    OpenAPIWriter --> HTTPServer
    WSSpecWriter --> HTTPServer
```

## Components and Interfaces

### 1. Parser Engine

#### Core Interfaces

```go
// Parser is the main interface for code parsing
type Parser interface {
    Parse(ctx context.Context, config ParseConfig) (*ParseResult, error)
    ParseFile(ctx context.Context, path string) (*FileResult, error)
}

// ParseConfig holds parser configuration
type ParseConfig struct {
    SourceDir       string
    ExcludePatterns []string
    IncludePatterns []string
    MaxDepth        int
    Concurrency     int
}

// ParseResult contains all parsed API information
type ParseResult struct {
    Info         APIInfo
    RESTEndpoints []RESTEndpoint
    WSEndpoints   []WSEndpoint
    Schemas       map[string]Schema
    Errors        []ParseError
}

// AnnotationExtractor extracts annotations from AST nodes
type AnnotationExtractor interface {
    Extract(node ast.Node, comments []*ast.CommentGroup) ([]Annotation, error)
    Validate(annotation Annotation) error
}

// TypeResolver resolves Go types to API schemas
type TypeResolver interface {
    Resolve(typ types.Type) (Schema, error)
    ResolveStruct(structType *types.Struct) (Schema, error)
    RegisterCustomType(name string, resolver CustomTypeResolver)
}
```

#### REST Annotation Support

```go
// RESTAnnotations defines supported REST API annotations
type RESTAnnotations struct {
    // HTTP Method annotations
    GET, POST, PUT, PATCH, DELETE, HEAD, OPTIONS bool
    
    // Route annotation
    Route string // @Route /api/users/{id}
    
    // Request annotations
    PathParams   []Parameter  // @PathParam id string required "User ID"
    QueryParams  []Parameter  // @QueryParam page int optional "Page number"
    HeaderParams []Parameter  // @HeaderParam Authorization string required
    BodySchema   *Schema      // @Body dto.CreateUserRequest
    
    // Response annotations
    Responses    []Response   // @Response 200 dto.User "Success"
    
    // Security annotations
    Security     []Security   // @Security BearerAuth
    
    // Metadata
    Summary      string       // @Summary Create a new user
    Description  string       // @Description Creates a new user account
    Tags         []string     // @Tags users, admin
    Deprecated   bool         // @Deprecated
}

// Parameter represents an API parameter
type Parameter struct {
    Name        string
    Type        string
    Required    bool
    Description string
    Example     interface{}
    Schema      *Schema
}

// Response represents an API response
type Response struct {
    StatusCode  int
    Schema      *Schema
    Description string
    Headers     map[string]Header
    Examples    map[string]interface{}
}
```

#### WebSocket Annotation Support

```go
// WSAnnotations defines supported WebSocket annotations
type WSAnnotations struct {
    // Connection annotations
    Endpoint        string            // @WebSocket /ws/chat
    Subprotocols    []string          // @Subprotocol chat.v1
    ConnectionParams []Parameter      // @ConnectionParam token header string required
    
    // Message annotations
    Messages        []WSMessage       // Multiple @Message blocks
    
    // Lifecycle annotations
    OnConnect       *EventHandler     // @OnConnect
    OnDisconnect    *EventHandler     // @OnDisconnect
    OnError         *EventHandler     // @OnError
    
    // Security
    Security        []Security        // @Security BearerAuth
    
    // Metadata
    Group           string            // @Group Chat
    Description     string            // @Description Real-time chat
    Tags            []string          // @Tags chat, messaging
}

// WSMessage represents a WebSocket message type
type WSMessage struct {
    Type        string
    Direction   MessageDirection // Send, Receive, Bidirectional
    Schema      *Schema
    Description string
    Examples    []interface{}
    Errors      []ErrorResponse
    Acknowledgment bool
}

// MessageDirection indicates message flow direction
type MessageDirection int

const (
    DirectionSend MessageDirection = iota
    DirectionReceive
    DirectionBidirectional
)
```

### 2. Spec Generator

#### Core Interfaces

```go
// SpecGenerator generates API specifications
type SpecGenerator interface {
    Generate(ctx context.Context, parseResult *ParseResult, config GenConfig) (*Specification, error)
    Validate(spec *Specification) error
}

// GenConfig holds generator configuration
type GenConfig struct {
    Format          SpecFormat // OpenAPI, AsyncAPI, Custom
    OutputPath      string
    IncludeExamples bool
    PrettyPrint     bool
    Servers         []Server
}

// Specification represents a complete API specification
type Specification struct {
    Format    SpecFormat
    Version   string
    Info      APIInfo
    Servers   []Server
    Paths     map[string]PathItem     // REST paths
    WebSockets map[string]WSEndpoint  // WebSocket endpoints
    Components Components
}

// OpenAPIGenerator generates OpenAPI 3.0 specifications
type OpenAPIGenerator interface {
    GenerateOpenAPI(parseResult *ParseResult) (*OpenAPISpec, error)
    GeneratePaths(endpoints []RESTEndpoint) (map[string]PathItem, error)
    GenerateComponents(schemas map[string]Schema) (*Components, error)
}

// WSSpecGenerator generates WebSocket specifications
type WSSpecGenerator interface {
    GenerateWSSpec(endpoints []WSEndpoint) (*WSSpec, error)
    GenerateMessageFlows(messages []WSMessage) ([]MessageFlow, error)
}
```

#### OpenAPI 3.0 Structure

```go
// OpenAPISpec represents OpenAPI 3.0 specification
type OpenAPISpec struct {
    OpenAPI    string                 `json:"openapi" yaml:"openapi"`
    Info       Info                   `json:"info" yaml:"info"`
    Servers    []Server               `json:"servers,omitempty" yaml:"servers,omitempty"`
    Paths      map[string]PathItem    `json:"paths" yaml:"paths"`
    Components *Components            `json:"components,omitempty" yaml:"components,omitempty"`
    Security   []SecurityRequirement  `json:"security,omitempty" yaml:"security,omitempty"`
    Tags       []Tag                  `json:"tags,omitempty" yaml:"tags,omitempty"`
}

// PathItem represents an OpenAPI path item
type PathItem struct {
    Summary     string     `json:"summary,omitempty" yaml:"summary,omitempty"`
    Description string     `json:"description,omitempty" yaml:"description,omitempty"`
    Get         *Operation `json:"get,omitempty" yaml:"get,omitempty"`
    Post        *Operation `json:"post,omitempty" yaml:"post,omitempty"`
    Put         *Operation `json:"put,omitempty" yaml:"put,omitempty"`
    Patch       *Operation `json:"patch,omitempty" yaml:"patch,omitempty"`
    Delete      *Operation `json:"delete,omitempty" yaml:"delete,omitempty"`
    Parameters  []Parameter `json:"parameters,omitempty" yaml:"parameters,omitempty"`
}

// Operation represents an OpenAPI operation
type Operation struct {
    Tags        []string              `json:"tags,omitempty" yaml:"tags,omitempty"`
    Summary     string                `json:"summary,omitempty" yaml:"summary,omitempty"`
    Description string                `json:"description,omitempty" yaml:"description,omitempty"`
    OperationID string                `json:"operationId,omitempty" yaml:"operationId,omitempty"`
    Parameters  []Parameter           `json:"parameters,omitempty" yaml:"parameters,omitempty"`
    RequestBody *RequestBody          `json:"requestBody,omitempty" yaml:"requestBody,omitempty"`
    Responses   map[string]Response   `json:"responses" yaml:"responses"`
    Security    []SecurityRequirement `json:"security,omitempty" yaml:"security,omitempty"`
    Deprecated  bool                  `json:"deprecated,omitempty" yaml:"deprecated,omitempty"`
}

// Components holds reusable objects
type Components struct {
    Schemas         map[string]Schema         `json:"schemas,omitempty" yaml:"schemas,omitempty"`
    Responses       map[string]Response       `json:"responses,omitempty" yaml:"responses,omitempty"`
    Parameters      map[string]Parameter      `json:"parameters,omitempty" yaml:"parameters,omitempty"`
    RequestBodies   map[string]RequestBody    `json:"requestBodies,omitempty" yaml:"requestBodies,omitempty"`
    SecuritySchemes map[string]SecurityScheme `json:"securitySchemes,omitempty" yaml:"securitySchemes,omitempty"`
}
```

### 3. Validator

#### Core Interfaces

```go
// Validator validates specifications and annotations
type Validator interface {
    ValidateSpec(spec *Specification) ([]ValidationError, error)
    ValidateAnnotations(annotations []Annotation) ([]ValidationError, error)
}

// ValidationError represents a validation error
type ValidationError struct {
    Type     ErrorType
    Location Location
    Message  string
    Severity Severity
}

// Location represents error location in source
type Location struct {
    File   string
    Line   int
    Column int
}

// SchemaValidator validates JSON schemas
type SchemaValidator interface {
    ValidateSchema(schema Schema) error
    ValidateAgainstSchema(data interface{}, schema Schema) error
}

// OpenAPIValidator validates OpenAPI specifications
type OpenAPIValidator interface {
    ValidateOpenAPISpec(spec *OpenAPISpec) ([]ValidationError, error)
    ValidatePathItem(path string, item PathItem) ([]ValidationError, error)
    ValidateOperation(op Operation) ([]ValidationError, error)
}
```

### 4. Documentation Server

#### Core Interfaces

```go
// Server serves documentation and playground
type Server interface {
    Start(ctx context.Context, config ServerConfig) error
    Stop(ctx context.Context) error
}

// ServerConfig holds server configuration
type ServerConfig struct {
    Port            int
    Host            string
    StaticDir       string
    SpecPath        string
    EnableCORS      bool
    EnablePlayground bool
    TLSConfig       *TLSConfig
}

// PlaygroundHandler handles playground requests
type PlaygroundHandler interface {
    HandleRESTRequest(w http.ResponseWriter, r *http.Request)
    HandleWSConnection(w http.ResponseWriter, r *http.Request)
}

// UIRenderer renders documentation UI
type UIRenderer interface {
    RenderIndex(spec *Specification) ([]byte, error)
    RenderEndpoint(endpoint interface{}) ([]byte, error)
}
```

#### Server Architecture

```go
// HTTPServer implements the documentation server
type HTTPServer struct {
    router          *gin.Engine
    specHandler     *SpecHandler
    playgroundHandler *PlaygroundHandler
    staticHandler   http.Handler
    config          ServerConfig
}

// Routes defines server routes
func (s *HTTPServer) setupRoutes() {
    // API specification endpoints
    s.router.GET("/api/spec", s.specHandler.GetSpec)
    s.router.GET("/api/spec/openapi", s.specHandler.GetOpenAPI)
    s.router.GET("/api/spec/websocket", s.specHandler.GetWSSpec)
    
    // Playground endpoints
    s.router.POST("/api/playground/rest", s.playgroundHandler.ExecuteREST)
    s.router.GET("/api/playground/ws", s.playgroundHandler.ConnectWS)
    
    // Static files
    s.router.Static("/static", s.config.StaticDir)
    s.router.GET("/", s.serveIndex)
}
```

### 5. CLI Layer

#### Command Structure

```go
// CLI defines the command-line interface
type CLI struct {
    rootCmd *cobra.Command
    parser  Parser
    generator SpecGenerator
    validator Validator
    server  Server
}

// Commands:
// - socketeer init: Initialize project structure
// - socketeer generate: Generate specifications
// - socketeer validate: Validate annotations and specs
// - socketeer serve: Start documentation server
// - socketeer fmt: Format annotation comments
// - socketeer version: Show version information
// - socketeer config: Manage configuration
```

## Data Models

### Schema Representation

```go
// Schema represents a JSON schema
type Schema struct {
    Type        string              `json:"type,omitempty" yaml:"type,omitempty"`
    Format      string              `json:"format,omitempty" yaml:"format,omitempty"`
    Description string              `json:"description,omitempty" yaml:"description,omitempty"`
    Properties  map[string]*Schema  `json:"properties,omitempty" yaml:"properties,omitempty"`
    Items       *Schema             `json:"items,omitempty" yaml:"items,omitempty"`
    Required    []string            `json:"required,omitempty" yaml:"required,omitempty"`
    Enum        []interface{}       `json:"enum,omitempty" yaml:"enum,omitempty"`
    Example     interface{}         `json:"example,omitempty" yaml:"example,omitempty"`
    Default     interface{}         `json:"default,omitempty" yaml:"default,omitempty"`
    Minimum     *float64            `json:"minimum,omitempty" yaml:"minimum,omitempty"`
    Maximum     *float64            `json:"maximum,omitempty" yaml:"maximum,omitempty"`
    Pattern     string              `json:"pattern,omitempty" yaml:"pattern,omitempty"`
    Ref         string              `json:"$ref,omitempty" yaml:"$ref,omitempty"`
}
```

### Configuration Model

```go
// Config represents Socketeer configuration
type Config struct {
    // Parser configuration
    Parser ParserConfig `yaml:"parser"`
    
    // Generator configuration
    Generator GeneratorConfig `yaml:"generator"`
    
    // Server configuration
    Server ServerConfig `yaml:"server"`
    
    // Output configuration
    Output OutputConfig `yaml:"output"`
}

// ParserConfig holds parser settings
type ParserConfig struct {
    SourceDir       string   `yaml:"source_dir"`
    ExcludePatterns []string `yaml:"exclude_patterns"`
    IncludePatterns []string `yaml:"include_patterns"`
    Concurrency     int      `yaml:"concurrency"`
}

// GeneratorConfig holds generator settings
type GeneratorConfig struct {
    Format          string   `yaml:"format"` // openapi, asyncapi, both
    IncludeExamples bool     `yaml:"include_examples"`
    Servers         []Server `yaml:"servers"`
}

// OutputConfig holds output settings
type OutputConfig struct {
    Directory   string `yaml:"directory"`
    OpenAPIFile string `yaml:"openapi_file"`
    WSSpecFile  string `yaml:"ws_spec_file"`
    Format      string `yaml:"format"` // yaml, json, both
}
```

## Error Handling

### Error Types

```go
// ErrorType categorizes errors
type ErrorType int

const (
    ErrorTypeParser ErrorType = iota
    ErrorTypeValidator
    ErrorTypeGenerator
    ErrorTypeServer
    ErrorTypeConfig
)

// Error represents a Socketeer error
type Error struct {
    Type     ErrorType
    Code     string
    Message  string
    Location *Location
    Cause    error
}

// Error handling strategy:
// 1. Parse errors: Collect all errors, report with file locations
// 2. Validation errors: Collect all errors, categorize by severity
// 3. Generation errors: Fail fast on critical errors
// 4. Server errors: Log and continue serving
```

## Testing Strategy

### Unit Testing

```go
// Test coverage targets:
// - Parser: >85% coverage
// - Generator: >85% coverage
// - Validator: >90% coverage
// - Server: >75% coverage

// Test structure:
// - Table-driven tests for annotation parsing
// - Mock interfaces for external dependencies
// - Golden file tests for spec generation
// - Snapshot tests for UI rendering
```

### Integration Testing

```go
// Integration test scenarios:
// 1. End-to-end CLI workflows
// 2. Full parsing and generation pipeline
// 3. Server startup and API endpoints
// 4. Playground functionality

// Test fixtures:
// - Sample Go projects with annotations
// - Expected OpenAPI specifications
// - Expected WebSocket specifications
```

### Performance Testing

```go
// Performance benchmarks:
// - Parse 1000 files in <10 seconds
// - Generate spec for 500 endpoints in <5 seconds
// - Server response time <100ms for spec retrieval
// - Memory usage <500MB for large projects

// Benchmark tests:
func BenchmarkParser(b *testing.B) {
    // Benchmark parsing performance
}

func BenchmarkGenerator(b *testing.B) {
    // Benchmark generation performance
}
```

## Frontend Architecture

### UI Components

```mermaid
graph TB
    App[App Component]
    App --> Header[Header]
    App --> Sidebar[Sidebar Navigation]
    App --> Content[Content Area]
    
    Content --> RESTDocs[REST Documentation]
    Content --> WSDocs[WebSocket Documentation]
    Content --> Playground[Playground]
    
    RESTDocs --> EndpointList[Endpoint List]
    RESTDocs --> EndpointDetail[Endpoint Detail]
    
    WSDocs --> WSList[WebSocket List]
    WSDocs --> WSDetail[WebSocket Detail]
    
    Playground --> RESTPlayground[REST Playground]
    Playground --> WSPlayground[WebSocket Playground]
```

### Frontend Technology Stack

- **Framework**: Vanilla JavaScript with Web Components (no build step)
- **Styling**: CSS with CSS Variables for theming
- **State Management**: Custom event-based state management
- **WebSocket**: Native WebSocket API
- **HTTP**: Fetch API
- **Syntax Highlighting**: Prism.js or Highlight.js
- **JSON Editor**: Monaco Editor (lightweight mode) or CodeMirror

### UI Features

1. **REST API Documentation**
   - Collapsible endpoint sections grouped by tags
   - Method badges (GET, POST, etc.)
   - Request/response schema visualization
   - Try-it-out functionality with form generation

2. **WebSocket Documentation**
   - Connection details and parameters
   - Message type listing with direction indicators
   - Bidirectional flow visualization
   - Live connection testing

3. **Playground**
   - Multi-tab interface for concurrent requests
   - Request history with replay functionality
   - Response formatting and syntax highlighting
   - WebSocket message stream with filtering

4. **Theme Support**
   - Light and dark themes
   - Customizable color schemes
   - Persistent theme preference

## Migration Strategy

### Phase 1: Core Refactoring
1. Refactor parser with new interfaces
2. Implement REST annotation support
3. Add OpenAPI 3.0 generator
4. Maintain backward compatibility with existing WebSocket annotations

### Phase 2: Enhanced Features
1. Add validation layer
2. Implement configuration system
3. Add error reporting improvements
4. Enhance CLI with new commands

### Phase 3: Testing & Documentation
1. Achieve >80% test coverage
2. Write comprehensive documentation
3. Create migration guide
4. Add example projects

### Phase 4: UI Overhaul
1. Redesign documentation interface
2. Implement REST playground
3. Enhance WebSocket playground
4. Add theme support

## Performance Considerations

### Parser Optimization
- Concurrent file processing with worker pools
- AST caching for repeated parsing
- Incremental parsing for large codebases
- Memory-efficient struct analysis

### Generator Optimization
- Lazy schema generation
- Reference deduplication
- Streaming output for large specs
- Parallel component generation

### Server Optimization
- Static asset caching with ETags
- Gzip compression for spec files
- Connection pooling for WebSocket proxy
- Rate limiting for playground endpoints

## Security Considerations

### Input Validation
- Sanitize all annotation inputs
- Validate file paths to prevent directory traversal
- Limit recursion depth in type resolution
- Validate JSON/YAML payloads

### Server Security
- CORS configuration
- Rate limiting
- Request size limits
- TLS support for production deployments

### Playground Security
- Sandbox execution for REST requests
- WebSocket connection limits
- Request timeout enforcement
- No credential storage in browser

## Extensibility

### Plugin System

```go
// Plugin interface for custom annotation handlers
type AnnotationPlugin interface {
    Name() string
    SupportedAnnotations() []string
    Parse(annotation string) (interface{}, error)
    Generate(data interface{}) (interface{}, error)
}

// Plugin registration
func RegisterPlugin(plugin AnnotationPlugin) error {
    // Register custom annotation handler
}
```

### Custom Output Formats

```go
// OutputFormatter interface for custom spec formats
type OutputFormatter interface {
    Format() string
    Marshal(spec *Specification) ([]byte, error)
    Unmarshal(data []byte) (*Specification, error)
}

// Register custom formatter
func RegisterFormatter(formatter OutputFormatter) error {
    // Register custom output format
}
```

## Backward Compatibility

### Compatibility Layer
- Support existing WebSocket annotations
- Automatic migration of old annotation format
- Deprecation warnings for old syntax
- Migration tool for bulk updates

### Version Detection
- Detect annotation version from comments
- Apply appropriate parser based on version
- Provide upgrade suggestions in CLI output
