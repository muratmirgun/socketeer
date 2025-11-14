package server

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

// PlaygroundHandler handles REST playground requests
type PlaygroundHandler struct {
	client    *http.Client
	history   *RequestHistory
	validator *RequestValidator
	mu        sync.RWMutex
}

// NewPlaygroundHandler creates a new PlaygroundHandler
func NewPlaygroundHandler() *PlaygroundHandler {
	return &PlaygroundHandler{
		client: &http.Client{
			Timeout: 30 * time.Second,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				// Allow up to 10 redirects
				if len(via) >= 10 {
					return fmt.Errorf("stopped after 10 redirects")
				}
				return nil
			},
		},
		history:   NewRequestHistory(),
		validator: NewRequestValidator(),
	}
}

// PlaygroundRequest represents an incoming playground request
type PlaygroundRequest struct {
	Method  string            `json:"method" binding:"required"`
	URL     string            `json:"url" binding:"required"`
	Headers map[string]string `json:"headers"`
	Body    interface{}       `json:"body"`
	Timeout int               `json:"timeout"` // in seconds
}

// PlaygroundResponse represents the response sent back to the client
type PlaygroundResponse struct {
	Status      int                 `json:"status"`
	StatusText  string              `json:"statusText"`
	Headers     map[string][]string `json:"headers"`
	Body        interface{}         `json:"body"`
	BodyRaw     string              `json:"bodyRaw"`
	ContentType string              `json:"contentType"`
	Size        int64               `json:"size"`
	Timing      TimingInfo          `json:"timing"`
	Error       string              `json:"error,omitempty"`
}

// TimingInfo contains timing information for the request
type TimingInfo struct {
	StartTime     time.Time `json:"startTime"`
	EndTime       time.Time `json:"endTime"`
	Duration      int64     `json:"duration"` // in milliseconds
	DNSLookup     int64     `json:"dnsLookup,omitempty"`
	TCPConnection int64     `json:"tcpConnection,omitempty"`
	TLSHandshake  int64     `json:"tlsHandshake,omitempty"`
}

// HandleRESTRequest handles REST playground proxy requests
func (h *PlaygroundHandler) HandleRESTRequest(c *gin.Context) {
	var req PlaygroundRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": fmt.Sprintf("Invalid request: %v", err),
		})
		return
	}

	// Validate request
	validationResult := h.validator.ValidateRequest(&req)
	if !validationResult.Valid {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":            "Request validation failed",
			"validationErrors": validationResult.Errors,
		})
		return
	}

	// Execute the request
	response := h.executeRequest(&req)

	// Store in history
	h.history.Add(&HistoryEntry{
		ID:        generateID(),
		Timestamp: time.Now(),
		Request:   req,
		Response:  response,
	})

	// Return response
	c.JSON(http.StatusOK, response)
}

