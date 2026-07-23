package client_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/coffer/credentials"
	"go.rtnl.ai/endeavor/pkg/horizon/client"
	"go.rtnl.ai/endeavor/pkg/horizon/client/auth/credtest"
	"go.rtnl.ai/endeavor/pkg/horizon/client/config"
	"go.rtnl.ai/endeavor/pkg/horizon/client/types"
	"go.rtnl.ai/ulid"
)

// TestNewProvider_CachesByCredentialValue verifies that clients with equivalent
// credentials but different pointers share the same cached provider client.
func TestNewProvider_CachesByCredentialValue(t *testing.T) {
	t.Cleanup(func() { client.ResetProviderCacheForTest(t) })

	id := ulid.MustParse("01ARZ3NDEKTSV4RRFFQ69G5FAV")
	base := config.Provider{
		ID:                id,
		APIType:           types.APITypeMock,
		InferenceEndpoint: "https://mock.example/inference",
		CatalogEndpoint:   "https://mock.example/catalog",
		ProviderType:      types.ProviderTypeMock,
		Credentials:       credentials.APIKey("secret"),
	}

	first, err := client.NewProvider(base)
	require.NoError(t, err)

	secondConf := base
	secondConf.Credentials = credentials.APIKey("secret")
	second, err := client.NewProvider(secondConf)
	require.NoError(t, err)

	require.Same(t, first, second)
}

// TestNewProvider_DifferentCredentialValues verifies that different credential
// values produce distinct cached provider clients.
func TestNewProvider_DifferentCredentialValues(t *testing.T) {
	t.Cleanup(func() { client.ResetProviderCacheForTest(t) })

	id := ulid.MustParse("01ARZ3NDEKTSV4RRFFQ69G5FAV")
	conf := func(apiKey string) config.Provider {
		return config.Provider{
			ID:                id,
			APIType:           types.APITypeMock,
			InferenceEndpoint: "https://mock.example/inference",
			CatalogEndpoint:   "https://mock.example/catalog",
			ProviderType:      types.ProviderTypeMock,
			Credentials:       credtest.APIKey(apiKey),
		}
	}

	first, err := client.NewProvider(conf("one"))
	require.NoError(t, err)

	second, err := client.NewProvider(conf("two"))
	require.NoError(t, err)

	require.NotSame(t, first, second)
}
