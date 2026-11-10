package api

import (
	"fmt"
	"net/http"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/x/validation"
)

//=============================================================================
// Error Replies
//=============================================================================

// Stable experiment error code values for client-side handling.
const (
	ErrorCodePromptRender       = "prompt_render"
	ErrorCodeInvalidModel       = "invalid_model"
	ErrorCodeExperimentNotReady = "experiment_not_ready"
)

var (
	NotFound      = Reply{Success: false, Error: "resource not found"}
	NotAllowed    = Reply{Success: false, Error: "method not allowed"}
	InternalError = Reply{Success: false, Error: "an internal error occurred"}
)

// Error constructs a new reply for an error value.
func Error(status int, err error, msg string) *errors.HTTPError {
	return ErrorWithCode(status, err, msg, "")
}

// ErrorWithCode constructs a reply that includes a stable error_code for clients.
func ErrorWithCode(status int, err error, msg, code string) *errors.HTTPError {
	if err == nil {
		return &errors.HTTPError{
			Status: status,
			Err:    errors.ErrUnknown,
			Reply:  Reply{Success: false, Error: errors.ErrUnknown.Error(), ErrorCode: code},
		}
	}

	if msg == "" {
		msg = err.Error()
	}

	herr := &errors.HTTPError{
		Status: status,
		Err:    err,
		Reply:  Reply{Success: false, Error: msg, ErrorCode: code},
	}

	if verr, ok := err.(validation.Errors); ok {
		reply := validationReply(verr)
		reply.ErrorCode = code
		herr.Reply = reply
	}

	return herr
}

//=============================================================================
// HTTP Status Errors
//=============================================================================

// StatusError decodes an APIv2 error response.
type StatusError struct {
	StatusCode int
	Reply      Reply
}

// Error returns a string representation of the status error.
func (e *StatusError) Error() string {
	return fmt.Sprintf("[%d] %s", e.StatusCode, e.Reply.Error)
}

// ErrorStatus returns the HTTP status code from an error.
func ErrorStatus(err error) int {
	if err == nil {
		return http.StatusOK
	}

	if e, ok := err.(*StatusError); ok && isHTTPStatusCode(e.StatusCode) {
		return e.StatusCode
	}

	return http.StatusInternalServerError
}

//=============================================================================
// Error Detail
//=============================================================================

// ErrorDetail is a list of per-field validation errors.
type ErrorDetail []*DetailError

// DetailError describes a specific invalid field in a request payload.
type DetailError struct {
	Field string `json:"field"`
	Error string `json:"error"`
}

//=============================================================================
// Helpers
//=============================================================================

// validationReply converts validation errors to a structured error reply.
func validationReply(errs validation.Errors) Reply {
	rep := Reply{Success: false}
	if len(errs) == 1 {
		rep.Error = errs.Error()
		return rep
	}

	rep.Error = fmt.Sprintf("%d validation errors occurred", len(errs))
	rep.ErrorDetail = make(ErrorDetail, 0, len(errs))
	for _, verr := range errs {
		rep.ErrorDetail = append(rep.ErrorDetail, &DetailError{
			Field: verr.Field(),
			Error: verr.Error(),
		})
	}
	return rep
}

// isHTTPStatusCode returns true if code is in the valid HTTP status range.
func isHTTPStatusCode(code int) bool {
	return code >= 100 && code < 600
}
