package pagination

import "errors"

var (
	ErrMissingExpiration = errors.New("cursor does not have an expiration timestamp")
	ErrCursorExpired     = errors.New("cursor has expired")
	ErrUnparsableToken   = errors.New("could not parse the next page token")
)
