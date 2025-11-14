package parser

import (
	"fmt"
	"strconv"
	"strings"
)

// RESTAnnotations holds all REST API annotations for a single endpoint
type RESTAnnotations struct {
	// HTTP Method (only one should be true)
	Method HTTPMethod

	// Route path
	Route string

	// Parameters
	PathParams   []Parameter
	QueryParams  []Parameter
	HeaderParams []Parameter
	CookieParams []Parameter

	// Request body
	Body *RequestBody

	// Responses
	Responses []Response

	// Security
	Security []SecurityRequirement

	// Metadata
	Summary     string
	Description string
	Tags        []string
	Deprecated  bool
	OperationID string
}

// ParseRESTAnnotations parses a list of annotations into RESTAnnotations
func ParseRESTAnnotations(annotations []Annotation, resolver TypeResolver) (*RESTAnnotations, error) {
	rest := &RESTAnnotations{
		PathParams:   []Parameter{},
		QueryParams:  []Parameter{},
		HeaderParams: []Parameter{},
		CookieParams: []Parameter{},
		Responses:    []Response{},
		Security:     []SecurityRequirement{},
		Tags:         []string{},
	}

	var parseErrors []error

	for _, ann := range annotations {
		switch ann.Type {
		// HTTP Methods
		case AnnotationGET:
			rest.Method = MethodGET
		case AnnotationPOST:
			rest.Method = MethodPOST
		case AnnotationPUT:
			rest.Method = MethodPUT
		case AnnotationPATCH:
			rest.Method = MethodPATCH
		case AnnotationDELETE:
			rest.Method = MethodDELETE
		case AnnotationHEAD:
			rest.Method = MethodHEAD
		case AnnotationOPTIONS:
			rest.Method = MethodOPTIONS

		// Route
		case AnnotationRoute:
			rest.Route = strings.TrimSpace(ann.Value)

		// Parameters
		case AnnotationPathParam:
			param, err := parseParameter(ann, LocationPath, resolver)
			if err != nil {
				parseErrors = append(parseErrors, fmt.Errorf("path parameter error at %s:%d: %w", ann.Location.File, ann.Location.Line, err))
			} else {
				rest.PathParams = append(rest.PathParams, param)
			}

		case AnnotationQueryParam:
			param, err := parseParameter(ann, LocationQuery, resolver)
			if err != nil {
				parseErrors = append(parseErrors, fmt.Errorf("query parameter error at %s:%d: %w", ann.Location.File, ann.Location.Line, err))
			} else {
				rest.QueryParams = append(rest.QueryParams, param)
			}

		case AnnotationHeaderParam:
			param, err := parseParameter(ann, LocationHeader, resolver)
			if err != nil {
				parseErrors = append(parseErrors, fmt.Errorf("header parameter error at %s:%d: %w", ann.Location.File, ann.Location.Line, err))
			} else {
				rest.HeaderParams = append(rest.HeaderParams, param)
			}

		case AnnotationCookieParam:
			param, err := parseParameter(ann, LocationCookie, resolver)
			if err != nil {
				parseErrors = append(parseErrors, fmt.Errorf("cookie parameter error at %s:%d: %w", ann.Location.File, ann.Location.Line, err))
			} else {
				rest.CookieParams = append(rest.CookieParams, param)
			}

		// Request Body
		case AnnotationBody:
			body, err := parseRequestBody(ann, resolver)
			if err != nil {
				parseErrors = append(parseErrors, fmt.Errorf("request body error at %s:%d: %w", ann.Location.File, ann.Location.Line, err))
			} else {
				rest.Body = body
			}

		// Response
		case AnnotationResponse:
			response, err := parseResponse(ann, resolver)
			if err != nil {
				parseErrors = append(parseErrors, fmt.Errorf("response error at %s:%d: %w", ann.Location.File, ann.Location.Line, err))
			} else {
				rest.Responses = append(rest.Responses, response)
			}

		// Security
		case AnnotationSecurity:
			security, err := parseSecurity(ann)
			if err != nil {
				parseErrors = append(parseErrors, fmt.Errorf("security error at %s:%d: %w", ann.Location.File, ann.Location.Line, err))
			} else {
				rest.Security = append(rest.Security, security)
			}

		// Metadata
		case AnnotationSummary:
			rest.Summary = strings.TrimSpace(ann.Value)

		case AnnotationDescription:
			rest.Description = strings.TrimSpace(ann.Value)

		case AnnotationTags:
			tags := parseTags(ann)
			rest.Tags = append(rest.Tags, tags...)

		case AnnotationDeprecated:
			rest.Deprecated = true
		}
	}

	// Validation
	if rest.Method == "" {
		parseErrors = append(parseErrors, fmt.Errorf("no HTTP method specified"))
	}
	if rest.Route == "" {
		parseErrors = append(parseErrors, fmt.Errorf("no route specified"))
	}

	if len(parseErrors) > 0 {
		return rest, fmt.Errorf("multiple parsing errors: %v", parseErrors)
	}

	return rest, nil
}

