package config

import (
	"time"

	"go.rtnl.ai/confire"
)

// CompassConfig specifies the configuration for the compass client.
type CompassConfig struct {
	Base    string        `default:"http://127.0.0.1:8000" desc:"the base url of the compass endpoint"`
	Timeout time.Duration `default:"150s" desc:"the timeout for the compass client"`
}

func (c CompassConfig) Validate() (err error) {
	if c.Base == "" {
		err = confire.Join(err, confire.Required("compass", "baseURL"))
	}

	if c.GetTimeout() <= 0 {
		err = confire.Join(err, confire.Invalid("compass", "timeout", "must be greater than 0"))
	}

	return err
}

func (c CompassConfig) GetTimeout() time.Duration {
	return c.Timeout
}
