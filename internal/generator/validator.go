package generator

import (
	"fmt"
	"regexp"
	"strings"
)

// ValidationError represents a validation error
type ValidationError struct {
	Field    string
	Message  string
	Severity string
}

// Error implements the error interface
func (e ValidationError) Error() string {
	return fmt.Sprintf("%s: %s", e.Field, e.Message)
}

// OpenAPIValidator validates OpenAPI specifications
type OpenAPIValidator struct {
	errors []ValidationError
}

// NewOpenAPIValidator creates a new OpenAPI validator
func NewOpenAPIValidator() *OpenAPIValidator {
	return &OpenAPIValidator{
		errors: []ValidationError{},
	}
}

// Validate validates an OpenAPI specification
func (v *OpenAPIValidator) Validate(spec *OpenAPISpec) []ValidationError {
	v.errors = []ValidationError{}

	if spec == nil {
		v.addError("spec", "specification is nil", "error")
		return v.errors
	}

	// Validate OpenAPI version
	v.validateOpenAPIVersion(spec)

	// Validate Info section
	v.validateInfo(spec.Info)

	// Validate Paths section
	v.validatePaths(spec.Paths)

	// Validate Components section
	if spec.Components != nil {
		v.validateComponents(spec.Components)
	}

	// Validate Security section
	v.validateSecurity(spec.Security, spec.Components)

	// Validate Tags section
	v.validateTags(spec.Tags)

	return v.errors
}

// validateOpenAPIVersion validates the OpenAPI version
func (v *OpenAPIValidator) validateOpenAPIVersion(spec *OpenAPISpec) {
	if spec.OpenAPI == "" {
		v.addError("openapi", "OpenAPI version is required", "error")
		return
	}

	// Check if version is 3.0.x
	if !strings.HasPrefix(spec.OpenAPI, "3.0.") {
		v.addError("openapi", fmt.Sprintf("OpenAPI version must be 3.0.x, got %s", spec.OpenAPI), "warning")
	}
}

// validateInfo validates the Info section
func (v *OpenAPIValidator) validateInfo(info Info) {
	if info.Title == "" {
		v.addError("info.title", "title is required", "error")
	}

	if info.Version == "" {
		v.addError("info.version", "version is required", "error")
	}

	// Validate contact if present
	if info.Contact != nil {
		if info.Contact.Email != "" && !v.isValidEmail(info.Contact.Email) {
			v.addError("info.contact.email", "invalid email format", "warning")
		}
		if info.Contact.URL != "" && !v.isValidURL(info.Contact.URL) {
			v.addError("info.contact.url", "invalid URL format", "warning")
		}
	}

	// Validate license if present
	if info.License != nil {
		if info.License.Name == "" {
			v.addError("info.license.name", "license name is required when license is specified", "error")
		}
		if info.License.URL != "" && !v.isValidURL(info.License.URL) {
			v.addError("info.license.url", "invalid URL format", "warning")
		}
	}
}

// validatePaths validates the Paths section
func (v *OpenAPIValidator) validatePaths(paths map[string]*PathItem) {
	if len(paths) == 0 {
		v.addError("paths", "at least one path is required", "warning")
		return
	}

	for path, pathItem := range paths {
		// Validate path format
		if !strings.HasPrefix(path, "/") {
			v.addError(fmt.Sprintf("paths.%s", path), "path must start with /", "error")
		}

		// Validate path item
		v.validatePathItem(path, pathItem)
	}
}

// validatePathItem validates a PathItem
func (v *OpenAPIValidator) validatePathItem(path string, pathItem *PathItem) {
	if pathItem == nil {
		v.addError(fmt.Sprintf("paths.%s", path), "path item is nil", "error")
		return
	}

	operations := map[string]*Operation{
		"get":     pathItem.Get,
		"post":    pathItem.Post,
		"put":     pathItem.Put,
		"patch":   pathItem.Patch,
		"delete":  pathItem.Delete,
		"head":    pathItem.Head,
		"options": pathItem.Options,
	}

	hasOperation := false
	for method, operation := range operations {
		if operation != nil {
			hasOperation = true
			v.validateOperation(fmt.Sprintf("paths.%s.%s", path, method), operation)
		}
	}

	if !hasOperation {
		v.addError(fmt.Sprintf("paths.%s", path), "path item must have at least one operation", "error")
	}

	// Validate path-level parameters
	for i, param := range pathItem.Parameters {
		v.validateParameter(fmt.Sprintf("paths.%s.parameters[%d]", path, i), param)
	}
}

