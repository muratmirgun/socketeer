package parser

import (
	"testing"
)

func TestWSAnnotationParser_ParseWSEndpoint(t *testing.T) {
	tests := []struct {
		name        string
		annotations []Annotation
		wantPath    string
		wantErr     bool
	}{
		{
			name: "basic WebSocket endpoint",
			annotations: []Annotation{
				{Type: AnnotationWebSocket, Value: "/ws/chat"},
				{Type: AnnotationSummary, Value: "Chat WebSocket"},
				{Type: AnnotationDescription, Value: "Real-time chat endpoint"},
			},
			wantPath: "/ws/chat",
			wantErr:  false,
		},
		{
			name: "WebSocket with group",
			annotations: []Annotation{
				{Type: AnnotationWebSocket, Value: "/ws/notifications"},
				{Type: AnnotationGroup, Value: "Notifications"},
			},
			wantPath: "/ws/notifications",
			wantErr:  false,
		},
		{
			name: "WebSocket with tags",
			annotations: []Annotation{
				{Type: AnnotationWebSocket, Value: "/ws/events"},
				{Type: AnnotationTags, Value: "events, realtime, streaming"},
			},
			wantPath: "/ws/events",
			wantErr:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			parser := NewWSAnnotationParser(nil, nil)
			endpoint, err := parser.ParseWSEndpoint(tt.annotations)

			if (err != nil) != tt.wantErr {
				t.Errorf("ParseWSEndpoint() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr && endpoint.Path != tt.wantPath {
				t.Errorf("ParseWSEndpoint() path = %v, want %v", endpoint.Path, tt.wantPath)
			}
		})
	}
}

