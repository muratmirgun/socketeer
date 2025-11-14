package parser

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestNewParser(t *testing.T) {
	p := NewParser()
	if p == nil {
		t.Fatal("NewParser() returned nil")
	}

	_, ok := p.(*DefaultParser)
	if !ok {
		t.Error("NewParser() did not return *DefaultParser")
	}
}

func TestDefaultParser_Parse(t *testing.T) {
	// Create temporary directory with test files
	tmpDir := t.TempDir()

	// Create a test Go file with WebSocket annotations
	testFile := filepath.Join(tmpDir, "handler.go")
	content := `package main

// @WebSocket chat
// @URL /ws/chat
// @Description Chat WebSocket endpoint
// @Message message
// @Send
// @Description Send chat message
// @Receive
// @Description Receive chat message
func handleChat() {}
`
	if err := os.WriteFile(testFile, []byte(content), 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	parser := NewParser()
	config := ParseConfig{
		SourceDir:   tmpDir,
		Concurrency: 2,
	}

	result, err := parser.Parse(context.Background(), config)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}

	if result == nil {
		t.Fatal("Parse() returned nil result")
	}

	// Check WebSocket endpoints
	if len(result.WSEndpoints) == 0 {
		t.Error("Parse() found no WebSocket endpoints")
	}
}

func TestDefaultParser_ParseFile(t *testing.T) {
	parser := NewParser()
	result, err := parser.ParseFile(context.Background(), "test.go")
	if err != nil {
		t.Fatalf("ParseFile() error = %v", err)
	}

	if result == nil {
		t.Fatal("ParseFile() returned nil")
	}
}

func TestParse(t *testing.T) {
	tmpDir := t.TempDir()

	// Create test file with WebSocket annotation
	testFile := filepath.Join(tmpDir, "handler.go")
	content := `package main

// @WebSocket chat
// @URL /ws/chat
// @Description Chat endpoint
func handleChat() {}
`
	if err := os.WriteFile(testFile, []byte(content), 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	sockets, err := Parse(tmpDir)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}

	if len(sockets) == 0 {
		t.Error("Parse() found no sockets")
	}

	if sockets[0].URL != "/ws/chat" {
		t.Errorf("Socket URL = %v, want /ws/chat", sockets[0].URL)
	}
}

func TestParse_SkipsTestFiles(t *testing.T) {
	tmpDir := t.TempDir()

	// Create test file (should be skipped)
	testFile := filepath.Join(tmpDir, "handler_test.go")
	content := `package main

// @WebSocket test
// @URL /ws/test
func TestHandler() {}
`
	if err := os.WriteFile(testFile, []byte(content), 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	sockets, err := Parse(tmpDir)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}

	// Should not find any sockets since test files are skipped
	if len(sockets) != 0 {
		t.Errorf("Parse() found %d sockets, want 0 (test files should be skipped)", len(sockets))
	}
}

func TestExtractAnnotationBlock_Integration(t *testing.T) {
	// This function is not exported, but we can test it indirectly through Parse
	tmpDir := t.TempDir()

	testFile := filepath.Join(tmpDir, "handler.go")
	content := `package main

// @WebSocket chat
// @URL /ws/chat
// Some non-annotation comment
// @Description Chat endpoint
func handleChat() {}
`
	if err := os.WriteFile(testFile, []byte(content), 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	sockets, err := Parse(tmpDir)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}

	if len(sockets) == 0 {
		t.Fatal("Parse() found no sockets")
	}

	// Verify that annotations were extracted correctly
	if sockets[0].URL != "/ws/chat" {
		t.Errorf("Socket URL = %v, want /ws/chat", sockets[0].URL)
	}
}

