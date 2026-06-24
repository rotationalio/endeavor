package api

import (
	"encoding/json"
	"fmt"
	"net/http"

	"go.rtnl.ai/endeavor/pkg/errors"
)

//=============================================================================
// Error Replies
//=============================================================================

var (
	Unsuccessful  = Reply{Success: false}
	NotFound      = Reply{Success: false, Error: "resource not found"}
	NotAllowed    = Reply{Success: false, Error: "method not allowed"}
	InternalError = Reply{Success: false, Error: "an internal error occurred"}
)

// Error constructs a new reply for an error value.
func Error(err any) Reply {
	if err == nil {
		return Unsuccessful
	}

	rep := Reply{Success: false}
	switch err := err.(type) {
	case errors.ValidationErrors:
		rep = validationReply(err)
	case error:
		rep.Error = err.Error()
	case string:
		rep.Error = err
	case fmt.Stringer:
		rep.Error = err.String()
	case json.Marshaler:
		data, e := err.MarshalJSON()
		if e != nil {
			panic(err)
		}
		rep.Error = string(data)
	default:
		rep.Error = "unhandled error response"
	}

	return rep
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
func validationReply(errs errors.ValidationErrors) Reply {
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
