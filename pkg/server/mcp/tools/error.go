package tools

import (
	"fmt"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/x/validation"
)

const (
	// OutcomeInvalidArgs identifies a caller-supplied argument failure.
	OutcomeInvalidArgs = "invalid_args"
	// OutcomeNotFound identifies a requested tool or resource that is unavailable.
	OutcomeNotFound = "not_found"
	// OutcomeInternal identifies an unexpected tool execution failure.
	OutcomeInternal = "internal"

	// CategoryMissingField identifies a required input field that was omitted or blank.
	CategoryMissingField = "missing_field"
	// CategoryWrongType identifies a JSON value with the wrong type.
	CategoryWrongType = "wrong_type"
	// CategoryUnknownField identifies an unrecognized JSON field.
	CategoryUnknownField = "unknown_field"
	// CategoryInvalidValue identifies a value that could not be parsed or validated.
	CategoryInvalidValue = "invalid_value"
)

// ToolError represents a failure with a safe message approved for returning to the model.
type ToolError struct {
	message  string
	field    string
	outcome  string
	category string
	cause    error
}

// NewToolError creates a tool failure with a safe message and optional cause.
func NewToolError(message string, cause error) *ToolError {
	if message == "" {
		message = "tool request failed"
	}
	return &ToolError{message: message, outcome: OutcomeInternal, cause: cause}
}

// Adds the broad result category used in failure traces.
func (e *ToolError) WithOutcome(outcome string) *ToolError {
	e.outcome = outcome
	return e
}

// Adds a specific input error category used in failure traces.
func (e *ToolError) WithCategory(category string) *ToolError {
	e.category = category
	return e
}

// Provides the broad result category for this failure.
func (e *ToolError) Outcome() string {
	return e.outcome
}

// Provides the specific failure category, if known.
func (e *ToolError) Category() string {
	return e.category
}

// WithField records a non-empty input field path, never an argument value.
func (e *ToolError) WithField(field string) *ToolError {
	if field != "" {
		e.field = field
	}
	return e
}

// Field returns the input field path that caused the failure, if known.
func (e *ToolError) Field() string {
	return e.field
}

// Message returns the safe message associated with the failure.
func (e *ToolError) Message() string {
	return e.message
}

// Error returns the safe message associated with the failure.
func (e *ToolError) Error() string {
	return e.message
}

// Unwrap returns the underlying cause for error-chain inspection.
func (e *ToolError) Unwrap() error {
	return e.cause
}

// safeOperationError exposes field-level validation and not-found details while
// keeping unexpected application and store errors private from the model.
func safeOperationError(message string, err error) error {
	if err == nil {
		return nil
	}
	if validationErrors, ok := errors.AsType[validation.Errors](err); ok {
		return NewToolError(fmt.Sprintf("%s: %s", message, validationErrors.Error()), err).
			WithOutcome(OutcomeInvalidArgs).
			WithCategory(CategoryInvalidValue)
	}
	if errors.Is(err, errors.ErrNotFound) || errors.Is(err, errors.TidalErrNotFound) {
		return NewToolError("resource not found", err).WithOutcome(OutcomeNotFound)
	}
	return err
}
