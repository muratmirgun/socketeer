package generator

import (
	"fmt"

	"github.com/muratmirgun/socketeer/internal/parser"
)

// OpenAPISpec represents an OpenAPI 3.0 specification
type OpenAPISpec struct {
	OpenAPI    string                `json:"openapi" yaml:"openapi"`
	Info       Info                  `json:"info" yaml:"info"`
	Servers    []Server              `json:"servers,omitempty" yaml:"servers,omitempty"`
	Paths      map[string]*PathItem  `json:"paths" yaml:"paths"`
	Components *Components           `json:"components,omitempty" yaml:"components,omitempty"`
	Security   []map[string][]string `json:"security,omitempty" yaml:"security,omitempty"`
	Tags       []Tag                 `json:"tags,omitempty" yaml:"tags,omitempty"`
}

// Info represents API information
type Info struct {
	Title       string   `json:"title" yaml:"title"`
	Version     string   `json:"version" yaml:"version"`
	Description string   `json:"description,omitempty" yaml:"description,omitempty"`
	Contact     *Contact `json:"contact,omitempty" yaml:"contact,omitempty"`
	License     *License `json:"license,omitempty" yaml:"license,omitempty"`
}

// Contact represents contact information
type Contact struct {
	Name  string `json:"name,omitempty" yaml:"name,omitempty"`
	Email string `json:"email,omitempty" yaml:"email,omitempty"`
	URL   string `json:"url,omitempty" yaml:"url,omitempty"`
}

// License represents license information
type License struct {
	Name string `json:"name" yaml:"name"`
	URL  string `json:"url,omitempty" yaml:"url,omitempty"`
}

// Server represents a server configuration
type Server struct {
	URL         string `json:"url" yaml:"url"`
	Description string `json:"description,omitempty" yaml:"description,omitempty"`
}

// PathItem represents an OpenAPI path item
type PathItem struct {
	Summary     string      `json:"summary,omitempty" yaml:"summary,omitempty"`
	Description string      `json:"description,omitempty" yaml:"description,omitempty"`
	Get         *Operation  `json:"get,omitempty" yaml:"get,omitempty"`
	Post        *Operation  `json:"post,omitempty" yaml:"post,omitempty"`
	Put         *Operation  `json:"put,omitempty" yaml:"put,omitempty"`
	Patch       *Operation  `json:"patch,omitempty" yaml:"patch,omitempty"`
	Delete      *Operation  `json:"delete,omitempty" yaml:"delete,omitempty"`
	Head        *Operation  `json:"head,omitempty" yaml:"head,omitempty"`
	Options     *Operation  `json:"options,omitempty" yaml:"options,omitempty"`
	Parameters  []Parameter `json:"parameters,omitempty" yaml:"parameters,omitempty"`
}

// Operation represents an OpenAPI operation
type Operation struct {
	Tags        []string              `json:"tags,omitempty" yaml:"tags,omitempty"`
	Summary     string                `json:"summary,omitempty" yaml:"summary,omitempty"`
	Description string                `json:"description,omitempty" yaml:"description,omitempty"`
	OperationID string                `json:"operationId,omitempty" yaml:"operationId,omitempty"`
	Parameters  []Parameter           `json:"parameters,omitempty" yaml:"parameters,omitempty"`
	RequestBody *RequestBody          `json:"requestBody,omitempty" yaml:"requestBody,omitempty"`
	Responses   map[string]*Response  `json:"responses" yaml:"responses"`
	Security    []map[string][]string `json:"security,omitempty" yaml:"security,omitempty"`
	Deprecated  bool                  `json:"deprecated,omitempty" yaml:"deprecated,omitempty"`
}

// Parameter represents an OpenAPI parameter
type Parameter struct {
	Name        string      `json:"name" yaml:"name"`
	In          string      `json:"in" yaml:"in"`
	Description string      `json:"description,omitempty" yaml:"description,omitempty"`
	Required    bool        `json:"required,omitempty" yaml:"required,omitempty"`
	Schema      *Schema     `json:"schema,omitempty" yaml:"schema,omitempty"`
	Example     interface{} `json:"example,omitempty" yaml:"example,omitempty"`
}