func TestWSAnnotationParser_ParseConnectionParam(t *testing.T) {
	tests := []struct {
		name    string
		ann     Annotation
		wantErr bool
	}{
		{
			name: "valid query parameter",
			ann: Annotation{
				Type: AnnotationConnectionParam,
				Fields: map[string]string{
					"name":        "token",
					"in":          "query",
					"type":        "string",
					"required":    "required",
					"description": "Auth token",
				},
			},
			wantErr: false,
		},
		{
			name: "valid header parameter",
			ann: Annotation{
				Type: AnnotationConnectionParam,
				Fields: map[string]string{
					"name":     "Authorization",
					"in":       "header",
					"type":     "string",
					"required": "true",
				},
			},
			wantErr: false,
		},
		{
			name: "missing name",
			ann: Annotation{
				Type: AnnotationConnectionParam,
				Fields: map[string]string{
					"in":   "query",
					"type": "string",
				},
			},
			wantErr: true,
		},
		{
			name: "invalid location",
			ann: Annotation{
				Type: AnnotationConnectionParam,
				Fields: map[string]string{
					"name": "token",
					"in":   "body",
					"type": "string",
				},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			parser := NewWSAnnotationParser(nil, nil)
			param, err := parser.parseConnectionParam(tt.ann)

			if (err != nil) != tt.wantErr {
				t.Errorf("parseConnectionParam() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr {
				if param.Name == "" {
					t.Error("parseConnectionParam() returned empty name")
				}
			}
		})
	}
}

func TestMessageDirectionString(t *testing.T) {
	tests := []struct {
		direction MessageDirection
		want      string
	}{
		{DirectionSend, "send"},
		{DirectionReceive, "receive"},
		{DirectionBidirectional, "bidirectional"},
		{MessageDirection(999), "unknown"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			got := MessageDirectionString(tt.direction)
			if got != tt.want {
				t.Errorf("MessageDirectionString() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestParseMessageDirection(t *testing.T) {
	tests := []struct {
		input string
		want  MessageDirection
	}{
		{"send", DirectionSend},
		{"SEND", DirectionSend},
		{"receive", DirectionReceive},
		{"RECEIVE", DirectionReceive},
		{"bidirectional", DirectionBidirectional},
		{"BIDIRECTIONAL", DirectionBidirectional},
		{"invalid", DirectionBidirectional}, // defaults to bidirectional
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := ParseMessageDirection(tt.input)
			if got != tt.want {
				t.Errorf("ParseMessageDirection() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestLifecycleEventParser_ParseOnConnect(t *testing.T) {
	tests := []struct {
		name    string
		ann     Annotation
		wantErr bool
	}{
		{
			name: "OnConnect with description",
			ann: Annotation{
				Type:  AnnotationOnConnect,
				Value: "Fired when client connects",
			},
			wantErr: false,
		},
		{
			name: "OnConnect with schema",
			ann: Annotation{
				Type: AnnotationOnConnect,
				Fields: map[string]string{
					"schema":      "ConnectionEvent",
					"description": "Connection established",
				},
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			parser := NewLifecycleEventParser(nil)
			handler, err := parser.ParseOnConnect(tt.ann)

			if (err != nil) != tt.wantErr {
				t.Errorf("ParseOnConnect() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr && handler == nil {
				t.Error("ParseOnConnect() returned nil handler")
			}
		})
	}
}

func TestLifecycleEventParser_ParseOnDisconnect(t *testing.T) {
	tests := []struct {
		name    string
		ann     Annotation
		wantErr bool
	}{
		{
			name: "OnDisconnect with description",
			ann: Annotation{
				Type:  AnnotationOnDisconnect,
				Value: "Fired when client disconnects",
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			parser := NewLifecycleEventParser(nil)
			handler, err := parser.ParseOnDisconnect(tt.ann)

			if (err != nil) != tt.wantErr {
				t.Errorf("ParseOnDisconnect() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr && handler == nil {
				t.Error("ParseOnDisconnect() returned nil handler")
			}
		})
	}
}

func TestLifecycleEventParser_ParseOnError(t *testing.T) {
	tests := []struct {
		name    string
		ann     Annotation
		wantErr bool
	}{
		{
			name: "OnError with description",
			ann: Annotation{
				Type:  AnnotationOnError,
				Value: "Fired when an error occurs",
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			parser := NewLifecycleEventParser(nil)
			handler, err := parser.ParseOnError(tt.ann)

			if (err != nil) != tt.wantErr {
				t.Errorf("ParseOnError() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr && handler == nil {
				t.Error("ParseOnError() returned nil handler")
			}
		})
	}
}

func TestValidateEventHandler(t *testing.T) {
	tests := []struct {
		name    string
		handler *EventHandler
		wantErr bool
	}{
		{
			name: "valid handler with description",
			handler: &EventHandler{
				Description: "Test event",
			},
			wantErr: false,
		},
		{
			name: "valid handler with schema",
			handler: &EventHandler{
				Schema: &Schema{Ref: "EventType"},
			},
			wantErr: false,
		},
		{
			name:    "nil handler",
			handler: nil,
			wantErr: true,
		},
		{
			name:    "empty handler",
			handler: &EventHandler{},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateEventHandler(tt.handler)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateEventHandler() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestMessageParser_ParseMessages(t *testing.T) {
	tests := []struct {
		name        string
		annotations []Annotation
		wantCount   int
		wantErr     bool
	}{
		{
			name: "single bidirectional message",
			annotations: []Annotation{
				{Type: AnnotationMessage, Value: "chat"},
				{Type: AnnotationDescription, Value: "Chat message"},
			},
			wantCount: 2, // bidirectional creates both send and receive
			wantErr:   false,
		},
		{
			name: "send message",
			annotations: []Annotation{
				{Type: AnnotationMessage, Value: "notification"},
				{Type: AnnotationSend},
				{Type: AnnotationDescription, Value: "Send notification"},
			},
			wantCount: 1,
			wantErr:   false,
		},
		{
			name: "receive message",
			annotations: []Annotation{
				{Type: AnnotationMessage, Value: "command"},
				{Type: AnnotationReceive},
				{Type: AnnotationDescription, Value: "Receive command"},
			},
			wantCount: 1,
			wantErr:   false,
		},
		{
			name: "grouped send and receive",
			annotations: []Annotation{
				{Type: AnnotationMessage, Value: "request"},
				{Type: AnnotationSend},
				{Type: AnnotationDescription, Value: "Send request"},
				{Type: AnnotationReceive},
				{Type: AnnotationDescription, Value: "Receive response"},
			},
			wantCount: 2,
			wantErr:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			parser := NewMessageParser(nil)
			messages, err := parser.ParseMessages(tt.annotations)

			if (err != nil) != tt.wantErr {
				t.Errorf("ParseMessages() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr && len(messages) != tt.wantCount {
				t.Errorf("ParseMessages() message count = %v, want %v", len(messages), tt.wantCount)
			}
		})
	}
}

func TestValidateMessage(t *testing.T) {
	tests := []struct {
		name    string
		message *WSMessage
		wantErr bool
	}{
		{
			name: "valid send message",
			message: &WSMessage{
				Type:      "chat",
				Direction: DirectionSend,
			},
			wantErr: false,
		},
		{
			name: "valid receive message",
			message: &WSMessage{
				Type:      "notification",
				Direction: DirectionReceive,
			},
			wantErr: false,
		},
		{
			name:    "nil message",
			message: nil,
			wantErr: true,
		},
		{
			name: "empty type",
			message: &WSMessage{
				Direction: DirectionSend,
			},
			wantErr: true,
		},
		{
			name: "invalid direction",
			message: &WSMessage{
				Type:      "test",
				Direction: MessageDirection(999),
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateMessage(tt.message)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateMessage() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestGetMessagePairs(t *testing.T) {
	messages := []WSMessage{
		{Type: "chat", Direction: DirectionSend},
		{Type: "chat", Direction: DirectionReceive},
		{Type: "notification", Direction: DirectionSend},
	}

	pairs := GetMessagePairs(messages)

	if len(pairs) != 2 {
		t.Errorf("GetMessagePairs() returned %d pairs, want 2", len(pairs))
	}

	// Check that chat has both send and receive
	for _, pair := range pairs {
		if pair.Type == "chat" {
			if pair.Send == nil || pair.Receive == nil {
				t.Error("GetMessagePairs() chat pair missing send or receive")
			}
		}
	}
}

func TestWSSecurityParser_ParseSubprotocol(t *testing.T) {
	tests := []struct {
		name      string
		ann       Annotation
		wantCount int
		wantErr   bool
	}{
		{
			name: "single subprotocol",
			ann: Annotation{
				Type:  AnnotationSubprotocol,
				Value: "chat.v1",
			},
			wantCount: 1,
			wantErr:   false,
		},
		{
			name: "multiple subprotocols",
			ann: Annotation{
				Type:  AnnotationSubprotocol,
				Value: "chat.v1, chat.v2, chat.v3",
			},
			wantCount: 3,
			wantErr:   false,
		},
		{
			name: "subprotocols with extra spaces",
			ann: Annotation{
				Type:  AnnotationSubprotocol,
				Value: "  protocol1  ,  protocol2  ",
			},
			wantCount: 2,
			wantErr:   false,
		},
		{
			name: "empty value",
			ann: Annotation{
				Type:  AnnotationSubprotocol,
				Value: "",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			parser := NewWSSecurityParser(nil)
			protocols, err := parser.ParseSubprotocol(tt.ann)

			if (err != nil) != tt.wantErr {
				t.Errorf("ParseSubprotocol() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr && len(protocols) != tt.wantCount {
				t.Errorf("ParseSubprotocol() count = %v, want %v", len(protocols), tt.wantCount)
			}
		})
	}
}

func TestWSSecurityParser_ParseSecurity(t *testing.T) {
	tests := []struct {
		name    string
		ann     Annotation
		wantErr bool
	}{
		{
			name: "security without scopes",
			ann: Annotation{
				Type:  AnnotationSecurity,
				Value: "BearerAuth",
			},
			wantErr: false,
		},
		{
			name: "security with scopes",
			ann: Annotation{
				Type:  AnnotationSecurity,
				Value: "OAuth2",
				Fields: map[string]string{
					"scopes": "read:messages, write:messages",
				},
			},
			wantErr: false,
		},
		{
			name: "empty security name",
			ann: Annotation{
				Type:  AnnotationSecurity,
				Value: "",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			parser := NewWSSecurityParser(nil)
			sec, err := parser.ParseSecurity(tt.ann)

			if (err != nil) != tt.wantErr {
				t.Errorf("ParseSecurity() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr && sec.Name == "" {
				t.Error("ParseSecurity() returned empty security name")
			}
		})
	}
}

func TestValidateSubprotocol(t *testing.T) {
	tests := []struct {
		protocol string
		wantErr  bool
	}{
		{"chat.v1", false},
		{"protocol-name", false},
		{"", true},
		{"protocol with spaces", true},
		{"protocol\twith\ttabs", true},
	}

	for _, tt := range tests {
		t.Run(tt.protocol, func(t *testing.T) {
			err := ValidateSubprotocol(tt.protocol)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateSubprotocol() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidateSecurityRequirement(t *testing.T) {
	tests := []struct {
		name    string
		sec     SecurityRequirement
		wantErr bool
	}{
		{
			name: "valid security",
			sec: SecurityRequirement{
				Name:   "BearerAuth",
				Scopes: []string{},
			},
			wantErr: false,
		},
		{
			name: "empty name",
			sec: SecurityRequirement{
				Name: "",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateSecurityRequirement(tt.sec)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateSecurityRequirement() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestMergeSecurityRequirements(t *testing.T) {
	global := []SecurityRequirement{
		{Name: "GlobalAuth"},
	}
	endpoint := []SecurityRequirement{
		{Name: "EndpointAuth"},
	}

	// Endpoint security should override global
	result := MergeSecurityRequirements(global, endpoint)
	if len(result) != 1 || result[0].Name != "EndpointAuth" {
		t.Error("MergeSecurityRequirements() should prefer endpoint security")
	}

	// If no endpoint security, use global
	result = MergeSecurityRequirements(global, nil)
	if len(result) != 1 || result[0].Name != "GlobalAuth" {
		t.Error("MergeSecurityRequirements() should use global when no endpoint security")
	}
}

func TestWSAnnotationParser_BackwardCompatibility(t *testing.T) {
	// Test that the new parser works with existing annotation patterns
	tests := []struct {
		name        string
		annotations []Annotation
		wantPath    string
		wantErr     bool
	}{
		{
			name: "legacy WebSocket annotation",
			annotations: []Annotation{
				{Type: AnnotationWebSocket, Value: "/ws/legacy"},
				{Type: AnnotationMessage, Value: "chat"},
			},
			wantPath: "/ws/legacy",
			wantErr:  false,
		},
		{
			name: "WebSocket with connection params",
			annotations: []Annotation{
				{Type: AnnotationWebSocket, Value: "/ws/secure"},
				{
					Type: AnnotationConnectionParam,
					Fields: map[string]string{
						"name":     "token",
						"in":       "query",
						"type":     "string",
						"required": "required",
					},
				},
			},
			wantPath: "/ws/secure",
			wantErr:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			parser := NewWSAnnotationParser(nil, nil)
			endpoint, err := parser.ParseWSEndpoint(tt.annotations)

			if (err != nil) != tt.wantErr {
				t.Errorf("ParseWSEndpoint() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr && endpoint.Path != tt.wantPath {
				t.Errorf("ParseWSEndpoint() path = %v, want %v", endpoint.Path, tt.wantPath)
			}
		})
	}
}

func TestWSAnnotationParser_CompleteEndpoint(t *testing.T) {
	// Test a complete WebSocket endpoint with all features
	annotations := []Annotation{
		{Type: AnnotationWebSocket, Value: "/ws/chat"},
		{Type: AnnotationGroup, Value: "Chat"},
		{Type: AnnotationSummary, Value: "Chat WebSocket"},
		{Type: AnnotationDescription, Value: "Real-time chat endpoint"},
		{Type: AnnotationTags, Value: "chat, messaging"},
		{
			Type: AnnotationConnectionParam,
			Fields: map[string]string{
				"name":        "room",
				"in":          "query",
				"type":        "string",
				"required":    "required",
				"description": "Chat room ID",
			},
		},
		{Type: AnnotationMessage, Value: "message"},
		{Type: AnnotationSend},
		{Type: AnnotationDescription, Value: "Send chat message"},
		{Type: AnnotationReceive},
		{Type: AnnotationDescription, Value: "Receive chat message"},
		{
			Type:  AnnotationOnConnect,
			Value: "User connected to chat",
		},
		{
			Type:  AnnotationOnDisconnect,
			Value: "User disconnected from chat",
		},
		{
			Type:  AnnotationOnError,
			Value: "Error occurred in chat",
		},
		{Type: AnnotationSubprotocol, Value: "chat.v1, chat.v2"},
		{Type: AnnotationSecurity, Value: "BearerAuth"},
	}

	parser := NewWSAnnotationParser(nil, nil)
	endpoint, err := parser.ParseWSEndpoint(annotations)

	if err != nil {
		t.Fatalf("ParseWSEndpoint() error = %v", err)
	}

	// Verify all fields are populated
	if endpoint.Path != "/ws/chat" {
		t.Errorf("Path = %v, want /ws/chat", endpoint.Path)
	}

	if endpoint.Group != "Chat" {
		t.Errorf("Group = %v, want Chat", endpoint.Group)
	}

	if len(endpoint.Tags) != 2 {
		t.Errorf("Tags count = %v, want 2", len(endpoint.Tags))
	}

	if len(endpoint.ConnectionParams) != 1 {
		t.Errorf("ConnectionParams count = %v, want 1", len(endpoint.ConnectionParams))
	}

	if len(endpoint.Messages) != 2 {
		t.Errorf("Messages count = %v, want 2", len(endpoint.Messages))
	}

	if endpoint.OnConnect == nil {
		t.Error("OnConnect is nil")
	}

	if endpoint.OnDisconnect == nil {
		t.Error("OnDisconnect is nil")
	}

	if endpoint.OnError == nil {
		t.Error("OnError is nil")
	}

	if len(endpoint.Subprotocols) != 2 {
		t.Errorf("Subprotocols count = %v, want 2", len(endpoint.Subprotocols))
	}

	if len(endpoint.Security) != 1 {
		t.Errorf("Security count = %v, want 1", len(endpoint.Security))
	}
}
