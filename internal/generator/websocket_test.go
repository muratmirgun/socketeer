package generator

import (
	"strings"
	"testing"

	"github.com/muratmirgun/socketeer/internal/parser"
)

func TestNewWSSpecGenerator(t *testing.T) {
	gen := NewWSSpecGenerator()
	if gen == nil {
		t.Fatal("NewWSSpecGenerator returned nil")
	}
	if gen.spec == nil {
		t.Error("spec should be initialized")
	}
	if gen.spec.Version != "1.0.0" {
		t.Errorf("expected version 1.0.0, got %s", gen.spec.Version)
	}
}

func TestWSGenerate(t *testing.T) {
	tests := []struct {
		name          string
		parseResult   *parser.ParseResult
		wantErr       bool
		checkInfo     bool
		checkChannels bool
	}{
		{
			name:        "nil parse result",
			parseResult: nil,
			wantErr:     true,
		},
		{
			name: "empty parse result",
			parseResult: &parser.ParseResult{
				Info: parser.APIInfo{
					Title:   "Test WebSocket API",
					Version: "1.0.0",
				},
				WSEndpoints: []parser.WSEndpoint{},
				Schemas:     map[string]parser.Schema{},
			},
			wantErr:       false,
			checkInfo:     true,
			checkChannels: false,
		},
		{
			name: "parse result with WebSocket endpoints",
			parseResult: &parser.ParseResult{
				Info: parser.APIInfo{
					Title:       "Test WebSocket API",
					Version:     "1.0.0",
					Description: "A test WebSocket API",
				},
				WSEndpoints: []parser.WSEndpoint{
					{
						Path:        "/ws/chat",
						Summary:     "Chat WebSocket",
						Description: "Real-time chat endpoint",
						Tags:        []string{"chat"},
						Messages: []parser.WSMessage{
							{
								Type:        "message",
								Direction:   parser.DirectionBidirectional,
								Description: "Chat message",
								Schema: &parser.Schema{
									Type: "object",
									Properties: map[string]*parser.Schema{
										"text": {
											Type: "string",
										},
										"sender": {
											Type: "string",
										},
									},
									Required: []string{"text", "sender"},
								},
							},
						},
					},
				},
				Schemas: map[string]parser.Schema{},
			},
			wantErr:       false,
			checkInfo:     true,
			checkChannels: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gen := NewWSSpecGenerator()
			spec, err := gen.Generate(tt.parseResult)

			if (err != nil) != tt.wantErr {
				t.Errorf("Generate() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if tt.wantErr {
				return
			}

			if tt.checkInfo {
				if spec.Info.Title != tt.parseResult.Info.Title {
					t.Errorf("expected title %s, got %s", tt.parseResult.Info.Title, spec.Info.Title)
				}
				if spec.Info.Version != tt.parseResult.Info.Version {
					t.Errorf("expected version %s, got %s", tt.parseResult.Info.Version, spec.Info.Version)
				}
			}

			if tt.checkChannels {
				if len(spec.Channels) != len(tt.parseResult.WSEndpoints) {
					t.Errorf("expected %d channels, got %d", len(tt.parseResult.WSEndpoints), len(spec.Channels))
				}
			}
		})
	}
}

func TestGenerateMessageFlows(t *testing.T) {
	gen := NewWSSpecGenerator()

	tests := []struct {
		name          string
		messages      []parser.WSMessage
		expectedFlows int
	}{
		{
			name:          "empty messages",
			messages:      []parser.WSMessage{},
			expectedFlows: 0,
		},
		{
			name: "send messages only",
			messages: []parser.WSMessage{
				{
					Type:      "ping",
					Direction: parser.DirectionSend,
				},
			},
			expectedFlows: 1,
		},
		{
			name: "receive messages only",
			messages: []parser.WSMessage{
				{
					Type:      "notification",
					Direction: parser.DirectionReceive,
				},
			},
			expectedFlows: 1,
		},
		{
			name: "bidirectional messages",
			messages: []parser.WSMessage{
				{
					Type:      "message",
					Direction: parser.DirectionBidirectional,
				},
			},
			expectedFlows: 3, // client-to-server, server-to-client, bidirectional
		},
		{
			name: "messages with acknowledgment",
			messages: []parser.WSMessage{
				{
					Type:           "request",
					Direction:      parser.DirectionSend,
					Acknowledgment: true,
				},
			},
			expectedFlows: 2, // client-to-server, acknowledgment
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			flows := gen.GenerateMessageFlows(tt.messages)
			if len(flows) != tt.expectedFlows {
				t.Errorf("expected %d flows, got %d", tt.expectedFlows, len(flows))
			}
		})
	}
}

