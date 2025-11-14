package validator

import (
	"fmt"

	"github.com/muratmirgun/socketeer/internal/parser"
)

// validator implements the main Validator interface
type validator struct {
	annotationValidator AnnotationValidator
	schemaValidator     SchemaValidator
	openapiValidator    OpenAPIValidator
}

// New creates a new validator with all sub-validators
func New() Validator {
	return &validator{
		annotationValidator: NewAnnotationValidator(),
		schemaValidator:     NewSchemaValidator(),
		openapiValidator:    NewOpenAPIValidator(),
	}
}

// ValidateSpec validates a specification (OpenAPI, WebSocket, etc.)
func (v *validator) ValidateSpec(spec interface{}) ([]ValidationError, error) {
	// Determine spec type and delegate to appropriate validator
	switch s := spec.(type) {
	case *parser.ParseResult:
		return v.validateParseResult(s)
	default:
		// Try OpenAPI validation
		return v.openapiValidator.ValidateOpenAPISpec(spec)
	}
}

// ValidateAnnotations validates a list of annotations
func (v *validator) ValidateAnnotations(annotations []parser.Annotation) ([]ValidationError, error) {
	var errors []ValidationError

	for _, annotation := range annotations {
		// Validate syntax
		if err := v.annotationValidator.ValidateSyntax(annotation); err != nil {
			errors = append(errors, ValidationError{
				Type:     ErrorTypeSyntax,
				Location: annotation.Location,
				Field:    string(annotation.Type),
				Message:  err.Error(),
				Severity: SeverityError,
			})
			continue // Skip further validation if syntax is invalid
		}

		// Validate required fields
		if err := v.annotationValidator.ValidateRequiredFields(annotation); err != nil {
			errors = append(errors, ValidationError{
				Type:     ErrorTypeRequired,
				Location: annotation.Location,
				Field:    string(annotation.Type),
				Message:  err.Error(),
				Severity: SeverityError,
			})
		}

		// Validate value types
		if err := v.annotationValidator.ValidateValueTypes(annotation); err != nil {
			errors = append(errors, ValidationError{
				Type:     ErrorTypeFormat,
				Location: annotation.Location,
				Field:    string(annotation.Type),
				Message:  err.Error(),
				Severity: SeverityError,
			})
		}
	}

	return errors, nil
}

// validateParseResult validates a parse result
func (v *validator) validateParseResult(result *parser.ParseResult) ([]ValidationError, error) {
	var errors []ValidationError

	// Validate REST endpoints
	for i, endpoint := range result.RESTEndpoints {
		endpointErrors := v.validateRESTEndpoint(endpoint, i)
		errors = append(errors, endpointErrors...)
	}

	// Validate WebSocket endpoints
	for i, endpoint := range result.WSEndpoints {
		endpointErrors := v.validateWSEndpoint(endpoint, i)
		errors = append(errors, endpointErrors...)
	}

	// Validate schemas
	for name, schema := range result.Schemas {
		if err := v.schemaValidator.ValidateSchema(&schema); err != nil {
			errors = append(errors, ValidationError{
				Type:     ErrorTypeSchema,
				Field:    fmt.Sprintf("schemas.%s", name),
				Message:  err.Error(),
				Severity: SeverityError,
				Location: parser.Location{},
			})
		}

		// Check for circular references
		visited := make(map[string]bool)
		if err := v.schemaValidator.CheckCircularReferences(&schema, visited); err != nil {
			errors = append(errors, ValidationError{
				Type:     ErrorTypeReference,
				Field:    fmt.Sprintf("schemas.%s", name),
				Message:  err.Error(),
				Severity: SeverityError,
				Location: parser.Location{},
			})
		}
	}

	return errors, nil
}

