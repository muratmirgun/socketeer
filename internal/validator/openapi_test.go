package validator

import (
	"testing"

	"github.com/muratmirgun/socketeer/internal/generator"
)

func TestNewOpenAPIValidator(t *testing.T) {
	v := NewOpenAPIValidator()
	if v == nil {
		t.Fatal("NewOpenAPIValidator() returned nil")
	}
}

func TestOpenAPIValidator_ValidateOpenAPISpec(t *testing.T) {
	ov := NewOpenAPIValidator()

	tests := []struct {
		name        string
		spec        interface{}
		wantErrors  int
		expectError bool
	}{
		{
			name: "valid spec",
			spec: &generator.OpenAPISpec{
				OpenAPI: "3.0.0",
				Info: generator.Info{
					Title:   "Test API",
					Version: "1.0.0",
				},
				Paths: map[string]*generator.PathItem{
					"/users": {
						Get: &generator.Operation{
							Responses: map[string]*generator.Response{
								"200": {Description: "Success"},
							},
						},
					},
				},
			},
			wantErrors:  0,
			expectError: false,
		},
		{
			name: "spec with missing title",
			spec: &generator.OpenAPISpec{
				OpenAPI: "3.0.0",
				Info: generator.Info{
					Version: "1.0.0",
				},
				Paths: map[string]*generator.PathItem{
					"/users": {
						Get: &generator.Operation{
							Responses: map[string]*generator.Response{
								"200": {Description: "Success"},
							},
						},
					},
				},
			},
			wantErrors:  1,
			expectError: false,
		},
		{
			name: "spec with circular reference",
			spec: &generator.OpenAPISpec{
				OpenAPI: "3.0.0",
				Info: generator.Info{
					Title:   "Test API",
					Version: "1.0.0",
				},
				Paths: map[string]*generator.PathItem{},
				Components: &generator.Components{
					Schemas: map[string]*generator.Schema{
						"Node": {
							Type: "object",
							Properties: map[string]*generator.Schema{
								"self": {
									Ref: "#/components/schemas/Node",
								},
							},
						},
					},
				},
			},
			wantErrors:  1,
			expectError: false,
		},
		{
			name:        "invalid spec type",
			spec:        "not a spec",
			wantErrors:  0,
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			errors, err := ov.ValidateOpenAPISpec(tt.spec)

			if (err != nil) != tt.expectError {
				t.Errorf("ValidateOpenAPISpec() error = %v, expectError %v", err, tt.expectError)
				return
			}

			if !tt.expectError && len(errors) < tt.wantErrors {
				t.Errorf("ValidateOpenAPISpec() got %d errors, want at least %d", len(errors), tt.wantErrors)
				for _, e := range errors {
					t.Logf("  - %s: %s", e.Field, e.Message)
				}
			}
		})
	}
}

func TestOpenAPIValidator_ValidatePathItem(t *testing.T) {
	ov := NewOpenAPIValidator()

	tests := []struct {
		name        string
		path        string
		item        interface{}
		wantErrors  int
		expectError bool
	}{
		{
			name: "valid path item",
			path: "/users",
			item: &generator.PathItem{
				Get: &generator.Operation{
					Responses: map[string]*generator.Response{
						"200": {Description: "Success"},
					},
				},
			},
			wantErrors:  0,
			expectError: false,
		},
		{
			name: "path without leading slash",
			path: "users",
			item: &generator.PathItem{
				Get: &generator.Operation{
					Responses: map[string]*generator.Response{
						"200": {Description: "Success"},
					},
				},
			},
			wantErrors:  1,
			expectError: false,
		},
		{
			name:        "path item without operations",
			path:        "/users",
			item:        &generator.PathItem{},
			wantErrors:  1,
			expectError: false,
		},
		{
			name:        "invalid path item type",
			path:        "/users",
			item:        "not a path item",
			wantErrors:  0,
			expectError: true,
		},
		{
			name: "path item with multiple operations",
			path: "/users",
			item: &generator.PathItem{
				Get: &generator.Operation{
					Responses: map[string]*generator.Response{
						"200": {Description: "Success"},
					},
				},
				Post: &generator.Operation{
					Responses: map[string]*generator.Response{
						"201": {Description: "Created"},
					},
				},
			},
			wantErrors:  0,
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			errors, err := ov.ValidatePathItem(tt.path, tt.item)

			if (err != nil) != tt.expectError {
				t.Errorf("ValidatePathItem() error = %v, expectError %v", err, tt.expectError)
				return
			}

			if !tt.expectError && len(errors) != tt.wantErrors {
				t.Errorf("ValidatePathItem() got %d errors, want %d", len(errors), tt.wantErrors)
				for _, e := range errors {
					t.Logf("  - %s: %s", e.Field, e.Message)
				}
			}
		})
	}
}

