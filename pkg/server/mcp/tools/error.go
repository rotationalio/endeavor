package tools

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/x/validation"
)

// maxFieldPathLength caps field paths, since unknown field names come from the caller.
const maxFieldPathLength = 128

// ToolError represents a failure with a message approved for returning to the model.
type ToolError struct {
	message string
	cause   error
	decode  bool   // The arguments could not be decoded into the tool input type.
	field   string // Path of the field that failed decoding, if it could be determined.
	tool    *Tool  // Tool that was dispatched to when set by a generic dispatcher.
}

// NewToolError creates a tool failure with a safe message and optional cause.
func NewToolError(message string, cause error) *ToolError {
	if message == "" {
		message = "tool request failed"
	}
	return &ToolError{message: message, cause: cause}
}

// NewDecodeError creates a decode failure, recording the field path when known.
func NewDecodeError(message string, cause error) *ToolError {
	err := NewToolError(message, cause)
	err.decode = true
	err.field = decodeFieldPath(cause)
	return err
}

// IsDecodeFailure reports whether the arguments could not be decoded.
func (e *ToolError) IsDecodeFailure() bool {
	return e.decode
}

// Field returns the field path that failed decoding, or "" if unknown.
func (e *ToolError) Field() string {
	return e.field
}

// Dispatched returns the tool a generic dispatcher such as tool_call ran, or
// nil if the error came from the called tool itself.
func (e *ToolError) Dispatched() *Tool {
	return e.tool
}

// withDispatched records the tool a dispatcher ran.
func (e *ToolError) withDispatched(tool Tool) {
	e.tool = &tool
}

// CauseType returns the cause's Go type, which is safe to log.
func (e *ToolError) CauseType() string {
	if e.cause == nil {
		return ""
	}
	return fmt.Sprintf("%T", e.cause)
}

// decodeFieldPath extracts the field path from a JSON error, never values.
func decodeFieldPath(err error) string {
	if err == nil {
		return ""
	}

	var field string
	if typeErr, ok := errors.AsType[*json.UnmarshalTypeError](err); ok {
		// The full path from the root struct, e.g. "prompts.index".
		field = typeErr.Field
	} else if quoted, ok := strings.CutPrefix(err.Error(), "json: unknown field "); ok {
		// Unknown fields have no typed error; the message holds only the key name.
		if name, unquoteErr := strconv.Unquote(quoted); unquoteErr == nil {
			field = name
		}
	}

	if len(field) > maxFieldPathLength {
		field = field[:maxFieldPathLength]
	}
	return field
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
