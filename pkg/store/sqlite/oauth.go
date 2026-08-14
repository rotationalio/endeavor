package sqlite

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
func (t *tx) ClaimFlow(stateHash []byte, now time.Time) (*storeoauth.FlowRecord, error) {
	// TODO: acquire the existing KeyLock for stateHash, perform the conditional
	// update, and release the lock after the transaction completes.
	return nil, errors.ErrNotImplemented
}

// FinishFlow atomically records the terminal flow state.
func (t *tx) FinishFlow(ulid.ULID, storeoauth.FlowStatus, string) error {
	// TODO: use the existing KeyLock and update only from the completing state.
	return errors.ErrNotImplemented
}

// CancelFlow atomically cancels an owner-scoped pending flow.
func (t *tx) CancelFlow(storeoauth.GrantKey, ulid.ULID) error {
	// TODO: acquire the owner/flow KeyLock and perform the conditional update.
	return errors.ErrNotImplemented
}

// ClaimGrantRefresh atomically claims an expired or unclaimed grant refresh.
func (t *tx) ClaimGrantRefresh(grant storeoauth.GrantKey, now, expiresAt time.Time) (*storeoauth.RefreshLease, error) {
	// TODO: acquire the existing grant KeyLock, conditionally update the lease,
	// and return its lease ID.
	return nil, errors.ErrNotImplemented
}

// ReleaseGrantRefresh releases only the matching grant refresh lease.
func (t *tx) ReleaseGrantRefresh(grant storeoauth.GrantKey, leaseID ulid.ULID) error {
	// TODO: acquire the existing grant KeyLock and clear the lease only when
	// the stored lease ID matches.
	return errors.ErrNotImplemented
}
