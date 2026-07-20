package errors

import (
	"errors"
	"fmt"
)

var (
	ErrNoModelOutput              = errors.New("no output response returned from the model")
	ErrNoJSONSchema               = errors.New("cannot derive JSON schema without schema data or URI")
	ErrTaskArchiveBootstrapFailed = errors.New("horizon task archive bootstrap failed")
	ErrCatalogRequired            = errors.New("catalog client is required but missing")
	ErrInferenceRequired          = errors.New("inference client is required but missing")
	ErrProviderRequired           = errors.New("provider is required but missing")
	ErrUnsupportedProviderType    = errors.New("unsupported provider type")
	ErrUnsupportedAPIType         = errors.New("unsupported api type")
	ErrInvalidURL                 = errors.New("invalid url")
	ErrInvalidCredentials         = errors.New("invalid credentials")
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
