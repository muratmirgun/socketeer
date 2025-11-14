package parser

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// ResponseParser handles parsing of response annotations
type ResponseParser struct {
	resolver TypeResolver
}

// NewResponseParser creates a new response parser
func NewResponseParser(resolver TypeResolver) *ResponseParser {
	return &ResponseParser{
		resolver: resolver,
	}
}

// ParseResponses extracts all responses from annotations
func (p *ResponseParser) ParseResponses(annotations []Annotation) ([]Response, error) {
	var responses []Response
	var errors []error

	for _, ann := range annotations {
		if ann.Type == AnnotationResponse {
			response, err := p.ParseResponse(ann)
			if err != nil {
				errors = append(errors, fmt.Errorf("response error at %s:%d: %w", ann.Location.File, ann.Location.Line, err))
			} else {
				responses = append(responses, response)
			}
		}
	}

	if len(errors) > 0 {
		return responses, fmt.Errorf("response parsing errors: %v", errors)
	}

	// Validate that we have at least one response
	if len(responses) == 0 {
		return responses, fmt.Errorf("at least one @Response annotation is required")
	}

	return responses, nil
}

// ParseResponse parses a single @Response annotation
func (p *ResponseParser) ParseResponse(ann Annotation) (Response, error) {
	response := Response{
		Content: make(map[string]MediaType),
		Headers: make(map[string]Header),
	}

	// Parse status code (required)
	statusCodeStr, ok := ann.Fields["statusCode"]
	if !ok || statusCodeStr == "" {
		return response, fmt.Errorf("response status code is required")
	}

	statusCode, err := strconv.Atoi(statusCodeStr)
	if err != nil {
		return response, fmt.Errorf("invalid status code: %w", err)
	}

	if statusCode < 100 || statusCode > 599 {
		return response, fmt.Errorf("status code must be between 100 and 599, got %d", statusCode)
	}

	response.StatusCode = statusCode

	// Parse description
	if desc, ok := ann.Fields["description"]; ok && desc != "" {
		response.Description = desc
	} else {
		// Use default description based on status code
		response.Description = getDefaultResponseDescription(statusCode)
	}

	// Parse schema if provided
	if schemaRef, ok := ann.Fields["schema"]; ok && schemaRef != "" {
		schema, err := p.parseResponseSchema(schemaRef, ann.Fields)
		if err != nil {
			return response, fmt.Errorf("failed to parse response schema: %w", err)
		}

		// Determine content type
		contentType := "application/json"
		if ct, ok := ann.Fields["contentType"]; ok {
			contentType = ct
		}

		mediaType := MediaType{
			Schema: schema,
		}

		// Add example if provided
		if example, ok := ann.Fields["example"]; ok {
			parsedExample, err := p.parseResponseExample(example)
			if err == nil {
				mediaType.Example = parsedExample
			}
		}

		response.Content[contentType] = mediaType
	}

	// Parse response headers if provided
	if headersStr, ok := ann.Fields["headers"]; ok && headersStr != "" {
		headers, err := p.parseResponseHeaders(headersStr)
		if err != nil {
			return response, fmt.Errorf("failed to parse response headers: %w", err)
		}
		response.Headers = headers
	}

	return response, nil
}

// parseResponseSchema parses the schema from the response annotation
func (p *ResponseParser) parseResponseSchema(value string, fields map[string]string) (*Schema, error) {
	value = strings.TrimSpace(value)

	// Check if it's inline JSON schema
	if strings.HasPrefix(value, "{") {
		return p.parseInlineJSONSchema(value)
	}

	// Check if it's a struct reference
	if isStructReference(value) {
		return p.parseStructReference(value)
	}

	// Check if it's a primitive type
	if isPrimitiveType(value) {
		schema, err := createSchemaFromType(value)
		if err != nil {
			return nil, err
		}
		return &schema, nil
	}

	// Default to struct reference
	return p.parseStructReference(value)
}

// parseInlineJSONSchema parses an inline JSON schema
func (p *ResponseParser) parseInlineJSONSchema(jsonStr string) (*Schema, error) {
	var schema Schema
	if err := json.Unmarshal([]byte(jsonStr), &schema); err != nil {
		return nil, fmt.Errorf("invalid JSON schema: %w", err)
	}
	return &schema, nil
}

// parseStructReference creates a schema reference for a struct type
func (p *ResponseParser) parseStructReference(structName string) (*Schema, error) {
	// Remove package prefix if present (e.g., "dto.User" -> "User")
	parts := strings.Split(structName, ".")
	typeName := parts[len(parts)-1]

	schema := &Schema{
		Ref: "#/components/schemas/" + typeName,
	}

	return schema, nil
}

// parseResponseExample parses an example value for the response
func (p *ResponseParser) parseResponseExample(example string) (interface{}, error) {
	example = strings.TrimSpace(example)

	// Try to parse as JSON
	if strings.HasPrefix(example, "{") || strings.HasPrefix(example, "[") {
		var result interface{}
		if err := json.Unmarshal([]byte(example), &result); err != nil {
			return nil, fmt.Errorf("invalid JSON example: %w", err)
		}
		return result, nil
	}

	// Return as string
	return example, nil
}

