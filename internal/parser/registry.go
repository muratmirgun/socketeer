package parser

import (
	"fmt"
	"sync"
)

// DefaultAnnotationRegistry implements the AnnotationRegistry interface
type DefaultAnnotationRegistry struct {
	handlers map[AnnotationType]AnnotationHandler
	mu       sync.RWMutex
}

// NewDefaultAnnotationRegistry creates a new annotation registry with default handlers
func NewDefaultAnnotationRegistry() *DefaultAnnotationRegistry {
	registry := &DefaultAnnotationRegistry{
		handlers: make(map[AnnotationType]AnnotationHandler),
	}

	// Register default handlers
	registry.registerDefaultHandlers()

	return registry
}

// Register registers an annotation handler
func (r *DefaultAnnotationRegistry) Register(annotationType AnnotationType, handler AnnotationHandler) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.handlers[annotationType]; exists {
		return fmt.Errorf("handler for annotation type %s already registered", annotationType)
	}

	r.handlers[annotationType] = handler
	return nil
}

// Get retrieves an annotation handler
func (r *DefaultAnnotationRegistry) Get(annotationType AnnotationType) (AnnotationHandler, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	handler, ok := r.handlers[annotationType]
	return handler, ok
}

// IsSupported checks if an annotation type is supported
func (r *DefaultAnnotationRegistry) IsSupported(annotationType AnnotationType) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()

	_, ok := r.handlers[annotationType]
	return ok
}

// registerDefaultHandlers registers all default annotation handlers
func (r *DefaultAnnotationRegistry) registerDefaultHandlers() {
	// REST method annotations
	r.handlers[AnnotationGET] = &simpleAnnotationHandler{}
	r.handlers[AnnotationPOST] = &simpleAnnotationHandler{}
	r.handlers[AnnotationPUT] = &simpleAnnotationHandler{}
	r.handlers[AnnotationPATCH] = &simpleAnnotationHandler{}
	r.handlers[AnnotationDELETE] = &simpleAnnotationHandler{}
	r.handlers[AnnotationHEAD] = &simpleAnnotationHandler{}
	r.handlers[AnnotationOPTIONS] = &simpleAnnotationHandler{}

	// REST parameter annotations
	r.handlers[AnnotationRoute] = &simpleAnnotationHandler{}
	r.handlers[AnnotationPathParam] = &parameterAnnotationHandler{}
	r.handlers[AnnotationQueryParam] = &parameterAnnotationHandler{}
	r.handlers[AnnotationHeaderParam] = &parameterAnnotationHandler{}
	r.handlers[AnnotationCookieParam] = &parameterAnnotationHandler{}
	r.handlers[AnnotationBody] = &simpleAnnotationHandler{}
	r.handlers[AnnotationResponse] = &responseAnnotationHandler{}
	r.handlers[AnnotationSecurity] = &securityAnnotationHandler{}

	// Metadata annotations
	r.handlers[AnnotationSummary] = &simpleAnnotationHandler{}
	r.handlers[AnnotationDescription] = &simpleAnnotationHandler{}
	r.handlers[AnnotationTags] = &tagsAnnotationHandler{}
	r.handlers[AnnotationDeprecated] = &simpleAnnotationHandler{}

	// WebSocket annotations
	r.handlers[AnnotationWebSocket] = &simpleAnnotationHandler{}
	r.handlers[AnnotationGroup] = &simpleAnnotationHandler{}
	r.handlers[AnnotationConnectionParam] = &connectionParamAnnotationHandler{}
	r.handlers[AnnotationMessage] = &simpleAnnotationHandler{}
	r.handlers[AnnotationSend] = &simpleAnnotationHandler{}
	r.handlers[AnnotationReceive] = &simpleAnnotationHandler{}
	r.handlers[AnnotationBidirectional] = &simpleAnnotationHandler{}
	r.handlers[AnnotationPayload] = &simpleAnnotationHandler{}
	r.handlers[AnnotationError] = &errorAnnotationHandler{}
	r.handlers[AnnotationOnConnect] = &simpleAnnotationHandler{}
	r.handlers[AnnotationOnDisconnect] = &simpleAnnotationHandler{}
	r.handlers[AnnotationOnError] = &simpleAnnotationHandler{}
	r.handlers[AnnotationSubprotocol] = &simpleAnnotationHandler{}

	// API Info annotations
	r.handlers[AnnotationTitle] = &simpleAnnotationHandler{}
	r.handlers[AnnotationVersion] = &simpleAnnotationHandler{}
	r.handlers[AnnotationContactName] = &simpleAnnotationHandler{}
	r.handlers[AnnotationContactEmail] = &simpleAnnotationHandler{}
	r.handlers[AnnotationContactURL] = &simpleAnnotationHandler{}
	r.handlers[AnnotationLicenseName] = &simpleAnnotationHandler{}
	r.handlers[AnnotationLicenseURL] = &simpleAnnotationHandler{}
	r.handlers[AnnotationServer] = &serverAnnotationHandler{}
}

