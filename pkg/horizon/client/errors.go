package client

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"strings"

	openaigo "github.com/openai/openai-go/v3"
	"go.rtnl.ai/endeavor/pkg/horizon/errors"
	"go.rtnl.ai/endeavor/pkg/telemetry/attrs"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
)

var safeSentinels = []error{
	errors.ErrCatalogConnectivity,
	errors.ErrCatalogEndpointRequired,
	errors.ErrCatalogRequired,
	errors.ErrInferenceConnectivity,
	errors.ErrInferenceRequired,
	errors.ErrInvalidCatalogEndpoint,
	errors.ErrInvalidCredentials,
	errors.ErrInvalidDefaultModel,
	errors.ErrInvalidID,
	errors.ErrInvalidInferenceEndpoint,
	errors.ErrModelSlugRequired,
	errors.ErrNoCatalogModels,
	errors.ErrNoModelOutput,
	errors.ErrRequestFailed,
	errors.ErrUnsupportedAPIType,
	errors.ErrUnsupportedCredentialType,
	errors.ErrUnsupportedProviderType,
}

// safeScopedError returns a client-safe version of err for API responses and persisted status.
// HTTP status codes are preserved; opaque errors are replaced with fallback.
func safeScopedError(ctx context.Context, err, fallback error, scope string) error {
	if err == nil {
		return nil
	}

	if isSafeSentinel(err) {
		return scopedError(scope, err)
	}

	var safe error
	if code, ok := httpStatusCode(err); ok {
		safe = scopedError(scope, fmt.Errorf("%d %s", code, http.StatusText(code)))
		logSanitizedError(ctx, err, safe)
		return safe
	}

	safe = scopedError(scope, fallback)
	logSanitizedError(ctx, err, safe)
	return safe
}

// Returns an error with the scope prepended.
func scopedError(scope string, err error) error {
	if scope == "" {
		return err
	}
	return fmt.Errorf("%s: %w", scope, err)
}

// logSanitizedError records the original and substituted errors on the current span.
func logSanitizedError(ctx context.Context, unsafe, safe error) {
	teltrace.AddSpanEvent(ctx, "horizon.provider.error.sanitized",
		attrs.String("horizon.provider.error.unsafe", errorDetail(unsafe)),
		attrs.String("horizon.provider.error.safe", safe.Error()),
	)
}

// errorDetail extracts a log-safe description without calling Error on fragile API types.
func errorDetail(err error) string {
	if err == nil {
		return ""
	}
	var apiErr *openaigo.Error
	if errors.As(err, &apiErr) {
		return fmt.Sprintf("%d %s", apiErr.StatusCode, apiErr.Message)
	}
	return err.Error()
}

// isSafeSentinel reports whether err is already safe to return to clients.
func isSafeSentinel(err error) bool {
	return slices.ContainsFunc(safeSentinels, func(s error) bool {
		return errors.Is(err, s)
	})
}

// httpStatusCode extracts an HTTP status code from err when present.
func httpStatusCode(err error) (int, bool) {
	var apiErr *openaigo.Error
	if errors.As(err, &apiErr) && apiErr.StatusCode != 0 {
		return apiErr.StatusCode, true
	}

	var code int
	for _, line := range strings.Split(errorDetail(err), "\n") {
		if n, _ := fmt.Sscanf(line, "%d", &code); n == 1 && code >= 100 && code < 600 {
			return code, true
		}
	}
	return 0, false
}
