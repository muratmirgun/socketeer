package parser

import (
	"go/parser"
	"go/token"
	"testing"
)

func TestParseRESTAnnotations(t *testing.T) {
	tests := []struct {
		name        string
		source      string
		wantMethod  HTTPMethod
		wantRoute   string
		wantErr     bool
		checkParams bool
		wantParams  int
	}{
		{
			name: "GET endpoint with path param",
			source: `package main
// @GET
// @Route /api/users/{id}
// @PathParam id string required "User ID"
// @Response 200 User "Success"
func GetUser() {}`,
			wantMethod:  MethodGET,
			wantRoute:   "/api/users/{id}",
			wantErr:     false,
			checkParams: true,
			wantParams:  1,
		},
		{
			name: "POST endpoint with body",
			source: `package main
// @POST
// @Route /api/users
// @Body CreateUserRequest
// @Response 201 User "Created"
func CreateUser() {}`,
			wantMethod: MethodPOST,
			wantRoute:  "/api/users",
			wantErr:    false,
		},
		{
			name: "PUT endpoint",
			source: `package main
// @PUT
// @Route /api/users/{id}
// @PathParam id string required "User ID"
// @Body UpdateUserRequest
// @Response 200 User "Updated"
func UpdateUser() {}`,
			wantMethod: MethodPUT,
			wantRoute:  "/api/users/{id}",
			wantErr:    false,
		},
		{
			name: "DELETE endpoint",
			source: `package main
// @DELETE
// @Route /api/users/{id}
// @PathParam id string required "User ID"
// @Response 204 "No Content"
func DeleteUser() {}`,
			wantMethod: MethodDELETE,
			wantRoute:  "/api/users/{id}",
			wantErr:    false,
		},
		{
			name: "missing method",
			source: `package main
// @Route /api/users
// @Response 200 User "Success"
func GetUsers() {}`,
			wantErr: true,
		},
		{
			name: "missing route",
			source: `package main
// @GET
// @Response 200 User "Success"
func GetUsers() {}`,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fset := token.NewFileSet()
			file, err := parser.ParseFile(fset, "", tt.source, parser.ParseComments)
			if err != nil {
				t.Fatalf("failed to parse source: %v", err)
			}

			extractor := NewAnnotationExtractor(fset)
			annotations, err := extractor.Extract(nil, file.Comments)
			if err != nil {
				t.Fatalf("failed to extract annotations: %v", err)
			}

			rest, err := ParseRESTAnnotations(annotations, nil)
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseRESTAnnotations() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr {
				if rest.Method != tt.wantMethod {
					t.Errorf("Method = %v, want %v", rest.Method, tt.wantMethod)
				}
				if rest.Route != tt.wantRoute {
					t.Errorf("Route = %v, want %v", rest.Route, tt.wantRoute)
				}
				if tt.checkParams && len(rest.PathParams) != tt.wantParams {
					t.Errorf("PathParams count = %d, want %d", len(rest.PathParams), tt.wantParams)
				}
			}
		})
	}
}

func TestHTTPMethodParser(t *testing.T) {
	tests := []struct {
		name       string
		source     string
		wantMethod HTTPMethod
		wantErr    bool
	}{
		{
			name: "GET method",
			source: `package main
// @GET
func test() {}`,
			wantMethod: MethodGET,
			wantErr:    false,
		},
		{
			name: "POST method",
			source: `package main
// @POST
func test() {}`,
			wantMethod: MethodPOST,
			wantErr:    false,
		},
		{
			name: "PUT method",
			source: `package main
// @PUT
func test() {}`,
			wantMethod: MethodPUT,
			wantErr:    false,
		},
		{
			name: "PATCH method",
			source: `package main
// @PATCH
func test() {}`,
			wantMethod: MethodPATCH,
			wantErr:    false,
		},
		{
			name: "DELETE method",
			source: `package main
// @DELETE
func test() {}`,
			wantMethod: MethodDELETE,
			wantErr:    false,
		},
		{
			name: "HEAD method",
			source: `package main
// @HEAD
func test() {}`,
			wantMethod: MethodHEAD,
			wantErr:    false,
		},
		{
			name: "OPTIONS method",
			source: `package main
// @OPTIONS
func test() {}`,
			wantMethod: MethodOPTIONS,
			wantErr:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fset := token.NewFileSet()
			file, err := parser.ParseFile(fset, "", tt.source, parser.ParseComments)
			if err != nil {
				t.Fatalf("failed to parse source: %v", err)
			}

			extractor := NewAnnotationExtractor(fset)
			annotations, err := extractor.Extract(nil, file.Comments)
			if err != nil {
				t.Fatalf("failed to extract annotations: %v", err)
			}

			parser := NewHTTPMethodParser()
			method, err := parser.ParseMethod(annotations)
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseMethod() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr && method != tt.wantMethod {
				t.Errorf("ParseMethod() = %v, want %v", method, tt.wantMethod)
			}
		})
	}
}

