package mock

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/store/models/v1"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// Integration Transaction methods
//===========================================================================

func (t *Tx) ListIntegrations(page *models.ULIDCursor) (*models.IntegrationsPage, error) {
	t.incCall("ListIntegrations")
	mustOn("OnListIntegrations", t.OnListIntegrations)
	return t.OnListIntegrations(page)
}

func (t *Tx) CreateIntegration(in *models.Integration) error {
	t.incCall("CreateIntegration")
	mustOn("OnCreateIntegration", t.OnCreateIntegration)
	return t.OnCreateIntegration(in)
}

func (t *Tx) RetrieveIntegration(id ulid.ULID) (*models.Integration, error) {
	t.incCall("RetrieveIntegration")
	mustOn("OnRetrieveIntegration", t.OnRetrieveIntegration)
	return t.OnRetrieveIntegration(id)
}

func (t *Tx) UpdateIntegration(u *models.Integration) error {
	t.incCall("UpdateIntegration")
	mustOn("OnUpdateIntegration", t.OnUpdateIntegration)
	return t.OnUpdateIntegration(u)
}

func (t *Tx) UpdateIntegrationStatus(id ulid.ULID, status enum.IntegrationStatus) error {
	t.incCall("UpdateIntegrationStatus")
	mustOn("OnUpdateIntegrationStatus", t.OnUpdateIntegrationStatus)
	return t.OnUpdateIntegrationStatus(id, status)
}

func (t *Tx) AtomicUpdateIntegrationStatus(id ulid.ULID, expect, next enum.IntegrationStatus) error {
	t.incCall("AtomicUpdateIntegrationStatus")
	mustOn("OnAtomicUpdateIntegrationStatus", t.OnAtomicUpdateIntegrationStatus)
	return t.OnAtomicUpdateIntegrationStatus(id, expect, next)
}

func (t *Tx) DeleteIntegration(id ulid.ULID) error {
	t.incCall("DeleteIntegration")
	mustOn("OnDeleteIntegration", t.OnDeleteIntegration)
	return t.OnDeleteIntegration(id)
}

//===========================================================================
// Integration Store methods
//===========================================================================

func (s *Store) ListIntegrations(ctx context.Context, page *models.ULIDCursor) (*models.IntegrationsPage, error) {
	s.incCall("ListIntegrations")
	fn, _ := s.takeOn("OnListIntegrations").(func(ctx context.Context, page *models.ULIDCursor) (*models.IntegrationsPage, error))
	mustOn("OnListIntegrations", fn)
	return fn(ctx, page)
}

func (s *Store) CreateIntegration(ctx context.Context, in *models.Integration) error {
	s.incCall("CreateIntegration")
	fn, _ := s.takeOn("OnCreateIntegration").(func(context.Context, *models.Integration) error)
	mustOn("OnCreateIntegration", fn)
	return fn(ctx, in)
}

func (s *Store) RetrieveIntegration(ctx context.Context, id ulid.ULID) (*models.Integration, error) {
	s.incCall("RetrieveIntegration")
	fn, _ := s.takeOn("OnRetrieveIntegration").(func(ctx context.Context, id ulid.ULID) (*models.Integration, error))
	mustOn("OnRetrieveIntegration", fn)
	return fn(ctx, id)
}

func (s *Store) UpdateIntegration(ctx context.Context, u *models.Integration) error {
	s.incCall("UpdateIntegration")
	fn, _ := s.takeOn("OnUpdateIntegration").(func(ctx context.Context, u *models.Integration) error)
	mustOn("OnUpdateIntegration", fn)
	return fn(ctx, u)
}

func (s *Store) UpdateIntegrationStatus(ctx context.Context, id ulid.ULID, status enum.IntegrationStatus) error {
	s.incCall("UpdateIntegrationStatus")
	fn, _ := s.takeOn("OnUpdateIntegrationStatus").(func(context.Context, ulid.ULID, enum.IntegrationStatus) error)
	mustOn("OnUpdateIntegrationStatus", fn)
	return fn(ctx, id, status)
}

func (s *Store) AtomicUpdateIntegrationStatus(ctx context.Context, id ulid.ULID, expect, next enum.IntegrationStatus) error {
	s.incCall("AtomicUpdateIntegrationStatus")
	fn, _ := s.takeOn("OnAtomicUpdateIntegrationStatus").(func(context.Context, ulid.ULID, enum.IntegrationStatus, enum.IntegrationStatus) error)
	mustOn("OnAtomicUpdateIntegrationStatus", fn)
	return fn(ctx, id, expect, next)
}

func (s *Store) DeleteIntegration(ctx context.Context, id ulid.ULID) error {
	s.incCall("DeleteIntegration")
	fn, _ := s.takeOn("OnDeleteIntegration").(func(context.Context, ulid.ULID) error)
	mustOn("OnDeleteIntegration", fn)
	return fn(ctx, id)
}
