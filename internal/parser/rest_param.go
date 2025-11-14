package parser

import (
	"fmt"
	"strconv"
	"strings"
)

// ParameterParser handles parsing of parameter annotations
type ParameterParser struct {
	resolver TypeResolver
}

// NewParameterParser creates a new parameter parser
func NewParameterParser(resolver TypeResolver) *ParameterParser {
	return &ParameterParser{
		resolver: resolver,
	}
}

// ParseParameters extracts all parameters from annotations
func (p *ParameterParser) ParseParameters(annotations []Annotation) ([]Parameter, []Parameter, []Parameter, []Parameter, error) {
	var pathParams []Parameter
	var queryParams []Parameter
	var headerParams []Parameter
	var cookieParams []Parameter
	var errors []error

	for _, ann := range annotations {
		var param Parameter
		var err error

		switch ann.Type {
		case AnnotationPathParam:
			param, err = p.ParseParameter(ann, LocationPath)
			if err != nil {
				errors = append(errors, fmt.Errorf("path parameter error at %s:%d: %w", ann.Location.File, ann.Location.Line, err))
			} else {
				pathParams = append(pathParams, param)
			}

		case AnnotationQueryParam:
			param, err = p.ParseParameter(ann, LocationQuery)
			if err != nil {
				errors = append(errors, fmt.Errorf("query parameter error at %s:%d: %w", ann.Location.File, ann.Location.Line, err))
			} else {
				queryParams = append(queryParams, param)
			}

		case AnnotationHeaderParam:
			param, err = p.ParseParameter(ann, LocationHeader)
			if err != nil {
				errors = append(errors, fmt.Errorf("header parameter error at %s:%d: %w", ann.Location.File, ann.Location.Line, err))
			} else {
				headerParams = append(headerParams, param)
			}

		case AnnotationCookieParam:
			param, err = p.ParseParameter(ann, LocationCookie)
			if err != nil {
				errors = append(errors, fmt.Errorf("cookie parameter error at %s:%d: %w", ann.Location.File, ann.Location.Line, err))
			} else {
				cookieParams = append(cookieParams, param)
			}
		}
	}

	if len(errors) > 0 {
		return pathParams, queryParams, headerParams, cookieParams, fmt.Errorf("parameter parsing errors: %v", errors)
	}

	return pathParams, queryParams, headerParams, cookieParams, nil
}

// ParseParameter parses a single parameter annotation
func (p *ParameterParser) ParseParameter(ann Annotation, location ParameterLocation) (Parameter, error) {
	param := Parameter{
		In: location,
	}

	// Extract name
	name, ok := ann.Fields["name"]
	if !ok || name == "" {
		return param, fmt.Errorf("parameter name is required")
	}
	param.Name = name

	// Extract type
	typeStr, ok := ann.Fields["type"]
	if !ok || typeStr == "" {
		return param, fmt.Errorf("parameter type is required")
	}
	param.Type = typeStr

	// Parse required field
	requiredStr, ok := ann.Fields["required"]
	if ok {
		param.Required = parseRequired(requiredStr)
	} else {
		// Path parameters are always required
		param.Required = location == LocationPath
	}

	// Extract description
	if desc, ok := ann.Fields["description"]; ok {
		param.Description = desc
	}

	// Extract example if provided
	if example, ok := ann.Fields["example"]; ok {
		param.Example = parseExample(example, typeStr)
	}

	// Create schema based on type
	schema, err := p.createParameterSchema(typeStr, ann.Fields)
	if err != nil {
		return param, fmt.Errorf("invalid parameter type: %w", err)
	}
	param.Schema = &schema

	// Validate parameter
	if err := p.ValidateParameter(param); err != nil {
		return param, err
	}

	return param, nil
}

// createParameterSchema creates a JSON schema for a parameter
func (p *ParameterParser) createParameterSchema(typeStr string, fields map[string]string) (Schema, error) {
	schema := Schema{}

	// Handle array types
	if strings.HasPrefix(typeStr, "[]") {
		schema.Type = "array"
		itemType := strings.TrimPrefix(typeStr, "[]")
		itemSchema, err := p.createParameterSchema(itemType, fields)
		if err != nil {
			return schema, err
		}
		schema.Items = &itemSchema
		return schema, nil
	}

	// Map Go types to JSON schema types
	switch typeStr {
	case "string":
		schema.Type = "string"
		// Check for format hints
		if format, ok := fields["format"]; ok {
			schema.Format = format
		}
		// Check for pattern
		if pattern, ok := fields["pattern"]; ok {
			schema.Pattern = pattern
		}
		// Check for min/max length
		if minLen, ok := fields["minLength"]; ok {
			if val, err := strconv.Atoi(minLen); err == nil {
				schema.MinLength = &val
			}
		}
		if maxLen, ok := fields["maxLength"]; ok {
			if val, err := strconv.Atoi(maxLen); err == nil {
				schema.MaxLength = &val
			}
		}

	case "int", "int8", "int16", "int32", "int64":
		schema.Type = "integer"
		schema.Format = "int64"
		p.applyNumericConstraints(&schema, fields)

	case "uint", "uint8", "uint16", "uint32", "uint64":
		schema.Type = "integer"
		schema.Format = "int64"
		p.applyNumericConstraints(&schema, fields)

	case "float32":
		schema.Type = "number"
		schema.Format = "float"
		p.applyNumericConstraints(&schema, fields)

	case "float64", "number":
		schema.Type = "number"
		schema.Format = "double"
		p.applyNumericConstraints(&schema, fields)

	case "bool", "boolean":
		schema.Type = "boolean"

	default:
		// For custom types, create a reference
		schema.Ref = "#/components/schemas/" + typeStr
	}

	// Check for enum values
	if enumStr, ok := fields["enum"]; ok {
		schema.Enum = parseEnumValues(enumStr, typeStr)
	}

	// Check for default value
	if defaultVal, ok := fields["default"]; ok {
		schema.Default = parseExample(defaultVal, typeStr)
	}

	return schema, nil
}

