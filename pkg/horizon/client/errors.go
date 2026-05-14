package client

import "errors"

var (
	// Error definitions for credential validation.

	ErrCredentialsNil         = errors.New("credentials is nil")
	ErrWrongCredentialsType   = errors.New("wrong credentials type")
	ErrMissingCredentialValue = errors.New("one or more credential values are missing")
)
