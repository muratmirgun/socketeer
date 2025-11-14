package output

import (
	"encoding/json"
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// Writer handles writing specifications to files
type Writer struct {
	prettyPrint bool
}

// NewWriter creates a new output writer
func NewWriter(prettyPrint bool) *Writer {
	return &Writer{
		prettyPrint: prettyPrint,
	}
}

// WriteYAML writes data to a YAML file
func (w *Writer) WriteYAML(path string, data interface{}) error {
	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer file.Close()

	encoder := yaml.NewEncoder(file)
	if w.prettyPrint {
		encoder.SetIndent(2)
	}
	defer encoder.Close()

	if err := encoder.Encode(data); err != nil {
		return fmt.Errorf("failed to encode YAML: %w", err)
	}

	return nil
}

// WriteJSON writes data to a JSON file
func (w *Writer) WriteJSON(path string, data interface{}) error {
	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	if w.prettyPrint {
		encoder.SetIndent("", "  ")
	}

	if err := encoder.Encode(data); err != nil {
		return fmt.Errorf("failed to encode JSON: %w", err)
	}

	return nil
}
