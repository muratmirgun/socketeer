package server

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

func init() {
	gin.SetMode(gin.TestMode)
}

func TestNewPlaygroundHandler(t *testing.T) {
	handler := NewPlaygroundHandler()
	if handler == nil {
		t.Fatal("NewPlaygroundHandler() returned nil")
	}
	if handler.client == nil {
		t.Error("HTTP client not initialized")
	}
	if handler.history == nil {
		t.Error("Request history not initialized")
	}
}

func TestHandleRESTRequest_ValidRequest(t *testing.T) {
	// Create a test server to proxy to
	testServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"message": "success"})
	}))
	defer testServer.Close()

	handler := NewPlaygroundHandler()
	router := gin.New()
	router.POST("/playground/rest", handler.HandleRESTRequest)

	reqBody := PlaygroundRequest{
		Method: "GET",
		URL:    testServer.URL,
		Headers: map[string]string{
			"User-Agent": "Socketeer-Test",
		},
	}

	body, _ := json.Marshal(reqBody)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/playground/rest", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var response PlaygroundResponse
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to parse response: %v", err)
	}

	if response.Status != http.StatusOK {
		t.Errorf("Expected response status 200, got %d", response.Status)
	}

	if response.Error != "" {
		t.Errorf("Expected no error, got: %s", response.Error)
	}

	if response.Timing.Duration <= 0 {
		t.Error("Expected positive duration")
	}
}

func TestHandleRESTRequest_InvalidMethod(t *testing.T) {
	handler := NewPlaygroundHandler()
	router := gin.New()
	router.POST("/playground/rest", handler.HandleRESTRequest)

	reqBody := PlaygroundRequest{
		Method: "INVALID",
		URL:    "http://example.com",
	}

	body, _ := json.Marshal(reqBody)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/playground/rest", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}
}

func TestHandleRESTRequest_InvalidURL(t *testing.T) {
	handler := NewPlaygroundHandler()
	router := gin.New()
	router.POST("/playground/rest", handler.HandleRESTRequest)

	reqBody := PlaygroundRequest{
		Method: "GET",
		URL:    "not-a-url",
	}

	body, _ := json.Marshal(reqBody)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/playground/rest", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}
}

func TestHandleRESTRequest_WithBody(t *testing.T) {
	// Create a test server that echoes the request body
	testServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]interface{}
		json.NewDecoder(r.Body).Decode(&body)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(body)
	}))
	defer testServer.Close()

	handler := NewPlaygroundHandler()
	router := gin.New()
	router.POST("/playground/rest", handler.HandleRESTRequest)

	reqBody := PlaygroundRequest{
		Method: "POST",
		URL:    testServer.URL,
		Body: map[string]interface{}{
			"test": "data",
		},
	}

	body, _ := json.Marshal(reqBody)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/playground/rest", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var response PlaygroundResponse
	json.Unmarshal(w.Body.Bytes(), &response)

	if response.Status != http.StatusOK {
		t.Errorf("Expected response status 200, got %d", response.Status)
	}
}

func TestHandleRESTRequest_CustomTimeout(t *testing.T) {
	// Create a slow test server
	testServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(2 * time.Second)
		w.WriteHeader(http.StatusOK)
	}))
	defer testServer.Close()

	handler := NewPlaygroundHandler()
	router := gin.New()
	router.POST("/playground/rest", handler.HandleRESTRequest)

	reqBody := PlaygroundRequest{
		Method:  "GET",
		URL:     testServer.URL,
		Timeout: 1, // 1 second timeout
	}

	body, _ := json.Marshal(reqBody)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/playground/rest", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var response PlaygroundResponse
	json.Unmarshal(w.Body.Bytes(), &response)

	if response.Error == "" {
		t.Error("Expected timeout error")
	}
}

func TestRequestHistory_Add(t *testing.T) {
	history := NewRequestHistory()

	entry := &HistoryEntry{
		ID:        "test-1",
		Timestamp: time.Now(),
		Request: PlaygroundRequest{
			Method: "GET",
			URL:    "http://example.com",
		},
		Response: &PlaygroundResponse{
			Status: 200,
		},
	}

	history.Add(entry)

	entries := history.GetAll()
	if len(entries) != 1 {
		t.Errorf("Expected 1 entry, got %d", len(entries))
	}

	if entries[0].ID != "test-1" {
		t.Errorf("Expected ID 'test-1', got '%s'", entries[0].ID)
	}
}

