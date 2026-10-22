package catalog

import (
	"time"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/horizon/provider"
)

// shouldQueueProviderSync reports whether the sync controller should enqueue a provider sync.
func shouldQueueProviderSync(p *models.Provider, interval time.Duration, startup bool) bool {
	if p == nil || p.Status == provider.StatusDisabled {
		return false
	}
	switch p.Status {
	case provider.StatusUnknown, provider.StatusPending, provider.StatusInitializing:
		return true
	}
	if startup {
		return true
	}
	if p.CatalogCached.IsZero() {
		return true
	}
	return time.Now().After(p.CatalogCached.Time().Add(interval))
}
