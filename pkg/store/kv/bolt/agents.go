package bolt

import (
	"context"

	"github.com/rotationalio/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

func (s *Store) CreateAgent(ctx context.Context, in *models.Agent) (err error) {
	return nil
}

func (s *Store) GetAgent(ctx context.Context, id ulid.ULID) (out *models.Agent, err error) {
	return nil, nil
}

func (s *Store) ListAgents(ctx context.Context, page *models.ULIDCursor) (out *models.AgentPage, err error) {
	return nil, nil
}

func (s *Store) UpdateAgent(ctx context.Context, in *models.Agent) (err error) {
	return nil
}

func (s *Store) DeleteAgent(ctx context.Context, id ulid.ULID) (err error) {
	return nil
}
