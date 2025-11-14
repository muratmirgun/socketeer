package parser

import (
	"fmt"
	"strings"
)

// LifecycleEventParser handles WebSocket lifecycle event annotation parsing
type LifecycleEventParser struct {
	typeResolver TypeResolver
}

// NewLifecycleEventParser creates a new lifecycle event parser
func NewLifecycleEventParser(resolver TypeResolver) *LifecycleEventParser {
	return &LifecycleEventParser{
		typeResolver: resolver,
	}
}

// ParseOnConnect parses an @OnConnect annotation
// Format: @OnConnect [schema] "description"
// Example: @OnConnect ConnectionEvent "Fired when client connects"
func (p *LifecycleEventParser) ParseOnConnect(ann Annotation) (*EventHandler, error) {
	handler := &EventHandler{}

	// Parse description
	if desc, ok := ann.Fields["description"]; ok {
		handler.Description = desc
	} else if ann.Value != "" {
		// If no explicit description field, check if value is a description
		if !isSchemaReference(ann.Value) {
			handler.Description = ann.Value
		}
	}

	// Parse schema if provided
	if schemaRef, ok := ann.Fields["schema"]; ok {
		schema, err := p.parseEventSchema(schemaRef)
		if err != nil {
			return nil, fmt.Errorf("failed to parse OnConnect schema: %w", err)
		}
		handler.Schema = schema
	} else if ann.Value != "" && isSchemaReference(ann.Value) {
		// Value might be a schema reference
		schema, err := p.parseEventSchema(ann.Value)
		if err != nil {
			return nil, fmt.Errorf("failed to parse OnConnect schema: %w", err)
		}
		handler.Schema = schema
	}

	return handler, nil
}

// ParseOnDisconnect parses an @OnDisconnect annotation
// Format: @OnDisconnect [schema] "description"
// Example: @OnDisconnect DisconnectEvent "Fired when client disconnects"
func (p *LifecycleEventParser) ParseOnDisconnect(ann Annotation) (*EventHandler, error) {
	handler := &EventHandler{}

	// Parse description
	if desc, ok := ann.Fields["description"]; ok {
		handler.Description = desc
	} else if ann.Value != "" {
		if !isSchemaReference(ann.Value) {
			handler.Description = ann.Value
		}
	}

	// Parse schema if provided
	if schemaRef, ok := ann.Fields["schema"]; ok {
		schema, err := p.parseEventSchema(schemaRef)
		if err != nil {
			return nil, fmt.Errorf("failed to parse OnDisconnect schema: %w", err)
		}
		handler.Schema = schema
	} else if ann.Value != "" && isSchemaReference(ann.Value) {
		schema, err := p.parseEventSchema(ann.Value)
		if err != nil {
			return nil, fmt.Errorf("failed to parse OnDisconnect schema: %w", err)
		}
		handler.Schema = schema
	}

	return handler, nil
}

// ParseOnError parses an @OnError annotation
// Format: @OnError [schema] "description"
// Example: @OnError ErrorEvent "Fired when an error occurs"
func (p *LifecycleEventParser) ParseOnError(ann Annotation) (*EventHandler, error) {
	handler := &EventHandler{}

	// Parse description
	if desc, ok := ann.Fields["description"]; ok {
		handler.Description = desc
	} else if ann.Value != "" {
		if !isSchemaReference(ann.Value) {
			handler.Description = ann.Value
		}
	}

	// Parse schema if provided
	if schemaRef, ok := ann.Fields["schema"]; ok {
		schema, err := p.parseEventSchema(schemaRef)
		if err != nil {
			return nil, fmt.Errorf("failed to parse OnError schema: %w", err)
		}
		handler.Schema = schema
	} else if ann.Value != "" && isSchemaReference(ann.Value) {
		schema, err := p.parseEventSchema(ann.Value)
		if err != nil {
			return nil, fmt.Errorf("failed to parse OnError schema: %w", err)
		}
		handler.Schema = schema
	}

	return handler, nil
}

// parseEventSchema parses an event schema reference
func (p *LifecycleEventParser) parseEventSchema(schemaRef string) (*Schema, error) {
	if schemaRef == "" {
		return nil, nil
	}

	// Create a schema reference
	// The actual type resolution will be handled by the type resolver later
	schema := &Schema{
		Ref: schemaRef,
	}

	return schema, nil
}

// ParseEventParameters parses event parameters from annotation fields
// This handles cases where event handlers have specific parameters
func (p *LifecycleEventParser) ParseEventParameters(ann Annotation) ([]Parameter, error) {
	var params []Parameter

	// Check for parameter definitions in fields
	// Format: param.name.in.type.required.description
	for key, value := range ann.Fields {
		if strings.HasPrefix(key, "param.") {
			param, err := p.parseEventParameter(key, value)
			if err != nil {
				return nil, err
			}
			params = append(params, param)
		}
	}

	return params, nil
}

// parseEventParameter parses a single event parameter
func (p *LifecycleEventParser) parseEventParameter(key, value string) (Parameter, error) {
	param := Parameter{}

	// Parse the key format: param.name.in.type.required
	parts := strings.Split(key, ".")
	if len(parts) < 2 {
		return param, fmt.Errorf("invalid parameter key format: %s", key)
	}

	// parts[0] is "param"
	if len(parts) > 1 {
		param.Name = parts[1]
	}

	if len(parts) > 2 {
		switch parts[2] {
		case "query", "header", "cookie":
			param.In = ParameterLocation(parts[2])
		default:
			return param, fmt.Errorf("invalid parameter location: %s", parts[2])
		}
	}

	if len(parts) > 3 {
		param.Type = parts[3]
	}

	if len(parts) > 4 {
		param.Required = parts[4] == "required" || parts[4] == "true"
	}

	param.Description = value

	return param, nil
}

// isSchemaReference checks if a string looks like a schema reference
// (e.g., a type name rather than a description)
func isSchemaReference(s string) bool {
	s = strings.TrimSpace(s)
	if s == "" {
		return false
	}

	// Schema references typically:
	// - Start with uppercase letter (Go type convention)
	// - Don't contain spaces
	// - May contain dots for package.Type format
	if len(s) > 0 && s[0] >= 'A' && s[0] <= 'Z' && !strings.Contains(s, " ") {
		return true
	}

	return false
}

// ValidateEventHandler validates an event handler
func ValidateEventHandler(handler *EventHandler) error {
	if handler == nil {
		return fmt.Errorf("event handler is nil")
	}

	// Event handlers should have at least a description or schema
	if handler.Description == "" && handler.Schema == nil {
		return fmt.Errorf("event handler must have either description or schema")
	}

	return nil
}