func TestGenerateConnectionDetails(t *testing.T) {
	gen := NewWSSpecGenerator()

	endpoint := parser.WSEndpoint{
		Path:        "/ws/chat",
		Description: "Chat endpoint",
		ConnectionParams: []parser.Parameter{
			{
				Name:        "token",
				In:          parser.LocationQuery,
				Type:        "string",
				Required:    true,
				Description: "Authentication token",
			},
		},
		Subprotocols: []string{"chat.v1"},
		Security: []parser.SecurityRequirement{
			{
				Name:   "BearerAuth",
				Scopes: []string{},
			},
		},
	}

	serverURL := "http://localhost:8080"
	details := gen.GenerateConnectionDetails(endpoint, serverURL)

	if details.Endpoint != endpoint.Path {
		t.Errorf("expected endpoint %s, got %s", endpoint.Path, details.Endpoint)
	}

	if details.ConnectionURL != "ws://localhost:8080/ws/chat" {
		t.Errorf("expected connection URL ws://localhost:8080/ws/chat, got %s", details.ConnectionURL)
	}

	if len(details.Parameters) != 1 {
		t.Errorf("expected 1 parameter, got %d", len(details.Parameters))
	}

	if len(details.Subprotocols) != 1 {
		t.Errorf("expected 1 subprotocol, got %d", len(details.Subprotocols))
	}

	if details.Authentication == nil {
		t.Error("expected authentication info, got nil")
	}
}

func TestGenerateExamplePayload(t *testing.T) {
	gen := NewWSSpecGenerator()

	tests := []struct {
		name     string
		schema   *parser.Schema
		wantType string
	}{
		{
			name:     "nil schema",
			schema:   nil,
			wantType: "nil",
		},
		{
			name: "string schema",
			schema: &parser.Schema{
				Type: "string",
			},
			wantType: "string",
		},
		{
			name: "integer schema",
			schema: &parser.Schema{
				Type: "integer",
			},
			wantType: "int",
		},
		{
			name: "boolean schema",
			schema: &parser.Schema{
				Type: "boolean",
			},
			wantType: "bool",
		},
		{
			name: "object schema",
			schema: &parser.Schema{
				Type: "object",
				Properties: map[string]*parser.Schema{
					"name": {
						Type: "string",
					},
					"age": {
						Type: "integer",
					},
				},
			},
			wantType: "map",
		},
		{
			name: "array schema",
			schema: &parser.Schema{
				Type: "array",
				Items: &parser.Schema{
					Type: "string",
				},
			},
			wantType: "slice",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			example := gen.GenerateExamplePayload(tt.schema)

			switch tt.wantType {
			case "nil":
				if example != nil {
					t.Errorf("expected nil, got %v", example)
				}
			case "string":
				if _, ok := example.(string); !ok {
					t.Errorf("expected string, got %T", example)
				}
			case "int":
				if _, ok := example.(int); !ok {
					t.Errorf("expected int, got %T", example)
				}
			case "bool":
				if _, ok := example.(bool); !ok {
					t.Errorf("expected bool, got %T", example)
				}
			case "map":
				if _, ok := example.(map[string]interface{}); !ok {
					t.Errorf("expected map, got %T", example)
				}
			case "slice":
				if _, ok := example.([]interface{}); !ok {
					t.Errorf("expected slice, got %T", example)
				}
			}
		})
	}
}

