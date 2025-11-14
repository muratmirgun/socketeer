package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	// Environment variable prefix
	envPrefix = "SOCKETEER_"
)

// EnvLoader loads configuration from environment variables
type EnvLoader struct{}

// NewEnvLoader creates a new environment variable loader
func NewEnvLoader() *EnvLoader {
	return &EnvLoader{}
}

// Load loads configuration from environment variables
// Environment variables follow the pattern: SOCKETEER_<SECTION>_<KEY>
// For example: SOCKETEER_PARSER_SOURCE_DIR, SOCKETEER_SERVER_PORT
func (e *EnvLoader) Load() (*Config, error) {
	cfg := &Config{}

	// Load Parser config
	if val := os.Getenv(envPrefix + "PARSER_SOURCE_DIR"); val != "" {
		cfg.Parser.SourceDir = val
	}
	if val := os.Getenv(envPrefix + "PARSER_EXCLUDE_PATTERNS"); val != "" {
		cfg.Parser.ExcludePatterns = strings.Split(val, ",")
	}
	if val := os.Getenv(envPrefix + "PARSER_INCLUDE_PATTERNS"); val != "" {
		cfg.Parser.IncludePatterns = strings.Split(val, ",")
	}
	if val := os.Getenv(envPrefix + "PARSER_MAX_DEPTH"); val != "" {
		if intVal, err := strconv.Atoi(val); err == nil {
			cfg.Parser.MaxDepth = intVal
		}
	}
	if val := os.Getenv(envPrefix + "PARSER_CONCURRENCY"); val != "" {
		if intVal, err := strconv.Atoi(val); err == nil {
			cfg.Parser.Concurrency = intVal
		}
	}

	// Load Generator config
	if val := os.Getenv(envPrefix + "GENERATOR_FORMAT"); val != "" {
		cfg.Generator.Format = val
	}
	if val := os.Getenv(envPrefix + "GENERATOR_INCLUDE_EXAMPLES"); val != "" {
		cfg.Generator.IncludeExamples = parseBool(val)
	}
	if val := os.Getenv(envPrefix + "GENERATOR_PRETTY_PRINT"); val != "" {
		cfg.Generator.PrettyPrint = parseBool(val)
	}
	if val := os.Getenv(envPrefix + "GENERATOR_INFO_TITLE"); val != "" {
		cfg.Generator.Info.Title = val
	}
	if val := os.Getenv(envPrefix + "GENERATOR_INFO_VERSION"); val != "" {
		cfg.Generator.Info.Version = val
	}
	if val := os.Getenv(envPrefix + "GENERATOR_INFO_DESCRIPTION"); val != "" {
		cfg.Generator.Info.Description = val
	}
	if val := os.Getenv(envPrefix + "GENERATOR_INFO_CONTACT_NAME"); val != "" {
		cfg.Generator.Info.Contact.Name = val
	}
	if val := os.Getenv(envPrefix + "GENERATOR_INFO_CONTACT_EMAIL"); val != "" {
		cfg.Generator.Info.Contact.Email = val
	}
	if val := os.Getenv(envPrefix + "GENERATOR_INFO_CONTACT_URL"); val != "" {
		cfg.Generator.Info.Contact.URL = val
	}
	if val := os.Getenv(envPrefix + "GENERATOR_INFO_LICENSE_NAME"); val != "" {
		cfg.Generator.Info.License.Name = val
	}
	if val := os.Getenv(envPrefix + "GENERATOR_INFO_LICENSE_URL"); val != "" {
		cfg.Generator.Info.License.URL = val
	}

	// Load Server config
	if val := os.Getenv(envPrefix + "SERVER_PORT"); val != "" {
		if intVal, err := strconv.Atoi(val); err == nil {
			cfg.Server.Port = intVal
		}
	}
	// Support legacy SOCKETEER_PORT for backward compatibility
	if val := os.Getenv(envPrefix + "PORT"); val != "" && cfg.Server.Port == 0 {
		if intVal, err := strconv.Atoi(val); err == nil {
			cfg.Server.Port = intVal
		}
	}
	if val := os.Getenv(envPrefix + "SERVER_HOST"); val != "" {
		cfg.Server.Host = val
	}
	if val := os.Getenv(envPrefix + "SERVER_STATIC_DIR"); val != "" {
		cfg.Server.StaticDir = val
	}
	if val := os.Getenv(envPrefix + "SERVER_SPEC_PATH"); val != "" {
		cfg.Server.SpecPath = val
	}
	if val := os.Getenv(envPrefix + "SERVER_ENABLE_CORS"); val != "" {
		cfg.Server.EnableCORS = parseBool(val)
	}
	if val := os.Getenv(envPrefix + "SERVER_ENABLE_PLAYGROUND"); val != "" {
		cfg.Server.EnablePlayground = parseBool(val)
	}
	if val := os.Getenv(envPrefix + "SERVER_READ_TIMEOUT"); val != "" {
		if duration, err := time.ParseDuration(val); err == nil {
			cfg.Server.ReadTimeout = duration
		}
	}
	if val := os.Getenv(envPrefix + "SERVER_WRITE_TIMEOUT"); val != "" {
		if duration, err := time.ParseDuration(val); err == nil {
			cfg.Server.WriteTimeout = duration
		}
	}
	if val := os.Getenv(envPrefix + "SERVER_TLS_ENABLED"); val != "" {
		if parseBool(val) {
			if cfg.Server.TLS == nil {
				cfg.Server.TLS = &TLSConfig{}
			}
			cfg.Server.TLS.Enabled = true
		}
	}
	if val := os.Getenv(envPrefix + "SERVER_TLS_CERT_FILE"); val != "" {
		if cfg.Server.TLS == nil {
			cfg.Server.TLS = &TLSConfig{}
		}
		cfg.Server.TLS.CertFile = val
	}
	if val := os.Getenv(envPrefix + "SERVER_TLS_KEY_FILE"); val != "" {
		if cfg.Server.TLS == nil {
			cfg.Server.TLS = &TLSConfig{}
		}
		cfg.Server.TLS.KeyFile = val
	}

	// Load Output config
	if val := os.Getenv(envPrefix + "OUTPUT_DIRECTORY"); val != "" {
		cfg.Output.Directory = val
	}
	if val := os.Getenv(envPrefix + "OUTPUT_OPENAPI_FILE"); val != "" {
		cfg.Output.OpenAPIFile = val
	}
	if val := os.Getenv(envPrefix + "OUTPUT_WS_SPEC_FILE"); val != "" {
		cfg.Output.WSSpecFile = val
	}
	if val := os.Getenv(envPrefix + "OUTPUT_FORMAT"); val != "" {
		cfg.Output.Format = val
	}

	return cfg, nil
}

