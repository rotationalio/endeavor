package horizon

import (
	"go.rtnl.ai/confire"
)

// Config specifies the configuration for the horizon AI core runner
type Config struct {
	RendererCacheSize int `split_words:"true" default:"128" desc:"the size of the renderer cache"`

	// TODO: remove when horizon providers is implemented.
	APIKey      string `env:"ENDEAVOR_INFERENCE_API_KEY" desc:"the API key to use for the horizon loader (Compass)"`
	EndpointURL string `env:"ENDEAVOR_INFERENCE_ENDPOINT_URL" desc:"the endpoint URL to use for the horizon loader (Compass)"`
}

func (c Config) Validate() (err error) {
	if c.RendererCacheSize < 1 {
		err = confire.Join(err, confire.Invalid("horizon", "rendererCacheSize", "must be greater than 0"))
	}
	return err
}
