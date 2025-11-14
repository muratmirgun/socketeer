package generator

import (
	"encoding/json"
	"fmt"

	"github.com/muratmirgun/socketeer/internal/parser"
	"gopkg.in/yaml.v3"
)

// WSSpec represents a WebSocket API specification
type WSSpec struct {
	Version    string                `json:"version" yaml:"version"`
	Info       Info                  `json:"info" yaml:"info"`
	Servers    []Server              `json:"servers,omitempty" yaml:"servers,omitempty"`
	Channels   map[string]*WSChannel `json:"channels" yaml:"channels"`
	Components *WSComponents         `json:"components,omitempty" yaml:"components,omitempty"`
	Tags       []Tag                 `json:"tags,omitempty" yaml:"tags,omitempty"`
}

// WSChannel represents a WebSocket channel (endpoint)
type WSChannel struct {
	Summary          string                `json:"summary,omitempty" yaml:"summary,omitempty"`
	Description      string                `json:"description,omitempty" yaml:"description,omitempty"`
	Tags             []string              `json:"tags,omitempty" yaml:"tags,omitempty"`
	ConnectionParams []Parameter           `json:"connectionParams,omitempty" yaml:"connectionParams,omitempty"`
	Messages         map[string]*WSMessage `json:"messages" yaml:"messages"`
	Lifecycle        *WSLifecycle          `json:"lifecycle,omitempty" yaml:"lifecycle,omitempty"`
	Subprotocols     []string              `json:"subprotocols,omitempty" yaml:"subprotocols,omitempty"`
	Security         []map[string][]string `json:"security,omitempty" yaml:"security,omitempty"`
}

// WSMessage represents a WebSocket message definition
type WSMessage struct {
	Type           string            `json:"type" yaml:"type"`
	Direction      string            `json:"direction" yaml:"direction"`
	Description    string            `json:"description,omitempty" yaml:"description,omitempty"`
	Payload        *Schema           `json:"payload,omitempty" yaml:"payload,omitempty"`
	Examples       []interface{}     `json:"examples,omitempty" yaml:"examples,omitempty"`
	Errors         []WSErrorResponse `json:"errors,omitempty" yaml:"errors,omitempty"`
	Acknowledgment bool              `json:"acknowledgment,omitempty" yaml:"acknowledgment,omitempty"`
}

// WSLifecycle represents WebSocket lifecycle events
type WSLifecycle struct {
	OnConnect    *WSLifecycleEvent `json:"onConnect,omitempty" yaml:"onConnect,omitempty"`
	OnDisconnect *WSLifecycleEvent `json:"onDisconnect,omitempty" yaml:"onDisconnect,omitempty"`
	OnError      *WSLifecycleEvent `json:"onError,omitempty" yaml:"onError,omitempty"`
}

// WSLifecycleEvent represents a lifecycle event
type WSLifecycleEvent struct {
	Description string  `json:"description,omitempty" yaml:"description,omitempty"`
	Payload     *Schema `json:"payload,omitempty" yaml:"payload,omitempty"`
}

// WSErrorResponse represents a WebSocket error response
type WSErrorResponse struct {
	Code        string  `json:"code" yaml:"code"`
	Description string  `json:"description,omitempty" yaml:"description,omitempty"`
	Payload     *Schema `json:"payload,omitempty" yaml:"payload,omitempty"`
}

// WSComponents holds reusable WebSocket objects
type WSComponents struct {
	Schemas         map[string]*Schema         `json:"schemas,omitempty" yaml:"schemas,omitempty"`
	Messages        map[string]*WSMessage      `json:"messages,omitempty" yaml:"messages,omitempty"`
	SecuritySchemes map[string]*SecurityScheme `json:"securitySchemes,omitempty" yaml:"securitySchemes,omitempty"`
}

// MessageFlow represents a message flow sequence
type MessageFlow struct {
	Name        string            `json:"name" yaml:"name"`
	Description string            `json:"description,omitempty" yaml:"description,omitempty"`
	Steps       []MessageFlowStep `json:"steps" yaml:"steps"`
}

// MessageFlowStep represents a step in a message flow
type MessageFlowStep struct {
	Direction   string `json:"direction" yaml:"direction"`
	MessageType string `json:"messageType" yaml:"messageType"`
	Description string `json:"description,omitempty" yaml:"description,omitempty"`
}

