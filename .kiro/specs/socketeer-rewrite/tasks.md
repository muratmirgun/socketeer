# Implementation Plan

- [x] 1. Refactor core parser architecture
  - Create new parser interfaces and base types
  - Implement concurrent file scanning with worker pools
  - Add AST analysis utilities for Go code parsing
  - _Requirements: 1.1, 1.2, 1.3, 4.1, 4.2, 4.3, 4.4, 4.5, 15.1, 15.2_

- [x] 1.1 Create parser package interfaces and types
  - Define Parser, AnnotationExtractor, and TypeResolver interfaces
  - Create ParseConfig, ParseResult, and related data structures
  - Implement error types for parser errors with location tracking
  - _Requirements: 1.1, 1.2, 1.3, 1.4_

- [x] 1.2 Implement AST-based file scanner
  - Create FileScanner that walks directory trees with configurable patterns
  - Implement concurrent file processing with worker pool pattern
  - Add progress tracking and cancellation support via context
  - _Requirements: 4.5, 15.1, 15.2_

- [x] 1.3 Build annotation extraction engine
  - Implement AnnotationExtractor for parsing comment blocks
  - Add syntax validation for annotation format
  - Create annotation registry for supported annotation types
  - _Requirements: 1.1, 1.2, 1.3, 1.4_

- [x] 1.4 Implement type resolution system
  - Create TypeResolver for converting Go types to JSON schemas
  - Add support for nested structs, arrays, maps, and custom types
  - Implement struct field tag parsing (json, yaml, validate)
  - Handle embedded structs and type aliases
  - _Requirements: 4.1, 4.2, 4.3, 4.4_

- [x] 1.5 Write parser unit tests
  - Test annotation extraction with various comment formats
  - Test type resolution for complex Go types
  - Test concurrent file scanning performance
  - Test error handling and location tracking
  - _Requirements: 10.1, 10.3_

- [x] 2. Implement REST API annotation support
  - Add REST annotation types and parsers
  - Implement HTTP method detection and route parsing
  - Add parameter extraction (path, query, header, body)
  - Create response schema parsing
  - _Requirements: 2.1, 2.2, 2.3, 2.4, 2.5_

- [x] 2.1 Define REST annotation structures
  - Create RESTAnnotations struct with all supported fields
  - Define Parameter, Response, and Security types
  - Implement annotation validation rules
  - _Requirements: 2.1, 2.2, 2.3, 2.4_

- [x] 2.2 Implement HTTP method and route parsing
  - Parse @GET, @POST, @PUT, @PATCH, @DELETE, @HEAD, @OPTIONS annotations
  - Extract route paths with parameter placeholders
  - Validate route syntax and parameter naming
  - _Requirements: 2.1_

- [x] 2.3 Implement parameter extraction
  - Parse @PathParam, @QueryParam, @HeaderParam, @CookieParam annotations
  - Extract parameter types, requirements, and descriptions
  - Generate parameter schemas with validation rules
  - _Requirements: 2.2_

- [x] 2.4 Implement request body parsing
  - Parse @Body annotations with struct references
  - Resolve struct types to JSON schemas
  - Support inline JSON schema definitions
  - Add content type specifications
  - _Requirements: 2.3_

- [x] 2.5 Implement response schema parsing
  - Parse @Response annotations with status codes
  - Extract response schemas and descriptions
  - Support multiple response types per endpoint
  - Add response header definitions
  - _Requirements: 2.4_

- [x] 2.6 Implement security annotation parsing
  - Parse @Security annotations for auth schemes
  - Support Bearer, Basic, API Key, and OAuth2
  - Add security requirement definitions
  - _Requirements: 2.5_

- [x] 2.7 Write REST annotation parser tests
  - Test all HTTP method annotations
  - Test parameter extraction for all parameter types
  - Test request body and response parsing
  - Test security annotation parsing
  - _Requirements: 10.1, 10.3_

- [x] 3. Enhance WebSocket annotation support
  - Extend existing WebSocket annotation parsing
  - Add lifecycle event annotations
  - Implement bidirectional message flow support
  - Add subprotocol and authentication support
  - _Requirements: 3.1, 3.2, 3.3, 3.4, 3.5_