// parseResponseHeaders parses response headers from a string
// Format: "header1:type1,header2:type2"
func (p *ResponseParser) parseResponseHeaders(headersStr string) (map[string]Header, error) {
	headers := make(map[string]Header)

	// Split by comma
	parts := strings.Split(headersStr, ",")
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}

		// Split by colon
		headerParts := strings.SplitN(part, ":", 2)
		if len(headerParts) != 2 {
			return nil, fmt.Errorf("invalid header format: %s (expected name:type)", part)
		}

		headerName := strings.TrimSpace(headerParts[0])
		headerType := strings.TrimSpace(headerParts[1])

		schema, err := createSchemaFromType(headerType)
		if err != nil {
			return nil, fmt.Errorf("invalid header type for %s: %w", headerName, err)
		}

		headers[headerName] = Header{
			Schema: &schema,
		}
	}

	return headers, nil
}

// ValidateResponse validates a response
func (p *ResponseParser) ValidateResponse(response Response) error {
	if response.StatusCode < 100 || response.StatusCode > 599 {
		return fmt.Errorf("invalid status code: %d", response.StatusCode)
	}

	if response.Description == "" {
		return fmt.Errorf("response description is required")
	}

	// Validate content schemas
	for contentType, mediaType := range response.Content {
		if contentType == "" {
			return fmt.Errorf("content type cannot be empty")
		}

		if mediaType.Schema == nil {
			return fmt.Errorf("media type %s must have a schema", contentType)
		}

		if err := validateSchema(mediaType.Schema); err != nil {
			return fmt.Errorf("invalid schema for content type %s: %w", contentType, err)
		}
	}

	// Validate headers
	for headerName, header := range response.Headers {
		if headerName == "" {
			return fmt.Errorf("header name cannot be empty")
		}

		if header.Schema == nil {
			return fmt.Errorf("header %s must have a schema", headerName)
		}
	}

	return nil
}

// ResponseGroup groups responses by status code category
type ResponseGroup struct {
	Success       []Response // 2xx
	Redirection   []Response // 3xx
	ClientError   []Response // 4xx
	ServerError   []Response // 5xx
	Informational []Response // 1xx
}

// NewResponseGroup creates a new response group
func NewResponseGroup() *ResponseGroup {
	return &ResponseGroup{
		Success:       []Response{},
		Redirection:   []Response{},
		ClientError:   []Response{},
		ServerError:   []Response{},
		Informational: []Response{},
	}
}

// Add adds a response to the appropriate group
func (g *ResponseGroup) Add(response Response) {
	switch {
	case response.StatusCode >= 100 && response.StatusCode < 200:
		g.Informational = append(g.Informational, response)
	case response.StatusCode >= 200 && response.StatusCode < 300:
		g.Success = append(g.Success, response)
	case response.StatusCode >= 300 && response.StatusCode < 400:
		g.Redirection = append(g.Redirection, response)
	case response.StatusCode >= 400 && response.StatusCode < 500:
		g.ClientError = append(g.ClientError, response)
	case response.StatusCode >= 500 && response.StatusCode < 600:
		g.ServerError = append(g.ServerError, response)
	}
}

// All returns all responses as a single slice
func (g *ResponseGroup) All() []Response {
	all := make([]Response, 0)
	all = append(all, g.Informational...)
	all = append(all, g.Success...)
	all = append(all, g.Redirection...)
	all = append(all, g.ClientError...)
	all = append(all, g.ServerError...)
	return all
}

// HasSuccessResponse checks if there's at least one success response
func (g *ResponseGroup) HasSuccessResponse() bool {
	return len(g.Success) > 0
}

// GetResponse retrieves a response by status code
func (g *ResponseGroup) GetResponse(statusCode int) (Response, bool) {
	for _, resp := range g.All() {
		if resp.StatusCode == statusCode {
			return resp, true
		}
	}
	return Response{}, false
}

// ResponseBuilder helps build responses programmatically
type ResponseBuilder struct {
	response Response
	resolver TypeResolver
}

// NewResponseBuilder creates a new response builder
func NewResponseBuilder(statusCode int, resolver TypeResolver) *ResponseBuilder {
	return &ResponseBuilder{
		response: Response{
			StatusCode:  statusCode,
			Description: getDefaultResponseDescription(statusCode),
			Content:     make(map[string]MediaType),
			Headers:     make(map[string]Header),
		},
		resolver: resolver,
	}
}

// WithDescription sets the description
func (b *ResponseBuilder) WithDescription(description string) *ResponseBuilder {
	b.response.Description = description
	return b
}

// WithSchema sets the schema for a content type
func (b *ResponseBuilder) WithSchema(contentType string, schema *Schema) *ResponseBuilder {
	b.response.Content[contentType] = MediaType{
		Schema: schema,
	}
	return b
}

// WithStructReference sets a struct reference as the schema
func (b *ResponseBuilder) WithStructReference(contentType string, structName string) *ResponseBuilder {
	schema := &Schema{
		Ref: "#/components/schemas/" + structName,
	}
	b.response.Content[contentType] = MediaType{
		Schema: schema,
	}
	return b
}

// WithExample adds an example to a content type
func (b *ResponseBuilder) WithExample(contentType string, example interface{}) *ResponseBuilder {
	if mediaType, ok := b.response.Content[contentType]; ok {
		mediaType.Example = example
		b.response.Content[contentType] = mediaType
	}
	return b
}

// WithHeader adds a response header
func (b *ResponseBuilder) WithHeader(name string, headerType string, description string) *ResponseBuilder {
	schema, _ := createSchemaFromType(headerType)
	b.response.Headers[name] = Header{
		Description: description,
		Schema:      &schema,
	}
	return b
}

// Build returns the built response
func (b *ResponseBuilder) Build() Response {
	return b.response
}
