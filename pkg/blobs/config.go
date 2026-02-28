package blobs

import "go.rtnl.ai/endeavor/pkg/errors"

type Config struct {
	URI string `default:"file:///blobs" desc:"the URI that blobs will be stored in for the blobs interface"`
}

func (c *Config) Validate() (err error) {
	if c.URI == "" {
		err = errors.ConfigError(err, errors.RequiredConfig("blobs", "uri"))
	}

	return err
}
