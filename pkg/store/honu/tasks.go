package honu

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

func (t *Transaction) CreateTask(ctx context.Context, in *models.Task) (err error) {
	return nil
}

func (s *Store) CreateTask(ctx context.Context, in *models.Task) (err error) {
	return nil
}

func (t *Transaction) GetTask(ctx context.Context, id ulid.ULID) (out *models.Task, err error) {
	return nil, nil
}

func (s *Store) GetTask(ctx context.Context, id ulid.ULID) (out *models.Task, err error) {
	return nil, nil
}

func (s *Store) GetTaskID(ctx context.Context, slug string) (id ulid.ULID, err error) {
	return ulid.ULID{}, nil
}

func (t *Transaction) ListTasks(ctx context.Context, id ulid.ULID, page *models.ULIDCursor) (out *models.TaskPage, err error) {
	return nil, nil
}

func (s *Store) ListTasks(ctx context.Context, id ulid.ULID, page *models.ULIDCursor) (out *models.TaskPage, err error) {
	return nil, nil
}

func (t *Transaction) UpdateTask(ctx context.Context, in *models.Task) (err error) {
	return nil
}

func (s *Store) UpdateTask(ctx context.Context, in *models.Task) (err error) {
	return nil
}

func (t *Transaction) DeleteTask(ctx context.Context, id ulid.ULID) (err error) {
	return nil
}

func (s *Store) DeleteTask(ctx context.Context, id ulid.ULID) (err error) {
	return nil
}
