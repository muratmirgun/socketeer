package config

import (
	"os"
	"testing"
)

func TestEnvLoader_Load(t *testing.T) {
	// Save original env vars
	originalEnv := make(map[string]string)
	envVars := []string{
		"SOCKETEER_PARSER_SOURCE_DIR",
		"SOCKETEER_PARSER_CONCURRENCY",
		"SOCKETEER_SERVER_PORT",
		"SOCKETEER_OUTPUT_FORMAT",
	}
	for _, key := range envVars {
		originalEnv[key] = os.Getenv(key)
	}
	defer func() {
		// Restore original env vars
		for key, val := range originalEnv {
			if val == "" {
				os.Unsetenv(key)
			} else {
				os.Setenv(key, val)
			}
		}
	}()

	// Set test env vars
	os.Setenv("SOCKETEER_PARSER_SOURCE_DIR", "./env-test")
	os.Setenv("SOCKETEER_PARSER_CONCURRENCY", "16")
	os.Setenv("SOCKETEER_SERVER_PORT", "9999")
	os.Setenv("SOCKETEER_OUTPUT_FORMAT", "json")

	loader := NewEnvLoader()
	cfg, err := loader.Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.Parser.SourceDir != "./env-test" {
		t.Errorf("Parser.SourceDir = %s, want ./env-test", cfg.Parser.SourceDir)
	}
	if cfg.Parser.Concurrency != 16 {
		t.Errorf("Parser.Concurrency = %d, want 16", cfg.Parser.Concurrency)
	}
	if cfg.Server.Port != 9999 {
		t.Errorf("Server.Port = %d, want 9999", cfg.Server.Port)
	}
	if cfg.Output.Format != "json" {
		t.Errorf("Output.Format = %s, want json", cfg.Output.Format)
	}
}

func TestEnvLoader_LoadBooleans(t *testing.T) {
	tests := []struct {
		name     string
		envValue string
		want     bool
	}{
		{"true", "true", true},
		{"1", "1", true},
		{"yes", "yes", true},
		{"on", "on", true},
		{"false", "false", false},
		{"0", "0", false},
		{"no", "no", false},
		{"off", "off", false},
		{"invalid", "invalid", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			os.Setenv("SOCKETEER_GENERATOR_INCLUDE_EXAMPLES", tt.envValue)
			defer os.Unsetenv("SOCKETEER_GENERATOR_INCLUDE_EXAMPLES")

			loader := NewEnvLoader()
			cfg, err := loader.Load()
			if err != nil {
				t.Fatalf("Load() error = %v", err)
			}

			if cfg.Generator.IncludeExamples != tt.want {
				t.Errorf("Generator.IncludeExamples = %v, want %v", cfg.Generator.IncludeExamples, tt.want)
			}
		})
	}
}

func TestEnvLoader_LoadArrays(t *testing.T) {
	os.Setenv("SOCKETEER_PARSER_EXCLUDE_PATTERNS", "vendor,node_modules,.git")
	defer os.Unsetenv("SOCKETEER_PARSER_EXCLUDE_PATTERNS")

	loader := NewEnvLoader()
	cfg, err := loader.Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	expected := []string{"vendor", "node_modules", ".git"}
	if len(cfg.Parser.ExcludePatterns) != len(expected) {
		t.Errorf("Parser.ExcludePatterns length = %d, want %d", len(cfg.Parser.ExcludePatterns), len(expected))
	}

	for i, pattern := range expected {
		if cfg.Parser.ExcludePatterns[i] != pattern {
			t.Errorf("Parser.ExcludePatterns[%d] = %s, want %s", i, cfg.Parser.ExcludePatterns[i], pattern)
		}
	}
}

