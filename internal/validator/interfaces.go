package validator

import (
	"github.com/muratmirgun/socketeer/internal/parser"
)

// Validator validates specifications and annotations
type Validator interface {
	ValidateSpec(spec interface{}) ([]ValidationError, error)
	ValidateAnnotations(annotations []parser.Annotation) ([]ValidationError, error)
}

// SchemaValidator validates JSON schemas
type SchemaValidator interface {
	ValidateSchema(schema *parser.Schema) error
	ValidateAgainstSchema(data interface{}, schema *parser.Schema) error
	CheckCircularReferences(schema *parser.Schema, visited map[string]bool) error
}

// OpenAPIValidator validates OpenAPI specifications
type OpenAPIValidator interface {
	ValidateOpenAPISpec(spec interface{}) ([]ValidationError, error)
	ValidatePathItem(path string, item interface{}) ([]ValidationError, error)
	ValidateOperation(op interface{}) ([]ValidationError, error)
}

// AnnotationValidator validates annotation syntax and semantics
type AnnotationValidator interface {
	ValidateSyntax(annotation parser.Annotation) error
	ValidateRequiredFields(annotation parser.Annotation) error
	ValidateValueTypes(annotation parser.Annotation) error
}

// ValidationError represents a validation error with location tracking
type ValidationError struct {
	Type     ErrorType
	Location parser.Location
	Field    string
	Message  string
	Severity Severity
}

// ErrorType categorizes validation errors
type ErrorType int

const (
	ErrorTypeSyntax ErrorType = iota
	ErrorTypeSchema
	ErrorTypeReference
	ErrorTypeConstraint
	ErrorTypeRequired
	ErrorTypeFormat
)

// Severity indicates error severity level
type Severity int

const (
	SeverityError Severity = iota
	SeverityWarning
	SeverityInfo
)

// Error implements the error interface for ValidationError
func (e ValidationError) Error() string {
	return e.Message
}

// String returns a human-readable representation of the error
func (e ValidationError) String() string {
	severityStr := "ERROR"
	switch e.Severity {
	case SeverityWarning:
		severityStr = "WARNING"
	case SeverityInfo:
		severityStr = "INFO"
	}

	if e.Location.File != "" {
		return severityStr + " at " + e.Location.File + ":" +
			string(rune(e.Location.Line)) + ":" +
			string(rune(e.Location.Column)) + " - " + e.Message
	}
	return severityStr + " - " + e.Message
}