func TestMarshalWSJSON(t *testing.T) {
	spec := &WSSpec{
		Version: "1.0.0",
		Info: Info{
			Title:   "Test API",
			Version: "1.0.0",
		},
		Channels: map[string]*WSChannel{
			"/ws/test": {
				Summary: "Test channel",
				Messages: map[string]*WSMessage{
					"test": {
						Type:      "test",
						Direction: "send",
					},
				},
			},
		},
	}

	data, err := MarshalWSJSON(spec)
	if err != nil {
		t.Fatalf("MarshalWSJSON failed: %v", err)
	}

	if len(data) == 0 {
		t.Error("expected non-empty JSON output")
	}

	// Verify it's valid JSON by unmarshaling
	_, err = UnmarshalWSJSON(data)
	if err != nil {
		t.Errorf("failed to unmarshal generated JSON: %v", err)
	}
}

func TestMarshalWSYAML(t *testing.T) {
	spec := &WSSpec{
		Version: "1.0.0",
		Info: Info{
			Title:   "Test API",
			Version: "1.0.0",
		},
		Channels: map[string]*WSChannel{
			"/ws/test": {
				Summary: "Test channel",
				Messages: map[string]*WSMessage{
					"test": {
						Type:      "test",
						Direction: "send",
					},
				},
			},
		},
	}

	data, err := MarshalWSYAML(spec)
	if err != nil {
		t.Fatalf("MarshalWSYAML failed: %v", err)
	}

	if len(data) == 0 {
		t.Error("expected non-empty YAML output")
	}

	// Verify it's valid YAML by unmarshaling
	_, err = UnmarshalWSYAML(data)
	if err != nil {
		t.Errorf("failed to unmarshal generated YAML: %v", err)
	}
}

func TestMarshalWSCompact(t *testing.T) {
	spec := &WSSpec{
		Version: "1.0.0",
		Info: Info{
			Title:   "Test API",
			Version: "1.0.0",
		},
		Channels: map[string]*WSChannel{},
	}

	data, err := MarshalWSCompact(spec)
	if err != nil {
		t.Fatalf("MarshalWSCompact failed: %v", err)
	}

	if len(data) == 0 {
		t.Error("expected non-empty JSON output")
	}

	// Compact format should be shorter than pretty-printed
	prettyData, _ := MarshalWSJSON(spec)
	if len(data) >= len(prettyData) {
		t.Error("compact format should be shorter than pretty-printed format")
	}
}

func TestConvertDirection(t *testing.T) {
	gen := NewWSSpecGenerator()

	tests := []struct {
		direction parser.MessageDirection
		expected  string
	}{
		{parser.DirectionSend, "send"},
		{parser.DirectionReceive, "receive"},
		{parser.DirectionBidirectional, "bidirectional"},
	}

	for _, tt := range tests {
		result := gen.convertDirection(tt.direction)
		if result != tt.expected {
			t.Errorf("convertDirection(%v) = %s, want %s", tt.direction, result, tt.expected)
		}
	}
}

func TestGenerateMessageSequence(t *testing.T) {
	gen := NewWSSpecGenerator()

	endpoint := parser.WSEndpoint{
		Path:        "/ws/chat",
		Description: "Chat endpoint",
		OnConnect: &parser.EventHandler{
			Description: "Connection established",
		},
		Messages: []parser.WSMessage{
			{
				Type:      "message",
				Direction: parser.DirectionBidirectional,
			},
		},
		OnDisconnect: &parser.EventHandler{
			Description: "Connection closed",
		},
	}

	sequence := gen.GenerateMessageSequence(endpoint)

	if sequence.Endpoint != endpoint.Path {
		t.Errorf("expected endpoint %s, got %s", endpoint.Path, sequence.Endpoint)
	}

	// Should have connect, message, and disconnect steps
	if len(sequence.Steps) < 3 {
		t.Errorf("expected at least 3 steps, got %d", len(sequence.Steps))
	}

	// First step should be connect
	if sequence.Steps[0].Type != "lifecycle" || sequence.Steps[0].Event != "connect" {
		t.Error("first step should be connect lifecycle event")
	}
}

