package mock

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// Agent Transaction methods
//===========================================================================

func (t *Tx) ListAgents(page *models.ULIDCursor) (*models.AgentPage, error) {
	mustOn("OnListAgents", t.OnListAgents)
	return t.OnListAgents(page)
}

func (t *Tx) CreateAgent(in *models.Agent) error {
	mustOn("OnCreateAgent", t.OnCreateAgent)
	return t.OnCreateAgent(in)
}

func (t *Tx) AgentExists(id any) (ulid.ULID, error) {
	mustOn("OnAgentExists", t.OnAgentExists)
	return t.OnAgentExists(id)
}

func (t *Tx) SlugifyAgent(s string) (string, error) {
	mustOn("OnSlugifyAgent", t.OnSlugifyAgent)
	return t.OnSlugifyAgent(s)
}

func (t *Tx) RetrieveAgent(id any) (*models.Agent, error) {
	mustOn("OnRetrieveAgent", t.OnRetrieveAgent)
	return t.OnRetrieveAgent(id)
}

func (t *Tx) UpdateAgent(in *models.Agent) error {
	mustOn("OnUpdateAgent", t.OnUpdateAgent)
	return t.OnUpdateAgent(in)
}

func (t *Tx) DeleteAgent(id ulid.ULID) error {
	mustOn("OnDeleteAgent", t.OnDeleteAgent)
	return t.OnDeleteAgent(id)
}

//===========================================================================
// Agent Store methods
//===========================================================================

func (s *Store) ListAgents(ctx context.Context, page *models.ULIDCursor) (*models.AgentPage, error) {
	mustOn("OnListAgents", s.OnListAgents)
	return s.OnListAgents(ctx, page)
}

func (s *Store) CreateAgent(ctx context.Context, in *models.Agent) error {
	mustOn("OnCreateAgent", s.OnCreateAgent)
	return s.OnCreateAgent(ctx, in)
}

func (s *Store) AgentExists(ctx context.Context, id any) (ulid.ULID, error) {
	mustOn("OnAgentExists", s.OnAgentExists)
	return s.OnAgentExists(ctx, id)
}

func (s *Store) RetrieveAgent(ctx context.Context, id any) (*models.Agent, error) {
	mustOn("OnRetrieveAgent", s.OnRetrieveAgent)
	return s.OnRetrieveAgent(ctx, id)
}

func (s *Store) UpdateAgent(ctx context.Context, in *models.Agent) error {
	mustOn("OnUpdateAgent", s.OnUpdateAgent)
	return s.OnUpdateAgent(ctx, in)
}

func (s *Store) DeleteAgent(ctx context.Context, id ulid.ULID) error {
	mustOn("OnDeleteAgent", s.OnDeleteAgent)
	return s.OnDeleteAgent(ctx, id)
}
