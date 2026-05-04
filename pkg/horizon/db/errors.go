package db

import "errors"

var (
	ErrTransactionNotStarted = errors.New("transaction not started")
)