// validateRESTEndpoint validates a REST endpoint
func (v *validator) validateRESTEndpoint(endpoint parser.RESTEndpoint, index int) []ValidationError {
	var errors []ValidationError

	// Validate path
	if endpoint.Path == "" {
		errors = append(errors, ValidationError{
			Type:     ErrorTypeRequired,
			Field:    fmt.Sprintf("restEndpoints[%d].path", index),
			Message:  "endpoint path is required",
			Severity: SeverityError,
			Location: parser.Location{},
		})
	}

	// Validate method
	validMethods := []parser.HTTPMethod{
		parser.MethodGET, parser.MethodPOST, parser.MethodPUT,
		parser.MethodPATCH, parser.MethodDELETE, parser.MethodHEAD, parser.MethodOPTIONS,
	}
	isValidMethod := false
	for _, method := range validMethods {
		if endpoint.Method == method {
			isValidMethod = true
			break
		}
	}
	if !isValidMethod {
		errors = append(errors, ValidationError{
			Type:     ErrorTypeFormat,
			Field:    fmt.Sprintf("restEndpoints[%d].method", index),
			Message:  fmt.Sprintf("invalid HTTP method: %s", endpoint.Method),
			Severity: SeverityError,
			Location: parser.Location{},
		})
	}

	// Validate parameters
	for i, param := range endpoint.Parameters {
		if param.Name == "" {
			errors = append(errors, ValidationError{
				Type:     ErrorTypeRequired,
				Field:    fmt.Sprintf("restEndpoints[%d].parameters[%d].name", index, i),
				Message:  "parameter name is required",
				Severity: SeverityError,
				Location: parser.Location{},
			})
		}

		// Path parameters must be required
		if param.In == parser.LocationPath && !param.Required {
			errors = append(errors, ValidationError{
				Type:     ErrorTypeConstraint,
				Field:    fmt.Sprintf("restEndpoints[%d].parameters[%d].required", index, i),
				Message:  "path parameters must be required",
				Severity: SeverityError,
				Location: parser.Location{},
			})
		}

		// Validate parameter schema
		if param.Schema != nil {
			if err := v.schemaValidator.ValidateSchema(param.Schema); err != nil {
				errors = append(errors, ValidationError{
					Type:     ErrorTypeSchema,
					Field:    fmt.Sprintf("restEndpoints[%d].parameters[%d].schema", index, i),
					Message:  err.Error(),
					Severity: SeverityError,
					Location: parser.Location{},
				})
			}
		}
	}

	// Validate request body
	if endpoint.RequestBody != nil {
		for contentType, mediaType := range endpoint.RequestBody.Content {
			if mediaType.Schema != nil {
				if err := v.schemaValidator.ValidateSchema(mediaType.Schema); err != nil {
					errors = append(errors, ValidationError{
						Type:     ErrorTypeSchema,
						Field:    fmt.Sprintf("restEndpoints[%d].requestBody.content.%s.schema", index, contentType),
						Message:  err.Error(),
						Severity: SeverityError,
						Location: parser.Location{},
					})
				}
			}
		}
	}

	// Validate responses
	if len(endpoint.Responses) == 0 {
		errors = append(errors, ValidationError{
			Type:     ErrorTypeRequired,
			Field:    fmt.Sprintf("restEndpoints[%d].responses", index),
			Message:  "at least one response is required",
			Severity: SeverityWarning,
			Location: parser.Location{},
		})
	}

	for i, response := range endpoint.Responses {
		if response.Description == "" {
			errors = append(errors, ValidationError{
				Type:     ErrorTypeRequired,
				Field:    fmt.Sprintf("restEndpoints[%d].responses[%d].description", index, i),
				Message:  "response description is required",
				Severity: SeverityWarning,
				Location: parser.Location{},
			})
		}

		for contentType, mediaType := range response.Content {
			if mediaType.Schema != nil {
				if err := v.schemaValidator.ValidateSchema(mediaType.Schema); err != nil {
					errors = append(errors, ValidationError{
						Type:     ErrorTypeSchema,
						Field:    fmt.Sprintf("restEndpoints[%d].responses[%d].content.%s.schema", index, i, contentType),
						Message:  err.Error(),
						Severity: SeverityError,
						Location: parser.Location{},
					})
				}
			}
		}
	}

	return errors
}

