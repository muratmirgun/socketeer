package validator

import (
	"testing"

	"github.com/muratmirgun/socketeer/internal/parser"
)

func TestAnnotationValidator_ValidateSyntax(t *testing.T) {
	av := NewAnnotationValidator()

	tests := []struct {
		name        string
		annotation  parser.Annotation
		expectError bool
	}{
		{
			name: "valid annotation",
			annotation: parser.Annotation{
				Type:  parser.AnnotationRoute,
				Name:  "@Route",
				Value: "/api/users",
				Fields: map[string]string{
					"method": "GET",
				},
				Location: parser.Location{File: "test.go", Line: 10},
			},
			expectError: false,
		},
		{
			name: "empty annotation type",
			annotation: parser.Annotation{
				Type:     "",
				Name:     "@Route",
				Location: parser.Location{File: "test.go", Line: 10},
			},
			expectError: true,
		},
		{
			name: "invalid field name",
			annotation: parser.Annotation{
				Type: parser.AnnotationRoute,
				Name: "@Route",
				Fields: map[string]string{
					"invalid-field": "value",
				},
				Location: parser.Location{File: "test.go", Line: 10},
			},
			expectError: true,
		},
		{
			name: "valid field with underscore",
			annotation: parser.Annotation{
				Type: parser.AnnotationRoute,
				Name: "@Route",
				Fields: map[string]string{
					"field_name": "value",
				},
				Location: parser.Location{File: "test.go", Line: 10},
			},
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := av.ValidateSyntax(tt.annotation)
			if (err != nil) != tt.expectError {
				t.Errorf("ValidateSyntax() error = %v, expectError %v", err, tt.expectError)
			}
		})
	}
}

func TestAnnotationValidator_ValidateRequiredFields(t *testing.T) {
	av := NewAnnotationValidator()

	tests := []struct {
		name        string
		annotation  parser.Annotation
		expectError bool
	}{
		{
			name: "route with value",
			annotation: parser.Annotation{
				Type:     parser.AnnotationRoute,
				Value:    "/api/users",
				Location: parser.Location{File: "test.go", Line: 10},
			},
			expectError: false,
		},
		{
			name: "route without value",
			annotation: parser.Annotation{
				Type:     parser.AnnotationRoute,
				Location: parser.Location{File: "test.go", Line: 10},
			},
			expectError: true,
		},
		{
			name: "path param with required fields",
			annotation: parser.Annotation{
				Type: parser.AnnotationPathParam,
				Fields: map[string]string{
					"name": "id",
					"type": "string",
				},
				Location: parser.Location{File: "test.go", Line: 10},
			},
			expectError: false,
		},
		{
			name: "path param missing type",
			annotation: parser.Annotation{
				Type: parser.AnnotationPathParam,
				Fields: map[string]string{
					"name": "id",
				},
				Location: parser.Location{File: "test.go", Line: 10},
			},
			expectError: true,
		},
		{
			name: "response with required fields",
			annotation: parser.Annotation{
				Type: parser.AnnotationResponse,
				Fields: map[string]string{
					"status": "200",
					"type":   "dto.User",
				},
				Location: parser.Location{File: "test.go", Line: 10},
			},
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := av.ValidateRequiredFields(tt.annotation)
			if (err != nil) != tt.expectError {
				t.Errorf("ValidateRequiredFields() error = %v, expectError %v", err, tt.expectError)
			}
		})
	}
}

