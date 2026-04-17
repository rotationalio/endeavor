package client

import (
	"context"
	"errors"
	"net/http"

	"go.rtnl.ai/endeavor/pkg/cache"
)

// RegistrationOptions configures dynamic registration when the store has no entry.
type RegistrationOptions struct {
	// ClientName is sent as client_name in the DCR request.
	ClientName string
	// RedirectURI must match the redirect URL configured for the authorization code flow.
	RedirectURI string
}

// RegistrationStore holds [RegisteredApp] values keyed by [ServiceKey].
// It is safe for concurrent use. [cache.SafeMap.GetOrCreate] provides per-key locking
// so only one DCR runs at a time for a given key; other keys proceed in parallel.
type RegistrationStore struct {
	apps cache.SafeMap[ServiceKey, RegisteredApp]
}

// NewRegistrationStore returns an empty store.
func NewRegistrationStore() *RegistrationStore {
	return &RegistrationStore{}
}

// Get returns a stored registration and whether it was present.
func (s *RegistrationStore) Get(key ServiceKey) (RegisteredApp, bool) {
	key, err := key.Normalize()
	if err != nil {
		return RegisteredApp{}, false
	}
	return s.apps.Load(key)
}

// Put inserts or overwrites the registration for key. Keys are normalized before storage.
func (s *RegistrationStore) Put(key ServiceKey, app RegisteredApp) error {
	key, err := key.Normalize()
	if err != nil {
		return err
	}
	s.apps.Put(key, app)
	return nil
}

// GetOrCreate returns the stored app, or registers dynamically when registrationEndpoint
// is non-empty, or returns [ErrRegistrationRequired] when there is no stored row and
// no registration endpoint.
func (s *RegistrationStore) GetOrCreate(ctx context.Context, key ServiceKey, httpClient *http.Client, registrationEndpoint string, opts RegistrationOptions) (RegisteredApp, error) {
	key, err := key.Normalize()
	if err != nil {
		return RegisteredApp{}, err
	}

	return s.apps.GetOrCreate(key, func(k ServiceKey) (RegisteredApp, error) {
		if registrationEndpoint == "" {
			return RegisteredApp{}, ErrRegistrationRequired
		}
		req := DCRRequest{
			RedirectURIs:  []string{opts.RedirectURI},
			ClientName:    opts.ClientName,
			GrantTypes:    []string{"authorization_code"},
			ResponseTypes: []string{"code"},
		}
		app, err := RegisterWithDCR(ctx, httpClient, registrationEndpoint, req)
		if err != nil {
			return RegisteredApp{}, errors.Join(ErrDCRFromStore, err)
		}
		return app, nil
	})
}
