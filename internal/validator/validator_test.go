package validator

import (
	"testing"

	"github.com/muratmirgun/socketeer/internal/parser"
)

func TestNew(t *testing.T) {
	v := New()
	if v == nil {
		t.Fatal("New() returned nil")
	}
}

func TestValidator_ValidateAnnotations(t *testing.T) {
	v := New()

	tests := []struct {
		name        string
		annotations []parser.Annotation
		wantErrors  int
	}{
		{
			name: "valid annotations",
			annotations: []parser.Annotation{
				{
					Type:     parser.AnnotationRoute,
					Value:    "/api/users",
					Location: parser.Location{File: "test.go", Line: 10},
				},
				{
					Type: parser.AnnotationPathParam,
					Fields: map[string]string{
						"name": "id",
						"type": "string",
					},
					Location: parser.Location{File: "test.go", Line: 11},
				},
			},
			wantErrors: 0,
		},
		{
			name: "annotation with syntax error",
			annotations: []parser.Annotation{
				{
					Type:     "",
					Value:    "/api/users",
					Location: parser.Location{File: "test.go", Line: 10},
				},
			},
			wantErrors: 1,
		},
		{
			name: "annotation with missing required field",
			annotations: []parser.Annotation{
				{
					Type:     parser.AnnotationRoute,
					Location: parser.Location{File: "test.go", Line: 10},
				},
			},
			wantErrors: 2, // Missing required field + invalid route path
		},
		{
			name: "multiple errors",
			annotations: []parser.Annotation{
				{
					Type:     parser.AnnotationRoute,
					Value:    "api/users", // Missing leading slash
					Location: parser.Location{File: "test.go", Line: 10},
				},
				{
					Type: parser.AnnotationPathParam,
					Fields: map[string]string{
						"name": "id",
						// Missing type field
					},
					Location: parser.Location{File: "test.go", Line: 11},
				},
			},
			wantErrors: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			errors, err := v.ValidateAnnotations(tt.annotations)
			if err != nil {
				t.Errorf("ValidateAnnotations() unexpected error: %v", err)
			}

			if len(errors) != tt.wantErrors {
				t.Errorf("ValidateAnnotations() got %d errors, want %d", len(errors), tt.wantErrors)
				for _, e := range errors {
					t.Logf("  - %s: %s", e.Field, e.Message)
				}
			}
		})
	}
}

func TestValidator_ValidateParseResult(t *testing.T) {
	v := New()

	tests := []struct {
		name       string
		result     *parser.ParseResult
		wantErrors int
	}{
		{
			name: "valid parse result",
			result: &parser.ParseResult{
				RESTEndpoints: []parser.RESTEndpoint{
					{
						Method: parser.MethodGET,
						Path:   "/api/users",
						Responses: []parser.Response{
							{
								StatusCode:  200,
								Description: "Success",
							},
						},
					},
				},
			},
			wantErrors: 0,
		},
		{
			name: "endpoint with missing path",
			result: &parser.ParseResult{
				RESTEndpoints: []parser.RESTEndpoint{
					{
						Method: parser.MethodGET,
						Path:   "",
					},
				},
			},
			wantErrors: 2, // Missing path and missing responses
		},
		{
			name: "endpoint with invalid method",
			result: &parser.ParseResult{
				RESTEndpoints: []parser.RESTEndpoint{
					{
						Method: "INVALID",
						Path:   "/api/users",
					},
				},
			},
			wantErrors: 2, // Invalid method and missing responses
		},
		{
			name: "endpoint with path param not required",
			result: &parser.ParseResult{
				RESTEndpoints: []parser.RESTEndpoint{
					{
						Method: parser.MethodGET,
						Path:   "/api/users/{id}",
						Parameters: []parser.Parameter{
							{
								Name:     "id",
								In:       parser.LocationPath,
								Required: false, // Should be true
								Schema:   &parser.Schema{Type: "string"},
							},
						},
						Responses: []parser.Response{
							{
								StatusCode:  200,
								Description: "Success",
							},
						},
					},
				},
			},
			wantErrors: 1, // Path param must be required
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			errors, err := v.ValidateSpec(tt.result)
			if err != nil {
				t.Errorf("ValidateSpec() unexpected error: %v", err)
			}

			if len(errors) != tt.wantErrors {
				t.Errorf("ValidateSpec() got %d errors, want %d", len(errors), tt.wantErrors)
				for _, e := range errors {
					t.Logf("  - %s: %s (severity: %v)", e.Field, e.Message, e.Severity)
				}
			}
		})
	}
}

