package generator

import (
	"testing"
)

func TestNewOpenAPIValidator(t *testing.T) {
	validator := NewOpenAPIValidator()
	if validator == nil {
		t.Fatal("NewOpenAPIValidator returned nil")
	}
	if validator.errors == nil {
		t.Error("errors slice should be initialized")
	}
}

func TestValidate(t *testing.T) {
	tests := []struct {
		name       string
		spec       *OpenAPISpec
		wantErrors int
		checkError string
	}{
		{
			name:       "nil spec",
			spec:       nil,
			wantErrors: 1,
			checkError: "specification is nil",
		},
		{
			name: "valid minimal spec",
			spec: &OpenAPISpec{
				OpenAPI: "3.0.0",
				Info: Info{
					Title:   "Test API",
					Version: "1.0.0",
				},
				Paths: map[string]*PathItem{
					"/users": {
						Get: &Operation{
							Responses: map[string]*Response{
								"200": {
									Description: "Success",
								},
							},
						},
					},
				},
			},
			wantErrors: 0,
		},
		{
			name: "missing OpenAPI version",
			spec: &OpenAPISpec{
				Info: Info{
					Title:   "Test API",
					Version: "1.0.0",
				},
				Paths: map[string]*PathItem{
					"/test": {
						Get: &Operation{
							Responses: map[string]*Response{
								"200": {Description: "OK"},
							},
						},
					},
				},
			},
			wantErrors: 1,
			checkError: "OpenAPI version is required",
		},
		{
			name: "missing info title",
			spec: &OpenAPISpec{
				OpenAPI: "3.0.0",
				Info: Info{
					Version: "1.0.0",
				},
				Paths: map[string]*PathItem{
					"/test": {
						Get: &Operation{
							Responses: map[string]*Response{
								"200": {Description: "OK"},
							},
						},
					},
				},
			},
			wantErrors: 1,
			checkError: "title is required",
		},
		{
			name: "missing info version",
			spec: &OpenAPISpec{
				OpenAPI: "3.0.0",
				Info: Info{
					Title: "Test API",
				},
				Paths: map[string]*PathItem{
					"/test": {
						Get: &Operation{
							Responses: map[string]*Response{
								"200": {Description: "OK"},
							},
						},
					},
				},
			},
			wantErrors: 1,
			checkError: "version is required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			validator := NewOpenAPIValidator()
			errors := validator.Validate(tt.spec)

			if len(errors) != tt.wantErrors {
				t.Errorf("got %d errors, want %d", len(errors), tt.wantErrors)
				for _, err := range errors {
					t.Logf("  - %s: %s", err.Field, err.Message)
				}
			}

			if tt.checkError != "" {
				found := false
				for _, err := range errors {
					if err.Message == tt.checkError {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("expected error message %q not found", tt.checkError)
				}
			}
		})
	}
}

func TestValidatePaths(t *testing.T) {
	tests := []struct {
		name       string
		paths      map[string]*PathItem
		wantErrors int
	}{
		{
			name:       "empty paths",
			paths:      map[string]*PathItem{},
			wantErrors: 1, // warning about no paths
		},
		{
			name: "valid path",
			paths: map[string]*PathItem{
				"/users": {
					Get: &Operation{
						Responses: map[string]*Response{
							"200": {Description: "Success"},
						},
					},
				},
			},
			wantErrors: 0,
		},
		{
			name: "invalid path - no leading slash",
			paths: map[string]*PathItem{
				"users": {
					Get: &Operation{
						Responses: map[string]*Response{
							"200": {Description: "Success"},
						},
					},
				},
			},
			wantErrors: 1,
		},
		{
			name: "path with no operations",
			paths: map[string]*PathItem{
				"/users": {},
			},
			wantErrors: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			validator := NewOpenAPIValidator()
			validator.validatePaths(tt.paths)

			if len(validator.errors) != tt.wantErrors {
				t.Errorf("got %d errors, want %d", len(validator.errors), tt.wantErrors)
			}
		})
	}
}

func TestValidateOperation(t *testing.T) {
	tests := []struct {
		name       string
		operation  *Operation
		wantErrors int
	}{
		{
			name:       "nil operation",
			operation:  nil,
			wantErrors: 0,
		},
		{
			name: "valid operation",
			operation: &Operation{
				Summary: "Get users",
				Responses: map[string]*Response{
					"200": {Description: "Success"},
				},
			},
			wantErrors: 0,
		},
		{
			name: "operation without responses",
			operation: &Operation{
				Summary:   "Get users",
				Responses: map[string]*Response{},
			},
			wantErrors: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			validator := NewOpenAPIValidator()
			validator.validateOperation("test", tt.operation)

			if len(validator.errors) != tt.wantErrors {
				t.Errorf("got %d errors, want %d", len(validator.errors), tt.wantErrors)
			}
		})
	}
}

