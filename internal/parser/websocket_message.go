package parser

import (
	"fmt"
	"strings"
)

// MessageParser handles WebSocket message annotation parsing
type MessageParser struct {
	typeResolver TypeResolver
}

// NewMessageParser creates a new message parser
func NewMessageParser(resolver TypeResolver) *MessageParser {
	return &MessageParser{
		typeResolver: resolver,
	}
}

// MessageGroup represents a group of related messages (send/receive pairs)
type MessageGroup struct {
	Type        string
	Description string
	Send        *WSMessage
	Receive     *WSMessage
}

// ParseMessages parses message annotations and groups them by type
// This supports both individual messages and grouped send/receive patterns
func (p *MessageParser) ParseMessages(annotations []Annotation) ([]WSMessage, error) {
	groups := make(map[string]*MessageGroup)
	var currentType string
	var currentMessage *WSMessage
	var errors []error

	for _, ann := range annotations {
		switch ann.Type {
		case AnnotationMessage:
			// Save previous message if exists
			if currentMessage != nil && currentType != "" {
				p.addMessageToGroup(groups, currentType, currentMessage)
			}

			// Start new message
			currentType = ann.Value
			if currentType == "" {
				errors = append(errors, fmt.Errorf("message type cannot be empty"))
				continue
			}

			// Initialize group if needed
			if groups[currentType] == nil {
				groups[currentType] = &MessageGroup{
					Type: currentType,
				}
			}

			// Create new message with bidirectional as default
			currentMessage = &WSMessage{
				Type:      currentType,
				Direction: DirectionBidirectional,
				Examples:  []interface{}{},
				Errors:    []ErrorResponse{},
			}

		case AnnotationSend:
			if currentMessage != nil {
				currentMessage.Direction = DirectionSend
			} else if currentType != "" {
				// Start a new send message
				currentMessage = &WSMessage{
					Type:      currentType,
					Direction: DirectionSend,
					Examples:  []interface{}{},
					Errors:    []ErrorResponse{},
				}
			}

		case AnnotationReceive:
			// Save previous message if it was a send
			if currentMessage != nil && currentMessage.Direction == DirectionSend {
				p.addMessageToGroup(groups, currentType, currentMessage)
			}

			// Start a new receive message
			if currentType != "" {
				currentMessage = &WSMessage{
					Type:      currentType,
					Direction: DirectionReceive,
					Examples:  []interface{}{},
					Errors:    []ErrorResponse{},
				}
			}

		case AnnotationBidirectional:
			if currentMessage != nil {
				currentMessage.Direction = DirectionBidirectional
			}

		case AnnotationDescription:
			if currentMessage != nil {
				currentMessage.Description = ann.Value
			} else if currentType != "" && groups[currentType] != nil {
				groups[currentType].Description = ann.Value
			}

		case AnnotationPayload:
			if currentMessage != nil {
				schema, err := p.parsePayloadSchema(ann.Value)
				if err != nil {
					errors = append(errors, fmt.Errorf("failed to parse payload for message %s: %w", currentType, err))
					continue
				}
				currentMessage.Schema = schema
			}

		case AnnotationError:
			if currentMessage != nil {
				errResp := p.parseErrorResponse(ann)
				currentMessage.Errors = append(currentMessage.Errors, errResp)
			}
		}
	}

	// Add last message if exists
	if currentMessage != nil && currentType != "" {
		p.addMessageToGroup(groups, currentType, currentMessage)
	}

	// Convert groups to flat message list
	messages := p.flattenMessageGroups(groups)

	if len(errors) > 0 {
		return messages, fmt.Errorf("multiple parsing errors: %v", errors)
	}

	return messages, nil
}

// addMessageToGroup adds a message to the appropriate group based on direction
func (p *MessageParser) addMessageToGroup(groups map[string]*MessageGroup, messageType string, msg *WSMessage) {
	if groups[messageType] == nil {
		groups[messageType] = &MessageGroup{
			Type: messageType,
		}
	}

	group := groups[messageType]

	switch msg.Direction {
	case DirectionSend:
		group.Send = msg
	case DirectionReceive:
		group.Receive = msg
	case DirectionBidirectional:
		// For bidirectional, create both send and receive
		sendMsg := *msg
		sendMsg.Direction = DirectionSend
		group.Send = &sendMsg

		recvMsg := *msg
		recvMsg.Direction = DirectionReceive
		group.Receive = &recvMsg
	}
}

