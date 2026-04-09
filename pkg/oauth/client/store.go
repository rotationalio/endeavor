package client

import (
	"context"
	"errors"
	"net/http"
	"sync"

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
// It is safe for concurrent use. Dynamic registration for a key is serialized
// so two concurrent [GetOrCreate] calls do not perform duplicate DCR requests.
type RegistrationStore struct {
	// apps maps each normalized [ServiceKey] to an [appSlot]. Concurrent callers
	// for the same key share one slot because [cache.SafeMap.LoadOrStore] keeps a
	// single *appSlot per key; the slot’s mutex then orders [GetOrCreate] work.
	apps cache.SafeMap[ServiceKey, *appSlot]
}

// appSlot is the per-key container for OAuth client credentials and locking.
//
// Lifecycle: [GetOrCreate] may insert a new slot with [cache.SafeMap.LoadOrStore]
// before DCR runs. While that happens, the key exists in apps but the registration
// is not yet committed—that state is represented by ready == false.
//
// ready means “this slot holds a completed registration.” When ready is false,
// reg is ignored: another goroutine may be performing DCR under the same slot’s
// mutex, or we are about to delete the slot after an error. [Get] therefore
// treats ready == false like a missing key so callers do not see partial state.
//
// After [Put] or successful DCR, ready is set true and reg holds the credentials
// to return from [Get] and [GetOrCreate].
type appSlot struct {
	mu    sync.RWMutex
	reg   RegisteredApp
	ready bool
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

	v, ok := s.apps.Load(key)
	if !ok {
		return RegisteredApp{}, false
	}

	slot := v.(*appSlot)
	slot.mu.RLock()
	defer slot.mu.RUnlock()

	// Only report success when a registration was fully committed (Put or DCR).
	// If ready is false, another goroutine may still be registering this key, or
	// the slot is in an inconsistent state we never expose.
	if !slot.ready {
		return RegisteredApp{}, false
	}
	return slot.reg, true
}

// Put inserts or overwrites the registration for key. Keys are normalized before storage.
func (s *RegistrationStore) Put(key ServiceKey, app RegisteredApp) error {
	key, err := key.Normalize()
	if err != nil {
		return err
	}

	// Ensure one slot per key, then take exclusive access so we replace credentials atomically.
	slot, _ := s.apps.LoadOrStore(key, new(appSlot))
	slot.mu.Lock()
	defer slot.mu.Unlock()

	slot.reg = app
	slot.ready = true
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

	// Fast path: key already has a slot and registration is committed (ready).
	if v, ok := s.apps.Load(key); ok {
		slot := v.(*appSlot)
		slot.mu.RLock()
		reg := slot.reg
		ready := slot.ready
		slot.mu.RUnlock()
		if ready {
			return reg, nil
		}
		// ready == false: another goroutine is still in GetOrCreate (before DCR),
		// or we will join it below via the same LoadOrStore pointer.
	}

	// Obtain the shared slot for this key (creates it if we are first). The mutex
	// serializes all first-time registration work for this key so only one DCR runs.
	slot, _ := s.apps.LoadOrStore(key, new(appSlot))
	slot.mu.Lock()
	defer slot.mu.Unlock()

	// Another goroutine may have finished DCR while we waited on the mutex.
	if slot.ready {
		return slot.reg, nil
	}

	// No registration endpoint: we cannot DCR. Drop the empty slot so [Get] does not
	// see a stuck not-ready entry; operator must [Put] credentials later.
	if registrationEndpoint == "" {
		s.apps.Delete(key)
		return RegisteredApp{}, ErrRegistrationRequired
	}

	// Perform DCR.
	req := DCRRequest{
		RedirectURIs:  []string{opts.RedirectURI},
		ClientName:    opts.ClientName,
		GrantTypes:    []string{"authorization_code"},
		ResponseTypes: []string{"code"},
	}
	app, err := RegisterWithDCR(ctx, httpClient, registrationEndpoint, req)
	if err != nil {
		// Remove the reserved slot so a later call can retry; we do not cache failure.
		s.apps.Delete(key)
		return RegisteredApp{}, errors.Join(ErrDCRFromStore, err)
	}

	slot.reg = app
	slot.ready = true
	return slot.reg, nil
}