func TestWSGenerateInfo(t *testing.T) {
	gen := NewWSSpecGenerator()

	apiInfo := parser.APIInfo{
		Title:       "Test WS API",
		Version:     "1.0.0",
		Description: "A test WebSocket API",
		Contact: parser.Contact{
			Name:  "John Doe",
			Email: "john@example.com",
		},
		License: parser.License{
			Name: "MIT",
			URL:  "https://opensource.org/licenses/MIT",
		},
	}

	gen.generateInfo(apiInfo)

	if gen.spec.Info.Title != apiInfo.Title {
		t.Errorf("Title = %v, want %v", gen.spec.Info.Title, apiInfo.Title)
	}

	if gen.spec.Info.Contact == nil {
		t.Error("Contact should be set")
	}

	if gen.spec.Info.License == nil {
		t.Error("License should be set")
	}
}

func TestWSGenerateServers(t *testing.T) {
	gen := NewWSSpecGenerator()

	servers := []parser.Server{
		{URL: "wss://api.example.com", Description: "Production"},
		{URL: "wss://staging.example.com", Description: "Staging"},
	}

	gen.generateServers(servers)

	if len(gen.spec.Servers) != 2 {
		t.Errorf("got %d servers, want 2", len(gen.spec.Servers))
	}
}

func TestWSGenerateTags(t *testing.T) {
	gen := NewWSSpecGenerator()

	endpoints := []parser.WSEndpoint{
		{Tags: []string{"chat", "messaging"}},
		{Tags: []string{"notifications"}},
	}

	gen.generateTags(endpoints)

	if len(gen.spec.Tags) != 3 {
		t.Errorf("got %d tags, want 3", len(gen.spec.Tags))
	}
}

func TestCreateChannel(t *testing.T) {
	gen := NewWSSpecGenerator()

	endpoint := parser.WSEndpoint{
		Path:        "/ws/chat",
		Summary:     "Chat WebSocket",
		Description: "Real-time chat",
		Tags:        []string{"chat"},
		ConnectionParams: []parser.Parameter{
			{
				Name:     "token",
				In:       parser.LocationQuery,
				Required: true,
			},
		},
		Messages: []parser.WSMessage{
			{
				Type:      "message",
				Direction: parser.DirectionBidirectional,
			},
		},
		OnConnect: &parser.EventHandler{
			Description: "Connected",
		},
		OnDisconnect: &parser.EventHandler{
			Description: "Disconnected",
		},
		OnError: &parser.EventHandler{
			Description: "Error occurred",
		},
		Subprotocols: []string{"chat.v1"},
		Security: []parser.SecurityRequirement{
			{Name: "BearerAuth", Scopes: []string{}},
		},
	}

	channel, err := gen.createChannel(endpoint)
	if err != nil {
		t.Fatalf("createChannel() error = %v", err)
	}

	if channel.Summary != endpoint.Summary {
		t.Errorf("Summary = %v, want %v", channel.Summary, endpoint.Summary)
	}

	if len(channel.ConnectionParams) != 1 {
		t.Errorf("got %d connection params, want 1", len(channel.ConnectionParams))
	}

	if len(channel.Messages) != 1 {
		t.Errorf("got %d messages, want 1", len(channel.Messages))
	}

	if channel.Lifecycle == nil {
		t.Error("Lifecycle should be set")
	}

	if channel.Lifecycle.OnConnect == nil {
		t.Error("OnConnect should be set")
	}

	if channel.Lifecycle.OnDisconnect == nil {
		t.Error("OnDisconnect should be set")
	}

	if channel.Lifecycle.OnError == nil {
		t.Error("OnError should be set")
	}

	if len(channel.Subprotocols) != 1 {
		t.Errorf("got %d subprotocols, want 1", len(channel.Subprotocols))
	}

	if len(channel.Security) != 1 {
		t.Errorf("got %d security requirements, want 1", len(channel.Security))
	}
}

