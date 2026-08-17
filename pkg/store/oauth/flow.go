package oauth

import (
	"context"
	"database/sql"
	"log/slog"

	"go.rtnl.ai/endeavor/pkg/coffer/namespace"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/crud"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/oauth/types"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/rlog"
)

//=============================================================================
// Browser Flow Storage
//=============================================================================

// CreateFlow persists a new awaiting authorization flow and stores its
// transient PKCE verifier in Coffer before creating the database row.
func (r *Repository) CreateFlow(ctx context.Context, record FlowRecord) error {
	secretID := record.CodeVerifierSecretRef
	if record.CodeVerifier != "" {
		secrets, err := r.transactionSecrets()
		if err != nil {
			return err
		}
		id, err := secrets.StoreOpaque(ctx, namespace.OAuthCredentials, record.CodeVerifier)
		if err != nil {
			return err
		}
		secretID = ulid.NullULID{ULID: id, Valid: true}
	}

	flow := &models.OAuthFlow{
		BaseModel:            tidal.BaseModel{ID: record.ID},
		OwnerKind:            record.Owner.OwnerKind,
		OwnerID:              record.Owner.OwnerID,
		OAuthClientID:        record.OAuthClientID,
		FlowKind:             record.FlowKind,
		GrantType:            record.GrantType,
		Resource:             record.Owner.Resource,
		StateHash:            record.StateHash,
		CodeVerifierSecretID: secretID,
		RedirectURL:          sql.NullString{String: record.RedirectURL, Valid: record.RedirectURL != ""},
		AuthorizationURL:     sql.NullString{String: record.AuthorizationURL, Valid: record.AuthorizationURL != ""},
		Status:               record.Status,
		Error:                sql.NullString{String: record.Error, Valid: record.Error != ""},
		ExpiresAt:            record.ExpiresAt,
		ClaimedAt:            sql.NullTime{Time: record.ClaimedAt, Valid: !record.ClaimedAt.IsZero()},
		ClaimExpiresAt:       sql.NullTime{Time: record.ClaimExpiresAt, Valid: !record.ClaimExpiresAt.IsZero()},
	}
	_, err := crud.OAuthFlows.Create(r.tx, flow)
	if err != nil && record.CodeVerifier != "" {
		_ = r.deleteOAuthSecret(ctx, secretID.ULID)
	}
	return err
}

// ClaimFlow atomically claims one unexpired awaiting authorization flow.
func (r *Repository) ClaimFlow(_ context.Context, stateHash []byte) (*FlowRecord, error) {
	// NOTE: this must be implemented in the backend to support atomicity; do
	// not implement it here.
	if backend, ok := r.tx.(FlowStoreBackend); ok {
		return backend.ClaimFlow(stateHash)
	}
	return nil, errors.ErrNotImplemented
}

// FinishFlow records a terminal flow status and error.
func (r *Repository) FinishFlow(_ context.Context, flowID ulid.ULID, status types.FlowStatus, message string) error {
	// NOTE: this must be implemented in the backend to support atomicity; do
	// not implement it here.
	if backend, ok := r.tx.(FlowStoreBackend); ok {
		return backend.FinishFlow(flowID, status, message)
	}
	return errors.ErrNotImplemented
}

// LoadFlow retrieves an owner-scoped browser flow.
func (r *Repository) LoadFlow(_ context.Context, owner GrantKey, flowID ulid.ULID) (*FlowRecord, error) {
	flow, err := crud.OAuthFlows.Retrieve(r.tx, sql.Named("id", flowID))
	if err != nil {
		return nil, err
	}
	if flow.OwnerKind != owner.OwnerKind || flow.OwnerID != owner.OwnerID {
		return nil, errors.ErrNotFound
	}
	return flowRecord(flow), nil
}

// LoadCodeVerifier retrieves a flow's encrypted PKCE verifier from Coffer.
func (r *Repository) LoadCodeVerifier(ctx context.Context, secretID ulid.ULID) (string, error) {
	secrets, err := r.transactionSecrets()
	if err != nil {
		return "", err
	}
	return secrets.LoadOpaque(ctx, namespace.OAuthCredentials, secretID)
}

// DeleteCodeVerifier removes a flow's PKCE verifier after the flow no longer
// needs it.
func (r *Repository) DeleteCodeVerifier(ctx context.Context, id ulid.ULID) error {
	if id.IsZero() {
		return nil
	}
	if err := r.deleteOAuthSecret(ctx, id); err != nil {
		rlog.WarnAttrs(ctx, "OAuth PKCE verifier cleanup failed",
			slog.String("secret_id", id.String()),
			slog.Any("error", err),
		)
		return err
	}
	return nil
}

// CancelFlow transitions an owner-scoped pending flow to canceled.
func (r *Repository) CancelFlow(_ context.Context, grant GrantKey, flowID ulid.ULID) error {
	// NOTE: this must be implemented in the backend to support atomicity; do
	// not implement it here.
	if backend, ok := r.tx.(FlowStoreBackend); ok {
		return backend.CancelFlow(grant, flowID)
	}
	return errors.ErrNotImplemented
}

// flowRecord converts an oauth_flows row into the durable flow abstraction
// shared by the OAuth manager and database-specific flow backends.
func flowRecord(row *models.OAuthFlow) *FlowRecord {
	return &FlowRecord{
		ID:                    row.ID,
		Owner:                 GrantKey{OwnerKind: row.OwnerKind, OwnerID: row.OwnerID, Resource: row.Resource},
		OAuthClientID:         row.OAuthClientID,
		FlowKind:              types.FlowKind(row.FlowKind),
		GrantType:             types.GrantType(row.GrantType),
		StateHash:             append([]byte(nil), row.StateHash...),
		CodeVerifierSecretRef: row.CodeVerifierSecretID,
		RedirectURL:           row.RedirectURL.String,
		AuthorizationURL:      row.AuthorizationURL.String,
		Status:                row.Status,
		Error:                 row.Error.String,
		ExpiresAt:             row.ExpiresAt,
		ClaimedAt:             row.ClaimedAt.Time,
		ClaimExpiresAt:        row.ClaimExpiresAt.Time,
	}
}
