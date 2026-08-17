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
	// claimFlowQuery finds the flow for this callback. The flow must still be
	// within its overall lifetime, and it must either be awaiting its first
	// callback or have a previous processing lease that has expired. The caller
	// holds SQLite's key lock so two nodes cannot claim it at the same time.
	claimFlowQuery = `
		SELECT id, owner_kind, owner_id, oauth_client_id, resource, flow_kind, grant_type, state_hash,
			code_verifier_secret_id, redirect_url, authorization_url, status, error,
			expires_at, claimed_at, claim_expires_at, created, modified
		FROM oauth_flows
		WHERE state_hash = :state_hash AND expires_at > :now
			AND (status = 'awaiting' OR claim_expires_at <= :now)`

	// claimFlowUpdateQuery marks the flow as being processed and gives the
	// processing node a short lease. The WHERE clause makes sure the flow is
	// still available before changing it.
	claimFlowUpdateQuery = `
		UPDATE oauth_flows
		SET status = 'completing', claimed_at = :claimed_at,
			claim_expires_at = :claim_expires_at, modified = :modified
		WHERE id = :id AND (status = 'awaiting' OR claim_expires_at <= :now)`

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

	// claimGrantRefreshQuery finds the grant for this owner and resource while
	// the caller holds its SQLite key lock. This makes nodes check the refresh
	// lease one at a time.
	claimGrantRefreshQuery = `
		SELECT id, refresh_lease_id, refresh_lease_expires_at
		FROM oauth_grants
		WHERE owner_kind = :owner_kind AND owner_id = :owner_id AND resource = :resource`

	// claimGrantRefreshUpdateQuery gives the grant to this refresher only when
	// no other refresher owns it, or the previous lease has expired.
	claimGrantRefreshUpdateQuery = `
		UPDATE oauth_grants
		SET refresh_lease_id = :lease_id, refresh_lease_expires_at = :expires_at, modified = :modified
		WHERE id = :id AND (refresh_lease_id IS NULL OR refresh_lease_expires_at <= :now)`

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
	row := &models.OAuthFlow{}
	err := row.Scan(tidal.Retrieve, t.QueryRow(claimFlowQuery,
		sql.Named("state_hash", stateHash), sql.Named("now", now)))
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.ErrNotFound
		}
		return nil, err
	}
	claimExpires := now.Add(5 * time.Minute)
	result, err := t.Exec(claimFlowUpdateQuery,
		sql.Named("claimed_at", now), sql.Named("claim_expires_at", claimExpires),
		sql.Named("modified", now), sql.Named("id", row.ID), sql.Named("now", now))
	if err != nil {
		return nil, err
	}

	// Mark the row as completing with a bounded claim window. A later
	// callback can reclaim the flow if the original node disappears.
	if n, _ := result.RowsAffected(); n == 0 {
		return nil, errors.ErrCASFailed
	}
	row.Status = oauthtypes.FlowCompleting
	row.ClaimedAt = sql.NullTime{Time: now, Valid: true}
	row.ClaimExpiresAt = sql.NullTime{Time: claimExpires, Valid: true}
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
	var id ulid.ULID
	var leaseID ulid.NullULID
	var leaseExpires sql.NullTime
	err := t.QueryRow(claimGrantRefreshQuery,
		sql.Named("owner_kind", owner.OwnerKind),
		sql.Named("owner_id", owner.OwnerID),
		sql.Named("resource", owner.Resource)).
		Scan(&id, &leaseID, &leaseExpires)
	if err != nil {
		return nil, err
	}
	if leaseID.Valid && leaseExpires.Valid && leaseExpires.Time.After(now) {
		return nil, nil
	}

	newLease := ulid.MakeSecure()
	result, err := t.Exec(claimGrantRefreshUpdateQuery,
		sql.Named("lease_id", newLease), sql.Named("expires_at", expiresAt),
		sql.Named("modified", now), sql.Named("id", id), sql.Named("now", now))
	if err != nil {
		return nil, err
	}
	if n, _ := result.RowsAffected(); n == 0 {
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
