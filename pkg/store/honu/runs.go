package honu

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

func (t *Transaction) CreateRun(ctx context.Context, in *models.Run) (err error) {
	return nil
}

func (s *Store) CreateRun(ctx context.Context, in *models.Run) (err error) {
	return nil
}

func (t *Transaction) GetRun(ctx context.Context, id ulid.ULID) (out *models.Run, err error) {
	return nil, nil
}

func (s *Store) GetRun(ctx context.Context, id ulid.ULID) (out *models.Run, err error) {
	return nil, nil
}

func (t *Transaction) ListRuns(ctx context.Context, id ulid.ULID, page *models.ULIDCursor) (out *models.RunPage, err error) {
	return nil, nil
}

func (s *Store) ListRuns(ctx context.Context, id ulid.ULID, page *models.ULIDCursor) (out *models.RunPage, err error) {
	return nil, nil
}

func (t *Transaction) UpdateRun(ctx context.Context, in *models.Run) (err error) {
	return nil
}

func (s *Store) UpdateRun(ctx context.Context, in *models.Run) (err error) {
	return nil
}

func (t *Transaction) DeleteRun(ctx context.Context, id ulid.ULID) (err error) {
	return nil
}

func (s *Store) DeleteRun(ctx context.Context, id ulid.ULID) (err error) {
	return nil
}
