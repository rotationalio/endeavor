package honu

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/honu/pkg/errors"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// Integration Transaction Methods
//===========================================================================

func (t *Tx) ListIntegrations(*models.ULIDCursor) (*models.IntegrationsPage, error) {
	return nil, errors.ErrNotImplemented
}

func (t *Tx) CreateIntegration(*models.Integration) error {
	return errors.ErrNotImplemented
}

func (t *Tx) IntegrationExists(any) (ulid.ULID, error) {
	return ulid.ULID{}, errors.ErrNotImplemented
}

func (t *Tx) SlugifyIntegration(string) (string, error) {
	return "", errors.ErrNotImplemented
}

func (t *Tx) RetrieveIntegration(any) (*models.Integration, error) {
	return nil, errors.ErrNotImplemented
}

func (t *Tx) UpdateIntegration(*models.Integration) error {
	return errors.ErrNotImplemented
}

func (t *Tx) DeleteIntegration(ulid.ULID) error {
	return errors.ErrNotImplemented
}

//===========================================================================
// Integration Store Methods
//===========================================================================

func (s *Store) ListIntegrations(context.Context, *models.ULIDCursor) (*models.IntegrationsPage, error) {
	return nil, errors.ErrNotImplemented
}

func (s *Store) CreateIntegration(context.Context, *models.Integration) error {
	return errors.ErrNotImplemented
}

func (s *Store) IntegrationExists(context.Context, any) (ulid.ULID, error) {
	return ulid.ULID{}, errors.ErrNotImplemented
}

func (s *Store) SlugifyIntegration(context.Context, string) (string, error) {
	return "", errors.ErrNotImplemented
}

func (s *Store) RetrieveIntegration(context.Context, any) (*models.Integration, error) {
	return nil, errors.ErrNotImplemented
}

func (s *Store) UpdateIntegration(context.Context, *models.Integration) error {
	return errors.ErrNotImplemented
}

func (s *Store) DeleteIntegration(context.Context, ulid.ULID) error {
	return errors.ErrNotImplemented
}
