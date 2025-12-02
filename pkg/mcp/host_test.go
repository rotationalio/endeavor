package mcp_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/mcp"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
)

func TestHostIntegration(t *testing.T) {
	t.SkipNow()

	// Initialize a mock MCP server
	// TODO: how?

	// Create an integration
	integration := &models.Integration{
		//TODO: point to the mock MCP server somehow
	}

	// Initialize a mock store
	mockStore, err := store.Open("mock://mock.db")
	require.NoError(t, err)
	// TODO add a response to ListIntegrations mock to return integration and the MCP* mocks

	// Initialize MCP engine
	mcp.InitializeOnce(mockStore)

	// Tests
	// TODO see if we have all the tools and stuff we expected
	tools := mcp.GetTools()
	resources := mcp.GetResources()
	prompts := mcp.GetPrompts()
	_ = tools
	_ = resources
	_ = prompts
}