func TestRequestHistory_MaxSize(t *testing.T) {
	history := NewRequestHistory()
	history.maxSize = 5

	// Add more entries than maxSize
	for i := 0; i < 10; i++ {
		entry := &HistoryEntry{
			ID:        string(rune(i)),
			Timestamp: time.Now(),
		}
		history.Add(entry)
	}

	entries := history.GetAll()
	if len(entries) != 5 {
		t.Errorf("Expected 5 entries (maxSize), got %d", len(entries))
	}
}

func TestRequestHistory_GetByID(t *testing.T) {
	history := NewRequestHistory()

	entry := &HistoryEntry{
		ID:        "test-123",
		Timestamp: time.Now(),
	}
	history.Add(entry)

	found := history.GetByID("test-123")
	if found == nil {
		t.Error("Expected to find entry")
	}
	if found.ID != "test-123" {
		t.Errorf("Expected ID 'test-123', got '%s'", found.ID)
	}

	notFound := history.GetByID("nonexistent")
	if notFound != nil {
		t.Error("Expected nil for nonexistent ID")
	}
}

func TestRequestHistory_Clear(t *testing.T) {
	history := NewRequestHistory()

	// Add some entries
	for i := 0; i < 5; i++ {
		entry := &HistoryEntry{
			ID:        string(rune(i)),
			Timestamp: time.Now(),
		}
		history.Add(entry)
	}

	history.Clear()

	entries := history.GetAll()
	if len(entries) != 0 {
		t.Errorf("Expected 0 entries after clear, got %d", len(entries))
	}
}

func TestHandleGetHistory(t *testing.T) {
	handler := NewPlaygroundHandler()
	router := gin.New()
	router.GET("/playground/history", handler.HandleGetHistory)

	// Add some test entries
	handler.history.Add(&HistoryEntry{
		ID:        "test-1",
		Timestamp: time.Now(),
	})

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/playground/history", nil)

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)

	if response["count"].(float64) != 1 {
		t.Errorf("Expected count 1, got %v", response["count"])
	}
}

func TestHandleGetHistoryEntry(t *testing.T) {
	handler := NewPlaygroundHandler()
	router := gin.New()
	router.GET("/playground/history/:id", handler.HandleGetHistoryEntry)

	// Add a test entry
	handler.history.Add(&HistoryEntry{
		ID:        "test-123",
		Timestamp: time.Now(),
	})

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/playground/history/test-123", nil)

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var entry HistoryEntry
	json.Unmarshal(w.Body.Bytes(), &entry)

	if entry.ID != "test-123" {
		t.Errorf("Expected ID 'test-123', got '%s'", entry.ID)
	}
}

func TestHandleGetHistoryEntry_NotFound(t *testing.T) {
	handler := NewPlaygroundHandler()
	router := gin.New()
	router.GET("/playground/history/:id", handler.HandleGetHistoryEntry)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/playground/history/nonexistent", nil)

	router.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("Expected status 404, got %d", w.Code)
	}
}

func TestHandleClearHistory(t *testing.T) {
	handler := NewPlaygroundHandler()
	router := gin.New()
	router.DELETE("/playground/history", handler.HandleClearHistory)

	// Add some test entries
	handler.history.Add(&HistoryEntry{ID: "test-1"})
	handler.history.Add(&HistoryEntry{ID: "test-2"})

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodDelete, "/playground/history", nil)

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	// Verify history is cleared
	entries := handler.history.GetAll()
	if len(entries) != 0 {
		t.Errorf("Expected 0 entries after clear, got %d", len(entries))
	}
}

func TestRequestValidator_ValidateRequest(t *testing.T) {
	validator := NewRequestValidator()

	tests := []struct {
		name      string
		request   *PlaygroundRequest
		wantValid bool
		wantError string
	}{
		{
			name: "valid request",
			request: &PlaygroundRequest{
				Method: "GET",
				URL:    "http://example.com",
			},
			wantValid: true,
		},
		{
			name: "invalid method",
			request: &PlaygroundRequest{
				Method: "INVALID",
				URL:    "http://example.com",
			},
			wantValid: false,
			wantError: "invalid HTTP method",
		},
		{
			name: "missing URL",
			request: &PlaygroundRequest{
				Method: "GET",
				URL:    "",
			},
			wantValid: false,
			wantError: "URL is required",
		},
		{
			name: "invalid URL scheme",
			request: &PlaygroundRequest{
				Method: "GET",
				URL:    "ftp://example.com",
			},
			wantValid: false,
			wantError: "URL must start with http",
		},
		{
			name: "invalid header name",
			request: &PlaygroundRequest{
				Method: "GET",
				URL:    "http://example.com",
				Headers: map[string]string{
					"Invalid Header": "value",
				},
			},
			wantValid: false,
			wantError: "invalid header name",
		},
		{
			name: "valid request with body",
			request: &PlaygroundRequest{
				Method: "POST",
				URL:    "http://example.com",
				Body: map[string]interface{}{
					"key": "value",
				},
			},
			wantValid: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := validator.ValidateRequest(tt.request)

			if result.Valid != tt.wantValid {
				t.Errorf("ValidateRequest() valid = %v, want %v", result.Valid, tt.wantValid)
			}

			if !tt.wantValid && tt.wantError != "" {
				found := false
				for _, err := range result.Errors {
					if strings.Contains(err, tt.wantError) {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("Expected error containing '%s', got errors: %v", tt.wantError, result.Errors)
				}
			}
		})
	}
}

