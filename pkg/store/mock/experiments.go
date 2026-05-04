package mock

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models/v1"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// Experiment Transaction methods
//===========================================================================

func (t *Tx) ListExperiments(taskID ulid.ULID, page *models.ULIDCursor) (*models.ExperimentPage, error) {
	t.incCall("ListExperiments")
	mustOn("OnListExperiments", t.OnListExperiments)
	return t.OnListExperiments(taskID, page)
}

func (t *Tx) CreateExperiment(in *models.Experiment) error {
	t.incCall("CreateExperiment")
	mustOn("OnCreateExperiment", t.OnCreateExperiment)
	return t.OnCreateExperiment(in)
}

func (t *Tx) ExperimentExists(id any) (ulid.ULID, error) {
	t.incCall("ExperimentExists")
	mustOn("OnExperimentExists", t.OnExperimentExists)
	return t.OnExperimentExists(id)
}

func (t *Tx) SlugifyExperiment(title string, taskID ulid.ULID) (string, error) {
	t.incCall("SlugifyExperiment")
	mustOn("OnSlugifyExperiment", t.OnSlugifyExperiment)
	return t.OnSlugifyExperiment(title, taskID)
}

func (t *Tx) RetrieveExperiment(id any) (*models.Experiment, error) {
	t.incCall("RetrieveExperiment")
	mustOn("OnRetrieveExperiment", t.OnRetrieveExperiment)
	return t.OnRetrieveExperiment(id)
}

func (t *Tx) UpdateExperiment(in *models.Experiment) error {
	t.incCall("UpdateExperiment")
	mustOn("OnUpdateExperiment", t.OnUpdateExperiment)
	return t.OnUpdateExperiment(in)
}

func (t *Tx) DeleteExperiment(id ulid.ULID) error {
	t.incCall("DeleteExperiment")
	mustOn("OnDeleteExperiment", t.OnDeleteExperiment)
	return t.OnDeleteExperiment(id)
}

//===========================================================================
// Experiment Store methods
//===========================================================================

func (s *Store) ListExperiments(ctx context.Context, taskID ulid.ULID, page *models.ULIDCursor) (*models.ExperimentPage, error) {
	s.incCall("ListExperiments")
	fn, _ := s.takeOn("OnListExperiments").(func(ctx context.Context, taskID ulid.ULID, page *models.ULIDCursor) (*models.ExperimentPage, error))
	mustOn("OnListExperiments", fn)
	return fn(ctx, taskID, page)
}

func (s *Store) CreateExperiment(ctx context.Context, in *models.Experiment) error {
	s.incCall("CreateExperiment")
	fn, _ := s.takeOn("OnCreateExperiment").(func(context.Context, *models.Experiment) error)
	mustOn("OnCreateExperiment", fn)
	return fn(ctx, in)
}

func (s *Store) CreateCompassExperiments(ctx context.Context, experiments []*models.Experiment) ([]*models.Experiment, error) {
	s.incCall("CreateCompassExperiments")
	fn, _ := s.takeOn("OnCreateCompassExperiments").(func(context.Context, []*models.Experiment) ([]*models.Experiment, error))
	mustOn("OnCreateCompassExperiments", fn)
	return fn(ctx, experiments)
}

func (s *Store) ExperimentExists(ctx context.Context, id any) (ulid.ULID, error) {
	s.incCall("ExperimentExists")
	fn, _ := s.takeOn("OnExperimentExists").(func(context.Context, any) (ulid.ULID, error))
	mustOn("OnExperimentExists", fn)
	return fn(ctx, id)
}

func (s *Store) RetrieveExperiment(ctx context.Context, id any) (*models.Experiment, error) {
	s.incCall("RetrieveExperiment")
	fn, _ := s.takeOn("OnRetrieveExperiment").(func(context.Context, any) (*models.Experiment, error))
	mustOn("OnRetrieveExperiment", fn)
	return fn(ctx, id)
}

func (s *Store) UpdateExperiment(ctx context.Context, in *models.Experiment) error {
	s.incCall("UpdateExperiment")
	fn, _ := s.takeOn("OnUpdateExperiment").(func(context.Context, *models.Experiment) error)
	mustOn("OnUpdateExperiment", fn)
	return fn(ctx, in)
}

func (s *Store) DeleteExperiment(ctx context.Context, id ulid.ULID) error {
	s.incCall("DeleteExperiment")
	fn, _ := s.takeOn("OnDeleteExperiment").(func(context.Context, ulid.ULID) error)
	mustOn("OnDeleteExperiment", fn)
	return fn(ctx, id)
}
