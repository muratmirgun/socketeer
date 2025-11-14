package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoader_Load(t *testing.T) {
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
			SourceDir:   "./src",
			Concurrency: 8,
		},
		Generator: GeneratorConfig{
			Format: "openapi",
		},
		Server: ServerConfig{
			Port: 9090,
		},
		Output: OutputConfig{
			Directory: "docs",
			Format:    "json",
		},
	}
	userConfigPath := filepath.Join(userDir, UserConfigDir, UserConfigFile)
	if err := SaveToFile(userConfig, userConfigPath); err != nil {
		t.Fatalf("failed to save user config: %v", err)
	}

	// Create project-level config (should override user config)
	projectConfig := &Config{
		Parser: ParserConfig{
			SourceDir: "./app",
		},
		Server: ServerConfig{
			Port: 8080,
		},
		Output: OutputConfig{
			Directory: "wsdocs",
			Format:    "yaml",
		},
	}
	projectConfigPath := filepath.Join(projectDir, ProjectConfigFile)
	if err := SaveToFile(projectConfig, projectConfigPath); err != nil {
		t.Fatalf("failed to save project config: %v", err)
	}

	// Load configuration
	loader := NewLoaderWithDirs(projectDir, userDir)
	cfg, err := loader.Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	// Verify project config overrides user config
	if cfg.Parser.SourceDir != "./app" {
		t.Errorf("Parser.SourceDir = %s, want ./app", cfg.Parser.SourceDir)
	}
	if cfg.Server.Port != 8080 {
		t.Errorf("Server.Port = %d, want 8080", cfg.Server.Port)
	}
	if cfg.Output.Directory != "wsdocs" {
		t.Errorf("Output.Directory = %s, want wsdocs", cfg.Output.Directory)
	}

	// Verify user config values that weren't overridden
	if cfg.Parser.Concurrency != 8 {
		t.Errorf("Parser.Concurrency = %d, want 8", cfg.Parser.Concurrency)
	}
}

func TestLoader_LoadFromFile(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, ".socketeer.yaml")

	// Create test config
	testConfig := &Config{
		Parser: ParserConfig{
			SourceDir:   "./test",
			Concurrency: 2,
			MaxDepth:    5,
		},
		Generator: GeneratorConfig{
			Format:          "both",
			IncludeExamples: true,
			PrettyPrint:     false,
		},
		Server: ServerConfig{
			Port:             3000,
			Host:             "0.0.0.0",
			EnableCORS:       false,
			EnablePlayground: true,
		},
		Output: OutputConfig{
			Directory:   "output",
			OpenAPIFile: "api.yaml",
			WSSpecFile:  "ws.yaml",
			Format:      "yaml",
		},
	}

	if err := SaveToFile(testConfig, configPath); err != nil {
		t.Fatalf("failed to save config: %v", err)
	}

	// Load config
	loader := NewLoader()
	cfg, err := loader.LoadFromFile(configPath)
	if err != nil {
		t.Fatalf("LoadFromFile() error = %v", err)
	}

	// Verify all fields
	if cfg.Parser.SourceDir != "./test" {
		t.Errorf("Parser.SourceDir = %s, want ./test", cfg.Parser.SourceDir)
	}
	if cfg.Parser.Concurrency != 2 {
		t.Errorf("Parser.Concurrency = %d, want 2", cfg.Parser.Concurrency)
	}
	if cfg.Generator.Format != "both" {
		t.Errorf("Generator.Format = %s, want both", cfg.Generator.Format)
	}
	if cfg.Server.Port != 3000 {
		t.Errorf("Server.Port = %d, want 3000", cfg.Server.Port)
	}
	if cfg.Output.Directory != "output" {
		t.Errorf("Output.Directory = %s, want output", cfg.Output.Directory)
	}
}

func TestLoader_LoadNonExistentFile(t *testing.T) {
	loader := NewLoader()
	_, err := loader.LoadFromFile("/nonexistent/config.yaml")
	if err == nil {
		t.Error("LoadFromFile() expected error for nonexistent file, got nil")
	}
}

