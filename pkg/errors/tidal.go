package errors

import "go.rtnl.ai/tidal/errors"

// Re-export common tidal sentinels from the local errors facade.
var (
	TidalErrAlreadyExists     = errors.ErrAlreadyExists
	TidalErrDeleteRestricted  = errors.ErrDeleteRestricted
	TidalErrInvalidIdentifier = errors.ErrInvalidIdentifier
	TidalErrMissingReference  = errors.ErrMissingReference
	TidalErrNotFound          = errors.ErrNotFound
)
