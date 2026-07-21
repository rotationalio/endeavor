package errors

import (
	"errors"
	"fmt"
)

var (
	// Catalog-related errors
	ErrCatalogRequired         = errors.New("catalog client is required")
	ErrCatalogEndpointRequired = errors.New("catalog endpoint is required")
	ErrInvalidCatalogEndpoint  = errors.New("invalid catalog endpoint")

	// Inference-related errors
	ErrInferenceRequired        = errors.New("inference client is required")
	ErrInvalidInferenceEndpoint = errors.New("invalid inference endpoint")
	ErrNoModelOutput            = errors.New("no output response returned from the model")

	// Task-related errors
	ErrTaskArchiveBootstrapFailed = errors.New("horizon task archive bootstrap failed")

	// Schema-related errors
	ErrNoJSONSchema = errors.New("cannot derive JSON schema without schema data or URI")

	// Configuration errors
	ErrInvalidID               = errors.New("invalid ID")
	ErrUnsupportedAPIType      = errors.New("unsupported API type")
	ErrUnsupportedProviderType = errors.New("unsupported provider type")
	ErrInvalidCredentials      = errors.New("invalid credentials")

	// General errors
	ErrNotImplemented = errors.New("not implemented")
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