func TestValidator_ValidateRESTEndpoint(t *testing.T) {
	v := New().(*validator)

	tests := []struct {
		name       string
		endpoint   parser.RESTEndpoint
		wantErrors int
	}{
		{
			name: "valid endpoint",
			endpoint: parser.RESTEndpoint{
				Method: parser.MethodGET,
				Path:   "/api/users",
				Parameters: []parser.Parameter{
					{
						Name:     "page",
						In:       parser.LocationQuery,
						Required: false,
						Schema:   &parser.Schema{Type: "integer"},
					},
				},
				Responses: []parser.Response{
					{
						StatusCode:  200,
						Description: "Success",
					},
				},
			},
			wantErrors: 0,
		},
		{
			name: "endpoint with invalid schema",
			endpoint: parser.RESTEndpoint{
				Method: parser.MethodPOST,
				Path:   "/api/users",
				RequestBody: &parser.RequestBody{
					Content: map[string]parser.MediaType{
						"application/json": {
							Schema: &parser.Schema{
								Type: "array",
								// Missing items
							},
						},
					},
				},
				Responses: []parser.Response{
					{
						StatusCode:  201,
						Description: "Created",
					},
				},
			},
			wantErrors: 1, // Array without items
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			errors := v.validateRESTEndpoint(tt.endpoint, 0)

			if len(errors) != tt.wantErrors {
				t.Errorf("validateRESTEndpoint() got %d errors, want %d", len(errors), tt.wantErrors)
				for _, e := range errors {
					t.Logf("  - %s: %s", e.Field, e.Message)
				}
			}
		})
	}
}

func TestValidator_ValidateWSEndpoint(t *testing.T) {
	v := New().(*validator)

	tests := []struct {
		name       string
		endpoint   parser.WSEndpoint
		wantErrors int
	}{
		{
			name: "valid WebSocket endpoint",
			endpoint: parser.WSEndpoint{
				Path: "/ws/chat",
				Messages: []parser.WSMessage{
					{
						Type:      "chat.message",
						Direction: parser.DirectionBidirectional,
						Schema:    &parser.Schema{Type: "object"},
					},
				},
			},
			wantErrors: 0,
		},
		{
			name: "endpoint with missing path",
			endpoint: parser.WSEndpoint{
				Path: "",
				Messages: []parser.WSMessage{
					{
						Type:   "chat.message",
						Schema: &parser.Schema{Type: "object"},
					},
				},
			},
			wantErrors: 1, // Missing path
		},
		{
			name: "endpoint with message missing type",
			endpoint: parser.WSEndpoint{
				Path: "/ws/chat",
				Messages: []parser.WSMessage{
					{
						Type:   "",
						Schema: &parser.Schema{Type: "object"},
					},
				},
			},
			wantErrors: 1, // Missing message type
		},
		{
			name: "endpoint with invalid schema",
			endpoint: parser.WSEndpoint{
				Path: "/ws/chat",
				Messages: []parser.WSMessage{
					{
						Type: "chat.message",
						Schema: &parser.Schema{
							Type: "array",
							// Missing items
						},
					},
				},
			},
			wantErrors: 1, // Array without items
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			errors := v.validateWSEndpoint(tt.endpoint, 0)

			if len(errors) != tt.wantErrors {
				t.Errorf("validateWSEndpoint() got %d errors, want %d", len(errors), tt.wantErrors)
				for _, e := range errors {
					t.Logf("  - %s: %s", e.Field, e.Message)
				}
			}
		})
	}
}

func TestValidationError_Error(t *testing.T) {
	err := ValidationError{
		Type:     ErrorTypeSyntax,
		Field:    "test",
		Message:  "test error",
		Severity: SeverityError,
		Location: parser.Location{
			File:   "test.go",
			Line:   10,
			Column: 5,
		},
	}

	if err.Error() != "test error" {
		t.Errorf("Error() = %v, want %v", err.Error(), "test error")
	}
}

