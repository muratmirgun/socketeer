package parser

import (
	"fmt"
	"regexp"
	"strings"
)

// HTTPMethodParser handles parsing of HTTP method annotations
type HTTPMethodParser struct{}

// NewHTTPMethodParser creates a new HTTP method parser
func NewHTTPMethodParser() *HTTPMethodParser {
	return &HTTPMethodParser{}
}

// ParseMethod extracts the HTTP method from annotations
func (p *HTTPMethodParser) ParseMethod(annotations []Annotation) (HTTPMethod, error) {
	var method HTTPMethod
	var methodCount int

	for _, ann := range annotations {
		switch ann.Type {
		case AnnotationGET:
			method = MethodGET
			methodCount++
		case AnnotationPOST:
			method = MethodPOST
			methodCount++
		case AnnotationPUT:
			method = MethodPUT
			methodCount++
		case AnnotationPATCH:
			method = MethodPATCH
			methodCount++
		case AnnotationDELETE:
			method = MethodDELETE
			methodCount++
		case AnnotationHEAD:
			method = MethodHEAD
			methodCount++
		case AnnotationOPTIONS:
			method = MethodOPTIONS
			methodCount++
		}
	}

	if methodCount == 0 {
		return "", fmt.Errorf("no HTTP method annotation found")
	}

	if methodCount > 1 {
		return "", fmt.Errorf("multiple HTTP method annotations found, only one is allowed")
	}

	return method, nil
}

// IsHTTPMethodAnnotation checks if an annotation type is an HTTP method
func IsHTTPMethodAnnotation(annotationType AnnotationType) bool {
	switch annotationType {
	case AnnotationGET, AnnotationPOST, AnnotationPUT, AnnotationPATCH,
		AnnotationDELETE, AnnotationHEAD, AnnotationOPTIONS:
		return true
	default:
		return false
	}
}

// RouteParser handles parsing and validation of route paths
type RouteParser struct {
	// Regex for validating route paths
	pathParamRegex *regexp.Regexp
}

// NewRouteParser creates a new route parser
func NewRouteParser() *RouteParser {
	return &RouteParser{
		// Matches path parameters like {id}, {userId}, {post_id}
		pathParamRegex: regexp.MustCompile(`\{([a-zA-Z_][a-zA-Z0-9_]*)\}`),
	}
}

// ParseRoute extracts and validates the route path from annotations
func (p *RouteParser) ParseRoute(annotations []Annotation) (string, error) {
	var route string
	var routeCount int

	for _, ann := range annotations {
		if ann.Type == AnnotationRoute {
			route = strings.TrimSpace(ann.Value)
			routeCount++
		}
	}

	if routeCount == 0 {
		return "", fmt.Errorf("no @Route annotation found")
	}

	if routeCount > 1 {
		return "", fmt.Errorf("multiple @Route annotations found, only one is allowed")
	}

	// Validate route syntax
	if err := p.ValidateRoute(route); err != nil {
		return "", err
	}

	return route, nil
}

// ValidateRoute validates the syntax of a route path
func (p *RouteParser) ValidateRoute(route string) error {
	if route == "" {
		return fmt.Errorf("route path cannot be empty")
	}

	if !strings.HasPrefix(route, "/") {
		return fmt.Errorf("route path must start with /")
	}

	// Check for invalid characters
	if strings.Contains(route, " ") {
		return fmt.Errorf("route path cannot contain spaces")
	}

	// Validate path parameters
	params := p.ExtractPathParams(route)
	paramNames := make(map[string]bool)

	for _, param := range params {
		// Check for duplicate parameter names
		if paramNames[param] {
			return fmt.Errorf("duplicate path parameter: {%s}", param)
		}
		paramNames[param] = true

		// Validate parameter name format
		if !isValidParameterName(param) {
			return fmt.Errorf("invalid path parameter name: {%s}", param)
		}
	}

	// Check for malformed braces
	openBraces := strings.Count(route, "{")
	closeBraces := strings.Count(route, "}")
	if openBraces != closeBraces {
		return fmt.Errorf("mismatched braces in route path")
	}

	// Check for empty path segments
	segments := strings.Split(route, "/")
	for i, segment := range segments {
		if i > 0 && segment == "" && i < len(segments)-1 {
			return fmt.Errorf("route path contains empty segment")
		}
	}

	return nil
}

