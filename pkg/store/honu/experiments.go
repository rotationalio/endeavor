package honu

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

func (t *Transaction) CreateExperiment(ctx context.Context, in *models.Experiment) (err error) {
	return nil
}

func (s *Store) CreateExperiment(ctx context.Context, in *models.Experiment) (err error) {
	return nil
}

func (t *Transaction) GetExperiment(ctx context.Context, id ulid.ULID) (out *models.Experiment, err error) {
	return nil, nil
}

func (s *Store) GetExperiment(ctx context.Context, id ulid.ULID) (out *models.Experiment, err error) {
	return nil, nil
}

func (s *Store) GetExperimentID(ctx context.Context, slug string) (id ulid.ULID, err error) {
	return ulid.ULID{}, nil
}

func (t *Transaction) ListExperiments(ctx context.Context, id ulid.ULID, page *models.ULIDCursor) (out *models.ExperimentPage, err error) {
	return nil, nil
}

func (s *Store) ListExperiments(ctx context.Context, id ulid.ULID, page *models.ULIDCursor) (out *models.ExperimentPage, err error) {
	return nil, nil
}

func (t *Transaction) UpdateExperiment(ctx context.Context, in *models.Experiment) (err error) {
	return nil
}

func (s *Store) UpdateExperiment(ctx context.Context, in *models.Experiment) (err error) {
	return nil
}

func (t *Transaction) DeleteExperiment(ctx context.Context, id ulid.ULID) (err error) {
	return nil
}

func (s *Store) DeleteExperiment(ctx context.Context, id ulid.ULID) (err error) {
	return nil
}
