package backend

import (
	"database/sql"

	"go.rtnl.ai/tidal/conn"
)

// Tx wraps a tidal transaction and applies provider error mapping.
type Tx struct {
	*conn.Txn
	mapErr ErrMapper
}

// newTx converts a conn.Tx to backend Tx with error mapping.
func newTx(tx conn.Tx, mapErr ErrMapper) *Tx {
	return &Tx{
		Txn:    tx.(*conn.Txn),
		mapErr: mapErr,
	}
}

// Commit commits the transaction.
func (t *Tx) Commit() error {
	return t.mapErr(t.Txn.Commit())
}

// Rollback rolls back the transaction.
func (t *Tx) Rollback() error {
	return t.mapErr(t.Txn.Rollback())
}

// Query executes a query and returns mapped errors.
func (t *Tx) Query(query string, args ...sql.NamedArg) (rows *sql.Rows, err error) {
	rows, err = t.Txn.Query(query, args...)
	return rows, t.mapErr(err)
}

// Exec executes a statement and returns mapped errors.
func (t *Tx) Exec(query string, args ...sql.NamedArg) (result sql.Result, err error) {
	result, err = t.Txn.Exec(query, args...)
	return result, t.mapErr(err)
}
