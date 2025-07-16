package ai

import "errors"

var (
	ErrUnknownScheme        = errors.New("inference endpoint URL has unknown scheme")
	ErrModelNotFound        = errors.New("model not found")
	ErrNotAvailable         = errors.New("service not available")
	ErrBadRequest           = errors.New("service returned bad request")
	ErrUnauthorized         = errors.New("service returned unauthorized")
	ErrForbidden            = errors.New("service returned forbidden")
	ErrTimeout              = errors.New("service request timed out")
	ErrInsufficientBalance  = errors.New("insufficient balance for request")
	ErrRateLimited          = errors.New("rate limit exceeded")
	ErrNotSupported         = errors.New("operation not supported by this provider")
	ErrNoCompletions        = errors.New("no completions returned from the inference service")
	ErrMissingRole          = errors.New("missing role in chat message")
	ErrInvalidRole          = errors.New("invalid role in chat message")
	ErrUnsupportedRole      = errors.New("unsupported role in chat message")
	ErrMissingContent       = errors.New("missing content in chat message")
	ErrInvalidParameterType = errors.New("invalid parameter type in request")
	ErrUnsupportedParameter = errors.New("unsupported parameter in request")
)
