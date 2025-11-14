package parser

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"
)

func TestAnnotationExtractor_Extract(t *testing.T) {
	tests := []struct {
		name     string
		comment  string
		wantType AnnotationType
		wantErr  bool
	}{
		{
			name:     "GET annotation",
			comment:  "// @GET /api/users",
			wantType: AnnotationGET,
			wantErr:  false,
		},
		{
			name:     "POST annotation",
			comment:  "// @POST /api/users",
			wantType: AnnotationPOST,
			wantErr:  false,
		},
		{
			name:     "PathParam annotation",
			comment:  "// @PathParam id string required \"User ID\"",
			wantType: AnnotationPathParam,
			wantErr:  false,
		},
		{
			name:     "Response annotation",
			comment:  "// @Response 200 User \"Success\"",
			wantType: AnnotationResponse,
			wantErr:  false,
		},
		{
			name:     "WebSocket annotation",
			comment:  "// @WebSocket /ws/chat",
			wantType: AnnotationWebSocket,
			wantErr:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fset := token.NewFileSet()
			extractor := NewAnnotationExtractor(fset)

			// Parse comment
			src := "package main\n" + tt.comment + "\nfunc test() {}"
			file, err := parser.ParseFile(fset, "", src, parser.ParseComments)
			if err != nil {
				t.Fatalf("failed to parse: %v", err)
			}

			annotations, err := extractor.Extract(nil, file.Comments)
			if (err != nil) != tt.wantErr {
				t.Errorf("Extract() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr && len(annotations) > 0 {
				if annotations[0].Type != tt.wantType {
					t.Errorf("Extract() type = %v, want %v", annotations[0].Type, tt.wantType)
				}
			}
		})
	}
}

func TestAnnotationExtractor_ParseParameter(t *testing.T) {
	fset := token.NewFileSet()
	extractor := NewAnnotationExtractor(fset)

	src := `package main
// @PathParam id string required "User ID"
func test() {}`

	file, err := parser.ParseFile(fset, "", src, parser.ParseComments)
	if err != nil {
		t.Fatalf("failed to parse: %v", err)
	}

	annotations, err := extractor.Extract(nil, file.Comments)
	if err != nil {
		t.Fatalf("Extract() error = %v", err)
	}

	if len(annotations) == 0 {
		t.Fatal("expected at least one annotation")
	}

	ann := annotations[0]
	if ann.Fields["name"] != "id" {
		t.Errorf("name = %v, want id", ann.Fields["name"])
	}
	if ann.Fields["type"] != "string" {
		t.Errorf("type = %v, want string", ann.Fields["type"])
	}
	if ann.Fields["required"] != "required" {
		t.Errorf("required = %v, want required", ann.Fields["required"])
	}
	if ann.Fields["description"] != "User ID" {
		t.Errorf("description = %v, want User ID", ann.Fields["description"])
	}
}

func TestExtractAnnotationBlock(t *testing.T) {
	src := `package main

// @GET /api/users
// @Summary Get all users
// @Response 200 []User "Success"
func GetUsers() {}
`

	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "", src, parser.ParseComments)
	if err != nil {
		t.Fatalf("failed to parse: %v", err)
	}

	block := ExtractAnnotationBlock(file.Comments)
	if len(block) != 3 {
		t.Errorf("expected 3 annotations, got %d", len(block))
	}
}

func TestFindAnnotationsForNode(t *testing.T) {
	src := `
package main

// @GET /api/users
// @Summary Get all users
func GetUsers() {}

// @POST /api/users
func CreateUser() {}
`

	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "", src, parser.ParseComments)
	if err != nil {
		t.Fatalf("failed to parse: %v", err)
	}

	// Find function declarations
	var funcs []*ast.FuncDecl
	ast.Inspect(file, func(n ast.Node) bool {
		if fn, ok := n.(*ast.FuncDecl); ok {
			funcs = append(funcs, fn)
		}
		return true
	})

	if len(funcs) < 2 {
		t.Fatal("expected at least 2 functions")
	}

	// Check annotations for first function
	comments := FindAnnotationsForNode(file, funcs[0])
	if len(comments) == 0 {
		t.Error("expected annotations for GetUsers function")
	}
}