func TestWSConvertParameter(t *testing.T) {
	gen := NewWSSpecGenerator()

	param := parser.Parameter{
		Name:        "token",
		In:          parser.LocationQuery,
		Description: "Auth token",
		Required:    true,
		Schema: &parser.Schema{
			Type: "string",
		},
	}

	result := gen.convertParameter(param)

	if result.Name != param.Name {
		t.Errorf("Name = %v, want %v", result.Name, param.Name)
	}

	if result.In != string(param.In) {
		t.Errorf("In = %v, want %v", result.In, param.In)
	}

	if result.Required != param.Required {
		t.Errorf("Required = %v, want %v", result.Required, param.Required)
	}
}

func TestConvertWSMessage(t *testing.T) {
	gen := NewWSSpecGenerator()

	msg := parser.WSMessage{
		Type:        "chat",
		Direction:   parser.DirectionBidirectional,
		Description: "Chat message",
		Schema: &parser.Schema{
			Type: "object",
		},
		Examples:       []interface{}{"example"},
		Acknowledgment: true,
		Errors: []parser.ErrorResponse{
			{
				Code:        "ERR001",
				Description: "Error",
			},
		},
	}

	result := gen.convertWSMessage(msg)

	if result.Type != msg.Type {
		t.Errorf("Type = %v, want %v", result.Type, msg.Type)
	}

	if result.Direction != "bidirectional" {
		t.Errorf("Direction = %v, want bidirectional", result.Direction)
	}

	if !result.Acknowledgment {
		t.Error("Acknowledgment should be true")
	}

	if len(result.Errors) != 1 {
		t.Errorf("got %d errors, want 1", len(result.Errors))
	}
}

func TestWSGenerateComponents(t *testing.T) {
	gen := NewWSSpecGenerator()

	parseResult := &parser.ParseResult{
		Schemas: map[string]parser.Schema{
			"Message": {
				Type: "object",
			},
		},
		WSEndpoints: []parser.WSEndpoint{
			{
				Security: []parser.SecurityRequirement{
					{Name: "BearerAuth", Scopes: []string{}},
				},
			},
		},
	}

	err := gen.generateComponents(parseResult)
	if err != nil {
		t.Fatalf("generateComponents() error = %v", err)
	}

	if gen.spec.Components == nil {
		t.Fatal("Components should be initialized")
	}

	if len(gen.spec.Components.Schemas) != 1 {
		t.Errorf("got %d schemas, want 1", len(gen.spec.Components.Schemas))
	}

	if len(gen.spec.Components.SecuritySchemes) != 1 {
		t.Errorf("got %d security schemes, want 1", len(gen.spec.Components.SecuritySchemes))
	}
}

func TestWSExtractSecuritySchemes(t *testing.T) {
	gen := NewWSSpecGenerator()

	endpoints := []parser.WSEndpoint{
		{
			Security: []parser.SecurityRequirement{
				{Name: "BearerAuth", Scopes: []string{}},
			},
		},
		{
			Security: []parser.SecurityRequirement{
				{Name: "ApiKeyAuth", Scopes: []string{}},
			},
		},
	}

	schemes := gen.extractSecuritySchemes(endpoints)

	if len(schemes) != 2 {
		t.Errorf("got %d security schemes, want 2", len(schemes))
	}

	if _, exists := schemes["BearerAuth"]; !exists {
		t.Error("BearerAuth scheme not found")
	}

	if _, exists := schemes["ApiKeyAuth"]; !exists {
		t.Error("ApiKeyAuth scheme not found")
	}
}

func TestGenerateObjectExample(t *testing.T) {
	gen := NewWSSpecGenerator()

	schema := &parser.Schema{
		Type: "object",
		Properties: map[string]*parser.Schema{
			"name": {
				Type: "string",
			},
			"age": {
				Type: "integer",
			},
		},
	}

	example := gen.generateObjectExample(schema)

	if example == nil {
		t.Fatal("example should not be nil")
	}

	if len(example) != 2 {
		t.Errorf("got %d properties, want 2", len(example))
	}
}

