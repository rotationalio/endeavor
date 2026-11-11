package errors

import (
	"errors"
	"fmt"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/ulid"
)

var (
	// Database DSN/connection errors
	ErrDSNParse          = errors.New("could not parse dsn")
	ErrMissingDSN        = errors.New("missing dsn")
	ErrMissingHostOrPath = errors.New("invalid dsn, missing host or path")
	ErrMissingScheme     = errors.New("invalid dsn, missing scheme")
	ErrNoDatabase        = errors.New("no database provided")
	ErrPathRequired      = errors.New("database path is required")
	ErrUnhandledURI      = errors.New("unhandled database uri")
	ErrUnknownScheme     = errors.New("unknown database scheme")

	// Database constraint errors
	ErrAlreadyExists         = errors.New("record already exists in the database")
	ErrCASFailed             = errors.New("compare-and-swap failed: stored value does not match expected")
	ErrConstraint            = errors.New("a database constraint was violated")
	ErrDBReference           = errors.New("missing id of foreign key reference")
	ErrDeleteRestricted      = errors.New("cannot delete record because other records depend on it")
	ErrInvalidIdentifier     = errors.New("identifier must be a ulid.ULID or string slug")
	ErrInvalidResource       = errors.New("invalid resource type")
	ErrMissingAssociation    = errors.New("associated records are not cached on the model")
	ErrMissingID             = errors.New("non-zero identifier is required")
	ErrMissingRecipient      = errors.New("recipient id is required to list notifications")
	ErrMissingTaskIdentifier = errors.New("either task id or task slug is required for association")
	ErrNoIDOnCreate          = errors.New("cannot create a record with an existing id")
	ErrNotFound              = errors.New("record not found in the database")
	ErrNotNull               = errors.New("cannot set a required field to null")
	ErrReadOnly              = errors.New("database or transaction is read-only")
	ErrUpdateAssociations    = errors.New("cannot update record with associated records loaded")

	// API and Server errors
	ErrHTMXOnly    = errors.New("this endpoint is only available to user interface requests")
	ErrNoFormFiles = errors.New("no form files were uploaded")

	// OAuth errors
	ErrOAuthConfig                 = errors.New("invalid OAuth configuration")
	ErrOAuthClientIDRequired       = errors.New("OAuth client ID is required for manual registration")
	ErrOAuthDiscovery              = errors.New("OAuth OIDC discovery failed")
	ErrOAuthDynamicRegistration    = errors.New("OAuth dynamic client registration failed")
	ErrOAuthRegistrationRequired   = errors.New("OAuth client registration is required")
	ErrOAuthStateRequired          = errors.New("OAuth callback state is required")
	ErrOAuthFlowNotFound           = errors.New("OAuth authorization flow not found")
	ErrOAuthMultipleGrants         = errors.New("multiple OAuth grants found for owner and resource")
	ErrOAuthAuthorizationDenied    = errors.New("OAuth authorization was denied")
	ErrOAuthCallbackIssuerMismatch = errors.New("OAuth callback issuer does not match configured issuer")
	ErrOAuthCodeRequired           = errors.New("OAuth callback code is required")
	ErrOAuthCodeExchange           = errors.New("OAuth authorization code exchange failed")
	ErrOAuthRefreshInProgress      = errors.New("OAuth token refresh is already in progress")
	ErrOAuthTokenRequired          = errors.New("OAuth token is required")

	// Model errors
	ErrBAOAgentReference       = errors.New("BAO does not reference this agent")
	ErrBAOAssociation          = errors.New("associated BAO does not match the one assigned to the agent or task")
	ErrBAOInvalidRef           = errors.New("BAO must reference exactly one agent, task, or workflow")
	ErrBAOTaskReference        = errors.New("BAO does not reference this task")
	ErrUsageAssociation        = errors.New("usage does not reference this agent")
	ErrEmptySlug               = errors.New("slug cannot be empty")
	ErrGenerationParent        = errors.New("generation must belong to exactly one release or experiment")
	ErrInvalidBaseModel        = errors.New("base model should either have an ID and created timestamp, or neither")
	ErrKeyIDRequired           = errors.New("key id is required")
	ErrLockerEditionRequired   = errors.New("locker edition is required")
	ErrMissingMetricScoring    = errors.New("missing metric scoring method")
	ErrMissingNotificationType = errors.New("missing notification type")
	ErrMissingExperiment       = errors.New("an associated experiment is required to create a release")
	ErrMissingTaskID           = errors.New("an associated task is required for this model")
	ErrNoHorizon               = errors.New("no horizon invocation state provided for the release")
	ErrRetiredRequired         = errors.New("retired time is required")
	ErrSemanticVersion         = errors.New("a valid semantic version is required for this model")
	ErrShibbolethRequired      = errors.New("shibboleth is required")
	ErrSlugConstraint          = errors.New("could not create a unique slug for this object")
	ErrInvalidChecksum         = errors.New("invalid checksum")
	ErrAttachmentType          = errors.New("attachment type is not compatible with input modality")
	ErrExperimentNotExportable = errors.New("experiment is not exportable")

	// Session errors
	ErrSessionNotFound  = errors.New("session not found")
	ErrNoSubjectID      = errors.New("no subject ID found")
	ErrWrongSubjectType = errors.New("wrong claims subject type for this operation")

	// Experiment Run Errors
	ErrMissingModel          = ExperimentNotReady("no model configured for experiment")
	ErrInvalidModel          = ExperimentNotReady("model is not valid for this experiment")
	ErrModelRestricted       = ExperimentNotReady("model is restricted by a governance policy")
	ErrIncompatibleProvider  = ExperimentNotReady("model provider is not compatible with this experiment")
	ErrMissingContextType    = ExperimentNotReady("no context type configured for experiment")
	ErrMissingInputModality  = ExperimentNotReady("no input modality configured for experiment")
	ErrMissingOutputModality = ExperimentNotReady("no output modality configured for experiment")
	ErrModalityMismatch      = ExperimentNotReady("input and output modalities do not match the model's modalities")
	ErrNoToolsCapability     = ExperimentNotReady("model does not support tools capabilities")
	ErrMissingRenderer       = ExperimentNotReady("no renderer configured for experiment")
	ErrMissingPrompts        = ExperimentNotReady("no prompts configured for experiment")
	ErrPromptRender          = ExperimentNotReady("could not render prompts for this experiment")
	ErrNoTestCases           = ExperimentNotReady("no test cases available for experiment")
	ErrNotRunnableState      = ExperimentNotReady("experiment must be marked as ready to be run")
	ErrImmutableExperiment   = ExperimentNotReady("once experiments are executed, their inference parameters cannot be changed")

	// Logical backup / restore (.endb)
	ErrTargetNotEmpty = errors.New("target database is not empty for require-empty restore")

	// Blob store errors
	ErrBlobDeleteFailed     = errors.New("could not delete blob")
	ErrBlobNotFound         = errors.New("blob not found")
	ErrBlobPutNilReader     = errors.New("blob Put: reader is nil")
	ErrBlobReadFailed       = errors.New("could not read blob")
	ErrInvalidBlobSHA256Hex = errors.New("blob digest must be exactly 64 hexadecimal characters")

	// Vero-backed grants ([models.Grant] in pkg/store/models)
	ErrGrantExhausted    = errors.New("grant has no remaining uses")
	ErrGrantExpired      = errors.New("grant has expired")
	ErrGrantInvalidTTL   = errors.New("grant ttl must be positive")
	ErrGrantNotFound     = errors.New("grant was not found")
	ErrGrantTokenInvalid = errors.New("grant token could not be verified")

	// Catalog errors
	ErrProviderNoDefaultCred        = errors.New("provider has no default credential")
	ErrProviderMultipleDefaultCreds = errors.New("provider has multiple default credentials")
	ErrNoDefaultProvider            = errors.New("no default provider")
	ErrMultipleDefaultProviders     = errors.New("multiple default providers")
	ErrNoDefaultProviderCredential  = errors.New("no default provider credential")
	ErrProviderRequired             = errors.New("provider is required")
	ErrProviderTypeAlreadyExists    = errors.New("provider type already has a configured provider")
	ErrStoreRequired                = errors.New("store is required")

	// Environment errors
	ErrNoDefaultEnvironment        = errors.New("no default environment")
	ErrMultipleDefaultEnvironments = errors.New("multiple default environments")

	// Computed metric errors
	ErrUnknownComputedMetric = errors.New("unknown computed metric")

	// Gyro errors
	ErrGyroNotInitialized      = errors.New("gyro has not been initialized")
	ErrCannotExecuteExperiment = errors.New("missing required resources to execute experiment")
	ErrNoReleaseID             = errors.New("a non-zero release id is required")

	// Media errors
	ErrUnsupportedMediaType = errors.New("unsupported media type")

	// This shouldn't happen errors
	ErrUnknown        = errors.New("an unknown error occurred")
	ErrNotImplemented = errors.New("this operation is not implemented")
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
	New    = errors.New
	Fmt    = fmt.Errorf
	Is     = errors.Is
	As     = errors.As
	Join   = errors.Join
	Unwrap = errors.Unwrap
)

// AsType reports whether err or any error it wraps is assignable to T.
func AsType[T error](err error) (T, bool) {
	return errors.AsType[T](err)
}

// Experiment readiness errors
type ExperimentNotReady string

func (e ExperimentNotReady) Error() string {
	return string(e)
}

// Experiment not exportable
type NotExportableError struct {
	ID     ulid.ULID
	Status enum.ExperimentStatus
}

func (e *NotExportableError) Error() string {
	return fmt.Sprintf("%s: experiment %s has status %s", ErrExperimentNotExportable, e.ID, e.Status)
}

func (e *NotExportableError) Unwrap() error {
	return ErrExperimentNotExportable
}

// ModalityMismatchError describes the specific modality mismatch while
// retaining ErrModalityMismatch for classification by callers.
type ModalityMismatchError string

func (e ModalityMismatchError) Error() string {
	return string(e)
}

func (e ModalityMismatchError) Unwrap() error {
	return ErrModalityMismatch
}