// GenerateMessageFlows generates message flow sequences from WebSocket messages
func (g *WSSpecGenerator) GenerateMessageFlows(messages []parser.WSMessage) []MessageFlow {
	if len(messages) == 0 {
		return nil
	}

	// Group messages by direction to create logical flows
	var flows []MessageFlow

	// Create a flow for client-to-server messages
	var clientToServerSteps []MessageFlowStep
	for _, msg := range messages {
		if msg.Direction == parser.DirectionSend || msg.Direction == parser.DirectionBidirectional {
			step := MessageFlowStep{
				Direction:   "client-to-server",
				MessageType: msg.Type,
				Description: msg.Description,
			}
			clientToServerSteps = append(clientToServerSteps, step)
		}
	}

	if len(clientToServerSteps) > 0 {
		flows = append(flows, MessageFlow{
			Name:        "Client to Server Messages",
			Description: "Messages sent from client to server",
			Steps:       clientToServerSteps,
		})
	}

	// Create a flow for server-to-client messages
	var serverToClientSteps []MessageFlowStep
	for _, msg := range messages {
		if msg.Direction == parser.DirectionReceive || msg.Direction == parser.DirectionBidirectional {
			step := MessageFlowStep{
				Direction:   "server-to-client",
				MessageType: msg.Type,
				Description: msg.Description,
			}
			serverToClientSteps = append(serverToClientSteps, step)
		}
	}

	if len(serverToClientSteps) > 0 {
		flows = append(flows, MessageFlow{
			Name:        "Server to Client Messages",
			Description: "Messages sent from server to client",
			Steps:       serverToClientSteps,
		})
	}

	// Create a flow for bidirectional messages
	var bidirectionalSteps []MessageFlowStep
	for _, msg := range messages {
		if msg.Direction == parser.DirectionBidirectional {
			step := MessageFlowStep{
				Direction:   "bidirectional",
				MessageType: msg.Type,
				Description: msg.Description,
			}
			bidirectionalSteps = append(bidirectionalSteps, step)
		}
	}

	if len(bidirectionalSteps) > 0 {
		flows = append(flows, MessageFlow{
			Name:        "Bidirectional Messages",
			Description: "Messages that can be sent in both directions",
			Steps:       bidirectionalSteps,
		})
	}

	// Create acknowledgment flow if any messages have acknowledgment
	var ackSteps []MessageFlowStep
	for _, msg := range messages {
		if msg.Acknowledgment {
			step := MessageFlowStep{
				Direction:   g.convertDirection(msg.Direction),
				MessageType: msg.Type,
				Description: fmt.Sprintf("%s (requires acknowledgment)", msg.Description),
			}
			ackSteps = append(ackSteps, step)
		}
	}

	if len(ackSteps) > 0 {
		flows = append(flows, MessageFlow{
			Name:        "Messages with Acknowledgment",
			Description: "Messages that require acknowledgment responses",
			Steps:       ackSteps,
		})
	}

	return flows
}

// GenerateMessageSequence generates a message sequence diagram representation
func (g *WSSpecGenerator) GenerateMessageSequence(endpoint parser.WSEndpoint) *MessageSequence {
	sequence := &MessageSequence{
		Endpoint:    endpoint.Path,
		Description: endpoint.Description,
		Steps:       []SequenceStep{},
	}

	// Add connection step
	if endpoint.OnConnect != nil {
		sequence.Steps = append(sequence.Steps, SequenceStep{
			Type:        "lifecycle",
			Event:       "connect",
			Description: endpoint.OnConnect.Description,
		})
	}

	// Add message steps
	for _, msg := range endpoint.Messages {
		step := SequenceStep{
			Type:        "message",
			MessageType: msg.Type,
			Direction:   g.convertDirection(msg.Direction),
			Description: msg.Description,
		}

		if msg.Acknowledgment {
			step.RequiresAck = true
		}

		sequence.Steps = append(sequence.Steps, step)
	}

	// Add disconnection step
	if endpoint.OnDisconnect != nil {
		sequence.Steps = append(sequence.Steps, SequenceStep{
			Type:        "lifecycle",
			Event:       "disconnect",
			Description: endpoint.OnDisconnect.Description,
		})
	}

	// Add error handling step
	if endpoint.OnError != nil {
		sequence.Steps = append(sequence.Steps, SequenceStep{
			Type:        "lifecycle",
			Event:       "error",
			Description: endpoint.OnError.Description,
		})
	}

	return sequence
}

// MessageSequence represents a complete message sequence for an endpoint
type MessageSequence struct {
	Endpoint    string         `json:"endpoint" yaml:"endpoint"`
	Description string         `json:"description,omitempty" yaml:"description,omitempty"`
	Steps       []SequenceStep `json:"steps" yaml:"steps"`
}

// SequenceStep represents a step in a message sequence
type SequenceStep struct {
	Type        string `json:"type" yaml:"type"`                                   // "message" or "lifecycle"
	Event       string `json:"event,omitempty" yaml:"event,omitempty"`             // For lifecycle events
	MessageType string `json:"messageType,omitempty" yaml:"messageType,omitempty"` // For messages
	Direction   string `json:"direction,omitempty" yaml:"direction,omitempty"`
	Description string `json:"description,omitempty" yaml:"description,omitempty"`
	RequiresAck bool   `json:"requiresAck,omitempty" yaml:"requiresAck,omitempty"`
}

