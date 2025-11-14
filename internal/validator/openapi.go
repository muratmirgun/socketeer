package validator

import (
	"fmt"

	"github.com/muratmirgun/socketeer/internal/generator"
	"github.com/muratmirgun/socketeer/internal/parser"
)

// openapiValidator implements OpenAPIValidator interface
type openapiValidator struct {
	schemaValidator SchemaValidator
}

// NewOpenAPIValidator creates a new OpenAPI validator
func NewOpenAPIValidator() OpenAPIValidator {
	return &openapiValidator{
		schemaValidator: NewSchemaValidator(),
	}
}

// ValidateOpenAPISpec validates an OpenAPI specification
func (ov *openapiValidator) ValidateOpenAPISpec(spec interface{}) ([]ValidationError, error) {
	openAPISpec, ok := spec.(*generator.OpenAPISpec)
	if !ok {
		return nil, fmt.Errorf("invalid spec type, expected *generator.OpenAPISpec")
	}

	var errors []ValidationError

	// Use the existing generator validator for basic validation
	genValidator := generator.NewOpenAPIValidator()
	genErrors := genValidator.Validate(openAPISpec)

	// Convert generator validation errors to our ValidationError format
	for _, genErr := range genErrors {
		severity := SeverityError
		if genErr.Severity == "warning" {
			severity = SeverityWarning
		} else if genErr.Severity == "info" {
			severity = SeverityInfo
		}

		errors = append(errors, ValidationError{
			Type:     ErrorTypeSchema,
			Field:    genErr.Field,
			Message:  genErr.Message,
			Severity: severity,
			Location: parser.Location{}, // Generator errors don't have location info
		})
	}

	// Additional validations specific to our needs
	if openAPISpec.Components != nil {
		// Check for circular references in schemas
		for name, schema := range openAPISpec.Components.Schemas {
			parserSchema := convertToParserSchema(schema)
			visited := make(map[string]bool)
			if err := ov.schemaValidator.CheckCircularReferences(parserSchema, visited); err != nil {
				errors = append(errors, ValidationError{
					Type:     ErrorTypeReference,
					Field:    fmt.Sprintf("components.schemas.%s", name),
					Message:  err.Error(),
					Severity: SeverityError,
					Location: parser.Location{},
				})
			}
		}
	}

	return errors, nil
}

// ValidatePathItem validates a path item
func (ov *openapiValidator) ValidatePathItem(path string, item interface{}) ([]ValidationError, error) {
	pathItem, ok := item.(*generator.PathItem)
	if !ok {
		return nil, fmt.Errorf("invalid path item type")
	}

	var errors []ValidationError

	// Validate that path starts with /
	if len(path) == 0 || path[0] != '/' {
		errors = append(errors, ValidationError{
			Type:     ErrorTypeFormat,
			Field:    "path",
			Message:  fmt.Sprintf("path '%s' must start with /", path),
			Severity: SeverityError,
			Location: parser.Location{},
		})
	}

	// Validate that at least one operation exists
	hasOperation := pathItem.Get != nil || pathItem.Post != nil || pathItem.Put != nil ||
		pathItem.Patch != nil || pathItem.Delete != nil || pathItem.Head != nil || pathItem.Options != nil

	if !hasOperation {
		errors = append(errors, ValidationError{
			Type:     ErrorTypeRequired,
			Field:    path,
			Message:  "path item must have at least one operation",
			Severity: SeverityError,
			Location: parser.Location{},
		})
	}

	// Validate each operation
	operations := map[string]*generator.Operation{
		"get":     pathItem.Get,
		"post":    pathItem.Post,
		"put":     pathItem.Put,
		"patch":   pathItem.Patch,
		"delete":  pathItem.Delete,
		"head":    pathItem.Head,
		"options": pathItem.Options,
	}

	for method, op := range operations {
		if op != nil {
			opErrors, err := ov.ValidateOperation(op)
			if err != nil {
				return errors, err
			}
			// Prefix errors with path and method
			for _, opErr := range opErrors {
				opErr.Field = fmt.Sprintf("%s.%s.%s", path, method, opErr.Field)
				errors = append(errors, opErr)
			}
		}
	}

	return errors, nil
}

