package mcp_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/config/conftest"
	"go.rtnl.ai/endeavor/pkg/server/mcp"
	"go.rtnl.ai/endeavor/pkg/server/mcp/tools"
	"go.rtnl.ai/endeavor/pkg/store"
)

// Checks that initialization rejects a missing store before reading configuration.
func TestInitRequiresStore(t *testing.T) {
	require.ErrorIs(t, mcp.Init(mcp.Dependencies{}), mcp.ErrStoreRequired)
}

// Checks that startup registers both endpoints, rejects duplicate initialization,
// and permits restart after shutdown.
func TestInitRegistersPlatformServerOnce(t *testing.T) {
	// New platform tools should be added here.
	expectedTools := []tools.Name{
		tools.StatusToolName,
		tools.CreateAgentToolName,
		tools.GetAgentToolName,
		tools.ListAgentsToolName,
		tools.UpdateAgentToolName,
		tools.ListModelsToolName,
		tools.CreateExperimentToolName,
		tools.GetExperimentToolName,
		tools.UpdateExperimentTestCasesToolName,
		tools.RunExperimentToolName,
		tools.CloneExperimentToolName,
		tools.ListExperimentsToolName,
		tools.CompareExperimentsToolName,
		tools.GetGenerationToolName,
		tools.ListGenerationsToolName,
		tools.GetTaskToolName,
		tools.ListTasksToolName,
		tools.CreateTaskToolName,
		tools.UpdateTaskToolName,
		tools.GetTestCaseToolName,
		tools.ListTestCasesToolName,
		tools.CreateTestCaseToolName,
		tools.ListMediaToolName,
		tools.ListReleasesToolName,
		tools.GetReleaseToolName,
		tools.CreateReleaseToolName,
		tools.DeployReleaseToolName,
		tools.RetireReleaseToolName,
		tools.CallReleaseToolName,
		tools.ToolCallToolName,
		tools.ToolHelpToolName,
	}

	// Start with clean package state and a test configuration that enables all tools.
	mcp.ResetForTest(t)
	t.Cleanup(config.Reset)
	st, err := store.Open("mock:///")
	require.NoError(t, err)
	defer st.Close()

	cfg := conftest.Unmarked()
	cfg.MCP.Server = config.MCPServerConfig{Enabled: true, AllowWrites: true, AllowDestructive: true}
	marked, err := cfg.Mark()
	require.NoError(t, err)
	require.NoError(t, config.Set(marked))

	// Initialize and inspect the registered server/tool set.
	require.NoError(t, mcp.Init(mcp.Dependencies{Store: st}))
	servers := mcp.RegisteredServers()
	require.Len(t, servers, 2)
	require.Empty(t, servers[0].Route)
	require.Equal(t, "api", servers[1].Route)
	require.ElementsMatch(t, []tools.Name{tools.ToolCallToolName, tools.ToolHelpToolName}, servers[1].Tools)

	// The platform server excludes the tools exposed on the /mcp/api server.
	platformTools := make([]tools.Name, 0, len(expectedTools)-len(servers[1].Tools))
	for _, name := range expectedTools {
		if name != tools.ToolCallToolName && name != tools.ToolHelpToolName {
			platformTools = append(platformTools, name)
		}
	}
	require.ElementsMatch(t, platformTools, servers[0].Tools)
	require.ElementsMatch(t, expectedTools, mcp.RegisteredTools())
	require.ErrorIs(t, mcp.Init(mcp.Dependencies{Store: st}), mcp.ErrAlreadyInitialized)

	// Shutdown clears the package singleton so a later server lifecycle can initialize.
	mcp.Shutdown()
	require.Empty(t, mcp.RegisteredServers())
	require.NoError(t, mcp.Init(mcp.Dependencies{Store: st}))
	require.Len(t, mcp.RegisteredServers(), 2)
}