// executeRequest executes the HTTP request and returns a formatted response
func (h *PlaygroundHandler) executeRequest(req *PlaygroundRequest) *PlaygroundResponse {
	startTime := time.Now()

	// Prepare request body
	var bodyReader io.Reader
	if req.Body != nil {
		bodyBytes, err := json.Marshal(req.Body)
		if err != nil {
			return &PlaygroundResponse{
				Error: fmt.Sprintf("Failed to marshal request body: %v", err),
				Timing: TimingInfo{
					StartTime: startTime,
					EndTime:   time.Now(),
					Duration:  time.Since(startTime).Milliseconds(),
				},
			}
		}
		bodyReader = bytes.NewReader(bodyBytes)
	}

	// Create HTTP request
	httpReq, err := http.NewRequest(strings.ToUpper(req.Method), req.URL, bodyReader)
	if err != nil {
		return &PlaygroundResponse{
			Error: fmt.Sprintf("Failed to create request: %v", err),
			Timing: TimingInfo{
				StartTime: startTime,
				EndTime:   time.Now(),
				Duration:  time.Since(startTime).Milliseconds(),
			},
		}
	}

	// Set headers
	for key, value := range req.Headers {
		httpReq.Header.Set(key, value)
	}

	// Set default Content-Type if body is present and no Content-Type is set
	if req.Body != nil && httpReq.Header.Get("Content-Type") == "" {
		httpReq.Header.Set("Content-Type", "application/json")
	}

	// Set custom timeout if specified
	client := h.client
	if req.Timeout > 0 {
		client = &http.Client{
			Timeout: time.Duration(req.Timeout) * time.Second,
		}
	}

	// Execute request
	resp, err := client.Do(httpReq)
	if err != nil {
		return &PlaygroundResponse{
			Error: fmt.Sprintf("Request failed: %v", err),
			Timing: TimingInfo{
				StartTime: startTime,
				EndTime:   time.Now(),
				Duration:  time.Since(startTime).Milliseconds(),
			},
		}
	}
	defer resp.Body.Close()

	endTime := time.Now()

	// Read response body
	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return &PlaygroundResponse{
			Status:      resp.StatusCode,
			StatusText:  resp.Status,
			Headers:     resp.Header,
			ContentType: resp.Header.Get("Content-Type"),
			Error:       fmt.Sprintf("Failed to read response body: %v", err),
			Timing: TimingInfo{
				StartTime: startTime,
				EndTime:   endTime,
				Duration:  endTime.Sub(startTime).Milliseconds(),
			},
		}
	}

	endTime = time.Now()

	// Format response body
	formattedResponse := h.formatResponse(resp, bodyBytes, startTime, endTime)
	return formattedResponse
}

// formatResponse formats the HTTP response for display
func (h *PlaygroundHandler) formatResponse(resp *http.Response, bodyBytes []byte, startTime, endTime time.Time) *PlaygroundResponse {
	contentType := resp.Header.Get("Content-Type")
	bodyRaw := string(bodyBytes)
	var body interface{}

	// Parse response body based on content type
	if strings.Contains(contentType, "application/json") {
		if len(bodyBytes) > 0 {
			var jsonBody interface{}
			if err := json.Unmarshal(bodyBytes, &jsonBody); err == nil {
				body = jsonBody
				// Pretty-print JSON for display
				if prettyJSON, err := json.MarshalIndent(jsonBody, "", "  "); err == nil {
					bodyRaw = string(prettyJSON)
				}
			} else {
				// If JSON parsing fails, return as string
				body = bodyRaw
			}
		}
	} else if strings.Contains(contentType, "application/xml") || strings.Contains(contentType, "text/xml") {
		body = bodyRaw
	} else if strings.Contains(contentType, "text/") {
		body = bodyRaw
	} else {
		// For binary content, provide size info
		body = fmt.Sprintf("[Binary content: %d bytes]", len(bodyBytes))
	}

	return &PlaygroundResponse{
		Status:      resp.StatusCode,
		StatusText:  resp.Status,
		Headers:     resp.Header,
		Body:        body,
		BodyRaw:     bodyRaw,
		ContentType: contentType,
		Size:        int64(len(bodyBytes)),
		Timing: TimingInfo{
			StartTime: startTime,
			EndTime:   endTime,
			Duration:  endTime.Sub(startTime).Milliseconds(),
		},
	}
}

// generateID generates a unique ID for history entries
func generateID() string {
	return fmt.Sprintf("%d", time.Now().UnixNano())
}

// RequestHistory manages request history storage
type RequestHistory struct {
	entries []*HistoryEntry
	mu      sync.RWMutex
	maxSize int
}

// HistoryEntry represents a single history entry
type HistoryEntry struct {
	ID        string              `json:"id"`
	Timestamp time.Time           `json:"timestamp"`
	Request   PlaygroundRequest   `json:"request"`
	Response  *PlaygroundResponse `json:"response"`
}

// NewRequestHistory creates a new RequestHistory
func NewRequestHistory() *RequestHistory {
	return &RequestHistory{
		entries: make([]*HistoryEntry, 0),
		maxSize: 100, // Keep last 100 requests
	}
}