func TestEnvLoader_LoadTLSConfig(t *testing.T) {
	os.Setenv("SOCKETEER_SERVER_TLS_ENABLED", "true")
	os.Setenv("SOCKETEER_SERVER_TLS_CERT_FILE", "/path/to/cert.pem")
	os.Setenv("SOCKETEER_SERVER_TLS_KEY_FILE", "/path/to/key.pem")
	defer func() {
		os.Unsetenv("SOCKETEER_SERVER_TLS_ENABLED")
		os.Unsetenv("SOCKETEER_SERVER_TLS_CERT_FILE")
		os.Unsetenv("SOCKETEER_SERVER_TLS_KEY_FILE")
	}()

	loader := NewEnvLoader()
	cfg, err := loader.Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.Server.TLS == nil {
		t.Fatal("Server.TLS is nil")
	}
	if !cfg.Server.TLS.Enabled {
		t.Error("Server.TLS.Enabled = false, want true")
	}
	if cfg.Server.TLS.CertFile != "/path/to/cert.pem" {
		t.Errorf("Server.TLS.CertFile = %s, want /path/to/cert.pem", cfg.Server.TLS.CertFile)
	}
	if cfg.Server.TLS.KeyFile != "/path/to/key.pem" {
		t.Errorf("Server.TLS.KeyFile = %s, want /path/to/key.pem", cfg.Server.TLS.KeyFile)
	}
}

func TestEnvLoader_LoadLegacyPort(t *testing.T) {
	// Test legacy SOCKETEER_PORT variable
	os.Setenv("SOCKETEER_PORT", "7777")
	defer os.Unsetenv("SOCKETEER_PORT")

	loader := NewEnvLoader()
	cfg, err := loader.Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.Server.Port != 7777 {
		t.Errorf("Server.Port = %d, want 7777", cfg.Server.Port)
	}
}

func TestEnvLoader_ApplyEnv(t *testing.T) {
	// Set env vars
	os.Setenv("SOCKETEER_PARSER_SOURCE_DIR", "./env-override")
	os.Setenv("SOCKETEER_SERVER_PORT", "5555")
	defer func() {
		os.Unsetenv("SOCKETEER_PARSER_SOURCE_DIR")
		os.Unsetenv("SOCKETEER_SERVER_PORT")
	}()

	// Start with default config
	cfg := DefaultConfig()
	cfg.Parser.SourceDir = "./original"
	cfg.Server.Port = 8080

	// Apply env overrides
	loader := NewEnvLoader()
	result, err := loader.ApplyEnv(cfg)
	if err != nil {
		t.Fatalf("ApplyEnv() error = %v", err)
	}

	// Check env vars override config
	if result.Parser.SourceDir != "./env-override" {
		t.Errorf("Parser.SourceDir = %s, want ./env-override", result.Parser.SourceDir)
	}
	if result.Server.Port != 5555 {
		t.Errorf("Server.Port = %d, want 5555", result.Server.Port)
	}
}

func TestGetEnvVarName(t *testing.T) {
	tests := []struct {
		path string
		want string
	}{
		{"parser.source_dir", "SOCKETEER_PARSER_SOURCE_DIR"},
		{"server.port", "SOCKETEER_SERVER_PORT"},
		{"generator.info.title", "SOCKETEER_GENERATOR_INFO_TITLE"},
		{"output.format", "SOCKETEER_OUTPUT_FORMAT"},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			got := GetEnvVarName(tt.path)
			if got != tt.want {
				t.Errorf("GetEnvVarName(%s) = %s, want %s", tt.path, got, tt.want)
			}
		})
	}
}

func TestListEnvVars(t *testing.T) {
	vars := ListEnvVars()
	if len(vars) == 0 {
		t.Error("ListEnvVars() returned empty list")
	}

	// Check that some expected vars are present
	expectedVars := []string{
		"SOCKETEER_PARSER_SOURCE_DIR",
		"SOCKETEER_SERVER_PORT",
		"SOCKETEER_OUTPUT_FORMAT",
	}

	varMap := make(map[string]bool)
	for _, v := range vars {
		varMap[v.Name] = true
	}

	for _, expected := range expectedVars {
		if !varMap[expected] {
			t.Errorf("ListEnvVars() missing expected var: %s", expected)
		}
	}
}

func TestParseBool(t *testing.T) {
	tests := []struct {
		input string
		want  bool
	}{
		{"true", true},
		{"TRUE", true},
		{"True", true},
		{"1", true},
		{"yes", true},
		{"YES", true},
		{"on", true},
		{"ON", true},
		{"false", false},
		{"FALSE", false},
		{"0", false},
		{"no", false},
		{"off", false},
		{"invalid", false},
		{"", false},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := parseBool(tt.input)
			if got != tt.want {
				t.Errorf("parseBool(%s) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}
