package generator

import (
	"encoding/json"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestMarshalJSON(t *testing.T) {
	spec := &OpenAPISpec{
		OpenAPI: "3.0.0",
		Info: Info{
			Title:   "Test API",
			Version: "1.0.0",
		},
		Paths: map[string]*PathItem{
			"/users": {
				Get: &Operation{
					Summary: "Get users",
					Responses: map[string]*Response{
						"200": {
							Description: "Success",
						},
					},
				},
			},
		},
	}

	data, err := MarshalJSON(spec)
	if err != nil {
		t.Fatalf("MarshalJSON() error = %v", err)
	}

	if len(data) == 0 {
		t.Error("MarshalJSON() returned empty data")
	}

	// Verify it's valid JSON
	var result map[string]interface{}
	if err := json.Unmarshal(data, &result); err != nil {
		t.Errorf("MarshalJSON() produced invalid JSON: %v", err)
	}

	// Verify it's pretty-printed (contains newlines)
	if !strings.Contains(string(data), "\n") {
		t.Error("MarshalJSON() should produce pretty-printed output")
	}
}

func TestMarshalYAML(t *testing.T) {
	spec := &OpenAPISpec{
		OpenAPI: "3.0.0",
		Info: Info{
			Title:   "Test API",
			Version: "1.0.0",
		},
		Paths: map[string]*PathItem{
			"/users": {
				Get: &Operation{
					Summary: "Get users",
					Responses: map[string]*Response{
						"200": {
							Description: "Success",
						},
					},
				},
			},
		},
	}

	data, err := MarshalYAML(spec)
	if err != nil {
		t.Fatalf("MarshalYAML() error = %v", err)
	}

	if len(data) == 0 {
		t.Error("MarshalYAML() returned empty data")
	}

	// Verify it's valid YAML
	var result map[string]interface{}
	if err := yaml.Unmarshal(data, &result); err != nil {
		t.Errorf("MarshalYAML() produced invalid YAML: %v", err)
	}

	// Verify it contains expected fields
	yamlStr := string(data)
	if !strings.Contains(yamlStr, "openapi:") {
		t.Error("MarshalYAML() should contain 'openapi:' field")
	}
	if !strings.Contains(yamlStr, "info:") {
		t.Error("MarshalYAML() should contain 'info:' field")
	}
}

func TestMarshalCompact(t *testing.T) {
	spec := &OpenAPISpec{
		OpenAPI: "3.0.0",
		Info: Info{
			Title:   "Test API",
			Version: "1.0.0",
		},
		Paths: map[string]*PathItem{},
	}

	data, err := MarshalCompact(spec)
	if err != nil {
		t.Fatalf("MarshalCompact() error = %v", err)
	}

	if len(data) == 0 {
		t.Error("MarshalCompact() returned empty data")
	}

	// Verify it's compact (no unnecessary whitespace)
	if strings.Contains(string(data), "\n  ") {
		t.Error("MarshalCompact() should produce compact output without indentation")
	}
}

func TestMarshal(t *testing.T) {
	spec := &OpenAPISpec{
		OpenAPI: "3.0.0",
		Info: Info{
			Title:   "Test API",
			Version: "1.0.0",
		},
		Paths: map[string]*PathItem{},
	}

	tests := []struct {
		name    string
		options OutputOptions
		wantErr bool
	}{
		{
			name: "JSON format",
			options: OutputOptions{
				Format:      FormatJSON,
				PrettyPrint: true,
				Indent:      "  ",
			},
			wantErr: false,
		},
		{
			name: "YAML format",
			options: OutputOptions{
				Format:      FormatYAML,
				PrettyPrint: true,
				Indent:      "  ",
			},
			wantErr: false,
		},
		{
			name: "unsupported format",
			options: OutputOptions{
				Format: "xml",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data, err := Marshal(spec, tt.options)

			if (err != nil) != tt.wantErr {
				t.Errorf("Marshal() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr && len(data) == 0 {
				t.Error("Marshal() returned empty data")
			}
		})
	}
}

func TestUnmarshalJSON(t *testing.T) {
	jsonData := `{
		"openapi": "3.0.0",
		"info": {
			"title": "Test API",
			"version": "1.0.0"
		},
		"paths": {}
	}`

	spec, err := UnmarshalJSON([]byte(jsonData))
	if err != nil {
		t.Fatalf("UnmarshalJSON() error = %v", err)
	}

	if spec == nil {
		t.Fatal("UnmarshalJSON() returned nil")
	}

	if spec.OpenAPI != "3.0.0" {
		t.Errorf("OpenAPI = %v, want 3.0.0", spec.OpenAPI)
	}

	if spec.Info.Title != "Test API" {
		t.Errorf("Info.Title = %v, want Test API", spec.Info.Title)
	}
}

func TestUnmarshalYAML(t *testing.T) {
	yamlData := `
openapi: 3.0.0
info:
  title: Test API
  version: 1.0.0
paths: {}
`

	spec, err := UnmarshalYAML([]byte(yamlData))
	if err != nil {
		t.Fatalf("UnmarshalYAML() error = %v", err)
	}

	if spec == nil {
		t.Fatal("UnmarshalYAML() returned nil")
	}

	if spec.OpenAPI != "3.0.0" {
		t.Errorf("OpenAPI = %v, want 3.0.0", spec.OpenAPI)
	}

	if spec.Info.Title != "Test API" {
		t.Errorf("Info.Title = %v, want Test API", spec.Info.Title)
	}
}

func TestUnmarshal(t *testing.T) {
	tests := []struct {
		name    string
		data    string
		format  OutputFormat
		wantErr bool
	}{
		{
			name: "valid JSON",
			data: `{
				"openapi": "3.0.0",
				"info": {"title": "Test", "version": "1.0.0"},
				"paths": {}
			}`,
			format:  FormatJSON,
			wantErr: false,
		},
		{
			name: "valid YAML",
			data: `
openapi: 3.0.0
info:
  title: Test
  version: 1.0.0
paths: {}
`,
			format:  FormatYAML,
			wantErr: false,
		},
		{
			name:    "invalid JSON",
			data:    `{invalid json}`,
			format:  FormatJSON,
			wantErr: true,
		},
		{
			name:    "invalid YAML",
			data:    `invalid: yaml: data:`,
			format:  FormatYAML,
			wantErr: true,
		},
		{
			name:    "unsupported format",
			data:    `data`,
			format:  "xml",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			spec, err := Unmarshal([]byte(tt.data), tt.format)

			if (err != nil) != tt.wantErr {
				t.Errorf("Unmarshal() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr && spec == nil {
				t.Error("Unmarshal() returned nil spec")
			}
		})
	}
}

func TestRoundTrip(t *testing.T) {
	original := &OpenAPISpec{
		OpenAPI: "3.0.0",
		Info: Info{
			Title:       "Test API",
			Version:     "1.0.0",
			Description: "A test API",
		},
		Paths: map[string]*PathItem{
			"/users": {
				Get: &Operation{
					Summary: "Get users",
					Responses: map[string]*Response{
						"200": {
							Description: "Success",
						},
					},
				},
			},
		},
	}

	tests := []struct {
		name   string
		format OutputFormat
	}{
		{
			name:   "JSON round trip",
			format: FormatJSON,
		},
		{
			name:   "YAML round trip",
			format: FormatYAML,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Marshal
			data, err := Marshal(original, OutputOptions{
				Format:      tt.format,
				PrettyPrint: true,
				Indent:      "  ",
			})
			if err != nil {
				t.Fatalf("Marshal() error = %v", err)
			}

			// Unmarshal
			spec, err := Unmarshal(data, tt.format)
			if err != nil {
				t.Fatalf("Unmarshal() error = %v", err)
			}

			// Verify
			if spec.OpenAPI != original.OpenAPI {
				t.Errorf("OpenAPI = %v, want %v", spec.OpenAPI, original.OpenAPI)
			}
			if spec.Info.Title != original.Info.Title {
				t.Errorf("Info.Title = %v, want %v", spec.Info.Title, original.Info.Title)
			}
			if len(spec.Paths) != len(original.Paths) {
				t.Errorf("got %d paths, want %d", len(spec.Paths), len(original.Paths))
			}
		})
	}
}

func TestDefaultOutputOptions(t *testing.T) {
	opts := DefaultOutputOptions()

	if opts.Format != FormatYAML {
		t.Errorf("Format = %v, want %v", opts.Format, FormatYAML)
	}

	if !opts.PrettyPrint {
		t.Error("PrettyPrint should be true by default")
	}

	if opts.Indent != "  " {
		t.Errorf("Indent = %v, want '  '", opts.Indent)
	}
}

func TestMarshalNilSpec(t *testing.T) {
	_, err := Marshal(nil, DefaultOutputOptions())
	if err == nil {
		t.Error("Marshal() should return error for nil spec")
	}
}
