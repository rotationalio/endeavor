package catalog

import (
	"fmt"
	"net/http"
	"strings"

	"go.rtnl.ai/endeavor/pkg/errors"
	horizonerrors "go.rtnl.ai/horizon/errors"
	"go.rtnl.ai/horizon/provider"
)

// catalogFetchError wraps a catalog fetch failure with the persisted provider status.
// Background workers treat this as a completed task; SyncProvider surfaces err to callers.
type catalogFetchError struct {
	status provider.Status
	err    error
}

func (e *catalogFetchError) Error() string { return e.err.Error() }
func (e *catalogFetchError) Unwrap() error { return e.err }

// catalogStatus recognizes auth failures from both SDK and Horizon HTTP clients.
func catalogStatus(err error) provider.Status {
	// The pinned Horizon classifier handles SDK errors, but its HTTP client
	// returns a joined request-failed sentinel and status text instead.
	if errors.Is(err, horizonerrors.ErrRequestFailed) {
		for _, code := range []int{http.StatusUnauthorized, http.StatusForbidden} {
			if strings.Contains(err.Error(), fmt.Sprintf("%d %s", code, http.StatusText(code))) {
				return provider.StatusAuthRequired
			}
		}
	}
	return provider.StatusFromError(err)
}
