package errors

import (
	"errors"
	"fmt"
)

var (
	ErrNoModelOutput              = errors.New("no output response returned from the model")
	ErrNoJSONSchema               = errors.New("cannot derive JSON schema without schema data or URI")
	ErrTaskArchiveBootstrapFailed = errors.New("horizon task archive bootstrap failed")
)

// Reduce namespacing conflicts by adding error functions from the errors package.
var (
	New    = errors.New
	Fmt    = fmt.Errorf
	Is     = errors.Is
	As     = errors.As
	Join   = errors.Join
	Unwrap = errors.Unwrap
)
