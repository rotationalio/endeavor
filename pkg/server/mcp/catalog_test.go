package mcp_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/server/mcp"
	"go.rtnl.ai/endeavor/pkg/server/mcp/tools"
)

type catalogTool struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	InputSchema json.RawMessage `json:"inputSchema"`
	Behavior    tools.Behavior  `json:"behavior"`
}

// Compares serialized tool-catalog character counts for named and generic access.
func TestToolCatalogContextSize(t *testing.T) {
	// Build both catalogs from the same available platform tool definitions.
	named := mcp.PlatformToolsForTest(nil)
	generic := tools.APITools(named, nil)

	// Serialize the metadata a client needs to discover each catalog.
	namedSize := catalogCharacterCount(t, named)
	genericSize := catalogCharacterCount(t, generic)
	t.Logf("tool catalog size: named=%d chars (%d tools), generic=%d chars (%d tools), reduction=%.1f%%",
		namedSize, len(named), genericSize, len(generic), 100*(1-float64(genericSize)/float64(namedSize)))

	// The generic endpoint must expose fewer catalog characters than individual tools.
	require.Len(t, generic, 2)
	require.Less(t, genericSize, namedSize)
}

func catalogCharacterCount(t *testing.T, registry tools.Registry) int {
	t.Helper()
	catalog := make([]catalogTool, 0, len(registry))
	for _, tool := range registry {
		catalog = append(catalog, catalogTool{
			Name:        string(tool.Name),
			Description: tool.Description,
			InputSchema: tool.InputSchema,
			Behavior:    tool.Behavior,
		})
	}
	encoded, err := json.Marshal(catalog)
	require.NoError(t, err)
	return len(encoded)
}