// RequestBody represents an OpenAPI request body
type RequestBody struct {
	Description string               `json:"description,omitempty" yaml:"description,omitempty"`
	Required    bool                 `json:"required,omitempty" yaml:"required,omitempty"`
	Content     map[string]MediaType `json:"content" yaml:"content"`
}

// Response represents an OpenAPI response
type Response struct {
	Description string               `json:"description" yaml:"description"`
	Content     map[string]MediaType `json:"content,omitempty" yaml:"content,omitempty"`
	Headers     map[string]*Header   `json:"headers,omitempty" yaml:"headers,omitempty"`
}

// MediaType represents a media type with schema
type MediaType struct {
	Schema  *Schema     `json:"schema,omitempty" yaml:"schema,omitempty"`
	Example interface{} `json:"example,omitempty" yaml:"example,omitempty"`
}

// Header represents a response header
type Header struct {
	Description string  `json:"description,omitempty" yaml:"description,omitempty"`
	Schema      *Schema `json:"schema,omitempty" yaml:"schema,omitempty"`
}

// Schema represents a JSON schema
type Schema struct {
	Type                 string             `json:"type,omitempty" yaml:"type,omitempty"`
	Format               string             `json:"format,omitempty" yaml:"format,omitempty"`
	Description          string             `json:"description,omitempty" yaml:"description,omitempty"`
	Properties           map[string]*Schema `json:"properties,omitempty" yaml:"properties,omitempty"`
	Items                *Schema            `json:"items,omitempty" yaml:"items,omitempty"`
	Required             []string           `json:"required,omitempty" yaml:"required,omitempty"`
	Enum                 []interface{}      `json:"enum,omitempty" yaml:"enum,omitempty"`
	Example              interface{}        `json:"example,omitempty" yaml:"example,omitempty"`
	Default              interface{}        `json:"default,omitempty" yaml:"default,omitempty"`
	Minimum              *float64           `json:"minimum,omitempty" yaml:"minimum,omitempty"`
	Maximum              *float64           `json:"maximum,omitempty" yaml:"maximum,omitempty"`
	MinLength            *int               `json:"minLength,omitempty" yaml:"minLength,omitempty"`
	MaxLength            *int               `json:"maxLength,omitempty" yaml:"maxLength,omitempty"`
	Pattern              string             `json:"pattern,omitempty" yaml:"pattern,omitempty"`
	AdditionalProperties interface{}        `json:"additionalProperties,omitempty" yaml:"additionalProperties,omitempty"`
	Ref                  string             `json:"$ref,omitempty" yaml:"$ref,omitempty"`
	AllOf                []*Schema          `json:"allOf,omitempty" yaml:"allOf,omitempty"`
	AnyOf                []*Schema          `json:"anyOf,omitempty" yaml:"anyOf,omitempty"`
	OneOf                []*Schema          `json:"oneOf,omitempty" yaml:"oneOf,omitempty"`
}

// Components holds reusable objects
type Components struct {
	Schemas         map[string]*Schema         `json:"schemas,omitempty" yaml:"schemas,omitempty"`
	Responses       map[string]*Response       `json:"responses,omitempty" yaml:"responses,omitempty"`
	Parameters      map[string]*Parameter      `json:"parameters,omitempty" yaml:"parameters,omitempty"`
	RequestBodies   map[string]*RequestBody    `json:"requestBodies,omitempty" yaml:"requestBodies,omitempty"`
	SecuritySchemes map[string]*SecurityScheme `json:"securitySchemes,omitempty" yaml:"securitySchemes,omitempty"`
}

// SecurityScheme represents a security scheme
type SecurityScheme struct {
	Type             string      `json:"type" yaml:"type"`
	Description      string      `json:"description,omitempty" yaml:"description,omitempty"`
	Name             string      `json:"name,omitempty" yaml:"name,omitempty"`
	In               string      `json:"in,omitempty" yaml:"in,omitempty"`
	Scheme           string      `json:"scheme,omitempty" yaml:"scheme,omitempty"`
	BearerFormat     string      `json:"bearerFormat,omitempty" yaml:"bearerFormat,omitempty"`
	Flows            *OAuthFlows `json:"flows,omitempty" yaml:"flows,omitempty"`
	OpenIDConnectURL string      `json:"openIdConnectUrl,omitempty" yaml:"openIdConnectUrl,omitempty"`
}

