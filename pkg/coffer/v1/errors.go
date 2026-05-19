package v1

// Sentinel errors returned by the cofferv1 package. All errors from this
// package wrap one of these sentinels so callers can branch with
// [errors.Is]; underlying causes (e.g. JSON decode) are joined with %w.

import "errors"

var (
	// ErrEmptySalt is returned by [Derive] when salt has zero length.
	ErrEmptySalt = errors.New("coffer v1: empty salt")

	// ErrSaltLength is returned by [Derive] when salt is the wrong length
	// for the v1 schema (must be exactly [keyring.SaltBytes]).
	ErrSaltLength = errors.New("coffer v1: salt length mismatch")

	// ErrParamsDecode is returned by [UnmarshalParams] when the JSON
	// payload cannot be decoded.
	ErrParamsDecode = errors.New("coffer v1: decode derive_params failed")

	// ErrParamsInvalid is returned by [UnmarshalParams] when the decoded
	// derive_params contain values outside the supported range
	// (e.g. threads = 0).
	ErrParamsInvalid = errors.New("coffer v1: invalid derive_params")
)