// ExtractPathParams extracts parameter names from a route path
// e.g., "/users/{id}/posts/{postId}" -> ["id", "postId"]
func (p *RouteParser) ExtractPathParams(route string) []string {
	matches := p.pathParamRegex.FindAllStringSubmatch(route, -1)
	params := make([]string, 0, len(matches))

	for _, match := range matches {
		if len(match) > 1 {
			params = append(params, match[1])
		}
	}

	return params
}

// ValidatePathParamsMatch validates that declared path parameters match route placeholders
func (p *RouteParser) ValidatePathParamsMatch(route string, declaredParams []Parameter) error {
	routeParams := p.ExtractPathParams(route)
	routeParamSet := make(map[string]bool)
	for _, param := range routeParams {
		routeParamSet[param] = true
	}

	declaredParamSet := make(map[string]bool)
	for _, param := range declaredParams {
		declaredParamSet[param.Name] = true
	}

	// Check that all route parameters are declared
	for _, param := range routeParams {
		if !declaredParamSet[param] {
			return fmt.Errorf("path parameter {%s} in route not declared with @PathParam", param)
		}
	}

	// Check that all declared path parameters exist in route
	for _, param := range declaredParams {
		if !routeParamSet[param.Name] {
			return fmt.Errorf("declared path parameter %s not found in route", param.Name)
		}
	}

	return nil
}

// NormalizeRoute normalizes a route path by removing trailing slashes and duplicate slashes
func (p *RouteParser) NormalizeRoute(route string) string {
	// Remove trailing slash (except for root path)
	if len(route) > 1 && strings.HasSuffix(route, "/") {
		route = strings.TrimSuffix(route, "/")
	}

	// Replace multiple consecutive slashes with a single slash
	for strings.Contains(route, "//") {
		route = strings.ReplaceAll(route, "//", "/")
	}

	return route
}

// isValidParameterName checks if a parameter name is valid
// Valid names start with a letter or underscore, followed by letters, digits, or underscores
func isValidParameterName(name string) bool {
	if name == "" {
		return false
	}

	// First character must be letter or underscore
	first := rune(name[0])
	if !((first >= 'a' && first <= 'z') || (first >= 'A' && first <= 'Z') || first == '_') {
		return false
	}

	// Remaining characters must be letters, digits, or underscores
	for _, ch := range name[1:] {
		if !((ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || (ch >= '0' && ch <= '9') || ch == '_') {
			return false
		}
	}

	return true
}

// RouteInfo contains parsed route information
type RouteInfo struct {
	Path       string
	Params     []string
	Segments   []RouteSegment
	IsWildcard bool
}

// RouteSegment represents a segment of a route path
type RouteSegment struct {
	Value      string
	IsParam    bool
	ParamName  string
	IsWildcard bool
}

// ParseRouteInfo parses a route into detailed information
func (p *RouteParser) ParseRouteInfo(route string) (*RouteInfo, error) {
	if err := p.ValidateRoute(route); err != nil {
		return nil, err
	}

	info := &RouteInfo{
		Path:     route,
		Params:   p.ExtractPathParams(route),
		Segments: []RouteSegment{},
	}

	// Parse segments
	parts := strings.Split(route, "/")
	for i, part := range parts {
		if i == 0 && part == "" {
			continue // Skip empty first segment from leading /
		}

		segment := RouteSegment{Value: part}

		// Check if this is a parameter
		if strings.HasPrefix(part, "{") && strings.HasSuffix(part, "}") {
			segment.IsParam = true
			segment.ParamName = strings.TrimPrefix(part, "{")
			segment.ParamName = strings.TrimSuffix(segment.ParamName, "}")
		}

		// Check for wildcard (if we want to support it in the future)
		if part == "*" || strings.HasSuffix(part, "*") {
			segment.IsWildcard = true
			info.IsWildcard = true
		}

		info.Segments = append(info.Segments, segment)
	}

	return info, nil
}