// parseParameter parses a parameter annotation
func parseParameter(ann Annotation, location ParameterLocation, resolver TypeResolver) (Parameter, error) {
	param := Parameter{
		In: location,
	}

	// Extract fields from annotation
	name, ok := ann.Fields["name"]
	if !ok || name == "" {
		return param, fmt.Errorf("parameter name is required")
	}
	param.Name = name

	typeStr, ok := ann.Fields["type"]
	if !ok || typeStr == "" {
		return param, fmt.Errorf("parameter type is required")
	}
	param.Type = typeStr

	// Parse required field
	requiredStr, ok := ann.Fields["required"]
	if ok {
		param.Required = requiredStr == "required" || requiredStr == "true"
	}

	// Description
	if desc, ok := ann.Fields["description"]; ok {
		param.Description = desc
	}

	// Create schema based on type
	schema, err := createSchemaFromType(typeStr)
	if err != nil {
		return param, fmt.Errorf("invalid parameter type: %w", err)
	}
	param.Schema = &schema

	return param, nil
}

// parseRequestBody parses a request body annotation
func parseRequestBody(ann Annotation, resolver TypeResolver) (*RequestBody, error) {
	body := &RequestBody{
		Required: true, // Default to required
		Content:  make(map[string]MediaType),
	}

	// The value should be either a struct reference or inline JSON schema
	value := strings.TrimSpace(ann.Value)
	if value == "" {
		return nil, fmt.Errorf("request body type is required")
	}

	// For now, we'll create a simple schema reference
	// In a full implementation, this would use the TypeResolver to resolve struct types
	schema := &Schema{
		Ref: "#/components/schemas/" + value,
	}

	body.Content["application/json"] = MediaType{
		Schema: schema,
	}

	return body, nil
}

// parseResponse parses a response annotation
func parseResponse(ann Annotation, resolver TypeResolver) (Response, error) {
	response := Response{
		Content: make(map[string]MediaType),
		Headers: make(map[string]Header),
	}

	// Parse status code
	statusCodeStr, ok := ann.Fields["statusCode"]
	if !ok || statusCodeStr == "" {
		return response, fmt.Errorf("response status code is required")
	}

	statusCode, err := strconv.Atoi(statusCodeStr)
	if err != nil {
		return response, fmt.Errorf("invalid status code: %w", err)
	}
	response.StatusCode = statusCode

	// Parse description
	if desc, ok := ann.Fields["description"]; ok {
		response.Description = desc
	} else {
		// Default descriptions based on status code
		response.Description = getDefaultResponseDescription(statusCode)
	}

	// Parse schema if provided
	if schemaRef, ok := ann.Fields["schema"]; ok && schemaRef != "" {
		schema := &Schema{
			Ref: "#/components/schemas/" + schemaRef,
		}
		response.Content["application/json"] = MediaType{
			Schema: schema,
		}
	}

	return response, nil
}

// parseSecurity parses a security annotation
func parseSecurity(ann Annotation) (SecurityRequirement, error) {
	security := SecurityRequirement{}

	name, ok := ann.Fields["name"]
	if !ok || name == "" {
		return security, fmt.Errorf("security scheme name is required")
	}
	security.Name = name

	// Parse scopes if provided
	if scopesStr, ok := ann.Fields["scopes"]; ok && scopesStr != "" {
		scopes := strings.Split(scopesStr, ",")
		for i, scope := range scopes {
			scopes[i] = strings.TrimSpace(scope)
		}
		security.Scopes = scopes
	} else {
		security.Scopes = []string{}
	}

	return security, nil
}

// parseTags parses a tags annotation
func parseTags(ann Annotation) []string {
	tagsStr, ok := ann.Fields["tags"]
	if !ok || tagsStr == "" {
		// Fallback to value
		tagsStr = ann.Value
	}

	if tagsStr == "" {
		return []string{}
	}

	// Split by comma and trim spaces
	tags := strings.Split(tagsStr, ",")
	for i, tag := range tags {
		tags[i] = strings.TrimSpace(tag)
	}

	return tags
}