// Add adds a new entry to the history
func (h *RequestHistory) Add(entry *HistoryEntry) {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.entries = append(h.entries, entry)

	// Keep only the last maxSize entries
	if len(h.entries) > h.maxSize {
		h.entries = h.entries[len(h.entries)-h.maxSize:]
	}
}

// GetAll returns all history entries
func (h *RequestHistory) GetAll() []*HistoryEntry {
	h.mu.RLock()
	defer h.mu.RUnlock()

	// Return a copy to avoid race conditions
	result := make([]*HistoryEntry, len(h.entries))
	copy(result, h.entries)
	return result
}

// GetByID returns a specific history entry by ID
func (h *RequestHistory) GetByID(id string) *HistoryEntry {
	h.mu.RLock()
	defer h.mu.RUnlock()

	for _, entry := range h.entries {
		if entry.ID == id {
			return entry
		}
	}
	return nil
}

// Clear clears all history entries
func (h *RequestHistory) Clear() {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.entries = make([]*HistoryEntry, 0)
}

// HandleGetHistory returns all history entries
func (h *PlaygroundHandler) HandleGetHistory(c *gin.Context) {
	entries := h.history.GetAll()
	c.JSON(http.StatusOK, gin.H{
		"entries": entries,
		"count":   len(entries),
	})
}

// HandleGetHistoryEntry returns a specific history entry
func (h *PlaygroundHandler) HandleGetHistoryEntry(c *gin.Context) {
	id := c.Param("id")
	entry := h.history.GetByID(id)
	if entry == nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "History entry not found",
		})
		return
	}
	c.JSON(http.StatusOK, entry)
}

// HandleClearHistory clears all history entries
func (h *PlaygroundHandler) HandleClearHistory(c *gin.Context) {
	h.history.Clear()
	c.JSON(http.StatusOK, gin.H{
		"message": "History cleared",
	})
}

// RequestValidator validates playground requests against OpenAPI schemas
type RequestValidator struct {
	mu sync.RWMutex
}

// NewRequestValidator creates a new RequestValidator
func NewRequestValidator() *RequestValidator {
	return &RequestValidator{}
}

// ValidationResult contains validation results
type ValidationResult struct {
	Valid  bool     `json:"valid"`
	Errors []string `json:"errors,omitempty"`
}

// ValidateRequest validates a playground request
func (v *RequestValidator) ValidateRequest(req *PlaygroundRequest) *ValidationResult {
	result := &ValidationResult{
		Valid:  true,
		Errors: []string{},
	}

	// Validate HTTP method
	if err := v.validateMethod(req.Method); err != nil {
		result.Valid = false
		result.Errors = append(result.Errors, err.Error())
	}

	// Validate URL
	if err := v.validateURL(req.URL); err != nil {
		result.Valid = false
		result.Errors = append(result.Errors, err.Error())
	}

	// Validate headers
	if err := v.validateHeaders(req.Headers); err != nil {
		result.Valid = false
		result.Errors = append(result.Errors, err.Error())
	}

	// Validate body if present
	if req.Body != nil {
		if err := v.validateBody(req.Body); err != nil {
			result.Valid = false
			result.Errors = append(result.Errors, err.Error())
		}
	}

	return result
}

// validateMethod validates the HTTP method
func (v *RequestValidator) validateMethod(method string) error {
	validMethods := map[string]bool{
		"GET": true, "POST": true, "PUT": true, "PATCH": true,
		"DELETE": true, "HEAD": true, "OPTIONS": true,
	}

	if !validMethods[strings.ToUpper(method)] {
		return fmt.Errorf("invalid HTTP method: %s", method)
	}

	return nil
}

// validateURL validates the URL format
func (v *RequestValidator) validateURL(url string) error {
	if url == "" {
		return fmt.Errorf("URL is required")
	}

	if !strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://") {
		return fmt.Errorf("URL must start with http:// or https://")
	}

	return nil
}

// validateHeaders validates request headers
func (v *RequestValidator) validateHeaders(headers map[string]string) error {
	// Check for invalid header names
	for name := range headers {
		if name == "" {
			return fmt.Errorf("header name cannot be empty")
		}
		// Header names should not contain spaces or special characters
		if strings.ContainsAny(name, " \t\n\r") {
			return fmt.Errorf("invalid header name: %s", name)
		}
	}

	return nil
}

