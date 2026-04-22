package mock

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// Experiment Transaction methods
//===========================================================================

func (t *Tx) ListExperiments(taskID ulid.ULID, page *models.ULIDCursor) (*models.ExperimentPage, error) {
	mustOn("OnListExperiments", t.OnListExperiments)
	return t.OnListExperiments(taskID, page)
}

func (t *Tx) CreateExperiment(in *models.Experiment) error {
	mustOn("OnCreateExperiment", t.OnCreateExperiment)
	return t.OnCreateExperiment(in)
}

func (t *Tx) ExperimentExists(id any) (ulid.ULID, error) {
	mustOn("OnExperimentExists", t.OnExperimentExists)
	return t.OnExperimentExists(id)
}

func (t *Tx) SlugifyExperiment(title string, taskID ulid.ULID) (string, error) {
	mustOn("OnSlugifyExperiment", t.OnSlugifyExperiment)
	return t.OnSlugifyExperiment(title, taskID)
}

func (t *Tx) RetrieveExperiment(id any) (*models.Experiment, error) {
	mustOn("OnRetrieveExperiment", t.OnRetrieveExperiment)
	return t.OnRetrieveExperiment(id)
}

func (t *Tx) UpdateExperiment(in *models.Experiment) error {
	mustOn("OnUpdateExperiment", t.OnUpdateExperiment)
	return t.OnUpdateExperiment(in)
}

func (t *Tx) DeleteExperiment(id ulid.ULID) error {
	mustOn("OnDeleteExperiment", t.OnDeleteExperiment)
	return t.OnDeleteExperiment(id)
}

//===========================================================================
// Experiment Store methods
//===========================================================================

func (s *Store) ListExperiments(ctx context.Context, taskID ulid.ULID, page *models.ULIDCursor) (*models.ExperimentPage, error) {
	mustOn("OnListExperiments", s.OnListExperiments)
	return s.OnListExperiments(ctx, taskID, page)
}

func (s *Store) CreateExperiment(ctx context.Context, in *models.Experiment) error {
	mustOn("OnCreateExperiment", s.OnCreateExperiment)
	return s.OnCreateExperiment(ctx, in)
}

func (s *Store) ExperimentExists(ctx context.Context, id any) (ulid.ULID, error) {
	mustOn("OnExperimentExists", s.OnExperimentExists)
	return s.OnExperimentExists(ctx, id)
}

func (s *Store) RetrieveExperiment(ctx context.Context, id any) (*models.Experiment, error) {
	mustOn("OnRetrieveExperiment", s.OnRetrieveExperiment)
	return s.OnRetrieveExperiment(ctx, id)
}

func (s *Store) UpdateExperiment(ctx context.Context, in *models.Experiment) error {
	mustOn("OnUpdateExperiment", s.OnUpdateExperiment)
	return s.OnUpdateExperiment(ctx, in)
}

func (s *Store) DeleteExperiment(ctx context.Context, id ulid.ULID) error {
	mustOn("OnDeleteExperiment", s.OnDeleteExperiment)
	return s.OnDeleteExperiment(ctx, id)
}