// validateOperation validates an Operation
func (v *OpenAPIValidator) validateOperation(location string, operation *Operation) {
	if operation == nil {
		return
	}

	// Validate responses (required)
	if len(operation.Responses) == 0 {
		v.addError(fmt.Sprintf("%s.responses", location), "at least one response is required", "error")
	}

	// Validate each response
	for statusCode, response := range operation.Responses {
		v.validateResponse(fmt.Sprintf("%s.responses.%s", location, statusCode), response)
	}

	// Validate parameters
	for i, param := range operation.Parameters {
		v.validateParameter(fmt.Sprintf("%s.parameters[%d]", location, i), param)
	}

	// Validate request body
	if operation.RequestBody != nil {
		v.validateRequestBody(fmt.Sprintf("%s.requestBody", location), operation.RequestBody)
	}

	// Validate operation ID uniqueness (would need to track across all operations)
	if operation.OperationID != "" && !v.isValidOperationID(operation.OperationID) {
		v.addError(fmt.Sprintf("%s.operationId", location), "operation ID should be alphanumeric with underscores", "warning")
	}
}

// validateParameter validates a Parameter
func (v *OpenAPIValidator) validateParameter(location string, param Parameter) {
	if param.Name == "" {
		v.addError(fmt.Sprintf("%s.name", location), "parameter name is required", "error")
	}

	if param.In == "" {
		v.addError(fmt.Sprintf("%s.in", location), "parameter location (in) is required", "error")
	} else {
		validLocations := []string{"query", "header", "path", "cookie"}
		if !v.contains(validLocations, param.In) {
			v.addError(fmt.Sprintf("%s.in", location), fmt.Sprintf("parameter location must be one of: %v", validLocations), "error")
		}
	}

	// Path parameters must be required
	if param.In == "path" && !param.Required {
		v.addError(fmt.Sprintf("%s.required", location), "path parameters must be required", "error")
	}

	// Validate schema
	if param.Schema == nil && param.In != "" {
		v.addError(fmt.Sprintf("%s.schema", location), "parameter schema is required", "error")
	} else if param.Schema != nil {
		v.validateSchema(fmt.Sprintf("%s.schema", location), param.Schema)
	}
}

// validateRequestBody validates a RequestBody
func (v *OpenAPIValidator) validateRequestBody(location string, body *RequestBody) {
	if body == nil {
		return
	}

	if len(body.Content) == 0 {
		v.addError(fmt.Sprintf("%s.content", location), "request body must have at least one content type", "error")
		return
	}

	for contentType, mediaType := range body.Content {
		v.validateMediaType(fmt.Sprintf("%s.content.%s", location, contentType), mediaType)
	}
}

// validateResponse validates a Response
func (v *OpenAPIValidator) validateResponse(location string, response *Response) {
	if response == nil {
		v.addError(location, "response is nil", "error")
		return
	}

	if response.Description == "" {
		v.addError(fmt.Sprintf("%s.description", location), "response description is required", "error")
	}

	// Validate content
	for contentType, mediaType := range response.Content {
		v.validateMediaType(fmt.Sprintf("%s.content.%s", location, contentType), mediaType)
	}

	// Validate headers
	for headerName, header := range response.Headers {
		v.validateHeader(fmt.Sprintf("%s.headers.%s", location, headerName), header)
	}
}

// validateMediaType validates a MediaType
func (v *OpenAPIValidator) validateMediaType(location string, mediaType MediaType) {
	if mediaType.Schema != nil {
		v.validateSchema(fmt.Sprintf("%s.schema", location), mediaType.Schema)
	}
}

// validateHeader validates a Header
func (v *OpenAPIValidator) validateHeader(location string, header *Header) {
	if header == nil {
		return
	}

	if header.Schema != nil {
		v.validateSchema(fmt.Sprintf("%s.schema", location), header.Schema)
	}
}

