package client

import "go.rtnl.ai/endeavor/pkg/horizon/client/config"

// ResetProviderCacheForTest clears the provider client cache. External tests
// (package client_test) call this to isolate cache behavior between cases.
func ResetProviderCacheForTest() {
	providerCache.CloseAll(func(config.Provider, *Provider) {})
}