func TestLoader_LoadInvalidYAML(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, ".socketeer.yaml")

	// Write invalid YAML
	invalidYAML := `
parser:
  source_dir: ./test
  invalid yaml here
    no proper structure
`
	if err := os.WriteFile(configPath, []byte(invalidYAML), 0644); err != nil {
		t.Fatalf("failed to write invalid YAML: %v", err)
	}

	loader := NewLoader()
	_, err := loader.LoadFromFile(configPath)
	if err == nil {
		t.Error("LoadFromFile() expected error for invalid YAML, got nil")
	}
}

func TestMergeConfigs(t *testing.T) {
	base := &Config{
		Parser: ParserConfig{
			SourceDir:   "./base",
			Concurrency: 4,
			MaxDepth:    10,
		},
		Generator: GeneratorConfig{
			Format:      "openapi",
			PrettyPrint: true,
		},
		Server: ServerConfig{
			Port: 8080,
			Host: "localhost",
		},
		Output: OutputConfig{
			Directory: "base-out",
			Format:    "yaml",
		},
	}

	override := &Config{
		Parser: ParserConfig{
			SourceDir: "./override",
		},
		Server: ServerConfig{
			Port: 9090,
		},
		Output: OutputConfig{
			Format: "json",
		},
	}

	loader := NewLoader()
	result := loader.mergeConfigs(base, override)

	// Check overridden values
	if result.Parser.SourceDir != "./override" {
		t.Errorf("Parser.SourceDir = %s, want ./override", result.Parser.SourceDir)
	}
	if result.Server.Port != 9090 {
		t.Errorf("Server.Port = %d, want 9090", result.Server.Port)
	}
	if result.Output.Format != "json" {
		t.Errorf("Output.Format = %s, want json", result.Output.Format)
	}

	// Check preserved values
	if result.Parser.Concurrency != 4 {
		t.Errorf("Parser.Concurrency = %d, want 4", result.Parser.Concurrency)
	}
	if result.Generator.Format != "openapi" {
		t.Errorf("Generator.Format = %s, want openapi", result.Generator.Format)
	}
	if result.Output.Directory != "base-out" {
		t.Errorf("Output.Directory = %s, want base-out", result.Output.Directory)
	}
}

func TestSaveToFile(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "subdir", ".socketeer.yaml")

	cfg := DefaultConfig()
	cfg.Parser.SourceDir = "./custom"
	cfg.Server.Port = 9000

	if err := SaveToFile(cfg, configPath); err != nil {
		t.Fatalf("SaveToFile() error = %v", err)
	}

	// Verify file exists
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		t.Error("SaveToFile() did not create config file")
	}

	// Load and verify
	loader := NewLoader()
	loaded, err := loader.LoadFromFile(configPath)
	if err != nil {
		t.Fatalf("failed to load saved config: %v", err)
	}

	if loaded.Parser.SourceDir != "./custom" {
		t.Errorf("loaded Parser.SourceDir = %s, want ./custom", loaded.Parser.SourceDir)
	}
	if loaded.Server.Port != 9000 {
		t.Errorf("loaded Server.Port = %d, want 9000", loaded.Server.Port)
	}
}

func TestLoader_LoadWithDefaultsOnly(t *testing.T) {
	// Use non-existent directories to ensure no config files are found
	tmpDir := t.TempDir()
	userDir := filepath.Join(tmpDir, "nonexistent-user")
	projectDir := filepath.Join(tmpDir, "nonexistent-project")

	loader := NewLoaderWithDirs(projectDir, userDir)
	cfg, err := loader.Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	// Should return default config
	defaultCfg := DefaultConfig()
	if cfg.Parser.SourceDir != defaultCfg.Parser.SourceDir {
		t.Errorf("Parser.SourceDir = %s, want %s", cfg.Parser.SourceDir, defaultCfg.Parser.SourceDir)
	}
	if cfg.Server.Port != defaultCfg.Server.Port {
		t.Errorf("Server.Port = %d, want %d", cfg.Server.Port, defaultCfg.Server.Port)
	}
}
