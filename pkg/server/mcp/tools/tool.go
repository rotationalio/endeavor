package tools

import (
	"context"
	"encoding/json"
)

// Handler processes one SDK-neutral JSON tool invocation.
type Handler func(context.Context, json.RawMessage) (json.RawMessage, error)

// Tool holds the transport-neutral metadata and behavior for one tool.
type Tool struct {
	Name        Name
	Description string
	InputSchema json.RawMessage
	Writes      bool
	Handler     Handler
}

// ToolOutput holds response metadata shared by structured tool results.
type ToolOutput struct {
	// RecommendedContext identifies the MCP path most useful for the result.
	RecommendedContext string `json:"recommended_context,omitempty"`
}
