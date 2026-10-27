package mcp

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/server/mcp/tools"
)

// Confirms startup and runtime configurations are isolated and runtime write
// policy is enforced.
func TestRuntimeOptionsCopiesAndAppliesPolicy(t *testing.T) {
	t.Run("copies include names from startup config", func(t *testing.T) {
		include := []string{"create_agent"}
		runtime, err := NewRuntimeOptions(config.MCPServerConfig{
			Enabled: true, Include: include,
		})
		require.NoError(t, err)

		include[0] = "invalid"
		require.Equal(t, []tools.Name{tools.CreateAgentToolName}, runtime.Clone().Include)
	})

	t.Run("clones include names independently", func(t *testing.T) {
		runtime, err := NewRuntimeOptions(config.MCPServerConfig{
			Enabled: true, Include: []string{"create_agent"},
		})
		require.NoError(t, err)

		options := runtime.Clone()
		options.Include[0] = "changed"
		require.Equal(t, []tools.Name{tools.CreateAgentToolName}, runtime.Clone().Include)
	})

	t.Run("allows read-only tools while writes are disabled", func(t *testing.T) {
		runtime, err := NewRuntimeOptions(config.MCPServerConfig{
			Enabled: true, Include: []string{"create_agent"},
		})
		require.NoError(t, err)
		require.True(t, runtime.allows(tools.CreateAgentToolName, false))
	})

	t.Run("blocks writable tools until writes are enabled", func(t *testing.T) {
		cfg := config.MCPServerConfig{Enabled: true, Include: []string{"create_agent"}}
		runtime, err := NewRuntimeOptions(cfg)
		require.NoError(t, err)
		require.False(t, runtime.allows(tools.CreateAgentToolName, true))

		runtime.patch(runtimePatch{AllowWrites: new(true)})
		require.True(t, runtime.allows(tools.CreateAgentToolName, true))
		require.False(t, cfg.AllowWrites)
	})
}

// Confirms invalid and repeated tool names are rejected during initialization.
func TestRuntimeOptionsRejectsUnknownAndDuplicateNames(t *testing.T) {
	for _, cfg := range []config.MCPServerConfig{
		{Include: []string{"not_registered"}},
		{Exclude: []string{"create_agent", "create_agent"}},
	} {
		_, err := NewRuntimeOptions(cfg)
		require.Error(t, err)
	}
}

// Confirms exclusion takes precedence when a tool appears in both lists.
func TestRuntimePolicyExclusionWins(t *testing.T) {
	runtime, err := NewRuntimeOptions(config.MCPServerConfig{
		Enabled: true, AllowWrites: true,
		Include: []string{"create_agent"}, Exclude: []string{"create_agent"},
	})
	require.NoError(t, err)
	require.False(t, runtime.allows(tools.CreateAgentToolName, true))
}

// Confirms partial updates validate and malformed tool lists are rejected.
func TestRuntimePatchValidation(t *testing.T) {
	include := []tools.Name{"create_agent"}
	patch := runtimePatch{Enabled: new(true), Include: &include}
	require.NoError(t, patch.validate())
	require.Equal(t, []tools.Name{tools.CreateAgentToolName}, *patch.Include)
	require.Nil(t, patch.AllowWrites)

	unknown := []tools.Name{"unknown"}
	duplicate := []tools.Name{"create_agent", "create_agent"}
	for _, patch := range []runtimePatch{
		{},
		{Include: &unknown},
		{Exclude: &duplicate},
	} {
		require.Error(t, patch.validate())
	}
}