func TestRequestValidator_ValidateMethod(t *testing.T) {
	validator := NewRequestValidator()

	tests := []struct {
		name      string
		method    string
		wantError bool
	}{
		{"GET", "GET", false},
		{"POST", "POST", false},
		{"PUT", "PUT", false},
		{"PATCH", "PATCH", false},
		{"DELETE", "DELETE", false},
		{"HEAD", "HEAD", false},
		{"OPTIONS", "OPTIONS", false},
		{"lowercase get", "get", false},
		{"invalid method", "INVALID", true},
		{"empty method", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validator.validateMethod(tt.method)
			if (err != nil) != tt.wantError {
				t.Errorf("validateMethod() error = %v, wantError %v", err, tt.wantError)
			}
		})
	}
}

func TestRequestValidator_ValidateURL(t *testing.T) {
	validator := NewRequestValidator()

	tests := []struct {
		name      string
		url       string
		wantError bool
	}{
		{"valid http", "http://example.com", false},
		{"valid https", "https://example.com", false},
		{"valid with path", "https://example.com/api/users", false},
		{"invalid scheme", "ftp://example.com", true},
		{"no scheme", "example.com", true},
		{"empty", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validator.validateURL(tt.url)
			if (err != nil) != tt.wantError {
				t.Errorf("validateURL() error = %v, wantError %v", err, tt.wantError)
			}
		})
	}
}

func TestRequestValidator_ValidateHeaders(t *testing.T) {
	validator := NewRequestValidator()

	tests := []struct {
		name      string
		headers   map[string]string
		wantError bool
	}{
		{
			name: "valid headers",
			headers: map[string]string{
				"Content-Type":  "application/json",
				"Authorization": "Bearer token",
			},
			wantError: false,
		},
		{
			name: "empty header name",
			headers: map[string]string{
				"": "value",
			},
			wantError: true,
		},
		{
			name: "header with space",
			headers: map[string]string{
				"Invalid Header": "value",
			},
			wantError: true,
		},
		{
			name:      "nil headers",
			headers:   nil,
			wantError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validator.validateHeaders(tt.headers)
			if (err != nil) != tt.wantError {
				t.Errorf("validateHeaders() error = %v, wantError %v", err, tt.wantError)
			}
		})
	}
}

func TestRequestValidator_ValidateBody(t *testing.T) {
	validator := NewRequestValidator()

	tests := []struct {
		name      string
		body      interface{}
		wantError bool
	}{
		{
			name: "valid JSON object",
			body: map[string]interface{}{
				"key": "value",
			},
			wantError: false,
		},
		{
			name:      "valid JSON array",
			body:      []interface{}{"item1", "item2"},
			wantError: false,
		},
		{
			name:      "nil body",
			body:      nil,
			wantError: false,
		},
		{
			name:      "valid string",
			body:      "test",
			wantError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validator.validateBody(tt.body)
			if (err != nil) != tt.wantError {
				t.Errorf("validateBody() error = %v, wantError %v", err, tt.wantError)
			}
		})
	}
}

func TestRequestValidator_ValidateAgainstSchema(t *testing.T) {
	validator := NewRequestValidator()

	tests := []struct {
		name      string
		request   *PlaygroundRequest
		operation *Operation
		wantValid bool
	}{
		{
			name: "no operation",
			request: &PlaygroundRequest{
				Method: "GET",
				URL:    "http://example.com",
			},
			operation: nil,
			wantValid: true,
		},
		{
			name: "required header present",
			request: &PlaygroundRequest{
				Method: "GET",
				URL:    "http://example.com",
				Headers: map[string]string{
					"Authorization": "Bearer token",
				},
			},
			operation: &Operation{
				Parameters: []Parameter{
					{
						Name:     "Authorization",
						In:       "header",
						Required: true,
					},
				},
			},
			wantValid: true,
		},
		{
			name: "required header missing",
			request: &PlaygroundRequest{
				Method: "GET",
				URL:    "http://example.com",
			},
			operation: &Operation{
				Parameters: []Parameter{
					{
						Name:     "Authorization",
						In:       "header",
						Required: true,
					},
				},
			},
			wantValid: false,
		},
		{
			name: "required body present",
			request: &PlaygroundRequest{
				Method: "POST",
				URL:    "http://example.com",
				Body: map[string]interface{}{
					"data": "value",
				},
			},
			operation: &Operation{
				RequestBody: &RequestBody{
					Required: true,
				},
			},
			wantValid: true,
		},
		{
			name: "required body missing",
			request: &PlaygroundRequest{
				Method: "POST",
				URL:    "http://example.com",
			},
			operation: &Operation{
				RequestBody: &RequestBody{
					Required: true,
				},
			},
			wantValid: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := validator.ValidateAgainstSchema(tt.request, tt.operation)

			if result.Valid != tt.wantValid {
				t.Errorf("ValidateAgainstSchema() valid = %v, want %v, errors: %v",
					result.Valid, tt.wantValid, result.Errors)
			}
		})
	}
}

