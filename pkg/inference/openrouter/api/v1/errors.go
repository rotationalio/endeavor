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

// ErrorResponse encodes API errors returned by OpenRouter.
type ErrorResponse struct {
	Details ErrorDetails `json:"error"`
}

type ErrorDetails struct {
	Code     int            `json:"code"`
	Message  string         `json:"message"`
	Metadata *ErrorMetadata `json:"metadata,omitempty"`
}

// Metadata is populated for moderation errors or provider errors.
type ErrorMetadata struct {
	Reasons      []string `json:"reasons,omitempty"`
	FlaggedInput string   `json:"flagged_input,omitempty"`
	ProviderName string   `json:"provider_name,omitempty"`
	ModelSlug    string   `json:"model_slug,omitempty"`
	Raw          string   `json:"raw,omitempty"`
}

func (e *ErrorMetadata) Error() string {
	switch {
	case e.Raw != "":
		return fmt.Sprintf("provider: %s, message: %s", e.ProviderName, e.Raw)
	default:
		return fmt.Sprintf("provider: %s, model: %s, flagged_input: %s, reasons: %v", e.ProviderName, e.ModelSlug, e.FlaggedInput, e.Reasons)
	}
}

func (e *ErrorResponse) Error() string {
	msg := fmt.Sprintf("[%d] %s", e.Details.Code, e.Details.Message)
	if e.Details.Metadata != nil {
		msg += fmt.Sprintf(" (%s)", e.Details.Metadata.Error())
	}
	return msg
}

// ErrorStatus returns the HTTP status code from an error or 500 if the error is not a StatusError.
func ErrorStatus(err error) int {
	if err == nil {
		return http.StatusOK
	}

	if e, ok := err.(*ErrorResponse); !ok || e.Details.Code < 100 || e.Details.Code >= 600 {
		return http.StatusInternalServerError
	} else {
		return e.Details.Code
	}
}

// Convert an OpenRouter error to a normalized error.
// See: https://openrouter.ai/docs/api-reference/errors
func AIError(err error) error {
	if err == nil {
		return nil
	}

	var apiErr *ErrorResponse
	if errors.As(err, &apiErr) {
		switch apiErr.Details.Code {
		case http.StatusBadRequest:
			return errors.Join(ai.ErrBadRequest, apiErr)
		case http.StatusUnauthorized:
			return errors.Join(ai.ErrUnauthorized, apiErr)
		case http.StatusPaymentRequired:
			return errors.Join(ai.ErrInsufficientBalance, apiErr)
		case http.StatusForbidden:
			return errors.Join(ai.ErrForbidden, apiErr)
		case http.StatusRequestTimeout:
			return errors.Join(ai.ErrTimeout, apiErr)
		case http.StatusTooManyRequests:
			return errors.Join(ai.ErrRateLimited, apiErr)
		default:
			return errors.Join(ai.ErrNotAvailable, apiErr)
		}
	}

	return ai.ErrNotAvailable
}
