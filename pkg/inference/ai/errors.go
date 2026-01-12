package ai

import "errors"

var (
	ErrBadRequest            = errors.New("service returned bad request")
	ErrForbidden             = errors.New("service returned forbidden")
	ErrInsufficientBalance   = errors.New("insufficient balance for request")
	ErrInvalidParameterType  = errors.New("invalid parameter type in request")
	ErrInvalidRole           = errors.New("invalid role in chat message")
	ErrMissingContent        = errors.New("missing content in chat message")
	ErrMissingRole           = errors.New("missing role in chat message")
	ErrModelNotFound         = errors.New("model not found")
	ErrNoCompletions         = errors.New("no completions returned from the inference service")
	ErrNotAvailable          = errors.New("service not available")
	ErrNotSupported          = errors.New("operation not supported by this provider")
	ErrRateLimited           = errors.New("rate limit exceeded")
	ErrTimeout               = errors.New("service request timed out")
	ErrToolCallLimitExceeded = errors.New("tool call limit exceeded")
	ErrUnauthorized          = errors.New("service returned unauthorized")
	ErrUnknownScheme         = errors.New("inference endpoint URL has unknown scheme")
	ErrUnsupportedParameter  = errors.New("unsupported parameter in request")
	ErrUnsupportedRole       = errors.New("unsupported role in chat message")
)