// validateBody validates the request body
func (v *RequestValidator) validateBody(body interface{}) error {
	if body == nil {
		return nil
	}

	// Check if body can be marshaled to JSON
	_, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("invalid request body: %v", err)
	}

	return nil
}

// ValidateAgainstSchema validates a request against an OpenAPI operation schema
func (v *RequestValidator) ValidateAgainstSchema(req *PlaygroundRequest, operation *Operation) *ValidationResult {
	result := &ValidationResult{
		Valid:  true,
		Errors: []string{},
	}

	if operation == nil {
		return result
	}

	// Validate required parameters
	for _, param := range operation.Parameters {
		if param.Required {
			if err := v.validateRequiredParameter(req, param); err != nil {
				result.Valid = false
				result.Errors = append(result.Errors, err.Error())
			}
		}
	}

	// Validate request body against schema
	if operation.RequestBody != nil && operation.RequestBody.Required {
		if req.Body == nil {
			result.Valid = false
			result.Errors = append(result.Errors, "request body is required")
		} else if err := v.validateBodyAgainstSchema(req.Body, operation.RequestBody); err != nil {
			result.Valid = false
			result.Errors = append(result.Errors, err.Error())
		}
	}

	return result
}

// validateRequiredParameter validates a required parameter
func (v *RequestValidator) validateRequiredParameter(req *PlaygroundRequest, param Parameter) error {
	switch param.In {
	case "header":
		if _, exists := req.Headers[param.Name]; !exists {
			return fmt.Errorf("required header '%s' is missing", param.Name)
		}
	case "query":
		// Query parameters would need to be parsed from URL
		// For now, we'll skip this validation
	case "path":
		// Path parameters would need to be extracted from URL
		// For now, we'll skip this validation
	}

	return nil
}

// validateBodyAgainstSchema validates request body against schema
func (v *RequestValidator) validateBodyAgainstSchema(body interface{}, requestBody *RequestBody) error {
	// Basic validation - check if body is valid JSON
	bodyBytes, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("invalid request body format: %v", err)
	}

	// Try to unmarshal back to verify structure
	var temp interface{}
	if err := json.Unmarshal(bodyBytes, &temp); err != nil {
		return fmt.Errorf("invalid request body structure: %v", err)
	}

	// Additional schema validation would go here
	// For now, we perform basic validation

	return nil
}

// Operation represents an OpenAPI operation (imported from generator package)
type Operation struct {
	Parameters  []Parameter  `json:"parameters,omitempty"`
	RequestBody *RequestBody `json:"requestBody,omitempty"`
}

// Parameter represents an OpenAPI parameter
type Parameter struct {
	Name     string `json:"name"`
	In       string `json:"in"`
	Required bool   `json:"required,omitempty"`
}

// RequestBody represents an OpenAPI request body
type RequestBody struct {
	Required bool `json:"required,omitempty"`
}

// WebSocket Playground Components

// WSPlaygroundHandler handles WebSocket playground requests
type WSPlaygroundHandler struct {
	upgrader          websocket.Upgrader
	connectionManager *WSConnectionManager
	messageValidator  *WSMessageValidator
	mu                sync.RWMutex
}

// NewWSPlaygroundHandler creates a new WSPlaygroundHandler
func NewWSPlaygroundHandler() *WSPlaygroundHandler {
	return &WSPlaygroundHandler{
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool {
				// Allow all origins for playground
				return true
			},
			ReadBufferSize:  1024,
			WriteBufferSize: 1024,
		},
		connectionManager: NewWSConnectionManager(),
		messageValidator:  NewWSMessageValidator(),
	}
}

// WSProxyRequest represents a WebSocket proxy connection request
type WSProxyRequest struct {
	TargetURL string            `json:"targetUrl"`
	Headers   map[string]string `json:"headers"`
	Protocols []string          `json:"protocols"`
}

