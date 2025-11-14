package validator

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/muratmirgun/socketeer/internal/parser"
)

// schemaValidator implements SchemaValidator interface
type schemaValidator struct{}

// NewSchemaValidator creates a new schema validator
func NewSchemaValidator() SchemaValidator {
	return &schemaValidator{}
}

// ValidateSchema validates JSON schema structure
func (sv *schemaValidator) ValidateSchema(schema *parser.Schema) error {
	if schema == nil {
		return fmt.Errorf("schema is nil")
	}

	// If it's a reference, validate the reference format
	if schema.Ref != "" {
		return sv.validateReference(schema)
	}

	// Validate type if present
	if schema.Type != "" {
		if err := sv.validateType(schema); err != nil {
			return err
		}
	}

	// Validate type-specific constraints
	switch schema.Type {
	case "array":
		if err := sv.validateArraySchema(schema); err != nil {
			return err
		}
	case "object":
		if err := sv.validateObjectSchema(schema); err != nil {
			return err
		}
	case "string":
		if err := sv.validateStringSchema(schema); err != nil {
			return err
		}
	case "number", "integer":
		if err := sv.validateNumericSchema(schema); err != nil {
			return err
		}
	}

	// Validate composition schemas
	if err := sv.validateCompositionSchemas(schema); err != nil {
		return err
	}

	// Validate properties recursively
	for propName, propSchema := range schema.Properties {
		if err := sv.ValidateSchema(propSchema); err != nil {
			return fmt.Errorf("invalid property '%s': %w", propName, err)
		}
	}

	// Validate items recursively
	if schema.Items != nil {
		if err := sv.ValidateSchema(schema.Items); err != nil {
			return fmt.Errorf("invalid items schema: %w", err)
		}
	}

	return nil
}

// ValidateAgainstSchema validates data against a schema
func (sv *schemaValidator) ValidateAgainstSchema(data interface{}, schema *parser.Schema) error {
	if schema == nil {
		return fmt.Errorf("schema is nil")
	}

	// Skip validation for references (would need schema resolution)
	if schema.Ref != "" {
		return nil
	}

	// Type validation
	if schema.Type != "" {
		if err := sv.validateDataType(data, schema.Type); err != nil {
			return err
		}
	}

	// Enum validation
	if len(schema.Enum) > 0 {
		if !sv.isInEnum(data, schema.Enum) {
			return fmt.Errorf("value not in enum: %v", data)
		}
	}

	// Type-specific validations
	switch schema.Type {
	case "string":
		if err := sv.validateStringData(data, schema); err != nil {
			return err
		}
	case "number", "integer":
		if err := sv.validateNumericData(data, schema); err != nil {
			return err
		}
	case "array":
		if err := sv.validateArrayData(data, schema); err != nil {
			return err
		}
	}

	return nil
}

// CheckCircularReferences checks for circular references in schema
func (sv *schemaValidator) CheckCircularReferences(schema *parser.Schema, visited map[string]bool) error {
	if schema == nil {
		return nil
	}

	// Check if we've already visited this reference
	if schema.Ref != "" {
		if visited[schema.Ref] {
			return fmt.Errorf("circular reference detected: %s", schema.Ref)
		}
		visited[schema.Ref] = true
		return nil
	}

	// Check properties
	for _, propSchema := range schema.Properties {
		if err := sv.CheckCircularReferences(propSchema, visited); err != nil {
			return err
		}
	}

	// Check items
	if schema.Items != nil {
		if err := sv.CheckCircularReferences(schema.Items, visited); err != nil {
			return err
		}
	}

	// Check composition schemas
	for _, sch := range schema.AllOf {
		if err := sv.CheckCircularReferences(sch, visited); err != nil {
			return err
		}
	}
	for _, sch := range schema.AnyOf {
		if err := sv.CheckCircularReferences(sch, visited); err != nil {
			return err
		}
	}
	for _, sch := range schema.OneOf {
		if err := sv.CheckCircularReferences(sch, visited); err != nil {
			return err
		}
	}

	return nil
}

// validateReference validates schema reference format
func (sv *schemaValidator) validateReference(schema *parser.Schema) error {
	if !strings.HasPrefix(schema.Ref, "#/") {
		return fmt.Errorf("invalid reference format: %s (must start with #/)", schema.Ref)
	}

	// References should not have other properties
	if schema.Type != "" || len(schema.Properties) > 0 || schema.Items != nil {
		return fmt.Errorf("reference schema should not have other properties")
	}

	return nil
}

// validateType validates schema type
func (sv *schemaValidator) validateType(schema *parser.Schema) error {
	validTypes := []string{"string", "number", "integer", "boolean", "array", "object", "null"}

	for _, validType := range validTypes {
		if schema.Type == validType {
			return nil
		}
	}

	return fmt.Errorf("invalid schema type: %s", schema.Type)
}

// validateArraySchema validates array-specific schema constraints
func (sv *schemaValidator) validateArraySchema(schema *parser.Schema) error {
	if schema.Items == nil {
		return fmt.Errorf("array schema must have items defined")
	}

	return nil
}

// validateObjectSchema validates object-specific schema constraints
func (sv *schemaValidator) validateObjectSchema(schema *parser.Schema) error {
	// Validate required fields exist in properties
	for _, required := range schema.Required {
		if _, exists := schema.Properties[required]; !exists {
			return fmt.Errorf("required field '%s' not found in properties", required)
		}
	}

	return nil
}

