package config

import (
	"time"

	"go.rtnl.ai/confire"
)

// CatalogConfig controls background model catalog synchronization.
type CatalogConfig struct {
	SyncControllerInterval time.Duration `split_words:"true" default:"5m" desc:"interval between catalog sync controller runs (0 disables)"`
	ProviderSyncInterval   time.Duration `split_words:"true" default:"60m" desc:"staleness threshold before re-syncing a provider catalog"`
}

// SyncEnabled reports whether background catalog sync is enabled.
func (c CatalogConfig) SyncEnabled() bool {
	return c.SyncControllerInterval != 0
}

// Validate checks catalog sync interval constraints.
func (c CatalogConfig) Validate() (err error) {
	if c.SyncControllerInterval != 0 && c.SyncControllerInterval < time.Minute {
		err = confire.Join(err, confire.Invalid("catalog", "syncControllerInterval", "cannot be less than 1 minute"))
	}
	if c.ProviderSyncInterval < time.Second {
		err = confire.Join(err, confire.Invalid("catalog", "providerSyncInterval", "cannot be less than 1 second"))
	}
	return err
}