func TestHandleRESTRequest_WithValidation(t *testing.T) {
	// Create a test server to proxy to
	testServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"message": "success"})
	}))
	defer testServer.Close()

	handler := NewPlaygroundHandler()
	router := gin.New()
	router.POST("/playground/rest", handler.HandleRESTRequest)

	tests := []struct {
		name           string
		request        PlaygroundRequest
		expectedStatus int
		checkError     bool
	}{
		{
			name: "valid request",
			request: PlaygroundRequest{
				Method: "GET",
				URL:    testServer.URL,
			},
			expectedStatus: http.StatusOK,
			checkError:     false,
		},
		{
			name: "invalid method",
			request: PlaygroundRequest{
				Method: "INVALID",
				URL:    testServer.URL,
			},
			expectedStatus: http.StatusBadRequest,
			checkError:     true,
		},
		{
			name: "invalid URL",
			request: PlaygroundRequest{
				Method: "GET",
				URL:    "not-a-url",
			},
			expectedStatus: http.StatusBadRequest,
			checkError:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body, _ := json.Marshal(tt.request)
			w := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPost, "/playground/rest", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")

			router.ServeHTTP(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, w.Code)
			}

			if tt.checkError {
				var response map[string]interface{}
				json.Unmarshal(w.Body.Bytes(), &response)
				if response["error"] == nil {
					t.Error("Expected error in response")
				}
			}
		})
	}
}

func TestFormatResponse_JSON(t *testing.T) {
	handler := NewPlaygroundHandler()

	// Create a mock response
	jsonData := map[string]interface{}{
		"message": "success",
		"data": map[string]interface{}{
			"id":   123,
			"name": "test",
		},
	}
	bodyBytes, _ := json.Marshal(jsonData)

	resp := &http.Response{
		StatusCode: 200,
		Status:     "200 OK",
		Header: http.Header{
			"Content-Type": []string{"application/json"},
		},
	}

	startTime := time.Now()
	endTime := startTime.Add(100 * time.Millisecond)

	result := handler.formatResponse(resp, bodyBytes, startTime, endTime)

	if result.Status != 200 {
		t.Errorf("Expected status 200, got %d", result.Status)
	}

	if result.ContentType != "application/json" {
		t.Errorf("Expected content type application/json, got %s", result.ContentType)
	}

	if result.Size != int64(len(bodyBytes)) {
		t.Errorf("Expected size %d, got %d", len(bodyBytes), result.Size)
	}

	if result.Body == nil {
		t.Error("Expected body to be parsed")
	}

	// Check that bodyRaw is pretty-printed
	if !strings.Contains(result.BodyRaw, "\n") {
		t.Error("Expected bodyRaw to be pretty-printed JSON")
	}
}

func TestFormatResponse_Text(t *testing.T) {
	handler := NewPlaygroundHandler()

	bodyBytes := []byte("Plain text response")

	resp := &http.Response{
		StatusCode: 200,
		Status:     "200 OK",
		Header: http.Header{
			"Content-Type": []string{"text/plain"},
		},
	}

	startTime := time.Now()
	endTime := startTime.Add(50 * time.Millisecond)

	result := handler.formatResponse(resp, bodyBytes, startTime, endTime)

	if result.ContentType != "text/plain" {
		t.Errorf("Expected content type text/plain, got %s", result.ContentType)
	}

	if result.Body != "Plain text response" {
		t.Errorf("Expected body to be plain text, got %v", result.Body)
	}

	if result.BodyRaw != "Plain text response" {
		t.Errorf("Expected bodyRaw to be plain text, got %s", result.BodyRaw)
	}
}

