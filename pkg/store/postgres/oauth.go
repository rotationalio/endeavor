package postgres

import (
	"time"

	"go.rtnl.ai/endeavor/pkg/errors"
	storeoauth "go.rtnl.ai/endeavor/pkg/store/oauth"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// OAuth Flow Backend
//=============================================================================

var _ storeoauth.FlowStoreBackend = (*tx)(nil)
var _ storeoauth.GrantStoreBackend = (*tx)(nil)

// ClaimFlow atomically claims an unexpired OAuth flow.
func (t *tx) ClaimFlow([]byte, time.Time) (*storeoauth.FlowRecord, error) {
	// TODO: SELECT the awaiting flow FOR UPDATE, verify state and expiry, then
	// transition it to completing before returning the record.
	return nil, errors.ErrNotImplemented
}

// FinishFlow atomically records the terminal flow state.
func (t *tx) FinishFlow(ulid.ULID, storeoauth.FlowStatus, string) error {
	// TODO: update oauth_flows only from the completing state.
	return errors.ErrNotImplemented
}

// CancelFlow atomically cancels an owner-scoped pending flow.
func (t *tx) CancelFlow(storeoauth.GrantKey, ulid.ULID) error {
	// TODO: lock and update the owner-scoped oauth_flows row.
	return errors.ErrNotImplemented
}

// ClaimGrantRefresh atomically claims an expired or unclaimed grant refresh.
func (t *tx) ClaimGrantRefresh(storeoauth.GrantKey, time.Time, time.Time) (*storeoauth.RefreshLease, error) {
	// TODO: conditionally update the grant refresh lease and return its lease ID.
	return nil, errors.ErrNotImplemented
}

// ReleaseGrantRefresh releases only the matching grant refresh lease.
func (t *tx) ReleaseGrantRefresh(storeoauth.GrantKey, ulid.ULID) error {
	// TODO: conditionally clear the lease by grant key and lease ID.
	return errors.ErrNotImplemented
}