// WSSpecGenerator generates WebSocket specifications
type WSSpecGenerator struct {
	spec *WSSpec
}

// NewWSSpecGenerator creates a new WebSocket spec generator
func NewWSSpecGenerator() *WSSpecGenerator {
	return &WSSpecGenerator{
		spec: &WSSpec{
			Version:  "1.0.0",
			Channels: make(map[string]*WSChannel),
		},
	}
}

// Generate generates a WebSocket specification from parse results
func (g *WSSpecGenerator) Generate(parseResult *parser.ParseResult) (*WSSpec, error) {
	if parseResult == nil {
		return nil, fmt.Errorf("parse result is nil")
	}

	// Initialize spec
	g.spec = &WSSpec{
		Version:  "1.0.0",
		Channels: make(map[string]*WSChannel),
	}

	// Generate Info section
	g.generateInfo(parseResult.Info)

	// Generate Servers section
	g.generateServers(parseResult.Info.Servers)

	// Generate Tags section
	g.generateTags(parseResult.WSEndpoints)

	// Generate Channels section
	if err := g.generateChannels(parseResult.WSEndpoints); err != nil {
		return nil, fmt.Errorf("failed to generate channels: %w", err)
	}

	// Generate Components section
	if err := g.generateComponents(parseResult); err != nil {
		return nil, fmt.Errorf("failed to generate components: %w", err)
	}

	return g.spec, nil
}

// generateInfo generates the Info section
func (g *WSSpecGenerator) generateInfo(apiInfo parser.APIInfo) {
	info := Info{
		Title:       apiInfo.Title,
		Version:     apiInfo.Version,
		Description: apiInfo.Description,
	}

	// Add contact if provided
	if apiInfo.Contact.Name != "" || apiInfo.Contact.Email != "" || apiInfo.Contact.URL != "" {
		info.Contact = &Contact{
			Name:  apiInfo.Contact.Name,
			Email: apiInfo.Contact.Email,
			URL:   apiInfo.Contact.URL,
		}
	}

	// Add license if provided
	if apiInfo.License.Name != "" {
		info.License = &License{
			Name: apiInfo.License.Name,
			URL:  apiInfo.License.URL,
		}
	}

	g.spec.Info = info
}

// generateServers generates the Servers section
func (g *WSSpecGenerator) generateServers(servers []parser.Server) {
	if len(servers) == 0 {
		return
	}

	g.spec.Servers = make([]Server, len(servers))
	for i, srv := range servers {
		g.spec.Servers[i] = Server{
			URL:         srv.URL,
			Description: srv.Description,
		}
	}
}

// generateTags generates the Tags section
func (g *WSSpecGenerator) generateTags(endpoints []parser.WSEndpoint) {
	tagMap := make(map[string]bool)
	var tags []Tag

	for _, endpoint := range endpoints {
		for _, tag := range endpoint.Tags {
			if !tagMap[tag] {
				tagMap[tag] = true
				tags = append(tags, Tag{Name: tag})
			}
		}
	}

	if len(tags) > 0 {
		g.spec.Tags = tags
	}
}

// generateChannels generates the Channels section
func (g *WSSpecGenerator) generateChannels(endpoints []parser.WSEndpoint) error {
	for _, endpoint := range endpoints {
		channel, err := g.createChannel(endpoint)
		if err != nil {
			return fmt.Errorf("failed to create channel for %s: %w", endpoint.Path, err)
		}

		g.spec.Channels[endpoint.Path] = channel
	}

	return nil
}

