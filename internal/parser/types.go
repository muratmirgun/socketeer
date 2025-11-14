package parser

import (
	"context"
)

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
	Info          APIInfo
	RESTEndpoints []RESTEndpoint
	WSEndpoints   []WSEndpoint
	Schemas       map[string]Schema
	Errors        []ParseError
}

// FileResult contains parsed information from a single file
type FileResult struct {
	Path          string
	RESTEndpoints []RESTEndpoint
	WSEndpoints   []WSEndpoint
	Schemas       map[string]Schema
	Errors        []ParseError
}

// APIInfo holds general API information
type APIInfo struct {
	Title       string
	Version     string
	Description string
	Contact     Contact
	License     License
	Servers     []Server
}

// Contact represents contact information
type Contact struct {
	Name  string
	Email string
	URL   string
}

// License represents license information
type License struct {
	Name string
	URL  string
}

// Server represents a server configuration
type Server struct {
	URL         string
	Description string
}

// RESTEndpoint represents a REST API endpoint
type RESTEndpoint struct {
	Method      HTTPMethod
	Path        string
	Summary     string
	Description string
	Tags        []string
	Parameters  []Parameter
	RequestBody *RequestBody
	Responses   []Response
	Security    []SecurityRequirement
	Deprecated  bool
	OperationID string
}

// HTTPMethod represents HTTP methods
type HTTPMethod string

const (
	MethodGET     HTTPMethod = "GET"
	MethodPOST    HTTPMethod = "POST"
	MethodPUT     HTTPMethod = "PUT"
	MethodPATCH   HTTPMethod = "PATCH"
	MethodDELETE  HTTPMethod = "DELETE"
	MethodHEAD    HTTPMethod = "HEAD"
	MethodOPTIONS HTTPMethod = "OPTIONS"
)

// Parameter represents an API parameter
type Parameter struct {
	Name        string
	In          ParameterLocation
	Type        string
	Required    bool
	Description string
	Example     interface{}
	Schema      *Schema
}

// ParameterLocation indicates where the parameter is located
type ParameterLocation string

const (
	LocationPath   ParameterLocation = "path"
	LocationQuery  ParameterLocation = "query"
	LocationHeader ParameterLocation = "header"
	LocationCookie ParameterLocation = "cookie"
)

// RequestBody represents a request body
type RequestBody struct {
	Description string
	Required    bool
	Content     map[string]MediaType
}

// MediaType represents a media type with schema
type MediaType struct {
	Schema  *Schema
	Example interface{}
}

// Response represents an API response
type Response struct {
	StatusCode  int
	Description string
	Content     map[string]MediaType
	Headers     map[string]Header
}

// Header represents a response header
type Header struct {
	Description string
	Schema      *Schema
}

// SecurityRequirement represents a security requirement
type SecurityRequirement struct {
	Name   string
	Scopes []string
}

// WSEndpoint represents a WebSocket endpoint
type WSEndpoint struct {
	Path             string
	Summary          string
	Description      string
	Tags             []string
	Group            string
	ConnectionParams []Parameter
	Messages         []WSMessage
	OnConnect        *EventHandler
	OnDisconnect     *EventHandler
	OnError          *EventHandler
	Subprotocols     []string
	Security         []SecurityRequirement
}

// WSMessage represents a WebSocket message type
type WSMessage struct {
	Type           string
	Direction      MessageDirection
	Description    string
	Schema         *Schema
	Examples       []interface{}
	Errors         []ErrorResponse
	Acknowledgment bool
}

// MessageDirection indicates message flow direction
type MessageDirection int

const (
	DirectionSend MessageDirection = iota
	DirectionReceive
	DirectionBidirectional
)

// EventHandler represents a lifecycle event handler
type EventHandler struct {
	Description string
	Schema      *Schema
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Code        string
	Description string
	Schema      *Schema
}

// Schema represents a JSON schema
type Schema struct {
	Type                 string
	Format               string
	Description          string
	Properties           map[string]*Schema
	Items                *Schema
	Required             []string
	Enum                 []interface{}
	Example              interface{}
	Default              interface{}
	Minimum              *float64
	Maximum              *float64
	MinLength            *int
	MaxLength            *int
	Pattern              string
	AdditionalProperties interface{}
	Ref                  string
	AllOf                []*Schema
	AnyOf                []*Schema
	OneOf                []*Schema
}

// ParseError represents a parsing error with location information
type ParseError struct {
	Type     ErrorType
	Location Location
	Message  string
	Severity Severity
}

// ErrorType categorizes errors
type ErrorType int

const (
	ErrorTypeParser ErrorType = iota
	ErrorTypeValidator
	ErrorTypeGenerator
	ErrorTypeServer
	ErrorTypeConfig
)

// Severity indicates error severity
type Severity int

const (
	SeverityError Severity = iota
	SeverityWarning
	SeverityInfo
)

// Location represents error location in source
type Location struct {
	File   string
	Line   int
	Column int
}

// Error implements the error interface for ParseError
func (e ParseError) Error() string {
	return e.Message
}
