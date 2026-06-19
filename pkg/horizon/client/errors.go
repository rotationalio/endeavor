package client

import "errors"

var (
	// Error definitions for credential validation.

	ErrCredentialsNil         = errors.New("credentials is nil")
	ErrWrongAuthType          = errors.New("wrong auth type")
	ErrMissingCredentialValue = errors.New("one or more credential values are missing")
)