func TestAnnotationValidator_ValidateValueTypes(t *testing.T) {
	av := NewAnnotationValidator()

	tests := []struct {
		name        string
		annotation  parser.Annotation
		expectError bool
	}{
		{
			name: "valid type",
			annotation: parser.Annotation{
				Type: parser.AnnotationPathParam,
				Fields: map[string]string{
					"name": "id",
					"type": "string",
				},
				Location: parser.Location{File: "test.go", Line: 10},
			},
			expectError: false,
		},
		{
			name: "valid struct reference",
			annotation: parser.Annotation{
				Type: parser.AnnotationBody,
				Fields: map[string]string{
					"type": "dto.CreateUserRequest",
				},
				Location: parser.Location{File: "test.go", Line: 10},
			},
			expectError: false,
		},
		{
			name: "valid array type",
			annotation: parser.Annotation{
				Type: parser.AnnotationBody,
				Fields: map[string]string{
					"type": "[]dto.User",
				},
				Location: parser.Location{File: "test.go", Line: 10},
			},
			expectError: false,
		},
		{
			name: "valid boolean",
			annotation: parser.Annotation{
				Type: parser.AnnotationPathParam,
				Fields: map[string]string{
					"name":     "id",
					"type":     "string",
					"required": "true",
				},
				Location: parser.Location{File: "test.go", Line: 10},
			},
			expectError: false,
		},
		{
			name: "invalid boolean",
			annotation: parser.Annotation{
				Type: parser.AnnotationPathParam,
				Fields: map[string]string{
					"name":     "id",
					"type":     "string",
					"required": "yes",
				},
				Location: parser.Location{File: "test.go", Line: 10},
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := av.ValidateValueTypes(tt.annotation)
			if (err != nil) != tt.expectError {
				t.Errorf("ValidateValueTypes() error = %v, expectError %v", err, tt.expectError)
			}
		})
	}
}

func TestAnnotationValidator_ValidateRoute(t *testing.T) {
	av := NewAnnotationValidator()

	tests := []struct {
		name        string
		annotation  parser.Annotation
		expectError bool
	}{
		{
			name: "valid route",
			annotation: parser.Annotation{
				Type:     parser.AnnotationRoute,
				Value:    "/api/users",
				Location: parser.Location{File: "test.go", Line: 10},
			},
			expectError: false,
		},
		{
			name: "valid route with path param",
			annotation: parser.Annotation{
				Type:     parser.AnnotationRoute,
				Value:    "/api/users/{id}",
				Location: parser.Location{File: "test.go", Line: 10},
			},
			expectError: false,
		},
		{
			name: "route without leading slash",
			annotation: parser.Annotation{
				Type:     parser.AnnotationRoute,
				Value:    "api/users",
				Location: parser.Location{File: "test.go", Line: 10},
			},
			expectError: true,
		},
		{
			name: "route with invalid characters",
			annotation: parser.Annotation{
				Type:     parser.AnnotationRoute,
				Value:    "/api/users/<id>",
				Location: parser.Location{File: "test.go", Line: 10},
			},
			expectError: true,
		},
		{
			name: "route with empty path param",
			annotation: parser.Annotation{
				Type:     parser.AnnotationRoute,
				Value:    "/api/users/{}",
				Location: parser.Location{File: "test.go", Line: 10},
			},
			expectError: false, // Empty braces are technically valid path syntax
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := av.ValidateValueTypes(tt.annotation)
			if (err != nil) != tt.expectError {
				t.Errorf("ValidateRoute() error = %v, expectError %v", err, tt.expectError)
			}
		})
	}
}

func TestAnnotationValidator_ValidateResponse(t *testing.T) {
	av := NewAnnotationValidator()

	tests := []struct {
		name        string
		annotation  parser.Annotation
		expectError bool
	}{
		{
			name: "valid response",
			annotation: parser.Annotation{
				Type: parser.AnnotationResponse,
				Fields: map[string]string{
					"status": "200",
					"type":   "dto.User",
				},
				Location: parser.Location{File: "test.go", Line: 10},
			},
			expectError: false,
		},
		{
			name: "valid 4xx response",
			annotation: parser.Annotation{
				Type: parser.AnnotationResponse,
				Fields: map[string]string{
					"status": "404",
					"type":   "dto.Error",
				},
				Location: parser.Location{File: "test.go", Line: 10},
			},
			expectError: false,
		},
		{
			name: "invalid status code",
			annotation: parser.Annotation{
				Type: parser.AnnotationResponse,
				Fields: map[string]string{
					"status": "999",
					"type":   "dto.Error",
				},
				Location: parser.Location{File: "test.go", Line: 10},
			},
			expectError: true,
		},
		{
			name: "missing status code",
			annotation: parser.Annotation{
				Type: parser.AnnotationResponse,
				Fields: map[string]string{
					"type": "dto.User",
				},
				Location: parser.Location{File: "test.go", Line: 10},
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := av.ValidateValueTypes(tt.annotation)
			if (err != nil) != tt.expectError {
				t.Errorf("ValidateResponse() error = %v, expectError %v", err, tt.expectError)
			}
		})
	}
}

