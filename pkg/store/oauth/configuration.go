package oauth

import (
	"context"
	"database/sql"
	"fmt"
	"slices"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/crud"
	"go.rtnl.ai/endeavor/pkg/store/oauth/types"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

// Durable status used when a client change invalidates an unfinished browser
// authorization flow.
const configurationChangedError = "oauth_configuration_changed"

// Persists an OAuth client and owner grant in the repository's existing
// transaction. Incompatible changes clear stale token and browser-flow state
// before the replacement grant becomes usable.
func (r *Repository) SaveClientGrant(
	ctx context.Context,
	client ClientRecord,
	secret ClientSecretMaterial,
	grant GrantRecord,
) error {
	if client.ID.IsZero() {
		client.ID = ulid.MakeSecure()
	}
	grant.OAuthClientID = client.ID

	var (
		currentGrant  *GrantRecord
		currentClient *ClientRecord
		oldToken      ulid.NullULID
		compatible    bool
	)

	loadedGrant, err := r.LoadGrant(ctx, grant.Key)
	switch {
	case err == nil:
		// Compare the two grants to see if they are compatible and we can reuse
		// the current grant's secrets and flows.
		currentGrant = loadedGrant
		grant.ID = currentGrant.ID
		currentClient, err = r.LoadClientByID(ctx, currentGrant.OAuthClientID)
		if err != nil {
			return err
		}
		compatible = configurationCompatible(currentClient, currentGrant, client, grant)
		if compatible {
			// Reuse the old token and lease.
			grant.TokenRef = currentGrant.TokenRef
			grant.TokenExpiry = currentGrant.TokenExpiry
			grant.RefreshLeaseID = currentGrant.RefreshLeaseID
			grant.RefreshLeaseExpiresAt = currentGrant.RefreshLeaseExpiresAt
		} else {
			// Invalidate the old token and lease.
			oldToken = currentGrant.TokenRef
			grant.TokenRef = ulid.NullULID{}
			grant.TokenExpiry = sql.NullTime{}.Time
			grant.RefreshLeaseID = ulid.NullULID{}
			grant.RefreshLeaseExpiresAt = sql.NullTime{}.Time
		}
	case errors.Is(err, errors.ErrNotFound), errors.Is(err, errors.TidalErrNotFound):
		// This is the first grant for the owner and resource.
		grant.ID = ulid.ULID{}
	default:
		return fmt.Errorf("load current OAuth grant: %w", err)
	}

	if err = r.saveClient(ctx, client, secret); err != nil {
		return fmt.Errorf("save OAuth client: %w", err)
	}
	if err = r.saveGrant(ctx, grant); err != nil {
		return fmt.Errorf("save OAuth grant: %w", err)
	}

	if currentGrant == nil || compatible {
		// No cleanup because the configuration is compatible.
		return nil
	}

	// Invalidate old grant flows and token.
	if err = r.invalidatePendingFlows(ctx, grant.Key); err != nil {
		return err
	}
	if oldToken.Valid {
		if err = r.deleteOAuthSecret(ctx, oldToken.ULID); err != nil {
			return err
		}
	}

	// If the client ID changed, clear the old client secret.
	if currentClient.ID != client.ID {
		if err = r.clearUnusedClientSecret(ctx, currentClient.ID); err != nil {
			return err
		}
	}
	return nil
}

// Reports whether an existing token remains valid for a replacement
// configuration.
func configurationCompatible(
	currentClient *ClientRecord,
	currentGrant *GrantRecord,
	nextClient ClientRecord,
	nextGrant GrantRecord,
) bool {
	return currentClient.ID == nextClient.ID && // Client IDs match
		currentClient.Key == nextClient.Key && // Client keys match
		currentClient.TokenEndpointAuthMethod == nextClient.TokenEndpointAuthMethod && // Token endpoint auth method matches
		currentGrant.GrantType == nextGrant.GrantType && // Grant types match
		slices.Equal(currentGrant.Scopes, nextGrant.Scopes) // Scopes match
}

// Marks unfinished flows terminal and removes their encrypted PKCE material.
func (r *Repository) invalidatePendingFlows(ctx context.Context, key GrantKey) error {
	cursor, err := crud.OAuthFlows.List(r.tx,
		filter.Where("owner_kind", filter.Eq, key.OwnerKind).
			And("owner_id", filter.Eq, key.OwnerID).
			And("resource", filter.Eq, key.Resource))
	// TODO: And("status", filter.NotIn, []types.FlowStatus{types.FlowAwaiting, types.FlowCompleting})
	if err != nil {
		return err
	}
	flows, err := cursor.List()
	_ = cursor.CloseRows()
	if err != nil {
		return err
	}

	for _, flow := range flows {
		// TODO: remove this when tidal has filter.NotIn; use the following on the list filter above:
		// .And("status", filter.NotIn, []types.FlowStatus{types.FlowAwaiting, types.FlowCompleting})
		if flow.Status != types.FlowAwaiting && flow.Status != types.FlowCompleting {
			// Already completed flow
			continue
		}

		verifier := flow.CodeVerifierSecretID
		flow.CodeVerifierSecretID = ulid.NullULID{}
		flow.AuthorizationURL = sql.NullString{}
		flow.Status = types.FlowFailed
		flow.Error = sql.NullString{String: configurationChangedError, Valid: true}
		if err = crud.OAuthFlows.Update(r.tx, flow); err != nil {
			return err
		}
		if verifier.Valid {
			if err = r.deleteOAuthSecret(ctx, verifier.ULID); err != nil {
				return err
			}
		}
	}
	return nil
}

// Removes secret material from an old client after its final grant moves away.
func (r *Repository) clearUnusedClientSecret(ctx context.Context, clientID ulid.ULID) error {
	cursor, err := crud.OAuthGrants.List(r.tx, filter.Where("oauth_client_id", filter.Eq, clientID))
	if err != nil {
		return err
	}
	grants, err := cursor.List()
	_ = cursor.CloseRows()
	if err != nil || len(grants) != 0 {
		return err
	}

	client, err := r.LoadClientByID(ctx, clientID)
	if err != nil {
		return err
	}
	if !client.ClientSecretRef.Valid {
		return nil
	}
	client.ClientSecretRef = ulid.NullULID{}
	return r.saveClient(ctx, *client, ClientSecretMaterial{})
}
