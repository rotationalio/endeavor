package server

import "errors"

var (
	ErrMissingID   = errors.New("resource id required for this operation")
	ErrIDMismatch  = errors.New("resource id does not match request id")
	ErrNotFound    = errors.New("resource not found")
	ErrNoTestCases = errors.New("no test cases found for this task")
	ErrNotAccepted = errors.New("the accepted formats are not offered by the server")
)