func TestValidator_ValidateSpec(t *testing.T) {
	v := New()

	tests := []struct {
		name       string
		result     *parser.ParseResult
		wantErrors int
	}{
		{
			name: "valid spec with REST and WebSocket",
			result: &parser.ParseResult{
				RESTEndpoints: []parser.RESTEndpoint{
					{
						Method: parser.MethodGET,
						Path:   "/api/users",
						Responses: []parser.Response{
							{StatusCode: 200, Description: "Success"},
						},
					},
				},
				WSEndpoints: []parser.WSEndpoint{
					{
						Path: "/ws/chat",
						Messages: []parser.WSMessage{
							{Type: "message", Direction: parser.DirectionBidirectional},
						},
					},
				},
			},
			wantErrors: 0,
		},
		{
			name: "spec with multiple errors",
			result: &parser.ParseResult{
				RESTEndpoints: []parser.RESTEndpoint{
					{
						Method: "",
						Path:   "",
					},
				},
				WSEndpoints: []parser.WSEndpoint{
					{
						Path: "",
					},
				},
			},
			wantErrors: 4, // Multiple validation errors
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			errors, err := v.ValidateSpec(tt.result)
			if err != nil {
				t.Errorf("ValidateSpec() unexpected error: %v", err)
			}

			if len(errors) < tt.wantErrors {
				t.Errorf("ValidateSpec() got %d errors, want at least %d", len(errors), tt.wantErrors)
			}
		})
	}
}

func TestValidator_ValidateWSEndpointWithLifecycle(t *testing.T) {
	v := New().(*validator)

	endpoint := parser.WSEndpoint{
		Path: "/ws/chat",
		OnConnect: &parser.EventHandler{
			Description: "Connected",
			Schema: &parser.Schema{
				Type: "object",
			},
		},
		OnDisconnect: &parser.EventHandler{
			Description: "Disconnected",
		},
		OnError: &parser.EventHandler{
			Description: "Error",
		},
		Messages: []parser.WSMessage{
			{
				Type:      "message",
				Direction: parser.DirectionBidirectional,
				Schema: &parser.Schema{
					Type: "object",
				},
			},
		},
	}

	errors := v.validateWSEndpoint(endpoint, 0)

	if len(errors) > 0 {
		t.Errorf("validateWSEndpoint() got %d errors, want 0", len(errors))
		for _, e := range errors {
			t.Logf("  - %s: %s", e.Field, e.Message)
		}
	}
}

func TestValidator_ValidateRESTEndpointWithSecurity(t *testing.T) {
	v := New().(*validator)

	endpoint := parser.RESTEndpoint{
		Method: parser.MethodGET,
		Path:   "/api/secure",
		Security: []parser.SecurityRequirement{
			{Name: "BearerAuth", Scopes: []string{"read"}},
		},
		Responses: []parser.Response{
			{StatusCode: 200, Description: "Success"},
		},
	}

	errors := v.validateRESTEndpoint(endpoint, 0)

	if len(errors) > 0 {
		t.Errorf("validateRESTEndpoint() got %d errors, want 0", len(errors))
	}
}

func TestValidator_ValidateRESTEndpointWithRequestBody(t *testing.T) {
	v := New().(*validator)

	endpoint := parser.RESTEndpoint{
		Method: parser.MethodPOST,
		Path:   "/api/users",
		RequestBody: &parser.RequestBody{
			Required: true,
			Content: map[string]parser.MediaType{
				"application/json": {
					Schema: &parser.Schema{
						Type: "object",
						Properties: map[string]*parser.Schema{
							"name": {Type: "string"},
						},
					},
				},
			},
		},
		Responses: []parser.Response{
			{StatusCode: 201, Description: "Created"},
		},
	}

	errors := v.validateRESTEndpoint(endpoint, 0)

	if len(errors) > 0 {
		t.Errorf("validateRESTEndpoint() got %d errors, want 0", len(errors))
	}
}

func TestValidator_ValidateWSEndpointWithConnectionParams(t *testing.T) {
	v := New().(*validator)

	endpoint := parser.WSEndpoint{
		Path: "/ws/chat",
		ConnectionParams: []parser.Parameter{
			{
				Name:     "token",
				In:       parser.LocationQuery,
				Required: true,
				Schema: &parser.Schema{
					Type: "string",
				},
			},
		},
		Messages: []parser.WSMessage{
			{
				Type:      "message",
				Direction: parser.DirectionBidirectional,
				Schema: &parser.Schema{
					Type: "object",
				},
			},
		},
	}

	errors := v.validateWSEndpoint(endpoint, 0)

	if len(errors) > 0 {
		t.Errorf("validateWSEndpoint() got %d errors, want 0", len(errors))
	}
}
