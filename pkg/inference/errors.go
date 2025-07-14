package inference

import "errors"

var (
	ErrUnknownScheme       = errors.New("inference endpoint URL has unknown scheme")
	ErrModelNotFound       = errors.New("model not found")
	ErrNotAvailable        = errors.New("service not available")
	ErrBadRequest          = errors.New("service returned bad request")
	ErrUnauthorized        = errors.New("service returned unauthorized")
	ErrInsufficientBalance = errors.New("insufficient balance for request")
	ErrRateLimited         = errors.New("rate limit exceeded")
	ErrNotSupported        = errors.New("operation not supported by this provider")
	ErrNoCompletions       = errors.New("no completions returned from the inference service")
)