func TestRouteParser(t *testing.T) {
	parser := NewRouteParser()

	tests := []struct {
		name      string
		route     string
		wantErr   bool
		wantValid bool
	}{
		{
			name:      "simple route",
			route:     "/api/users",
			wantErr:   false,
			wantValid: true,
		},
		{
			name:      "route with path param",
			route:     "/api/users/{id}",
			wantErr:   false,
			wantValid: true,
		},
		{
			name:      "route with multiple params",
			route:     "/api/users/{userId}/posts/{postId}",
			wantErr:   false,
			wantValid: true,
		},
		{
			name:      "missing leading slash",
			route:     "api/users",
			wantErr:   true,
			wantValid: false,
		},
		{
			name:      "empty route",
			route:     "",
			wantErr:   true,
			wantValid: false,
		},
		{
			name:      "route with spaces",
			route:     "/api/users /test",
			wantErr:   true,
			wantValid: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := parser.ValidateRoute(tt.route)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateRoute() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestRouteParser_ExtractPathParams(t *testing.T) {
	parser := NewRouteParser()

	tests := []struct {
		name       string
		route      string
		wantParams []string
	}{
		{
			name:       "no params",
			route:      "/api/users",
			wantParams: []string{},
		},
		{
			name:       "single param",
			route:      "/api/users/{id}",
			wantParams: []string{"id"},
		},
		{
			name:       "multiple params",
			route:      "/api/users/{userId}/posts/{postId}",
			wantParams: []string{"userId", "postId"},
		},
		{
			name:       "param with underscore",
			route:      "/api/users/{user_id}",
			wantParams: []string{"user_id"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			params := parser.ExtractPathParams(tt.route)
			if len(params) != len(tt.wantParams) {
				t.Errorf("ExtractPathParams() count = %d, want %d", len(params), len(tt.wantParams))
				return
			}
			for i, param := range params {
				if param != tt.wantParams[i] {
					t.Errorf("ExtractPathParams()[%d] = %v, want %v", i, param, tt.wantParams[i])
				}
			}
		})
	}
}

func TestParameterParser(t *testing.T) {
	tests := []struct {
		name     string
		source   string
		location ParameterLocation
		wantName string
		wantType string
		wantReq  bool
		wantErr  bool
	}{
		{
			name: "path parameter",
			source: `package main
// @PathParam id string required "User ID"
func test() {}`,
			location: LocationPath,
			wantName: "id",
			wantType: "string",
			wantReq:  true,
			wantErr:  false,
		},
		{
			name: "query parameter",
			source: `package main
// @QueryParam page int optional "Page number"
func test() {}`,
			location: LocationQuery,
			wantName: "page",
			wantType: "int",
			wantReq:  false,
			wantErr:  false,
		},
		{
			name: "header parameter",
			source: `package main
// @HeaderParam Authorization string required "Auth token"
func test() {}`,
			location: LocationHeader,
			wantName: "Authorization",
			wantType: "string",
			wantReq:  true,
			wantErr:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fset := token.NewFileSet()
			file, err := parser.ParseFile(fset, "", tt.source, parser.ParseComments)
			if err != nil {
				t.Fatalf("failed to parse source: %v", err)
			}

			extractor := NewAnnotationExtractor(fset)
			annotations, err := extractor.Extract(nil, file.Comments)
			if err != nil {
				t.Fatalf("failed to extract annotations: %v", err)
			}

			if len(annotations) == 0 {
				t.Fatal("no annotations found")
			}

			paramParser := NewParameterParser(nil)
			param, err := paramParser.ParseParameter(annotations[0], tt.location)
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseParameter() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr {
				if param.Name != tt.wantName {
					t.Errorf("Name = %v, want %v", param.Name, tt.wantName)
				}
				if param.Type != tt.wantType {
					t.Errorf("Type = %v, want %v", param.Type, tt.wantType)
				}
				if param.Required != tt.wantReq {
					t.Errorf("Required = %v, want %v", param.Required, tt.wantReq)
				}
			}
		})
	}
}

func TestRequestBodyParser(t *testing.T) {
	tests := []struct {
		name    string
		source  string
		wantErr bool
	}{
		{
			name: "struct reference",
			source: `package main
// @Body CreateUserRequest
func test() {}`,
			wantErr: false,
		},
		{
			name: "with package prefix",
			source: `package main
// @Body dto.CreateUserRequest
func test() {}`,
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fset := token.NewFileSet()
			file, err := parser.ParseFile(fset, "", tt.source, parser.ParseComments)
			if err != nil {
				t.Fatalf("failed to parse source: %v", err)
			}

			extractor := NewAnnotationExtractor(fset)
			annotations, err := extractor.Extract(nil, file.Comments)
			if err != nil {
				t.Fatalf("failed to extract annotations: %v", err)
			}

			bodyParser := NewRequestBodyParser(nil)
			body, err := bodyParser.ParseRequestBody(annotations)
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseRequestBody() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr && body == nil {
				t.Error("expected body to be non-nil")
			}
		})
	}
}

func TestResponseParser(t *testing.T) {
	tests := []struct {
		name           string
		source         string
		wantStatusCode int
		wantErr        bool
	}{
		{
			name: "success response",
			source: `package main
// @Response 200 User "Success"
func test() {}`,
			wantStatusCode: 200,
			wantErr:        false,
		},
		{
			name: "created response",
			source: `package main
// @Response 201 User "Created"
func test() {}`,
			wantStatusCode: 201,
			wantErr:        false,
		},
		{
			name: "error response",
			source: `package main
// @Response 404 "Not Found"
func test() {}`,
			wantStatusCode: 404,
			wantErr:        false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fset := token.NewFileSet()
			file, err := parser.ParseFile(fset, "", tt.source, parser.ParseComments)
			if err != nil {
				t.Fatalf("failed to parse source: %v", err)
			}

			extractor := NewAnnotationExtractor(fset)
			annotations, err := extractor.Extract(nil, file.Comments)
			if err != nil {
				t.Fatalf("failed to extract annotations: %v", err)
			}

			if len(annotations) == 0 {
				t.Fatal("no annotations found")
			}

			responseParser := NewResponseParser(nil)
			response, err := responseParser.ParseResponse(annotations[0])
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseResponse() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr {
				if response.StatusCode != tt.wantStatusCode {
					t.Errorf("StatusCode = %v, want %v", response.StatusCode, tt.wantStatusCode)
				}
			}
		})
	}
}