func TestValidateParameter(t *testing.T) {
	tests := []struct {
		name       string
		param      Parameter
		wantErrors int
	}{
		{
			name: "valid query parameter",
			param: Parameter{
				Name: "page",
				In:   "query",
				Schema: &Schema{
					Type: "integer",
				},
			},
			wantErrors: 0,
		},
		{
			name: "valid path parameter",
			param: Parameter{
				Name:     "id",
				In:       "path",
				Required: true,
				Schema: &Schema{
					Type: "string",
				},
			},
			wantErrors: 0,
		},
		{
			name: "missing name",
			param: Parameter{
				In: "query",
				Schema: &Schema{
					Type: "string",
				},
			},
			wantErrors: 1,
		},
		{
			name: "missing location",
			param: Parameter{
				Name: "test",
				Schema: &Schema{
					Type: "string",
				},
			},
			wantErrors: 1,
		},
		{
			name: "invalid location",
			param: Parameter{
				Name: "test",
				In:   "invalid",
				Schema: &Schema{
					Type: "string",
				},
			},
			wantErrors: 1,
		},
		{
			name: "path parameter not required",
			param: Parameter{
				Name:     "id",
				In:       "path",
				Required: false,
				Schema: &Schema{
					Type: "string",
				},
			},
			wantErrors: 1,
		},
		{
			name: "missing schema",
			param: Parameter{
				Name: "test",
				In:   "query",
			},
			wantErrors: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			validator := NewOpenAPIValidator()
			validator.validateParameter("test", tt.param)

			if len(validator.errors) != tt.wantErrors {
				t.Errorf("got %d errors, want %d", len(validator.errors), tt.wantErrors)
				for _, err := range validator.errors {
					t.Logf("  - %s: %s", err.Field, err.Message)
				}
			}
		})
	}
}

func TestValidateSchema(t *testing.T) {
	tests := []struct {
		name       string
		schema     *Schema
		wantErrors int
	}{
		{
			name:       "nil schema",
			schema:     nil,
			wantErrors: 0,
		},
		{
			name: "valid string schema",
			schema: &Schema{
				Type: "string",
			},
			wantErrors: 0,
		},
		{
			name: "valid reference",
			schema: &Schema{
				Ref: "#/components/schemas/User",
			},
			wantErrors: 0,
		},
		{
			name: "invalid type",
			schema: &Schema{
				Type: "invalid",
			},
			wantErrors: 1,
		},
		{
			name: "array without items",
			schema: &Schema{
				Type: "array",
			},
			wantErrors: 1,
		},
		{
			name: "valid array with items",
			schema: &Schema{
				Type: "array",
				Items: &Schema{
					Type: "string",
				},
			},
			wantErrors: 0,
		},
		{
			name: "invalid minimum/maximum",
			schema: &Schema{
				Type:    "number",
				Minimum: floatPtr(10.0),
				Maximum: floatPtr(5.0),
			},
			wantErrors: 1,
		},
		{
			name: "invalid minLength/maxLength",
			schema: &Schema{
				Type:      "string",
				MinLength: intPtr(10),
				MaxLength: intPtr(5),
			},
			wantErrors: 1,
		},
		{
			name: "invalid pattern",
			schema: &Schema{
				Type:    "string",
				Pattern: "[invalid",
			},
			wantErrors: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			validator := NewOpenAPIValidator()
			validator.validateSchema("test", tt.schema)

			if len(validator.errors) != tt.wantErrors {
				t.Errorf("got %d errors, want %d", len(validator.errors), tt.wantErrors)
				for _, err := range validator.errors {
					t.Logf("  - %s: %s", err.Field, err.Message)
				}
			}
		})
	}
}

