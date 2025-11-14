package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestManager_Load(t *testing.T) {
	// Create temporary directories
	tmpDir := t.TempDir()
	userDir := filepath.Join(tmpDir, "user")
	projectDir := filepath.Join(tmpDir, "project")

	if err := os.MkdirAll(filepath.Join(userDir, UserConfigDir), 0755); err != nil {
		t.Fatalf("failed to create user config dir: %v", err)
	}
	if err := os.MkdirAll(projectDir, 0755); err != nil {
		t.Fatalf("failed to create project dir: %v", err)
	}

	// Create user-level config
	userConfig := &Config{
		Parser: ParserConfig{
			SourceDir:   "./user-src",
			Concurrency: 2,
		},
		Server: ServerConfig{
			Port: 7000,
		},
		Output: OutputConfig{
			Directory: "user-out",
			Format:    "yaml",
		},
	}
	userConfigPath := filepath.Join(userDir, UserConfigDir, UserConfigFile)
	if err := SaveToFile(userConfig, userConfigPath); err != nil {
		t.Fatalf("failed to save user config: %v", err)
	}

	// Create project-level config
	projectConfig := &Config{
		Parser: ParserConfig{
			SourceDir: "./project-src",
		},
		Server: ServerConfig{
			Port: 8000,
		},
		Output: OutputConfig{
			Directory: "project-out",
			Format:    "yaml",
		},
	}
	projectConfigPath := filepath.Join(projectDir, ProjectConfigFile)
	if err := SaveToFile(projectConfig, projectConfigPath); err != nil {
		t.Fatalf("failed to save project config: %v", err)
	}

	// Set environment variables
	os.Setenv("SOCKETEER_SERVER_PORT", "9000")
	os.Setenv("SOCKETEER_OUTPUT_FORMAT", "json")
	defer func() {
		os.Unsetenv("SOCKETEER_SERVER_PORT")
		os.Unsetenv("SOCKETEER_OUTPUT_FORMAT")
	}()

	// Create flags
	flagPort := 10000
	flagSourceDir := "./flag-src"
	flags := &FlagConfig{
		Parser: ParserFlags{
			SourceDir: &flagSourceDir,
		},
		Server: ServerFlags{
			Port: &flagPort,
		},
	}

	// Load configuration
	manager := NewManagerWithDirs(projectDir, userDir)
	cfg, err := manager.Load(flags)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	// Verify precedence: flags > env > project > user > defaults
	// Flag should override everything
	if cfg.Parser.SourceDir != "./flag-src" {
		t.Errorf("Parser.SourceDir = %s, want ./flag-src (from flag)", cfg.Parser.SourceDir)
	}
	if cfg.Server.Port != 10000 {
		t.Errorf("Server.Port = %d, want 10000 (from flag)", cfg.Server.Port)
	}

	// Env should override project/user
	if cfg.Output.Format != "json" {
		t.Errorf("Output.Format = %s, want json (from env)", cfg.Output.Format)
	}

	// Project should override user
	if cfg.Output.Directory != "project-out" {
		t.Errorf("Output.Directory = %s, want project-out (from project config)", cfg.Output.Directory)
	}

	// User config value that wasn't overridden
	if cfg.Parser.Concurrency != 2 {
		t.Errorf("Parser.Concurrency = %d, want 2 (from user config)", cfg.Parser.Concurrency)
	}
}

func TestManager_LoadWithoutFlags(t *testing.T) {
	tmpDir := t.TempDir()
	projectDir := filepath.Join(tmpDir, "project")

	if err := os.MkdirAll(projectDir, 0755); err != nil {
		t.Fatalf("failed to create project dir: %v", err)
	}

	// Create project config
	projectConfig := &Config{
		Parser: ParserConfig{
			SourceDir: "./test-src",
		},
		Server: ServerConfig{
			Port: 3000,
		},
		Output: OutputConfig{
			Directory: "test-out",
			Format:    "yaml",
		},
	}
	projectConfigPath := filepath.Join(projectDir, ProjectConfigFile)
	if err := SaveToFile(projectConfig, projectConfigPath); err != nil {
		t.Fatalf("failed to save project config: %v", err)
	}

	manager := NewManagerWithDirs(projectDir, tmpDir)
	cfg, err := manager.LoadWithoutFlags()
	if err != nil {
		t.Fatalf("LoadWithoutFlags() error = %v", err)
	}

	if cfg.Parser.SourceDir != "./test-src" {
		t.Errorf("Parser.SourceDir = %s, want ./test-src", cfg.Parser.SourceDir)
	}
	if cfg.Server.Port != 3000 {
		t.Errorf("Server.Port = %d, want 3000", cfg.Server.Port)
	}
}

