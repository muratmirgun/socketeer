package parser

import (
	"fmt"
	"strings"
)

// WSAnnotationParser handles WebSocket annotation parsing
type WSAnnotationParser struct {
	registry        AnnotationRegistry
	typeResolver    TypeResolver
	lifecycleParser *LifecycleEventParser
	messageParser   *MessageParser
	securityParser  *WSSecurityParser
}

// NewWSAnnotationParser creates a new WebSocket annotation parser
func NewWSAnnotationParser(registry AnnotationRegistry, resolver TypeResolver) *WSAnnotationParser {
	return &WSAnnotationParser{
		registry:        registry,
		typeResolver:    resolver,
		lifecycleParser: NewLifecycleEventParser(resolver),
		messageParser:   NewMessageParser(resolver),
		securityParser:  NewWSSecurityParser(resolver),
	}
}

// ParseWSEndpoint parses WebSocket annotations into a WSEndpoint
func (p *WSAnnotationParser) ParseWSEndpoint(annotations []Annotation) (*WSEndpoint, error) {
	endpoint := &WSEndpoint{
		ConnectionParams: []Parameter{},
		Messages:         []WSMessage{},
		Subprotocols:     []string{},
		Security:         []SecurityRequirement{},
	}

	var errors []error
	var messageAnnotations []Annotation

	for _, ann := range annotations {
		switch ann.Type {
		case AnnotationWebSocket:
			endpoint.Path = ann.Value
		case AnnotationGroup:
			endpoint.Group = ann.Value
		case AnnotationSummary:
			endpoint.Summary = ann.Value
		case AnnotationDescription:
			endpoint.Description = ann.Value
		case AnnotationTags:
			tags := strings.Split(ann.Value, ",")
			for i, tag := range tags {
				tags[i] = strings.TrimSpace(tag)
			}
			endpoint.Tags = tags
		case AnnotationConnectionParam:
			param, err := p.parseConnectionParam(ann)
			if err != nil {
				errors = append(errors, err)
				continue
			}
			endpoint.ConnectionParams = append(endpoint.ConnectionParams, param)
		case AnnotationMessage, AnnotationSend, AnnotationReceive, AnnotationBidirectional, AnnotationPayload, AnnotationError:
			// Collect message-related annotations for batch processing
			messageAnnotations = append(messageAnnotations, ann)
		case AnnotationOnConnect:
			handler, err := p.lifecycleParser.ParseOnConnect(ann)
			if err != nil {
				errors = append(errors, err)
				continue
			}
			endpoint.OnConnect = handler
		case AnnotationOnDisconnect:
			handler, err := p.lifecycleParser.ParseOnDisconnect(ann)
			if err != nil {
				errors = append(errors, err)
				continue
			}
			endpoint.OnDisconnect = handler
		case AnnotationOnError:
			handler, err := p.lifecycleParser.ParseOnError(ann)
			if err != nil {
				errors = append(errors, err)
				continue
			}
			endpoint.OnError = handler
		case AnnotationSubprotocol:
			subprotocols, err := p.securityParser.ParseSubprotocol(ann)
			if err != nil {
				errors = append(errors, err)
				continue
			}
			endpoint.Subprotocols = append(endpoint.Subprotocols, subprotocols...)
		case AnnotationSecurity:
			sec, err := p.securityParser.ParseSecurity(ann)
			if err != nil {
				errors = append(errors, err)
				continue
			}
			endpoint.Security = append(endpoint.Security, sec)
		}
	}

	// Parse all message annotations together for better grouping
	if len(messageAnnotations) > 0 {
		messages, err := p.messageParser.ParseMessages(messageAnnotations)
		if err != nil {
			errors = append(errors, err)
		}
		endpoint.Messages = messages
	}

	if len(errors) > 0 {
		return endpoint, fmt.Errorf("multiple parsing errors: %v", errors)
	}

	return endpoint, nil
}

// parseConnectionParam parses a connection parameter annotation
func (p *WSAnnotationParser) parseConnectionParam(ann Annotation) (Parameter, error) {
	param := Parameter{}

	// Expected format: name in type required "description"
	// Fields map should contain: name, in, type, required, description
	if name, ok := ann.Fields["name"]; ok {
		param.Name = name
	} else {
		return param, fmt.Errorf("connection parameter missing name")
	}

	if in, ok := ann.Fields["in"]; ok {
		switch in {
		case "query", "header", "cookie":
			param.In = ParameterLocation(in)
		default:
			return param, fmt.Errorf("invalid connection parameter location: %s", in)
		}
	} else {
		return param, fmt.Errorf("connection parameter missing 'in' location")
	}

	if typ, ok := ann.Fields["type"]; ok {
		param.Type = typ
	} else {
		return param, fmt.Errorf("connection parameter missing type")
	}

	if req, ok := ann.Fields["required"]; ok {
		param.Required = req == "required" || req == "true"
	}

	if desc, ok := ann.Fields["description"]; ok {
		param.Description = desc
	}

	return param, nil
}

// MessageDirectionString returns the string representation of a MessageDirection
func MessageDirectionString(dir MessageDirection) string {
	switch dir {
	case DirectionSend:
		return "send"
	case DirectionReceive:
		return "receive"
	case DirectionBidirectional:
		return "bidirectional"
	default:
		return "unknown"
	}
}

// ParseMessageDirection parses a string into a MessageDirection
func ParseMessageDirection(s string) MessageDirection {
	switch strings.ToLower(s) {
	case "send":
		return DirectionSend
	case "receive":
		return DirectionReceive
	case "bidirectional":
		return DirectionBidirectional
	default:
		return DirectionBidirectional
	}
}
