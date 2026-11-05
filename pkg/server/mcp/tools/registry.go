package tools

import (
	"encoding/json"

	"go.rtnl.ai/endeavor/pkg/errors"
)

// Registry groups the definitions exposed by one MCP server.
type Registry []Tool

// Validate checks canonical names, required metadata, handlers, schemas, and duplicates.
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

		if tool.Behavior.ReadOnly && tool.Behavior.Destructive {
			return errors.Fmt("MCP tool %q cannot be both read-only and destructive", tool.Name)
		}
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
