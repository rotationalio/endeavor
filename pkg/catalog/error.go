package catalog

import "go.rtnl.ai/endeavor/pkg/horizon/client/types"

// catalogFetchError wraps a catalog fetch failure with the persisted provider status.
// Background workers treat this as a completed task; SyncProvider surfaces err to callers.
type catalogFetchError struct {
	status types.Status
	err    error
}

func (e *catalogFetchError) Error() string { return e.err.Error() }
func (e *catalogFetchError) Unwrap() error { return e.err }