func TestFormatResponse_Binary(t *testing.T) {
	handler := NewPlaygroundHandler()

	bodyBytes := []byte{0x89, 0x50, 0x4E, 0x47} // PNG header

	resp := &http.Response{
		StatusCode: 200,
		Status:     "200 OK",
		Header: http.Header{
			"Content-Type": []string{"image/png"},
		},
	}

	startTime := time.Now()
	endTime := startTime.Add(50 * time.Millisecond)

	result := handler.formatResponse(resp, bodyBytes, startTime, endTime)

	if result.ContentType != "image/png" {
		t.Errorf("Expected content type image/png, got %s", result.ContentType)
	}

	bodyStr, ok := result.Body.(string)
	if !ok {
		t.Error("Expected body to be a string for binary content")
	}

	if !strings.Contains(bodyStr, "Binary content") {
		t.Errorf("Expected binary content message, got %s", bodyStr)
	}

	if result.Size != 4 {
		t.Errorf("Expected size 4, got %d", result.Size)
	}
}

func TestFormatResponse_InvalidJSON(t *testing.T) {
	handler := NewPlaygroundHandler()

	bodyBytes := []byte("{invalid json}")

	resp := &http.Response{
		StatusCode: 200,
		Status:     "200 OK",
		Header: http.Header{
			"Content-Type": []string{"application/json"},
		},
	}

	startTime := time.Now()
	endTime := startTime.Add(50 * time.Millisecond)

	result := handler.formatResponse(resp, bodyBytes, startTime, endTime)

	// Should fall back to string representation
	if result.Body != "{invalid json}" {
		t.Errorf("Expected body to be raw string, got %v", result.Body)
	}
}

func TestFormatResponse_EmptyBody(t *testing.T) {
	handler := NewPlaygroundHandler()

	bodyBytes := []byte{}

	resp := &http.Response{
		StatusCode: 204,
		Status:     "204 No Content",
		Header:     http.Header{},
	}

	startTime := time.Now()
	endTime := startTime.Add(50 * time.Millisecond)

	result := handler.formatResponse(resp, bodyBytes, startTime, endTime)

	if result.Status != 204 {
		t.Errorf("Expected status 204, got %d", result.Status)
	}

	if result.Size != 0 {
		t.Errorf("Expected size 0, got %d", result.Size)
	}
}

func TestFormatResponse_Headers(t *testing.T) {
	handler := NewPlaygroundHandler()

	bodyBytes := []byte("test")

	resp := &http.Response{
		StatusCode: 200,
		Status:     "200 OK",
		Header: http.Header{
			"Content-Type":    []string{"text/plain"},
			"Cache-Control":   []string{"no-cache"},
			"X-Custom-Header": []string{"value1", "value2"},
		},
	}

	startTime := time.Now()
	endTime := startTime.Add(50 * time.Millisecond)

	result := handler.formatResponse(resp, bodyBytes, startTime, endTime)

	if len(result.Headers) != 3 {
		t.Errorf("Expected 3 headers, got %d", len(result.Headers))
	}

	if result.Headers["Content-Type"][0] != "text/plain" {
		t.Error("Content-Type header not preserved")
	}

	if len(result.Headers["X-Custom-Header"]) != 2 {
		t.Error("Multi-value header not preserved")
	}
}

func TestFormatResponse_Timing(t *testing.T) {
	handler := NewPlaygroundHandler()

	bodyBytes := []byte("test")

	resp := &http.Response{
		StatusCode: 200,
		Status:     "200 OK",
		Header:     http.Header{},
	}

	startTime := time.Now()
	endTime := startTime.Add(250 * time.Millisecond)

	result := handler.formatResponse(resp, bodyBytes, startTime, endTime)

	if result.Timing.Duration < 250 || result.Timing.Duration > 260 {
		t.Errorf("Expected duration around 250ms, got %dms", result.Timing.Duration)
	}

	if result.Timing.StartTime != startTime {
		t.Error("Start time not preserved")
	}

	if result.Timing.EndTime != endTime {
		t.Error("End time not preserved")
	}
}

// WebSocket Playground Tests

func TestNewWSPlaygroundHandler(t *testing.T) {
	handler := NewWSPlaygroundHandler()
	if handler == nil {
		t.Fatal("NewWSPlaygroundHandler() returned nil")
	}
	if handler.connectionManager == nil {
		t.Error("Connection manager not initialized")
	}
	if handler.messageValidator == nil {
		t.Error("Message validator not initialized")
	}
}