// OAuthFlows represents OAuth flows
type OAuthFlows struct {
	Implicit          *OAuthFlow `json:"implicit,omitempty" yaml:"implicit,omitempty"`
	Password          *OAuthFlow `json:"password,omitempty" yaml:"password,omitempty"`
	ClientCredentials *OAuthFlow `json:"clientCredentials,omitempty" yaml:"clientCredentials,omitempty"`
	AuthorizationCode *OAuthFlow `json:"authorizationCode,omitempty" yaml:"authorizationCode,omitempty"`
}

// OAuthFlow represents an OAuth flow
type OAuthFlow struct {
	AuthorizationURL string            `json:"authorizationUrl,omitempty" yaml:"authorizationUrl,omitempty"`
	TokenURL         string            `json:"tokenUrl,omitempty" yaml:"tokenUrl,omitempty"`
	RefreshURL       string            `json:"refreshUrl,omitempty" yaml:"refreshUrl,omitempty"`
	Scopes           map[string]string `json:"scopes" yaml:"scopes"`
}

// Tag represents an OpenAPI tag
type Tag struct {
	Name        string `json:"name" yaml:"name"`
	Description string `json:"description,omitempty" yaml:"description,omitempty"`
}

// OpenAPIGenerator generates OpenAPI 3.0 specifications
type OpenAPIGenerator struct {
	spec *OpenAPISpec
}

// NewOpenAPIGenerator creates a new OpenAPI generator
func NewOpenAPIGenerator() *OpenAPIGenerator {
	return &OpenAPIGenerator{
		spec: &OpenAPISpec{
			OpenAPI: "3.0.0",
			Paths:   make(map[string]*PathItem),
		},
	}
}

// Generate generates an OpenAPI specification from parse results
func (g *OpenAPIGenerator) Generate(parseResult *parser.ParseResult) (*OpenAPISpec, error) {
	if parseResult == nil {
		return nil, fmt.Errorf("parse result is nil")
	}

	// Initialize spec
	g.spec = &OpenAPISpec{
		OpenAPI: "3.0.0",
		Paths:   make(map[string]*PathItem),
	}

	// Generate Info section
	g.generateInfo(parseResult.Info)

	// Generate Servers section
	g.generateServers(parseResult.Info.Servers)

	// Generate Tags section
	g.generateTags(parseResult.RESTEndpoints)

	// Generate Paths section
	if err := g.generatePaths(parseResult.RESTEndpoints); err != nil {
		return nil, fmt.Errorf("failed to generate paths: %w", err)
	}

	// Generate Components section
	if err := g.generateComponents(parseResult); err != nil {
		return nil, fmt.Errorf("failed to generate components: %w", err)
	}

	return g.spec, nil
}

// generateInfo generates the Info section
func (g *OpenAPIGenerator) generateInfo(apiInfo parser.APIInfo) {
	info := Info{
		Title:       apiInfo.Title,
		Version:     apiInfo.Version,
		Description: apiInfo.Description,
	}

	// Add contact if provided
	if apiInfo.Contact.Name != "" || apiInfo.Contact.Email != "" || apiInfo.Contact.URL != "" {
		info.Contact = &Contact{
			Name:  apiInfo.Contact.Name,
			Email: apiInfo.Contact.Email,
			URL:   apiInfo.Contact.URL,
		}
	}

	// Add license if provided
	if apiInfo.License.Name != "" {
		info.License = &License{
			Name: apiInfo.License.Name,
			URL:  apiInfo.License.URL,
		}
	}

	g.spec.Info = info
}

// generateServers generates the Servers section
func (g *OpenAPIGenerator) generateServers(servers []parser.Server) {
	if len(servers) == 0 {
		return
	}

	g.spec.Servers = make([]Server, len(servers))
	for i, srv := range servers {
		g.spec.Servers[i] = Server{
			URL:         srv.URL,
			Description: srv.Description,
		}
	}
}

