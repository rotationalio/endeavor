package api

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/rotationalio/endeavor/pkg/inference/ai"
)

var (
	ErrInvalidCredentials = errors.New("missing, invalid or expired credentials")
)

type Reply struct {
	Success bool   `json:"success"`
	Error   string `json:"error,omitempty"`
}

// StatusError encodes an error response from OpenRouter
type StatusError struct {
	StatusCode int
	Reply      Reply
}

func (e *StatusError) Error() string {
	return fmt.Sprintf("[%d] %s", e.StatusCode, e.Reply.Error)
}

// ErrorStatus returns the HTTP status code from an error or 500 if the error is not a StatusError.
func ErrorStatus(err error) int {
	if err == nil {
		return http.StatusOK
	}

	if e, ok := err.(*StatusError); !ok || e.StatusCode < 100 || e.StatusCode >= 600 {
		return http.StatusInternalServerError
	} else {
		return e.StatusCode
	}
}

// Convert an OpenRouter error to a normalized error.
// See: https://openrouter.ai/docs/api-reference/errors
func AIError(err error) error {
	if err == nil {
		return nil
	}

	var apiErr *StatusError
	if errors.As(err, &apiErr) {
		switch apiErr.StatusCode {
		case http.StatusBadRequest:
			return ai.ErrBadRequest
		case http.StatusUnauthorized:
			return ai.ErrUnauthorized
		case http.StatusPaymentRequired:
			return ai.ErrInsufficientBalance
		case http.StatusForbidden:
			return ai.ErrForbidden
		case http.StatusRequestTimeout:
			return ai.ErrTimeout
		case http.StatusTooManyRequests:
			return ai.ErrRateLimited
		default:
			return ai.ErrNotAvailable
		}
	}

	return ai.ErrNotAvailable
}
