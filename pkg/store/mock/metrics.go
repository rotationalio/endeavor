package mock

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models/v1"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// Metric Transaction methods
//===========================================================================

func (t *Tx) ListMetrics(taskID ulid.ULID, page *models.ULIDCursor) (*models.MetricPage, error) {
	t.incCall("ListMetrics")
	mustOn("OnListMetrics", t.OnListMetrics)
	return t.OnListMetrics(taskID, page)
}

func (t *Tx) CreateMetric(in *models.Metric) error {
	t.incCall("CreateMetric")
	mustOn("OnCreateMetric", t.OnCreateMetric)
	return t.OnCreateMetric(in)
}

func (t *Tx) RetrieveMetric(id ulid.ULID) (*models.Metric, error) {
	t.incCall("RetrieveMetric")
	mustOn("OnRetrieveMetric", t.OnRetrieveMetric)
	return t.OnRetrieveMetric(id)
}

func (t *Tx) UpdateMetric(in *models.Metric) error {
	t.incCall("UpdateMetric")
	mustOn("OnUpdateMetric", t.OnUpdateMetric)
	return t.OnUpdateMetric(in)
}

func (t *Tx) DeleteMetric(id ulid.ULID) error {
	t.incCall("DeleteMetric")
	mustOn("OnDeleteMetric", t.OnDeleteMetric)
	return t.OnDeleteMetric(id)
}

//===========================================================================
// Metric Store methods
//===========================================================================

func (s *Store) ListMetrics(ctx context.Context, taskID ulid.ULID, page *models.ULIDCursor) (*models.MetricPage, error) {
	s.incCall("ListMetrics")
	fn, _ := s.takeOn("OnListMetrics").(func(ctx context.Context, taskID ulid.ULID, page *models.ULIDCursor) (*models.MetricPage, error))
	mustOn("OnListMetrics", fn)
	return fn(ctx, taskID, page)
}

func (s *Store) CreateMetric(ctx context.Context, in *models.Metric) error {
	s.incCall("CreateMetric")
	fn, _ := s.takeOn("OnCreateMetric").(func(context.Context, *models.Metric) error)
	mustOn("OnCreateMetric", fn)
	return fn(ctx, in)
}

func (s *Store) RetrieveMetric(ctx context.Context, id ulid.ULID) (*models.Metric, error) {
	s.incCall("RetrieveMetric")
	fn, _ := s.takeOn("OnRetrieveMetric").(func(context.Context, ulid.ULID) (*models.Metric, error))
	mustOn("OnRetrieveMetric", fn)
	return fn(ctx, id)
}

func (s *Store) UpdateMetric(ctx context.Context, in *models.Metric) error {
	s.incCall("UpdateMetric")
	fn, _ := s.takeOn("OnUpdateMetric").(func(context.Context, *models.Metric) error)
	mustOn("OnUpdateMetric", fn)
	return fn(ctx, in)
}

func (s *Store) DeleteMetric(ctx context.Context, id ulid.ULID) error {
	s.incCall("DeleteMetric")
	fn, _ := s.takeOn("OnDeleteMetric").(func(context.Context, ulid.ULID) error)
	mustOn("OnDeleteMetric", fn)
	return fn(ctx, id)
}
