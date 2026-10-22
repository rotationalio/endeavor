package mcp

import (
	"encoding/json"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// NormalizeInputSchemaForTest exposes schema normalization to external tests.
func NormalizeInputSchemaForTest(schema json.RawMessage) (json.RawMessage, error) {
	return normalizeInputSchema(schema)
}

// ConvertToolResultForTest exposes SDK result conversion to external tests.
func ConvertToolResultForTest(result *sdk.CallToolResult) (ToolResult, error) {
	return convertToolResult(result)
}
