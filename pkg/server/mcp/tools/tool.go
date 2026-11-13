package tools

import (
	"context"
	"encoding/json"
)

// Handler processes one SDK-neutral JSON tool invocation.
type Handler func(context.Context, json.RawMessage) (json.RawMessage, error)

// PostHook is a function executed after a tool handler.
type PostHook func(context.Context, json.RawMessage) error

// Behavior describes the effects of running a tool.
type Behavior struct {
	ReadOnly    bool `json:"read_only"`
	Destructive bool `json:"destructive"`
	Idempotent  bool `json:"idempotent"`
}

// Writes reports whether a tool may modify data.
func (b Behavior) Writes() bool { return !b.ReadOnly || b.Destructive }

// Tool holds the transport-neutral metadata and behavior for one tool.
type Tool struct {
	Name        Name
	Description string
	InputSchema json.RawMessage
	Behavior    Behavior
	Handler     Handler
	After       PostHook
}

// Writes reports whether a tool may modify data.
func (t Tool) Writes() bool { return t.Behavior.Writes() }

// SchemaHash returns a stable short hash of the tool's advertised input schema.
func (t Tool) SchemaHash() string { return SchemaHash(t.InputSchema) }