// HandleWSProxy handles WebSocket proxy connections
func (h *WSPlaygroundHandler) HandleWSProxy(c *gin.Context) {
	// Parse query parameters for target URL
	targetURL := c.Query("target")
	if targetURL == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "target URL is required",
		})
		return
	}

	// Upgrade HTTP connection to WebSocket
	clientConn, err := h.upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": fmt.Sprintf("failed to upgrade connection: %v", err),
		})
		return
	}

	// Create connection to target server
	targetHeaders := http.Header{}

	// Parse additional headers from query params
	if headersParam := c.Query("headers"); headersParam != "" {
		var headers map[string]string
		if err := json.Unmarshal([]byte(headersParam), &headers); err == nil {
			for key, value := range headers {
				targetHeaders.Set(key, value)
			}
		}
	}

	// Parse protocols from query params
	var protocols []string
	if protocolsParam := c.Query("protocols"); protocolsParam != "" {
		if err := json.Unmarshal([]byte(protocolsParam), &protocols); err == nil {
			targetHeaders.Set("Sec-WebSocket-Protocol", strings.Join(protocols, ", "))
		}
	}

	// Connect to target server
	targetConn, resp, err := websocket.DefaultDialer.Dial(targetURL, targetHeaders)
	if err != nil {
		// Send error to client
		clientConn.WriteJSON(map[string]interface{}{
			"type":  "error",
			"event": "connection_failed",
			"error": fmt.Sprintf("failed to connect to target: %v", err),
			"time":  time.Now().Format(time.RFC3339),
		})
		clientConn.Close()
		return
	}
	defer targetConn.Close()

	// Register connection
	connID := h.connectionManager.Register(clientConn, targetConn, targetURL)
	defer h.connectionManager.Unregister(connID)

	// Send connection success event to client
	clientConn.WriteJSON(map[string]interface{}{
		"type":            "lifecycle",
		"event":           "connected",
		"connectionId":    connID,
		"targetUrl":       targetURL,
		"protocol":        targetConn.Subprotocol(),
		"responseHeaders": resp.Header,
		"time":            time.Now().Format(time.RFC3339),
	})

	// Start bidirectional proxy
	errChan := make(chan error, 2)

	// Client to target
	go func() {
		errChan <- h.proxyMessages(clientConn, targetConn, connID, "client-to-server")
	}()

	// Target to client
	go func() {
		errChan <- h.proxyMessages(targetConn, clientConn, connID, "server-to-client")
	}()

	// Wait for either direction to close or error
	err = <-errChan

	// Send disconnect event to client
	if clientConn != nil {
		clientConn.WriteJSON(map[string]interface{}{
			"type":         "lifecycle",
			"event":        "disconnected",
			"connectionId": connID,
			"reason":       fmt.Sprintf("%v", err),
			"time":         time.Now().Format(time.RFC3339),
		})
	}
}

// proxyMessages proxies messages from source to destination
func (h *WSPlaygroundHandler) proxyMessages(src, dst *websocket.Conn, connID, direction string) error {
	for {
		messageType, message, err := src.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				return fmt.Errorf("read error: %v", err)
			}
			return err
		}

		// Track message
		h.connectionManager.TrackMessage(connID, direction, messageType, message)

		// For client-to-server messages, validate before forwarding
		if direction == "client-to-server" {
			// Try to parse as JSON for validation
			var msgData map[string]interface{}
			if err := json.Unmarshal(message, &msgData); err == nil {
				// Check if this is a playground control message
				if msgType, ok := msgData["_playground_type"].(string); ok {
					if msgType == "validate" {
						// Validate message without sending
						validationResult := h.messageValidator.ValidateMessage(msgData)
						dst.WriteJSON(map[string]interface{}{
							"type":   "validation",
							"valid":  validationResult.Valid,
							"errors": validationResult.Errors,
							"time":   time.Now().Format(time.RFC3339),
						})
						continue
					}
				}
			}
		}

		// Forward message to destination
		if err := dst.WriteMessage(messageType, message); err != nil {
			return fmt.Errorf("write error: %v", err)
		}
	}
}