// createChannel creates a WSChannel from a WSEndpoint
func (g *WSSpecGenerator) createChannel(endpoint parser.WSEndpoint) (*WSChannel, error) {
	channel := &WSChannel{
		Summary:          endpoint.Summary,
		Description:      endpoint.Description,
		Tags:             endpoint.Tags,
		ConnectionParams: []Parameter{},
		Messages:         make(map[string]*WSMessage),
		Subprotocols:     endpoint.Subprotocols,
	}

	// Add connection parameters
	for _, param := range endpoint.ConnectionParams {
		channel.ConnectionParams = append(channel.ConnectionParams, g.convertParameter(param))
	}

	// Add messages
	for _, msg := range endpoint.Messages {
		wsMsg := g.convertWSMessage(msg)
		channel.Messages[msg.Type] = wsMsg
	}

	// Add lifecycle events
	if endpoint.OnConnect != nil || endpoint.OnDisconnect != nil || endpoint.OnError != nil {
		channel.Lifecycle = &WSLifecycle{}

		if endpoint.OnConnect != nil {
			channel.Lifecycle.OnConnect = &WSLifecycleEvent{
				Description: endpoint.OnConnect.Description,
				Payload:     g.convertSchema(endpoint.OnConnect.Schema),
			}
		}

		if endpoint.OnDisconnect != nil {
			channel.Lifecycle.OnDisconnect = &WSLifecycleEvent{
				Description: endpoint.OnDisconnect.Description,
				Payload:     g.convertSchema(endpoint.OnDisconnect.Schema),
			}
		}

		if endpoint.OnError != nil {
			channel.Lifecycle.OnError = &WSLifecycleEvent{
				Description: endpoint.OnError.Description,
				Payload:     g.convertSchema(endpoint.OnError.Schema),
			}
		}
	}

	// Add security requirements
	if len(endpoint.Security) > 0 {
		channel.Security = make([]map[string][]string, len(endpoint.Security))
		for i, sec := range endpoint.Security {
			channel.Security[i] = map[string][]string{
				sec.Name: sec.Scopes,
			}
		}
	}

	return channel, nil
}

// convertParameter converts a parser.Parameter to a generator Parameter
func (g *WSSpecGenerator) convertParameter(param parser.Parameter) Parameter {
	p := Parameter{
		Name:        param.Name,
		In:          string(param.In),
		Description: param.Description,
		Required:    param.Required,
		Example:     param.Example,
	}

	if param.Schema != nil {
		p.Schema = g.convertSchema(param.Schema)
	}

	return p
}

// convertWSMessage converts a parser.WSMessage to a generator WSMessage
func (g *WSSpecGenerator) convertWSMessage(msg parser.WSMessage) *WSMessage {
	wsMsg := &WSMessage{
		Type:           msg.Type,
		Direction:      g.convertDirection(msg.Direction),
		Description:    msg.Description,
		Payload:        g.convertSchema(msg.Schema),
		Examples:       msg.Examples,
		Acknowledgment: msg.Acknowledgment,
	}

	// Convert error responses
	if len(msg.Errors) > 0 {
		wsMsg.Errors = make([]WSErrorResponse, len(msg.Errors))
		for i, err := range msg.Errors {
			wsMsg.Errors[i] = WSErrorResponse{
				Code:        err.Code,
				Description: err.Description,
				Payload:     g.convertSchema(err.Schema),
			}
		}
	}

	return wsMsg
}

// convertDirection converts a parser.MessageDirection to a string
func (g *WSSpecGenerator) convertDirection(dir parser.MessageDirection) string {
	switch dir {
	case parser.DirectionSend:
		return "send"
	case parser.DirectionReceive:
		return "receive"
	case parser.DirectionBidirectional:
		return "bidirectional"
	default:
		return "bidirectional"
	}
}

// convertSchema converts a parser.Schema to a generator Schema
func (g *WSSpecGenerator) convertSchema(schema *parser.Schema) *Schema {
	if schema == nil {
		return nil
	}

	s := &Schema{
		Type:                 schema.Type,
		Format:               schema.Format,
		Description:          schema.Description,
		Required:             schema.Required,
		Enum:                 schema.Enum,
		Example:              schema.Example,
		Default:              schema.Default,
		Minimum:              schema.Minimum,
		Maximum:              schema.Maximum,
		MinLength:            schema.MinLength,
		MaxLength:            schema.MaxLength,
		Pattern:              schema.Pattern,
		AdditionalProperties: schema.AdditionalProperties,
		Ref:                  schema.Ref,
	}

	// Convert properties
	if len(schema.Properties) > 0 {
		s.Properties = make(map[string]*Schema)
		for name, prop := range schema.Properties {
			s.Properties[name] = g.convertSchema(prop)
		}
	}

	// Convert items
	if schema.Items != nil {
		s.Items = g.convertSchema(schema.Items)
	}

	// Convert composition schemas
	if len(schema.AllOf) > 0 {
		s.AllOf = make([]*Schema, len(schema.AllOf))
		for i, sch := range schema.AllOf {
			s.AllOf[i] = g.convertSchema(sch)
		}
	}

	if len(schema.AnyOf) > 0 {
		s.AnyOf = make([]*Schema, len(schema.AnyOf))
		for i, sch := range schema.AnyOf {
			s.AnyOf[i] = g.convertSchema(sch)
		}
	}

	if len(schema.OneOf) > 0 {
		s.OneOf = make([]*Schema, len(schema.OneOf))
		for i, sch := range schema.OneOf {
			s.OneOf[i] = g.convertSchema(sch)
		}
	}

	return s
}