func TestWSConnectionManager_Register(t *testing.T) {
	manager := NewWSConnectionManager()

	// Create mock connections (nil is acceptable for testing registration)
	id := manager.Register(nil, nil, "ws://example.com")

	if id == "" {
		t.Error("Expected non-empty connection ID")
	}

	if !strings.HasPrefix(id, "ws-") {
		t.Errorf("Expected ID to start with 'ws-', got %s", id)
	}

	conn := manager.Get(id)
	if conn == nil {
		t.Error("Expected to retrieve registered connection")
	}

	if conn.TargetURL != "ws://example.com" {
		t.Errorf("Expected target URL 'ws://example.com', got %s", conn.TargetURL)
	}
}

func TestWSConnectionManager_Unregister(t *testing.T) {
	manager := NewWSConnectionManager()

	id := manager.Register(nil, nil, "ws://example.com")
	manager.Unregister(id)

	conn := manager.Get(id)
	if conn != nil {
		t.Error("Expected connection to be unregistered")
	}
}

func TestWSConnectionManager_GetAll(t *testing.T) {
	manager := NewWSConnectionManager()

	id1 := manager.Register(nil, nil, "ws://example1.com")
	id2 := manager.Register(nil, nil, "ws://example2.com")

	connections := manager.GetAll()

	if len(connections) != 2 {
		t.Errorf("Expected 2 connections, got %d", len(connections))
	}

	// Verify both connections are present
	found := make(map[string]bool)
	for _, conn := range connections {
		found[conn.ID] = true
	}

	if !found[id1] || !found[id2] {
		t.Error("Not all registered connections were returned")
	}
}

func TestWSConnectionManager_TrackMessage(t *testing.T) {
	manager := NewWSConnectionManager()

	id := manager.Register(nil, nil, "ws://example.com")

	// Track a text message
	message := []byte(`{"type":"test","data":"value"}`)
	manager.TrackMessage(id, "client-to-server", websocket.TextMessage, message)

	conn := manager.Get(id)
	if conn == nil {
		t.Fatal("Connection not found")
	}

	if conn.MessagesSent != 1 {
		t.Errorf("Expected 1 message sent, got %d", conn.MessagesSent)
	}

	if conn.BytesSent != int64(len(message)) {
		t.Errorf("Expected %d bytes sent, got %d", len(message), conn.BytesSent)
	}

	if len(conn.Messages) != 1 {
		t.Errorf("Expected 1 recorded message, got %d", len(conn.Messages))
	}

	record := conn.Messages[0]
	if record.Direction != "client-to-server" {
		t.Errorf("Expected direction 'client-to-server', got %s", record.Direction)
	}

	if record.Type != websocket.TextMessage {
		t.Errorf("Expected type TextMessage, got %d", record.Type)
	}

	if record.Size != len(message) {
		t.Errorf("Expected size %d, got %d", len(message), record.Size)
	}
}

func TestWSConnectionManager_TrackMessage_ServerToClient(t *testing.T) {
	manager := NewWSConnectionManager()

	id := manager.Register(nil, nil, "ws://example.com")

	message := []byte("server message")
	manager.TrackMessage(id, "server-to-client", websocket.TextMessage, message)

	conn := manager.Get(id)
	if conn == nil {
		t.Fatal("Connection not found")
	}

	if conn.MessagesReceived != 1 {
		t.Errorf("Expected 1 message received, got %d", conn.MessagesReceived)
	}

	if conn.BytesReceived != int64(len(message)) {
		t.Errorf("Expected %d bytes received, got %d", len(message), conn.BytesReceived)
	}
}

func TestWSConnectionManager_TrackMessage_BinaryMessage(t *testing.T) {
	manager := NewWSConnectionManager()

	id := manager.Register(nil, nil, "ws://example.com")

	message := []byte{0x01, 0x02, 0x03, 0x04}
	manager.TrackMessage(id, "client-to-server", websocket.BinaryMessage, message)

	conn := manager.Get(id)
	if conn == nil {
		t.Fatal("Connection not found")
	}

	if len(conn.Messages) != 1 {
		t.Errorf("Expected 1 recorded message, got %d", len(conn.Messages))
	}

	record := conn.Messages[0]
	if record.Type != websocket.BinaryMessage {
		t.Errorf("Expected type BinaryMessage, got %d", record.Type)
	}

	// Binary messages should be formatted as a string
	dataStr, ok := record.Data.(string)
	if !ok {
		t.Error("Expected binary data to be formatted as string")
	}

	if !strings.Contains(dataStr, "Binary") {
		t.Errorf("Expected binary format message, got %s", dataStr)
	}
}

