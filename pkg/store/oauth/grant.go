package oauth

import (
	"context"
	"database/sql"
	"time"

	"go.rtnl.ai/endeavor/pkg/coffer/credentials"
	"go.rtnl.ai/endeavor/pkg/coffer/namespace"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/crud"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/oauth/types"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
	"golang.org/x/oauth2"
)

//=============================================================================
// Grant and Token Storage
//=============================================================================

// LoadGrant retrieves an owner's grant for a protected resource.
func (r *Repository) LoadGrant(_ context.Context, key GrantKey) (*GrantRecord, error) {
	cursor, err := crud.OAuthGrants.List(r.tx,
		filter.Where("owner_kind", filter.Eq, key.OwnerKind).
			And("owner_id", filter.Eq, key.OwnerID).
			And("resource", filter.Eq, key.Resource))
	if err != nil {
		return nil, err
	}
	grants, err := cursor.List()
	cursor.CloseRows()
	if err != nil {
		return nil, err
	}
	if len(grants) == 0 {
		return nil, errors.ErrNotFound
	}
	if len(grants) > 1 {
		return nil, errors.ErrOAuthMultipleGrants
	}
	return grantRecord(grants[0]), nil
}

// LoadOwnerGrant retrieves the single OAuth grant currently associated with
// an owner, regardless of its canonical protected-resource value.
func (r *Repository) LoadOwnerGrant(_ context.Context, ownerKind types.OwnerKind, ownerID ulid.ULID) (*GrantRecord, error) {
	cursor, err := crud.OAuthGrants.List(r.tx, filter.Where("owner_kind", filter.Eq, ownerKind).And("owner_id", filter.Eq, ownerID))
	if err != nil {
		return nil, err
	}

	grants, err := cursor.List()
	cursor.CloseRows()
	if err != nil {
		return nil, err
	}

	if len(grants) == 0 {
		return nil, errors.ErrNotFound
	}

	if len(grants) > 1 {
		// NOTE: Currently, only integrations are using these oauth grants, and a single integration
		// will only have one grant for a single resource, however, if we ever have an owner type
		// that needs to manage multiple grants, this check will need to be updated somehow.
		return nil, errors.ErrOAuthMultipleGrants
	}

	return grantRecord(grants[0]), nil
}

// Persists an owner grant without changing its token; an existing record is
// updated while an absent record is inserted.
func (r *Repository) saveGrant(_ context.Context, grant GrantRecord) error {
	grantRow := oauthGrant(grant)
	if grantRow.ID.IsZero() {
		_, err := crud.OAuthGrants.Create(r.tx, grantRow)
		return err
	}
	return crud.OAuthGrants.Update(r.tx, grantRow)
}

// SaveGrantToken encrypts and persists a token grant together with its owner
// reference and expiry.
func (r *Repository) SaveGrantToken(ctx context.Context, key GrantKey, token *oauth2.Token) error {
	if token == nil {
		return errors.ErrOAuthTokenRequired
	}

	grant, err := r.LoadGrant(ctx, key)
	if err != nil {
		return err
	}

	secrets, err := r.transactionSecrets()
	if err != nil {
		return err
	}
	newID, err := secrets.Store(ctx, namespace.OAuthCredentials, credentials.OAuth2Token(token))
	if err != nil {
		return err
	}

	oldSecret := grant.TokenRef
	grant.TokenRef = ulid.NullULID{ULID: newID, Valid: true}
	grant.TokenExpiry = token.Expiry
	if err = r.saveGrant(ctx, *grant); err != nil {
		_ = r.deleteOAuthSecret(ctx, newID)
		return err
	}

	if oldSecret.Valid && oldSecret.ULID != newID {
		if err := r.deleteOAuthSecret(ctx, oldSecret.ULID); err != nil {
			return err
		}
	}
	return nil
}

// Removes an unusable token while preserving the client and grant configuration
// needed to begin authorization again.
func (r *Repository) ClearGrantToken(ctx context.Context, key GrantKey) error {
	grant, err := r.LoadGrant(ctx, key)
	if err != nil {
		return err
	}
	oldSecret := grant.TokenRef
	grant.TokenRef = ulid.NullULID{}
	grant.TokenExpiry = time.Time{}
	if err = r.saveGrant(ctx, *grant); err != nil {
		return err
	}
	if oldSecret.Valid {
		return r.deleteOAuthSecret(ctx, oldSecret.ULID)
	}
	return nil
}

