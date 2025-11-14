package parser

import (
	"encoding/json"
	"fmt"
	"strings"
)

// RequestBodyParser handles parsing of request body annotations
type RequestBodyParser struct {
	resolver TypeResolver
}

// NewRequestBodyParser creates a new request body parser
func NewRequestBodyParser(resolver TypeResolver) *RequestBodyParser {
	return &RequestBodyParser{
		resolver: resolver,
	}
}

// ParseRequestBody extracts request body from annotations
func (p *RequestBodyParser) ParseRequestBody(annotations []Annotation) (*RequestBody, error) {
	var bodyAnnotations []Annotation

	// Find all @Body annotations
	for _, ann := range annotations {
		if ann.Type == AnnotationBody {
			bodyAnnotations = append(bodyAnnotations, ann)
		}
	}

	// No body annotation found
	if len(bodyAnnotations) == 0 {
		return nil, nil
	}

	// Multiple body annotations not allowed
	if len(bodyAnnotations) > 1 {
		return nil, fmt.Errorf("multiple @Body annotations found, only one is allowed")
	}

	ann := bodyAnnotations[0]
	return p.parseBody(ann)
}

// parseBody parses a single @Body annotation
func (p *RequestBodyParser) parseBody(ann Annotation) (*RequestBody, error) {
	body := &RequestBody{
		Required: true, // Default to required
		Content:  make(map[string]MediaType),
	}

	value := strings.TrimSpace(ann.Value)
	if value == "" {
		return nil, fmt.Errorf("@Body annotation requires a type or schema")
	}

	// Check if required is explicitly set
	if requiredStr, ok := ann.Fields["required"]; ok {
		body.Required = parseRequired(requiredStr)
	}

	// Check for description
	if desc, ok := ann.Fields["description"]; ok {
		body.Description = desc
	}

	// Check for content type
	contentType := "application/json"
	if ct, ok := ann.Fields["contentType"]; ok {
		contentType = ct
	}

	// Parse the schema
	schema, err := p.parseBodySchema(value, ann.Fields)
	if err != nil {
		return nil, fmt.Errorf("failed to parse body schema: %w", err)
	}

	// Create media type
	mediaType := MediaType{
		Schema: schema,
	}

	// Add example if provided
	if example, ok := ann.Fields["example"]; ok {
		parsedExample, err := p.parseBodyExample(example)
		if err == nil {
			mediaType.Example = parsedExample
		}
	}

	body.Content[contentType] = mediaType

	return body, nil
}