// ApplyEnv applies environment variable overrides to an existing config
func (e *EnvLoader) ApplyEnv(cfg *Config) (*Config, error) {
	envCfg, err := e.Load()
	if err != nil {
		return nil, err
	}

	// Merge environment config into the provided config
	loader := NewLoader()
	return loader.mergeConfigs(cfg, envCfg), nil
}

// parseBool parses a boolean value from a string
// Accepts: true, false, 1, 0, yes, no, on, off (case-insensitive)
func parseBool(val string) bool {
	val = strings.ToLower(strings.TrimSpace(val))
	switch val {
	case "true", "1", "yes", "on":
		return true
	case "false", "0", "no", "off":
		return false
	default:
		return false
	}
}

// GetEnvVarName returns the environment variable name for a given config path
// For example: "parser.source_dir" -> "SOCKETEER_PARSER_SOURCE_DIR"
func GetEnvVarName(path string) string {
	parts := strings.Split(path, ".")
	for i, part := range parts {
		parts[i] = strings.ToUpper(strings.ReplaceAll(part, "-", "_"))
	}
	return envPrefix + strings.Join(parts, "_")
}

// ListEnvVars returns a list of all supported environment variables with descriptions
func ListEnvVars() []EnvVarInfo {
	return []EnvVarInfo{
		// Parser
		{Name: "SOCKETEER_PARSER_SOURCE_DIR", Description: "Source directory to scan for Go files", Example: "./"},
		{Name: "SOCKETEER_PARSER_EXCLUDE_PATTERNS", Description: "Comma-separated list of patterns to exclude", Example: "vendor,node_modules"},
		{Name: "SOCKETEER_PARSER_INCLUDE_PATTERNS", Description: "Comma-separated list of patterns to include", Example: "**/*.go"},
		{Name: "SOCKETEER_PARSER_MAX_DEPTH", Description: "Maximum depth for type resolution", Example: "10"},
		{Name: "SOCKETEER_PARSER_CONCURRENCY", Description: "Number of concurrent workers", Example: "4"},

		// Generator
		{Name: "SOCKETEER_GENERATOR_FORMAT", Description: "Output format (openapi, websocket, both)", Example: "both"},
		{Name: "SOCKETEER_GENERATOR_INCLUDE_EXAMPLES", Description: "Include examples in output", Example: "true"},
		{Name: "SOCKETEER_GENERATOR_PRETTY_PRINT", Description: "Pretty print output", Example: "true"},
		{Name: "SOCKETEER_GENERATOR_INFO_TITLE", Description: "API title", Example: "My API"},
		{Name: "SOCKETEER_GENERATOR_INFO_VERSION", Description: "API version", Example: "1.0.0"},
		{Name: "SOCKETEER_GENERATOR_INFO_DESCRIPTION", Description: "API description", Example: "My API description"},

		// Server
		{Name: "SOCKETEER_SERVER_PORT", Description: "Server port", Example: "8080"},
		{Name: "SOCKETEER_PORT", Description: "Server port (legacy)", Example: "8080"},
		{Name: "SOCKETEER_SERVER_HOST", Description: "Server host", Example: "localhost"},
		{Name: "SOCKETEER_SERVER_STATIC_DIR", Description: "Static files directory", Example: "wsdocs"},
		{Name: "SOCKETEER_SERVER_SPEC_PATH", Description: "Spec file path", Example: "wsdocs/wsapi.yaml"},
		{Name: "SOCKETEER_SERVER_ENABLE_CORS", Description: "Enable CORS", Example: "true"},
		{Name: "SOCKETEER_SERVER_ENABLE_PLAYGROUND", Description: "Enable playground", Example: "true"},
		{Name: "SOCKETEER_SERVER_READ_TIMEOUT", Description: "Read timeout duration", Example: "30s"},
		{Name: "SOCKETEER_SERVER_WRITE_TIMEOUT", Description: "Write timeout duration", Example: "30s"},
		{Name: "SOCKETEER_SERVER_TLS_ENABLED", Description: "Enable TLS", Example: "false"},
		{Name: "SOCKETEER_SERVER_TLS_CERT_FILE", Description: "TLS certificate file", Example: "cert.pem"},
		{Name: "SOCKETEER_SERVER_TLS_KEY_FILE", Description: "TLS key file", Example: "key.pem"},

		// Output
		{Name: "SOCKETEER_OUTPUT_DIRECTORY", Description: "Output directory", Example: "wsdocs"},
		{Name: "SOCKETEER_OUTPUT_OPENAPI_FILE", Description: "OpenAPI output file", Example: "openapi.yaml"},
		{Name: "SOCKETEER_OUTPUT_WS_SPEC_FILE", Description: "WebSocket spec output file", Example: "wsapi.yaml"},
		{Name: "SOCKETEER_OUTPUT_FORMAT", Description: "Output format (yaml, json, both)", Example: "yaml"},
	}
}

// EnvVarInfo contains information about an environment variable
type EnvVarInfo struct {
	Name        string
	Description string
	Example     string
}

// PrintEnvVars prints all supported environment variables
func PrintEnvVars() {
	vars := ListEnvVars()
	fmt.Println("Supported Environment Variables:")
	fmt.Println()
	for _, v := range vars {
		fmt.Printf("  %s\n", v.Name)
		fmt.Printf("    %s\n", v.Description)
		fmt.Printf("    Example: %s\n", v.Example)
		fmt.Println()
	}
}
