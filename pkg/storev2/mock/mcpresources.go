package mock

import (
	"database/sql"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// MCPResourceStore
//===========================================================================

const (
	ListMCPResources    = "ListMCPResources"
	CreateMCPResource   = "CreateMCPResource"
	RetrieveMCPResource = "RetrieveMCPResource"
	UpdateMCPResource   = "UpdateMCPResource"
	DeleteMCPResource   = "DeleteMCPResource"
)

func (s *Store) ListMCPResources(filter filter.ListFilter) (tidal.Cursor[*models.MCPResource], error) {
	if s.OnListMCPResources != nil {
		s.calls[ListMCPResources]++
		return s.OnListMCPResources(filter)
	}
	panic(errors.Fmt("%s callback is not mocked", ListMCPResources))
}

func (s *Store) CreateMCPResource(resource *models.MCPResource) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnCreateMCPResource != nil {
		s.calls[CreateMCPResource]++
		return s.OnCreateMCPResource(resource)
	}
	panic(errors.Fmt("%s callback is not mocked", CreateMCPResource))
}

func (s *Store) RetrieveMCPResource(id ulid.ULID) (*models.MCPResource, error) {
	if s.OnRetrieveMCPResource != nil {
		s.calls[RetrieveMCPResource]++
		return s.OnRetrieveMCPResource(id)
	}
	panic(errors.Fmt("%s callback is not mocked", RetrieveMCPResource))
}

func (s *Store) UpdateMCPResource(resource *models.MCPResource) error {
	if err := s.assertWritable(); err != nil {
		return err
	}
	if s.OnUpdateMCPResource != nil {
		s.calls[UpdateMCPResource]++
		return s.OnUpdateMCPResource(resource)
	}
	panic(errors.Fmt("%s callback is not mocked", UpdateMCPResource))
}

func (s *Store) DeleteMCPResource(id ulid.ULID) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnDeleteMCPResource != nil {
		s.calls[DeleteMCPResource]++
		return s.OnDeleteMCPResource(id)
	}
	panic(errors.Fmt("%s callback is not mocked", DeleteMCPResource))
}

