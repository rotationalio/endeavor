package postgres

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// Metrics Transaction Methods
//===========================================================================

func (t *Tx) ListMetrics(taskID ulid.ULID, page *models.ULIDCursor) (*models.MetricPage, error) {
	return nil, nil
}

func (t *Tx) CreateMetric(*models.Metric) error {
	return nil
}

func (t *Tx) RetrieveMetric(ulid.ULID) (*models.Metric, error) {
	return nil, nil
}

func (t *Tx) UpdateMetric(*models.Metric) error {
	return nil
}

func (t *Tx) DeleteMetric(ulid.ULID) error {
	return nil
}

//===========================================================================
// Metrics Store Methods
//===========================================================================

func (s *Store) ListMetrics(ctx context.Context, taskID ulid.ULID, page *models.ULIDCursor) (*models.MetricPage, error) {
	return nil, nil
}

func (s *Store) CreateMetric(context.Context, *models.Metric) error {
	return nil
}

func (s *Store) RetrieveMetric(context.Context, ulid.ULID) (*models.Metric, error) {
	return nil, nil
}

func (s *Store) UpdateMetric(context.Context, *models.Metric) error {
	return nil
}

func (s *Store) DeleteMetric(context.Context, ulid.ULID) error {
	return nil
}
