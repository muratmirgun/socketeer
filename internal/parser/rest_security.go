package parser

import (
	"fmt"
	"strings"
)

// SecurityParser handles parsing of security annotations
type SecurityParser struct{}

// NewSecurityParser creates a new security parser
func NewSecurityParser() *SecurityParser {
	return &SecurityParser{}
}

// ParseSecurity extracts all security requirements from annotations
func (p *SecurityParser) ParseSecurity(annotations []Annotation) ([]SecurityRequirement, error) {
	var requirements []SecurityRequirement
	var errors []error

	for _, ann := range annotations {
		if ann.Type == AnnotationSecurity {
			requirement, err := p.ParseSecurityRequirement(ann)
			if err != nil {
				errors = append(errors, fmt.Errorf("security error at %s:%d: %w", ann.Location.File, ann.Location.Line, err))
			} else {
				requirements = append(requirements, requirement)
			}
		}
	}

	if len(errors) > 0 {
		return requirements, fmt.Errorf("security parsing errors: %v", errors)
	}

	return requirements, nil
}

// ParseSecurityRequirement parses a single @Security annotation
func (p *SecurityParser) ParseSecurityRequirement(ann Annotation) (SecurityRequirement, error) {
	requirement := SecurityRequirement{
		Scopes: []string{},
	}

	// Parse security scheme name (required)
	name, ok := ann.Fields["name"]
	if !ok || name == "" {
		return requirement, fmt.Errorf("security scheme name is required")
	}
	requirement.Name = name

	// Parse scopes (optional)
	if scopesStr, ok := ann.Fields["scopes"]; ok && scopesStr != "" {
		scopes := strings.Split(scopesStr, ",")
		for _, scope := range scopes {
			scope = strings.TrimSpace(scope)
			if scope != "" {
				requirement.Scopes = append(requirement.Scopes, scope)
			}
		}
	}

	return requirement, nil
}

// ValidateSecurityRequirement validates a security requirement
func (p *SecurityParser) ValidateSecurityRequirement(requirement SecurityRequirement) error {
	if requirement.Name == "" {
		return fmt.Errorf("security scheme name cannot be empty")
	}

	// Validate scheme name format (alphanumeric and underscores)
	if !isValidSecuritySchemeName(requirement.Name) {
		return fmt.Errorf("invalid security scheme name: %s", requirement.Name)
	}

	return nil
}