// applyNumericConstraints applies min/max constraints to numeric schemas
func (p *ParameterParser) applyNumericConstraints(schema *Schema, fields map[string]string) {
	if minStr, ok := fields["minimum"]; ok {
		if val, err := strconv.ParseFloat(minStr, 64); err == nil {
			schema.Minimum = &val
		}
	}
	if maxStr, ok := fields["maximum"]; ok {
		if val, err := strconv.ParseFloat(maxStr, 64); err == nil {
			schema.Maximum = &val
		}
	}
}

// ValidateParameter validates a parameter
func (p *ParameterParser) ValidateParameter(param Parameter) error {
	if param.Name == "" {
		return fmt.Errorf("parameter name cannot be empty")
	}

	if param.Schema == nil {
		return fmt.Errorf("parameter schema is required")
	}

	// Path parameters must be required
	if param.In == LocationPath && !param.Required {
		return fmt.Errorf("path parameter %s must be required", param.Name)
	}

	// Validate parameter name format
	if !isValidParameterName(param.Name) {
		return fmt.Errorf("invalid parameter name: %s", param.Name)
	}

	return nil
}

// parseRequired parses a required field value
func parseRequired(value string) bool {
	value = strings.ToLower(strings.TrimSpace(value))
	return value == "required" || value == "true" || value == "yes" || value == "1"
}

// parseExample parses an example value based on the type
func parseExample(example string, typeStr string) interface{} {
	example = strings.TrimSpace(example)

	switch typeStr {
	case "int", "int8", "int16", "int32", "int64", "uint", "uint8", "uint16", "uint32", "uint64":
		if val, err := strconv.ParseInt(example, 10, 64); err == nil {
			return val
		}

	case "float32", "float64", "number":
		if val, err := strconv.ParseFloat(example, 64); err == nil {
			return val
		}

	case "bool", "boolean":
		if val, err := strconv.ParseBool(example); err == nil {
			return val
		}

	case "string":
		// Remove quotes if present
		if strings.HasPrefix(example, "\"") && strings.HasSuffix(example, "\"") {
			return strings.Trim(example, "\"")
		}
		return example
	}

	// Default to string
	return example
}

// parseEnumValues parses enum values from a comma-separated string
func parseEnumValues(enumStr string, typeStr string) []interface{} {
	parts := strings.Split(enumStr, ",")
	values := make([]interface{}, 0, len(parts))

	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		values = append(values, parseExample(part, typeStr))
	}

	return values
}

// ParameterGroup groups parameters by location
type ParameterGroup struct {
	Path   []Parameter
	Query  []Parameter
	Header []Parameter
	Cookie []Parameter
}

// NewParameterGroup creates a new parameter group
func NewParameterGroup() *ParameterGroup {
	return &ParameterGroup{
		Path:   []Parameter{},
		Query:  []Parameter{},
		Header: []Parameter{},
		Cookie: []Parameter{},
	}
}

// Add adds a parameter to the appropriate group
func (g *ParameterGroup) Add(param Parameter) {
	switch param.In {
	case LocationPath:
		g.Path = append(g.Path, param)
	case LocationQuery:
		g.Query = append(g.Query, param)
	case LocationHeader:
		g.Header = append(g.Header, param)
	case LocationCookie:
		g.Cookie = append(g.Cookie, param)
	}
}

// All returns all parameters as a single slice
func (g *ParameterGroup) All() []Parameter {
	all := make([]Parameter, 0, len(g.Path)+len(g.Query)+len(g.Header)+len(g.Cookie))
	all = append(all, g.Path...)
	all = append(all, g.Query...)
	all = append(all, g.Header...)
	all = append(all, g.Cookie...)
	return all
}

// Count returns the total number of parameters
func (g *ParameterGroup) Count() int {
	return len(g.Path) + len(g.Query) + len(g.Header) + len(g.Cookie)
}

// HasParameter checks if a parameter with the given name exists in any location
func (g *ParameterGroup) HasParameter(name string) bool {
	for _, param := range g.All() {
		if param.Name == name {
			return true
		}
	}
	return false
}

// GetParameter retrieves a parameter by name from any location
func (g *ParameterGroup) GetParameter(name string) (Parameter, bool) {
	for _, param := range g.All() {
		if param.Name == name {
			return param, true
		}
	}
	return Parameter{}, false
}
