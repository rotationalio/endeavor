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
// MCPToolStore
//===========================================================================

const (
	ListMCPTools    = "ListMCPTools"
	CreateMCPTool   = "CreateMCPTool"
	RetrieveMCPTool = "RetrieveMCPTool"
	UpdateMCPTool   = "UpdateMCPTool"
	DeleteMCPTool   = "DeleteMCPTool"
)

func (s *Store) ListMCPTools(filter filter.ListFilter) (tidal.Cursor[*models.MCPTool], error) {
	if s.OnListMCPTools != nil {
		s.calls[ListMCPTools]++
		return s.OnListMCPTools(filter)
	}
	panic(errors.Fmt("%s callback is not mocked", ListMCPTools))
}

func (s *Store) CreateMCPTool(tool *models.MCPTool) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnCreateMCPTool != nil {
		s.calls[CreateMCPTool]++
		return s.OnCreateMCPTool(tool)
	}
	panic(errors.Fmt("%s callback is not mocked", CreateMCPTool))
}

func (s *Store) RetrieveMCPTool(id ulid.ULID) (*models.MCPTool, error) {
	if s.OnRetrieveMCPTool != nil {
		s.calls[RetrieveMCPTool]++
		return s.OnRetrieveMCPTool(id)
	}
	panic(errors.Fmt("%s callback is not mocked", RetrieveMCPTool))
}

func (s *Store) UpdateMCPTool(tool *models.MCPTool) error {
	if err := s.assertWritable(); err != nil {
		return err
	}
	if s.OnUpdateMCPTool != nil {
		s.calls[UpdateMCPTool]++
		return s.OnUpdateMCPTool(tool)
	}
	panic(errors.Fmt("%s callback is not mocked", UpdateMCPTool))
}

func (s *Store) DeleteMCPTool(id ulid.ULID) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnDeleteMCPTool != nil {
		s.calls[DeleteMCPTool]++
		return s.OnDeleteMCPTool(id)
	}
	panic(errors.Fmt("%s callback is not mocked", DeleteMCPTool))
}