func TestManager_LoadWithValidation(t *testing.T) {
	tmpDir := t.TempDir()
	projectDir := filepath.Join(tmpDir, "project")

	if err := os.MkdirAll(projectDir, 0755); err != nil {
		t.Fatalf("failed to create project dir: %v", err)
	}

	// Create invalid config with invalid port
	invalidConfig := &Config{
		Parser: ParserConfig{
			SourceDir: "./test",
		},
		Server: ServerConfig{
			Port: 99999, // Invalid: port out of range
		},
		Output: OutputConfig{
			Directory: "out",
			Format:    "yaml",
		},
	}
	configPath := filepath.Join(projectDir, ProjectConfigFile)
	if err := SaveToFile(invalidConfig, configPath); err != nil {
		t.Fatalf("failed to save config: %v", err)
	}

	manager := NewManagerWithDirs(projectDir, tmpDir)
	_, err := manager.Load(nil)
	if err == nil {
		t.Error("Load() expected validation error, got nil")
	}
}

func TestApplyFlags(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Parser.SourceDir = "./original"
	cfg.Server.Port = 8080
	cfg.Output.Format = "yaml"

	// Create flags
	flagSourceDir := "./flag-override"
	flagPort := 9999
	flagFormat := "json"
	flagIncludeExamples := false

	flags := &FlagConfig{
		Parser: ParserFlags{
			SourceDir: &flagSourceDir,
		},
		Server: ServerFlags{
			Port: &flagPort,
		},
		Output: OutputFlags{
			Format: &flagFormat,
		},
		Generator: GeneratorFlags{
			IncludeExamples: &flagIncludeExamples,
		},
	}

	manager := NewManager()
	result := manager.applyFlags(cfg, flags)

	// Check flag overrides
	if result.Parser.SourceDir != "./flag-override" {
		t.Errorf("Parser.SourceDir = %s, want ./flag-override", result.Parser.SourceDir)
	}
	if result.Server.Port != 9999 {
		t.Errorf("Server.Port = %d, want 9999", result.Server.Port)
	}
	if result.Output.Format != "json" {
		t.Errorf("Output.Format = %s, want json", result.Output.Format)
	}
	if result.Generator.IncludeExamples {
		t.Error("Generator.IncludeExamples = true, want false")
	}

	// Check non-overridden values
	if result.Server.Host != cfg.Server.Host {
		t.Errorf("Server.Host changed unexpectedly")
	}
}

func TestApplyFlags_NilFlags(t *testing.T) {
	cfg := DefaultConfig()
	originalSourceDir := cfg.Parser.SourceDir

	manager := NewManager()
	result := manager.applyFlags(cfg, &FlagConfig{})

	// Should not change anything
	if result.Parser.SourceDir != originalSourceDir {
		t.Errorf("Parser.SourceDir changed with nil flags")
	}
}

func TestApplyFlags_EmptyStringFlags(t *testing.T) {
	cfg := DefaultConfig()
	originalSourceDir := cfg.Parser.SourceDir

	// Empty string should not override
	emptyString := ""
	flags := &FlagConfig{
		Parser: ParserFlags{
			SourceDir: &emptyString,
		},
	}

	manager := NewManager()
	result := manager.applyFlags(cfg, flags)

	// Empty string should not override
	if result.Parser.SourceDir != originalSourceDir {
		t.Errorf("Parser.SourceDir = %s, want %s (empty string should not override)", result.Parser.SourceDir, originalSourceDir)
	}
}

