package horizon

import (
	"sync"

	"go.rtnl.ai/confire"
)

// Prefix sets the prefix for Horizon environment variables.
const Prefix = "endeavor_horizon"

// DefaultMaxToolTurns bounds the number of model/tool exchanges in one run.
const DefaultMaxToolTurns = 8

// Config contains Horizon execution and rendering settings.
type Config struct {
	RendererCacheSize int   `split_words:"true" default:"128" desc:"the size of the renderer cache"`
	MaxToolTurns      int64 `split_words:"true" default:"8" desc:"the maximum number of model/tool turns; 0 disables tool calling"`
}

func (c Config) Validate() (err error) {
	if c.RendererCacheSize < 1 {
		err = confire.Join(err, confire.Invalid("horizon", "rendererCacheSize", "must be greater than 0"))
	}
	if c.MaxToolTurns < 0 {
		err = confire.Join(err, confire.Invalid("horizon", "maxToolTurns", "must not be negative"))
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