// validateStringSchema validates string-specific schema constraints
func (sv *schemaValidator) validateStringSchema(schema *parser.Schema) error {
	// Validate minLength and maxLength
	if schema.MinLength != nil && schema.MaxLength != nil {
		if *schema.MinLength > *schema.MaxLength {
			return fmt.Errorf("minLength (%d) cannot be greater than maxLength (%d)",
				*schema.MinLength, *schema.MaxLength)
		}
	}

	if schema.MinLength != nil && *schema.MinLength < 0 {
		return fmt.Errorf("minLength cannot be negative")
	}

	if schema.MaxLength != nil && *schema.MaxLength < 0 {
		return fmt.Errorf("maxLength cannot be negative")
	}

	// Validate pattern
	if schema.Pattern != "" {
		if _, err := regexp.Compile(schema.Pattern); err != nil {
			return fmt.Errorf("invalid regex pattern: %w", err)
		}
	}

	return nil
}

// validateNumericSchema validates numeric-specific schema constraints
func (sv *schemaValidator) validateNumericSchema(schema *parser.Schema) error {
	// Validate minimum and maximum
	if schema.Minimum != nil && schema.Maximum != nil {
		if *schema.Minimum > *schema.Maximum {
			return fmt.Errorf("minimum (%f) cannot be greater than maximum (%f)",
				*schema.Minimum, *schema.Maximum)
		}
	}

	return nil
}

// validateCompositionSchemas validates composition schemas (allOf, anyOf, oneOf)
func (sv *schemaValidator) validateCompositionSchemas(schema *parser.Schema) error {
	// Validate allOf schemas
	for i, sch := range schema.AllOf {
		if err := sv.ValidateSchema(sch); err != nil {
			return fmt.Errorf("invalid allOf schema at index %d: %w", i, err)
		}
	}

	// Validate anyOf schemas
	for i, sch := range schema.AnyOf {
		if err := sv.ValidateSchema(sch); err != nil {
			return fmt.Errorf("invalid anyOf schema at index %d: %w", i, err)
		}
	}

	// Validate oneOf schemas
	for i, sch := range schema.OneOf {
		if err := sv.ValidateSchema(sch); err != nil {
			return fmt.Errorf("invalid oneOf schema at index %d: %w", i, err)
		}
	}

	// oneOf should have at least 2 schemas
	if len(schema.OneOf) == 1 {
		return fmt.Errorf("oneOf should have at least 2 schemas")
	}

	return nil
}

// validateDataType validates data type matches schema type
func (sv *schemaValidator) validateDataType(data interface{}, schemaType string) error {
	switch schemaType {
	case "string":
		if _, ok := data.(string); !ok {
			return fmt.Errorf("expected string, got %T", data)
		}
	case "number", "integer":
		switch data.(type) {
		case int, int32, int64, float32, float64:
			// Valid numeric type
		default:
			return fmt.Errorf("expected number, got %T", data)
		}
	case "boolean":
		if _, ok := data.(bool); !ok {
			return fmt.Errorf("expected boolean, got %T", data)
		}
	case "array":
		switch data.(type) {
		case []interface{}, []string, []int, []float64:
			// Valid array type
		default:
			return fmt.Errorf("expected array, got %T", data)
		}
	case "object":
		if _, ok := data.(map[string]interface{}); !ok {
			return fmt.Errorf("expected object, got %T", data)
		}
	}

	return nil
}

// validateStringData validates string data against schema constraints
func (sv *schemaValidator) validateStringData(data interface{}, schema *parser.Schema) error {
	str, ok := data.(string)
	if !ok {
		return nil // Type validation is done separately
	}

	// MinLength validation
	if schema.MinLength != nil && len(str) < *schema.MinLength {
		return fmt.Errorf("string length %d is less than minLength %d", len(str), *schema.MinLength)
	}

	// MaxLength validation
	if schema.MaxLength != nil && len(str) > *schema.MaxLength {
		return fmt.Errorf("string length %d is greater than maxLength %d", len(str), *schema.MaxLength)
	}

	// Pattern validation
	if schema.Pattern != "" {
		matched, err := regexp.MatchString(schema.Pattern, str)
		if err != nil {
			return fmt.Errorf("pattern validation error: %w", err)
		}
		if !matched {
			return fmt.Errorf("string does not match pattern: %s", schema.Pattern)
		}
	}

	return nil
}

// validateNumericData validates numeric data against schema constraints
func (sv *schemaValidator) validateNumericData(data interface{}, schema *parser.Schema) error {
	var num float64

	switch v := data.(type) {
	case int:
		num = float64(v)
	case int32:
		num = float64(v)
	case int64:
		num = float64(v)
	case float32:
		num = float64(v)
	case float64:
		num = v
	default:
		return nil // Type validation is done separately
	}

	// Minimum validation
	if schema.Minimum != nil && num < *schema.Minimum {
		return fmt.Errorf("value %f is less than minimum %f", num, *schema.Minimum)
	}

	// Maximum validation
	if schema.Maximum != nil && num > *schema.Maximum {
		return fmt.Errorf("value %f is greater than maximum %f", num, *schema.Maximum)
	}

	return nil
}

// validateArrayData validates array data against schema constraints
func (sv *schemaValidator) validateArrayData(data interface{}, schema *parser.Schema) error {
	// This is a simplified validation - full implementation would validate each item
	// against the items schema
	return nil
}

// isInEnum checks if value is in enum
func (sv *schemaValidator) isInEnum(value interface{}, enum []interface{}) bool {
	for _, e := range enum {
		if value == e {
			return true
		}
	}
	return false
}
