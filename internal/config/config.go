package config

import (
	"fmt"
	"time"
)

// Config represents the complete Socketeer configuration
type Config struct {
	Parser    ParserConfig    `yaml:"parser" json:"parser"`
	Generator GeneratorConfig `yaml:"generator" json:"generator"`
	Server    ServerConfig    `yaml:"server" json:"server"`
	Output    OutputConfig    `yaml:"output" json:"output"`
}

// ParserConfig holds parser settings
type ParserConfig struct {
	SourceDir       string   `yaml:"source_dir" json:"source_dir"`
	ExcludePatterns []string `yaml:"exclude_patterns" json:"exclude_patterns"`
	IncludePatterns []string `yaml:"include_patterns" json:"include_patterns"`
	MaxDepth        int      `yaml:"max_depth" json:"max_depth"`
	Concurrency     int      `yaml:"concurrency" json:"concurrency"`
}

// GeneratorConfig holds generator settings
type GeneratorConfig struct {
	Format          string       `yaml:"format" json:"format"` // openapi, websocket, both
	IncludeExamples bool         `yaml:"include_examples" json:"include_examples"`
	PrettyPrint     bool         `yaml:"pretty_print" json:"pretty_print"`
	Servers         []ServerInfo `yaml:"servers" json:"servers"`
	Info            APIInfo      `yaml:"info" json:"info"`
}

// ServerInfo represents a server configuration for the API spec
type ServerInfo struct {
	URL         string `yaml:"url" json:"url"`
	Description string `yaml:"description" json:"description"`
}

// APIInfo represents API metadata
type APIInfo struct {
	Title       string  `yaml:"title" json:"title"`
	Version     string  `yaml:"version" json:"version"`
	Description string  `yaml:"description" json:"description"`
	Contact     Contact `yaml:"contact" json:"contact"`
	License     License `yaml:"license" json:"license"`
}

// Contact represents contact information
type Contact struct {
	Name  string `yaml:"name" json:"name"`
	Email string `yaml:"email" json:"email"`
	URL   string `yaml:"url" json:"url"`
}

// License represents license information
type License struct {
	Name string `yaml:"name" json:"name"`
	URL  string `yaml:"url" json:"url"`
}

// ServerConfig holds server settings
type ServerConfig struct {
	Port             int           `yaml:"port" json:"port"`
	Host             string        `yaml:"host" json:"host"`
	StaticDir        string        `yaml:"static_dir" json:"static_dir"`
	SpecPath         string        `yaml:"spec_path" json:"spec_path"`
	EnableCORS       bool          `yaml:"enable_cors" json:"enable_cors"`
	EnablePlayground bool          `yaml:"enable_playground" json:"enable_playground"`
	ReadTimeout      time.Duration `yaml:"read_timeout" json:"read_timeout"`
	WriteTimeout     time.Duration `yaml:"write_timeout" json:"write_timeout"`
	TLS              *TLSConfig    `yaml:"tls" json:"tls"`
}

// TLSConfig holds TLS configuration
type TLSConfig struct {
	Enabled  bool   `yaml:"enabled" json:"enabled"`
	CertFile string `yaml:"cert_file" json:"cert_file"`
	KeyFile  string `yaml:"key_file" json:"key_file"`
}

// OutputConfig holds output settings
type OutputConfig struct {
	Directory   string `yaml:"directory" json:"directory"`
	OpenAPIFile string `yaml:"openapi_file" json:"openapi_file"`
	WSSpecFile  string `yaml:"ws_spec_file" json:"ws_spec_file"`
	Format      string `yaml:"format" json:"format"` // yaml, json, both
}

// Validate validates the configuration
func (c *Config) Validate() error {
	if err := c.Parser.Validate(); err != nil {
		return fmt.Errorf("parser config: %w", err)
	}
	if err := c.Generator.Validate(); err != nil {
		return fmt.Errorf("generator config: %w", err)
	}
	if err := c.Server.Validate(); err != nil {
		return fmt.Errorf("server config: %w", err)
	}
	if err := c.Output.Validate(); err != nil {
		return fmt.Errorf("output config: %w", err)
	}
	return nil
}

// Validate validates parser configuration
func (pc *ParserConfig) Validate() error {
	if pc.SourceDir == "" {
		return fmt.Errorf("source_dir cannot be empty")
	}
	if pc.MaxDepth < 0 {
		return fmt.Errorf("max_depth cannot be negative")
	}
	if pc.Concurrency < 0 {
		return fmt.Errorf("concurrency cannot be negative")
	}
	return nil
}

// Validate validates generator configuration
func (gc *GeneratorConfig) Validate() error {
	validFormats := map[string]bool{
		"openapi":   true,
		"websocket": true,
		"both":      true,
	}
	if gc.Format != "" && !validFormats[gc.Format] {
		return fmt.Errorf("invalid format: %s (must be openapi, websocket, or both)", gc.Format)
	}
	return nil
}

// Validate validates server configuration
func (sc *ServerConfig) Validate() error {
	if sc.Port < 0 || sc.Port > 65535 {
		return fmt.Errorf("port must be between 0 and 65535")
	}
	if sc.TLS != nil && sc.TLS.Enabled {
		if sc.TLS.CertFile == "" {
			return fmt.Errorf("tls cert_file is required when TLS is enabled")
		}
		if sc.TLS.KeyFile == "" {
			return fmt.Errorf("tls key_file is required when TLS is enabled")
		}
	}
	return nil
}

// Validate validates output configuration
func (oc *OutputConfig) Validate() error {
	if oc.Directory == "" {
		return fmt.Errorf("directory cannot be empty")
	}
	validFormats := map[string]bool{
		"yaml": true,
		"json": true,
		"both": true,
	}
	if oc.Format != "" && !validFormats[oc.Format] {
		return fmt.Errorf("invalid format: %s (must be yaml, json, or both)", oc.Format)
	}
	return nil
}

// DefaultConfig returns a configuration with default values
func DefaultConfig() *Config {
	return &Config{
		Parser: ParserConfig{
			SourceDir:       "./",
			ExcludePatterns: []string{"vendor", "node_modules", ".git"},
			IncludePatterns: []string{"**/*.go"},
			MaxDepth:        10,
			Concurrency:     4,
		},
		Generator: GeneratorConfig{
			Format:          "both",
			IncludeExamples: true,
			PrettyPrint:     true,
			Info: APIInfo{
				Title:   "API Documentation",
				Version: "1.0.0",
			},
		},
		Server: ServerConfig{
			Port:             8080,
			Host:             "localhost",
			StaticDir:        "wsdocs",
			EnableCORS:       true,
			EnablePlayground: true,
			ReadTimeout:      30 * time.Second,
			WriteTimeout:     30 * time.Second,
		},
		Output: OutputConfig{
			Directory:   "wsdocs",
			OpenAPIFile: "openapi.yaml",
			WSSpecFile:  "wsapi.yaml",
			Format:      "yaml",
		},
	}
}
