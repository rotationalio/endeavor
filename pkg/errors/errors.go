package errors

import (
	"errors"
	"fmt"
)

var (
	// Database DSN errors
	ErrDSNParse          = errors.New("could not parse dsn")
	ErrMissingHostOrPath = errors.New("invalid dsn, missing host or path")
	ErrMissingScheme     = errors.New("invalid dsn, missing scheme")
	ErrPathRequired      = errors.New("database path is required")
	ErrUnhandledURI      = errors.New("unhandled database uri")
	ErrUnknownScheme     = errors.New("unknown database scheme")

	// Database constraint errors
	ErrReadOnly           = errors.New("database or transaction is read-only")
	ErrNoIDOnCreate       = errors.New("cannot create a record with an existing id")
	ErrInvalidIdentifier  = errors.New("identifier must be a ulid.ULID or string slug")
	ErrMissingID          = errors.New("non-zero identifier is required")
	ErrMissingRecipient   = errors.New("recipient id is required to list notifications")
	ErrAlreadyExists      = errors.New("record already exists in the database")
	ErrNotFound           = errors.New("record not found in the database")
	ErrMissingAssociation = errors.New("associated records are not cached on the model")
	ErrDBReference        = errors.New("missing id of foreign key reference")
	ErrNotNull            = errors.New("cannot set a required field to null")
	ErrConstraint         = errors.New("a database constraint was violated")
	ErrDeleteRestricted   = errors.New("cannot delete record because other records depend on it")
	ErrUpdateAssociations = errors.New("cannot update record with associated records loaded")

	// Model errors
	ErrInvalidBaseModel = errors.New("base model should either have an ID and created timestamp, or neither")
	ErrEmptySlug        = errors.New("slug cannot be empty")
	ErrSlugConstraint   = errors.New("could not create a unique slug for this object")

	// Session errors
	ErrSessionNotFound  = errors.New("session not found")
	ErrWrongSubjectType = errors.New("wrong claims subject type for this operation")

	// Experiment Run Errors
	ErrNotRunnableState = errors.New("experiment must be marked as ready to be run")
	ErrMissingLLM       = errors.New("no LLM configured for experiment")
	ErrMissingPrompts   = errors.New("no prompts configured for experiment")
	ErrNoTestCases      = errors.New("no test cases available for experiment")

	// MCP Errors
	ErrHandlerNotImplemented = errors.New("mcp handler not implemented")
	ErrMCPShutdown           = errors.New("mcp gateway is already shutdown")
	ErrServerNotCapable      = errors.New("mcp server does not have this capability")
	ErrToolCallFailed        = errors.New("mcp tool call failed")
	ErrReadResourceFailed    = errors.New("mcp read resource failed")
	ErrGetPromptFailed       = errors.New("mcp get prompt failed")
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
	New  = errors.New
	Fmt  = fmt.Errorf
	Is   = errors.Is
	As   = errors.As
	Join = errors.Join
)