// ValidateOperation validates an operation
func (ov *openapiValidator) ValidateOperation(op interface{}) ([]ValidationError, error) {
	operation, ok := op.(*generator.Operation)
	if !ok {
		return nil, fmt.Errorf("invalid operation type")
	}

	var errors []ValidationError

	// Validate that responses exist
	if len(operation.Responses) == 0 {
		errors = append(errors, ValidationError{
			Type:     ErrorTypeRequired,
			Field:    "responses",
			Message:  "operation must have at least one response",
			Severity: SeverityError,
			Location: parser.Location{},
		})
	}

	// Validate each response
	for statusCode, response := range operation.Responses {
		if response.Description == "" {
			errors = append(errors, ValidationError{
				Type:     ErrorTypeRequired,
				Field:    fmt.Sprintf("responses.%s.description", statusCode),
				Message:  "response description is required",
				Severity: SeverityError,
				Location: parser.Location{},
			})
		}

		// Validate response schemas
		for contentType, mediaType := range response.Content {
			if mediaType.Schema != nil {
				parserSchema := convertToParserSchema(mediaType.Schema)
				if err := ov.schemaValidator.ValidateSchema(parserSchema); err != nil {
					errors = append(errors, ValidationError{
						Type:     ErrorTypeSchema,
						Field:    fmt.Sprintf("responses.%s.content.%s.schema", statusCode, contentType),
						Message:  err.Error(),
						Severity: SeverityError,
						Location: parser.Location{},
					})
				}
			}
		}
	}

	// Validate parameters
	for i, param := range operation.Parameters {
		if param.Name == "" {
			errors = append(errors, ValidationError{
				Type:     ErrorTypeRequired,
				Field:    fmt.Sprintf("parameters[%d].name", i),
				Message:  "parameter name is required",
				Severity: SeverityError,
				Location: parser.Location{},
			})
		}

		if param.In == "" {
			errors = append(errors, ValidationError{
				Type:     ErrorTypeRequired,
				Field:    fmt.Sprintf("parameters[%d].in", i),
				Message:  "parameter location (in) is required",
				Severity: SeverityError,
				Location: parser.Location{},
			})
		}

		// Path parameters must be required
		if param.In == "path" && !param.Required {
			errors = append(errors, ValidationError{
				Type:     ErrorTypeConstraint,
				Field:    fmt.Sprintf("parameters[%d].required", i),
				Message:  "path parameters must be required",
				Severity: SeverityError,
				Location: parser.Location{},
			})
		}

		// Validate parameter schema
		if param.Schema != nil {
			parserSchema := convertToParserSchema(param.Schema)
			if err := ov.schemaValidator.ValidateSchema(parserSchema); err != nil {
				errors = append(errors, ValidationError{
					Type:     ErrorTypeSchema,
					Field:    fmt.Sprintf("parameters[%d].schema", i),
					Message:  err.Error(),
					Severity: SeverityError,
					Location: parser.Location{},
				})
			}
		}
	}

	// Validate request body
	if operation.RequestBody != nil {
		if len(operation.RequestBody.Content) == 0 {
			errors = append(errors, ValidationError{
				Type:     ErrorTypeRequired,
				Field:    "requestBody.content",
				Message:  "request body must have at least one content type",
				Severity: SeverityError,
				Location: parser.Location{},
			})
		}

		for contentType, mediaType := range operation.RequestBody.Content {
			if mediaType.Schema != nil {
				parserSchema := convertToParserSchema(mediaType.Schema)
				if err := ov.schemaValidator.ValidateSchema(parserSchema); err != nil {
					errors = append(errors, ValidationError{
						Type:     ErrorTypeSchema,
						Field:    fmt.Sprintf("requestBody.content.%s.schema", contentType),
						Message:  err.Error(),
						Severity: SeverityError,
						Location: parser.Location{},
					})
				}
			}
		}
	}

	return errors, nil
}

// convertToParserSchema converts generator.Schema to parser.Schema
func convertToParserSchema(genSchema *generator.Schema) *parser.Schema {
	if genSchema == nil {
		return nil
	}

	parserSchema := &parser.Schema{
		Type:        genSchema.Type,
		Format:      genSchema.Format,
		Description: genSchema.Description,
		Required:    genSchema.Required,
		Enum:        genSchema.Enum,
		Example:     genSchema.Example,
		Default:     genSchema.Default,
		Minimum:     genSchema.Minimum,
		Maximum:     genSchema.Maximum,
		MinLength:   genSchema.MinLength,
		MaxLength:   genSchema.MaxLength,
		Pattern:     genSchema.Pattern,
		Ref:         genSchema.Ref,
	}

	// Convert properties
	if len(genSchema.Properties) > 0 {
		parserSchema.Properties = make(map[string]*parser.Schema)
		for key, val := range genSchema.Properties {
			parserSchema.Properties[key] = convertToParserSchema(val)
		}
	}

	// Convert items
	if genSchema.Items != nil {
		parserSchema.Items = convertToParserSchema(genSchema.Items)
	}

	// Convert composition schemas
	if len(genSchema.AllOf) > 0 {
		parserSchema.AllOf = make([]*parser.Schema, len(genSchema.AllOf))
		for i, sch := range genSchema.AllOf {
			parserSchema.AllOf[i] = convertToParserSchema(sch)
		}
	}

	if len(genSchema.AnyOf) > 0 {
		parserSchema.AnyOf = make([]*parser.Schema, len(genSchema.AnyOf))
		for i, sch := range genSchema.AnyOf {
			parserSchema.AnyOf[i] = convertToParserSchema(sch)
		}
	}

	if len(genSchema.OneOf) > 0 {
		parserSchema.OneOf = make([]*parser.Schema, len(genSchema.OneOf))
		for i, sch := range genSchema.OneOf {
			parserSchema.OneOf[i] = convertToParserSchema(sch)
		}
	}

	return parserSchema
}