func TestValidateSecurityScheme(t *testing.T) {
	tests := []struct {
		name       string
		scheme     *SecurityScheme
		wantErrors int
	}{
		{
			name:       "nil scheme",
			scheme:     nil,
			wantErrors: 0,
		},
		{
			name: "valid apiKey scheme",
			scheme: &SecurityScheme{
				Type: "apiKey",
				Name: "api_key",
				In:   "header",
			},
			wantErrors: 0,
		},
		{
			name: "valid http scheme",
			scheme: &SecurityScheme{
				Type:   "http",
				Scheme: "bearer",
			},
			wantErrors: 0,
		},
		{
			name: "missing type",
			scheme: &SecurityScheme{
				Name: "api_key",
			},
			wantErrors: 1,
		},
		{
			name: "invalid type",
			scheme: &SecurityScheme{
				Type: "invalid",
			},
			wantErrors: 1,
		},
		{
			name: "apiKey without name",
			scheme: &SecurityScheme{
				Type: "apiKey",
				In:   "header",
			},
			wantErrors: 1,
		},
		{
			name: "apiKey without in",
			scheme: &SecurityScheme{
				Type: "apiKey",
				Name: "api_key",
			},
			wantErrors: 1,
		},
		{
			name: "http without scheme",
			scheme: &SecurityScheme{
				Type: "http",
			},
			wantErrors: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			validator := NewOpenAPIValidator()
			validator.validateSecurityScheme("test", tt.scheme)

			if len(validator.errors) != tt.wantErrors {
				t.Errorf("got %d errors, want %d", len(validator.errors), tt.wantErrors)
				for _, err := range validator.errors {
					t.Logf("  - %s: %s", err.Field, err.Message)
				}
			}
		})
	}
}

func TestValidateResponse(t *testing.T) {
	tests := []struct {
		name       string
		response   *Response
		wantErrors int
	}{
		{
			name:       "nil response",
			response:   nil,
			wantErrors: 1,
		},
		{
			name: "valid response",
			response: &Response{
				Description: "Success",
			},
			wantErrors: 0,
		},
		{
			name: "missing description",
			response: &Response{
				Content: map[string]MediaType{
					"application/json": {
						Schema: &Schema{Type: "string"},
					},
				},
			},
			wantErrors: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			validator := NewOpenAPIValidator()
			validator.validateResponse("test", tt.response)

			if len(validator.errors) != tt.wantErrors {
				t.Errorf("got %d errors, want %d", len(validator.errors), tt.wantErrors)
			}
		})
	}
}

// Helper functions
func floatPtr(f float64) *float64 {
	return &f
}

func intPtr(i int) *int {
	return &i
}

func TestValidateRequestBody(t *testing.T) {
	tests := []struct {
		name       string
		body       *RequestBody
		wantErrors int
	}{
		{
			name:       "nil body",
			body:       nil,
			wantErrors: 0,
		},
		{
			name: "valid body",
			body: &RequestBody{
				Description: "User data",
				Required:    true,
				Content: map[string]MediaType{
					"application/json": {
						Schema: &Schema{Type: "object"},
					},
				},
			},
			wantErrors: 0,
		},
		{
			name: "body without content",
			body: &RequestBody{
				Description: "User data",
				Required:    true,
				Content:     map[string]MediaType{},
			},
			wantErrors: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			validator := NewOpenAPIValidator()
			validator.validateRequestBody("test", tt.body)

			if len(validator.errors) != tt.wantErrors {
				t.Errorf("got %d errors, want %d", len(validator.errors), tt.wantErrors)
			}
		})
	}
}

func TestValidateHeader(t *testing.T) {
	tests := []struct {
		name       string
		header     *Header
		wantErrors int
	}{
		{
			name:       "nil header",
			header:     nil,
			wantErrors: 0,
		},
		{
			name: "valid header",
			header: &Header{
				Description: "Content type",
				Schema: &Schema{
					Type: "string",
				},
			},
			wantErrors: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			validator := NewOpenAPIValidator()
			validator.validateHeader("test", tt.header)

			if len(validator.errors) != tt.wantErrors {
				t.Errorf("got %d errors, want %d", len(validator.errors), tt.wantErrors)
			}
		})
	}
}