// WSConnectionManager manages active WebSocket connections
type WSConnectionManager struct {
	connections map[string]*WSConnection
	mu          sync.RWMutex
	nextID      int
}

// WSConnection represents an active WebSocket proxy connection
type WSConnection struct {
	ID               string
	ClientConn       *websocket.Conn
	TargetConn       *websocket.Conn
	TargetURL        string
	ConnectedAt      time.Time
	LastActivity     time.Time
	MessagesSent     int
	MessagesReceived int
	BytesSent        int64
	BytesReceived    int64
	Messages         []WSMessageRecord
	mu               sync.RWMutex
}

// WSMessageRecord represents a recorded WebSocket message
type WSMessageRecord struct {
	Direction string      `json:"direction"` // client-to-server, server-to-client
	Type      int         `json:"type"`      // websocket.TextMessage, websocket.BinaryMessage
	Data      interface{} `json:"data"`
	RawData   []byte      `json:"rawData,omitempty"`
	Timestamp time.Time   `json:"timestamp"`
	Size      int         `json:"size"`
}

// NewWSConnectionManager creates a new WSConnectionManager
func NewWSConnectionManager() *WSConnectionManager {
	return &WSConnectionManager{
		connections: make(map[string]*WSConnection),
		nextID:      1,
	}
}

// Register registers a new WebSocket connection
func (m *WSConnectionManager) Register(clientConn, targetConn *websocket.Conn, targetURL string) string {
	m.mu.Lock()
	defer m.mu.Unlock()

	id := fmt.Sprintf("ws-%d", m.nextID)
	m.nextID++

	conn := &WSConnection{
		ID:           id,
		ClientConn:   clientConn,
		TargetConn:   targetConn,
		TargetURL:    targetURL,
		ConnectedAt:  time.Now(),
		LastActivity: time.Now(),
		Messages:     make([]WSMessageRecord, 0),
	}

	m.connections[id] = conn
	return id
}

// Unregister removes a WebSocket connection
func (m *WSConnectionManager) Unregister(id string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	delete(m.connections, id)
}

// Get retrieves a connection by ID
func (m *WSConnectionManager) Get(id string) *WSConnection {
	m.mu.RLock()
	defer m.mu.RUnlock()

	return m.connections[id]
}

// GetAll returns all active connections
func (m *WSConnectionManager) GetAll() []*WSConnection {
	m.mu.RLock()
	defer m.mu.RUnlock()

	result := make([]*WSConnection, 0, len(m.connections))
	for _, conn := range m.connections {
		result = append(result, conn)
	}
	return result
}

// TrackMessage records a message for a connection
func (m *WSConnectionManager) TrackMessage(id, direction string, messageType int, data []byte) {
	m.mu.RLock()
	conn := m.connections[id]
	m.mu.RUnlock()

	if conn == nil {
		return
	}

	conn.mu.Lock()
	defer conn.mu.Unlock()

	conn.LastActivity = time.Now()

	// Parse message data
	var parsedData interface{}
	if messageType == websocket.TextMessage {
		// Try to parse as JSON
		var jsonData interface{}
		if err := json.Unmarshal(data, &jsonData); err == nil {
			parsedData = jsonData
		} else {
			parsedData = string(data)
		}
	} else {
		parsedData = fmt.Sprintf("[Binary: %d bytes]", len(data))
	}

	record := WSMessageRecord{
		Direction: direction,
		Type:      messageType,
		Data:      parsedData,
		RawData:   data,
		Timestamp: time.Now(),
		Size:      len(data),
	}

	conn.Messages = append(conn.Messages, record)

	// Update statistics
	if direction == "client-to-server" {
		conn.MessagesSent++
		conn.BytesSent += int64(len(data))
	} else {
		conn.MessagesReceived++
		conn.BytesReceived += int64(len(data))
	}

	// Keep only last 1000 messages
	if len(conn.Messages) > 1000 {
		conn.Messages = conn.Messages[len(conn.Messages)-1000:]
	}
}

