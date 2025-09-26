package errors

import (
	"errors"
	"fmt"
)

var (
	// Database DSN errors
	ErrDSNParse          = errors.New("could not parse dsn")
	ErrMissingScheme     = errors.New("invalid dsn, missing scheme")
	ErrMissingHostOrPath = errors.New("invalid dsn, missing host or path")
	ErrUnknownScheme     = errors.New("unknown database scheme")
	ErrPathRequired      = errors.New("database path is required")

	// Database constraint errors
	ErrReadOnly              = errors.New("database is read-only")
	ErrAlreadyExists         = errors.New("record already exists in the database")
	ErrNotFound              = errors.New("record not found in the database")
	ErrMissingResults        = errors.New("missing results in the database query")
	ErrNoTransaction         = errors.New("no transaction in progress")
	ErrMissingAssociation    = errors.New("associated records are not cached on the model")
	ErrMissingReference      = errors.New("missing id of foreign key reference")
	ErrIDOnCreate            = errors.New("id is not allowed on create")
	ErrInvalidTemplateFormat = errors.New("invalid template format")
	ErrNoMessages            = errors.New("prompt template has no messages to render")
	ErrInvalidModel          = errors.New("could not create database model")
	ErrContextNotRenderable  = errors.New("could not render context as string")

	// Server related errors
	ErrNotAccepted = errors.New("the accepted formats are not offered by the server")
	ErrNotAllowed  = errors.New("the requested action is not allowed")
	ErrInternal    = errors.New("could not complete request due to an internal error: admins have been notified")

	// Parsing errors
	ErrBindJSON = errors.New("could not parse application/json request body")

	// Session errors
	ErrSessionNotFound  = errors.New("session not found")
	ErrWrongSubjectType = errors.New("wrong claims subject type for this operation")

	// Experiment Run Errors
	ErrNotRunnableState = errors.New("experiment must be marked as ready to be run")
	ErrMissingLLM       = errors.New("no LLM configured for experiment")
	ErrMissingPrompts   = errors.New("no prompts configured for experiment")
	ErrNoTestCases      = errors.New("no test cases available for experiment")
)

// In is a helper function to check if an error is in a list of errors.
func In(err error, targets ...error) bool {
	for _, target := range targets {
		if errors.Is(err, target) {
			return true
		}
	}
	return false
}

// Reduce namespacing conflicts by adding error functions from the errors package.
var (
	New = errors.New
	Fmt = fmt.Errorf
	Is  = errors.Is
	As  = errors.As
)
