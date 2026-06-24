package errors

import terrors "go.rtnl.ai/tidal/errors"

// Re-export common tidal sentinels from the local errors facade.
var (
	TidalErrAlreadyExists     = terrors.ErrAlreadyExists
	TidalErrDeleteRestricted  = terrors.ErrDeleteRestricted
	TidalErrInvalidIdentifier = terrors.ErrInvalidIdentifier
	TidalErrMissingReference  = terrors.ErrMissingReference
	TidalErrNotFound          = terrors.ErrNotFound
)
