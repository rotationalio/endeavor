package config

import (
	"time"

	"go.rtnl.ai/confire"
	"go.rtnl.ai/radish/backoff"
)

// CompassConfig specifies the configuration for the compass client.
type CompassConfig struct {
	Base       string         `default:"http://127.0.0.1:8000" desc:"the base url of the compass endpoint"`
	Timeout    time.Duration  `default:"150s" desc:"the timeout for the compass client"`
	Backoff    backoff.Config `split_words:"true"`
	MaxRetries int            `default:"3" desc:"maximum number of retries for compass requests"`
}

func (c CompassConfig) Validate() (err error) {
	if c.Base == "" {
		err = confire.Join(err, confire.Required("compass", "base"))
	}

	if c.Timeout <= 0 {
		err = confire.Join(err, confire.Invalid("compass", "timeout", "must be greater than 0"))
	}

	return err
}