func TestWSConnectionManager_TrackMessage_MessageLimit(t *testing.T) {
	manager := NewWSConnectionManager()

	id := manager.Register(nil, nil, "ws://example.com")

	// Track more than 1000 messages
	for i := 0; i < 1100; i++ {
		message := []byte(fmt.Sprintf("message-%d", i))
		manager.TrackMessage(id, "client-to-server", websocket.TextMessage, message)
	}

	conn := manager.Get(id)
	if conn == nil {
		t.Fatal("Connection not found")
	}

	// Should keep only last 1000 messages
	if len(conn.Messages) != 1000 {
		t.Errorf("Expected 1000 messages (limit), got %d", len(conn.Messages))
	}

	// Verify statistics still track all messages
	if conn.MessagesSent != 1100 {
		t.Errorf("Expected 1100 messages sent in stats, got %d", conn.MessagesSent)
	}
}

func TestWSConnection_GetStatistics(t *testing.T) {
	manager := NewWSConnectionManager()

	id := manager.Register(nil, nil, "ws://example.com/chat")

	// Track some messages
	manager.TrackMessage(id, "client-to-server", websocket.TextMessage, []byte("msg1"))
	manager.TrackMessage(id, "server-to-client", websocket.TextMessage, []byte("msg2"))
	manager.TrackMessage(id, "client-to-server", websocket.TextMessage, []byte("msg3"))

	conn := manager.Get(id)
	if conn == nil {
		t.Fatal("Connection not found")
	}

	stats := conn.GetStatistics()

	if stats["id"] != id {
		t.Errorf("Expected ID %s, got %v", id, stats["id"])
	}

	if stats["targetUrl"] != "ws://example.com/chat" {
		t.Errorf("Expected target URL 'ws://example.com/chat', got %v", stats["targetUrl"])
	}

	if stats["messagesSent"] != 2 {
		t.Errorf("Expected 2 messages sent, got %v", stats["messagesSent"])
	}

	if stats["messagesReceived"] != 1 {
		t.Errorf("Expected 1 message received, got %v", stats["messagesReceived"])
	}

	if stats["totalMessages"] != 3 {
		t.Errorf("Expected 3 total messages, got %v", stats["totalMessages"])
	}

	if stats["bytesSent"].(int64) != 8 { // "msg1" + "msg3"
		t.Errorf("Expected 8 bytes sent, got %v", stats["bytesSent"])
	}

	if stats["bytesReceived"].(int64) != 4 { // "msg2"
		t.Errorf("Expected 4 bytes received, got %v", stats["bytesReceived"])
	}
}

func TestWSConnection_GetMessages(t *testing.T) {
	manager := NewWSConnectionManager()

	id := manager.Register(nil, nil, "ws://example.com")

	// Track some messages
	for i := 0; i < 10; i++ {
		message := []byte(fmt.Sprintf("message-%d", i))
		manager.TrackMessage(id, "client-to-server", websocket.TextMessage, message)
	}

	conn := manager.Get(id)
	if conn == nil {
		t.Fatal("Connection not found")
	}

	// Get last 5 messages
	messages := conn.GetMessages(5)

	if len(messages) != 5 {
		t.Errorf("Expected 5 messages, got %d", len(messages))
	}

	// Verify we got the last 5 messages (5-9)
	firstMsg := messages[0]
	if !strings.Contains(fmt.Sprintf("%v", firstMsg.Data), "message-5") {
		t.Errorf("Expected first message to be message-5, got %v", firstMsg.Data)
	}
}

func TestWSConnection_GetMessages_NoLimit(t *testing.T) {
	manager := NewWSConnectionManager()

	id := manager.Register(nil, nil, "ws://example.com")

	// Track some messages
	for i := 0; i < 10; i++ {
		message := []byte(fmt.Sprintf("message-%d", i))
		manager.TrackMessage(id, "client-to-server", websocket.TextMessage, message)
	}

	conn := manager.Get(id)
	if conn == nil {
		t.Fatal("Connection not found")
	}

	// Get all messages (limit 0 or negative)
	messages := conn.GetMessages(0)

	if len(messages) != 10 {
		t.Errorf("Expected 10 messages, got %d", len(messages))
	}
}

func TestWSMessageValidator_ValidateMessage(t *testing.T) {
	validator := NewWSMessageValidator()

	tests := []struct {
		name      string
		message   map[string]interface{}
		wantValid bool
		wantError string
	}{
		{
			name: "valid message with type",
			message: map[string]interface{}{
				"type": "chat",
				"data": "hello",
			},
			wantValid: true,
		},
		{
			name: "missing type field",
			message: map[string]interface{}{
				"data": "hello",
			},
			wantValid: false,
			wantError: "type",
		},
		{
			name:      "empty message",
			message:   map[string]interface{}{},
			wantValid: false,
			wantError: "type",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := validator.ValidateMessage(tt.message)

			if result.Valid != tt.wantValid {
				t.Errorf("ValidateMessage() valid = %v, want %v", result.Valid, tt.wantValid)
			}

			if !tt.wantValid && tt.wantError != "" {
				found := false
				for _, err := range result.Errors {
					if strings.Contains(err, tt.wantError) {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("Expected error containing '%s', got errors: %v", tt.wantError, result.Errors)
				}
			}
		})
	}
}