// simpleAnnotationHandler is a basic handler that accepts any value
type simpleAnnotationHandler struct{}

func (h *simpleAnnotationHandler) Parse(value string, fields map[string]string) (interface{}, error) {
	return value, nil
}

func (h *simpleAnnotationHandler) Validate(data interface{}) error {
	return nil
}

// parameterAnnotationHandler handles parameter annotations
type parameterAnnotationHandler struct{}

func (h *parameterAnnotationHandler) Parse(value string, fields map[string]string) (interface{}, error) {
	return fields, nil
}

func (h *parameterAnnotationHandler) Validate(data interface{}) error {
	fields, ok := data.(map[string]string)
	if !ok {
		return fmt.Errorf("invalid parameter data type")
	}

	if fields["name"] == "" {
		return fmt.Errorf("parameter name is required")
	}
	if fields["type"] == "" {
		return fmt.Errorf("parameter type is required")
	}

	return nil
}

// connectionParamAnnotationHandler handles connection parameter annotations
type connectionParamAnnotationHandler struct{}

func (h *connectionParamAnnotationHandler) Parse(value string, fields map[string]string) (interface{}, error) {
	return fields, nil
}

func (h *connectionParamAnnotationHandler) Validate(data interface{}) error {
	fields, ok := data.(map[string]string)
	if !ok {
		return fmt.Errorf("invalid connection parameter data type")
	}

	if fields["name"] == "" {
		return fmt.Errorf("connection parameter name is required")
	}
	if fields["in"] == "" {
		return fmt.Errorf("connection parameter location is required")
	}
	if fields["type"] == "" {
		return fmt.Errorf("connection parameter type is required")
	}

	return nil
}

// responseAnnotationHandler handles response annotations
type responseAnnotationHandler struct{}

func (h *responseAnnotationHandler) Parse(value string, fields map[string]string) (interface{}, error) {
	return fields, nil
}

func (h *responseAnnotationHandler) Validate(data interface{}) error {
	fields, ok := data.(map[string]string)
	if !ok {
		return fmt.Errorf("invalid response data type")
	}

	if fields["statusCode"] == "" {
		return fmt.Errorf("response status code is required")
	}

	return nil
}

// errorAnnotationHandler handles error annotations
type errorAnnotationHandler struct{}

func (h *errorAnnotationHandler) Parse(value string, fields map[string]string) (interface{}, error) {
	return fields, nil
}

func (h *errorAnnotationHandler) Validate(data interface{}) error {
	fields, ok := data.(map[string]string)
	if !ok {
		return fmt.Errorf("invalid error data type")
	}

	if fields["code"] == "" {
		return fmt.Errorf("error code is required")
	}

	return nil
}

// securityAnnotationHandler handles security annotations
type securityAnnotationHandler struct{}

func (h *securityAnnotationHandler) Parse(value string, fields map[string]string) (interface{}, error) {
	return fields, nil
}

func (h *securityAnnotationHandler) Validate(data interface{}) error {
	fields, ok := data.(map[string]string)
	if !ok {
		return fmt.Errorf("invalid security data type")
	}

	if fields["name"] == "" {
		return fmt.Errorf("security scheme name is required")
	}

	return nil
}

// tagsAnnotationHandler handles tags annotations
type tagsAnnotationHandler struct{}

func (h *tagsAnnotationHandler) Parse(value string, fields map[string]string) (interface{}, error) {
	return fields, nil
}

func (h *tagsAnnotationHandler) Validate(data interface{}) error {
	return nil
}

// serverAnnotationHandler handles server annotations
type serverAnnotationHandler struct{}

func (h *serverAnnotationHandler) Parse(value string, fields map[string]string) (interface{}, error) {
	return fields, nil
}

func (h *serverAnnotationHandler) Validate(data interface{}) error {
	fields, ok := data.(map[string]string)
	if !ok {
		return fmt.Errorf("invalid server data type")
	}

	if fields["url"] == "" {
		return fmt.Errorf("server URL is required")
	}

	return nil
}
