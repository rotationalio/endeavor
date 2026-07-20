package horizon

import (
	"sync"

	"go.rtnl.ai/confire"
)

// Environment variable sin Endeavor a prefixed by ENDEAVOR_, however if this package
// is moved out of Endeavor change this to be prefixed by HORIZON_
const Prefix = "endeavor"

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

func NewConfig() (conf *Config, err error) {
	conf = &Config{}
	if err = confire.Process(Prefix, conf); err != nil {
		return nil, err
	}
	return conf, nil
}

//============================================================================
// Config Package Management
//============================================================================

var (
	mu   sync.RWMutex
	err  error // only written by New() inside Get's sync.Once, and cleared on successful Set
	load sync.Once
	conf *Config
)

func GetConfig() (Config, error) {
	load.Do(func() {
		mu.Lock()
		defer mu.Unlock()

		if conf == nil {
			conf, err = NewConfig()
		}
	})
	mu.RLock()
	defer mu.RUnlock()
	if conf != nil {
		return *conf, err
	}
	return Config{}, err
}

func SetConfig(c Config) error {
	mu.Lock()
	defer mu.Unlock()

	conf = &c
	return nil
}

func ResetConfig() {
	mu.Lock()
	defer mu.Unlock()

	conf = nil
	err = nil
	load = sync.Once{}
}
