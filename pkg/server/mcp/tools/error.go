package tools

// ToolError represents a failure with a message approved for returning to the model.
type ToolError struct {
	message string
	cause   error
}

// NewToolError creates a tool failure with a safe message and optional cause.
func NewToolError(message string, cause error) *ToolError {
	if message == "" {
		message = "tool request failed"
	}
	return &ToolError{message: message, cause: cause}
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
