package parser

import (
	"fmt"
	"go/ast"
	"go/token"
	"strings"
)

// DefaultAnnotationExtractor implements the AnnotationExtractor interface
type DefaultAnnotationExtractor struct {
	registry AnnotationRegistry
	fset     *token.FileSet
}

// NewAnnotationExtractor creates a new annotation extractor
func NewAnnotationExtractor(fset *token.FileSet) *DefaultAnnotationExtractor {
	return &DefaultAnnotationExtractor{
		registry: NewDefaultAnnotationRegistry(),
		fset:     fset,
	}
}

// Extract extracts annotations from comment groups
func (e *DefaultAnnotationExtractor) Extract(node ast.Node, comments []*ast.CommentGroup) ([]Annotation, error) {
	var annotations []Annotation

	for _, cg := range comments {
		for _, comment := range cg.List {
			text := strings.TrimSpace(strings.TrimPrefix(comment.Text, "//"))
			if !strings.HasPrefix(text, "@") {
				continue
			}

			annotation, err := e.parseAnnotation(text, comment.Pos())
			if err != nil {
				return annotations, err
			}

			annotations = append(annotations, annotation)
		}
	}

	return annotations, nil
}

// Validate validates an annotation
func (e *DefaultAnnotationExtractor) Validate(annotation Annotation) error {
	handler, ok := e.registry.Get(annotation.Type)
	if !ok {
		return fmt.Errorf("unsupported annotation type: %s", annotation.Type)
	}

	return handler.Validate(annotation.Fields)
}

// parseAnnotation parses a single annotation line
func (e *DefaultAnnotationExtractor) parseAnnotation(text string, pos token.Pos) (Annotation, error) {
	// Remove @ prefix
	text = strings.TrimPrefix(text, "@")

	// Get location
	position := e.fset.Position(pos)
	location := Location{
		File:   position.Filename,
		Line:   position.Line,
		Column: position.Column,
	}

	// Split into parts
	parts := strings.Fields(text)
	if len(parts) == 0 {
		return Annotation{}, fmt.Errorf("empty annotation at %s:%d", location.File, location.Line)
	}

	annotationType := AnnotationType(parts[0])
	fields := make(map[string]string)
	value := ""

	if len(parts) > 1 {
		value = strings.Join(parts[1:], " ")
	}

	// Parse specific annotation formats
	switch annotationType {
	case AnnotationPathParam, AnnotationQueryParam, AnnotationHeaderParam, AnnotationCookieParam:
		// Format: @PathParam name type required "description"
		if len(parts) >= 4 {
			fields["name"] = parts[1]
			fields["type"] = parts[2]
			fields["required"] = parts[3]
			if len(parts) > 4 {
				fields["description"] = strings.Trim(strings.Join(parts[4:], " "), "\"")
			}
		}

	case AnnotationConnectionParam:
		// Format: @ConnectionParam name in type required "description"
		if len(parts) >= 5 {
			fields["name"] = parts[1]
			fields["in"] = parts[2]
			fields["type"] = parts[3]
			fields["required"] = parts[4]
			if len(parts) > 5 {
				fields["description"] = strings.Trim(strings.Join(parts[5:], " "), "\"")
			}
		}

	case AnnotationResponse:
		// Format: @Response statusCode schema "description"
		if len(parts) >= 2 {
			fields["statusCode"] = parts[1]
			if len(parts) >= 3 {
				fields["schema"] = parts[2]
			}
			if len(parts) > 3 {
				fields["description"] = strings.Trim(strings.Join(parts[3:], " "), "\"")
			}
		}

	case AnnotationError:
		// Format: @Error code "description"
		if len(parts) >= 2 {
			fields["code"] = parts[1]
			if len(parts) > 2 {
				fields["description"] = strings.Trim(strings.Join(parts[2:], " "), "\"")
			}
		}

	case AnnotationSecurity:
		// Format: @Security schemeName scope1 scope2
		if len(parts) >= 2 {
			fields["name"] = parts[1]
			if len(parts) > 2 {
				fields["scopes"] = strings.Join(parts[2:], ",")
			}
		}

	case AnnotationTags:
		// Format: @Tags tag1, tag2, tag3
		if len(parts) >= 2 {
			fields["tags"] = strings.Join(parts[1:], " ")
		}

	case AnnotationServer:
		// Format: @server url "description"
		if len(parts) >= 2 {
			fields["url"] = parts[1]
			if len(parts) > 2 {
				fields["description"] = strings.Trim(strings.Join(parts[2:], " "), "\"")
			}
		}
	}

	return Annotation{
		Type:     annotationType,
		Name:     parts[0],
		Value:    value,
		Fields:   fields,
		Location: location,
	}, nil
}

// ExtractAnnotationBlock extracts all annotations from consecutive comment lines
func ExtractAnnotationBlock(comments []*ast.CommentGroup) []string {
	var block []string
	for _, cg := range comments {
		for _, c := range cg.List {
			line := strings.TrimSpace(strings.TrimPrefix(c.Text, "//"))
			if strings.HasPrefix(line, "@") {
				block = append(block, line)
			}
		}
	}
	return block
}

// FindAnnotationsForNode finds all comment groups that precede a node
func FindAnnotationsForNode(file *ast.File, node ast.Node) []*ast.CommentGroup {
	var result []*ast.CommentGroup
	nodePos := node.Pos()

	for _, cg := range file.Comments {
		// Comment must end before the node starts
		if cg.End() < nodePos {
			// Check if this is the closest comment to the node
			// (no other declarations between comment and node)
			result = append(result, cg)
		}
	}

	return result
}
