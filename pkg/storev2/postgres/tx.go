package postgres

import "go.rtnl.ai/tidal/conn"

// tx wraps the tidal connection transaction to implement provider-specific
// store interfaces ([store.GrantStoreBackend], [store.IntegrationStoreBackend], etc.).
// Add backend-specific overrides in this package, not in the generic store layer.
type tx struct {
	conn.Tx
}
