package client

import (
	"testing"

	"go.rtnl.ai/endeavor/pkg/horizon/mock"
)

// The functions in this file are exported for integration tests in other packages.
// They are not part of the production provider client API.

// MockCatalogForTest returns the mock catalog backend when p was built with ProviderTypeMock.
func MockCatalogForTest(t testing.TB, p *Provider) *mock.MockCatalog {
	t.Helper()
	if p == nil {
		t.Fatal("provider is nil")
		return nil // unreachable, but staticcheck doesn't know that t.Fatal() exits.
	} else {
		mc, ok := p.catalog.(*mock.MockCatalog)
		if !ok {
			t.Fatal("provider catalog backend is not *mock.MockCatalog")
		}
		return mc
	}
}

// MockInferenceForTest returns the mock inference backend when p was built with APITypeMock.
func MockInferenceForTest(t testing.TB, p *Provider) *mock.MockInference {
	t.Helper()
	if p == nil {
		t.Fatal("provider is nil")
		return nil // unreachable, but staticcheck doesn't know that t.Fatal() exits.
	} else {
		mi, ok := p.inference.(*mock.MockInference)
		if !ok {
			t.Fatal("provider inference backend is not *mock.MockInference")
		}
		return mi
	}
}

// ResetProviderCacheForTest clears the provider client cache.
func ResetProviderCacheForTest(t testing.TB) {
	t.Helper()
	providerCache.CloseAll(func(providerCacheKey, *Provider) {})
}