func TestValidateComponents(t *testing.T) {
	tests := []struct {
		name       string
		components *Components
		wantErrors int
	}{
		{
			name:       "nil components",
			components: nil,
			wantErrors: 0,
		},
		{
			name: "valid components",
			components: &Components{
				Schemas: map[string]*Schema{
					"User": {
						Type: "object",
					},
				},
				SecuritySchemes: map[string]*SecurityScheme{
					"BearerAuth": {
						Type:   "http",
						Scheme: "bearer",
					},
				},
			},
			wantErrors: 0,
		},
		{
			name: "invalid schema in components",
			components: &Components{
				Schemas: map[string]*Schema{
					"InvalidArray": {
						Type: "array",
						// Missing items
					},
				},
			},
			wantErrors: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			validator := NewOpenAPIValidator()
			validator.validateComponents(tt.components)

			if len(validator.errors) != tt.wantErrors {
				t.Errorf("got %d errors, want %d", len(validator.errors), tt.wantErrors)
				for _, err := range validator.errors {
					t.Logf("  - %s: %s", err.Field, err.Message)
				}
			}
		})
	}
}

func TestValidationErrorError(t *testing.T) {
	err := ValidationError{
		Field:    "test.field",
		Message:  "test message",
		Severity: "error",
	}

	expected := "test.field: test message"
	if err.Error() != expected {
		t.Errorf("Error() = %v, want %v", err.Error(), expected)
	}
}

func TestIsValidEmail(t *testing.T) {
	validator := NewOpenAPIValidator()

	tests := []struct {
		email string
		want  bool
	}{
		{"user@example.com", true},
		{"test.user@example.co.uk", true},
		{"invalid", false},
		{"@example.com", false},
		{"user@", false},
	}

	for _, tt := range tests {
		t.Run(tt.email, func(t *testing.T) {
			got := validator.isValidEmail(tt.email)
			if got != tt.want {
				t.Errorf("isValidEmail(%q) = %v, want %v", tt.email, got, tt.want)
			}
		})
	}
}

func TestIsValidURL(t *testing.T) {
	validator := NewOpenAPIValidator()

	tests := []struct {
		url  string
		want bool
	}{
		{"https://example.com", true},
		{"http://example.com", true},
		{"ftp://example.com", false},
		{"example.com", false},
	}

	for _, tt := range tests {
		t.Run(tt.url, func(t *testing.T) {
			got := validator.isValidURL(tt.url)
			if got != tt.want {
				t.Errorf("isValidURL(%q) = %v, want %v", tt.url, got, tt.want)
			}
		})
	}
}

func TestIsValidRef(t *testing.T) {
	validator := NewOpenAPIValidator()

	tests := []struct {
		ref  string
		want bool
	}{
		{"#/components/schemas/User", true},
		{"#/definitions/User", true},
		{"invalid", false},
		{"", false},
	}

	for _, tt := range tests {
		t.Run(tt.ref, func(t *testing.T) {
			got := validator.isValidRef(tt.ref)
			if got != tt.want {
				t.Errorf("isValidRef(%q) = %v, want %v", tt.ref, got, tt.want)
			}
		})
	}
}

func TestIsValidOperationID(t *testing.T) {
	validator := NewOpenAPIValidator()

	tests := []struct {
		operationID string
		want        bool
	}{
		{"getUser", true},
		{"get_user", true},
		{"getUser123", true},
		{"get-user", false},
		{"get user", false},
	}

	for _, tt := range tests {
		t.Run(tt.operationID, func(t *testing.T) {
			got := validator.isValidOperationID(tt.operationID)
			if got != tt.want {
				t.Errorf("isValidOperationID(%q) = %v, want %v", tt.operationID, got, tt.want)
			}
		})
	}
}

func TestValidateComponentName(t *testing.T) {
	tests := []struct {
		name       string
		compName   string
		wantErrors int
	}{
		{
			name:       "valid name",
			compName:   "User",
			wantErrors: 0,
		},
		{
			name:       "valid name with underscore",
			compName:   "User_Profile",
			wantErrors: 0,
		},
		{
			name:       "valid name with dot",
			compName:   "User.Profile",
			wantErrors: 0,
		},
		{
			name:       "invalid name with space",
			compName:   "User Profile",
			wantErrors: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			validator := NewOpenAPIValidator()
			validator.validateComponentName("test", tt.compName)

			if len(validator.errors) != tt.wantErrors {
				t.Errorf("got %d errors, want %d", len(validator.errors), tt.wantErrors)
			}
		})
	}
}