// generateComponents generates the Components section
func (g *WSSpecGenerator) generateComponents(parseResult *parser.ParseResult) error {
	if len(parseResult.Schemas) == 0 && len(parseResult.WSEndpoints) == 0 {
		return nil
	}

	g.spec.Components = &WSComponents{
		Schemas:         make(map[string]*Schema),
		Messages:        make(map[string]*WSMessage),
		SecuritySchemes: make(map[string]*SecurityScheme),
	}

	// Add schemas from parse result
	for name, schema := range parseResult.Schemas {
		g.spec.Components.Schemas[name] = g.convertSchema(&schema)
	}

	// Extract and add security schemes from endpoints
	securitySchemes := g.extractSecuritySchemes(parseResult.WSEndpoints)
	for name, scheme := range securitySchemes {
		g.spec.Components.SecuritySchemes[name] = scheme
	}

	return nil
}

// extractSecuritySchemes extracts unique security schemes from endpoints
func (g *WSSpecGenerator) extractSecuritySchemes(endpoints []parser.WSEndpoint) map[string]*SecurityScheme {
	schemes := make(map[string]*SecurityScheme)

	for _, endpoint := range endpoints {
		for _, sec := range endpoint.Security {
			if _, exists := schemes[sec.Name]; !exists {
				// Create a default security scheme
				schemes[sec.Name] = &SecurityScheme{
					Type:   "http",
					Scheme: "bearer",
				}
			}
		}
	}

	return schemes
}

// ConnectionDetails represents detailed connection information for a WebSocket endpoint
type ConnectionDetails struct {
	Endpoint       string                `json:"endpoint" yaml:"endpoint"`
	Description    string                `json:"description,omitempty" yaml:"description,omitempty"`
	Parameters     []ConnectionParameter `json:"parameters,omitempty" yaml:"parameters,omitempty"`
	Authentication *AuthenticationInfo   `json:"authentication,omitempty" yaml:"authentication,omitempty"`
	Subprotocols   []SubprotocolInfo     `json:"subprotocols,omitempty" yaml:"subprotocols,omitempty"`
	ConnectionURL  string                `json:"connectionUrl,omitempty" yaml:"connectionUrl,omitempty"`
	UpgradeHeaders []string              `json:"upgradeHeaders,omitempty" yaml:"upgradeHeaders,omitempty"`
}

// ConnectionParameter represents a connection parameter with detailed information
type ConnectionParameter struct {
	Name        string      `json:"name" yaml:"name"`
	In          string      `json:"in" yaml:"in"`
	Type        string      `json:"type" yaml:"type"`
	Required    bool        `json:"required" yaml:"required"`
	Description string      `json:"description,omitempty" yaml:"description,omitempty"`
	Example     interface{} `json:"example,omitempty" yaml:"example,omitempty"`
	Default     interface{} `json:"default,omitempty" yaml:"default,omitempty"`
}

// AuthenticationInfo represents authentication details
type AuthenticationInfo struct {
	Schemes     []AuthScheme `json:"schemes" yaml:"schemes"`
	Description string       `json:"description,omitempty" yaml:"description,omitempty"`
	Required    bool         `json:"required" yaml:"required"`
}

// AuthScheme represents an authentication scheme
type AuthScheme struct {
	Type        string   `json:"type" yaml:"type"`
	Name        string   `json:"name" yaml:"name"`
	Description string   `json:"description,omitempty" yaml:"description,omitempty"`
	In          string   `json:"in,omitempty" yaml:"in,omitempty"`
	Scopes      []string `json:"scopes,omitempty" yaml:"scopes,omitempty"`
}

// SubprotocolInfo represents subprotocol information
type SubprotocolInfo struct {
	Name        string `json:"name" yaml:"name"`
	Description string `json:"description,omitempty" yaml:"description,omitempty"`
	Version     string `json:"version,omitempty" yaml:"version,omitempty"`
}