// validateWSEndpoint validates a WebSocket endpoint
func (v *validator) validateWSEndpoint(endpoint parser.WSEndpoint, index int) []ValidationError {
	var errors []ValidationError

	// Validate path
	if endpoint.Path == "" {
		errors = append(errors, ValidationError{
			Type:     ErrorTypeRequired,
			Field:    fmt.Sprintf("wsEndpoints[%d].path", index),
			Message:  "WebSocket path is required",
			Severity: SeverityError,
			Location: parser.Location{},
		})
	}

	// Validate connection parameters
	for i, param := range endpoint.ConnectionParams {
		if param.Name == "" {
			errors = append(errors, ValidationError{
				Type:     ErrorTypeRequired,
				Field:    fmt.Sprintf("wsEndpoints[%d].connectionParams[%d].name", index, i),
				Message:  "connection parameter name is required",
				Severity: SeverityError,
				Location: parser.Location{},
			})
		}

		if param.Schema != nil {
			if err := v.schemaValidator.ValidateSchema(param.Schema); err != nil {
				errors = append(errors, ValidationError{
					Type:     ErrorTypeSchema,
					Field:    fmt.Sprintf("wsEndpoints[%d].connectionParams[%d].schema", index, i),
					Message:  err.Error(),
					Severity: SeverityError,
					Location: parser.Location{},
				})
			}
		}
	}

	// Validate messages
	for i, message := range endpoint.Messages {
		if message.Type == "" {
			errors = append(errors, ValidationError{
				Type:     ErrorTypeRequired,
				Field:    fmt.Sprintf("wsEndpoints[%d].messages[%d].type", index, i),
				Message:  "message type is required",
				Severity: SeverityError,
				Location: parser.Location{},
			})
		}

		if message.Schema != nil {
			if err := v.schemaValidator.ValidateSchema(message.Schema); err != nil {
				errors = append(errors, ValidationError{
					Type:     ErrorTypeSchema,
					Field:    fmt.Sprintf("wsEndpoints[%d].messages[%d].schema", index, i),
					Message:  err.Error(),
					Severity: SeverityError,
					Location: parser.Location{},
				})
			}
		}
	}

	// Validate event handlers
	if endpoint.OnConnect != nil && endpoint.OnConnect.Schema != nil {
		if err := v.schemaValidator.ValidateSchema(endpoint.OnConnect.Schema); err != nil {
			errors = append(errors, ValidationError{
				Type:     ErrorTypeSchema,
				Field:    fmt.Sprintf("wsEndpoints[%d].onConnect.schema", index),
				Message:  err.Error(),
				Severity: SeverityError,
				Location: parser.Location{},
			})
		}
	}

	if endpoint.OnDisconnect != nil && endpoint.OnDisconnect.Schema != nil {
		if err := v.schemaValidator.ValidateSchema(endpoint.OnDisconnect.Schema); err != nil {
			errors = append(errors, ValidationError{
				Type:     ErrorTypeSchema,
				Field:    fmt.Sprintf("wsEndpoints[%d].onDisconnect.schema", index),
				Message:  err.Error(),
				Severity: SeverityError,
				Location: parser.Location{},
			})
		}
	}

	if endpoint.OnError != nil && endpoint.OnError.Schema != nil {
		if err := v.schemaValidator.ValidateSchema(endpoint.OnError.Schema); err != nil {
			errors = append(errors, ValidationError{
				Type:     ErrorTypeSchema,
				Field:    fmt.Sprintf("wsEndpoints[%d].onError.schema", index),
				Message:  err.Error(),
				Severity: SeverityError,
				Location: parser.Location{},
			})
		}
	}

	return errors
}