func TestGenerateArrayExample(t *testing.T) {
	gen := NewWSSpecGenerator()

	schema := &parser.Schema{
		Type: "array",
		Items: &parser.Schema{
			Type: "string",
		},
	}

	example := gen.generateArrayExample(schema)

	if example == nil {
		t.Fatal("example should not be nil")
	}

	if len(example) != 1 {
		t.Errorf("got %d items, want 1", len(example))
	}
}

func TestGenerateStringExample(t *testing.T) {
	gen := NewWSSpecGenerator()

	tests := []struct {
		name   string
		schema *parser.Schema
		want   string
	}{
		{
			name: "with default",
			schema: &parser.Schema{
				Type:    "string",
				Default: "default_value",
			},
			want: "default_value",
		},
		{
			name: "with enum",
			schema: &parser.Schema{
				Type: "string",
				Enum: []interface{}{"value1", "value2"},
			},
			want: "value1",
		},
		{
			name: "date format",
			schema: &parser.Schema{
				Type:   "string",
				Format: "date",
			},
			want: "2024-01-15",
		},
		{
			name: "email format",
			schema: &parser.Schema{
				Type:   "string",
				Format: "email",
			},
			want: "user@example.com",
		},
		{
			name: "uuid format",
			schema: &parser.Schema{
				Type:   "string",
				Format: "uuid",
			},
			want: "550e8400-e29b-41d4-a716-446655440000",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := gen.generateStringExample(tt.schema)
			if got != tt.want {
				t.Errorf("generateStringExample() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGenerateNumberExample(t *testing.T) {
	gen := NewWSSpecGenerator()

	tests := []struct {
		name   string
		schema *parser.Schema
	}{
		{
			name: "with default",
			schema: &parser.Schema{
				Type:    "integer",
				Default: 10,
			},
		},
		{
			name: "with enum",
			schema: &parser.Schema{
				Type: "integer",
				Enum: []interface{}{1, 2, 3},
			},
		},
		{
			name: "with minimum",
			schema: &parser.Schema{
				Type:    "integer",
				Minimum: floatPtr(5.0),
			},
		},
		{
			name: "with maximum",
			schema: &parser.Schema{
				Type:    "number",
				Maximum: floatPtr(100.0),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			example := gen.generateNumberExample(tt.schema)
			if example == nil {
				t.Error("example should not be nil")
			}
		})
	}
}

func TestGenerateBooleanExample(t *testing.T) {
	gen := NewWSSpecGenerator()

	tests := []struct {
		name   string
		schema *parser.Schema
		want   bool
	}{
		{
			name: "with default true",
			schema: &parser.Schema{
				Type:    "boolean",
				Default: true,
			},
			want: true,
		},
		{
			name: "with default false",
			schema: &parser.Schema{
				Type:    "boolean",
				Default: false,
			},
			want: false,
		},
		{
			name: "without default",
			schema: &parser.Schema{
				Type: "boolean",
			},
			want: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := gen.generateBooleanExample(tt.schema)
			if got != tt.want {
				t.Errorf("generateBooleanExample() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGenerateMessageExamples(t *testing.T) {
	gen := NewWSSpecGenerator()

	endpoint := parser.WSEndpoint{
		Messages: []parser.WSMessage{
			{
				Type:     "message1",
				Examples: []interface{}{"existing_example"},
			},
			{
				Type: "message2",
				Schema: &parser.Schema{
					Type: "string",
				},
			},
		},
	}

	examples := gen.GenerateMessageExamples(endpoint)

	if len(examples) != 2 {
		t.Errorf("got %d message examples, want 2", len(examples))
	}

	if _, exists := examples["message1"]; !exists {
		t.Error("message1 examples not found")
	}

	if _, exists := examples["message2"]; !exists {
		t.Error("message2 examples not found")
	}
}

func TestEnrichMessagesWithExamples(t *testing.T) {
	gen := NewWSSpecGenerator()

	endpoint := &parser.WSEndpoint{
		Messages: []parser.WSMessage{
			{
				Type: "message1",
				Schema: &parser.Schema{
					Type: "string",
				},
			},
			{
				Type:     "message2",
				Examples: []interface{}{"existing"},
			},
		},
	}

	gen.EnrichMessagesWithExamples(endpoint)

	// message1 should have generated examples
	if len(endpoint.Messages[0].Examples) == 0 {
		t.Error("message1 should have generated examples")
	}

	// message2 should keep existing examples
	if len(endpoint.Messages[1].Examples) != 1 {
		t.Error("message2 should keep existing examples")
	}
}

func TestGenerateRealisticExample(t *testing.T) {
	gen := NewWSSpecGenerator()

	schema := &parser.Schema{
		Type: "string",
	}

	example := gen.GenerateRealisticExample(schema, "email")

	if example == nil {
		t.Error("example should not be nil")
	}
}

func TestUnmarshalWSJSON(t *testing.T) {
	jsonData := `{
		"version": "1.0.0",
		"info": {
			"title": "Test WS API",
			"version": "1.0.0"
		},
		"channels": {}
	}`

	spec, err := UnmarshalWSJSON([]byte(jsonData))
	if err != nil {
		t.Fatalf("UnmarshalWSJSON() error = %v", err)
	}

	if spec == nil {
		t.Fatal("UnmarshalWSJSON() returned nil")
	}

	if spec.Version != "1.0.0" {
		t.Errorf("Version = %v, want 1.0.0", spec.Version)
	}
}

func TestUnmarshalWSYAML(t *testing.T) {
	yamlData := `
version: 1.0.0
info:
  title: Test WS API
  version: 1.0.0
channels: {}
`

	spec, err := UnmarshalWSYAML([]byte(yamlData))
	if err != nil {
		t.Fatalf("UnmarshalWSYAML() error = %v", err)
	}

	if spec == nil {
		t.Fatal("UnmarshalWSYAML() returned nil")
	}

	if spec.Version != "1.0.0" {
		t.Errorf("Version = %v, want 1.0.0", spec.Version)
	}
}

func TestMarshalWS(t *testing.T) {
	spec := &WSSpec{
		Version: "1.0.0",
		Info: Info{
			Title:   "Test API",
			Version: "1.0.0",
		},
		Channels: map[string]*WSChannel{},
	}

	tests := []struct {
		name    string
		format  OutputFormat
		wantErr bool
	}{
		{
			name:    "JSON format",
			format:  FormatJSON,
			wantErr: false,
		},
		{
			name:    "YAML format",
			format:  FormatYAML,
			wantErr: false,
		},
		{
			name:    "unsupported format",
			format:  "xml",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data, err := MarshalWS(spec, OutputOptions{
				Format:      tt.format,
				PrettyPrint: true,
			})

			if (err != nil) != tt.wantErr {
				t.Errorf("MarshalWS() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr && len(data) == 0 {
				t.Error("MarshalWS() returned empty data")
			}
		})
	}
}

func TestUnmarshalWS(t *testing.T) {
	tests := []struct {
		name    string
		data    string
		format  OutputFormat
		wantErr bool
	}{
		{
			name: "valid JSON",
			data: `{
				"version": "1.0.0",
				"info": {"title": "Test", "version": "1.0.0"},
				"channels": {}
			}`,
			format:  FormatJSON,
			wantErr: false,
		},
		{
			name: "valid YAML",
			data: `
version: 1.0.0
info:
  title: Test
  version: 1.0.0
channels: {}
`,
			format:  FormatYAML,
			wantErr: false,
		},
		{
			name:    "invalid JSON",
			data:    `{invalid}`,
			format:  FormatJSON,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			spec, err := UnmarshalWS([]byte(tt.data), tt.format)

			if (err != nil) != tt.wantErr {
				t.Errorf("UnmarshalWS() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr && spec == nil {
				t.Error("UnmarshalWS() returned nil spec")
			}
		})
	}
}

func TestGenerateConnectionDocumentation(t *testing.T) {
	gen := NewWSSpecGenerator()

	endpoint := parser.WSEndpoint{
		Path:        "/ws/chat",
		Description: "Chat endpoint",
		ConnectionParams: []parser.Parameter{
			{
				Name:        "token",
				In:          parser.LocationQuery,
				Type:        "string",
				Required:    true,
				Description: "Auth token",
				Example:     "abc123",
			},
		},
		Security: []parser.SecurityRequirement{
			{Name: "BearerAuth", Scopes: []string{"read", "write"}},
		},
		Subprotocols: []string{"chat.v1"},
	}

	doc := gen.GenerateConnectionDocumentation(endpoint, "https://api.example.com")

	if doc == "" {
		t.Error("documentation should not be empty")
	}

	// Check that documentation contains expected sections
	if !strings.Contains(doc, "# WebSocket Connection") {
		t.Error("documentation should contain title")
	}

	if !strings.Contains(doc, "## Connection URL") {
		t.Error("documentation should contain connection URL section")
	}

	if !strings.Contains(doc, "## Connection Parameters") {
		t.Error("documentation should contain parameters section")
	}

	if !strings.Contains(doc, "## Authentication") {
		t.Error("documentation should contain authentication section")
	}

	if !strings.Contains(doc, "## Subprotocols") {
		t.Error("documentation should contain subprotocols section")
	}

	if !strings.Contains(doc, "## Required Headers") {
		t.Error("documentation should contain headers section")
	}
}

func TestWSConvertSchema(t *testing.T) {
	gen := NewWSSpecGenerator()

	tests := []struct {
		name   string
		schema *parser.Schema
	}{
		{
			name:   "nil schema",
			schema: nil,
		},
		{
			name: "schema with AllOf",
			schema: &parser.Schema{
				AllOf: []*parser.Schema{
					{Type: "object"},
					{Ref: "#/components/schemas/Base"},
				},
			},
		},
		{
			name: "schema with AnyOf",
			schema: &parser.Schema{
				AnyOf: []*parser.Schema{
					{Type: "string"},
					{Type: "number"},
				},
			},
		},
		{
			name: "schema with OneOf",
			schema: &parser.Schema{
				OneOf: []*parser.Schema{
					{Type: "string"},
					{Type: "integer"},
				},
			},
		},
		{
			name: "complex nested schema",
			schema: &parser.Schema{
				Type: "object",
				Properties: map[string]*parser.Schema{
					"nested": {
						Type: "object",
						Properties: map[string]*parser.Schema{
							"field": {Type: "string"},
						},
					},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := gen.convertSchema(tt.schema)
			if tt.schema == nil && result != nil {
				t.Error("expected nil result for nil schema")
			}
		})
	}
}

func TestGenerateChannels(t *testing.T) {
	gen := NewWSSpecGenerator()

	endpoints := []parser.WSEndpoint{
		{
			Path:    "/ws/chat",
			Summary: "Chat",
			Messages: []parser.WSMessage{
				{Type: "message", Direction: parser.DirectionBidirectional},
			},
		},
		{
			Path:    "/ws/notifications",
			Summary: "Notifications",
			Messages: []parser.WSMessage{
				{Type: "notification", Direction: parser.DirectionReceive},
			},
		},
	}

	err := gen.generateChannels(endpoints)
	if err != nil {
		t.Fatalf("generateChannels() error = %v", err)
	}

	if len(gen.spec.Channels) != 2 {
		t.Errorf("got %d channels, want 2", len(gen.spec.Channels))
	}
}

func TestConvertDirectionEdgeCases(t *testing.T) {
	gen := NewWSSpecGenerator()

	// Test default case
	result := gen.convertDirection(parser.MessageDirection(999))
	if result != "bidirectional" {
		t.Errorf("unexpected direction for invalid value: %s", result)
	}
}
