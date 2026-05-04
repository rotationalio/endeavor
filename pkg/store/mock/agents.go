package mock

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models/v1"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// Agent Transaction methods
//===========================================================================

func (t *Tx) ListAgents(page *models.ULIDCursor) (*models.AgentPage, error) {
	t.incCall("ListAgents")
	mustOn("OnListAgents", t.OnListAgents)
	return t.OnListAgents(page)
}

func (t *Tx) CreateAgent(in *models.Agent) error {
	t.incCall("CreateAgent")
	mustOn("OnCreateAgent", t.OnCreateAgent)
	return t.OnCreateAgent(in)
}

func (t *Tx) AgentExists(id any) (ulid.ULID, error) {
	t.incCall("AgentExists")
	mustOn("OnAgentExists", t.OnAgentExists)
	return t.OnAgentExists(id)
}

func (t *Tx) SlugifyAgent(s string) (string, error) {
	t.incCall("SlugifyAgent")
	mustOn("OnSlugifyAgent", t.OnSlugifyAgent)
	return t.OnSlugifyAgent(s)
}

func (t *Tx) RetrieveAgent(id any) (*models.Agent, error) {
	t.incCall("RetrieveAgent")
	mustOn("OnRetrieveAgent", t.OnRetrieveAgent)
	return t.OnRetrieveAgent(id)
}

func (t *Tx) UpdateAgent(in *models.Agent) error {
	t.incCall("UpdateAgent")
	mustOn("OnUpdateAgent", t.OnUpdateAgent)
	return t.OnUpdateAgent(in)
}

func (t *Tx) DeleteAgent(id ulid.ULID) error {
	t.incCall("DeleteAgent")
	mustOn("OnDeleteAgent", t.OnDeleteAgent)
	return t.OnDeleteAgent(id)
}

//===========================================================================
// Agent Store methods
//===========================================================================

func (s *Store) ListAgents(ctx context.Context, page *models.ULIDCursor) (*models.AgentPage, error) {
	s.incCall("ListAgents")
	fn, _ := s.takeOn("OnListAgents").(func(context.Context, *models.ULIDCursor) (*models.AgentPage, error))
	mustOn("OnListAgents", fn)
	return fn(ctx, page)
}

func (s *Store) CreateAgent(ctx context.Context, in *models.Agent) error {
	s.incCall("CreateAgent")
	fn, _ := s.takeOn("OnCreateAgent").(func(context.Context, *models.Agent) error)
	mustOn("OnCreateAgent", fn)
	return fn(ctx, in)
}

func (s *Store) AgentExists(ctx context.Context, id any) (ulid.ULID, error) {
	s.incCall("AgentExists")
	fn, _ := s.takeOn("OnAgentExists").(func(context.Context, any) (ulid.ULID, error))
	mustOn("OnAgentExists", fn)
	return fn(ctx, id)
}

func (s *Store) RetrieveAgent(ctx context.Context, id any) (*models.Agent, error) {
	s.incCall("RetrieveAgent")
	fn, _ := s.takeOn("OnRetrieveAgent").(func(context.Context, any) (*models.Agent, error))
	mustOn("OnRetrieveAgent", fn)
	return fn(ctx, id)
}

func (s *Store) UpdateAgent(ctx context.Context, in *models.Agent) error {
	s.incCall("UpdateAgent")
	fn, _ := s.takeOn("OnUpdateAgent").(func(context.Context, *models.Agent) error)
	mustOn("OnUpdateAgent", fn)
	return fn(ctx, in)
}

func (s *Store) DeleteAgent(ctx context.Context, id ulid.ULID) error {
	s.incCall("DeleteAgent")
	fn, _ := s.takeOn("OnDeleteAgent").(func(context.Context, ulid.ULID) error)
	mustOn("OnDeleteAgent", fn)
	return fn(ctx, id)
}
