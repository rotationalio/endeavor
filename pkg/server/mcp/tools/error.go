package tools

import (
	"fmt"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/x/validation"
)

// ToolError represents a failure with a message approved for returning to the model.
type ToolError struct {
	message string
	field   string
	cause   error
}

// NewToolError creates a tool failure with a safe message and optional cause.
func NewToolError(message string, cause error) *ToolError {
	if message == "" {
		message = "tool request failed"
	}
	return &ToolError{message: message, cause: cause}
}

// WithField records the input field path that caused the failure. It holds
// field names only, never argument values.
func (e *ToolError) WithField(field string) *ToolError {
	e.field = field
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
		return NewToolError(fmt.Sprintf("%s: %s", message, validationErrors.Error()), err)
	}
	if errors.Is(err, errors.ErrNotFound) || errors.Is(err, errors.TidalErrNotFound) {
		return NewToolError("resource not found", err)
	}
	return err
}
