package errors

import "errors"

var (
	ErrDSNParse   = errors.New("could not parse dsn")
	ErrInvalidDSN = errors.New("invalid dsn, missing scheme or path")
)
