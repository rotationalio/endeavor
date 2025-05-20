package mock

import (
	"context"

	"github.com/rotationalio/endeavor/pkg/store/dsn"
	"github.com/rotationalio/endeavor/pkg/store/errors"
	"github.com/rotationalio/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

// Store implements the store.Store interface implemented as an in-memory mock
// interface for testing and development purposes.
type Store struct {
	experiments map[ulid.ULID]*models.Experiment
}

func Open(uri *dsn.DSN) (*Store, error) {
	store := &Store{
		experiments: make(map[ulid.ULID]*models.Experiment),
	}
	return store, nil
}

func (s *Store) Close() error {
	return nil
}

func (s *Store) Reset() {
	s.experiments = make(map[ulid.ULID]*models.Experiment)
}

func (s *Store) SetExperimentFixture(experiment *models.Experiment) {
	s.experiments[experiment.ID] = experiment
}

func (s *Store) CreateExperiment(ctx context.Context, experiment *models.Experiment) error {
	if experiment == nil {
		return nil
	}
	if _, exists := s.experiments[experiment.ID]; exists {
		return errors.ErrAlreadyExists
	}
	s.experiments[experiment.ID] = experiment
	return nil
}

func (s *Store) GetExperiment(ctx context.Context, id ulid.ULID) (*models.Experiment, error) {
	if experiment, exists := s.experiments[id]; exists {
		return experiment, nil
	}
	return nil, errors.ErrNotFound
}

func (s *Store) UpdateExperiment(ctx context.Context, experiment *models.Experiment) error {
	if experiment == nil {
		return nil
	}
	if _, exists := s.experiments[experiment.ID]; !exists {
		return errors.ErrNotFound
	}
	s.experiments[experiment.ID] = experiment
	return nil
}

func (s *Store) ListExperiments(ctx context.Context) ([]*models.Experiment, error) {
	experiments := make([]*models.Experiment, 0, len(s.experiments))
	for _, experiment := range s.experiments {
		experiments = append(experiments, experiment)
	}
	return experiments, nil
}

func (s *Store) DeleteExperiment(ctx context.Context, id ulid.ULID) error {
	if _, exists := s.experiments[id]; !exists {
		return errors.ErrNotFound
	}
	delete(s.experiments, id)
	return nil
}