// generateTags generates the Tags section
func (g *OpenAPIGenerator) generateTags(endpoints []parser.RESTEndpoint) {
	tagMap := make(map[string]bool)
	var tags []Tag

	for _, endpoint := range endpoints {
		for _, tag := range endpoint.Tags {
			if !tagMap[tag] {
				tagMap[tag] = true
				tags = append(tags, Tag{Name: tag})
			}
		}
	}

	if len(tags) > 0 {
		g.spec.Tags = tags
	}
}

// generatePaths generates the Paths section
func (g *OpenAPIGenerator) generatePaths(endpoints []parser.RESTEndpoint) error {
	for _, endpoint := range endpoints {
		pathItem, exists := g.spec.Paths[endpoint.Path]
		if !exists {
			pathItem = &PathItem{}
			g.spec.Paths[endpoint.Path] = pathItem
		}

		operation, err := g.createOperation(endpoint)
		if err != nil {
			return fmt.Errorf("failed to create operation for %s %s: %w", endpoint.Method, endpoint.Path, err)
		}

		// Assign operation to the appropriate HTTP method
		switch endpoint.Method {
		case parser.MethodGET:
			pathItem.Get = operation
		case parser.MethodPOST:
			pathItem.Post = operation
		case parser.MethodPUT:
			pathItem.Put = operation
		case parser.MethodPATCH:
			pathItem.Patch = operation
		case parser.MethodDELETE:
			pathItem.Delete = operation
		case parser.MethodHEAD:
			pathItem.Head = operation
		case parser.MethodOPTIONS:
			pathItem.Options = operation
		default:
			return fmt.Errorf("unsupported HTTP method: %s", endpoint.Method)
		}
	}

	return nil
}

// createOperation creates an Operation from a REST endpoint
func (g *OpenAPIGenerator) createOperation(endpoint parser.RESTEndpoint) (*Operation, error) {
	operation := &Operation{
		Tags:        endpoint.Tags,
		Summary:     endpoint.Summary,
		Description: endpoint.Description,
		OperationID: endpoint.OperationID,
		Parameters:  []Parameter{},
		Responses:   make(map[string]*Response),
		Deprecated:  endpoint.Deprecated,
	}

	// Add parameters
	for _, param := range endpoint.Parameters {
		operation.Parameters = append(operation.Parameters, g.convertParameter(param))
	}

	// Add request body
	if endpoint.RequestBody != nil {
		operation.RequestBody = g.convertRequestBody(endpoint.RequestBody)
	}

	// Add responses
	for _, resp := range endpoint.Responses {
		statusCode := fmt.Sprintf("%d", resp.StatusCode)
		operation.Responses[statusCode] = g.convertResponse(resp)
	}

	// Ensure at least a default response exists
	if len(operation.Responses) == 0 {
		operation.Responses["200"] = &Response{
			Description: "Success",
		}
	}

	// Add security requirements
	if len(endpoint.Security) > 0 {
		operation.Security = make([]map[string][]string, len(endpoint.Security))
		for i, sec := range endpoint.Security {
			operation.Security[i] = map[string][]string{
				sec.Name: sec.Scopes,
			}
		}
	}

	return operation, nil
}

// convertParameter converts a parser.Parameter to an OpenAPI Parameter
func (g *OpenAPIGenerator) convertParameter(param parser.Parameter) Parameter {
	p := Parameter{
		Name:        param.Name,
		In:          string(param.In),
		Description: param.Description,
		Required:    param.Required,
		Example:     param.Example,
	}

	if param.Schema != nil {
		p.Schema = g.convertSchema(param.Schema)
	}

	return p
}

// convertRequestBody converts a parser.RequestBody to an OpenAPI RequestBody
func (g *OpenAPIGenerator) convertRequestBody(body *parser.RequestBody) *RequestBody {
	rb := &RequestBody{
		Description: body.Description,
		Required:    body.Required,
		Content:     make(map[string]MediaType),
	}

	for contentType, mediaType := range body.Content {
		rb.Content[contentType] = MediaType{
			Schema:  g.convertSchema(mediaType.Schema),
			Example: mediaType.Example,
		}
	}

	return rb
}

