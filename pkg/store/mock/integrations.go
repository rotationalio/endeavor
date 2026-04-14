package mock

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// Integration Transaction Methods
//===========================================================================

func (t *Tx) ListIntegrations(*models.ULIDCursor) (*models.IntegrationsPage, error) {
	return nil, nil
}

func (t *Tx) CreateIntegration(*models.Integration) error {
	return nil
}

func (t *Tx) RetrieveIntegration(id ulid.ULID) (*models.Integration, error) {
	if t.OnRetrieveIntegration != nil {
		return t.OnRetrieveIntegration(id)
	}
	return nil, nil
}

func (t *Tx) UpdateIntegration(u *models.Integration) error {
	if t.OnUpdateIntegration != nil {
		return t.OnUpdateIntegration(u)
	}
	return nil
}

func (t *Tx) DeleteIntegration(ulid.ULID) error {
	return nil
}

//===========================================================================
// Integration Store Methods
//===========================================================================

func (s *Store) ListIntegrations(context.Context, *models.ULIDCursor) (*models.IntegrationsPage, error) {
	return nil, nil
}

func (s *Store) CreateIntegration(context.Context, *models.Integration) error {
	return nil
}

func (s *Store) RetrieveIntegration(ctx context.Context, id ulid.ULID) (*models.Integration, error) {
	if s.OnRetrieveIntegration != nil {
		return s.OnRetrieveIntegration(ctx, id)
	}
	return nil, nil
}

func (s *Store) UpdateIntegration(context.Context, *models.Integration) error {
	return nil
}

func (s *Store) DeleteIntegration(context.Context, ulid.ULID) error {
	return nil
}