// GenerateConnectionDetails generates detailed connection information for a WebSocket endpoint
func (g *WSSpecGenerator) GenerateConnectionDetails(endpoint parser.WSEndpoint, serverURL string) *ConnectionDetails {
	details := &ConnectionDetails{
		Endpoint:       endpoint.Path,
		Description:    endpoint.Description,
		Parameters:     []ConnectionParameter{},
		Subprotocols:   []SubprotocolInfo{},
		UpgradeHeaders: []string{"Upgrade", "Connection", "Sec-WebSocket-Key", "Sec-WebSocket-Version"},
	}

	// Generate connection URL
	if serverURL != "" {
		// Convert http(s) to ws(s)
		wsURL := serverURL
		if len(wsURL) > 0 {
			if wsURL[:4] == "http" {
				wsURL = "ws" + wsURL[4:]
			}
		}
		details.ConnectionURL = wsURL + endpoint.Path
	}

	// Add connection parameters
	for _, param := range endpoint.ConnectionParams {
		connParam := ConnectionParameter{
			Name:        param.Name,
			In:          string(param.In),
			Type:        param.Type,
			Required:    param.Required,
			Description: param.Description,
			Example:     param.Example,
		}

		// Extract default value from schema if available
		if param.Schema != nil && param.Schema.Default != nil {
			connParam.Default = param.Schema.Default
		}

		details.Parameters = append(details.Parameters, connParam)
	}

	// Add authentication information
	if len(endpoint.Security) > 0 {
		authInfo := &AuthenticationInfo{
			Schemes:  []AuthScheme{},
			Required: true,
		}

		for _, sec := range endpoint.Security {
			scheme := AuthScheme{
				Type:   "bearer", // Default type
				Name:   sec.Name,
				Scopes: sec.Scopes,
			}

			// Determine where the auth is provided (header, query, etc.)
			// This could be enhanced based on security scheme definitions
			scheme.In = "header"

			authInfo.Schemes = append(authInfo.Schemes, scheme)
		}

		if len(authInfo.Schemes) > 0 {
			authInfo.Description = "Authentication is required to establish a connection"
			details.Authentication = authInfo
		}
	}

	// Add subprotocol information
	for _, subproto := range endpoint.Subprotocols {
		subInfo := SubprotocolInfo{
			Name: subproto,
		}

		// Try to extract version from subprotocol name (e.g., "chat.v1" -> version "1")
		if len(subproto) > 2 && subproto[len(subproto)-2] == 'v' {
			subInfo.Version = subproto[len(subproto)-1:]
		}

		details.Subprotocols = append(details.Subprotocols, subInfo)
	}

	// Add subprotocol header if subprotocols are defined
	if len(details.Subprotocols) > 0 {
		details.UpgradeHeaders = append(details.UpgradeHeaders, "Sec-WebSocket-Protocol")
	}

	return details
}

// GenerateConnectionDocumentation generates human-readable connection documentation
func (g *WSSpecGenerator) GenerateConnectionDocumentation(endpoint parser.WSEndpoint, serverURL string) string {
	details := g.GenerateConnectionDetails(endpoint, serverURL)

	doc := fmt.Sprintf("# WebSocket Connection: %s\n\n", endpoint.Path)

	if details.Description != "" {
		doc += fmt.Sprintf("%s\n\n", details.Description)
	}

	doc += fmt.Sprintf("## Connection URL\n\n```\n%s\n```\n\n", details.ConnectionURL)

	// Document parameters
	if len(details.Parameters) > 0 {
		doc += "## Connection Parameters\n\n"
		for _, param := range details.Parameters {
			required := ""
			if param.Required {
				required = " (required)"
			}
			doc += fmt.Sprintf("- **%s** (%s, %s)%s: %s\n",
				param.Name, param.In, param.Type, required, param.Description)

			if param.Example != nil {
				doc += fmt.Sprintf("  - Example: `%v`\n", param.Example)
			}
		}
		doc += "\n"
	}

	// Document authentication
	if details.Authentication != nil {
		doc += "## Authentication\n\n"
		doc += fmt.Sprintf("%s\n\n", details.Authentication.Description)

		for _, scheme := range details.Authentication.Schemes {
			doc += fmt.Sprintf("- **%s** (%s)\n", scheme.Name, scheme.Type)
			if len(scheme.Scopes) > 0 {
				doc += fmt.Sprintf("  - Scopes: %v\n", scheme.Scopes)
			}
		}
		doc += "\n"
	}

	// Document subprotocols
	if len(details.Subprotocols) > 0 {
		doc += "## Subprotocols\n\n"
		for _, subproto := range details.Subprotocols {
			doc += fmt.Sprintf("- **%s**", subproto.Name)
			if subproto.Version != "" {
				doc += fmt.Sprintf(" (version %s)", subproto.Version)
			}
			doc += "\n"
		}
		doc += "\n"
	}

	// Document upgrade headers
	doc += "## Required Headers\n\n"
	for _, header := range details.UpgradeHeaders {
		doc += fmt.Sprintf("- %s\n", header)
	}

	return doc
}

// GenerateExamplePayload generates an example payload for a schema
func (g *WSSpecGenerator) GenerateExamplePayload(schema *parser.Schema) interface{} {
	if schema == nil {
		return nil
	}

	// If schema has an explicit example, use it
	if schema.Example != nil {
		return schema.Example
	}

	// Generate example based on type
	switch schema.Type {
	case "object":
		return g.generateObjectExample(schema)
	case "array":
		return g.generateArrayExample(schema)
	case "string":
		return g.generateStringExample(schema)
	case "integer", "number":
		return g.generateNumberExample(schema)
	case "boolean":
		return g.generateBooleanExample(schema)
	default:
		return nil
	}
}

