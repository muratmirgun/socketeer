package config

import (
	"fmt"
)

// Manager manages configuration loading with proper precedence
// Precedence order (lowest to highest): defaults < user config file < project config file < environment variables < CLI flags
type Manager struct {
	loader    *Loader
	envLoader *EnvLoader
}

// NewManager creates a new configuration manager
func NewManager() *Manager {
	return &Manager{
		loader:    NewLoader(),
		envLoader: NewEnvLoader(),
	}
}

// NewManagerWithDirs creates a new configuration manager with custom directories
func NewManagerWithDirs(projectDir, userDir string) *Manager {
	return &Manager{
		loader:    NewLoaderWithDirs(projectDir, userDir),
		envLoader: NewEnvLoader(),
	}
}

// Load loads configuration with proper precedence
// Order: defaults < user config < project config < environment variables < flags
func (m *Manager) Load(flags *FlagConfig) (*Config, error) {
	// Step 1: Load from config files (includes defaults, user config, and project config)
	cfg, err := m.loader.Load()
	if err != nil {
		return nil, fmt.Errorf("failed to load config files: %w", err)
	}

	// Step 2: Apply environment variable overrides
	cfg, err = m.envLoader.ApplyEnv(cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to apply environment variables: %w", err)
	}

	// Step 3: Apply CLI flag overrides
	if flags != nil {
		cfg = m.applyFlags(cfg, flags)
	}

	// Step 4: Validate final configuration
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("configuration validation failed: %w", err)
	}

	return cfg, nil
}

// LoadWithoutFlags loads configuration without CLI flags (file + env only)
func (m *Manager) LoadWithoutFlags() (*Config, error) {
	return m.Load(nil)
}

// applyFlags applies CLI flag overrides to the configuration
func (m *Manager) applyFlags(cfg *Config, flags *FlagConfig) *Config {
	result := *cfg

	// Apply Parser flags
	if flags.Parser.SourceDir != nil && *flags.Parser.SourceDir != "" {
		result.Parser.SourceDir = *flags.Parser.SourceDir
	}
	if flags.Parser.ExcludePatterns != nil && len(*flags.Parser.ExcludePatterns) > 0 {
		result.Parser.ExcludePatterns = *flags.Parser.ExcludePatterns
	}
	if flags.Parser.IncludePatterns != nil && len(*flags.Parser.IncludePatterns) > 0 {
		result.Parser.IncludePatterns = *flags.Parser.IncludePatterns
	}
	if flags.Parser.MaxDepth != nil && *flags.Parser.MaxDepth > 0 {
		result.Parser.MaxDepth = *flags.Parser.MaxDepth
	}
	if flags.Parser.Concurrency != nil && *flags.Parser.Concurrency > 0 {
		result.Parser.Concurrency = *flags.Parser.Concurrency
	}

	// Apply Generator flags
	if flags.Generator.Format != nil && *flags.Generator.Format != "" {
		result.Generator.Format = *flags.Generator.Format
	}
	if flags.Generator.IncludeExamples != nil {
		result.Generator.IncludeExamples = *flags.Generator.IncludeExamples
	}
	if flags.Generator.PrettyPrint != nil {
		result.Generator.PrettyPrint = *flags.Generator.PrettyPrint
	}

	// Apply Server flags
	if flags.Server.Port != nil && *flags.Server.Port > 0 {
		result.Server.Port = *flags.Server.Port
	}
	if flags.Server.Host != nil && *flags.Server.Host != "" {
		result.Server.Host = *flags.Server.Host
	}
	if flags.Server.StaticDir != nil && *flags.Server.StaticDir != "" {
		result.Server.StaticDir = *flags.Server.StaticDir
	}
	if flags.Server.SpecPath != nil && *flags.Server.SpecPath != "" {
		result.Server.SpecPath = *flags.Server.SpecPath
	}
	if flags.Server.EnableCORS != nil {
		result.Server.EnableCORS = *flags.Server.EnableCORS
	}
	if flags.Server.EnablePlayground != nil {
		result.Server.EnablePlayground = *flags.Server.EnablePlayground
	}

	// Apply Output flags
	if flags.Output.Directory != nil && *flags.Output.Directory != "" {
		result.Output.Directory = *flags.Output.Directory
	}
	if flags.Output.OpenAPIFile != nil && *flags.Output.OpenAPIFile != "" {
		result.Output.OpenAPIFile = *flags.Output.OpenAPIFile
	}
	if flags.Output.WSSpecFile != nil && *flags.Output.WSSpecFile != "" {
		result.Output.WSSpecFile = *flags.Output.WSSpecFile
	}
	if flags.Output.Format != nil && *flags.Output.Format != "" {
		result.Output.Format = *flags.Output.Format
	}

	return &result
}

// FlagConfig holds CLI flag values
// Uses pointers to distinguish between unset flags and zero values
type FlagConfig struct {
	Parser    ParserFlags
	Generator GeneratorFlags
	Server    ServerFlags
	Output    OutputFlags
}

// ParserFlags holds parser-related CLI flags
type ParserFlags struct {
	SourceDir       *string
	ExcludePatterns *[]string
	IncludePatterns *[]string
	MaxDepth        *int
	Concurrency     *int
}

// GeneratorFlags holds generator-related CLI flags
type GeneratorFlags struct {
	Format          *string
	IncludeExamples *bool
	PrettyPrint     *bool
}

// ServerFlags holds server-related CLI flags
type ServerFlags struct {
	Port             *int
	Host             *string
	StaticDir        *string
	SpecPath         *string
	EnableCORS       *bool
	EnablePlayground *bool
}

// OutputFlags holds output-related CLI flags
type OutputFlags struct {
	Directory   *string
	OpenAPIFile *string
	WSSpecFile  *string
	Format      *string
}

// NewFlagConfig creates a new FlagConfig with all fields initialized to nil
func NewFlagConfig() *FlagConfig {
	return &FlagConfig{}
}

// ConfigSource represents the source of a configuration value
type ConfigSource int

const (
	SourceDefault ConfigSource = iota
	SourceUserConfig
	SourceProjectConfig
	SourceEnvironment
	SourceFlag
)

func (s ConfigSource) String() string {
	switch s {
	case SourceDefault:
		return "default"
	case SourceUserConfig:
		return "user config"
	case SourceProjectConfig:
		return "project config"
	case SourceEnvironment:
		return "environment"
	case SourceFlag:
		return "flag"
	default:
		return "unknown"
	}
}

// ConfigError represents a configuration error with context
type ConfigError struct {
	Field   string
	Value   interface{}
	Source  ConfigSource
	Message string
}

func (e *ConfigError) Error() string {
	return fmt.Sprintf("config error in %s (from %s): %s", e.Field, e.Source, e.Message)
}

// NewConfigError creates a new configuration error
func NewConfigError(field string, value interface{}, source ConfigSource, message string) *ConfigError {
	return &ConfigError{
		Field:   field,
		Value:   value,
		Source:  source,
		Message: message,
	}
}
