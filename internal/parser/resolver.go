package parser

import (
	"fmt"
	"go/ast"
	"go/types"
	"reflect"
	"strings"
	"sync"
)

// DefaultTypeResolver implements the TypeResolver interface
type DefaultTypeResolver struct {
	customResolvers map[string]CustomTypeResolver
	schemaCache     map[string]Schema
	mu              sync.RWMutex
	maxDepth        int
}

// NewTypeResolver creates a new type resolver
func NewTypeResolver() *DefaultTypeResolver {
	return &DefaultTypeResolver{
		customResolvers: make(map[string]CustomTypeResolver),
		schemaCache:     make(map[string]Schema),
		maxDepth:        10,
	}
}

// RegisterCustomType registers a custom type resolver
func (r *DefaultTypeResolver) RegisterCustomType(name string, resolver CustomTypeResolver) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.customResolvers[name] = resolver
}

// Resolve resolves a Go type to a JSON schema
func (r *DefaultTypeResolver) Resolve(typ types.Type) (Schema, error) {
	return r.resolveWithDepth(typ, 0)
}

// resolveWithDepth resolves a type with depth tracking to prevent infinite recursion
func (r *DefaultTypeResolver) resolveWithDepth(typ types.Type, depth int) (Schema, error) {
	if depth > r.maxDepth {
		return Schema{}, fmt.Errorf("maximum recursion depth exceeded")
	}

	// Check for custom resolver
	typeName := typ.String()
	r.mu.RLock()
	if resolver, ok := r.customResolvers[typeName]; ok {
		r.mu.RUnlock()
		return resolver(typ)
	}
	r.mu.RUnlock()

	// Handle different type kinds
	switch t := typ.(type) {
	case *types.Basic:
		return r.resolveBasic(t)
	case *types.Pointer:
		return r.resolveWithDepth(t.Elem(), depth+1)
	case *types.Slice:
		return r.resolveSlice(t, depth)
	case *types.Array:
		return r.resolveArray(t, depth)
	case *types.Map:
		return r.resolveMap(t, depth)
	case *types.Struct:
		return r.ResolveStruct(t)
	case *types.Named:
		return r.resolveNamed(t, depth)
	case *types.Interface:
		return r.resolveInterface(t)
	default:
		return Schema{Type: "object"}, nil
	}
}

// resolveBasic resolves basic Go types
func (r *DefaultTypeResolver) resolveBasic(typ *types.Basic) (Schema, error) {
	schema := Schema{}

	switch typ.Kind() {
	case types.Bool:
		schema.Type = "boolean"
	case types.Int, types.Int8, types.Int16, types.Int32, types.Int64,
		types.Uint, types.Uint8, types.Uint16, types.Uint32, types.Uint64:
		schema.Type = "integer"
		if typ.Kind() == types.Int64 || typ.Kind() == types.Uint64 {
			schema.Format = "int64"
		} else {
			schema.Format = "int32"
		}
	case types.Float32, types.Float64:
		schema.Type = "number"
		if typ.Kind() == types.Float32 {
			schema.Format = "float"
		} else {
			schema.Format = "double"
		}
	case types.String:
		schema.Type = "string"
	default:
		schema.Type = "string"
	}

	return schema, nil
}

// resolveSlice resolves slice types
func (r *DefaultTypeResolver) resolveSlice(typ *types.Slice, depth int) (Schema, error) {
	itemSchema, err := r.resolveWithDepth(typ.Elem(), depth+1)
	if err != nil {
		return Schema{}, err
	}

	return Schema{
		Type:  "array",
		Items: &itemSchema,
	}, nil
}

// resolveArray resolves array types
func (r *DefaultTypeResolver) resolveArray(typ *types.Array, depth int) (Schema, error) {
	itemSchema, err := r.resolveWithDepth(typ.Elem(), depth+1)
	if err != nil {
		return Schema{}, err
	}

	maxItems := int(typ.Len())
	return Schema{
		Type:      "array",
		Items:     &itemSchema,
		MaxLength: &maxItems,
	}, nil
}

// resolveMap resolves map types
func (r *DefaultTypeResolver) resolveMap(typ *types.Map, depth int) (Schema, error) {
	valueSchema, err := r.resolveWithDepth(typ.Elem(), depth+1)
	if err != nil {
		return Schema{}, err
	}

	return Schema{
		Type:                 "object",
		AdditionalProperties: &valueSchema,
	}, nil
}

// resolveNamed resolves named types (type aliases and custom types)
func (r *DefaultTypeResolver) resolveNamed(typ *types.Named, depth int) (Schema, error) {
	// Check cache
	typeName := typ.Obj().Name()
	r.mu.RLock()
	if schema, ok := r.schemaCache[typeName]; ok {
		r.mu.RUnlock()
		return schema, nil
	}
	r.mu.RUnlock()

	// Resolve underlying type
	underlying := typ.Underlying()
	schema, err := r.resolveWithDepth(underlying, depth+1)
	if err != nil {
		return Schema{}, err
	}

	// Cache the result
	r.mu.Lock()
	r.schemaCache[typeName] = schema
	r.mu.Unlock()

	return schema, nil
}

// resolveInterface resolves interface types
func (r *DefaultTypeResolver) resolveInterface(typ *types.Interface) (Schema, error) {
	// For empty interfaces, allow any type
	if typ.NumMethods() == 0 {
		return Schema{}, nil
	}

	// For interfaces with methods, use object type
	return Schema{Type: "object"}, nil
}