// createSchemaFromType creates a JSON schema from a type string
func createSchemaFromType(typeStr string) (Schema, error) {
	schema := Schema{}

	// Handle array types
	if strings.HasPrefix(typeStr, "[]") {
		schema.Type = "array"
		itemType := strings.TrimPrefix(typeStr, "[]")
		itemSchema, err := createSchemaFromType(itemType)
		if err != nil {
			return schema, err
		}
		schema.Items = &itemSchema
		return schema, nil
	}

	// Map Go types to JSON schema types
	switch typeStr {
	case "string":
		schema.Type = "string"
	case "int", "int8", "int16", "int32", "int64":
		schema.Type = "integer"
		schema.Format = "int64"
	case "uint", "uint8", "uint16", "uint32", "uint64":
		schema.Type = "integer"
		schema.Format = "int64"
	case "float32":
		schema.Type = "number"
		schema.Format = "float"
	case "float64":
		schema.Type = "number"
		schema.Format = "double"
	case "bool", "boolean":
		schema.Type = "boolean"
	default:
		// For custom types, create a reference
		schema.Ref = "#/components/schemas/" + typeStr
	}

	return schema, nil
}

// getDefaultResponseDescription returns a default description for common HTTP status codes
func getDefaultResponseDescription(statusCode int) string {
	descriptions := map[int]string{
		200: "OK",
		201: "Created",
		202: "Accepted",
		204: "No Content",
		400: "Bad Request",
		401: "Unauthorized",
		403: "Forbidden",
		404: "Not Found",
		405: "Method Not Allowed",
		409: "Conflict",
		422: "Unprocessable Entity",
		500: "Internal Server Error",
		502: "Bad Gateway",
		503: "Service Unavailable",
	}

	if desc, ok := descriptions[statusCode]; ok {
		return desc
	}

	// Fallback to generic descriptions based on status code range
	switch {
	case statusCode >= 200 && statusCode < 300:
		return "Success"
	case statusCode >= 300 && statusCode < 400:
		return "Redirection"
	case statusCode >= 400 && statusCode < 500:
		return "Client Error"
	case statusCode >= 500 && statusCode < 600:
		return "Server Error"
	default:
		return "Response"
	}
}

// ValidateRESTAnnotations validates REST annotations
func ValidateRESTAnnotations(rest *RESTAnnotations) []error {
	var errors []error

	// Validate HTTP method
	if rest.Method == "" {
		errors = append(errors, fmt.Errorf("HTTP method is required"))
	}

	// Validate route
	if rest.Route == "" {
		errors = append(errors, fmt.Errorf("route path is required"))
	} else {
		// Validate route syntax
		if !strings.HasPrefix(rest.Route, "/") {
			errors = append(errors, fmt.Errorf("route path must start with /"))
		}

		// Validate path parameters match route placeholders
		pathParams := extractPathParams(rest.Route)
		declaredParams := make(map[string]bool)
		for _, param := range rest.PathParams {
			declaredParams[param.Name] = true
		}

		for _, paramName := range pathParams {
			if !declaredParams[paramName] {
				errors = append(errors, fmt.Errorf("path parameter {%s} in route not declared with @PathParam", paramName))
			}
		}
	}

	// Validate parameters
	for _, param := range rest.PathParams {
		if param.Name == "" {
			errors = append(errors, fmt.Errorf("path parameter name is required"))
		}
		if param.Schema == nil {
			errors = append(errors, fmt.Errorf("path parameter %s must have a schema", param.Name))
		}
	}

	// Validate responses
	if len(rest.Responses) == 0 {
		errors = append(errors, fmt.Errorf("at least one response is required"))
	}

	for _, resp := range rest.Responses {
		if resp.StatusCode < 100 || resp.StatusCode > 599 {
			errors = append(errors, fmt.Errorf("invalid HTTP status code: %d", resp.StatusCode))
		}
	}

	return errors
}

// extractPathParams extracts parameter names from a route path
// e.g., "/users/{id}/posts/{postId}" -> ["id", "postId"]
func extractPathParams(route string) []string {
	var params []string
	parts := strings.Split(route, "/")

	for _, part := range parts {
		if strings.HasPrefix(part, "{") && strings.HasSuffix(part, "}") {
			paramName := strings.TrimPrefix(part, "{")
			paramName = strings.TrimSuffix(paramName, "}")
			params = append(params, paramName)
		}
	}

	return params
}