// parseBodySchema parses the schema from the body annotation value
func (p *RequestBodyParser) parseBodySchema(value string, fields map[string]string) (*Schema, error) {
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
func (p *RequestBodyParser) parseInlineJSONSchema(jsonStr string) (*Schema, error) {
	var schema Schema
	if err := json.Unmarshal([]byte(jsonStr), &schema); err != nil {
		return nil, fmt.Errorf("invalid JSON schema: %w", err)
	}
	return &schema, nil
}

// parseStructReference creates a schema reference for a struct type
func (p *RequestBodyParser) parseStructReference(structName string) (*Schema, error) {
	// Remove package prefix if present (e.g., "dto.User" -> "User")
	parts := strings.Split(structName, ".")
	typeName := parts[len(parts)-1]

	schema := &Schema{
		Ref: "#/components/schemas/" + typeName,
	}

	return schema, nil
}

// parseBodyExample parses an example value for the request body
func (p *RequestBodyParser) parseBodyExample(example string) (interface{}, error) {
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

// isStructReference checks if a value is a struct reference
func isStructReference(value string) bool {
	// Check if it contains a dot (package.Type) or starts with uppercase (Type)
	if strings.Contains(value, ".") {
		return true
	}

	if len(value) > 0 {
		first := rune(value[0])
		return first >= 'A' && first <= 'Z'
	}

	return false
}

// isPrimitiveType checks if a value is a primitive type
func isPrimitiveType(value string) bool {
	primitives := map[string]bool{
		"string":  true,
		"int":     true,
		"int8":    true,
		"int16":   true,
		"int32":   true,
		"int64":   true,
		"uint":    true,
		"uint8":   true,
		"uint16":  true,
		"uint32":  true,
		"uint64":  true,
		"float32": true,
		"float64": true,
		"bool":    true,
		"boolean": true,
		"number":  true,
	}

	// Check for array types
	if strings.HasPrefix(value, "[]") {
		return isPrimitiveType(strings.TrimPrefix(value, "[]"))
	}

	return primitives[value]
}

// ValidateRequestBody validates a request body
func (p *RequestBodyParser) ValidateRequestBody(body *RequestBody) error {
	if body == nil {
		return nil
	}

	if len(body.Content) == 0 {
		return fmt.Errorf("request body must have at least one content type")
	}

	for contentType, mediaType := range body.Content {
		if contentType == "" {
			return fmt.Errorf("content type cannot be empty")
		}

		if mediaType.Schema == nil {
			return fmt.Errorf("media type %s must have a schema", contentType)
		}

		// Validate schema
		if err := validateSchema(mediaType.Schema); err != nil {
			return fmt.Errorf("invalid schema for content type %s: %w", contentType, err)
		}
	}

	return nil
}

// validateSchema performs basic validation on a schema
func validateSchema(schema *Schema) error {
	if schema == nil {
		return fmt.Errorf("schema cannot be nil")
	}

	// If it's a reference, just validate the reference format
	if schema.Ref != "" {
		if !strings.HasPrefix(schema.Ref, "#/") {
			return fmt.Errorf("invalid schema reference: %s", schema.Ref)
		}
		return nil
	}

	// Validate type
	if schema.Type == "" && len(schema.AllOf) == 0 && len(schema.AnyOf) == 0 && len(schema.OneOf) == 0 {
		return fmt.Errorf("schema must have a type or composition (allOf, anyOf, oneOf)")
	}

	// Validate array schema
	if schema.Type == "array" && schema.Items == nil {
		return fmt.Errorf("array schema must have items")
	}

	// Validate object schema
	if schema.Type == "object" && schema.Properties == nil && schema.AdditionalProperties == nil {
		// This is a warning, not an error - empty objects are valid
	}

	// Recursively validate nested schemas
	if schema.Items != nil {
		if err := validateSchema(schema.Items); err != nil {
			return fmt.Errorf("invalid items schema: %w", err)
		}
	}

	for propName, propSchema := range schema.Properties {
		if err := validateSchema(propSchema); err != nil {
			return fmt.Errorf("invalid property %s: %w", propName, err)
		}
	}

	return nil
}

// RequestBodyBuilder helps build request bodies programmatically
type RequestBodyBuilder struct {
	body     *RequestBody
	resolver TypeResolver
}

// NewRequestBodyBuilder creates a new request body builder
func NewRequestBodyBuilder(resolver TypeResolver) *RequestBodyBuilder {
	return &RequestBodyBuilder{
		body: &RequestBody{
			Required: true,
			Content:  make(map[string]MediaType),
		},
		resolver: resolver,
	}
}

// WithSchema sets the schema for a content type
func (b *RequestBodyBuilder) WithSchema(contentType string, schema *Schema) *RequestBodyBuilder {
	b.body.Content[contentType] = MediaType{
		Schema: schema,
	}
	return b
}

// WithStructReference sets a struct reference as the schema
func (b *RequestBodyBuilder) WithStructReference(contentType string, structName string) *RequestBodyBuilder {
	schema := &Schema{
		Ref: "#/components/schemas/" + structName,
	}
	b.body.Content[contentType] = MediaType{
		Schema: schema,
	}
	return b
}

// WithExample adds an example to a content type
func (b *RequestBodyBuilder) WithExample(contentType string, example interface{}) *RequestBodyBuilder {
	if mediaType, ok := b.body.Content[contentType]; ok {
		mediaType.Example = example
		b.body.Content[contentType] = mediaType
	}
	return b
}

// WithDescription sets the description
func (b *RequestBodyBuilder) WithDescription(description string) *RequestBodyBuilder {
	b.body.Description = description
	return b
}

// Required sets whether the body is required
func (b *RequestBodyBuilder) Required(required bool) *RequestBodyBuilder {
	b.body.Required = required
	return b
}

// Build returns the built request body
func (b *RequestBodyBuilder) Build() *RequestBody {
	return b.body
}