func TestValidateInfo(t *testing.T) {
	tests := []struct {
		name       string
		info       Info
		wantErrors int
	}{
		{
			name: "valid info",
			info: Info{
				Title:   "Test API",
				Version: "1.0.0",
			},
			wantErrors: 0,
		},
		{
			name: "info with valid contact",
			info: Info{
				Title:   "Test API",
				Version: "1.0.0",
				Contact: &Contact{
					Email: "test@example.com",
					URL:   "https://example.com",
				},
			},
			wantErrors: 0,
		},
		{
			name: "info with invalid email",
			info: Info{
				Title:   "Test API",
				Version: "1.0.0",
				Contact: &Contact{
					Email: "invalid-email",
				},
			},
			wantErrors: 1,
		},
		{
			name: "info with invalid URL",
			info: Info{
				Title:   "Test API",
				Version: "1.0.0",
				Contact: &Contact{
					URL: "not-a-url",
				},
			},
			wantErrors: 1,
		},
		{
			name: "info with license",
			info: Info{
				Title:   "Test API",
				Version: "1.0.0",
				License: &License{
					Name: "MIT",
					URL:  "https://opensource.org/licenses/MIT",
				},
			},
			wantErrors: 0,
		},
		{
			name: "info with license missing name",
			info: Info{
				Title:   "Test API",
				Version: "1.0.0",
				License: &License{
					URL: "https://opensource.org/licenses/MIT",
				},
			},
			wantErrors: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			validator := NewOpenAPIValidator()
			validator.validateInfo(tt.info)

			if len(validator.errors) != tt.wantErrors {
				t.Errorf("got %d errors, want %d", len(validator.errors), tt.wantErrors)
				for _, err := range validator.errors {
					t.Logf("  - %s: %s", err.Field, err.Message)
				}
			}
		})
	}
}

func TestValidateOpenAPIVersion(t *testing.T) {
	tests := []struct {
		name       string
		spec       *OpenAPISpec
		wantErrors int
	}{
		{
			name: "valid version",
			spec: &OpenAPISpec{
				OpenAPI: "3.0.0",
			},
			wantErrors: 0,
		},
		{
			name: "valid version 3.0.1",
			spec: &OpenAPISpec{
				OpenAPI: "3.0.1",
			},
			wantErrors: 0,
		},
		{
			name: "invalid version 2.0",
			spec: &OpenAPISpec{
				OpenAPI: "2.0",
			},
			wantErrors: 1,
		},
		{
			name:       "missing version",
			spec:       &OpenAPISpec{},
			wantErrors: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			validator := NewOpenAPIValidator()
			validator.validateOpenAPIVersion(tt.spec)

			if len(validator.errors) != tt.wantErrors {
				t.Errorf("got %d errors, want %d", len(validator.errors), tt.wantErrors)
			}
		})
	}
}

func TestValidateSecurity(t *testing.T) {
	tests := []struct {
		name       string
		security   []map[string][]string
		components *Components
		wantErrors int
	}{
		{
			name:       "empty security",
			security:   []map[string][]string{},
			components: nil,
			wantErrors: 0,
		},
		{
			name: "valid security with defined scheme",
			security: []map[string][]string{
				{"BearerAuth": []string{}},
			},
			components: &Components{
				SecuritySchemes: map[string]*SecurityScheme{
					"BearerAuth": {
						Type:   "http",
						Scheme: "bearer",
					},
				},
			},
			wantErrors: 0,
		},
		{
			name: "security with undefined scheme",
			security: []map[string][]string{
				{"UndefinedAuth": []string{}},
			},
			components: &Components{
				SecuritySchemes: map[string]*SecurityScheme{},
			},
			wantErrors: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			validator := NewOpenAPIValidator()
			validator.validateSecurity(tt.security, tt.components)

			if len(validator.errors) != tt.wantErrors {
				t.Errorf("got %d errors, want %d", len(validator.errors), tt.wantErrors)
			}
		})
	}
}

func TestValidateTags(t *testing.T) {
	tests := []struct {
		name       string
		tags       []Tag
		wantErrors int
	}{
		{
			name:       "empty tags",
			tags:       []Tag{},
			wantErrors: 0,
		},
		{
			name: "valid tags",
			tags: []Tag{
				{Name: "users"},
				{Name: "posts"},
			},
			wantErrors: 0,
		},
		{
			name: "tag without name",
			tags: []Tag{
				{Description: "Users"},
			},
			wantErrors: 1,
		},
		{
			name: "duplicate tags",
			tags: []Tag{
				{Name: "users"},
				{Name: "users"},
			},
			wantErrors: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			validator := NewOpenAPIValidator()
			validator.validateTags(tt.tags)

			if len(validator.errors) != tt.wantErrors {
				t.Errorf("got %d errors, want %d", len(validator.errors), tt.wantErrors)
			}
		})
	}
}
