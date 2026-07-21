package credentials

import "errors"

var (
	ErrNil          = errors.New("credentials is nil")
	ErrWrongType    = errors.New("wrong auth type")
	ErrMissingValue = errors.New("one or more credential values are missing")
)
