package tools

import (
	"context"
	"encoding/json"

	"go.rtnl.ai/endeavor/pkg/errors"
)

// Processes one SDK-neutral JSON tool invocation.
type Handler func(context.Context, json.RawMessage) (json.RawMessage, error)

// Represents a failure with a message explicitly approved for returning to the model.
type ToolError struct {
	message string
	cause   error
}

// Creates a tool failure with a safe message and an optional underlying cause.
func NewToolError(message string, cause error) *ToolError {
	if message == "" {
		message = "tool request failed"
	}
	return &ToolError{message: message, cause: cause}
}

// Returns the safe message associated with the failure.
func (e *ToolError) Message() string {
	return e.message
}

// Returns the safe message associated with the failure.
func (e *ToolError) Error() string {
	return e.message
}

// Returns the underlying cause for error-chain inspection.
func (e *ToolError) Unwrap() error {
	return e.cause
}

// Holds the transport-neutral metadata and behavior for one tool.
type Tool struct {
	Name        Name
	Description string
	InputSchema json.RawMessage
	Writes      bool // If true, the tool writes state changes.
	Handler     Handler
}

// Holds response metadata shared by structured tool results. Embed this inside
// the output struct for structured tool results.
type ToolOutput struct {
	// The MCP path that is most useful for the model for the given output;
	// for example when creating an agent, the path for the agent MCP server.
	RecommendedContext string `json:"recommended_context,omitempty"`
}

// Groups the definitions exposed by one MCP server.
type Registry []Tool

// Checks canonical names, required metadata, handlers, schemas, and duplicates.
func (r Registry) Validate() error {
	seen := make(map[Name]struct{}, len(r))
	for _, tool := range r {
		if _, err := ParseName(string(tool.Name)); err != nil {
			return err
		}

		if _, ok := seen[tool.Name]; ok {
			return errors.Fmt("duplicate MCP tool %q", tool.Name)
		}
		seen[tool.Name] = struct{}{}

		if tool.Description == "" {
			return errors.Fmt("MCP tool %q requires a description", tool.Name)
		}

		if tool.Handler == nil {
			return errors.Fmt("MCP tool %q requires a handler", tool.Name)
		}

		var schema map[string]any
		if err := json.Unmarshal(tool.InputSchema, &schema); err != nil {
			return errors.Fmt("MCP tool %q input schema must be valid JSON", tool.Name)
		}
		if schema["type"] != "object" {
			return errors.Fmt("MCP tool %q input schema must be a JSON object schema", tool.Name)
		}
	}
	return nil
}
