package mock

import (
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/errors"
	clienttype "go.rtnl.ai/endeavor/pkg/horizon/client/type"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// IntegrationStore
//===========================================================================

const (
	ListIntegrations              = "ListIntegrations"
	CreateIntegration             = "CreateIntegration"
	RetrieveIntegration           = "RetrieveIntegration"
	UpdateIntegration             = "UpdateIntegration"
	UpdateIntegrationStatus       = "UpdateIntegrationStatus"
	AtomicUpdateIntegrationStatus = "AtomicUpdateIntegrationStatus"
	DeleteIntegration             = "DeleteIntegration"
)

func (s *Store) ListIntegrations(filter filter.ListFilter) (tidal.Cursor[*models.Integration], error) {
	if s.OnListIntegrations != nil {
		s.calls[ListIntegrations]++
		return s.OnListIntegrations(filter)
	}
	panic(errors.Fmt("%s callback is not mocked", ListIntegrations))
}

func (s *Store) CreateIntegration(integration *models.Integration) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnCreateIntegration != nil {
		s.calls[CreateIntegration]++
		return s.OnCreateIntegration(integration)
	}
	panic(errors.Fmt("%s callback is not mocked", CreateIntegration))
}

func (s *Store) RetrieveIntegration(id ulid.ULID) (*models.Integration, error) {
	if s.OnRetrieveIntegration != nil {
		s.calls[RetrieveIntegration]++
		return s.OnRetrieveIntegration(id)
	}
	panic(errors.Fmt("%s callback is not mocked", RetrieveIntegration))
}

func (s *Store) UpdateIntegration(integration *models.Integration) error {
	if err := s.assertWritable(); err != nil {
		return err
	}
	if s.OnUpdateIntegration != nil {
		s.calls[UpdateIntegration]++
		return s.OnUpdateIntegration(integration)
	}
	panic(errors.Fmt("%s callback is not mocked", UpdateIntegration))
}

func (s *Store) UpdateIntegrationStatus(id ulid.ULID, status clienttype.Status) error {
	if err := s.assertWritable(); err != nil {
		return err
	}
	if s.OnUpdateIntegrationStatus != nil {
		s.calls[UpdateIntegrationStatus]++
		return s.OnUpdateIntegrationStatus(id, status)
	}
	panic(errors.Fmt("%s callback is not mocked", UpdateIntegrationStatus))
}

func (s *Store) AtomicUpdateIntegrationStatus(id ulid.ULID, expect, next clienttype.Status) error {
	if err := s.assertWritable(); err != nil {
		return err
	}
	if s.OnAtomicUpdateIntegrationStatus != nil {
		s.calls[AtomicUpdateIntegrationStatus]++
		return s.OnAtomicUpdateIntegrationStatus(id, expect, next)
	}
	panic(errors.Fmt("%s callback is not mocked", AtomicUpdateIntegrationStatus))
}

func (s *Store) DeleteIntegration(id ulid.ULID) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnDeleteIntegration != nil {
		s.calls[DeleteIntegration]++
		return s.OnDeleteIntegration(id)
	}
	panic(errors.Fmt("%s callback is not mocked", DeleteIntegration))
}
