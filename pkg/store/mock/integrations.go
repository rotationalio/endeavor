package mock

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// Integration Transaction methods
//===========================================================================

func (t *Tx) ListIntegrations(page *models.ULIDCursor) (*models.IntegrationsPage, error) {
	mustOn("OnListIntegrations", t.OnListIntegrations)
	return t.OnListIntegrations(page)
}

func (t *Tx) CreateIntegration(in *models.Integration) error {
	mustOn("OnCreateIntegration", t.OnCreateIntegration)
	return t.OnCreateIntegration(in)
}

func (t *Tx) RetrieveIntegration(id ulid.ULID) (*models.Integration, error) {
	mustOn("OnRetrieveIntegration", t.OnRetrieveIntegration)
	return t.OnRetrieveIntegration(id)
}

func (t *Tx) UpdateIntegration(u *models.Integration) error {
	mustOn("OnUpdateIntegration", t.OnUpdateIntegration)
	return t.OnUpdateIntegration(u)
}

func (t *Tx) DeleteIntegration(id ulid.ULID) error {
	mustOn("OnDeleteIntegration", t.OnDeleteIntegration)
	return t.OnDeleteIntegration(id)
}

//===========================================================================
// Integration Store methods
//===========================================================================

func (s *Store) ListIntegrations(ctx context.Context, page *models.ULIDCursor) (*models.IntegrationsPage, error) {
	mustOn("OnListIntegrations", s.OnListIntegrations)
	return s.OnListIntegrations(ctx, page)
}

func (s *Store) CreateIntegration(ctx context.Context, in *models.Integration) error {
	mustOn("OnCreateIntegration", s.OnCreateIntegration)
	return s.OnCreateIntegration(ctx, in)
}

func (s *Store) RetrieveIntegration(ctx context.Context, id ulid.ULID) (*models.Integration, error) {
	mustOn("OnRetrieveIntegration", s.OnRetrieveIntegration)
	return s.OnRetrieveIntegration(ctx, id)
}

func (s *Store) UpdateIntegration(ctx context.Context, u *models.Integration) error {
	mustOn("OnUpdateIntegration", s.OnUpdateIntegration)
	return s.OnUpdateIntegration(ctx, u)
}

func (s *Store) DeleteIntegration(ctx context.Context, id ulid.ULID) error {
	mustOn("OnDeleteIntegration", s.OnDeleteIntegration)
	return s.OnDeleteIntegration(ctx, id)
}
