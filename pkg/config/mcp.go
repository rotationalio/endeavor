package config

import (
	"time"

	"go.rtnl.ai/confire"
)

// MCPConfig specifies the configuration for the MCP gateway and related systems.
type MCPConfig struct {
	RefreshControllerInterval  time.Duration `split_words:"true" default:"5m" desc:"the interval between checking if MCP integrations require refreshing and if so running the integration refresh task for that specific integration (deafult every 5 minutes)"`
	IntegrationRefreshInterval time.Duration `split_words:"true" default:"60m" desc:"the time interval between refreshing an integration by requesting all of it's MCP server's metadata and listing all capabilities (default every 60 minutes)"`
}

func (c MCPConfig) Validate() (err error) {
	// Refresh controller interval cannot be less than 1 minute
	if c.RefreshControllerInterval < 1*time.Minute {
		err = confire.Join(err, confire.Invalid("mcp", "refreshControllerInterval", "cannot be less than 1 minute"))
	}

	// Integration refresh interval cannot be less than 1 second
	if c.IntegrationRefreshInterval < 1*time.Second {
		err = confire.Join(err, confire.Invalid("mcp", "integrationRefreshInterval", "cannot be less than 1 second"))
	}

	return err
}
