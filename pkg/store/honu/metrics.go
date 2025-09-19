package honu

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

func (t *Transaction) CreateMetric(ctx context.Context, in *models.Metric) (err error) {
	return nil
}

func (s *Store) CreateMetric(ctx context.Context, in *models.Metric) (err error) {
	return nil
}

func (t *Transaction) GetMetric(ctx context.Context, id ulid.ULID) (out *models.Metric, err error) {
	return nil, nil
}

func (s *Store) GetMetric(ctx context.Context, id ulid.ULID) (out *models.Metric, err error) {
	return nil, nil
}

func (t *Transaction) ListMetrics(ctx context.Context, id ulid.ULID, page *models.ULIDCursor) (out *models.MetricPage, err error) {
	return nil, nil
}

func (s *Store) ListMetrics(ctx context.Context, id ulid.ULID, page *models.ULIDCursor) (out *models.MetricPage, err error) {
	return nil, nil
}

func (t *Transaction) UpdateMetric(ctx context.Context, in *models.Metric) (err error) {
	return nil
}

func (s *Store) UpdateMetric(ctx context.Context, in *models.Metric) (err error) {
	return nil
}

func (t *Transaction) DeleteMetric(ctx context.Context, id ulid.ULID) (err error) {
	return nil
}

func (s *Store) DeleteMetric(ctx context.Context, id ulid.ULID) (err error) {
	return nil
}
