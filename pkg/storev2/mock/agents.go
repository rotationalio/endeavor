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
// AgentStore
//===========================================================================

const (
	ListAgents    = "ListAgents"
	CreateAgent   = "CreateAgent"
	AgentExists   = "AgentExists"
	RetrieveAgent = "RetrieveAgent"
	UpdateAgent   = "UpdateAgent"
	DeleteAgent   = "DeleteAgent"
)

func (s *Store) ListAgents(filter filter.ListFilter) (tidal.Cursor[*models.Agent], error) {
	if s.OnListAgents != nil {
		s.calls[ListAgents]++
		return s.OnListAgents(filter)
	}
	panic(errors.Fmt("%s callback is not mocked", ListAgents))
}

func (s *Store) CreateAgent(agent *models.Agent) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnCreateAgent != nil {
		s.calls[CreateAgent]++
		return s.OnCreateAgent(agent)
	}
	panic(errors.Fmt("%s callback is not mocked", CreateAgent))
}

func (s *Store) AgentExists(arg sql.NamedArg) (ulid.ULID, error) {
	if s.OnAgentExists != nil {
		s.calls[AgentExists]++
		return s.OnAgentExists(arg)
	}
	panic(errors.Fmt("%s callback is not mocked", AgentExists))
}

func (s *Store) RetrieveAgent(arg sql.NamedArg) (*models.Agent, error) {
	if s.OnRetrieveAgent != nil {
		s.calls[RetrieveAgent]++
		return s.OnRetrieveAgent(arg)
	}
	panic(errors.Fmt("%s callback is not mocked", RetrieveAgent))
}

func (s *Store) UpdateAgent(agent *models.Agent) error {
	if err := s.assertWritable(); err != nil {
		return err
	}
	if s.OnUpdateAgent != nil {
		s.calls[UpdateAgent]++
		return s.OnUpdateAgent(agent)
	}
	panic(errors.Fmt("%s callback is not mocked", UpdateAgent))
}

func (s *Store) DeleteAgent(arg sql.NamedArg) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnDeleteAgent != nil {
		s.calls[DeleteAgent]++
		return s.OnDeleteAgent(arg)
	}
	panic(errors.Fmt("%s callback is not mocked", DeleteAgent))
}