// validateSchema validates a Schema
func (v *OpenAPIValidator) validateSchema(location string, schema *Schema) {
	if schema == nil {
		return
	}

	// If it's a reference, validate the reference format
	if schema.Ref != "" {
		if !v.isValidRef(schema.Ref) {
			v.addError(fmt.Sprintf("%s.$ref", location), "invalid reference format", "error")
		}
		// References should not have other properties
		if schema.Type != "" || len(schema.Properties) > 0 {
			v.addError(fmt.Sprintf("%s.$ref", location), "reference should not have other properties", "warning")
		}
		return
	}

	// Validate type if present
	if schema.Type != "" {
		validTypes := []string{"string", "number", "integer", "boolean", "array", "object"}
		if !v.contains(validTypes, schema.Type) {
			v.addError(fmt.Sprintf("%s.type", location), fmt.Sprintf("invalid type, must be one of: %v", validTypes), "error")
		}

		// Type-specific validations
		if schema.Type == "array" && schema.Items == nil {
			v.addError(fmt.Sprintf("%s.items", location), "array type must have items defined", "error")
		}
	}

	// Validate items for arrays
	if schema.Items != nil {
		v.validateSchema(fmt.Sprintf("%s.items", location), schema.Items)
	}

	// Validate properties for objects
	for propName, propSchema := range schema.Properties {
		v.validateSchema(fmt.Sprintf("%s.properties.%s", location, propName), propSchema)
	}

	// Validate composition schemas
	for i, sch := range schema.AllOf {
		v.validateSchema(fmt.Sprintf("%s.allOf[%d]", location, i), sch)
	}
	for i, sch := range schema.AnyOf {
		v.validateSchema(fmt.Sprintf("%s.anyOf[%d]", location, i), sch)
	}
	for i, sch := range schema.OneOf {
		v.validateSchema(fmt.Sprintf("%s.oneOf[%d]", location, i), sch)
	}

	// Validate numeric constraints
	if schema.Minimum != nil && schema.Maximum != nil {
		if *schema.Minimum > *schema.Maximum {
			v.addError(fmt.Sprintf("%s.minimum", location), "minimum cannot be greater than maximum", "error")
		}
	}

	// Validate string constraints
	if schema.MinLength != nil && schema.MaxLength != nil {
		if *schema.MinLength > *schema.MaxLength {
			v.addError(fmt.Sprintf("%s.minLength", location), "minLength cannot be greater than maxLength", "error")
		}
	}

	// Validate pattern
	if schema.Pattern != "" {
		if _, err := regexp.Compile(schema.Pattern); err != nil {
			v.addError(fmt.Sprintf("%s.pattern", location), "invalid regex pattern", "error")
		}
	}
}

// validateComponents validates the Components section
func (v *OpenAPIValidator) validateComponents(components *Components) {
	if components == nil {
		return
	}

	// Validate schemas
	for name, schema := range components.Schemas {
		v.validateSchema(fmt.Sprintf("components.schemas.%s", name), schema)
		v.validateComponentName(fmt.Sprintf("components.schemas.%s", name), name)
	}

	// Validate responses
	for name, response := range components.Responses {
		v.validateResponse(fmt.Sprintf("components.responses.%s", name), response)
		v.validateComponentName(fmt.Sprintf("components.responses.%s", name), name)
	}

	// Validate parameters
	for name, param := range components.Parameters {
		v.validateParameter(fmt.Sprintf("components.parameters.%s", name), *param)
		v.validateComponentName(fmt.Sprintf("components.parameters.%s", name), name)
	}

	// Validate request bodies
	for name, body := range components.RequestBodies {
		v.validateRequestBody(fmt.Sprintf("components.requestBodies.%s", name), body)
		v.validateComponentName(fmt.Sprintf("components.requestBodies.%s", name), name)
	}

	// Validate security schemes
	for name, scheme := range components.SecuritySchemes {
		v.validateSecurityScheme(fmt.Sprintf("components.securitySchemes.%s", name), scheme)
		v.validateComponentName(fmt.Sprintf("components.securitySchemes.%s", name), name)
	}
}

