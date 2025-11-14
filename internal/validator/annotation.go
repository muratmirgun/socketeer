package validator

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/muratmirgun/socketeer/internal/parser"
)

// annotationValidator implements AnnotationValidator interface
type annotationValidator struct {
	requiredFields map[parser.AnnotationType][]string
	validators     map[parser.AnnotationType]func(parser.Annotation) error
}

// NewAnnotationValidator creates a new annotation validator
func NewAnnotationValidator() AnnotationValidator {
	av := &annotationValidator{
		requiredFields: make(map[parser.AnnotationType][]string),
		validators:     make(map[parser.AnnotationType]func(parser.Annotation) error),
	}
	av.initializeValidators()
	return av
}

// initializeValidators sets up validation rules for each annotation type
func (av *annotationValidator) initializeValidators() {
	// REST annotation required fields
	av.requiredFields[parser.AnnotationRoute] = []string{"value"}
	av.requiredFields[parser.AnnotationPathParam] = []string{"name", "type"}
	av.requiredFields[parser.AnnotationQueryParam] = []string{"name", "type"}
	av.requiredFields[parser.AnnotationHeaderParam] = []string{"name", "type"}
	av.requiredFields[parser.AnnotationCookieParam] = []string{"name", "type"}
	av.requiredFields[parser.AnnotationBody] = []string{"type"}
	av.requiredFields[parser.AnnotationResponse] = []string{"status", "type"}
	av.requiredFields[parser.AnnotationSecurity] = []string{"name"}

	// WebSocket annotation required fields
	av.requiredFields[parser.AnnotationWebSocket] = []string{"path"}
	av.requiredFields[parser.AnnotationConnectionParam] = []string{"name", "type"}
	av.requiredFields[parser.AnnotationMessage] = []string{"type"}
	av.requiredFields[parser.AnnotationPayload] = []string{"type"}

	// Custom validators for specific annotation types
	av.validators[parser.AnnotationRoute] = av.validateRoute
	av.validators[parser.AnnotationWebSocket] = av.validateWebSocketPath
	av.validators[parser.AnnotationResponse] = av.validateResponse
	av.validators[parser.AnnotationPathParam] = av.validateParameter
	av.validators[parser.AnnotationQueryParam] = av.validateParameter
	av.validators[parser.AnnotationHeaderParam] = av.validateParameter
	av.validators[parser.AnnotationCookieParam] = av.validateParameter
}

// ValidateSyntax validates annotation syntax and format
func (av *annotationValidator) ValidateSyntax(annotation parser.Annotation) error {
	// Check if annotation type is supported
	if annotation.Type == "" {
		return fmt.Errorf("annotation type is empty at %s:%d",
			annotation.Location.File, annotation.Location.Line)
	}

	// Validate annotation name format (should start with @)
	if annotation.Name != "" && !strings.HasPrefix(annotation.Name, "@") {
		return fmt.Errorf("annotation name should start with @ at %s:%d",
			annotation.Location.File, annotation.Location.Line)
	}

	// Check for valid field names (no special characters except underscore)
	for fieldName := range annotation.Fields {
		if !isValidFieldName(fieldName) {
			return fmt.Errorf("invalid field name '%s' in annotation at %s:%d",
				fieldName, annotation.Location.File, annotation.Location.Line)
		}
	}

	return nil
}

// ValidateRequiredFields checks for required annotation fields
func (av *annotationValidator) ValidateRequiredFields(annotation parser.Annotation) error {
	required, exists := av.requiredFields[annotation.Type]
	if !exists {
		// No required fields defined for this annotation type
		return nil
	}

	var missing []string
	for _, field := range required {
		if _, ok := annotation.Fields[field]; !ok {
			// Also check if the value field contains the required data
			if field == "value" && annotation.Value != "" {
				continue
			}
			missing = append(missing, field)
		}
	}

	if len(missing) > 0 {
		return fmt.Errorf("missing required fields %v for annotation %s at %s:%d",
			missing, annotation.Type, annotation.Location.File, annotation.Location.Line)
	}

	return nil
}

// ValidateValueTypes validates annotation value types
func (av *annotationValidator) ValidateValueTypes(annotation parser.Annotation) error {
	// Run custom validator if exists
	if validator, exists := av.validators[annotation.Type]; exists {
		if err := validator(annotation); err != nil {
			return err
		}
	}

	// Validate common field types
	if typeField, ok := annotation.Fields["type"]; ok {
		if !isValidType(typeField) {
			return fmt.Errorf("invalid type '%s' in annotation at %s:%d",
				typeField, annotation.Location.File, annotation.Location.Line)
		}
	}

	if requiredField, ok := annotation.Fields["required"]; ok {
		if !isValidBoolean(requiredField) {
			return fmt.Errorf("invalid boolean value '%s' for required field at %s:%d",
				requiredField, annotation.Location.File, annotation.Location.Line)
		}
	}

	return nil
}

