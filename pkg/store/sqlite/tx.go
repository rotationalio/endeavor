package sqlite

import (
	"go.rtnl.ai/tidal/conn"
	"go.rtnl.ai/x/locks"
)

// tx wraps the tidal connection transaction to implement provider-specific
// store interfaces ([store.GrantStoreBackend], [store.IntegrationStoreBackend], etc.).
// Add backend-specific overrides in this package, not in the generic store layer.
type tx struct {
	conn.Tx
	mu *locks.KeyLock
}

func (t *tx) Lock(keys ...[]byte) {
	t.mu.Lock(keys...)
}

func (t *tx) Unlock(keys ...[]byte) {
	t.mu.Unlock(keys...)
}