// ClaimGrantRefresh claims the right to refresh a grant until expiresAt.
func (r *Repository) ClaimGrantRefresh(_ context.Context, key GrantKey, duration time.Duration) (*RefreshLease, error) {
	// NOTE: this must be implemented in the backend to support atomicity; do
	// not implement it here.
	if backend, ok := r.tx.(GrantStoreBackend); ok {
		return backend.ClaimGrantRefresh(key, duration)
	}
	return nil, errors.ErrNotImplemented
}

// ReleaseGrantRefresh releases a refresh lease only when it matches leaseID.
func (r *Repository) ReleaseGrantRefresh(_ context.Context, key GrantKey, leaseID ulid.ULID) error {
	// NOTE: this must be implemented in the backend to support atomicity; do
	// not implement it here.
	if backend, ok := r.tx.(GrantStoreBackend); ok {
		return backend.ReleaseGrantRefresh(key, leaseID)
	}
	return errors.ErrNotImplemented
}

// DeleteGrant removes an owner's grant and releases its token reference.
func (r *Repository) DeleteGrant(ctx context.Context, key GrantKey) error {
	grant, err := r.LoadGrant(ctx, key)
	if err != nil {
		return err
	}
	if _, err = crud.OAuthGrants.Delete(r.tx, sql.Named("id", grant.ID)); err != nil {
		return err
	}
	if grant.TokenRef.Valid {
		if err := r.deleteOAuthSecret(ctx, grant.TokenRef.ULID); err != nil {
			return err
		}
	}
	return nil
}

// Invalidates pending browser flows and removes the grant's token while
// retaining its potentially shared OAuth client registration.
func (r *Repository) DeleteGrantConfiguration(ctx context.Context, key GrantKey) error {
	grant, err := r.LoadGrant(ctx, key)
	if err != nil {
		return err
	}
	if err = r.invalidatePendingFlows(ctx, key); err != nil {
		return err
	}
	return r.DeleteGrant(ctx, grant.Key)
}

// LoadToken retrieves and decrypts a token referenced by a grant.
func (r *Repository) LoadToken(ctx context.Context, secretID ulid.ULID) (*oauth2.Token, error) {
	secrets, err := r.transactionSecrets()
	if err != nil {
		return nil, err
	}
	creds, err := secrets.Load(ctx, namespace.OAuthCredentials, secretID)
	if err != nil {
		return nil, err
	}
	return creds.OAuth2Token()
}

// oauthGrant converts an owner grant into the database model used for the
// oauth_grants table.
func oauthGrant(record GrantRecord) *models.OAuthGrant {
	return &models.OAuthGrant{
		BaseModel:      tidal.BaseModel{ID: record.ID},
		OwnerKind:      record.Key.OwnerKind,
		OwnerID:        record.Key.OwnerID,
		OAuthClientID:  record.OAuthClientID,
		GrantType:      record.GrantType,
		Resource:       record.Key.Resource,
		TokenSecretID:  record.TokenRef,
		Scopes:         fields.NullStringArray{StringArray: record.Scopes, Valid: record.Scopes != nil},
		TokenExpiry:    sql.NullTime{Time: record.TokenExpiry, Valid: !record.TokenExpiry.IsZero()},
		RefreshLeaseID: record.RefreshLeaseID,
		RefreshLeaseExpiresAt: sql.NullTime{
			Time:  record.RefreshLeaseExpiresAt,
			Valid: !record.RefreshLeaseExpiresAt.IsZero(),
		},
	}
}

// grantRecord converts an oauth_grants row into an owner-scoped grant
// record using the lookup key that established its owner and resource.
func grantRecord(row *models.OAuthGrant) *GrantRecord {
	return &GrantRecord{
		ID:                    row.ID,
		Key:                   GrantKey{OwnerKind: row.OwnerKind, OwnerID: row.OwnerID, Resource: row.Resource},
		OAuthClientID:         row.OAuthClientID,
		GrantType:             types.GrantType(row.GrantType),
		TokenRef:              row.TokenSecretID,
		Scopes:                append([]string(nil), row.Scopes.StringArray...),
		TokenExpiry:           row.TokenExpiry.Time,
		RefreshLeaseID:        row.RefreshLeaseID,
		RefreshLeaseExpiresAt: row.RefreshLeaseExpiresAt.Time,
		Modified:              row.Modified.Time(),
	}
}