func TestAnnotationValidator_ValidateParameter(t *testing.T) {
	av := NewAnnotationValidator()

	tests := []struct {
		name        string
		annotation  parser.Annotation
		expectError bool
	}{
		{
			name: "valid parameter",
			annotation: parser.Annotation{
				Type: parser.AnnotationPathParam,
				Fields: map[string]string{
					"name": "user_id",
					"type": "string",
				},
				Location: parser.Location{File: "test.go", Line: 10},
			},
			expectError: false,
		},
		{
			name: "invalid parameter name with dash",
			annotation: parser.Annotation{
				Type: parser.AnnotationPathParam,
				Fields: map[string]string{
					"name": "user-id",
					"type": "string",
				},
				Location: parser.Location{File: "test.go", Line: 10},
			},
			expectError: true,
		},
		{
			name: "invalid parameter name starting with number",
			annotation: parser.Annotation{
				Type: parser.AnnotationPathParam,
				Fields: map[string]string{
					"name": "1user",
					"type": "string",
				},
				Location: parser.Location{File: "test.go", Line: 10},
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := av.ValidateValueTypes(tt.annotation)
			if (err != nil) != tt.expectError {
				t.Errorf("ValidateParameter() error = %v, expectError %v", err, tt.expectError)
			}
		})
	}
}

func TestAnnotationValidator_ValidateWebSocketPath(t *testing.T) {
	av := NewAnnotationValidator()

	tests := []struct {
		name        string
		annotation  parser.Annotation
		expectError bool
	}{
		{
			name: "valid WebSocket path",
			annotation: parser.Annotation{
				Type:     parser.AnnotationWebSocket,
				Value:    "/ws/chat",
				Location: parser.Location{File: "test.go", Line: 10},
			},
			expectError: false,
		},
		{
			name: "WebSocket path without leading slash",
			annotation: parser.Annotation{
				Type:     parser.AnnotationWebSocket,
				Value:    "ws/chat",
				Location: parser.Location{File: "test.go", Line: 10},
			},
			expectError: true,
		},
		{
			name: "WebSocket path with query params",
			annotation: parser.Annotation{
				Type:     parser.AnnotationWebSocket,
				Value:    "/ws/chat?token=abc",
				Location: parser.Location{File: "test.go", Line: 10},
			},
			expectError: false, // Query params are allowed in WebSocket paths
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := av.ValidateValueTypes(tt.annotation)
			if (err != nil) != tt.expectError {
				t.Errorf("ValidateWebSocketPath() error = %v, expectError %v", err, tt.expectError)
			}
		})
	}
}

func TestValidationError_String(t *testing.T) {
	err := ValidationError{
		Type:     ErrorTypeSyntax,
		Field:    "test.field",
		Message:  "test message",
		Severity: SeverityError,
		Location: parser.Location{
			File:   "test.go",
			Line:   10,
			Column: 5,
		},
	}

	str := err.String()
	if str == "" {
		t.Error("String() should not return empty string")
	}

	if !contains(str, "test.go") {
		t.Error("String() should contain file name")
	}

	if !contains(str, "test message") {
		t.Error("String() should contain message")
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > len(substr) && (s[:len(substr)] == substr || s[len(s)-len(substr):] == substr || containsMiddle(s, substr)))
}

func containsMiddle(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
