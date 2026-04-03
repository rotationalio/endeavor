package ai

import (
	"encoding/json"
	"slices"
)

// ToolFunction describes a single callable tool for JSON tool-calling APIs.
type ToolFunction struct {
	Name        string          `json:"name,omitempty"`
	Description string          `json:"description,omitempty"`
	Parameters  json.RawMessage `json:"parameters,omitempty"`
}

// Tool is a tool definition as sent on the wire (e.g. type "function").
type Tool struct {
	Type     string       `json:"type,omitempty"`
	Function ToolFunction `json:"function,omitempty"`
}

// CallFunction is the function payload inside a tool call from the model.
type CallFunction struct {
	Name      string `json:"name,omitempty"`
	Arguments string `json:"arguments,omitempty"`
}

// ToolCall is one tool invocation emitted by the assistant.
type ToolCall struct {
	ID       string       `json:"id,omitempty"`
	Type     string       `json:"type,omitempty"`
	Function CallFunction `json:"function,omitempty"`
}

// cloneTools creates a deep copy of a slice of Tool pointers.
func cloneTools(tools []*Tool) []*Tool {
	if tools == nil {
		return nil
	}
	out := make([]*Tool, len(tools))
	for i, t := range tools {
		out[i] = cloneTool(t)
	}
	return out
}

// cloneTool creates a deep copy of a Tool pointer.
func cloneTool(t *Tool) *Tool {
	if t == nil {
		return nil
	}
	cp := Tool{
		Type: t.Type,
		Function: ToolFunction{
			Name:        t.Function.Name,
			Description: t.Function.Description,
			Parameters:  json.RawMessage(slices.Clone([]byte(t.Function.Parameters))),
		},
	}
	return &cp
}
