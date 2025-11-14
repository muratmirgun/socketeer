package parser

import (
	"go/ast"
	"go/types"
)

// AnnotationExtractor extracts annotations from AST nodes
type AnnotationExtractor interface {
	Extract(node ast.Node, comments []*ast.CommentGroup) ([]Annotation, error)
	Validate(annotation Annotation) error
}

// TypeResolver resolves Go types to API schemas
type TypeResolver interface {
	Resolve(typ types.Type) (Schema, error)
	ResolveStruct(structType *types.Struct) (Schema, error)
	RegisterCustomType(name string, resolver CustomTypeResolver)
}

// CustomTypeResolver allows custom type resolution
type CustomTypeResolver func(typ types.Type) (Schema, error)

// Annotation represents a parsed annotation
type Annotation struct {
	Type     AnnotationType
	Name     string
	Value    string
	Fields   map[string]string
	Location Location
}

// AnnotationType represents the type of annotation
type AnnotationType string

const (
	// REST annotations
	AnnotationGET         AnnotationType = "GET"
	AnnotationPOST        AnnotationType = "POST"
	AnnotationPUT         AnnotationType = "PUT"
	AnnotationPATCH       AnnotationType = "PATCH"
	AnnotationDELETE      AnnotationType = "DELETE"
	AnnotationHEAD        AnnotationType = "HEAD"
	AnnotationOPTIONS     AnnotationType = "OPTIONS"
	AnnotationRoute       AnnotationType = "Route"
	AnnotationPathParam   AnnotationType = "PathParam"
	AnnotationQueryParam  AnnotationType = "QueryParam"
	AnnotationHeaderParam AnnotationType = "HeaderParam"
	AnnotationCookieParam AnnotationType = "CookieParam"
	AnnotationBody        AnnotationType = "Body"
	AnnotationResponse    AnnotationType = "Response"
	AnnotationSecurity    AnnotationType = "Security"
	AnnotationSummary     AnnotationType = "Summary"
	AnnotationDescription AnnotationType = "Description"
	AnnotationTags        AnnotationType = "Tags"
	AnnotationDeprecated  AnnotationType = "Deprecated"

	// WebSocket annotations
	AnnotationWebSocket       AnnotationType = "WebSocket"
	AnnotationGroup           AnnotationType = "Group"
	AnnotationConnectionParam AnnotationType = "ConnectionParam"
	AnnotationMessage         AnnotationType = "Message"
	AnnotationSend            AnnotationType = "Send"
	AnnotationReceive         AnnotationType = "Receive"
	AnnotationBidirectional   AnnotationType = "Bidirectional"
	AnnotationPayload         AnnotationType = "Payload"
	AnnotationError           AnnotationType = "Error"
	AnnotationOnConnect       AnnotationType = "OnConnect"
	AnnotationOnDisconnect    AnnotationType = "OnDisconnect"
	AnnotationOnError         AnnotationType = "OnError"
	AnnotationSubprotocol     AnnotationType = "Subprotocol"

	// API Info annotations
	AnnotationTitle        AnnotationType = "title"
	AnnotationVersion      AnnotationType = "version"
	AnnotationContactName  AnnotationType = "contact.name"
	AnnotationContactEmail AnnotationType = "contact.email"
	AnnotationContactURL   AnnotationType = "contact.url"
	AnnotationLicenseName  AnnotationType = "license.name"
	AnnotationLicenseURL   AnnotationType = "license.url"
	AnnotationServer       AnnotationType = "server"
)

// AnnotationRegistry manages supported annotation types
type AnnotationRegistry interface {
	Register(annotationType AnnotationType, handler AnnotationHandler) error
	Get(annotationType AnnotationType) (AnnotationHandler, bool)
	IsSupported(annotationType AnnotationType) bool
}

// AnnotationHandler processes a specific annotation type
type AnnotationHandler interface {
	Parse(value string, fields map[string]string) (interface{}, error)
	Validate(data interface{}) error
}