// GetStatistics returns connection statistics
func (c *WSConnection) GetStatistics() map[string]interface{} {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return map[string]interface{}{
		"id":               c.ID,
		"targetUrl":        c.TargetURL,
		"connectedAt":      c.ConnectedAt.Format(time.RFC3339),
		"lastActivity":     c.LastActivity.Format(time.RFC3339),
		"duration":         time.Since(c.ConnectedAt).Seconds(),
		"messagesSent":     c.MessagesSent,
		"messagesReceived": c.MessagesReceived,
		"bytesSent":        c.BytesSent,
		"bytesReceived":    c.BytesReceived,
		"totalMessages":    len(c.Messages),
	}
}

// GetMessages returns recorded messages
func (c *WSConnection) GetMessages(limit int) []WSMessageRecord {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if limit <= 0 || limit > len(c.Messages) {
		limit = len(c.Messages)
	}

	// Return last N messages
	start := len(c.Messages) - limit
	if start < 0 {
		start = 0
	}

	result := make([]WSMessageRecord, limit)
	copy(result, c.Messages[start:])
	return result
}

// WSMessageValidator validates WebSocket messages against schemas
type WSMessageValidator struct {
	mu sync.RWMutex
}

// NewWSMessageValidator creates a new WSMessageValidator
func NewWSMessageValidator() *WSMessageValidator {
	return &WSMessageValidator{}
}

// WSValidationResult contains validation results for WebSocket messages
type WSValidationResult struct {
	Valid  bool     `json:"valid"`
	Errors []string `json:"errors,omitempty"`
}

// ValidateMessage validates a WebSocket message
func (v *WSMessageValidator) ValidateMessage(message map[string]interface{}) *WSValidationResult {
	result := &WSValidationResult{
		Valid:  true,
		Errors: []string{},
	}

	// Basic validation - check if message has a type field
	if _, ok := message["type"]; !ok {
		result.Valid = false
		result.Errors = append(result.Errors, "message must have a 'type' field")
	}

	// Additional validation would go here based on message schemas
	// For now, we perform basic validation

	return result
}

// ValidateAgainstSchema validates a message against a specific schema
func (v *WSMessageValidator) ValidateAgainstSchema(message map[string]interface{}, schema interface{}) *WSValidationResult {
	result := &WSValidationResult{
		Valid:  true,
		Errors: []string{},
	}

	// Schema validation would go here
	// For now, we perform basic validation

	return result
}

// HandleGetConnections returns all active WebSocket connections
func (h *WSPlaygroundHandler) HandleGetConnections(c *gin.Context) {
	connections := h.connectionManager.GetAll()

	stats := make([]map[string]interface{}, 0, len(connections))
	for _, conn := range connections {
		stats = append(stats, conn.GetStatistics())
	}

	c.JSON(http.StatusOK, gin.H{
		"connections": stats,
		"count":       len(stats),
	})
}

// HandleGetConnection returns a specific WebSocket connection
func (h *WSPlaygroundHandler) HandleGetConnection(c *gin.Context) {
	id := c.Param("id")
	conn := h.connectionManager.Get(id)

	if conn == nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "connection not found",
		})
		return
	}

	// Get message limit from query param
	limit := 100
	if limitParam := c.Query("limit"); limitParam != "" {
		fmt.Sscanf(limitParam, "%d", &limit)
	}

	c.JSON(http.StatusOK, gin.H{
		"statistics": conn.GetStatistics(),
		"messages":   conn.GetMessages(limit),
	})
}

// HandleCloseConnection closes a specific WebSocket connection
func (h *WSPlaygroundHandler) HandleCloseConnection(c *gin.Context) {
	id := c.Param("id")
	conn := h.connectionManager.Get(id)

	if conn == nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "connection not found",
		})
		return
	}

	// Close both connections
	if conn.ClientConn != nil {
		conn.ClientConn.Close()
	}
	if conn.TargetConn != nil {
		conn.TargetConn.Close()
	}

	h.connectionManager.Unregister(id)

	c.JSON(http.StatusOK, gin.H{
		"message": "connection closed",
	})
}
