package honu

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

func (t *Transaction) CreateAgent(ctx context.Context, in *models.Agent) (err error) {
	return nil
}

func (s *Store) CreateAgent(ctx context.Context, in *models.Agent) (err error) {
	return nil
}

func (t *Transaction) GetAgent(ctx context.Context, id ulid.ULID) (out *models.Agent, err error) {
	return nil, nil
}

func (s *Store) GetAgent(ctx context.Context, id ulid.ULID) (out *models.Agent, err error) {
	return nil, nil
}

func (s *Store) GetAgentID(ctx context.Context, slug string) (id ulid.ULID, err error) {
	return ulid.ULID{}, nil
}

func (t *Transaction) ListAgents(ctx context.Context, page *models.ULIDCursor) (out *models.AgentPage, err error) {
	return nil, nil
}

func (s *Store) ListAgents(ctx context.Context, page *models.ULIDCursor) (out *models.AgentPage, err error) {
	return nil, nil
}

func (t *Transaction) UpdateAgent(ctx context.Context, in *models.Agent) (err error) {
	return nil
}

func (s *Store) UpdateAgent(ctx context.Context, in *models.Agent) (err error) {
	return nil
}

func (t *Transaction) DeleteAgent(ctx context.Context, id ulid.ULID) (err error) {
	return nil
}

func (s *Store) DeleteAgent(ctx context.Context, id ulid.ULID) (err error) {
	return nil
}
