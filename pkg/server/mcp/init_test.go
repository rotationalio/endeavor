package mcp

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/config/conftest"
	"go.rtnl.ai/endeavor/pkg/server/mcp/tools"
	"go.rtnl.ai/endeavor/pkg/store"
)

// Rejects missing storage before reading config or registering any servers.
func TestInitRequiresStore(t *testing.T) {
	err := Init(nil)
	require.ErrorContains(t, err, "store is required")
}

// Confirms startup registers the platform route and its tool names.
func TestInitRegistersPlatformServer(t *testing.T) {
	t.Cleanup(config.Reset)
	st, err := store.Open("mock:///")
	require.NoError(t, err)
	defer st.Close()

	cfg := conftest.Unmarked()
	cfg.MCP.Server = config.MCPServerConfig{}
	marked, err := cfg.Mark()
	require.NoError(t, err)
	require.NoError(t, config.Set(marked))
	require.NoError(t, Init(st))
	servers := RegisteredServers()
	require.Len(t, servers, 1)
	require.Empty(t, servers[0].Route)
	require.Equal(t, []tools.Name{tools.CreateAgentToolName}, servers[0].Tools)
	require.Equal(t, []tools.Name{tools.CreateAgentToolName}, RegisteredTools())
}