- [x] 3.1 Extend WebSocket annotation structures
  - Update WSAnnotations with new fields
  - Add OnConnect, OnDisconnect, OnError event handlers
  - Define MessageDirection enum and bidirectional support
  - _Requirements: 3.1, 3.2_

- [x] 3.2 Implement lifecycle event parsing
  - Parse @OnConnect, @OnDisconnect, @OnError annotations
  - Extract event handler schemas and descriptions
  - Add event parameter definitions
  - _Requirements: 3.1_

- [x] 3.3 Implement message direction handling
  - Parse @Send, @Receive, @Bidirectional annotations
  - Support grouped message definitions
  - Add message acknowledgment patterns
  - _Requirements: 3.2, 3.5_

- [x] 3.4 Implement subprotocol and auth parsing
  - Parse @Subprotocol annotations
  - Add WebSocket-specific security annotations
  - Support connection parameter authentication
  - _Requirements: 3.3, 3.4_

- [x] 3.5 Write WebSocket annotation parser tests
  - Test lifecycle event parsing
  - Test bidirectional message flows
  - Test subprotocol and authentication
  - Test backward compatibility with existing annotations
  - _Requirements: 10.1, 10.3_

- [x] 4. Build OpenAPI 3.0 generator
  - Create OpenAPI specification builder
  - Implement path and operation generation
  - Add component schema generation
  - Implement specification validation
  - _Requirements: 5.1, 5.2, 5.3, 5.4, 5.5_

- [x] 4.1 Create OpenAPI spec builder
  - Define OpenAPISpec structure matching OpenAPI 3.0 schema
  - Implement Info, Server, and Tag generation
  - Create PathItem and Operation builders
  - _Requirements: 5.1, 5.2, 5.3_

- [x] 4.2 Implement path generation
  - Convert REST endpoints to OpenAPI paths
  - Generate operations for each HTTP method
  - Add parameter definitions to operations
  - Include request body and response schemas
  - _Requirements: 5.3_

- [x] 4.3 Implement component generation
  - Extract reusable schemas to components section
  - Generate schema references ($ref) for reused types
  - Create security scheme definitions
  - Add reusable parameter and response definitions
  - _Requirements: 5.4_

- [x] 4.4 Implement OpenAPI validation
  - Validate generated spec against OpenAPI 3.0 schema
  - Check for required fields and valid values
  - Validate schema references and circular dependencies
  - _Requirements: 5.5, 11.5_

- [x] 4.5 Implement YAML and JSON output
  - Add YAML marshaling for OpenAPI spec
  - Add JSON marshaling for OpenAPI spec
  - Support pretty-printing and compact formats
  - _Requirements: 5.1, 5.2_

- [x] 4.6 Write OpenAPI generator tests
  - Test path and operation generation
  - Test component schema generation
  - Test specification validation
  - Test YAML and JSON output formats
  - _Requirements: 10.1, 10.3_

- [x] 5. Build WebSocket spec generator
  - Create WebSocket specification format
  - Implement message flow generation
  - Add connection detail generation
  - Support AsyncAPI format option
  - _Requirements: 6.1, 6.2, 6.3, 6.4, 6.5_

- [x] 5.1 Define WebSocket spec format
  - Create WSSpec structure for WebSocket documentation
  - Define message flow representation
  - Add connection lifecycle documentation
  - _Requirements: 6.1, 6.2_

- [x] 5.2 Implement message flow generation
  - Generate bidirectional message flow diagrams
  - Document message sequences and acknowledgments
  - Add message schema definitions
  - _Requirements: 6.2, 6.3_

- [x] 5.3 Implement connection detail generation
  - Generate connection parameter documentation
  - Add authentication and authorization details
  - Document subprotocol negotiation
  - _Requirements: 6.4_

- [x] 5.4 Add example payload generation
  - Generate example payloads for all message types
  - Use struct field examples when available
  - Create realistic default examples
  - _Requirements: 6.5_