// validateSecurityScheme validates a SecurityScheme
func (v *OpenAPIValidator) validateSecurityScheme(location string, scheme *SecurityScheme) {
	if scheme == nil {
		return
	}

	if scheme.Type == "" {
		v.addError(fmt.Sprintf("%s.type", location), "security scheme type is required", "error")
		return
	}

	validTypes := []string{"apiKey", "http", "oauth2", "openIdConnect"}
	if !v.contains(validTypes, scheme.Type) {
		v.addError(fmt.Sprintf("%s.type", location), fmt.Sprintf("invalid type, must be one of: %v", validTypes), "error")
	}

	// Type-specific validations
	switch scheme.Type {
	case "apiKey":
		if scheme.Name == "" {
			v.addError(fmt.Sprintf("%s.name", location), "name is required for apiKey type", "error")
		}
		if scheme.In == "" {
			v.addError(fmt.Sprintf("%s.in", location), "in is required for apiKey type", "error")
		} else {
			validLocations := []string{"query", "header", "cookie"}
			if !v.contains(validLocations, scheme.In) {
				v.addError(fmt.Sprintf("%s.in", location), fmt.Sprintf("in must be one of: %v", validLocations), "error")
			}
		}
	case "http":
		if scheme.Scheme == "" {
			v.addError(fmt.Sprintf("%s.scheme", location), "scheme is required for http type", "error")
		}
	case "oauth2":
		if scheme.Flows == nil {
			v.addError(fmt.Sprintf("%s.flows", location), "flows is required for oauth2 type", "error")
		}
	case "openIdConnect":
		if scheme.OpenIDConnectURL == "" {
			v.addError(fmt.Sprintf("%s.openIdConnectUrl", location), "openIdConnectUrl is required for openIdConnect type", "error")
		}
	}
}

// validateSecurity validates the Security section
func (v *OpenAPIValidator) validateSecurity(security []map[string][]string, components *Components) {
	for i, secReq := range security {
		for name := range secReq {
			// Check if security scheme is defined in components
			if components != nil && components.SecuritySchemes != nil {
				if _, exists := components.SecuritySchemes[name]; !exists {
					v.addError(fmt.Sprintf("security[%d].%s", i, name), "security scheme not defined in components", "error")
				}
			}
		}
	}
}

// validateTags validates the Tags section
func (v *OpenAPIValidator) validateTags(tags []Tag) {
	tagNames := make(map[string]bool)
	for i, tag := range tags {
		if tag.Name == "" {
			v.addError(fmt.Sprintf("tags[%d].name", i), "tag name is required", "error")
		}

		// Check for duplicate tag names
		if tagNames[tag.Name] {
			v.addError(fmt.Sprintf("tags[%d].name", i), fmt.Sprintf("duplicate tag name: %s", tag.Name), "warning")
		}
		tagNames[tag.Name] = true
	}
}

// validateComponentName validates component naming conventions
func (v *OpenAPIValidator) validateComponentName(location string, name string) {
	// Component names should match the pattern: ^[a-zA-Z0-9\.\-_]+$
	matched, _ := regexp.MatchString(`^[a-zA-Z0-9\.\-_]+$`, name)
	if !matched {
		v.addError(location, "component name should only contain alphanumeric characters, dots, hyphens, and underscores", "warning")
	}
}

// Helper methods

func (v *OpenAPIValidator) addError(field, message, severity string) {
	v.errors = append(v.errors, ValidationError{
		Field:    field,
		Message:  message,
		Severity: severity,
	})
}

func (v *OpenAPIValidator) isValidEmail(email string) bool {
	// Simple email validation
	matched, _ := regexp.MatchString(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`, email)
	return matched
}

func (v *OpenAPIValidator) isValidURL(url string) bool {
	// Simple URL validation
	return strings.HasPrefix(url, "http://") || strings.HasPrefix(url, "https://")
}

func (v *OpenAPIValidator) isValidRef(ref string) bool {
	// OpenAPI references should start with #/components/
	return strings.HasPrefix(ref, "#/components/") || strings.HasPrefix(ref, "#/")
}

func (v *OpenAPIValidator) isValidOperationID(operationID string) bool {
	// Operation IDs should be alphanumeric with underscores
	matched, _ := regexp.MatchString(`^[a-zA-Z0-9_]+$`, operationID)
	return matched
}

func (v *OpenAPIValidator) contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}
