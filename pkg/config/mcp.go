package config

import (
	"time"

	"go.rtnl.ai/confire"
)

// MCPConfig contains configuration for both MCP clients and inbound servers.
type MCPConfig struct {
	Client MCPClientConfig
	Server MCPServerConfig
}

// MCPClientConfig configures Endeavor's outbound MCP integrations.
type MCPClientConfig struct {
	RefreshControllerInterval  time.Duration `split_words:"true" default:"5m" desc:"the interval between checking if MCP integrations require refreshing and if so running the integration refresh task for that specific integration (deafult every 5 minutes)"`
	IntegrationRefreshInterval time.Duration `split_words:"true" default:"60m" desc:"the time interval between refreshing an integration by requesting all of it's MCP server's metadata and listing all capabilities (default every 60 minutes)"`
}

// MCPServerConfig configures Endeavor's inbound MCP HTTP servers.
type MCPServerConfig struct {
	Enabled               bool     `default:"false" desc:"enable Endeavor's inbound MCP server routes"`
	AllowWrites           bool     `split_words:"true" default:"false" desc:"allow writable MCP tools to modify data"`
	AllowDestructive      bool     `split_words:"true" default:"false" desc:"allow destructive MCP tools to modify data"`
	DisableHandlerLogging bool     `split_words:"true" default:"false" desc:"disable MCP SDK HTTP handler logging"`
	Include               []string `default:"" desc:"MCP tool names to expose; empty includes all registered tools"`
	Exclude               []string `default:"" desc:"MCP tool names to hide; exclusions take precedence over include"`
}

// Validate checks the outbound MCP refresh intervals.
func (c MCPClientConfig) Validate() (err error) {
	if c.RefreshControllerInterval < time.Minute {
		err = confire.Join(err, confire.Invalid("mcp.client", "refreshControllerInterval", "cannot be less than 1 minute"))
	}
	if c.IntegrationRefreshInterval < time.Second {
		err = confire.Join(err, confire.Invalid("mcp.client", "integrationRefreshInterval", "cannot be less than 1 second"))
	}
	return err
}

// Validate implements confire validation for the inbound MCP server settings.
func (MCPServerConfig) Validate() error { return nil }