- [x] 5.5 Implement YAML and JSON output
  - Add YAML marshaling for WebSocket spec
  - Add JSON marshaling for WebSocket spec
  - Support pretty-printing and compact formats
  - _Requirements: 6.1, 6.2_

- [x] 5.6 Write WebSocket generator tests
  - Test message flow generation
  - Test connection detail generation
  - Test example payload generatio
İŞn
  - Test YAML and JSON output formats
  - _Requirements: 10.1, 10.3_

- [x] 6. Implement validation layer
  - Create validator interfaces and implementations
  - Add annotation syntax validation
  - Implement schema validation
  - Add OpenAPI spec validation
  - _Requirements: 11.1, 11.2, 11.4, 11.5_

- [x] 6.1 Create validator interfaces
  - Define Validator, SchemaValidator, and OpenAPIValidator interfaces
  - Create ValidationError structure with location tracking
  - Implement error severity levels
  - _Requirements: 11.1, 11.2_

- [x] 6.2 Implement annotation validation
  - Validate annotation syntax and format
  - Check for required annotation fields
  - Validate annotation value types
  - Report errors with file location and line number
  - _Requirements: 11.1, 11.4_

- [x] 6.3 Implement schema validation
  - Validate JSON schema structure
  - Check schema references and circular dependencies
  - Validate schema constraints (min, max, pattern, etc.)
  - _Requirements: 11.4, 11.5_

- [x] 6.4 Implement OpenAPI validation
  - Validate OpenAPI spec against schema
  - Check path and operation definitions
  - Validate component references
  - _Requirements: 11.5_

- [x] 6.5 Write validator tests
  - Test annotation syntax validation
  - Test schema validation with various edge cases
  - Test OpenAPI spec validation
  - Test error reporting with locations
  - _Requirements: 10.1, 10.3_

- [ ] 7. Build configuration system
  - Create configuration structures
  - Implement config file loading (YAML)
  - Add environment variable support
  - Implement flag precedence logic
  - _Requirements: 12.1, 12.2, 12.3, 12.4, 12.5_

- [x] 7.1 Define configuration structures
  - Create Config, ParserConfig, GeneratorConfig, ServerConfig types
  - Define OutputConfig for file generation settings
  - Add validation for configuration values
  - _Requirements: 12.1, 12.2, 12.3_

- [x] 7.2 Implement config file loading
  - Load configuration from YAML file (.socketeer.yaml)
  - Support project-level and user-level config files
  - Merge configurations with proper precedence
  - _Requirements: 12.3, 12.4_

- [x] 7.3 Implement environment variable support
  - Parse SOCKETEER_* environment variables
  - Map environment variables to config fields
  - Apply environment variable overrides
  - _Requirements: 12.2, 12.4_

- [x] 7.4 Implement flag precedence
  - Apply configuration in order: file < env < flags
  - Validate final merged configuration
  - Report configuration errors clearly
  - _Requirements: 12.4, 12.5_

- [x] 7.5 Write configuration tests
  - Test YAML config file loading
  - Test environment variable parsing
  - Test flag precedence logic
  - Test configuration validation
  - _Requirements: 10.1, 10.3_

- [x] 8. Enhance CLI commands
  - Refactor existing commands with new architecture
  - Add validate command
  - Add fmt command for annotation formatting
  - Add config command for configuration management
  - Improve error reporting and output
  - _Requirements: 11.3, 14.1, 14.2, 14.3, 14.4, 14.5_

- [x] 8.1 Refactor generate command
  - Integrate new parser and generator
  - Add support for REST and WebSocket generation
  - Support multiple output formats
  - Add progress reporting
  - _Requirements: 14.1_

- [x] 8.2 Refactor serve command
  - Integrate new server implementation
  - Add configuration support
  - Improve startup logging
  - _Requirements: 14.1_

- [x] 8.3 Implement validate command
  - Add validation-only mode
  - Report all validation errors
  - Support JSON error output
  - Exit with appropriate status codes
  - _Requirements: 14.2, 14.4_

- [x] 8.4 Implement fmt command
  - Format annotation comments
  - Fix common annotation syntax issues
  - Support dry-run mode
  - _Requirements: 11.3_

