//go:build honu

package honu

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/honu/pkg/errors"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// Metrics Transaction Methods
//===========================================================================

func (t *Tx) ListMetrics(taskID ulid.ULID, page *models.ULIDCursor) (*models.MetricPage, error) {
	return nil, errors.ErrNotImplemented
}

func (t *Tx) CreateMetric(*models.Metric) error {
	return errors.ErrNotImplemented
}

func (t *Tx) RetrieveMetric(ulid.ULID) (*models.Metric, error) {
	return nil, errors.ErrNotImplemented
}

func (t *Tx) UpdateMetric(*models.Metric) error {
	return errors.ErrNotImplemented
}

func (t *Tx) DeleteMetric(ulid.ULID) error {
	return errors.ErrNotImplemented
}

//===========================================================================
// Metrics Store Methods
//===========================================================================

func (s *Store) ListMetrics(ctx context.Context, taskID ulid.ULID, page *models.ULIDCursor) (*models.MetricPage, error) {
	return nil, errors.ErrNotImplemented
}

func (s *Store) CreateMetric(context.Context, *models.Metric) error {
	return errors.ErrNotImplemented
}

func (s *Store) RetrieveMetric(context.Context, ulid.ULID) (*models.Metric, error) {
	return nil, errors.ErrNotImplemented
}

func (s *Store) UpdateMetric(context.Context, *models.Metric) error {
	return errors.ErrNotImplemented
}

func (s *Store) DeleteMetric(context.Context, ulid.ULID) error {
	return errors.ErrNotImplemented
}

//===========================================================================
// ComputedMetric Transaction Methods
//===========================================================================

func (t *Tx) ListComputedMetrics(page *models.ULIDCursor) (*models.MetricPage, error) {
	return nil, errors.ErrNotImplemented
}

func (t *Tx) RetrieveComputedMetric(mtype enum.MetricType) (*models.Metric, error) {
	return nil, errors.ErrNotImplemented
}

//===========================================================================
// ComputedMetric Store Methods
//===========================================================================

func (s *Store) ListComputedMetrics(ctx context.Context, page *models.ULIDCursor) (*models.MetricPage, error) {
	return nil, errors.ErrNotImplemented
}

func (s *Store) RetrieveComputedMetric(ctx context.Context, mtype enum.MetricType) (*models.Metric, error) {
	return nil, errors.ErrNotImplemented
}
