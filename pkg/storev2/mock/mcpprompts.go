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
// MCPPromptStore
//===========================================================================

const (
	ListMCPPrompts    = "ListMCPPrompts"
	CreateMCPPrompt   = "CreateMCPPrompt"
	RetrieveMCPPrompt = "RetrieveMCPPrompt"
	UpdateMCPPrompt   = "UpdateMCPPrompt"
	DeleteMCPPrompt   = "DeleteMCPPrompt"
)

func (s *Store) ListMCPPrompts(filter filter.ListFilter) (tidal.Cursor[*models.MCPPrompt], error) {
	if s.OnListMCPPrompts != nil {
		s.calls[ListMCPPrompts]++
		return s.OnListMCPPrompts(filter)
	}
	panic(errors.Fmt("%s callback is not mocked", ListMCPPrompts))
}

func (s *Store) CreateMCPPrompt(prompt *models.MCPPrompt) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnCreateMCPPrompt != nil {
		s.calls[CreateMCPPrompt]++
		return s.OnCreateMCPPrompt(prompt)
	}
	panic(errors.Fmt("%s callback is not mocked", CreateMCPPrompt))
}

func (s *Store) RetrieveMCPPrompt(id ulid.ULID) (*models.MCPPrompt, error) {
	if s.OnRetrieveMCPPrompt != nil {
		s.calls[RetrieveMCPPrompt]++
		return s.OnRetrieveMCPPrompt(id)
	}
	panic(errors.Fmt("%s callback is not mocked", RetrieveMCPPrompt))
}

func (s *Store) UpdateMCPPrompt(prompt *models.MCPPrompt) error {
	if err := s.assertWritable(); err != nil {
		return err
	}
	if s.OnUpdateMCPPrompt != nil {
		s.calls[UpdateMCPPrompt]++
		return s.OnUpdateMCPPrompt(prompt)
	}
	panic(errors.Fmt("%s callback is not mocked", UpdateMCPPrompt))
}

func (s *Store) DeleteMCPPrompt(id ulid.ULID) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnDeleteMCPPrompt != nil {
		s.calls[DeleteMCPPrompt]++
		return s.OnDeleteMCPPrompt(id)
	}
	panic(errors.Fmt("%s callback is not mocked", DeleteMCPPrompt))
}

