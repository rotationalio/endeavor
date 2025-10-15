package mock

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// Agent Transaction Methods
//===========================================================================

func (t *Tx) ListAgents(*models.ULIDCursor) (*models.AgentPage, error) {
	return nil, nil
}

func (t *Tx) CreateAgent(*models.Agent) error {
	return nil
}

func (t *Tx) AgentExists(any) (ulid.ULID, error) {
	return ulid.ULID{}, nil
}

func (t *Tx) SlugifyAgent(string) (string, error) {
	return "", nil
}

func (t *Tx) RetrieveAgent(any) (*models.Agent, error) {
	return nil, nil
}

func (t *Tx) UpdateAgent(*models.Agent) error {
	return nil
}

func (t *Tx) DeleteAgent(ulid.ULID) error {
	return nil
}

//===========================================================================
// Agent Store Methods
//===========================================================================

func (s *Store) ListAgents(context.Context, *models.ULIDCursor) (*models.AgentPage, error) {
	return nil, nil
}

func (s *Store) CreateAgent(context.Context, *models.Agent) error {
	return nil
}

func (s *Store) AgentExists(context.Context, any) (ulid.ULID, error) {
	return ulid.ULID{}, nil
}

func (s *Store) RetrieveAgent(context.Context, any) (*models.Agent, error) {
	return nil, nil
}

func (s *Store) UpdateAgent(context.Context, *models.Agent) error {
	return nil
}

func (s *Store) DeleteAgent(context.Context, ulid.ULID) error {
	return nil
}
