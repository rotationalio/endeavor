package postgres

import "go.rtnl.ai/tidal/conn"

// tx wraps the tidal connection transaction to implement provider-specific
// store interfaces. Add backend-specific overrides here.
type tx struct {
	conn.Tx
}
