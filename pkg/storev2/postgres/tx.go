package postgres

import (
	"database/sql"

	"go.rtnl.ai/tidal/conn"
)

// Returns standardized Endeavor errors from the Postgres error if it can.
type Tx struct {
	*conn.Txn
}

func (t *Tx) Commit() error {
	return dbe(t.Txn.Commit())
}

func (t *Tx) Rollback() error {
	return dbe(t.Txn.Rollback())
}

func (t *Tx) Query(query string, args ...sql.NamedArg) (rows *sql.Rows, err error) {
	rows, err = t.Txn.Query(query, args...)
	return rows, dbe(err)
}

func (t *Tx) Exec(query string, args ...sql.NamedArg) (result sql.Result, err error) {
	result, err = t.Txn.Exec(query, args...)
	return result, dbe(err)
}
