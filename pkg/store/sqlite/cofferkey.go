package sqlite

import "go.rtnl.ai/endeavor/pkg/errors"

// LockCofferTables is not implemented for SQLite until tidal supports alternate transaction modes.
// TODO: implement coffer retire table locking for SQLite (CLI still uses v1 store).
func (t *tx) LockCofferTables() error {
	return errors.ErrNotImplemented
}
