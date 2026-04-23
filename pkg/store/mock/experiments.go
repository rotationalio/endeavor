package mock

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// Experiment Transaction Methods
//===========================================================================

func (t *Tx) ListExperiments(taskID ulid.ULID, page *models.ULIDCursor) (*models.ExperimentPage, error) {
	return nil, nil
}

func (t *Tx) CreateExperiment(*models.Experiment) error {
	return nil
}

func (t *Tx) ExperimentExists(any) (ulid.ULID, error) {
	return ulid.ULID{}, nil
}

func (t *Tx) SlugifyExperiment(string, ulid.ULID) (string, error) {
	return "", nil
}

func (t *Tx) RetrieveExperiment(any) (*models.Experiment, error) {
	return nil, nil
}

func (t *Tx) UpdateExperiment(*models.Experiment) error {
	return nil
}

func (t *Tx) DeleteExperiment(ulid.ULID) error {
	return nil
}

//===========================================================================
// Experiment Store Methods
//===========================================================================

func (s *Store) ListExperiments(ctx context.Context, taskID ulid.ULID, page *models.ULIDCursor) (*models.ExperimentPage, error) {
	return nil, nil
}

func (s *Store) CreateExperiment(context.Context, *models.Experiment) error {
	return nil
}

func (s *Store) CreateCompassExperiments(context.Context, []*models.Experiment) ([]*models.Experiment, error) {
	return nil, nil
}

func (s *Store) ExperimentExists(context.Context, any) (ulid.ULID, error) {
	return ulid.ULID{}, nil
}

func (s *Store) RetrieveExperiment(context.Context, any) (*models.Experiment, error) {
	return nil, nil
}

func (s *Store) UpdateExperiment(context.Context, *models.Experiment) error {
	return nil
}

func (s *Store) DeleteExperiment(context.Context, ulid.ULID) error {
	return nil
}
