package catalog

import (
	"time"

	"go.rtnl.ai/endeavor/pkg/horizon/client/types"
	"go.rtnl.ai/endeavor/pkg/store/models"
)

// shouldQueueProviderSync reports whether the sync controller should enqueue a provider sync.
func shouldQueueProviderSync(provider *models.Provider, interval time.Duration, startup bool) bool {
	if provider == nil || provider.Status == types.StatusDisabled {
		return false
	}
	switch provider.Status {
	case types.StatusUnknown, types.StatusPending, types.StatusInitializing:
		return true
	}
	if startup {
		return true
	}
	if provider.CatalogCached.IsZero() {
		return true
	}
	return time.Now().After(provider.CatalogCached.Time().Add(interval))
}