// generateObjectExample generates an example object
func (g *WSSpecGenerator) generateObjectExample(schema *parser.Schema) map[string]interface{} {
	if schema == nil || schema.Properties == nil {
		return map[string]interface{}{}
	}

	example := make(map[string]interface{})

	for propName, propSchema := range schema.Properties {
		example[propName] = g.GenerateExamplePayload(propSchema)
	}

	return example
}

// generateArrayExample generates an example array
func (g *WSSpecGenerator) generateArrayExample(schema *parser.Schema) []interface{} {
	if schema == nil || schema.Items == nil {
		return []interface{}{}
	}

	// Generate one example item
	itemExample := g.GenerateExamplePayload(schema.Items)
	return []interface{}{itemExample}
}

// generateStringExample generates an example string
func (g *WSSpecGenerator) generateStringExample(schema *parser.Schema) string {
	// Use default if available
	if schema.Default != nil {
		if str, ok := schema.Default.(string); ok {
			return str
		}
	}

	// Use enum value if available
	if len(schema.Enum) > 0 {
		if str, ok := schema.Enum[0].(string); ok {
			return str
		}
	}

	// Generate based on format
	switch schema.Format {
	case "date":
		return "2024-01-15"
	case "date-time":
		return "2024-01-15T10:30:00Z"
	case "email":
		return "user@example.com"
	case "uri", "url":
		return "https://example.com"
	case "uuid":
		return "550e8400-e29b-41d4-a716-446655440000"
	case "ipv4":
		return "192.168.1.1"
	case "ipv6":
		return "2001:0db8:85a3:0000:0000:8a2e:0370:7334"
	default:
		// Generate based on pattern or description hints
		if schema.Pattern != "" {
			return "string_matching_pattern"
		}
		return "example_string"
	}
}

// generateNumberExample generates an example number
func (g *WSSpecGenerator) generateNumberExample(schema *parser.Schema) interface{} {
	// Use default if available
	if schema.Default != nil {
		return schema.Default
	}

	// Use enum value if available
	if len(schema.Enum) > 0 {
		return schema.Enum[0]
	}

	// Generate based on constraints
	if schema.Minimum != nil {
		if schema.Type == "integer" {
			return int(*schema.Minimum)
		}
		return *schema.Minimum
	}

	if schema.Maximum != nil {
		if schema.Type == "integer" {
			return int(*schema.Maximum)
		}
		return *schema.Maximum
	}

	// Default values
	if schema.Type == "integer" {
		return 42
	}
	return 3.14
}

// generateBooleanExample generates an example boolean
func (g *WSSpecGenerator) generateBooleanExample(schema *parser.Schema) bool {
	// Use default if available
	if schema.Default != nil {
		if b, ok := schema.Default.(bool); ok {
			return b
		}
	}

	return true
}

// GenerateMessageExamples generates examples for all messages in an endpoint
func (g *WSSpecGenerator) GenerateMessageExamples(endpoint parser.WSEndpoint) map[string][]interface{} {
	examples := make(map[string][]interface{})

	for _, msg := range endpoint.Messages {
		// If message already has examples, use them
		if len(msg.Examples) > 0 {
			examples[msg.Type] = msg.Examples
			continue
		}

		// Generate example from schema
		if msg.Schema != nil {
			example := g.GenerateExamplePayload(msg.Schema)
			if example != nil {
				examples[msg.Type] = []interface{}{example}
			}
		}
	}

	return examples
}

// EnrichMessagesWithExamples adds generated examples to messages that don't have them
func (g *WSSpecGenerator) EnrichMessagesWithExamples(endpoint *parser.WSEndpoint) {
	for i := range endpoint.Messages {
		msg := &endpoint.Messages[i]

		// Skip if message already has examples
		if len(msg.Examples) > 0 {
			continue
		}

		// Generate example from schema
		if msg.Schema != nil {
			example := g.GenerateExamplePayload(msg.Schema)
			if example != nil {
				msg.Examples = []interface{}{example}
			}
		}
	}
}

// GenerateRealisticExample generates a more realistic example based on field names and types
func (g *WSSpecGenerator) GenerateRealisticExample(schema *parser.Schema, fieldName string) interface{} {
	if schema == nil {
		return nil
	}

	// If schema has an explicit example, use it
	if schema.Example != nil {
		return schema.Example
	}

	// Generate realistic examples based on field name hints
	if schema.Type == "string" {
		return g.generateRealisticString(fieldName, schema)
	}

	// Fall back to standard example generation
	return g.GenerateExamplePayload(schema)
}

