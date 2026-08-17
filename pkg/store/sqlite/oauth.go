package sqlite

import (
	"database/sql"
	"time"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	storeoauth "go.rtnl.ai/endeavor/pkg/store/oauth"
	oauthtypes "go.rtnl.ai/endeavor/pkg/store/oauth/types"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/ulid"
)

const (
	// claimFlowQuery claims the flow for this callback. The flow must still be
	// within its overall lifetime, and it must either be awaiting its first
	// callback or have a previous processing lease that has expired. Keeping the
	// availability check in the UPDATE avoids upgrading a stale SQLite read
	// transaction after another worker has claimed the flow.
	claimFlowQuery = `
		UPDATE oauth_flows
		SET status = 'completing', claimed_at = :claimed_at,
			claim_expires_at = :claim_expires_at, modified = :modified
		WHERE state_hash = :state_hash AND expires_at > :now
			AND (status = 'awaiting' OR claim_expires_at <= :now)
		RETURNING id, owner_kind, owner_id, oauth_client_id, resource, flow_kind, grant_type, state_hash,
			code_verifier_secret_id, redirect_url, authorization_url, status, error,
			expires_at, claimed_at, claim_expires_at, created, modified`

	// finishFlowQuery records the final result for a flow being processed. It
	// also removes the processing lease and PKCE verifier reference.
	finishFlowQuery = `
		UPDATE oauth_flows
		SET status = :status, error = :error, code_verifier_secret_id = NULL,
			claim_expires_at = NULL, modified = :modified
		WHERE id = :id AND status = 'completing'`

	// cancelFlowQuery cancels a pending flow for the requested owner. It allows
	// cancellation before or during callback processing and removes the PKCE
	// verifier reference.
	cancelFlowQuery = `
		UPDATE oauth_flows
		SET status = 'canceled', code_verifier_secret_id = NULL, modified = :modified
		WHERE id = :id AND owner_kind = :owner_kind AND owner_id = :owner_id
			AND status IN ('awaiting', 'completing')`

	// claimGrantRefreshUpdateQuery gives the grant to this refresher only when
	// no other refresher owns it, or the previous lease has expired. Keeping
	// the availability check in the UPDATE is important: a SELECT followed by
	// an UPDATE can leave SQLite trying to upgrade a stale read transaction
	// after another worker has committed the lease.
	claimGrantRefreshUpdateQuery = `
		UPDATE oauth_grants
		SET refresh_lease_id = :lease_id, refresh_lease_expires_at = :expires_at, modified = :modified
		WHERE owner_kind = :owner_kind AND owner_id = :owner_id AND resource = :resource
			AND (refresh_lease_id IS NULL OR refresh_lease_expires_at <= :now)`

	// claimGrantRefreshExistsQuery preserves the not-found behavior when the
	// conditional UPDATE affected no rows because the grant does not exist
	// (rather than because another refresher currently owns its lease).
	claimGrantRefreshExistsQuery = `
		SELECT id
		FROM oauth_grants
		WHERE owner_kind = :owner_kind AND owner_id = :owner_id AND resource = :resource`

	// releaseGrantRefreshQuery clears the lease only if it still belongs to
	// this refresher. An older refresher cannot release a newer lease.
	releaseGrantRefreshQuery = `
		UPDATE oauth_grants
		SET refresh_lease_id = NULL, refresh_lease_expires_at = NULL, modified = :modified
		WHERE owner_kind = :owner_kind AND owner_id = :owner_id AND resource = :resource
			AND refresh_lease_id = :lease_id`
)

//=============================================================================
// OAuth Flow Backend
//=============================================================================

var _ storeoauth.FlowStoreBackend = (*tx)(nil)
var _ storeoauth.GrantStoreBackend = (*tx)(nil)

// ClaimFlow atomically claims an unexpired OAuth flow.
func (t *tx) ClaimFlow(stateHash []byte) (*storeoauth.FlowRecord, error) {
	// SQLite has no SELECT ... FOR UPDATE, so serialize this state hash with
	// the transaction key lock before checking and updating the flow.
	now := time.Now()
	t.Lock(stateHash)
	defer t.Unlock(stateHash)
	claimExpires := now.Add(5 * time.Minute)
	row := &models.OAuthFlow{}
	err := row.Scan(tidal.Retrieve, t.QueryRow(claimFlowQuery,
		sql.Named("claimed_at", now), sql.Named("claim_expires_at", claimExpires),
		sql.Named("modified", now), sql.Named("state_hash", stateHash),
		sql.Named("now", now)))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) || errors.Is(err, tidal.ErrNotFound) {
			return nil, errors.ErrNotFound
		}
		return nil, err
	}

	// Mark the row as completing with a bounded claim window. A later
	// callback can reclaim the flow if the original node disappears.
	return sqliteFlowRecord(row), nil
}