func TestApplyFlags_ZeroValueFlags(t *testing.T) {
	cfg := DefaultConfig()
	originalPort := cfg.Server.Port

	// Zero value should not override
	zeroPort := 0
	flags := &FlagConfig{
		Server: ServerFlags{
			Port: &zeroPort,
		},
	}

	manager := NewManager()
	result := manager.applyFlags(cfg, flags)

	// Zero port should not override
	if result.Server.Port != originalPort {
		t.Errorf("Server.Port = %d, want %d (zero should not override)", result.Server.Port, originalPort)
	}
}

func TestNewFlagConfig(t *testing.T) {
	flags := NewFlagConfig()
	if flags == nil {
		t.Fatal("NewFlagConfig() returned nil")
	}

	// All fields should be nil
	if flags.Parser.SourceDir != nil {
		t.Error("Parser.SourceDir should be nil")
	}
	if flags.Server.Port != nil {
		t.Error("Server.Port should be nil")
	}
}

func TestConfigSource_String(t *testing.T) {
	tests := []struct {
		source ConfigSource
		want   string
	}{
		{SourceDefault, "default"},
		{SourceUserConfig, "user config"},
		{SourceProjectConfig, "project config"},
		{SourceEnvironment, "environment"},
		{SourceFlag, "flag"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			got := tt.source.String()
			if got != tt.want {
				t.Errorf("ConfigSource.String() = %s, want %s", got, tt.want)
			}
		})
	}
}

func TestConfigError(t *testing.T) {
	err := NewConfigError("parser.source_dir", "", SourceFlag, "cannot be empty")
	if err == nil {
		t.Fatal("NewConfigError() returned nil")
	}

	errMsg := err.Error()
	if errMsg == "" {
		t.Error("ConfigError.Error() returned empty string")
	}

	// Check that error message contains key information
	if err.Field != "parser.source_dir" {
		t.Errorf("ConfigError.Field = %s, want parser.source_dir", err.Field)
	}
	if err.Source != SourceFlag {
		t.Errorf("ConfigError.Source = %v, want SourceFlag", err.Source)
	}
}

func TestManager_LoadPrecedenceOrder(t *testing.T) {
	// This test verifies the complete precedence chain:
	// defaults < user config < project config < env < flags

	tmpDir := t.TempDir()
	userDir := filepath.Join(tmpDir, "user")
	projectDir := filepath.Join(tmpDir, "project")

	if err := os.MkdirAll(filepath.Join(userDir, UserConfigDir), 0755); err != nil {
		t.Fatalf("failed to create user config dir: %v", err)
	}
	if err := os.MkdirAll(projectDir, 0755); err != nil {
		t.Fatalf("failed to create project dir: %v", err)
	}

	// User config: sets concurrency to 2
	userConfig := &Config{
		Parser: ParserConfig{
			Concurrency: 2,
		},
		Server: ServerConfig{
			Port: 8080,
		},
		Output: OutputConfig{
			Directory: "wsdocs",
			Format:    "yaml",
		},
	}
	if err := SaveToFile(userConfig, filepath.Join(userDir, UserConfigDir, UserConfigFile)); err != nil {
		t.Fatalf("failed to save user config: %v", err)
	}

	// Project config: overrides concurrency to 4
	projectConfig := &Config{
		Parser: ParserConfig{
			Concurrency: 4,
		},
		Server: ServerConfig{
			Port: 8080,
		},
		Output: OutputConfig{
			Directory: "wsdocs",
			Format:    "yaml",
		},
	}
	if err := SaveToFile(projectConfig, filepath.Join(projectDir, ProjectConfigFile)); err != nil {
		t.Fatalf("failed to save project config: %v", err)
	}

	// Env: overrides concurrency to 8
	os.Setenv("SOCKETEER_PARSER_CONCURRENCY", "8")
	defer os.Unsetenv("SOCKETEER_PARSER_CONCURRENCY")

	// Flag: overrides concurrency to 16
	flagConcurrency := 16
	flags := &FlagConfig{
		Parser: ParserFlags{
			Concurrency: &flagConcurrency,
		},
	}

	manager := NewManagerWithDirs(projectDir, userDir)
	cfg, err := manager.Load(flags)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	// Flag should win
	if cfg.Parser.Concurrency != 16 {
		t.Errorf("Parser.Concurrency = %d, want 16 (flag should override all)", cfg.Parser.Concurrency)
	}
}
