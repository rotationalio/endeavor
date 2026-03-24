//go:build honu

package honu

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/honu/pkg/errors"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// Experiment Transaction Methods
//===========================================================================

func (t *Tx) ListExperiments(taskID ulid.ULID, page *models.ULIDCursor) (*models.ExperimentPage, error) {
	return nil, errors.ErrNotImplemented
}

func (t *Tx) CreateExperiment(*models.Experiment) error {
	return errors.ErrNotImplemented
}

func (t *Tx) ExperimentExists(any) (ulid.ULID, error) {
	return ulid.ULID{}, errors.ErrNotImplemented
}

func (t *Tx) SlugifyExperiment(title string, taskID ulid.ULID) (string, error) {
	return "", nil
}

func (t *Tx) RetrieveExperiment(any) (*models.Experiment, error) {
	return nil, errors.ErrNotImplemented
}

func (t *Tx) UpdateExperiment(*models.Experiment) error {
	return errors.ErrNotImplemented
}

func (t *Tx) DeleteExperiment(ulid.ULID) error {
	return errors.ErrNotImplemented
}

//===========================================================================
// Experiment Store Methods
//===========================================================================

func (s *Store) ListExperiments(ctx context.Context, taskID ulid.ULID, page *models.ULIDCursor) (*models.ExperimentPage, error) {
	return nil, errors.ErrNotImplemented
}

func (s *Store) CreateExperiment(context.Context, *models.Experiment) error {
	return errors.ErrNotImplemented
}

func (s *Store) ExperimentExists(context.Context, any) (ulid.ULID, error) {
	return ulid.ULID{}, errors.ErrNotImplemented
}

func (s *Store) RetrieveExperiment(context.Context, any) (*models.Experiment, error) {
	return nil, errors.ErrNotImplemented
}

func (s *Store) UpdateExperiment(context.Context, *models.Experiment) error {
	return errors.ErrNotImplemented
}

func (s *Store) DeleteExperiment(context.Context, ulid.ULID) error {
	return errors.ErrNotImplemented
}
