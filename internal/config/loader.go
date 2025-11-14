package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

const (
	// ProjectConfigFile is the name of the project-level config file
	ProjectConfigFile = ".socketeer.yaml"
	// UserConfigFile is the name of the user-level config file
	UserConfigFile = ".socketeer.yaml"
	// UserConfigDir is the directory for user-level config
	UserConfigDir = ".socketeer"
)

// Loader handles loading configuration from files
type Loader struct {
	projectDir string
	userDir    string
}

// NewLoader creates a new configuration loader
func NewLoader() *Loader {
	homeDir, _ := os.UserHomeDir()
	return &Loader{
		projectDir: ".",
		userDir:    homeDir,
	}
}

// NewLoaderWithDirs creates a new configuration loader with custom directories
func NewLoaderWithDirs(projectDir, userDir string) *Loader {
	return &Loader{
		projectDir: projectDir,
		userDir:    userDir,
	}
}

// Load loads configuration from files with proper precedence
// User-level config is loaded first, then project-level config overrides it
func (l *Loader) Load() (*Config, error) {
	// Start with default config
	cfg := DefaultConfig()

	// Try to load user-level config
	userConfigPath := l.getUserConfigPath()
	if userCfg, err := l.loadFromFile(userConfigPath); err == nil {
		cfg = l.mergeConfigs(cfg, userCfg)
	} else if !os.IsNotExist(err) {
		return nil, fmt.Errorf("failed to load user config from %s: %w", userConfigPath, err)
	}

	// Try to load project-level config (overrides user config)
	projectConfigPath := l.getProjectConfigPath()
	if projectCfg, err := l.loadFromFile(projectConfigPath); err == nil {
		cfg = l.mergeConfigs(cfg, projectCfg)
	} else if !os.IsNotExist(err) {
		return nil, fmt.Errorf("failed to load project config from %s: %w", projectConfigPath, err)
	}

	return cfg, nil
}

// LoadFromFile loads configuration from a specific file
func (l *Loader) LoadFromFile(path string) (*Config, error) {
	return l.loadFromFile(path)
}

// loadFromFile loads configuration from a YAML file
func (l *Loader) loadFromFile(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse YAML: %w", err)
	}

	return &cfg, nil
}

// getProjectConfigPath returns the path to the project-level config file
func (l *Loader) getProjectConfigPath() string {
	return filepath.Join(l.projectDir, ProjectConfigFile)
}

// getUserConfigPath returns the path to the user-level config file
func (l *Loader) getUserConfigPath() string {
	return filepath.Join(l.userDir, UserConfigDir, UserConfigFile)
}

// mergeConfigs merges two configurations, with the override config taking precedence
func (l *Loader) mergeConfigs(base, override *Config) *Config {
	result := *base

	// Merge Parser config
	if override.Parser.SourceDir != "" {
		result.Parser.SourceDir = override.Parser.SourceDir
	}
	if len(override.Parser.ExcludePatterns) > 0 {
		result.Parser.ExcludePatterns = override.Parser.ExcludePatterns
	}
	if len(override.Parser.IncludePatterns) > 0 {
		result.Parser.IncludePatterns = override.Parser.IncludePatterns
	}
	if override.Parser.MaxDepth > 0 {
		result.Parser.MaxDepth = override.Parser.MaxDepth
	}
	if override.Parser.Concurrency > 0 {
		result.Parser.Concurrency = override.Parser.Concurrency
	}

	// Merge Generator config
	if override.Generator.Format != "" {
		result.Generator.Format = override.Generator.Format
	}
	result.Generator.IncludeExamples = override.Generator.IncludeExamples
	result.Generator.PrettyPrint = override.Generator.PrettyPrint
	if len(override.Generator.Servers) > 0 {
		result.Generator.Servers = override.Generator.Servers
	}
	if override.Generator.Info.Title != "" {
		result.Generator.Info.Title = override.Generator.Info.Title
	}
	if override.Generator.Info.Version != "" {
		result.Generator.Info.Version = override.Generator.Info.Version
	}
	if override.Generator.Info.Description != "" {
		result.Generator.Info.Description = override.Generator.Info.Description
	}
	if override.Generator.Info.Contact.Name != "" || override.Generator.Info.Contact.Email != "" || override.Generator.Info.Contact.URL != "" {
		result.Generator.Info.Contact = override.Generator.Info.Contact
	}
	if override.Generator.Info.License.Name != "" {
		result.Generator.Info.License = override.Generator.Info.License
	}

	// Merge Server config
	if override.Server.Port > 0 {
		result.Server.Port = override.Server.Port
	}
	if override.Server.Host != "" {
		result.Server.Host = override.Server.Host
	}
	if override.Server.StaticDir != "" {
		result.Server.StaticDir = override.Server.StaticDir
	}
	if override.Server.SpecPath != "" {
		result.Server.SpecPath = override.Server.SpecPath
	}
	result.Server.EnableCORS = override.Server.EnableCORS
	result.Server.EnablePlayground = override.Server.EnablePlayground
	if override.Server.ReadTimeout > 0 {
		result.Server.ReadTimeout = override.Server.ReadTimeout
	}
	if override.Server.WriteTimeout > 0 {
		result.Server.WriteTimeout = override.Server.WriteTimeout
	}
	if override.Server.TLS != nil {
		result.Server.TLS = override.Server.TLS
	}

	// Merge Output config
	if override.Output.Directory != "" {
		result.Output.Directory = override.Output.Directory
	}
	if override.Output.OpenAPIFile != "" {
		result.Output.OpenAPIFile = override.Output.OpenAPIFile
	}
	if override.Output.WSSpecFile != "" {
		result.Output.WSSpecFile = override.Output.WSSpecFile
	}
	if override.Output.Format != "" {
		result.Output.Format = override.Output.Format
	}

	return &result
}

// SaveToFile saves configuration to a YAML file
func SaveToFile(cfg *Config, path string) error {
	data, err := yaml.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	// Create directory if it doesn't exist
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	return nil
}