// convertResponse converts a parser.Response to an OpenAPI Response
func (g *OpenAPIGenerator) convertResponse(resp parser.Response) *Response {
	r := &Response{
		Description: resp.Description,
		Content:     make(map[string]MediaType),
		Headers:     make(map[string]*Header),
	}

	for contentType, mediaType := range resp.Content {
		r.Content[contentType] = MediaType{
			Schema:  g.convertSchema(mediaType.Schema),
			Example: mediaType.Example,
		}
	}

	for headerName, header := range resp.Headers {
		r.Headers[headerName] = &Header{
			Description: header.Description,
			Schema:      g.convertSchema(header.Schema),
		}
	}

	return r
}

// convertSchema converts a parser.Schema to an OpenAPI Schema
func (g *OpenAPIGenerator) convertSchema(schema *parser.Schema) *Schema {
	if schema == nil {
		return nil
	}

	s := &Schema{
		Type:                 schema.Type,
		Format:               schema.Format,
		Description:          schema.Description,
		Required:             schema.Required,
		Enum:                 schema.Enum,
		Example:              schema.Example,
		Default:              schema.Default,
		Minimum:              schema.Minimum,
		Maximum:              schema.Maximum,
		MinLength:            schema.MinLength,
		MaxLength:            schema.MaxLength,
		Pattern:              schema.Pattern,
		AdditionalProperties: schema.AdditionalProperties,
		Ref:                  schema.Ref,
	}

	// Convert properties
	if len(schema.Properties) > 0 {
		s.Properties = make(map[string]*Schema)
		for name, prop := range schema.Properties {
			s.Properties[name] = g.convertSchema(prop)
		}
	}

	// Convert items
	if schema.Items != nil {
		s.Items = g.convertSchema(schema.Items)
	}

	// Convert composition schemas
	if len(schema.AllOf) > 0 {
		s.AllOf = make([]*Schema, len(schema.AllOf))
		for i, sch := range schema.AllOf {
			s.AllOf[i] = g.convertSchema(sch)
		}
	}

	if len(schema.AnyOf) > 0 {
		s.AnyOf = make([]*Schema, len(schema.AnyOf))
		for i, sch := range schema.AnyOf {
			s.AnyOf[i] = g.convertSchema(sch)
		}
	}

	if len(schema.OneOf) > 0 {
		s.OneOf = make([]*Schema, len(schema.OneOf))
		for i, sch := range schema.OneOf {
			s.OneOf[i] = g.convertSchema(sch)
		}
	}

	return s
}

// generateComponents generates the Components section
func (g *OpenAPIGenerator) generateComponents(parseResult *parser.ParseResult) error {
	if len(parseResult.Schemas) == 0 && len(parseResult.RESTEndpoints) == 0 {
		return nil
	}

	g.spec.Components = &Components{
		Schemas:         make(map[string]*Schema),
		SecuritySchemes: make(map[string]*SecurityScheme),
	}

	// Add schemas from parse result
	for name, schema := range parseResult.Schemas {
		g.spec.Components.Schemas[name] = g.convertSchema(&schema)
	}

	// Extract and add security schemes from endpoints
	securitySchemes := g.extractSecuritySchemes(parseResult.RESTEndpoints)
	for name, scheme := range securitySchemes {
		g.spec.Components.SecuritySchemes[name] = scheme
	}

	return nil
}

// extractSecuritySchemes extracts unique security schemes from endpoints
func (g *OpenAPIGenerator) extractSecuritySchemes(endpoints []parser.RESTEndpoint) map[string]*SecurityScheme {
	schemes := make(map[string]*SecurityScheme)

	for _, endpoint := range endpoints {
		for _, sec := range endpoint.Security {
			if _, exists := schemes[sec.Name]; !exists {
				// Create a default security scheme
				// In a real implementation, this would be configured or extracted from annotations
				schemes[sec.Name] = &SecurityScheme{
					Type:   "http",
					Scheme: "bearer",
				}
			}
		}
	}

	return schemes
}