func TestSecurityParser(t *testing.T) {
	tests := []struct {
		name       string
		source     string
		wantName   string
		wantScopes int
		wantErr    bool
	}{
		{
			name: "bearer auth",
			source: `package main
// @Security BearerAuth
func test() {}`,
			wantName:   "BearerAuth",
			wantScopes: 0,
			wantErr:    false,
		},
		{
			name: "oauth with scopes",
			source: `package main
// @Security OAuth2 read,write
func test() {}`,
			wantName:   "OAuth2",
			wantScopes: 2,
			wantErr:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fset := token.NewFileSet()
			file, err := parser.ParseFile(fset, "", tt.source, parser.ParseComments)
			if err != nil {
				t.Fatalf("failed to parse source: %v", err)
			}

			extractor := NewAnnotationExtractor(fset)
			annotations, err := extractor.Extract(nil, file.Comments)
			if err != nil {
				t.Fatalf("failed to extract annotations: %v", err)
			}

			if len(annotations) == 0 {
				t.Fatal("no annotations found")
			}

			securityParser := NewSecurityParser()
			requirement, err := securityParser.ParseSecurityRequirement(annotations[0])
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseSecurityRequirement() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr {
				if requirement.Name != tt.wantName {
					t.Errorf("Name = %v, want %v", requirement.Name, tt.wantName)
				}
				if len(requirement.Scopes) != tt.wantScopes {
					t.Errorf("Scopes count = %v, want %v", len(requirement.Scopes), tt.wantScopes)
				}
			}
		})
	}
}