// ResolveStruct resolves struct types to JSON schemas
func (r *DefaultTypeResolver) ResolveStruct(structType *types.Struct) (Schema, error) {
	schema := Schema{
		Type:       "object",
		Properties: make(map[string]*Schema),
		Required:   []string{},
	}

	for i := 0; i < structType.NumFields(); i++ {
		field := structType.Field(i)
		tag := structType.Tag(i)

		// Skip unexported fields
		if !field.Exported() {
			continue
		}

		// Parse struct tags
		jsonName, omitempty, skip := parseJSONTag(tag)
		if skip {
			continue
		}

		// Use field name if no json tag
		if jsonName == "" {
			jsonName = field.Name()
		}

		// Resolve field type
		fieldSchema, err := r.Resolve(field.Type())
		if err != nil {
			return Schema{}, fmt.Errorf("failed to resolve field %s: %w", field.Name(), err)
		}

		// Parse validation tags
		r.applyValidationTags(tag, &fieldSchema)

		// Add to properties
		schema.Properties[jsonName] = &fieldSchema

		// Add to required if not omitempty
		if !omitempty {
			schema.Required = append(schema.Required, jsonName)
		}
	}

	return schema, nil
}

// parseJSONTag parses the json struct tag
func parseJSONTag(tag string) (name string, omitempty bool, skip bool) {
	structTag := reflect.StructTag(tag)
	jsonTag, ok := structTag.Lookup("json")
	if !ok {
		return "", false, false
	}

	parts := strings.Split(jsonTag, ",")
	if len(parts) == 0 {
		return "", false, false
	}

	name = parts[0]
	if name == "-" {
		return "", false, true
	}

	for _, part := range parts[1:] {
		if part == "omitempty" {
			omitempty = true
		}
	}

	return name, omitempty, false
}

// applyValidationTags applies validation tags to schema
func (r *DefaultTypeResolver) applyValidationTags(tag string, schema *Schema) {
	structTag := reflect.StructTag(tag)

	// Parse validate tag
	if validateTag, ok := structTag.Lookup("validate"); ok {
		parts := strings.Split(validateTag, ",")
		for _, part := range parts {
			r.applyValidationRule(part, schema)
		}
	}

	// Parse yaml tag for additional metadata
	if yamlTag, ok := structTag.Lookup("yaml"); ok {
		parts := strings.Split(yamlTag, ",")
		if len(parts) > 0 && parts[0] != "" && parts[0] != "-" {
			// YAML tag can provide alternative name, but we prioritize JSON
		}
	}
}

// applyValidationRule applies a single validation rule to schema
func (r *DefaultTypeResolver) applyValidationRule(rule string, schema *Schema) {
	parts := strings.Split(rule, "=")
	ruleName := parts[0]
	var ruleValue string
	if len(parts) > 1 {
		ruleValue = parts[1]
	}

	switch ruleName {
	case "required":
		// Handled separately in ResolveStruct
	case "min":
		if val := parseFloat(ruleValue); val != nil {
			schema.Minimum = val
		}
	case "max":
		if val := parseFloat(ruleValue); val != nil {
			schema.Maximum = val
		}
	case "len":
		if val := parseInt(ruleValue); val != nil {
			schema.MinLength = val
			schema.MaxLength = val
		}
	case "minlen":
		if val := parseInt(ruleValue); val != nil {
			schema.MinLength = val
		}
	case "maxlen":
		if val := parseInt(ruleValue); val != nil {
			schema.MaxLength = val
		}
	case "email":
		schema.Format = "email"
	case "url":
		schema.Format = "uri"
	case "uuid":
		schema.Format = "uuid"
	}
}

// parseFloat parses a string to float64 pointer
func parseFloat(s string) *float64 {
	var val float64
	if _, err := fmt.Sscanf(s, "%f", &val); err == nil {
		return &val
	}
	return nil
}

// parseInt parses a string to int pointer
func parseInt(s string) *int {
	var val int
	if _, err := fmt.Sscanf(s, "%d", &val); err == nil {
		return &val
	}
	return nil
}

// ResolveStructFromAST resolves a struct from AST node
func ResolveStructFromAST(structType *ast.StructType) (Schema, error) {
	schema := Schema{
		Type:       "object",
		Properties: make(map[string]*Schema),
		Required:   []string{},
	}

	if structType.Fields == nil {
		return schema, nil
	}

	for _, field := range structType.Fields.List {
		// Skip fields without names (embedded structs handled separately)
		if len(field.Names) == 0 {
			continue
		}

		fieldName := field.Names[0].Name

		// Skip unexported fields
		if !ast.IsExported(fieldName) {
			continue
		}

		// Parse struct tags
		var tag string
		if field.Tag != nil {
			tag = strings.Trim(field.Tag.Value, "`")
		}

		jsonName, omitempty, skip := parseJSONTag(tag)
		if skip {
			continue
		}

		if jsonName == "" {
			jsonName = fieldName
		}

		// Create basic schema for field
		fieldSchema := Schema{Type: "string"} // Default type

		// Try to infer type from AST
		if ident, ok := field.Type.(*ast.Ident); ok {
			fieldSchema = inferSchemaFromIdent(ident.Name)
		}

		schema.Properties[jsonName] = &fieldSchema

		if !omitempty {
			schema.Required = append(schema.Required, jsonName)
		}
	}

	return schema, nil
}

// inferSchemaFromIdent infers schema from type identifier
func inferSchemaFromIdent(typeName string) Schema {
	switch typeName {
	case "string":
		return Schema{Type: "string"}
	case "int", "int8", "int16", "int32", "int64",
		"uint", "uint8", "uint16", "uint32", "uint64":
		return Schema{Type: "integer"}
	case "float32", "float64":
		return Schema{Type: "number"}
	case "bool":
		return Schema{Type: "boolean"}
	default:
		return Schema{Type: "object"}
	}
}