- [x] 8.5 Implement config command
  - Show current configuration
  - Validate configuration files
  - Generate default configuration
  - _Requirements: 12.5_

- [x] 8.6 Improve error reporting
  - Add colored output for errors and warnings
  - Support JSON error output for CI/CD
  - Add silent mode flag
  - Improve error messages with suggestions
  - _Requirements: 11.3, 14.4, 14.5_

- [x] 8.7 Write CLI integration tests
  - Test all CLI commands end-to-end
  - Test error handling and exit codes
  - Test configuration loading
  - Test output formats
  - _Requirements: 10.2, 10.4_

- [ ] 9. Build documentation server
  - Create HTTP server with Gin
  - Implement spec serving endpoints
  - Add static file serving
  - Implement CORS support
  - _Requirements: 7.1, 7.2, 7.3, 7.4, 15.4, 15.5_

- [x] 9.1 Create HTTP server structure
  - Set up Gin router with middleware
  - Implement ServerConfig handling
  - Add graceful shutdown support
  - _Requirements: 7.1_

- [x] 9.2 Implement spec serving endpoints
  - Add /api/spec endpoint for combined spec
  - Add /api/spec/openapi for OpenAPI spec
  - Add /api/spec/websocket for WebSocket spec
  - Support YAML and JSON content negotiation
  - _Requirements: 7.2, 7.3_

- [x] 9.3 Implement static file serving
  - Serve documentation UI files
  - Add caching headers for static assets
  - Implement gzip compression
  - _Requirements: 15.4, 15.5_

- [x] 9.4 Implement CORS support
  - Add configurable CORS middleware
  - Support preflight requests
  - Add CORS configuration options
  - _Requirements: 7.1_

- [x] 9.5 Add middleware integration
  - Create Gin middleware for embedding in existing apps
  - Support custom route prefixes
  - Add configuration options for middleware
  - _Requirements: 7.1_

- [x] 9.6 Write server tests
  - Test all API endpoints
  - Test static file serving
  - Test CORS functionality
  - Test middleware integration
  - _Requirements: 10.1, 10.3_

- [x] 10. Build REST playground backend
  - Implement REST request proxy
  - Add request validation
  - Implement response formatting
  - Add request history storage
  - _Requirements: 8.1, 8.2, 8.3, 8.4_

- [x] 10.1 Implement REST proxy endpoint
  - Create /api/playground/rest endpoint
  - Parse and validate incoming requests
  - Execute HTTP requests to target servers
  - Return formatted responses
  - _Requirements: 8.1, 8.2_

- [x] 10.2 Implement request validation
  - Validate requests against OpenAPI schemas
  - Check required parameters and headers
  - Validate request body schemas
  - _Requirements: 8.3_

- [x] 10.3 Implement response formatting
  - Format response body with syntax highlighting
  - Extract and display response headers
  - Show response timing information
  - _Requirements: 8.2_

- [x] 10.4 Implement request history
  - Store request history in memory
  - Add endpoints to retrieve history
  - Support history clearing
  - _Requirements: 8.4_

- [x] 10.5 Write REST playground tests
  - Test request proxying
  - Test request validation
  - Test response formatting
  - Test history management
  - _Requirements: 10.1, 10.3_

- [x] 11. Build WebSocket playground backend
  - Implement WebSocket proxy
  - Add connection management
  - Implement message validation
  - Add connection lifecycle tracking
  - _Requirements: 9.1, 9.2, 9.3, 9.4, 9.5_

- [x] 11.1 Implement WebSocket proxy endpoint
  - Create /api/playground/ws endpoint
  - Upgrade HTTP connections to WebSocket
  - Proxy messages between client and target server
  - _Requirements: 9.1_

- [x] 11.2 Implement connection management
  - Track active WebSocket connections
  - Support multiple concurrent connections
  - Add connection limits and timeouts
  - _Requirements: 9.4_

- [x] 11.3 Implement message validation
  - Validate outgoing messages against schemas
  - Check message format and structure
  - Report validation errors to client
  - _Requirements: 9.2_

- [x] 11.4 Implement lifecycle tracking
  - Track connection events (connect, disconnect, error)
  - Display lifecycle events in playground
  - Add connection statistics
  - _Requirements: 9.5_

