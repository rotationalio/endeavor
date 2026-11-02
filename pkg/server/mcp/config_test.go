package mcp_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/server/mcp"
	"go.rtnl.ai/endeavor/pkg/server/mcp/tools"
)

// Checks that startup tool lists are copied and read/write policy is applied.
func TestServerConfigCopiesAndAppliesStartupPolicy(t *testing.T) {
	include := []string{"status"}
	cfg, err := mcp.NewServerConfigForTest(config.MCPServerConfig{
		Enabled: true,
		Include: include,
		Exclude: []string{"create_agent"},
	})
	require.NoError(t, err)
	include[0] = "create_agent"

	require.True(t, cfg.Allows(tools.StatusToolName, tools.Behavior{ReadOnly: true}))
	require.False(t, cfg.Allows(tools.CreateAgentToolName, tools.Behavior{ReadOnly: false}))
	require.False(t, cfg.Allows(tools.UpdateAgentToolName, tools.Behavior{ReadOnly: false, Destructive: true}))
}

// Checks that writes require explicit permission and configured names are validated.
func TestServerConfigRequiresWritesAndValidToolNames(t *testing.T) {
	cfg, err := mcp.NewServerConfigForTest(config.MCPServerConfig{Enabled: true})
	require.NoError(t, err)
	require.False(t, cfg.Allows(tools.CreateAgentToolName, tools.Behavior{}))
	require.True(t, cfg.Allows(tools.ToolCallToolName, tools.Behavior{Destructive: true}))
	require.True(t, cfg.Allows(tools.ToolHelpToolName, tools.Behavior{ReadOnly: true}))

	cfg, err = mcp.NewServerConfigForTest(config.MCPServerConfig{
		Enabled: true,
		Exclude: []string{"tool_call", "tool_help"},
	})
	require.NoError(t, err)
	require.False(t, cfg.Allows(tools.ToolCallToolName, tools.Behavior{Destructive: true}))
	require.False(t, cfg.Allows(tools.ToolHelpToolName, tools.Behavior{ReadOnly: true}))

	cfg, err = mcp.NewServerConfigForTest(config.MCPServerConfig{Enabled: true, AllowWrites: true})
	require.NoError(t, err)
	require.True(t, cfg.Allows(tools.CreateAgentToolName, tools.Behavior{}))

	// Write access alone must not enable destructive operations; destructive
	// tools require both permissions, while ordinary writes do not.
	require.False(t, cfg.Allows(tools.UpdateAgentToolName, tools.Behavior{Destructive: true}), "allow destructive is false but was allowed")
	cfg, err = mcp.NewServerConfigForTest(config.MCPServerConfig{
		Enabled: true, AllowWrites: true, AllowDestructive: true,
	})
	require.NoError(t, err)
	require.True(t, cfg.Allows(tools.UpdateAgentToolName, tools.Behavior{Destructive: true}), "allow destructive + allow writes are true but was disallowed")
	cfg, err = mcp.NewServerConfigForTest(config.MCPServerConfig{
		Enabled: true, AllowDestructive: true,
	})
	require.NoError(t, err)
	require.False(t, cfg.Allows(tools.UpdateAgentToolName, tools.Behavior{Destructive: true}), "allow writes is false but was allowed")

	for _, input := range []config.MCPServerConfig{
		{Include: []string{"not_registered"}},
		{Exclude: []string{"create_agent", "create_agent"}},
	} {
		_, err := mcp.NewServerConfigForTest(input)
		require.Error(t, err)
	}
}

// Checks that a disabled startup configuration allows no transport or tools.
func TestServerConfigDisabled(t *testing.T) {
	cfg, err := mcp.NewServerConfigForTest(config.MCPServerConfig{})
	require.NoError(t, err)
	require.False(t, cfg.Enabled())
	require.False(t, cfg.HandlerLoggingDisabled())
	require.False(t, cfg.Allows(tools.StatusToolName, tools.Behavior{ReadOnly: true}))
}

// Checks that the handler logging setting is copied into the startup snapshot.
func TestServerConfigHandlerLoggingSetting(t *testing.T) {
	cfg, err := mcp.NewServerConfigForTest(config.MCPServerConfig{DisableHandlerLogging: true})
	require.NoError(t, err)
	require.True(t, cfg.HandlerLoggingDisabled())
}
