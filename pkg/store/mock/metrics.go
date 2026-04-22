package mock

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// Metric Transaction methods
//===========================================================================

func (t *Tx) ListMetrics(taskID ulid.ULID, page *models.ULIDCursor) (*models.MetricPage, error) {
	mustOn("OnListMetrics", t.OnListMetrics)
	return t.OnListMetrics(taskID, page)
}

func (t *Tx) CreateMetric(in *models.Metric) error {
	mustOn("OnCreateMetric", t.OnCreateMetric)
	return t.OnCreateMetric(in)
}

func (t *Tx) RetrieveMetric(id ulid.ULID) (*models.Metric, error) {
	mustOn("OnRetrieveMetric", t.OnRetrieveMetric)
	return t.OnRetrieveMetric(id)
}

func (t *Tx) UpdateMetric(in *models.Metric) error {
	mustOn("OnUpdateMetric", t.OnUpdateMetric)
	return t.OnUpdateMetric(in)
}

func (t *Tx) DeleteMetric(id ulid.ULID) error {
	mustOn("OnDeleteMetric", t.OnDeleteMetric)
	return t.OnDeleteMetric(id)
}

//===========================================================================
// Metric Store methods
//===========================================================================

func (s *Store) ListMetrics(ctx context.Context, taskID ulid.ULID, page *models.ULIDCursor) (*models.MetricPage, error) {
	mustOn("OnListMetrics", s.OnListMetrics)
	return s.OnListMetrics(ctx, taskID, page)
}

func (s *Store) CreateMetric(ctx context.Context, in *models.Metric) error {
	mustOn("OnCreateMetric", s.OnCreateMetric)
	return s.OnCreateMetric(ctx, in)
}

func (s *Store) RetrieveMetric(ctx context.Context, id ulid.ULID) (*models.Metric, error) {
	mustOn("OnRetrieveMetric", s.OnRetrieveMetric)
	return s.OnRetrieveMetric(ctx, id)
}

func (s *Store) UpdateMetric(ctx context.Context, in *models.Metric) error {
	mustOn("OnUpdateMetric", s.OnUpdateMetric)
	return s.OnUpdateMetric(ctx, in)
}

func (s *Store) DeleteMetric(ctx context.Context, id ulid.ULID) error {
	mustOn("OnDeleteMetric", s.OnDeleteMetric)
	return s.OnDeleteMetric(ctx, id)
}
