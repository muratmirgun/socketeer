package parser

import (
	"fmt"
	"strings"
)

// WSSecurityParser handles WebSocket security and authentication parsing
type WSSecurityParser struct {
	typeResolver TypeResolver
}

// NewWSSecurityParser creates a new WebSocket security parser
func NewWSSecurityParser(resolver TypeResolver) *WSSecurityParser {
	return &WSSecurityParser{
		typeResolver: resolver,
	}
}

// ParseSubprotocol parses @Subprotocol annotations
// Format: @Subprotocol protocol1, protocol2, protocol3
// Example: @Subprotocol chat.v1, chat.v2
func (p *WSSecurityParser) ParseSubprotocol(ann Annotation) ([]string, error) {
	if ann.Value == "" {
		return nil, fmt.Errorf("subprotocol value cannot be empty")
	}

	// Split by comma and trim whitespace
	protocols := strings.Split(ann.Value, ",")
	var result []string

	for _, protocol := range protocols {
		trimmed := strings.TrimSpace(protocol)
		if trimmed != "" {
			result = append(result, trimmed)
		}
	}

	if len(result) == 0 {
		return nil, fmt.Errorf("no valid subprotocols found")
	}

	return result, nil
}

// ParseSecurity parses @Security annotations for WebSocket endpoints
// Format: @Security scheme_name [scopes]
// Example: @Security BearerAuth
// Example: @Security OAuth2 read:messages write:messages
func (p *WSSecurityParser) ParseSecurity(ann Annotation) (SecurityRequirement, error) {
	sec := SecurityRequirement{
		Name:   ann.Value,
		Scopes: []string{},
	}

	if sec.Name == "" {
		return sec, fmt.Errorf("security scheme name cannot be empty")
	}

	// Parse scopes if provided
	if scopes, ok := ann.Fields["scopes"]; ok {
		scopeList := strings.Split(scopes, ",")
		for _, scope := range scopeList {
			trimmed := strings.TrimSpace(scope)
			if trimmed != "" {
				sec.Scopes = append(sec.Scopes, trimmed)
			}
		}
	}

	return sec, nil
}

// ParseConnectionAuth parses connection-level authentication parameters
// This handles authentication that happens during the WebSocket handshake
func (p *WSSecurityParser) ParseConnectionAuth(ann Annotation) (Parameter, error) {
	param := Parameter{}

	// Expected format: name in type required "description"
	if name, ok := ann.Fields["name"]; ok {
		param.Name = name
	} else {
		return param, fmt.Errorf("connection auth parameter missing name")
	}

	// Connection auth typically comes from query params, headers, or cookies
	if in, ok := ann.Fields["in"]; ok {
		switch in {
		case "query", "header", "cookie":
			param.In = ParameterLocation(in)
		default:
			return param, fmt.Errorf("invalid connection auth location: %s (must be query, header, or cookie)", in)
		}
	} else {
		// Default to header for auth
		param.In = LocationHeader
	}

	if typ, ok := ann.Fields["type"]; ok {
		param.Type = typ
	} else {
		// Default to string for auth tokens
		param.Type = "string"
	}

	if req, ok := ann.Fields["required"]; ok {
		param.Required = req == "required" || req == "true"
	} else {
		// Auth parameters are typically required
		param.Required = true
	}

	if desc, ok := ann.Fields["description"]; ok {
		param.Description = desc
	}

	return param, nil
}

// ValidateSecurityRequirement validates a security requirement
func ValidateSecurityRequirement(sec SecurityRequirement) error {
	if sec.Name == "" {
		return fmt.Errorf("security requirement name cannot be empty")
	}

	return nil
}

// ValidateSubprotocol validates a subprotocol string
func ValidateSubprotocol(protocol string) error {
	if protocol == "" {
		return fmt.Errorf("subprotocol cannot be empty")
	}

	// Subprotocol names should not contain spaces or special characters
	if strings.ContainsAny(protocol, " \t\n\r") {
		return fmt.Errorf("subprotocol cannot contain whitespace: %s", protocol)
	}

	return nil
}

// MergeSecurityRequirements merges multiple security requirements
// This is useful when combining endpoint-level and global security
func MergeSecurityRequirements(global, endpoint []SecurityRequirement) []SecurityRequirement {
	if len(endpoint) > 0 {
		// Endpoint-level security overrides global
		return endpoint
	}
	return global
}
