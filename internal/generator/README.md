# OpenAPI 3.0 Generator

This package provides a complete OpenAPI 3.0 specification generator for the Socketeer project.

## Features

### OpenAPI Spec Builder (`openapi.go`)
- Complete OpenAPI 3.0 data structures matching the specification
- Generator that converts parsed REST endpoints to OpenAPI format
- Support for:
  - Info, Contact, License metadata
  - Server configurations
  - Tags organization
  - Path and operation generation for all HTTP methods
  - Parameter handling (path, query, header, cookie)
  - Request body schemas
  - Response schemas with multiple status codes
  - Security requirements
  - Component schemas with references
  - Security scheme definitions

### Validator (`validator.go`)
- Comprehensive OpenAPI 3.0 specification validation
- Validates:
  - OpenAPI version compliance
  - Required fields (info, paths, responses)
  - Path format and structure
  - Operation completeness
  - Parameter definitions and locations
  - Schema types and constraints
  - Security scheme configurations
  - Component naming conventions
  - Reference format and validity
  - Circular dependency detection
- Error reporting with field locations and severity levels

### Output Formatter (`output.go`)
- Multiple output format support:
  - JSON (pretty-printed and compact)
  - YAML (pretty-printed)
- Configurable formatting options
- Round-trip serialization/deserialization
- Format detection and validation

## Usage

```go
import "github.com/muratmirgun/socketeer/internal/generator"

// Create generator
gen := generator.NewOpenAPIGenerator()

// Generate OpenAPI spec from parse results
spec, err := gen.Generate(parseResult)
if err != nil {
    log.Fatal(err)
}

// Validate the spec
validator := generator.NewOpenAPIValidator()
errors := validator.Validate(spec)
if len(errors) > 0 {
    for _, err := range errors {
        log.Printf("%s: %s", err.Field, err.Message)
    }
}

// Output as YAML
yamlData, err := generator.MarshalYAML(spec)
if err != nil {
    log.Fatal(err)
}

// Output as JSON
jsonData, err := generator.MarshalJSON(spec)
if err != nil {
    log.Fatal(err)
}
```

## Testing

The package includes comprehensive test coverage:
- `openapi_test.go`: Tests for spec generation and conversion
- `validator_test.go`: Tests for validation logic
- `output_test.go`: Tests for serialization and formatting

Run tests:
```bash
go test ./internal/generator/...
```

## Requirements Satisfied

This implementation satisfies the following requirements from the spec:
- **5.1**: OpenAPI 3.0 YAML and JSON file generation
- **5.2**: Valid OpenAPI schema structure
- **5.3**: Complete path and operation generation
- **5.4**: Reusable component schemas
- **5.5**: Specification validation
- **11.5**: OpenAPI spec validation
