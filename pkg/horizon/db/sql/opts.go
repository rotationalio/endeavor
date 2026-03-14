package sql

import "database/sql"

var (
	ReadOpts  = &sql.TxOptions{ReadOnly: true, Isolation: sql.LevelReadCommitted}
	WriteOpts = &sql.TxOptions{ReadOnly: false, Isolation: sql.LevelReadCommitted}
)
