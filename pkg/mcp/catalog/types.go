// Package catalog defines the SDK-independent MCP server catalog used by
// discovery, refresh, and persistence.
package catalog

import (
	"bytes"
	"encoding/json"

	"go.rtnl.ai/ulid"
)

//=============================================================================
// Catalog Snapshot
//=============================================================================

// Snapshot is the complete catalog reported by one MCP server discovery.
//
// IDs and deprecation state are populated only when a snapshot is loaded from
// storage. A remote discovery leaves those fields empty.
type Snapshot struct {
	Integration Integration
	Tools       []Tool
	Resources   []Resource
	Prompts     []Prompt
}

// Integration contains the server-owned fields stored on an integration.
type Integration struct {
	ProtocolVersion string
	Metadata        json.RawMessage
	ServerInfo      json.RawMessage
	Capabilities    *ServerCapabilities
	Instructions    string
}

// ServerCapabilities describes the MCP features advertised by a server.
type ServerCapabilities struct {
	Completions  bool
	Experimental bool
	Prompts      *PromptCapabilities
	Resources    *ResourceCapabilities
	Tools        *ToolCapabilities
}

// PromptCapabilities describes the prompt features advertised by a server.
type PromptCapabilities struct {
	ListChanged bool
}

// ResourceCapabilities describes the resource features advertised by a server.
type ResourceCapabilities struct {
	ListChanged bool
	Subscribe   bool
}

// ToolCapabilities describes the tool features advertised by a server.
type ToolCapabilities struct {
	ListChanged bool
}

//=============================================================================
// Capability Records
//=============================================================================

// State identifies a persisted capability, records whether it is hidden from
// execution, and records whether another stored object still selects it.
type State struct {
	ID         ulid.ULID
	Deprecated bool
	Referenced bool
}

// Tool is one executable MCP capability and its complete input/output schemas.
type Tool struct {
	State
	Metadata     json.RawMessage
	Name         string
	Title        string
	Description  string
	Annotations  []ToolAnnotation
	InputSchema  json.RawMessage
	OutputSchema json.RawMessage
}

// ToolAnnotation contains the execution hints advertised for a tool.
type ToolAnnotation struct {
	DestructiveHint bool
	IdempotentHint  bool
	OpenWorldHint   bool
	ReadOnlyHint    bool
	Title           string
}

// Resource is one MCP resource capability.
type Resource struct {
	State
	Metadata    json.RawMessage
	URI         string
	Name        string
	Title       string
	Description string
	MimeType    string
	Size        int64
	Annotations []ResourceAnnotation
}

// ResourceAnnotation contains the audience and freshness hints for a resource.
type ResourceAnnotation struct {
	Audience     []string
	LastModified string
	Priority     float64
}

// Prompt is one MCP prompt capability.
type Prompt struct {
	State
	Metadata    json.RawMessage
	Name        string
	Title       string
	Description string
	Arguments   []PromptArgument
}

// PromptArgument describes one argument accepted by an MCP prompt.
type PromptArgument struct {
	Name        string
	Title       string
	Description string
	Required    bool
}

//=============================================================================
// Identity and Equality
//=============================================================================

// Key returns the stable server identity for a tool.
func (t Tool) Key() string {
	return t.Name
}

// StateOf returns the stored lifecycle state for a tool.
func (t Tool) StateOf() State {
	return t.State
}

// Equal reports whether two tools expose the same server-owned data.
func (t Tool) Equal(other Tool) bool {
	return bytes.Equal(t.Metadata, other.Metadata) &&
		t.Name == other.Name &&
		t.Title == other.Title &&
		t.Description == other.Description &&
		equalToolAnnotations(t.Annotations, other.Annotations) &&
		bytes.Equal(t.InputSchema, other.InputSchema) &&
		bytes.Equal(t.OutputSchema, other.OutputSchema)
}

// Key returns the stable server identity for a resource.
func (r Resource) Key() string {
	// Resources use their URI as their stable identity because they are requested
	// via the URI.
	return r.URI
}

// StateOf returns the stored lifecycle state for a resource.
func (r Resource) StateOf() State {
	return r.State
}

// Equal reports whether two resources expose the same server-owned data.
func (r Resource) Equal(other Resource) bool {
	return bytes.Equal(r.Metadata, other.Metadata) &&
		r.URI == other.URI &&
		r.Name == other.Name &&
		r.Title == other.Title &&
		r.Description == other.Description &&
		r.MimeType == other.MimeType &&
		r.Size == other.Size &&
		equalResourceAnnotations(r.Annotations, other.Annotations)
}

// Key returns the stable server identity for a prompt.
func (p Prompt) Key() string {
	return p.Name
}

// StateOf returns the stored lifecycle state for a prompt.
func (p Prompt) StateOf() State {
	return p.State
}

// Equal reports whether two prompts expose the same server-owned data.
func (p Prompt) Equal(other Prompt) bool {
	return bytes.Equal(p.Metadata, other.Metadata) &&
		p.Name == other.Name &&
		p.Title == other.Title &&
		p.Description == other.Description &&
		equalPromptArguments(p.Arguments, other.Arguments)
}

// equalToolAnnotations reports whether two tool annotation lists match.
func equalToolAnnotations(first, second []ToolAnnotation) bool {
	if len(first) != len(second) {
		return false
	}
	for index := range first {
		if first[index] != second[index] {
			return false
		}
	}
	return true
}

// equalResourceAnnotations reports whether two resource annotation lists match.
func equalResourceAnnotations(first, second []ResourceAnnotation) bool {
	if len(first) != len(second) {
		return false
	}
	for index := range first {
		if first[index].LastModified != second[index].LastModified ||
			first[index].Priority != second[index].Priority ||
			!equalStrings(first[index].Audience, second[index].Audience) {
			return false
		}
	}
	return true
}

// equalPromptArguments reports whether two prompt argument lists match.
func equalPromptArguments(first, second []PromptArgument) bool {
	if len(first) != len(second) {
		return false
	}
	for index := range first {
		if first[index] != second[index] {
			return false
		}
	}
	return true
}

// equalStrings reports whether two ordered string lists match.
func equalStrings(first, second []string) bool {
	if len(first) != len(second) {
		return false
	}
	for index := range first {
		if first[index] != second[index] {
			return false
		}
	}
	return true
}