- [x] 11.5 Write WebSocket playground tests
  - Test WebSocket proxying
  - Test connection management
  - Test message validation
  - Test lifecycle tracking
  - _Requirements: 10.1, 10.3_

- [x] 12. Build documentation UI
  - Create HTML/CSS/JS structure
  - Implement REST API documentation view
  - Implement WebSocket documentation view
  - Add navigation and search
  - _Requirements: 7.2, 7.3, 7.4, 7.5_

- [x] 12.1 Create UI base structure
  - Build HTML template with semantic structure
  - Create CSS with theme variables
  - Set up JavaScript module structure
  - _Requirements: 7.1, 7.5_

- [x] 12.2 Implement REST documentation view
  - Create endpoint list with grouping by tags
  - Build expandable endpoint detail sections
  - Add method badges and status indicators
  - Display request/response schemas
  - _Requirements: 7.2_

- [x] 12.3 Implement WebSocket documentation view
  - Create WebSocket endpoint list
  - Build connection detail sections
  - Display message type listings
  - Show bidirectional flow indicators
  - _Requirements: 7.3_

- [x] 12.4 Implement navigation and search
  - Add sidebar navigation with endpoint tree
  - Implement search functionality
  - Add tag filtering
  - Support deep linking to endpoints
  - _Requirements: 7.4_

- [x] 12.5 Implement syntax highlighting
  - Integrate Prism.js or Highlight.js
  - Add JSON and YAML highlighting
  - Support code copying
  - _Requirements: 7.4_

- [x] 13. Build REST playground UI
  - Create request form interface
  - Implement response display
  - Add request history UI
  - Implement authentication management
  - _Requirements: 8.1, 8.2, 8.3, 8.4, 8.5_

- [x] 13.1 Create request form interface
  - Build dynamic form based on endpoint schema
  - Add parameter input fields
  - Implement request body editor
  - Add header management
  - _Requirements: 8.1_

- [x] 13.2 Implement response display
  - Show response status and timing
  - Display response headers
  - Format response body with syntax highlighting
  - _Requirements: 8.2_

- [x] 13.3 Implement request history
  - Display request history list
  - Support history replay
  - Add history search and filtering
  - _Requirements: 8.4_

- [x] 13.4 Implement authentication management
  - Add auth token input
  - Support multiple auth schemes
  - Persist auth tokens in session storage
  - _Requirements: 8.5_

- [x] 14. Build WebSocket playground UI
  - Create connection interface
  - Implement message sending UI
  - Build message stream display
  - Add connection status indicators
  - _Requirements: 9.1, 9.2, 9.3, 9.4, 9.5_

- [x] 14.1 Create connection interface
  - Build connection form with parameters
  - Add connect/disconnect controls
  - Display connection status
  - _Requirements: 9.1_

- [x] 14.2 Implement message sending UI
  - Create message type selector
  - Build message payload editor
  - Add send button with validation
  - _Requirements: 9.2_

- [x] 14.3 Build message stream display
  - Show messages in chronological order
  - Display message direction indicators
  - Add timestamps to messages
  - Support message filtering
  - _Requirements: 9.3_

- [x] 14.4 Implement multi-connection support
  - Support multiple concurrent connections
  - Add connection tabs or panels
  - Show connection statistics
  - _Requirements: 9.4_

- [x] 14.5 Implement lifecycle event display
  - Show connect/disconnect events
  - Display error events
  - Add event filtering
  - _Requirements: 9.5_

- [x] 15. Implement theme support
  - Create CSS theme system
  - Implement light theme
  - Implement dark theme
  - Add theme switcher
  - _Requirements: 7.5_

- [x] 15.1 Create theme system
  - Define CSS variables for theming
  - Create theme switching mechanism
  - Implement theme persistence
  - _Requirements: 7.5_

- [x] 15.2 Implement light theme
  - Design light color scheme
  - Apply theme to all UI components
  - Ensure accessibility (contrast ratios)
  - _Requirements: 7.5_

