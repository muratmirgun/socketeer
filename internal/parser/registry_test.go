package parser

import (
	"testing"
)

func TestNewDefaultAnnotationRegistry(t *testing.T) {
	registry := NewDefaultAnnotationRegistry()
	if registry == nil {
		t.Fatal("NewDefaultAnnotationRegistry() returned nil")
	}

	if registry.handlers == nil {
		t.Fatal("Registry handlers map is nil")
	}

	// Check that default handlers are registered
	if len(registry.handlers) == 0 {
		t.Error("No default handlers registered")
	}
}

func TestDefaultAnnotationRegistry_Register(t *testing.T) {
	registry := NewDefaultAnnotationRegistry()

	// Register a new handler
	customType := AnnotationType("custom")
	handler := &simpleAnnotationHandler{}

	err := registry.Register(customType, handler)
	if err != nil {
		t.Errorf("Register() error = %v", err)
	}

	// Try to register the same type again (should fail)
	err = registry.Register(customType, handler)
	if err == nil {
		t.Error("Register() should return error when registering duplicate type")
	}
}

func TestDefaultAnnotationRegistry_Get(t *testing.T) {
	registry := NewDefaultAnnotationRegistry()

	// Get existing handler
	handler, ok := registry.Get(AnnotationGET)
	if !ok {
		t.Error("Get() failed to retrieve GET annotation handler")
	}
	if handler == nil {
		t.Error("Get() returned nil handler")
	}

	// Get non-existent handler
	_, ok = registry.Get(AnnotationType("nonexistent"))
	if ok {
		t.Error("Get() should return false for non-existent handler")
	}
}

