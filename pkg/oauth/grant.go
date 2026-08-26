// Owner-grant configuration and token lifecycle operations.
package oauth

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/errors"
)

// GrantResource returns the canonical protected resource persisted for an
// owner's current OAuth grant.
func (m *FlowManager) GrantResource(ctx context.Context, owner Owner) (string, error) {
	if m == nil || m.storage == nil || owner.ID.IsZero() || owner.Kind == OwnerKindUnknown {
		return "", errors.ErrOAuthConfig
	}

	grant, err := m.storage.LoadOwnerGrant(ctx, owner.Kind, owner.ID)
	if err != nil {
		return "", err
	}
	if grant == nil || grant.Key.Resource == "" {
		return "", errors.ErrOAuthConfig
	}
	return grant.Key.Resource, nil
}

// Deauthorize removes the owner's token while retaining the grant and
// registered OAuth client needed for a subsequent authorization flow.
func (m *FlowManager) Deauthorize(ctx context.Context, owner Owner) error {
	if m == nil || m.storage == nil || owner.ID.IsZero() || owner.Kind == OwnerKindUnknown {
		return errors.ErrOAuthConfig
	}

	grant, err := m.storage.LoadOwnerGrant(ctx, owner.Kind, owner.ID)
	if err != nil {
		return err
	}
	if grant == nil {
		return nil
	}
	return m.storage.ClearGrantToken(ctx, grant.Key)
}
