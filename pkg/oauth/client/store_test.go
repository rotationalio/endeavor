package client_test

// Registration store tests: DCR single-flight, cache hits, and missing registration_endpoint behavior.

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/require"
	oauthclient "go.rtnl.ai/endeavor/pkg/oauth/client"
)

// TestRegistrationStore_GetPutGetOrCreate covers empty Get, DCR on first GetOrCreate, and cache hit on second.
func TestRegistrationStore_GetPutGetOrCreate(t *testing.T) {
	ctx := context.Background()
	// Fixed service key; store starts empty.
	key, _ := oauthclient.ServiceKey{
		IssuerURL: "https://issuer.example",
		AppURL:    "https://resource.example/mcp",
	}.Normalize()

	s := oauthclient.NewRegistrationStore()
	_, ok := s.Get(key)
	require.False(t, ok)

	// Minimal DCR success: first GetOrCreate POSTs once; second call hits cache (same client_id).
	regSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPost, r.Method)
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"client_id":                  "cid",
			"client_secret":              "sec",
			"token_endpoint_auth_method": "client_secret_basic",
		})
	}))
	t.Cleanup(regSrv.Close)

	app, err := s.GetOrCreate(ctx, key, regSrv.Client(), regSrv.URL, oauthclient.RegistrationOptions{
		ClientName:  "test",
		RedirectURI: "http://localhost:8000/cb",
	})
	require.NoError(t, err)
	require.Equal(t, "cid", app.ClientID)
	require.Equal(t, "sec", app.ClientSecret)

	app2, err := s.GetOrCreate(ctx, key, regSrv.Client(), regSrv.URL, oauthclient.RegistrationOptions{
		RedirectURI: "http://localhost:8000/cb",
	})
	require.NoError(t, err)
	require.Equal(t, app.ClientID, app2.ClientID)
}

// TestRegistrationStore_GetOrCreate_requiresPutWhenNoRegEndpoint covers missing registration_endpoint with no cached app.
func TestRegistrationStore_GetOrCreate_requiresPutWhenNoRegEndpoint(t *testing.T) {
	ctx := context.Background()
	key, _ := oauthclient.ServiceKey{
		IssuerURL: "https://issuer.example",
		AppURL:    "https://resource.example/mcp",
	}.Normalize()
	s := oauthclient.NewRegistrationStore()
	_, err := s.GetOrCreate(ctx, key, http.DefaultClient, "", oauthclient.RegistrationOptions{})
	require.ErrorIs(t, err, oauthclient.ErrRegistrationRequired)
}

// TestRegistrationStore_GetOrCreate_singleFlight asserts concurrent GetOrCreate performs only one DCR POST.
func TestRegistrationStore_GetOrCreate_singleFlight(t *testing.T) {
	ctx := context.Background()
	key, _ := oauthclient.ServiceKey{
		IssuerURL: "https://issuer.example",
		AppURL:    "https://resource.example/mcp",
	}.Normalize()

	var posts int
	// Count registration POSTs; single-flight should cap at one despite parallel goroutines.
	regSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		posts++
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(map[string]any{"client_id": "one"})
	}))
	t.Cleanup(regSrv.Close)

	s := oauthclient.NewRegistrationStore()
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			_, err := s.GetOrCreate(ctx, key, regSrv.Client(), regSrv.URL, oauthclient.RegistrationOptions{
				RedirectURI: "http://localhost/cb",
			})
			require.NoError(t, err)
		})
	}
	wg.Wait()
	require.Equal(t, 1, posts)
}

// TestRegistrationStore_GetOrCreate_concurrentDistinctKeys performs one DCR POST per distinct service key.
func TestRegistrationStore_GetOrCreate_concurrentDistinctKeys(t *testing.T) {
	ctx := context.Background()
	key1, _ := oauthclient.ServiceKey{
		IssuerURL: "https://issuer-a.example",
		AppURL:    "https://app-a.example/mcp",
	}.Normalize()
	key2, _ := oauthclient.ServiceKey{
		IssuerURL: "https://issuer-b.example",
		AppURL:    "https://app-b.example/mcp",
	}.Normalize()

	var posts atomic.Int32
	regSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := posts.Add(1)
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"client_id": fmt.Sprintf("cid-%d", n),
		})
	}))
	t.Cleanup(regSrv.Close)

	s := oauthclient.NewRegistrationStore()
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			_, err := s.GetOrCreate(ctx, key1, regSrv.Client(), regSrv.URL, oauthclient.RegistrationOptions{
				RedirectURI: "http://localhost/cb",
			})
			require.NoError(t, err)
		})
		wg.Go(func() {
			_, err := s.GetOrCreate(ctx, key2, regSrv.Client(), regSrv.URL, oauthclient.RegistrationOptions{
				RedirectURI: "http://localhost/cb",
			})
			require.NoError(t, err)
		})
	}
	wg.Wait()
	require.Equal(t, int32(2), posts.Load())
}
