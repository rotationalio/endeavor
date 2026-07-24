package client_test

import (
	"context"
	"math/rand"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/config/conftest"
	"go.rtnl.ai/endeavor/pkg/horizon/client"
	"go.rtnl.ai/endeavor/pkg/horizon/client/auth/credtest"
	"go.rtnl.ai/endeavor/pkg/horizon/client/config"
	"go.rtnl.ai/endeavor/pkg/horizon/client/types"
	"go.rtnl.ai/endeavor/pkg/horizon/errors"
	"go.rtnl.ai/ulid"
)

// Ensures that [client.NewProvider] caches by [config.Provider].
func TestNewProvider_CachesByConfig(t *testing.T) {
	t.Cleanup(func() { client.ResetProviderCacheForTest(t) })

	conf := mockProviderConfig(ulid.MustParse("01ARZ3NDEKTSV4RRFFQ69G5FAV"))

	first, err := client.NewProvider(conf)
	require.NoError(t, err)

	second, err := client.NewProvider(conf)
	require.NoError(t, err)

	assert.Same(t, first, second)
}

// Ensures that [client.NewProvider] returns different clients for different
// [config.Provider]s.
func TestNewProvider_DifferentConfigs(t *testing.T) {
	t.Cleanup(func() { client.ResetProviderCacheForTest(t) })

	first, err := client.NewProvider(mockProviderConfig(ulid.MustParse("01ARZ3NDEKTSV4RRFFQ69G5FA0")))
	require.NoError(t, err)

	second, err := client.NewProvider(mockProviderConfig(ulid.MustParse("01ARZ3NDEKTSV4RRFFQ69G5FB1")))
	require.NoError(t, err)

	assert.NotSame(t, first, second)
}

// Ensures that [client.NewProvider] returns the same client for the same
// [config.Provider] in concurrent calls.
func TestNewProvider_ConcurrentSameConfig(t *testing.T) {
	t.Cleanup(func() { client.ResetProviderCacheForTest(t) })

	conf1 := mockProviderConfig(ulid.MustParse("01ARZ3NDEKTSV4RRFFQ69G5FA0"))
	conf2 := mockProviderConfig(ulid.MustParse("01ARZ3NDEKTSV4RRFFQ69G5FB1"))
	conf3 := mockProviderConfig(ulid.MustParse("01ARZ3NDEKTSV4RRFFQ69G5FC2"))
	conf4 := mockProviderConfig(ulid.MustParse("01ARZ3NDEKTSV4RRFFQ69G5FD3"))

	const numGoroutines = 100
	providers := make([]*client.Provider, numGoroutines)
	errs := make([]error, numGoroutines)

	var wg sync.WaitGroup
	wg.Add(numGoroutines)
	for i := range numGoroutines {
		var conf config.Provider
		switch i % 4 {
		case 0:
			conf = conf1
		case 1:
			conf = conf2
		case 2:
			conf = conf3
		case 3:
			conf = conf4
		}
		go func(i int) {
			defer wg.Done()
			time.Sleep(time.Duration(rand.Intn(100)) * time.Millisecond)
			providers[i], errs[i] = client.NewProvider(conf)
		}(i)
	}
	wg.Wait()

	for i := range numGoroutines {
		require.NoError(t, errs[i])
		assert.Same(t, providers[i%4], providers[i])
	}
}

// Ensures that [client.NewProvider] returns an error for an invalid
// [config.Provider].
func TestNewProvider_InvalidConfigNotCached(t *testing.T) {
	t.Cleanup(func() { client.ResetProviderCacheForTest(t) })

	conf := mockProviderConfig(ulid.MustParse("01ARZ3NDEKTSV4RRFFQ69G5FAV"))
	conf.APIType = types.APITypeUnknown

	_, err := client.NewProvider(conf)
	require.ErrorIs(t, err, errors.ErrUnsupportedAPIType)

	_, err = client.NewProvider(conf)
	require.ErrorIs(t, err, errors.ErrUnsupportedAPIType)

	conf.APIType = types.APITypeMock
	p, err := client.NewProvider(conf)
	require.NoError(t, err)
	require.NotNil(t, p)
}

// TestCheckConnectivity_OpenRouter runs a live catalog and inference connectivity
// check against OpenRouter when ENDEAVOR_INFERENCE_API_KEY is set.
func TestCheckConnectivity_OpenRouter(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping live OpenRouter connectivity test in short mode")
	}

	conftest.LoadEnv(t)
	apiKey, ok := conftest.OpenRouterAPIKey()
	if !ok {
		t.Skip("set ENDEAVOR_INFERENCE_API_KEY to run live OpenRouter connectivity test")
	}

	endpoint, ok := conftest.OpenRouterEndpointURL()
	if !ok {
		endpoint = "https://openrouter.ai/api/v1"
	}

	t.Cleanup(func() { client.ResetProviderCacheForTest(t) })

	conf := config.Provider{
		ID:                ulid.MustParse("01ARZ3NDEKTSV4RRFFQ69G5FE4"),
		APIType:           types.APITypeOpenAIChatCompletions,
		ProviderType:      types.ProviderTypeOpenRouter,
		InferenceEndpoint: endpoint,
		CatalogEndpoint:   "https://openrouter.ai/api/v1/models",
		Credentials:       credtest.APIKey(apiKey),
	}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	// Connected

	provider, err := client.NewProvider(conf)
	require.NoError(t, err)

	status, err := provider.CheckConnectivity(ctx)
	require.NoError(t, err)
	require.Equal(t, types.StatusConnected, status)

	// Unauthorized

	conf.Credentials = credtest.APIKey("invalid")
	provider, err = client.NewProvider(conf)
	require.NoError(t, err)

	status, err = provider.CheckConnectivity(ctx)
	require.EqualError(t, err, "401 Unauthorized")
	require.Equal(t, types.StatusAuthRequired, status)
}

//=============================================================================
// Helpers
//=============================================================================

// Returns a mock [config.Provider] with the given ID, seeding the ID into the
// inference and catalog endpoints and credentials.
func mockProviderConfig(id ulid.ULID) config.Provider {
	return config.Provider{
		ID:                id,
		APIType:           types.APITypeMock,
		InferenceEndpoint: "https://mock.example/inference/" + id.String(),
		CatalogEndpoint:   "https://mock.example/catalog/" + id.String(),
		ProviderType:      types.ProviderTypeMock,
		Credentials:       credtest.APIKey("secret" + id.String()),
	}
}