// validateRoute validates route annotation
func (av *annotationValidator) validateRoute(annotation parser.Annotation) error {
	path := annotation.Value
	if path == "" {
		path = annotation.Fields["value"]
	}

	if !strings.HasPrefix(path, "/") {
		return fmt.Errorf("route path must start with / at %s:%d",
			annotation.Location.File, annotation.Location.Line)
	}

	// Validate path parameter syntax {param}
	pathParamRegex := regexp.MustCompile(`\{([a-zA-Z0-9_]+)\}`)
	matches := pathParamRegex.FindAllStringSubmatch(path, -1)

	// Check for invalid characters in path
	validPathRegex := regexp.MustCompile(`^[a-zA-Z0-9/_\-{}.]+$`)
	if !validPathRegex.MatchString(path) {
		return fmt.Errorf("route path contains invalid characters at %s:%d",
			annotation.Location.File, annotation.Location.Line)
	}

	// Validate path parameters are properly formatted
	for _, match := range matches {
		paramName := match[1]
		if paramName == "" {
			return fmt.Errorf("empty path parameter in route at %s:%d",
				annotation.Location.File, annotation.Location.Line)
		}
	}

	return nil
}

// validateWebSocketPath validates WebSocket path annotation
func (av *annotationValidator) validateWebSocketPath(annotation parser.Annotation) error {
	path := annotation.Fields["path"]
	if path == "" {
		path = annotation.Value
	}

	if !strings.HasPrefix(path, "/") {
		return fmt.Errorf("WebSocket path must start with / at %s:%d",
			annotation.Location.File, annotation.Location.Line)
	}

	return nil
}

// validateResponse validates response annotation
func (av *annotationValidator) validateResponse(annotation parser.Annotation) error {
	statusCode := annotation.Fields["status"]
	if statusCode == "" {
		return fmt.Errorf("response status code is required at %s:%d",
			annotation.Location.File, annotation.Location.Line)
	}

	// Validate status code is a valid HTTP status code
	if !isValidHTTPStatusCode(statusCode) {
		return fmt.Errorf("invalid HTTP status code '%s' at %s:%d",
			statusCode, annotation.Location.File, annotation.Location.Line)
	}

	return nil
}

// validateParameter validates parameter annotations
func (av *annotationValidator) validateParameter(annotation parser.Annotation) error {
	paramName := annotation.Fields["name"]
	if paramName == "" {
		return fmt.Errorf("parameter name is required at %s:%d",
			annotation.Location.File, annotation.Location.Line)
	}

	// Validate parameter name format
	if !isValidParameterName(paramName) {
		return fmt.Errorf("invalid parameter name '%s' at %s:%d",
			paramName, annotation.Location.File, annotation.Location.Line)
	}

	return nil
}

// Helper functions

func isValidFieldName(name string) bool {
	matched, _ := regexp.MatchString(`^[a-zA-Z][a-zA-Z0-9_.]*$`, name)
	return matched
}

func isValidType(typeName string) bool {
	// Allow basic types, struct references, and array types
	validTypes := []string{
		"string", "int", "int32", "int64", "float", "float32", "float64",
		"bool", "boolean", "number", "integer", "array", "object",
	}

	for _, valid := range validTypes {
		if typeName == valid {
			return true
		}
	}

	// Check for struct references (e.g., dto.User, models.Product)
	structRefRegex := regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_]*(\.[a-zA-Z][a-zA-Z0-9_]*)*$`)
	if structRefRegex.MatchString(typeName) {
		return true
	}

	// Check for array types (e.g., []string, []dto.User)
	if strings.HasPrefix(typeName, "[]") {
		return isValidType(strings.TrimPrefix(typeName, "[]"))
	}

	return false
}

func isValidBoolean(value string) bool {
	lower := strings.ToLower(value)
	return lower == "true" || lower == "false"
}

func isValidHTTPStatusCode(code string) bool {
	// Check if it's a valid HTTP status code (100-599)
	matched, _ := regexp.MatchString(`^[1-5][0-9]{2}$`, code)
	return matched
}

func isValidParameterName(name string) bool {
	// Parameter names should be alphanumeric with underscores
	matched, _ := regexp.MatchString(`^[a-zA-Z][a-zA-Z0-9_]*$`, name)
	return matched
}
