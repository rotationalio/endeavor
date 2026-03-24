//go:build honu

package honu

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/honu/pkg/errors"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// Task Transaction Methods
//===========================================================================

func (t *Tx) ListTasks(agentID ulid.ULID, page *models.ULIDCursor) (*models.TaskPage, error) {
	return nil, nil
}

func (t *Tx) CreateTask(*models.Task) error {
	return nil
}

func (t *Tx) TaskExists(any) (ulid.ULID, error) {
	return ulid.ULID{}, nil
}

func (t *Tx) SlugifyTask(title string, agentID ulid.ULID) (string, error) {
	return "", nil
}

func (t *Tx) RetrieveTask(any) (*models.Task, error) {
	return nil, nil
}

func (t *Tx) UpdateTask(*models.Task) error {
	return nil
}

func (t *Tx) DeleteTask(ulid.ULID) error {
	return nil
}

//===========================================================================
// Task Store Methods
//===========================================================================

func (s *Store) ListTasks(ctx context.Context, agentID ulid.ULID, page *models.ULIDCursor) (*models.TaskPage, error) {
	return nil, errors.ErrNotImplemented
}

func (s *Store) CreateTask(context.Context, *models.Task) error {
	return errors.ErrNotImplemented
}

func (s *Store) TaskExists(context.Context, any) (ulid.ULID, error) {
	return ulid.ULID{}, errors.ErrNotImplemented
}

func (s *Store) RetrieveTask(context.Context, any) (*models.Task, error) {
	return nil, errors.ErrNotImplemented
}

func (s *Store) UpdateTask(context.Context, *models.Task) error {
	return errors.ErrNotImplemented
}

func (s *Store) DeleteTask(context.Context, ulid.ULID) error {
	return errors.ErrNotImplemented
}
