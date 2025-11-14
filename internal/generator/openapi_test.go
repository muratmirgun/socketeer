package generator

import (
	"testing"

	"github.com/muratmirgun/socketeer/internal/parser"
)

func TestNewOpenAPIGenerator(t *testing.T) {
	gen := NewOpenAPIGenerator()
	if gen == nil {
		t.Fatal("NewOpenAPIGenerator returned nil")
	}
	if gen.spec == nil {
		t.Error("spec should be initialized")
	}
	if gen.spec.OpenAPI != "3.0.0" {
		t.Errorf("expected OpenAPI version 3.0.0, got %s", gen.spec.OpenAPI)
	}
}

func TestGenerate(t *testing.T) {
	tests := []struct {
		name        string
		parseResult *parser.ParseResult
		wantErr     bool
		checkInfo   bool
		checkPaths  bool
	}{
		{
			name:        "nil parse result",
			parseResult: nil,
			wantErr:     true,
		},
		{
			name: "empty parse result",
			parseResult: &parser.ParseResult{
				Info: parser.APIInfo{
					Title:   "Test API",
					Version: "1.0.0",
				},
				RESTEndpoints: []parser.RESTEndpoint{},
				Schemas:       map[string]parser.Schema{},
			},
			wantErr:    false,
			checkInfo:  true,
			checkPaths: false,
		},
		{
			name: "parse result with endpoints",
			parseResult: &parser.ParseResult{
				Info: parser.APIInfo{
					Title:       "Test API",
					Version:     "1.0.0",
					Description: "A test API",
				},
				RESTEndpoints: []parser.RESTEndpoint{
					{
						Method:      parser.MethodGET,
						Path:        "/users",
						Summary:     "Get all users",
						Description: "Returns a list of users",
						Tags:        []string{"users"},
						Parameters:  []parser.Parameter{},
						Responses: []parser.Response{
							{
								StatusCode:  200,
								Description: "Success",
								Content: map[string]parser.MediaType{
									"application/json": {
										Schema: &parser.Schema{
											Type: "array",
											Items: &parser.Schema{
												Ref: "#/components/schemas/User",
											},
										},
									},
								},
							},
						},
					},
				},
				Schemas: map[string]parser.Schema{
					"User": {
						Type: "object",
						Properties: map[string]*parser.Schema{
							"id": {
								Type:   "integer",
								Format: "int64",
							},
							"name": {
								Type: "string",
							},
						},
						Required: []string{"id", "name"},
					},
				},
			},
			wantErr:    false,
			checkInfo:  true,
			checkPaths: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gen := NewOpenAPIGenerator()
			spec, err := gen.Generate(tt.parseResult)

			if (err != nil) != tt.wantErr {
				t.Errorf("Generate() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if tt.wantErr {
				return
			}

			if spec == nil {
				t.Fatal("Generate() returned nil spec")
			}

			if tt.checkInfo {
				if spec.Info.Title != tt.parseResult.Info.Title {
					t.Errorf("Info.Title = %v, want %v", spec.Info.Title, tt.parseResult.Info.Title)
				}
				if spec.Info.Version != tt.parseResult.Info.Version {
					t.Errorf("Info.Version = %v, want %v", spec.Info.Version, tt.parseResult.Info.Version)
				}
			}

			if tt.checkPaths {
				if len(spec.Paths) == 0 {
					t.Error("expected paths to be generated")
				}
			}
		})
	}
}