- [x] 15.3 Implement dark theme
  - Design dark color scheme
  - Apply theme to all UI components
  - Ensure accessibility (contrast ratios)
  - _Requirements: 7.5_

- [x] 15.4 Add theme switcher
  - Create theme toggle button
  - Persist theme preference
  - Support system theme detection
  - _Requirements: 7.5_

- [x] 16. Add comprehensive test coverage
  - Write unit tests for all packages
  - Create integration tests for workflows
  - Add benchmark tests for performance
  - Set up coverage reporting
  - _Requirements: 10.1, 10.2, 10.3, 10.4, 10.5_

- [x] 16.1 Write parser package tests
  - Test file scanning and AST parsing
  - Test annotation extraction
  - Test type resolution
  - Achieve >85% coverage
  - _Requirements: 10.1, 10.3_

- [x] 16.2 Write generator package tests
  - Test OpenAPI generation
  - Test WebSocket spec generation
  - Test schema generation
  - Achieve >85% coverage
  - _Requirements: 10.1, 10.3_

- [x] 16.3 Write validator package tests
  - Test annotation validation
  - Test schema validation
  - Test OpenAPI validation
  - Achieve >90% coverage
  - _Requirements: 10.1, 10.3_

- [ ] 16.4 Write server package tests
  - Test HTTP endpoints
  - Test playground functionality
  - Test middleware integration
  - Achieve >75% coverage
  - _Requirements: 10.1, 10.3_

- [ ] 16.5 Create integration tests
  - Test end-to-end CLI workflows
  - Test full parsing and generation pipeline
  - Test server startup and API functionality
  - Achieve >70% coverage
  - _Requirements: 10.2, 10.4_

- [ ] 16.6 Add benchmark tests
  - Benchmark parser performance
  - Benchmark generator performance
  - Benchmark server response times
  - Verify performance requirements
  - _Requirements: 15.1, 15.2, 15.3, 15.4, 15.5_

- [ ] 16.7 Set up coverage reporting
  - Configure coverage tools
  - Generate HTML coverage reports
  - Add coverage badges to README
  - Set up CI coverage checks
  - _Requirements: 10.5_

- [-] 17. Create documentation and examples
  - Write comprehensive README
  - Create annotation reference guide
  - Add example projects
  - Write migration guide
  - Create CONTRIBUTING guide
  - _Requirements: 13.2, 13.3, 13.4, 13.5_

- [x] 17.1 Update README
  - Document new features and capabilities
  - Add installation and quick start guide
  - Include REST and WebSocket examples
  - Add configuration documentation
  - _Requirements: 13.2_

- [x] 17.2 Create annotation reference
  - Document all supported annotations
  - Provide examples for each annotation
  - Add best practices guide
  - _Requirements: 13.2_

- [x] 17.3 Create example projects
  - Build REST API example
  - Build WebSocket API example
  - Build combined REST + WebSocket example
  - Add example with authentication
  - _Requirements: 13.2_

- [x] 17.4 Write migration guide
  - Document breaking changes
  - Provide migration steps
  - Add automated migration tool
  - _Requirements: 13.5_

- [ ] 17.5 Create CONTRIBUTING guide
  - Document development setup
  - Explain project structure
  - Add testing guidelines
  - Include code style guide
  - _Requirements: 13.4, 13.5_

- [x] 18. Set up CI/CD and release process
  - Configure GitHub Actions
  - Add automated testing
  - Set up code coverage reporting
  - Configure automated releases
  - _Requirements: 14.1, 14.2, 14.3, 14.4, 14.5_

- [x] 18.1 Configure GitHub Actions
  - Set up test workflow
  - Add linting workflow
  - Configure build workflow
  - _Requirements: 14.1_

- [x] 18.2 Add automated testing
  - Run unit tests on PR
  - Run integration tests on PR
  - Add test result reporting
  - _Requirements: 14.1_

- [x] 18.3 Set up coverage reporting
  - Integrate coverage tools
  - Upload coverage to Codecov
  - Add coverage checks to PR
  - _Requirements: 10.5_

- [x] 18.4 Configure automated releases
  - Set up GoReleaser
  - Configure release workflow
  - Add changelog generation
  - _Requirements: 13.5_