// isValidSecuritySchemeName checks if a security scheme name is valid
func isValidSecuritySchemeName(name string) bool {
	if name == "" {
		return false
	}

	for i, ch := range name {
		if i == 0 {
			// First character must be letter or underscore
			if !((ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || ch == '_') {
				return false
			}
		} else {
			// Remaining characters can be letters, digits, or underscores
			if !((ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || (ch >= '0' && ch <= '9') || ch == '_') {
				return false
			}
		}
	}

	return true
}

// SecurityScheme represents a security scheme definition
type SecurityScheme struct {
	Type             SecuritySchemeType
	Description      string
	Name             string // For apiKey
	In               string // For apiKey: header, query, cookie
	Scheme           string // For http: basic, bearer
	BearerFormat     string // For http bearer
	Flows            *OAuthFlows
	OpenIDConnectURL string
}

// SecuritySchemeType represents the type of security scheme
type SecuritySchemeType string

const (
	SecurityTypeAPIKey        SecuritySchemeType = "apiKey"
	SecurityTypeHTTP          SecuritySchemeType = "http"
	SecurityTypeOAuth2        SecuritySchemeType = "oauth2"
	SecurityTypeOpenIDConnect SecuritySchemeType = "openIdConnect"
)

// OAuthFlows represents OAuth 2.0 flows
type OAuthFlows struct {
	Implicit          *OAuthFlow
	Password          *OAuthFlow
	ClientCredentials *OAuthFlow
	AuthorizationCode *OAuthFlow
}

// OAuthFlow represents a single OAuth 2.0 flow
type OAuthFlow struct {
	AuthorizationURL string
	TokenURL         string
	RefreshURL       string
	Scopes           map[string]string
}

// SecuritySchemeBuilder helps build security schemes
type SecuritySchemeBuilder struct {
	scheme SecurityScheme
}

// NewSecuritySchemeBuilder creates a new security scheme builder
func NewSecuritySchemeBuilder(schemeType SecuritySchemeType) *SecuritySchemeBuilder {
	return &SecuritySchemeBuilder{
		scheme: SecurityScheme{
			Type: schemeType,
		},
	}
}

// WithDescription sets the description
func (b *SecuritySchemeBuilder) WithDescription(description string) *SecuritySchemeBuilder {
	b.scheme.Description = description
	return b
}

// WithAPIKey configures an API key security scheme
func (b *SecuritySchemeBuilder) WithAPIKey(name string, in string) *SecuritySchemeBuilder {
	b.scheme.Type = SecurityTypeAPIKey
	b.scheme.Name = name
	b.scheme.In = in
	return b
}

// WithHTTP configures an HTTP security scheme
func (b *SecuritySchemeBuilder) WithHTTP(scheme string, bearerFormat string) *SecuritySchemeBuilder {
	b.scheme.Type = SecurityTypeHTTP
	b.scheme.Scheme = scheme
	b.scheme.BearerFormat = bearerFormat
	return b
}

// WithBearer configures a Bearer token security scheme
func (b *SecuritySchemeBuilder) WithBearer(bearerFormat string) *SecuritySchemeBuilder {
	b.scheme.Type = SecurityTypeHTTP
	b.scheme.Scheme = "bearer"
	b.scheme.BearerFormat = bearerFormat
	return b
}

// WithBasic configures a Basic authentication security scheme
func (b *SecuritySchemeBuilder) WithBasic() *SecuritySchemeBuilder {
	b.scheme.Type = SecurityTypeHTTP
	b.scheme.Scheme = "basic"
	return b
}

// WithOAuth2 configures an OAuth 2.0 security scheme
func (b *SecuritySchemeBuilder) WithOAuth2(flows *OAuthFlows) *SecuritySchemeBuilder {
	b.scheme.Type = SecurityTypeOAuth2
	b.scheme.Flows = flows
	return b
}

// WithOpenIDConnect configures an OpenID Connect security scheme
func (b *SecuritySchemeBuilder) WithOpenIDConnect(url string) *SecuritySchemeBuilder {
	b.scheme.Type = SecurityTypeOpenIDConnect
	b.scheme.OpenIDConnectURL = url
	return b
}

// Build returns the built security scheme
func (b *SecuritySchemeBuilder) Build() SecurityScheme {
	return b.scheme
}

// ValidateSecurityScheme validates a security scheme
func ValidateSecurityScheme(scheme SecurityScheme) error {
	if scheme.Type == "" {
		return fmt.Errorf("security scheme type is required")
	}

	switch scheme.Type {
	case SecurityTypeAPIKey:
		if scheme.Name == "" {
			return fmt.Errorf("API key name is required")
		}
		if scheme.In == "" {
			return fmt.Errorf("API key location (in) is required")
		}
		if scheme.In != "header" && scheme.In != "query" && scheme.In != "cookie" {
			return fmt.Errorf("API key location must be header, query, or cookie")
		}

	case SecurityTypeHTTP:
		if scheme.Scheme == "" {
			return fmt.Errorf("HTTP scheme is required")
		}
		// Common schemes: basic, bearer, digest, etc.

	case SecurityTypeOAuth2:
		if scheme.Flows == nil {
			return fmt.Errorf("OAuth2 flows are required")
		}
		// Validate at least one flow is defined
		if scheme.Flows.Implicit == nil && scheme.Flows.Password == nil &&
			scheme.Flows.ClientCredentials == nil && scheme.Flows.AuthorizationCode == nil {
			return fmt.Errorf("at least one OAuth2 flow must be defined")
		}

	case SecurityTypeOpenIDConnect:
		if scheme.OpenIDConnectURL == "" {
			return fmt.Errorf("OpenID Connect URL is required")
		}

	default:
		return fmt.Errorf("unsupported security scheme type: %s", scheme.Type)
	}

	return nil
}

// CommonSecuritySchemes provides common security scheme configurations
var CommonSecuritySchemes = map[string]SecurityScheme{
	"BearerAuth": {
		Type:         SecurityTypeHTTP,
		Scheme:       "bearer",
		BearerFormat: "JWT",
		Description:  "Bearer token authentication using JWT",
	},
	"BasicAuth": {
		Type:        SecurityTypeHTTP,
		Scheme:      "basic",
		Description: "Basic HTTP authentication",
	},
	"APIKeyHeader": {
		Type:        SecurityTypeAPIKey,
		Name:        "X-API-Key",
		In:          "header",
		Description: "API key in header",
	},
	"APIKeyQuery": {
		Type:        SecurityTypeAPIKey,
		Name:        "api_key",
		In:          "query",
		Description: "API key in query parameter",
	},
	"OAuth2": {
		Type:        SecurityTypeOAuth2,
		Description: "OAuth 2.0 authentication",
		Flows: &OAuthFlows{
			AuthorizationCode: &OAuthFlow{
				AuthorizationURL: "https://example.com/oauth/authorize",
				TokenURL:         "https://example.com/oauth/token",
				Scopes: map[string]string{
					"read":  "Read access",
					"write": "Write access",
				},
			},
		},
	},
}

// GetCommonSecurityScheme retrieves a common security scheme by name
func GetCommonSecurityScheme(name string) (SecurityScheme, bool) {
	scheme, ok := CommonSecuritySchemes[name]
	return scheme, ok
}
