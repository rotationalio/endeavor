package compass

import (
	"fmt"
	"net/http"
	"strings"
)

// Reply contains standard fields for JSON error bodies from the Compass HTTP API.
type Reply struct {
	Success bool   `json:"success"`
	Error   string `json:"error,omitempty"`
}

// StatusError is returned when the Compass service responds with a non-2xx status.
type StatusError struct {
	StatusCode int
	Reply      Reply
}

func (e *StatusError) Error() string {
	msg := e.Reply.Error
	if msg == "" {
		msg = http.StatusText(e.StatusCode)
	}
	return fmt.Sprintf("[%d] %s", e.StatusCode, msg)
}

// ParsingError indicates that the response from Compass could not be properly parsed.
type ParsingError struct {
	err error
}

func (e *ParsingError) Error() string {
	return e.err.Error()
}

// RequestErrors aggregates multiple errors across requests.
type RequestErrors []error

func (e RequestErrors) Error() string {
	if len(e) == 1 {
		return e[0].Error()
	}

	errs := make([]string, 0, len(e))
	for _, err := range e {
		errs = append(errs, err.Error())
	}

	return fmt.Sprintf("%d request errors occurred:\n  %s", len(e), strings.Join(errs, "\n  "))
}

// Append request errors into a single error chain.
func RequestError(err error, errs ...error) error {
	var rerr RequestErrors
	if err == nil {
		rerr = make(RequestErrors, 0, len(errs))
	} else {
		var ok bool
		if rerr, ok = err.(RequestErrors); !ok {
			rerr = make(RequestErrors, 0, len(errs)+1)
			rerr = append(rerr, err)
		}
	}

	for _, e := range errs {
		if e != nil {
			rerr = append(rerr, e)
		}
	}

	if len(rerr) == 0 {
		return nil
	}

	return rerr
}

// Return true if the request should be retried based on the error
func shouldRetry(err error) bool {
	switch err := err.(type) {
	case *StatusError:
		if err.StatusCode >= 500 && err.StatusCode < 600 {
			return true
		}
	case *ParsingError:
		return true
	default:
		return false
	}
	return false
}
