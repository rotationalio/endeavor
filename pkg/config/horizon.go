package config

import (
	"time"

	"go.rtnl.ai/confire"
)

// HorizonConfig specifies the configuration for the horizon server
type HorizonConfig struct {
	RendererCacheSize int `split_words:"true" default:"128" desc:"the size of the renderer cache"`
}

// InferenceConfig specifies the configuration for the inference client
// TODO: replace with providers configuration loaded from the database.
type InferenceConfig struct {
	EndpointURL string `split_words:"true" default:"http://localhost:8002" desc:"the url of the inference endpoint"`
	APIKey      string `split_words:"true" default:"apikey" desc:"the api key to use for the inference client, if required"`
}

// MCPConfig specifies the configuration for the MCP gateway and related systems
type MCPConfig struct {
	RefreshControllerInterval  time.Duration `split_words:"true" default:"5m" desc:"the interval between checking if MCP integrations require refreshing and if so running the integration refresh task for that specific integration (deafult every 5 minutes)"`
	IntegrationRefreshInterval time.Duration `split_words:"true" default:"60m" desc:"the time interval between refreshing an integration by requesting all of it's MCP server's metadata and listing all capabilities (default every 60 minutes)"`
}

func (c InferenceConfig) Validate() (err error) {
	if c.EndpointURL == "" {
		err = confire.Join(err, confire.Required("inference", "endpointURL"))
	}

	return err
}

func (c HorizonConfig) Validate() (err error) {
	if c.RendererCacheSize < 1 {
		err = confire.Join(err, confire.Invalid("horizon", "rendererCacheSize", "must be greater than 0"))
	}
	return err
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
