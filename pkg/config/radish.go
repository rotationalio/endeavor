package config

import (
	"go.rtnl.ai/confire"
	"go.rtnl.ai/x/radish"
)

// RadishConfig specifies the configuration for the async task client
type RadishConfig struct {
	Workers   int `split_words:"true" default:"4" desc:"the number of workers to use for the task queue"`
	QueueSize int `split_words:"true" default:"64" desc:"the size of the task queue"`
}

func (c RadishConfig) Validate() (err error) {
	if c.Workers < 1 {
		err = confire.Join(err, confire.Invalid("radish", "workers", "must be greater than 0"))
	}

	if c.QueueSize < 0 {
		err = confire.Join(err, confire.Invalid("radish", "queueSize", "must be greater than or equal to 0"))
	}

	return err
}

func (c RadishConfig) Options() (opts []radish.Option) {
	opts = append(opts, radish.WithWorkers(c.Workers))
	opts = append(opts, radish.WithQueueSize(c.QueueSize))
	return opts
}
