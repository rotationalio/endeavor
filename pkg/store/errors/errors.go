package errors

import "errors"

var (
	ErrDSNParse      = errors.New("could not parse dsn")
	ErrInvalidDSN    = errors.New("invalid dsn, missing scheme or path")
	ErrAlreadyExists = errors.New("record already exists in the database")
	ErrNotFound      = errors.New("record not found in the database")
)