// FinishFlow atomically records the terminal flow state.
func (t *tx) FinishFlow(id ulid.ULID, status oauthtypes.FlowStatus, message string) error {
	key := id.Bytes()
	t.Lock(key)
	defer t.Unlock(key)
	result, err := t.Exec(finishFlowQuery,
		sql.Named("status", status), sql.Named("error", sql.NullString{String: message, Valid: message != ""}),
		sql.Named("modified", time.Now()), sql.Named("id", id))
	if err != nil {
		return err
	}
	if n, _ := result.RowsAffected(); n == 0 {
		return errors.ErrCASFailed
	}
	return nil
}

// CancelFlow atomically cancels an owner-scoped pending flow.
func (t *tx) CancelFlow(owner storeoauth.GrantKey, id ulid.ULID) error {
	key := []byte(owner.OwnerKind.String() + "\x00" + owner.OwnerID.String() + "\x00" + owner.Resource)
	t.Lock(key)
	defer t.Unlock(key)
	result, err := t.Exec(cancelFlowQuery,
		sql.Named("modified", time.Now()), sql.Named("id", id),
		sql.Named("owner_kind", owner.OwnerKind), sql.Named("owner_id", owner.OwnerID))
	if err != nil {
		return err
	}
	if n, _ := result.RowsAffected(); n == 0 {
		return errors.ErrCASFailed
	}
	return nil
}

// ClaimGrantRefresh atomically claims an expired or unclaimed grant refresh.
func (t *tx) ClaimGrantRefresh(owner storeoauth.GrantKey, duration time.Duration) (*storeoauth.RefreshLease, error) {
	// Serialize refresh decisions for this owner/resource pair because SQLite
	// cannot provide a row-level FOR UPDATE lock.
	now := time.Now()
	expiresAt := now.Add(duration)
	key := []byte(owner.OwnerKind.String() + "\x00" + owner.OwnerID.String() + "\x00" + owner.Resource)
	t.Lock(key)
	defer t.Unlock(key)

	newLease := ulid.MakeSecure()
	result, err := t.Exec(claimGrantRefreshUpdateQuery,
		sql.Named("lease_id", newLease), sql.Named("expires_at", expiresAt),
		sql.Named("modified", now), sql.Named("owner_kind", owner.OwnerKind),
		sql.Named("owner_id", owner.OwnerID), sql.Named("resource", owner.Resource),
		sql.Named("now", now))
	if err != nil {
		return nil, err
	}
	if n, _ := result.RowsAffected(); n == 0 {
		// A zero-row conditional update is the normal result for an active
		// lease. Check existence only to retain ErrNotFound for a missing
		// grant; this query does not participate in the claim decision.
		var id ulid.ULID
		if err := t.QueryRow(claimGrantRefreshExistsQuery,
			sql.Named("owner_kind", owner.OwnerKind),
			sql.Named("owner_id", owner.OwnerID),
			sql.Named("resource", owner.Resource)).Scan(&id); err != nil {
			return nil, err
		}
		return nil, nil
	}
	return &storeoauth.RefreshLease{ID: newLease, ExpiresAt: expiresAt}, nil
}

// ReleaseGrantRefresh releases only the matching grant refresh lease.
func (t *tx) ReleaseGrantRefresh(owner storeoauth.GrantKey, leaseID ulid.ULID) error {
	key := []byte(owner.OwnerKind.String() + "\x00" + owner.OwnerID.String() + "\x00" + owner.Resource)
	t.Lock(key)
	defer t.Unlock(key)
	result, err := t.Exec(releaseGrantRefreshQuery,
		sql.Named("modified", time.Now()), sql.Named("owner_kind", owner.OwnerKind),
		sql.Named("owner_id", owner.OwnerID),
		sql.Named("resource", owner.Resource), sql.Named("lease_id", leaseID))
	if err != nil {
		return err
	}
	if n, _ := result.RowsAffected(); n == 0 {
		return errors.ErrCASFailed
	}
	return nil
}

func sqliteFlowRecord(row *models.OAuthFlow) *storeoauth.FlowRecord {
	return &storeoauth.FlowRecord{
		ID:            row.ID,
		Owner:         storeoauth.GrantKey{OwnerKind: row.OwnerKind, OwnerID: row.OwnerID, Resource: row.Resource},
		OAuthClientID: row.OAuthClientID, FlowKind: row.FlowKind, GrantType: row.GrantType,
		StateHash: row.StateHash, CodeVerifierSecretRef: row.CodeVerifierSecretID,
		RedirectURL:      row.RedirectURL.String,
		AuthorizationURL: row.AuthorizationURL.String, Status: row.Status,
		Error: row.Error.String, ExpiresAt: row.ExpiresAt,
		ClaimedAt: row.ClaimedAt.Time, ClaimExpiresAt: row.ClaimExpiresAt.Time,
	}
}
