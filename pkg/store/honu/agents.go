//go:build honu

package honu

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/honu/pkg/errors"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// Agent Transaction Methods
//===========================================================================

func (t *Tx) ListAgents(*models.ULIDCursor) (*models.AgentPage, error) {
	return nil, errors.ErrNotImplemented
}

func (t *Tx) CreateAgent(*models.Agent) error {
	return errors.ErrNotImplemented
}

func (t *Tx) AgentExists(any) (ulid.ULID, error) {
	return ulid.ULID{}, errors.ErrNotImplemented
}

func (t *Tx) SlugifyAgent(title string) (string, error) {
	return "", nil
}

func (t *Tx) RetrieveAgent(any) (*models.Agent, error) {
	return nil, errors.ErrNotImplemented
}

func (t *Tx) UpdateAgent(*models.Agent) error {
	return errors.ErrNotImplemented
}

func (t *Tx) DeleteAgent(ulid.ULID) error {
	return errors.ErrNotImplemented
}

//===========================================================================
// Agent Store Methods
//===========================================================================

func (s *Store) ListAgents(context.Context, *models.ULIDCursor) (*models.AgentPage, error) {
	return nil, errors.ErrNotImplemented
}

func (s *Store) CreateAgent(context.Context, *models.Agent) error {
	return errors.ErrNotImplemented
}

func (s *Store) AgentExists(context.Context, any) (ulid.ULID, error) {
	return ulid.ULID{}, errors.ErrNotImplemented
}

func (s *Store) RetrieveAgent(context.Context, any) (*models.Agent, error) {
	return nil, errors.ErrNotImplemented
}

func (s *Store) UpdateAgent(context.Context, *models.Agent) error {
	return errors.ErrNotImplemented
}

func (s *Store) DeleteAgent(context.Context, ulid.ULID) error {
	return errors.ErrNotImplemented
}
