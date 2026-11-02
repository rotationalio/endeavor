package mcp

import (
	"slices"

	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/server/mcp/tools"
)

// serverConfig contains the immutable MCP policy snapshot.
type serverConfig struct {
	enabled               bool
	allowWrites           bool
	allowDestructive      bool
	disableHandlerLogging bool
	include               []tools.Name
	exclude               []tools.Name
}

// getSettings returns the immutable startup configuration under a read lock.
func getSettings() *serverConfig {
	packageState.RLock()
	defer packageState.RUnlock()
	return packageState.settings
}

func newServerConfig(initial config.MCPServerConfig) (*serverConfig, error) {
	out := &serverConfig{
		enabled:               initial.Enabled,
		allowWrites:           initial.AllowWrites,
		allowDestructive:      initial.AllowDestructive,
		disableHandlerLogging: initial.DisableHandlerLogging,
	}
	var err error
	if out.include, err = tools.ParseNames(initial.Include); err != nil {
		return nil, errors.Fmt("mcp include: %w", err)
	}
	if out.exclude, err = tools.ParseNames(initial.Exclude); err != nil {
		return nil, errors.Fmt("mcp exclude: %w", err)
	}
	return out, nil
}

func (c *serverConfig) allows(name tools.Name, behavior tools.Behavior) bool {
	// If the config is nil or disabled, no tools are allowed.
	if c == nil || !c.enabled {
		return false
	}

	// The generic tools can expose read and write operations. Their targets are
	// filtered separately, while an explicit exclusion still disables a wrapper.
	if name == tools.ToolCallToolName || name == tools.ToolHelpToolName {
		return !slices.Contains(c.exclude, name)
	}

	// Write tools are only allowed if explicitly enabled via allowWrites.
	if behavior.Writes() && !c.allowWrites {
		return false
	}

	// Destructive tools require explicit permission in addition to write access.
	if behavior.Destructive && !c.allowDestructive {
		return false
	}

	// Excluded tools are never allowed.
	if slices.Contains(c.exclude, name) {
		return false
	}

	// If include is non-empty, only allow tools that are included.
	return len(c.include) == 0 || slices.Contains(c.include, name)
}