func TestOpenAPIValidator_ValidateOperation(t *testing.T) {
	ov := NewOpenAPIValidator()

	tests := []struct {
		name        string
		operation   interface{}
		wantErrors  int
		expectError bool
	}{
		{
			name: "valid operation",
			operation: &generator.Operation{
				Responses: map[string]*generator.Response{
					"200": {Description: "Success"},
				},
			},
			wantErrors:  0,
			expectError: false,
		},
		{
			name:        "operation without responses",
			operation:   &generator.Operation{},
			wantErrors:  1,
			expectError: false,
		},
		{
			name: "operation with response missing description",
			operation: &generator.Operation{
				Responses: map[string]*generator.Response{
					"200": {Description: ""},
				},
			},
			wantErrors:  1,
			expectError: false,
		},
		{
			name: "operation with parameters",
			operation: &generator.Operation{
				Parameters: []generator.Parameter{
					{
						Name:     "id",
						In:       "path",
						Required: true,
						Schema:   &generator.Schema{Type: "string"},
					},
				},
				Responses: map[string]*generator.Response{
					"200": {Description: "Success"},
				},
			},
			wantErrors:  0,
			expectError: false,
		},
		{
			name: "operation with parameter missing name",
			operation: &generator.Operation{
				Parameters: []generator.Parameter{
					{
						In:     "query",
						Schema: &generator.Schema{Type: "string"},
					},
				},
				Responses: map[string]*generator.Response{
					"200": {Description: "Success"},
				},
			},
			wantErrors:  1,
			expectError: false,
		},
		{
			name: "operation with path parameter not required",
			operation: &generator.Operation{
				Parameters: []generator.Parameter{
					{
						Name:     "id",
						In:       "path",
						Required: false,
						Schema:   &generator.Schema{Type: "string"},
					},
				},
				Responses: map[string]*generator.Response{
					"200": {Description: "Success"},
				},
			},
			wantErrors:  1,
			expectError: false,
		},
		{
			name: "operation with request body",
			operation: &generator.Operation{
				RequestBody: &generator.RequestBody{
					Content: map[string]generator.MediaType{
						"application/json": {
							Schema: &generator.Schema{Type: "object"},
						},
					},
				},
				Responses: map[string]*generator.Response{
					"200": {Description: "Success"},
				},
			},
			wantErrors:  0,
			expectError: false,
		},
		{
			name: "operation with request body without content",
			operation: &generator.Operation{
				RequestBody: &generator.RequestBody{
					Content: map[string]generator.MediaType{},
				},
				Responses: map[string]*generator.Response{
					"200": {Description: "Success"},
				},
			},
			wantErrors:  1,
			expectError: false,
		},
		{
			name: "operation with invalid schema",
			operation: &generator.Operation{
				RequestBody: &generator.RequestBody{
					Content: map[string]generator.MediaType{
						"application/json": {
							Schema: &generator.Schema{
								Type: "array",
								// Missing items
							},
						},
					},
				},
				Responses: map[string]*generator.Response{
					"200": {Description: "Success"},
				},
			},
			wantErrors:  1,
			expectError: false,
		},
		{
			name:        "invalid operation type",
			operation:   "not an operation",
			wantErrors:  0,
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			errors, err := ov.ValidateOperation(tt.operation)

			if (err != nil) != tt.expectError {
				t.Errorf("ValidateOperation() error = %v, expectError %v", err, tt.expectError)
				return
			}

			if !tt.expectError && len(errors) != tt.wantErrors {
				t.Errorf("ValidateOperation() got %d errors, want %d", len(errors), tt.wantErrors)
				for _, e := range errors {
					t.Logf("  - %s: %s", e.Field, e.Message)
				}
			}
		})
	}
}

func TestConvertToParserSchema(t *testing.T) {
	tests := []struct {
		name      string
		genSchema *generator.Schema
		wantNil   bool
	}{
		{
			name:      "nil schema",
			genSchema: nil,
			wantNil:   true,
		},
		{
			name: "simple schema",
			genSchema: &generator.Schema{
				Type:        "string",
				Description: "A string field",
			},
			wantNil: false,
		},
		{
			name: "schema with properties",
			genSchema: &generator.Schema{
				Type: "object",
				Properties: map[string]*generator.Schema{
					"name": {Type: "string"},
					"age":  {Type: "integer"},
				},
			},
			wantNil: false,
		},
		{
			name: "schema with items",
			genSchema: &generator.Schema{
				Type: "array",
				Items: &generator.Schema{
					Type: "string",
				},
			},
			wantNil: false,
		},
		{
			name: "schema with AllOf",
			genSchema: &generator.Schema{
				AllOf: []*generator.Schema{
					{Type: "object"},
					{Ref: "#/components/schemas/Base"},
				},
			},
			wantNil: false,
		},
		{
			name: "schema with AnyOf",
			genSchema: &generator.Schema{
				AnyOf: []*generator.Schema{
					{Type: "string"},
					{Type: "number"},
				},
			},
			wantNil: false,
		},
		{
			name: "schema with OneOf",
			genSchema: &generator.Schema{
				OneOf: []*generator.Schema{
					{Type: "string"},
					{Type: "integer"},
				},
			},
			wantNil: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := convertToParserSchema(tt.genSchema)

			if tt.wantNil {
				if result != nil {
					t.Error("expected nil result")
				}
				return
			}

			if result == nil {
				t.Fatal("convertToParserSchema() returned nil")
			}

			if tt.genSchema.Type != "" && result.Type != tt.genSchema.Type {
				t.Errorf("Type = %v, want %v", result.Type, tt.genSchema.Type)
			}

			if len(tt.genSchema.Properties) > 0 && len(result.Properties) != len(tt.genSchema.Properties) {
				t.Errorf("got %d properties, want %d", len(result.Properties), len(tt.genSchema.Properties))
			}

			if tt.genSchema.Items != nil && result.Items == nil {
				t.Error("Items should be converted")
			}

			if len(tt.genSchema.AllOf) > 0 && len(result.AllOf) != len(tt.genSchema.AllOf) {
				t.Errorf("got %d AllOf schemas, want %d", len(result.AllOf), len(tt.genSchema.AllOf))
			}

			if len(tt.genSchema.AnyOf) > 0 && len(result.AnyOf) != len(tt.genSchema.AnyOf) {
				t.Errorf("got %d AnyOf schemas, want %d", len(result.AnyOf), len(tt.genSchema.AnyOf))
			}

			if len(tt.genSchema.OneOf) > 0 && len(result.OneOf) != len(tt.genSchema.OneOf) {
				t.Errorf("got %d OneOf schemas, want %d", len(result.OneOf), len(tt.genSchema.OneOf))
			}
		})
	}
}
