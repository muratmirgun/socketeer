package parser

import (
	"go/types"
	"testing"
)

func TestTypeResolver_ResolveBasic(t *testing.T) {
	resolver := NewTypeResolver()

	tests := []struct {
		name     string
		typ      *types.Basic
		wantType string
	}{
		{
			name:     "string type",
			typ:      types.Typ[types.String],
			wantType: "string",
		},
		{
			name:     "int type",
			typ:      types.Typ[types.Int],
			wantType: "integer",
		},
		{
			name:     "bool type",
			typ:      types.Typ[types.Bool],
			wantType: "boolean",
		},
		{
			name:     "float64 type",
			typ:      types.Typ[types.Float64],
			wantType: "number",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			schema, err := resolver.Resolve(tt.typ)
			if err != nil {
				t.Fatalf("Resolve() error = %v", err)
			}
			if schema.Type != tt.wantType {
				t.Errorf("Resolve() type = %v, want %v", schema.Type, tt.wantType)
			}
		})
	}
}

func TestTypeResolver_ResolveSlice(t *testing.T) {
	resolver := NewTypeResolver()

	// Create a slice of strings
	sliceType := types.NewSlice(types.Typ[types.String])

	schema, err := resolver.Resolve(sliceType)
	if err != nil {
		t.Fatalf("Resolve() error = %v", err)
	}

	if schema.Type != "array" {
		t.Errorf("Resolve() type = %v, want array", schema.Type)
	}

	if schema.Items == nil {
		t.Fatal("Items should not be nil")
	}

	if schema.Items.Type != "string" {
		t.Errorf("Items type = %v, want string", schema.Items.Type)
	}
}

func TestTypeResolver_ResolveMap(t *testing.T) {
	resolver := NewTypeResolver()

	// Create a map[string]int
	mapType := types.NewMap(types.Typ[types.String], types.Typ[types.Int])

	schema, err := resolver.Resolve(mapType)
	if err != nil {
		t.Fatalf("Resolve() error = %v", err)
	}

	if schema.Type != "object" {
		t.Errorf("Resolve() type = %v, want object", schema.Type)
	}

	if schema.AdditionalProperties == nil {
		t.Fatal("AdditionalProperties should not be nil")
	}
}

func TestTypeResolver_ResolveStruct(t *testing.T) {
	resolver := NewTypeResolver()

	// Create a simple struct
	fields := []*types.Var{
		types.NewField(0, nil, "Name", types.Typ[types.String], false),
		types.NewField(0, nil, "Age", types.Typ[types.Int], false),
	}
	tags := []string{
		`json:"name"`,
		`json:"age,omitempty"`,
	}
	structType := types.NewStruct(fields, tags)

	schema, err := resolver.ResolveStruct(structType)
	if err != nil {
		t.Fatalf("ResolveStruct() error = %v", err)
	}

	if schema.Type != "object" {
		t.Errorf("ResolveStruct() type = %v, want object", schema.Type)
	}

	if len(schema.Properties) != 2 {
		t.Errorf("Properties count = %v, want 2", len(schema.Properties))
	}

	if _, ok := schema.Properties["name"]; !ok {
		t.Error("Expected 'name' property")
	}

	if _, ok := schema.Properties["age"]; !ok {
		t.Error("Expected 'age' property")
	}

	// Check required fields
	hasName := false
	for _, req := range schema.Required {
		if req == "name" {
			hasName = true
		}
	}
	if !hasName {
		t.Error("Expected 'name' to be required")
	}
}

func TestParseJSONTag(t *testing.T) {
	tests := []struct {
		name     string
		tag      string
		wantName string
		wantOmit bool
		wantSkip bool
	}{
		{
			name:     "simple tag",
			tag:      `json:"username"`,
			wantName: "username",
			wantOmit: false,
			wantSkip: false,
		},
		{
			name:     "omitempty tag",
			tag:      `json:"email,omitempty"`,
			wantName: "email",
			wantOmit: true,
			wantSkip: false,
		},
		{
			name:     "skip tag",
			tag:      `json:"-"`,
			wantName: "",
			wantOmit: false,
			wantSkip: true,
		},
		{
			name:     "no tag",
			tag:      "",
			wantName: "",
			wantOmit: false,
			wantSkip: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			name, omit, skip := parseJSONTag(tt.tag)
			if name != tt.wantName {
				t.Errorf("name = %v, want %v", name, tt.wantName)
			}
			if omit != tt.wantOmit {
				t.Errorf("omit = %v, want %v", omit, tt.wantOmit)
			}
			if skip != tt.wantSkip {
				t.Errorf("skip = %v, want %v", skip, tt.wantSkip)
			}
		})
	}
}

func TestInferSchemaFromIdent(t *testing.T) {
	tests := []struct {
		typeName string
		wantType string
	}{
		{"string", "string"},
		{"int", "integer"},
		{"int64", "integer"},
		{"float64", "number"},
		{"bool", "boolean"},
		{"CustomType", "object"},
	}

	for _, tt := range tests {
		t.Run(tt.typeName, func(t *testing.T) {
			schema := inferSchemaFromIdent(tt.typeName)
			if schema.Type != tt.wantType {
				t.Errorf("Type = %v, want %v", schema.Type, tt.wantType)
			}
		})
	}
}