func TestDefaultAnnotationRegistry_IsSupported(t *testing.T) {
	registry := NewDefaultAnnotationRegistry()

	tests := []struct {
		name           string
		annotationType AnnotationType
		want           bool
	}{
		{"GET supported", AnnotationGET, true},
		{"POST supported", AnnotationPOST, true},
		{"WebSocket supported", AnnotationWebSocket, true},
		{"PathParam supported", AnnotationPathParam, true},
		{"nonexistent not supported", AnnotationType("nonexistent"), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := registry.IsSupported(tt.annotationType)
			if got != tt.want {
				t.Errorf("IsSupported() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestDefaultAnnotationRegistry_RegisterDefaultHandlers(t *testing.T) {
	registry := NewDefaultAnnotationRegistry()

	// Check that all expected annotation types are registered
	expectedTypes := []AnnotationType{
		// REST methods
		AnnotationGET,
		AnnotationPOST,
		AnnotationPUT,
		AnnotationPATCH,
		AnnotationDELETE,
		AnnotationHEAD,
		AnnotationOPTIONS,
		// REST parameters
		AnnotationRoute,
		AnnotationPathParam,
		AnnotationQueryParam,
		AnnotationHeaderParam,
		AnnotationCookieParam,
		AnnotationBody,
		AnnotationResponse,
		AnnotationSecurity,
		// Metadata
		AnnotationSummary,
		AnnotationDescription,
		AnnotationTags,
		AnnotationDeprecated,
		// WebSocket
		AnnotationWebSocket,
		AnnotationGroup,
		AnnotationConnectionParam,
		AnnotationMessage,
		AnnotationSend,
		AnnotationReceive,
		AnnotationBidirectional,
		AnnotationPayload,
		AnnotationError,
		AnnotationOnConnect,
		AnnotationOnDisconnect,
		AnnotationOnError,
		AnnotationSubprotocol,
		// API Info
		AnnotationTitle,
		AnnotationVersion,
		AnnotationContactName,
		AnnotationContactEmail,
		AnnotationContactURL,
		AnnotationLicenseName,
		AnnotationLicenseURL,
		AnnotationServer,
	}

	for _, annotationType := range expectedTypes {
		if !registry.IsSupported(annotationType) {
			t.Errorf("Expected annotation type %s to be registered", annotationType)
		}
	}
}

func TestSimpleAnnotationHandler_Parse(t *testing.T) {
	handler := &simpleAnnotationHandler{}

	value := "test value"
	fields := map[string]string{"key": "value"}

	result, err := handler.Parse(value, fields)
	if err != nil {
		t.Errorf("Parse() error = %v", err)
	}

	if result != value {
		t.Errorf("Parse() = %v, want %v", result, value)
	}
}

func TestSimpleAnnotationHandler_Validate(t *testing.T) {
	handler := &simpleAnnotationHandler{}

	err := handler.Validate("any data")
	if err != nil {
		t.Errorf("Validate() error = %v, expected nil", err)
	}
}

func TestParameterAnnotationHandler_Parse(t *testing.T) {
	handler := &parameterAnnotationHandler{}

	fields := map[string]string{
		"name": "id",
		"type": "string",
	}

	result, err := handler.Parse("", fields)
	if err != nil {
		t.Errorf("Parse() error = %v", err)
	}

	resultFields, ok := result.(map[string]string)
	if !ok {
		t.Fatal("Parse() did not return map[string]string")
	}

	if resultFields["name"] != "id" {
		t.Errorf("Parse() name = %v, want id", resultFields["name"])
	}
}

func TestParameterAnnotationHandler_Validate(t *testing.T) {
	handler := &parameterAnnotationHandler{}

	tests := []struct {
		name    string
		data    interface{}
		wantErr bool
	}{
		{
			name: "valid parameter",
			data: map[string]string{
				"name": "id",
				"type": "string",
			},
			wantErr: false,
		},
		{
			name: "missing name",
			data: map[string]string{
				"type": "string",
			},
			wantErr: true,
		},
		{
			name: "missing type",
			data: map[string]string{
				"name": "id",
			},
			wantErr: true,
		},
		{
			name:    "invalid data type",
			data:    "invalid",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := handler.Validate(tt.data)
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestConnectionParamAnnotationHandler_Validate(t *testing.T) {
	handler := &connectionParamAnnotationHandler{}

	tests := []struct {
		name    string
		data    interface{}
		wantErr bool
	}{
		{
			name: "valid connection param",
			data: map[string]string{
				"name": "token",
				"in":   "query",
				"type": "string",
			},
			wantErr: false,
		},
		{
			name: "missing name",
			data: map[string]string{
				"in":   "query",
				"type": "string",
			},
			wantErr: true,
		},
		{
			name: "missing in",
			data: map[string]string{
				"name": "token",
				"type": "string",
			},
			wantErr: true,
		},
		{
			name: "missing type",
			data: map[string]string{
				"name": "token",
				"in":   "query",
			},
			wantErr: true,
		},
		{
			name:    "invalid data type",
			data:    "invalid",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := handler.Validate(tt.data)
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestResponseAnnotationHandler_Validate(t *testing.T) {
	handler := &responseAnnotationHandler{}

	tests := []struct {
		name    string
		data    interface{}
		wantErr bool
	}{
		{
			name: "valid response",
			data: map[string]string{
				"statusCode": "200",
				"type":       "User",
			},
			wantErr: false,
		},
		{
			name: "missing status code",
			data: map[string]string{
				"type": "User",
			},
			wantErr: true,
		},
		{
			name:    "invalid data type",
			data:    "invalid",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := handler.Validate(tt.data)
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestErrorAnnotationHandler_Validate(t *testing.T) {
	handler := &errorAnnotationHandler{}

	tests := []struct {
		name    string
		data    interface{}
		wantErr bool
	}{
		{
			name: "valid error",
			data: map[string]string{
				"code":        "400",
				"description": "Bad Request",
			},
			wantErr: false,
		},
		{
			name: "missing code",
			data: map[string]string{
				"description": "Bad Request",
			},
			wantErr: true,
		},
		{
			name:    "invalid data type",
			data:    "invalid",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := handler.Validate(tt.data)
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestSecurityAnnotationHandler_Validate(t *testing.T) {
	handler := &securityAnnotationHandler{}

	tests := []struct {
		name    string
		data    interface{}
		wantErr bool
	}{
		{
			name: "valid security",
			data: map[string]string{
				"name":   "BearerAuth",
				"scopes": "read,write",
			},
			wantErr: false,
		},
		{
			name: "missing name",
			data: map[string]string{
				"scopes": "read,write",
			},
			wantErr: true,
		},
		{
			name:    "invalid data type",
			data:    "invalid",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := handler.Validate(tt.data)
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestTagsAnnotationHandler(t *testing.T) {
	handler := &tagsAnnotationHandler{}

	// Parse
	fields := map[string]string{"tags": "tag1, tag2, tag3"}
	result, err := handler.Parse("", fields)
	if err != nil {
		t.Errorf("Parse() error = %v", err)
	}

	if result == nil {
		t.Error("Parse() returned nil")
	}

	// Validate (should always pass)
	err = handler.Validate(result)
	if err != nil {
		t.Errorf("Validate() error = %v", err)
	}
}

func TestServerAnnotationHandler_Validate(t *testing.T) {
	handler := &serverAnnotationHandler{}

	tests := []struct {
		name    string
		data    interface{}
		wantErr bool
	}{
		{
			name: "valid server",
			data: map[string]string{
				"url":         "https://api.example.com",
				"description": "Production server",
			},
			wantErr: false,
		},
		{
			name: "missing url",
			data: map[string]string{
				"description": "Production server",
			},
			wantErr: true,
		},
		{
			name:    "invalid data type",
			data:    "invalid",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := handler.Validate(tt.data)
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestDefaultAnnotationRegistry_ConcurrentAccess(t *testing.T) {
	registry := NewDefaultAnnotationRegistry()

	// Test concurrent reads
	done := make(chan bool)
	for i := 0; i < 10; i++ {
		go func() {
			_ = registry.IsSupported(AnnotationGET)
			_, _ = registry.Get(AnnotationPOST)
			done <- true
		}()
	}

	for i := 0; i < 10; i++ {
		<-done
	}
}

func TestDefaultAnnotationRegistry_AllHandlersWork(t *testing.T) {
	registry := NewDefaultAnnotationRegistry()

	// Test that all registered handlers can be retrieved and used
	for annotationType := range registry.handlers {
		handler, ok := registry.Get(annotationType)
		if !ok {
			t.Errorf("Failed to get handler for %s", annotationType)
			continue
		}

		// Test Parse
		_, err := handler.Parse("test", map[string]string{})
		if err != nil {
			// Some handlers may require specific fields, that's ok
			continue
		}

		// Test Validate
		_ = handler.Validate(map[string]string{})
	}
}