// generateRealisticString generates realistic string examples based on field name
func (g *WSSpecGenerator) generateRealisticString(fieldName string, schema *parser.Schema) string {
	// Use format if available
	if schema.Format != "" {
		return g.generateStringExample(schema)
	}

	// Generate based on common field name patterns
	fieldLower := ""
	if len(fieldName) > 0 {
		fieldLower = fieldName
	}

	switch {
	case fieldLower == "id" || fieldLower == "ID":
		return "550e8400-e29b-41d4-a716-446655440000"
	case fieldLower == "name" || fieldLower == "username":
		return "john_doe"
	case fieldLower == "email":
		return "john.doe@example.com"
	case fieldLower == "phone" || fieldLower == "phoneNumber":
		return "+1-555-0123"
	case fieldLower == "address":
		return "123 Main St, City, State 12345"
	case fieldLower == "url" || fieldLower == "website":
		return "https://example.com"
	case fieldLower == "message" || fieldLower == "text" || fieldLower == "content":
		return "This is an example message"
	case fieldLower == "status":
		if len(schema.Enum) > 0 {
			if str, ok := schema.Enum[0].(string); ok {
				return str
			}
		}
		return "active"
	case fieldLower == "type":
		if len(schema.Enum) > 0 {
			if str, ok := schema.Enum[0].(string); ok {
				return str
			}
		}
		return "default"
	case fieldLower == "timestamp" || fieldLower == "createdAt" || fieldLower == "updatedAt":
		return "2024-01-15T10:30:00Z"
	case fieldLower == "description":
		return "A detailed description of the item"
	default:
		return "example_value"
	}
}

// MarshalWS marshals the WebSocket spec to the specified format
func MarshalWS(spec *WSSpec, options OutputOptions) ([]byte, error) {
	if spec == nil {
		return nil, fmt.Errorf("spec is nil")
	}

	switch options.Format {
	case FormatJSON:
		return marshalWSJSON(spec, options)
	case FormatYAML:
		return marshalWSYAML(spec, options)
	default:
		return nil, fmt.Errorf("unsupported format: %s", options.Format)
	}
}

// marshalWSJSON marshals the WebSocket spec to JSON
func marshalWSJSON(spec *WSSpec, options OutputOptions) ([]byte, error) {
	if options.PrettyPrint {
		return json.MarshalIndent(spec, "", options.Indent)
	}
	return json.Marshal(spec)
}

// marshalWSYAML marshals the WebSocket spec to YAML
func marshalWSYAML(spec *WSSpec, options OutputOptions) ([]byte, error) {
	encoder := yaml.NewEncoder(nil)
	defer encoder.Close()

	if options.PrettyPrint {
		encoder.SetIndent(len(options.Indent))
	}

	return yaml.Marshal(spec)
}

// MarshalWSJSON marshals the WebSocket spec to JSON with default options
func MarshalWSJSON(spec *WSSpec) ([]byte, error) {
	return marshalWSJSON(spec, OutputOptions{
		Format:      FormatJSON,
		PrettyPrint: true,
		Indent:      "  ",
	})
}

// MarshalWSYAML marshals the WebSocket spec to YAML with default options
func MarshalWSYAML(spec *WSSpec) ([]byte, error) {
	return marshalWSYAML(spec, OutputOptions{
		Format:      FormatYAML,
		PrettyPrint: true,
		Indent:      "  ",
	})
}

// MarshalWSCompact marshals the WebSocket spec to JSON in compact format
func MarshalWSCompact(spec *WSSpec) ([]byte, error) {
	return marshalWSJSON(spec, OutputOptions{
		Format:      FormatJSON,
		PrettyPrint: false,
	})
}

// UnmarshalWS unmarshals data into a WebSocket spec
func UnmarshalWS(data []byte, format OutputFormat) (*WSSpec, error) {
	spec := &WSSpec{}

	switch format {
	case FormatJSON:
		if err := json.Unmarshal(data, spec); err != nil {
			return nil, fmt.Errorf("failed to unmarshal JSON: %w", err)
		}
	case FormatYAML:
		if err := yaml.Unmarshal(data, spec); err != nil {
			return nil, fmt.Errorf("failed to unmarshal YAML: %w", err)
		}
	default:
		return nil, fmt.Errorf("unsupported format: %s", format)
	}

	return spec, nil
}

// UnmarshalWSJSON unmarshals JSON data into a WebSocket spec
func UnmarshalWSJSON(data []byte) (*WSSpec, error) {
	return UnmarshalWS(data, FormatJSON)
}

// UnmarshalWSYAML unmarshals YAML data into a WebSocket spec
func UnmarshalWSYAML(data []byte) (*WSSpec, error) {
	return UnmarshalWS(data, FormatYAML)
}