func TestWSMessageValidator_ValidateAgainstSchema(t *testing.T) {
	validator := NewWSMessageValidator()

	message := map[string]interface{}{
		"type": "chat",
		"data": "hello",
	}

	schema := map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"type": map[string]interface{}{"type": "string"},
			"data": map[string]interface{}{"type": "string"},
		},
	}

	result := validator.ValidateAgainstSchema(message, schema)

	if !result.Valid {
		t.Errorf("Expected valid result, got errors: %v", result.Errors)
	}
}

func TestHandleGetConnections(t *testing.T) {
	handler := NewWSPlaygroundHandler()
	router := gin.New()
	router.GET("/playground/ws/connections", handler.HandleGetConnections)

	// Register some connections
	handler.connectionManager.Register(nil, nil, "ws://example1.com")
	handler.connectionManager.Register(nil, nil, "ws://example2.com")

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/playground/ws/connections", nil)

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)

	if response["count"].(float64) != 2 {
		t.Errorf("Expected count 2, got %v", response["count"])
	}

	connections, ok := response["connections"].([]interface{})
	if !ok {
		t.Fatal("Expected connections array")
	}

	if len(connections) != 2 {
		t.Errorf("Expected 2 connections, got %d", len(connections))
	}
}

func TestHandleGetConnection(t *testing.T) {
	handler := NewWSPlaygroundHandler()
	router := gin.New()
	router.GET("/playground/ws/connections/:id", handler.HandleGetConnection)

	// Register a connection
	id := handler.connectionManager.Register(nil, nil, "ws://example.com")

	// Track a message
	handler.connectionManager.TrackMessage(id, "client-to-server", websocket.TextMessage, []byte("test"))

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/playground/ws/connections/"+id, nil)

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)

	stats, ok := response["statistics"].(map[string]interface{})
	if !ok {
		t.Fatal("Expected statistics object")
	}

	if stats["id"] != id {
		t.Errorf("Expected ID %s, got %v", id, stats["id"])
	}

	messages, ok := response["messages"].([]interface{})
	if !ok {
		t.Fatal("Expected messages array")
	}

	if len(messages) != 1 {
		t.Errorf("Expected 1 message, got %d", len(messages))
	}
}

func TestHandleGetConnection_NotFound(t *testing.T) {
	handler := NewWSPlaygroundHandler()
	router := gin.New()
	router.GET("/playground/ws/connections/:id", handler.HandleGetConnection)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/playground/ws/connections/nonexistent", nil)

	router.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("Expected status 404, got %d", w.Code)
	}
}

func TestHandleGetConnection_WithLimit(t *testing.T) {
	handler := NewWSPlaygroundHandler()
	router := gin.New()
	router.GET("/playground/ws/connections/:id", handler.HandleGetConnection)

	// Register a connection
	id := handler.connectionManager.Register(nil, nil, "ws://example.com")

	// Track multiple messages
	for i := 0; i < 10; i++ {
		handler.connectionManager.TrackMessage(id, "client-to-server", websocket.TextMessage, []byte(fmt.Sprintf("msg%d", i)))
	}

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/playground/ws/connections/"+id+"?limit=5", nil)

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)

	messages, ok := response["messages"].([]interface{})
	if !ok {
		t.Fatal("Expected messages array")
	}

	if len(messages) != 5 {
		t.Errorf("Expected 5 messages (limit), got %d", len(messages))
	}
}

func TestHandleCloseConnection(t *testing.T) {
	handler := NewWSPlaygroundHandler()
	router := gin.New()
	router.DELETE("/playground/ws/connections/:id", handler.HandleCloseConnection)

	// Register a connection
	id := handler.connectionManager.Register(nil, nil, "ws://example.com")

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodDelete, "/playground/ws/connections/"+id, nil)

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	// Verify connection is removed
	conn := handler.connectionManager.Get(id)
	if conn != nil {
		t.Error("Expected connection to be removed")
	}
}

func TestHandleCloseConnection_NotFound(t *testing.T) {
	handler := NewWSPlaygroundHandler()
	router := gin.New()
	router.DELETE("/playground/ws/connections/:id", handler.HandleCloseConnection)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodDelete, "/playground/ws/connections/nonexistent", nil)

	router.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("Expected status 404, got %d", w.Code)
	}
}