func TestIsWebSocketBlock(t *testing.T) {
	tests := []struct {
		name  string
		block []string
		want  bool
	}{
		{
			name:  "has WebSocket annotation",
			block: []string{"@WebSocket chat", "@URL /ws/chat"},
			want:  true,
		},
		{
			name:  "no WebSocket annotation",
			block: []string{"@GET /api/users", "@Response 200"},
			want:  false,
		},
		{
			name:  "empty block",
			block: []string{},
			want:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isWebSocketBlock(tt.block)
			if got != tt.want {
				t.Errorf("isWebSocketBlock() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCollectStructs(t *testing.T) {
	tmpDir := t.TempDir()

	// Create test file with struct definitions
	testFile := filepath.Join(tmpDir, "types.go")
	content := `package main

type User struct {
	Name  string ` + "`json:\"name\"`" + `
	Email string ` + "`json:\"email\"`" + `
	Age   int    ` + "`json:\"age\"`" + `
}

type Message struct {
	Text string ` + "`json:\"text\"`" + `
}
`
	if err := os.WriteFile(testFile, []byte(content), 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	structs := CollectStructs(tmpDir)

	if len(structs) == 0 {
		t.Fatal("CollectStructs() found no structs")
	}

	// Check User struct
	if user, ok := structs["User"]; ok {
		if user.Fields["name"] == nil {
			t.Error("User struct missing 'name' field")
		}
		if user.Fields["email"] == nil {
			t.Error("User struct missing 'email' field")
		}
	} else {
		t.Error("CollectStructs() did not find User struct")
	}

	// Check Message struct
	if msg, ok := structs["Message"]; ok {
		if msg.Fields["text"] == nil {
			t.Error("Message struct missing 'text' field")
		}
	} else {
		t.Error("CollectStructs() did not find Message struct")
	}
}

func TestCollectStructs_WithExamples(t *testing.T) {
	tmpDir := t.TempDir()

	testFile := filepath.Join(tmpDir, "types.go")
	content := `package main

type User struct {
	// Example: "John Doe"
	Name string ` + "`json:\"name\"`" + `
	// Example: 25
	Age int ` + "`json:\"age\"`" + `
}
`
	if err := os.WriteFile(testFile, []byte(content), 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	structs := CollectStructs(tmpDir)

	if user, ok := structs["User"]; ok {
		if user.Fields["name"] != "John Doe" {
			t.Errorf("User.name example = %v, want John Doe", user.Fields["name"])
		}
		if user.Fields["age"] != int64(25) {
			t.Errorf("User.age example = %v, want 25", user.Fields["age"])
		}
	} else {
		t.Fatal("CollectStructs() did not find User struct")
	}
}

func TestParseSocketBlock(t *testing.T) {
	tests := []struct {
		name      string
		block     []string
		wantURL   string
		wantGroup string
	}{
		{
			name: "basic WebSocket",
			block: []string{
				"@WebSocket chat",
				"@URL /ws/chat",
				"@Description Chat endpoint",
			},
			wantURL: "/ws/chat",
		},
		{
			name: "WebSocket with group",
			block: []string{
				"@WebSocket notifications",
				"@Group Notifications",
				"@URL /ws/notifications",
			},
			wantURL:   "/ws/notifications",
			wantGroup: "Notifications",
		},
		{
			name: "WebSocket with messages",
			block: []string{
				"@WebSocket chat",
				"@URL /ws/chat",
				"@Message message",
				"@Send",
				"@Description Send message",
				"@Receive",
				"@Description Receive message",
			},
			wantURL: "/ws/chat",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			socket := parseSocketBlock(tt.block)

			if socket.URL != tt.wantURL {
				t.Errorf("Socket URL = %v, want %v", socket.URL, tt.wantURL)
			}

			if tt.wantGroup != "" && socket.Group != tt.wantGroup {
				t.Errorf("Socket Group = %v, want %v", socket.Group, tt.wantGroup)
			}
		})
	}
}

func TestParseSocketBlock_ConnectionParams(t *testing.T) {
	block := []string{
		"@WebSocket chat",
		"@URL /ws/chat",
		"@ConnectionParam token query string required Auth token",
	}

	socket := parseSocketBlock(block)

	if len(socket.ConnectionParams) != 1 {
		t.Fatalf("ConnectionParams count = %d, want 1", len(socket.ConnectionParams))
	}

	param := socket.ConnectionParams[0]
	if param.Name != "token" {
		t.Errorf("Param name = %v, want token", param.Name)
	}
	if param.In != "query" {
		t.Errorf("Param in = %v, want query", param.In)
	}
	if param.Type != "string" {
		t.Errorf("Param type = %v, want string", param.Type)
	}
	if !param.Required {
		t.Error("Param should be required")
	}
}

func TestParseInfoAnnotations(t *testing.T) {
	tmpDir := t.TempDir()

	testFile := filepath.Join(tmpDir, "main.go")
	content := `package main

// @title My API
// @version 2.0.0
// @description My API Description
// @contact.name John Doe
// @contact.email john@example.com
// @license.name MIT
// @license.url https://opensource.org/licenses/MIT

func main() {}
`
	if err := os.WriteFile(testFile, []byte(content), 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	info := ParseInfoAnnotations(tmpDir)

	if info.Title != "My API" {
		t.Errorf("Title = %v, want My API", info.Title)
	}
	if info.Version != "2.0.0" {
		t.Errorf("Version = %v, want 2.0.0", info.Version)
	}
	if info.Description != "My API Description" {
		t.Errorf("Description = %v, want My API Description", info.Description)
	}
	if info.Contact.Name != "John Doe" {
		t.Errorf("Contact.Name = %v, want John Doe", info.Contact.Name)
	}
	if info.Contact.Email != "john@example.com" {
		t.Errorf("Contact.Email = %v, want john@example.com", info.Contact.Email)
	}
	if info.License.Name != "MIT" {
		t.Errorf("License.Name = %v, want MIT", info.License.Name)
	}
}

func TestParseInfoAnnotations_AboveMain(t *testing.T) {
	tmpDir := t.TempDir()

	testFile := filepath.Join(tmpDir, "main.go")
	content := `package main

// @title API Above Main
// @version 3.0.0
func main() {}
`
	if err := os.WriteFile(testFile, []byte(content), 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	info := ParseInfoAnnotations(tmpDir)

	if info.Title != "API Above Main" {
		t.Errorf("Title = %v, want API Above Main", info.Title)
	}
	if info.Version != "3.0.0" {
		t.Errorf("Version = %v, want 3.0.0", info.Version)
	}
}

func TestParseAndWriteSpec(t *testing.T) {
	tmpDir := t.TempDir()

	// Create test file
	testFile := filepath.Join(tmpDir, "handler.go")
	content := `package main

// @WebSocket chat
// @URL /ws/chat
func handleChat() {}
`
	if err := os.WriteFile(testFile, []byte(content), 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	outFile := filepath.Join(tmpDir, "spec.yaml")
	err := ParseAndWriteSpec(tmpDir, outFile)
	if err != nil {
		t.Fatalf("ParseAndWriteSpec() error = %v", err)
	}

	// Verify output file exists
	if _, err := os.Stat(outFile); os.IsNotExist(err) {
		t.Error("ParseAndWriteSpec() did not create output file")
	}

	// Read and verify content
	data, err := os.ReadFile(outFile)
	if err != nil {
		t.Fatalf("failed to read output file: %v", err)
	}

	content = string(data)
	if !contains(content, "/ws/chat") {
		t.Error("Output file does not contain WebSocket URL")
	}
}

func TestParseAndWriteSpec_DefaultValues(t *testing.T) {
	tmpDir := t.TempDir()

	// Create test file without info annotations
	testFile := filepath.Join(tmpDir, "handler.go")
	content := `package main

// @WebSocket chat
// @URL /ws/chat
func handleChat() {}
`
	if err := os.WriteFile(testFile, []byte(content), 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	outFile := filepath.Join(tmpDir, "spec.yaml")
	err := ParseAndWriteSpec(tmpDir, outFile)
	if err != nil {
		t.Fatalf("ParseAndWriteSpec() error = %v", err)
	}

	// Read and verify default values
	data, err := os.ReadFile(outFile)
	if err != nil {
		t.Fatalf("failed to read output file: %v", err)
	}

	content = string(data)
	if !contains(content, "WebSocket API") {
		t.Error("Output file does not contain default title")
	}
	if !contains(content, "1.0.0") {
		t.Error("Output file does not contain default version")
	}
}

func TestParseSocketBlock_Tags(t *testing.T) {
	block := []string{
		"@WebSocket chat",
		"@URL /ws/chat",
		"@Tags messaging, realtime, chat",
	}

	socket := parseSocketBlock(block)

	if len(socket.Tags) != 3 {
		t.Fatalf("Tags count = %d, want 3", len(socket.Tags))
	}

	expectedTags := []string{"messaging", "realtime", "chat"}
	for i, tag := range expectedTags {
		if socket.Tags[i] != tag {
			t.Errorf("Tag[%d] = %v, want %v", i, socket.Tags[i], tag)
		}
	}
}

func TestParseSocketBlock_MessageWithPayload(t *testing.T) {
	tmpDir := t.TempDir()

	// Create struct file
	structFile := filepath.Join(tmpDir, "types.go")
	structContent := `package main

type ChatMessage struct {
	Text string ` + "`json:\"text\"`" + `
}
`
	if err := os.WriteFile(structFile, []byte(structContent), 0644); err != nil {
		t.Fatalf("failed to create struct file: %v", err)
	}

	// Change to tmpDir for CollectStructs to work
	oldWd, _ := os.Getwd()
	os.Chdir(tmpDir)
	defer os.Chdir(oldWd)

	block := []string{
		"@WebSocket chat",
		"@URL /ws/chat",
		"@Message message",
		"@Send",
		"@Payload ChatMessage",
	}

	socket := parseSocketBlock(block)

	if len(socket.Messages) == 0 {
		t.Fatal("No messages found")
	}
}

func TestParseSocketBlock_MessageWithError(t *testing.T) {
	block := []string{
		"@WebSocket chat",
		"@URL /ws/chat",
		"@Message message",
		"@Send",
		"@Error 400 Bad Request",
		"@Error 500 Internal Server Error",
	}

	socket := parseSocketBlock(block)

	if len(socket.Messages) == 0 {
		t.Fatal("No messages found")
	}

	msg := socket.Messages[0]
	if len(msg.Errors) != 2 {
		t.Fatalf("Errors count = %d, want 2", len(msg.Errors))
	}

	if msg.Errors[0].Code != "400" {
		t.Errorf("Error[0].Code = %v, want 400", msg.Errors[0].Code)
	}
	if msg.Errors[1].Code != "500" {
		t.Errorf("Error[1].Code = %v, want 500", msg.Errors[1].Code)
	}
}

func TestParseSocketBlock_DeprecatedMessage(t *testing.T) {
	block := []string{
		"@WebSocket chat",
		"@URL /ws/chat",
		"@Message oldMessage",
		"@Send",
		"@Deprecated",
	}

	socket := parseSocketBlock(block)

	if len(socket.Messages) == 0 {
		t.Fatal("No messages found")
	}

	if !socket.Messages[0].Deprecated {
		t.Error("Message should be marked as deprecated")
	}
}

// Helper function
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > len(substr) && (s[:len(substr)] == substr || s[len(s)-len(substr):] == substr || containsMiddle(s, substr)))
}

func containsMiddle(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
