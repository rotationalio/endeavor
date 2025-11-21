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

func (t *Tx) IntegrationExists(any) (ulid.ULID, error) {
	return ulid.ULID{}, nil
}

func (t *Tx) SlugifyIntegration(string) (string, error) {
	return "", nil
}

func (t *Tx) RetrieveIntegration(any) (*models.Integration, error) {
	return nil, nil
}

func (t *Tx) UpdateIntegration(*models.Integration) error {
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

func (s *Store) IntegrationExists(context.Context, any) (ulid.ULID, error) {
	return ulid.ULID{}, nil
}

func (s *Store) SlugifyIntegration(context.Context, string) (string, error) {
	return "", nil
}

func (s *Store) RetrieveIntegration(context.Context, any) (*models.Integration, error) {
	return nil, nil
}

func (s *Store) UpdateIntegration(context.Context, *models.Integration) error {
	return nil
}

func (s *Store) DeleteIntegration(context.Context, ulid.ULID) error {
	return nil
}
