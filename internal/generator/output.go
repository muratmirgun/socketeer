package generator

import (
	"encoding/json"
	"fmt"

	"gopkg.in/yaml.v3"
)

// OutputFormat represents the output format
type OutputFormat string

const (
	FormatJSON OutputFormat = "json"
	FormatYAML OutputFormat = "yaml"
)

// OutputOptions holds options for output formatting
type OutputOptions struct {
	Format      OutputFormat
	PrettyPrint bool
	Indent      string
}

// DefaultOutputOptions returns default output options
func DefaultOutputOptions() OutputOptions {
	return OutputOptions{
		Format:      FormatYAML,
		PrettyPrint: true,
		Indent:      "  ",
	}
}

// Marshal marshals the OpenAPI spec to the specified format
func Marshal(spec *OpenAPISpec, options OutputOptions) ([]byte, error) {
	if spec == nil {
		return nil, fmt.Errorf("spec is nil")
	}

	switch options.Format {
	case FormatJSON:
		return marshalJSON(spec, options)
	case FormatYAML:
		return marshalYAML(spec, options)
	default:
		return nil, fmt.Errorf("unsupported format: %s", options.Format)
	}
}

// marshalJSON marshals the spec to JSON
func marshalJSON(spec *OpenAPISpec, options OutputOptions) ([]byte, error) {
	if options.PrettyPrint {
		return json.MarshalIndent(spec, "", options.Indent)
	}
	return json.Marshal(spec)
}

// marshalYAML marshals the spec to YAML
func marshalYAML(spec *OpenAPISpec, options OutputOptions) ([]byte, error) {
	encoder := yaml.NewEncoder(nil)
	defer encoder.Close()

	if options.PrettyPrint {
		encoder.SetIndent(len(options.Indent))
	}

	return yaml.Marshal(spec)
}

// MarshalJSON marshals the spec to JSON with default options
func MarshalJSON(spec *OpenAPISpec) ([]byte, error) {
	return marshalJSON(spec, OutputOptions{
		Format:      FormatJSON,
		PrettyPrint: true,
		Indent:      "  ",
	})
}

// MarshalYAML marshals the spec to YAML with default options
func MarshalYAML(spec *OpenAPISpec) ([]byte, error) {
	return marshalYAML(spec, OutputOptions{
		Format:      FormatYAML,
		PrettyPrint: true,
		Indent:      "  ",
	})
}

// MarshalCompact marshals the spec to JSON in compact format
func MarshalCompact(spec *OpenAPISpec) ([]byte, error) {
	return marshalJSON(spec, OutputOptions{
		Format:      FormatJSON,
		PrettyPrint: false,
	})
}

// Unmarshal unmarshals data into an OpenAPI spec
func Unmarshal(data []byte, format OutputFormat) (*OpenAPISpec, error) {
	spec := &OpenAPISpec{}

	switch format {
	case FormatJSON:
		if err := json.Unmarshal(data, spec); err != nil {
			return nil, fmt.Errorf("failed to unmarshal JSON: %w", err)
		}
	case FormatYAML:
		if err := yaml.Unmarshal(data, spec); err != nil {
			return nil, fmt.Errorf("failed to unmarshal YAML: %w", err)
		}
	default:
		return nil, fmt.Errorf("unsupported format: %s", format)
	}

	return spec, nil
}

// UnmarshalJSON unmarshals JSON data into an OpenAPI spec
func UnmarshalJSON(data []byte) (*OpenAPISpec, error) {
	return Unmarshal(data, FormatJSON)
}

// UnmarshalYAML unmarshals YAML data into an OpenAPI spec
func UnmarshalYAML(data []byte) (*OpenAPISpec, error) {
	return Unmarshal(data, FormatYAML)
}
