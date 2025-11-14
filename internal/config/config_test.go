package config

import (
	"testing"
	"time"
)

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()

	if cfg == nil {
		t.Fatal("DefaultConfig() returned nil")
	}

	// Test Parser defaults
	if cfg.Parser.SourceDir != "./" {
		t.Errorf("Parser.SourceDir = %s, want ./", cfg.Parser.SourceDir)
	}
	if cfg.Parser.Concurrency != 4 {
		t.Errorf("Parser.Concurrency = %d, want 4", cfg.Parser.Concurrency)
	}
	if cfg.Parser.MaxDepth != 10 {
		t.Errorf("Parser.MaxDepth = %d, want 10", cfg.Parser.MaxDepth)
	}

	// Test Generator defaults
	if cfg.Generator.Format != "both" {
		t.Errorf("Generator.Format = %s, want both", cfg.Generator.Format)
	}
	if !cfg.Generator.IncludeExamples {
		t.Error("Generator.IncludeExamples = false, want true")
	}

	// Test Server defaults
	if cfg.Server.Port != 8080 {
		t.Errorf("Server.Port = %d, want 8080", cfg.Server.Port)
	}
	if cfg.Server.Host != "localhost" {
		t.Errorf("Server.Host = %s, want localhost", cfg.Server.Host)
	}

	// Test Output defaults
	if cfg.Output.Directory != "wsdocs" {
		t.Errorf("Output.Directory = %s, want wsdocs", cfg.Output.Directory)
	}
}

func TestConfig_Validate(t *testing.T) {
	tests := []struct {
		name    string
		config  *Config
		wantErr bool
	}{
		{
			name:    "valid default config",
			config:  DefaultConfig(),
			wantErr: false,
		},
		{
			name: "empty source dir",
			config: &Config{
				Parser: ParserConfig{
					SourceDir: "",
				},
				Generator: GeneratorConfig{Format: "both"},
				Server:    ServerConfig{Port: 8080},
				Output:    OutputConfig{Directory: "out", Format: "yaml"},
			},
			wantErr: true,
		},
		{
			name: "invalid port",
			config: &Config{
				Parser:    ParserConfig{SourceDir: "./"},
				Generator: GeneratorConfig{Format: "both"},
				Server:    ServerConfig{Port: 99999},
				Output:    OutputConfig{Directory: "out", Format: "yaml"},
			},
			wantErr: true,
		},
		{
			name: "invalid generator format",
			config: &Config{
				Parser:    ParserConfig{SourceDir: "./"},
				Generator: GeneratorConfig{Format: "invalid"},
				Server:    ServerConfig{Port: 8080},
				Output:    OutputConfig{Directory: "out", Format: "yaml"},
			},
			wantErr: true,
		},
		{
			name: "invalid output format",
			config: &Config{
				Parser:    ParserConfig{SourceDir: "./"},
				Generator: GeneratorConfig{Format: "both"},
				Server:    ServerConfig{Port: 8080},
				Output:    OutputConfig{Directory: "out", Format: "invalid"},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Config.Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestParserConfig_Validate(t *testing.T) {
	tests := []struct {
		name    string
		config  ParserConfig
		wantErr bool
	}{
		{
			name: "valid config",
			config: ParserConfig{
				SourceDir:   "./",
				MaxDepth:    10,
				Concurrency: 4,
			},
			wantErr: false,
		},
		{
			name: "empty source dir",
			config: ParserConfig{
				SourceDir: "",
			},
			wantErr: true,
		},
		{
			name: "negative max depth",
			config: ParserConfig{
				SourceDir: "./",
				MaxDepth:  -1,
			},
			wantErr: true,
		},
		{
			name: "negative concurrency",
			config: ParserConfig{
				SourceDir:   "./",
				Concurrency: -1,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("ParserConfig.Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestServerConfig_Validate(t *testing.T) {
	tests := []struct {
		name    string
		config  ServerConfig
		wantErr bool
	}{
		{
			name: "valid config",
			config: ServerConfig{
				Port: 8080,
				Host: "localhost",
			},
			wantErr: false,
		},
		{
			name: "port too low",
			config: ServerConfig{
				Port: -1,
			},
			wantErr: true,
		},
		{
			name: "port too high",
			config: ServerConfig{
				Port: 70000,
			},
			wantErr: true,
		},
		{
			name: "TLS enabled without cert",
			config: ServerConfig{
				Port: 8080,
				TLS: &TLSConfig{
					Enabled: true,
					KeyFile: "key.pem",
				},
			},
			wantErr: true,
		},
		{
			name: "TLS enabled without key",
			config: ServerConfig{
				Port: 8080,
				TLS: &TLSConfig{
					Enabled:  true,
					CertFile: "cert.pem",
				},
			},
			wantErr: true,
		},
		{
			name: "TLS enabled with cert and key",
			config: ServerConfig{
				Port: 8080,
				TLS: &TLSConfig{
					Enabled:  true,
					CertFile: "cert.pem",
					KeyFile:  "key.pem",
				},
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("ServerConfig.Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestOutputConfig_Validate(t *testing.T) {
	tests := []struct {
		name    string
		config  OutputConfig
		wantErr bool
	}{
		{
			name: "valid config",
			config: OutputConfig{
				Directory: "out",
				Format:    "yaml",
			},
			wantErr: false,
		},
		{
			name: "empty directory",
			config: OutputConfig{
				Directory: "",
			},
			wantErr: true,
		},
		{
			name: "invalid format",
			config: OutputConfig{
				Directory: "out",
				Format:    "xml",
			},
			wantErr: true,
		},
		{
			name: "valid both format",
			config: OutputConfig{
				Directory: "out",
				Format:    "both",
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("OutputConfig.Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestTLSConfig(t *testing.T) {
	cfg := &ServerConfig{
		Port: 8443,
		TLS: &TLSConfig{
			Enabled:  true,
			CertFile: "cert.pem",
			KeyFile:  "key.pem",
		},
	}

	if err := cfg.Validate(); err != nil {
		t.Errorf("Valid TLS config failed validation: %v", err)
	}
}

func TestTimeoutConfig(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Server.ReadTimeout = 60 * time.Second
	cfg.Server.WriteTimeout = 60 * time.Second

	if cfg.Server.ReadTimeout != 60*time.Second {
		t.Errorf("ReadTimeout = %v, want 60s", cfg.Server.ReadTimeout)
	}
	if cfg.Server.WriteTimeout != 60*time.Second {
		t.Errorf("WriteTimeout = %v, want 60s", cfg.Server.WriteTimeout)
	}
}