func TestGenerateInfo(t *testing.T) {
	tests := []struct {
		name    string
		apiInfo parser.APIInfo
		want    Info
	}{
		{
			name: "basic info",
			apiInfo: parser.APIInfo{
				Title:       "My API",
				Version:     "1.0.0",
				Description: "API Description",
			},
			want: Info{
				Title:       "My API",
				Version:     "1.0.0",
				Description: "API Description",
			},
		},
		{
			name: "info with contact",
			apiInfo: parser.APIInfo{
				Title:   "My API",
				Version: "1.0.0",
				Contact: parser.Contact{
					Name:  "John Doe",
					Email: "john@example.com",
					URL:   "https://example.com",
				},
			},
			want: Info{
				Title:   "My API",
				Version: "1.0.0",
				Contact: &Contact{
					Name:  "John Doe",
					Email: "john@example.com",
					URL:   "https://example.com",
				},
			},
		},
		{
			name: "info with license",
			apiInfo: parser.APIInfo{
				Title:   "My API",
				Version: "1.0.0",
				License: parser.License{
					Name: "MIT",
					URL:  "https://opensource.org/licenses/MIT",
				},
			},
			want: Info{
				Title:   "My API",
				Version: "1.0.0",
				License: &License{
					Name: "MIT",
					URL:  "https://opensource.org/licenses/MIT",
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gen := NewOpenAPIGenerator()
			gen.generateInfo(tt.apiInfo)

			if gen.spec.Info.Title != tt.want.Title {
				t.Errorf("Title = %v, want %v", gen.spec.Info.Title, tt.want.Title)
			}
			if gen.spec.Info.Version != tt.want.Version {
				t.Errorf("Version = %v, want %v", gen.spec.Info.Version, tt.want.Version)
			}
			if gen.spec.Info.Description != tt.want.Description {
				t.Errorf("Description = %v, want %v", gen.spec.Info.Description, tt.want.Description)
			}

			if tt.want.Contact != nil {
				if gen.spec.Info.Contact == nil {
					t.Error("expected Contact to be set")
				} else {
					if gen.spec.Info.Contact.Name != tt.want.Contact.Name {
						t.Errorf("Contact.Name = %v, want %v", gen.spec.Info.Contact.Name, tt.want.Contact.Name)
					}
				}
			}

			if tt.want.License != nil {
				if gen.spec.Info.License == nil {
					t.Error("expected License to be set")
				} else {
					if gen.spec.Info.License.Name != tt.want.License.Name {
						t.Errorf("License.Name = %v, want %v", gen.spec.Info.License.Name, tt.want.License.Name)
					}
				}
			}
		})
	}
}

func TestGeneratePaths(t *testing.T) {
	tests := []struct {
		name      string
		endpoints []parser.RESTEndpoint
		wantErr   bool
		wantPaths int
	}{
		{
			name:      "empty endpoints",
			endpoints: []parser.RESTEndpoint{},
			wantErr:   false,
			wantPaths: 0,
		},
		{
			name: "single GET endpoint",
			endpoints: []parser.RESTEndpoint{
				{
					Method:  parser.MethodGET,
					Path:    "/users",
					Summary: "Get users",
					Responses: []parser.Response{
						{StatusCode: 200, Description: "Success"},
					},
				},
			},
			wantErr:   false,
			wantPaths: 1,
		},
		{
			name: "multiple methods on same path",
			endpoints: []parser.RESTEndpoint{
				{
					Method:  parser.MethodGET,
					Path:    "/users",
					Summary: "Get users",
					Responses: []parser.Response{
						{StatusCode: 200, Description: "Success"},
					},
				},
				{
					Method:  parser.MethodPOST,
					Path:    "/users",
					Summary: "Create user",
					Responses: []parser.Response{
						{StatusCode: 201, Description: "Created"},
					},
				},
			},
			wantErr:   false,
			wantPaths: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gen := NewOpenAPIGenerator()
			err := gen.generatePaths(tt.endpoints)

			if (err != nil) != tt.wantErr {
				t.Errorf("generatePaths() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if len(gen.spec.Paths) != tt.wantPaths {
				t.Errorf("got %d paths, want %d", len(gen.spec.Paths), tt.wantPaths)
			}

			// Verify operations are set correctly
			for _, endpoint := range tt.endpoints {
				pathItem, exists := gen.spec.Paths[endpoint.Path]
				if !exists {
					t.Errorf("path %s not found", endpoint.Path)
					continue
				}

				var operation *Operation
				switch endpoint.Method {
				case parser.MethodGET:
					operation = pathItem.Get
				case parser.MethodPOST:
					operation = pathItem.Post
				case parser.MethodPUT:
					operation = pathItem.Put
				case parser.MethodPATCH:
					operation = pathItem.Patch
				case parser.MethodDELETE:
					operation = pathItem.Delete
				}

				if operation == nil {
					t.Errorf("operation for %s %s not found", endpoint.Method, endpoint.Path)
				}
			}
		})
	}
}

func TestCreateOperation(t *testing.T) {
	tests := []struct {
		name     string
		endpoint parser.RESTEndpoint
		wantErr  bool
	}{
		{
			name: "basic operation",
			endpoint: parser.RESTEndpoint{
				Method:      parser.MethodGET,
				Path:        "/users",
				Summary:     "Get users",
				Description: "Returns all users",
				Tags:        []string{"users"},
				Responses: []parser.Response{
					{StatusCode: 200, Description: "Success"},
				},
			},
			wantErr: false,
		},
		{
			name: "operation with parameters",
			endpoint: parser.RESTEndpoint{
				Method:  parser.MethodGET,
				Path:    "/users/{id}",
				Summary: "Get user by ID",
				Parameters: []parser.Parameter{
					{
						Name:     "id",
						In:       parser.LocationPath,
						Required: true,
						Schema: &parser.Schema{
							Type: "integer",
						},
					},
				},
				Responses: []parser.Response{
					{StatusCode: 200, Description: "Success"},
				},
			},
			wantErr: false,
		},
		{
			name: "operation with request body",
			endpoint: parser.RESTEndpoint{
				Method:  parser.MethodPOST,
				Path:    "/users",
				Summary: "Create user",
				RequestBody: &parser.RequestBody{
					Required: true,
					Content: map[string]parser.MediaType{
						"application/json": {
							Schema: &parser.Schema{
								Ref: "#/components/schemas/User",
							},
						},
					},
				},
				Responses: []parser.Response{
					{StatusCode: 201, Description: "Created"},
				},
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gen := NewOpenAPIGenerator()
			operation, err := gen.createOperation(tt.endpoint)

			if (err != nil) != tt.wantErr {
				t.Errorf("createOperation() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if tt.wantErr {
				return
			}

			if operation == nil {
				t.Fatal("createOperation() returned nil")
			}

			if operation.Summary != tt.endpoint.Summary {
				t.Errorf("Summary = %v, want %v", operation.Summary, tt.endpoint.Summary)
			}

			if len(tt.endpoint.Parameters) > 0 && len(operation.Parameters) == 0 {
				t.Error("expected parameters to be set")
			}

			if tt.endpoint.RequestBody != nil && operation.RequestBody == nil {
				t.Error("expected request body to be set")
			}

			if len(operation.Responses) == 0 {
				t.Error("expected at least one response")
			}
		})
	}
}

func TestConvertSchema(t *testing.T) {
	tests := []struct {
		name   string
		schema *parser.Schema
		want   *Schema
	}{
		{
			name:   "nil schema",
			schema: nil,
			want:   nil,
		},
		{
			name: "simple string schema",
			schema: &parser.Schema{
				Type:        "string",
				Description: "A string field",
			},
			want: &Schema{
				Type:        "string",
				Description: "A string field",
			},
		},
		{
			name: "schema with reference",
			schema: &parser.Schema{
				Ref: "#/components/schemas/User",
			},
			want: &Schema{
				Ref: "#/components/schemas/User",
			},
		},
		{
			name: "array schema",
			schema: &parser.Schema{
				Type: "array",
				Items: &parser.Schema{
					Type: "string",
				},
			},
			want: &Schema{
				Type: "array",
				Items: &Schema{
					Type: "string",
				},
			},
		},
		{
			name: "object schema with properties",
			schema: &parser.Schema{
				Type: "object",
				Properties: map[string]*parser.Schema{
					"name": {
						Type: "string",
					},
					"age": {
						Type: "integer",
					},
				},
				Required: []string{"name"},
			},
			want: &Schema{
				Type: "object",
				Properties: map[string]*Schema{
					"name": {
						Type: "string",
					},
					"age": {
						Type: "integer",
					},
				},
				Required: []string{"name"},
			},
		},
		{
			name: "schema with AllOf",
			schema: &parser.Schema{
				AllOf: []*parser.Schema{
					{Type: "object"},
					{Ref: "#/components/schemas/Base"},
				},
			},
			want: &Schema{
				AllOf: []*Schema{
					{Type: "object"},
					{Ref: "#/components/schemas/Base"},
				},
			},
		},
		{
			name: "schema with AnyOf",
			schema: &parser.Schema{
				AnyOf: []*parser.Schema{
					{Type: "string"},
					{Type: "number"},
				},
			},
			want: &Schema{
				AnyOf: []*Schema{
					{Type: "string"},
					{Type: "number"},
				},
			},
		},
		{
			name: "schema with OneOf",
			schema: &parser.Schema{
				OneOf: []*parser.Schema{
					{Type: "string"},
					{Type: "integer"},
				},
			},
			want: &Schema{
				OneOf: []*Schema{
					{Type: "string"},
					{Type: "integer"},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gen := NewOpenAPIGenerator()
			got := gen.convertSchema(tt.schema)

			if tt.want == nil {
				if got != nil {
					t.Errorf("expected nil, got %v", got)
				}
				return
			}

			if got == nil {
				t.Fatal("convertSchema() returned nil")
			}

			if got.Type != tt.want.Type {
				t.Errorf("Type = %v, want %v", got.Type, tt.want.Type)
			}

			if got.Ref != tt.want.Ref {
				t.Errorf("Ref = %v, want %v", got.Ref, tt.want.Ref)
			}

			if len(tt.want.Properties) > 0 && len(got.Properties) != len(tt.want.Properties) {
				t.Errorf("got %d properties, want %d", len(got.Properties), len(tt.want.Properties))
			}

			if len(tt.want.AllOf) > 0 && len(got.AllOf) != len(tt.want.AllOf) {
				t.Errorf("got %d AllOf schemas, want %d", len(got.AllOf), len(tt.want.AllOf))
			}

			if len(tt.want.AnyOf) > 0 && len(got.AnyOf) != len(tt.want.AnyOf) {
				t.Errorf("got %d AnyOf schemas, want %d", len(got.AnyOf), len(tt.want.AnyOf))
			}

			if len(tt.want.OneOf) > 0 && len(got.OneOf) != len(tt.want.OneOf) {
				t.Errorf("got %d OneOf schemas, want %d", len(got.OneOf), len(tt.want.OneOf))
			}
		})
	}
}

func TestGenerateServers(t *testing.T) {
	tests := []struct {
		name    string
		servers []parser.Server
		want    int
	}{
		{
			name:    "no servers",
			servers: []parser.Server{},
			want:    0,
		},
		{
			name: "single server",
			servers: []parser.Server{
				{URL: "https://api.example.com", Description: "Production"},
			},
			want: 1,
		},
		{
			name: "multiple servers",
			servers: []parser.Server{
				{URL: "https://api.example.com", Description: "Production"},
				{URL: "https://staging.example.com", Description: "Staging"},
			},
			want: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gen := NewOpenAPIGenerator()
			gen.generateServers(tt.servers)

			if len(gen.spec.Servers) != tt.want {
				t.Errorf("got %d servers, want %d", len(gen.spec.Servers), tt.want)
			}
		})
	}
}

func TestGenerateTags(t *testing.T) {
	tests := []struct {
		name      string
		endpoints []parser.RESTEndpoint
		wantTags  int
	}{
		{
			name:      "no endpoints",
			endpoints: []parser.RESTEndpoint{},
			wantTags:  0,
		},
		{
			name: "endpoints with tags",
			endpoints: []parser.RESTEndpoint{
				{Tags: []string{"users", "admin"}},
				{Tags: []string{"posts"}},
			},
			wantTags: 3,
		},
		{
			name: "endpoints with duplicate tags",
			endpoints: []parser.RESTEndpoint{
				{Tags: []string{"users"}},
				{Tags: []string{"users", "posts"}},
			},
			wantTags: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gen := NewOpenAPIGenerator()
			gen.generateTags(tt.endpoints)

			if len(gen.spec.Tags) != tt.wantTags {
				t.Errorf("got %d tags, want %d", len(gen.spec.Tags), tt.wantTags)
			}
		})
	}
}

func TestConvertRequestBody(t *testing.T) {
	gen := NewOpenAPIGenerator()

	body := &parser.RequestBody{
		Description: "User data",
		Required:    true,
		Content: map[string]parser.MediaType{
			"application/json": {
				Schema: &parser.Schema{
					Type: "object",
				},
			},
		},
	}

	result := gen.convertRequestBody(body)

	if result.Description != body.Description {
		t.Errorf("Description = %v, want %v", result.Description, body.Description)
	}

	if result.Required != body.Required {
		t.Errorf("Required = %v, want %v", result.Required, body.Required)
	}

	if len(result.Content) != 1 {
		t.Errorf("got %d content types, want 1", len(result.Content))
	}
}

func TestConvertParameter(t *testing.T) {
	gen := NewOpenAPIGenerator()

	param := parser.Parameter{
		Name:        "id",
		In:          parser.LocationPath,
		Description: "User ID",
		Required:    true,
		Schema: &parser.Schema{
			Type: "integer",
		},
	}

	result := gen.convertParameter(param)

	if result.Name != param.Name {
		t.Errorf("Name = %v, want %v", result.Name, param.Name)
	}

	if result.In != string(param.In) {
		t.Errorf("In = %v, want %v", result.In, param.In)
	}

	if result.Required != param.Required {
		t.Errorf("Required = %v, want %v", result.Required, param.Required)
	}
}

func TestExtractSecuritySchemes(t *testing.T) {
	gen := NewOpenAPIGenerator()

	endpoints := []parser.RESTEndpoint{
		{
			Security: []parser.SecurityRequirement{
				{Name: "BearerAuth", Scopes: []string{}},
			},
		},
		{
			Security: []parser.SecurityRequirement{
				{Name: "ApiKeyAuth", Scopes: []string{}},
			},
		},
	}

	schemes := gen.extractSecuritySchemes(endpoints)

	if len(schemes) != 2 {
		t.Errorf("got %d security schemes, want 2", len(schemes))
	}

	if _, exists := schemes["BearerAuth"]; !exists {
		t.Error("BearerAuth scheme not found")
	}

	if _, exists := schemes["ApiKeyAuth"]; !exists {
		t.Error("ApiKeyAuth scheme not found")
	}
}

func TestGenerateComponents(t *testing.T) {
	tests := []struct {
		name        string
		parseResult *parser.ParseResult
		wantErr     bool
		wantSchemas int
	}{
		{
			name: "empty schemas",
			parseResult: &parser.ParseResult{
				Schemas: map[string]parser.Schema{},
			},
			wantErr:     false,
			wantSchemas: 0,
		},
		{
			name: "with schemas",
			parseResult: &parser.ParseResult{
				Schemas: map[string]parser.Schema{
					"User": {
						Type: "object",
						Properties: map[string]*parser.Schema{
							"id":   {Type: "integer"},
							"name": {Type: "string"},
						},
					},
					"Post": {
						Type: "object",
						Properties: map[string]*parser.Schema{
							"id":    {Type: "integer"},
							"title": {Type: "string"},
						},
					},
				},
			},
			wantErr:     false,
			wantSchemas: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gen := NewOpenAPIGenerator()
			err := gen.generateComponents(tt.parseResult)

			if (err != nil) != tt.wantErr {
				t.Errorf("generateComponents() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if tt.wantSchemas == 0 {
				return
			}

			if gen.spec.Components == nil {
				t.Fatal("Components should be initialized")
			}

			if len(gen.spec.Components.Schemas) != tt.wantSchemas {
				t.Errorf("got %d schemas, want %d", len(gen.spec.Components.Schemas), tt.wantSchemas)
			}
		})
	}
}

func TestGeneratePathsWithErrors(t *testing.T) {
	gen := NewOpenAPIGenerator()

	// Test with unsupported HTTP method
	endpoints := []parser.RESTEndpoint{
		{
			Method: "INVALID",
			Path:   "/test",
			Responses: []parser.Response{
				{StatusCode: 200, Description: "OK"},
			},
		},
	}

	err := gen.generatePaths(endpoints)
	if err == nil {
		t.Error("expected error for unsupported HTTP method")
	}
}

func TestConvertResponseWithHeaders(t *testing.T) {
	gen := NewOpenAPIGenerator()

	resp := parser.Response{
		StatusCode:  200,
		Description: "Success",
		Content: map[string]parser.MediaType{
			"application/json": {
				Schema: &parser.Schema{Type: "object"},
			},
		},
		Headers: map[string]parser.Header{
			"X-Rate-Limit": {
				Description: "Rate limit",
				Schema: &parser.Schema{
					Type: "integer",
				},
			},
		},
	}

	result := gen.convertResponse(resp)

	if len(result.Headers) != 1 {
		t.Errorf("got %d headers, want 1", len(result.Headers))
	}

	if _, exists := result.Headers["X-Rate-Limit"]; !exists {
		t.Error("X-Rate-Limit header not found")
	}
}

func TestCreateOperationWithSecurity(t *testing.T) {
	gen := NewOpenAPIGenerator()

	endpoint := parser.RESTEndpoint{
		Method:  parser.MethodGET,
		Path:    "/secure",
		Summary: "Secure endpoint",
		Security: []parser.SecurityRequirement{
			{Name: "BearerAuth", Scopes: []string{"read", "write"}},
		},
		Responses: []parser.Response{
			{StatusCode: 200, Description: "OK"},
		},
	}

	operation, err := gen.createOperation(endpoint)
	if err != nil {
		t.Fatalf("createOperation() error = %v", err)
	}

	if len(operation.Security) != 1 {
		t.Errorf("got %d security requirements, want 1", len(operation.Security))
	}

	if _, exists := operation.Security[0]["BearerAuth"]; !exists {
		t.Error("BearerAuth not found in security requirements")
	}
}

func TestGenerateWithServers(t *testing.T) {
	gen := NewOpenAPIGenerator()

	parseResult := &parser.ParseResult{
		Info: parser.APIInfo{
			Title:   "Test API",
			Version: "1.0.0",
			Servers: []parser.Server{
				{URL: "https://api.example.com", Description: "Production"},
			},
		},
		RESTEndpoints: []parser.RESTEndpoint{},
		Schemas:       map[string]parser.Schema{},
	}

	spec, err := gen.Generate(parseResult)
	if err != nil {
		t.Fatalf("Generate() error = %v", err)
	}

	if len(spec.Servers) != 1 {
		t.Errorf("got %d servers, want 1", len(spec.Servers))
	}
}
