package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"go.rtnl.ai/endeavor/pkg/errors"
)

// ToolCallInput selects a named tool and provides its arguments.
type ToolCallInput struct {
	Tool  string          `json:"tool" jsonschema:"Canonical tool name to invoke."`
	Input json.RawMessage `json:"input,omitempty" jsonschema:"Arguments for the selected tool."`
}

// ToolCallOutput contains the selected tool's name and result.
type ToolCallOutput struct {
	Tool   string          `json:"tool"`
	Result json.RawMessage `json:"result"`
}

// ToolHelpInput optionally selects one tool for detailed help.
type ToolHelpInput struct {
	Tool string `json:"tool,omitempty" jsonschema:"Canonical tool name; omit to list available tools."`
}

// ToolHelpEntry describes one tool available through the API endpoint.
type ToolHelpEntry struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Behavior    Behavior        `json:"behavior"`
	InputSchema json.RawMessage `json:"input_schema,omitempty"`
}

// ToolHelpOutput returns either the available tool index or details for one tool.
type ToolHelpOutput struct {
	Tools []ToolHelpEntry `json:"tools,omitempty"`
	Tool  *ToolHelpEntry  `json:"tool,omitempty"`
}

// Builds the generic tools over a named-tool registry containing only tools
// enabled by server policy.
func APITools(registry Registry) Registry {
	byName := make(map[string]Tool, len(registry))
	for _, tool := range registry {
		byName[string(tool.Name)] = tool
	}

	return Registry{
		{
			Name:        ToolCallToolName,
			Description: "Call one available Endeavor tool by name.",
			InputSchema: json.RawMessage(`{"type":"object","properties":{"tool":{"type":"string","description":"Canonical tool name to invoke."},"input":{"type":"object","description":"Arguments for the selected tool."}},"required":["tool"],"additionalProperties":false}`),
			Behavior:    Behavior{Destructive: true},
			Handler: func(ctx context.Context, raw json.RawMessage) (json.RawMessage, error) {
				in, err := decodeInput[ToolCallInput](raw)
				if err != nil {
					return nil, err
				}
				tool, ok := byName[in.Tool]
				if !ok {
					return nil, NewToolError(fmt.Sprintf("tool name %q is unknown or unavailable", in.Tool), nil)
				}
				arguments := in.Input
				if len(arguments) == 0 {
					arguments = json.RawMessage(`{}`)
				}
				result, err := tool.Handler(ctx, arguments)
				if err != nil {
					// Let callers attribute the failure to the tool that was run.
					var toolErr *ToolError
					if errors.As(err, &toolErr) {
						toolErr.withDispatched(tool)
					}
					return nil, err
				}
				if !json.Valid(result) {
					return nil, NewToolError("selected tool returned invalid JSON", nil)
				}
				return json.Marshal(ToolCallOutput{Tool: in.Tool, Result: result})
			},
		},
		{
			Name:        ToolHelpToolName,
			Description: "List available Endeavor tools or inspect one tool's input schema.",
			InputSchema: inferInputSchemaOrPanic[ToolHelpInput](),
			Behavior:    Behavior{ReadOnly: true, Idempotent: true},
			Handler: func(_ context.Context, raw json.RawMessage) (json.RawMessage, error) {
				in, err := decodeInput[ToolHelpInput](raw)
				if err != nil {
					return nil, err
				}
				if in.Tool != "" {
					tool, ok := byName[in.Tool]
					if !ok {
						return nil, NewToolError(fmt.Sprintf("tool name %q is unknown or unavailable", in.Tool), nil)
					}
					entry := helpEntry(tool, true)
					return json.Marshal(ToolHelpOutput{Tool: &entry})
				}

				out := ToolHelpOutput{Tools: make([]ToolHelpEntry, 0, len(registry))}
				for _, tool := range registry {
					out.Tools = append(out.Tools, helpEntry(tool, false))
				}
				return json.Marshal(out)
			},
		},
	}
}

// helpEntry returns help for the given tool, optionally including the input
// schema.
func helpEntry(tool Tool, includeSchema bool) ToolHelpEntry {
	entry := ToolHelpEntry{
		Name: string(tool.Name), Description: tool.Description, Behavior: tool.Behavior,
	}
	if includeSchema {
		entry.InputSchema = append(json.RawMessage(nil), tool.InputSchema...)
	}
	return entry
}