// flattenMessageGroups converts message groups to a flat list
func (p *MessageParser) flattenMessageGroups(groups map[string]*MessageGroup) []WSMessage {
	var messages []WSMessage

	for _, group := range groups {
		if group.Send != nil {
			messages = append(messages, *group.Send)
		}
		if group.Receive != nil {
			messages = append(messages, *group.Receive)
		}
	}

	return messages
}

// parsePayloadSchema parses a payload schema from a type reference or inline schema
func (p *MessageParser) parsePayloadSchema(value string) (*Schema, error) {
	if value == "" {
		return nil, fmt.Errorf("empty payload schema")
	}

	// Trim whitespace
	value = strings.TrimSpace(value)

	// Check if it's an inline JSON schema
	if strings.HasPrefix(value, "{") || strings.HasPrefix(value, "[") {
		// For inline schemas, we'll store them as-is for now
		// The actual parsing will be done by the type resolver
		return &Schema{
			Description: value,
		}, nil
	}

	// Otherwise, treat as a type reference
	schema := &Schema{
		Ref: value,
	}

	return schema, nil
}

// parseErrorResponse parses an error response annotation
func (p *MessageParser) parseErrorResponse(ann Annotation) ErrorResponse {
	errResp := ErrorResponse{}

	if code, ok := ann.Fields["code"]; ok {
		errResp.Code = code
	} else if ann.Value != "" {
		// If no explicit code field, use value as code
		errResp.Code = ann.Value
	}

	if desc, ok := ann.Fields["description"]; ok {
		errResp.Description = desc
	}

	if schemaRef, ok := ann.Fields["schema"]; ok {
		schema := &Schema{
			Ref: schemaRef,
		}
		errResp.Schema = schema
	}

	return errResp
}

// ParseMessageAcknowledgment parses message acknowledgment patterns
func (p *MessageParser) ParseMessageAcknowledgment(ann Annotation) (bool, error) {
	// Check if acknowledgment is required
	if ack, ok := ann.Fields["acknowledgment"]; ok {
		return ack == "true" || ack == "required", nil
	}

	// Default to false
	return false, nil
}

// ValidateMessage validates a WebSocket message
func ValidateMessage(msg *WSMessage) error {
	if msg == nil {
		return fmt.Errorf("message is nil")
	}

	if msg.Type == "" {
		return fmt.Errorf("message type cannot be empty")
	}

	// Validate direction
	switch msg.Direction {
	case DirectionSend, DirectionReceive, DirectionBidirectional:
		// Valid directions
	default:
		return fmt.Errorf("invalid message direction: %d", msg.Direction)
	}

	return nil
}

// GroupMessagesByType groups messages by their type for better organization
func GroupMessagesByType(messages []WSMessage) map[string][]WSMessage {
	groups := make(map[string][]WSMessage)

	for _, msg := range messages {
		groups[msg.Type] = append(groups[msg.Type], msg)
	}

	return groups
}

// GetMessagePairs returns send/receive pairs for bidirectional communication
func GetMessagePairs(messages []WSMessage) []MessageGroup {
	groups := make(map[string]*MessageGroup)

	for _, msg := range messages {
		if groups[msg.Type] == nil {
			groups[msg.Type] = &MessageGroup{
				Type:        msg.Type,
				Description: msg.Description,
			}
		}

		group := groups[msg.Type]

		switch msg.Direction {
		case DirectionSend:
			group.Send = &msg
		case DirectionReceive:
			group.Receive = &msg
		case DirectionBidirectional:
			// Create both send and receive
			sendMsg := msg
			sendMsg.Direction = DirectionSend
			group.Send = &sendMsg

			recvMsg := msg
			recvMsg.Direction = DirectionReceive
			group.Receive = &recvMsg
		}
	}

	// Convert map to slice
	var pairs []MessageGroup
	for _, group := range groups {
		pairs = append(pairs, *group)
	}

	return pairs
}
