package store

// Implements store and transaction operations for the Metric model.

import (
	"context"
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

var metrics *tidal.CRUD[*models.Metric] = tidal.New[*models.Metric]("metrics")

//===========================================================================
// SQL Statements
//===========================================================================

const (
	// TODO: implement RetrieveMetricByTaskSlug.
	retrieveMetricByTaskSlugSQL = "SELECT id, task_id, name, slug, description, type, widget, options, max_score, min_score, step, created, modified FROM metrics WHERE task_id=:task_id AND slug=:slug"
)

//===========================================================================
// Txn Methods
//===========================================================================

func (tx *Txn) ListMetrics(filter filter.ListFilter) (tidal.Cursor[*models.Metric], error) {
	if b, ok := tx.Tx.(MetricStore); ok {
		return b.ListMetrics(filter)
	}
	return metrics.List(tx.Tx, filter)
}

func (tx *Txn) CreateMetric(metric *models.Metric) (sql.Result, error) {
	if b, ok := tx.Tx.(MetricStore); ok {
		return b.CreateMetric(metric)
	}
	result, err := metrics.Create(tx.Tx, metric)
	if err != nil {
		return nil, err
	}
	if err = tx.VerifyAndUpdateTaskState(metric.TaskID); err != nil {
		return nil, err
	}
	return result, nil
}

func (tx *Txn) RetrieveMetric(id ulid.ULID) (*models.Metric, error) {
	if b, ok := tx.Tx.(MetricStore); ok {
		return b.RetrieveMetric(id)
	}
	return metrics.Retrieve(tx.Tx, sql.Named("id", id))
}

func (tx *Txn) RetrieveMetricByTaskSlug(taskID ulid.ULID, slug string) (*models.Metric, error) {
	if b, ok := tx.Tx.(MetricStore); ok {
		return b.RetrieveMetricByTaskSlug(taskID, slug)
	}
	// TODO: implement task-scoped slug lookup using retrieveMetricByTaskSlugSQL.
	_ = retrieveMetricByTaskSlugSQL
	return nil, errors.Fmt("RetrieveMetricByTaskSlug: not implemented")
}

func (tx *Txn) UpdateMetric(metric *models.Metric) error {
	if b, ok := tx.Tx.(MetricStore); ok {
		return b.UpdateMetric(metric)
	}
	return metrics.Update(tx.Tx, metric)
}

func (tx *Txn) DeleteMetric(id ulid.ULID) (sql.Result, error) {
	if b, ok := tx.Tx.(MetricStore); ok {
		return b.DeleteMetric(id)
	}
	return metrics.Delete(tx.Tx, sql.Named("id", id))
}

//===========================================================================
// Store Methods
//===========================================================================

func (s *Store) ListMetrics(ctx context.Context, filter filter.ListFilter) (out []*models.Metric, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		var cursor tidal.Cursor[*models.Metric]
		if cursor, terr = tx.ListMetrics(filter); terr != nil {
			return terr
		}
		defer cursor.CloseRows()
		out, terr = cursor.List()
		return terr
	})
	return out, err
}

func (s *Store) CreateMetric(ctx context.Context, metric *models.Metric) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.CreateMetric(metric)
		return err
	})
}

func (s *Store) RetrieveMetric(ctx context.Context, id ulid.ULID) (metric *models.Metric, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		metric, terr = tx.RetrieveMetric(id)
		return terr
	})
	return metric, err
}

func (s *Store) RetrieveMetricByTaskSlug(ctx context.Context, taskID ulid.ULID, slug string) (metric *models.Metric, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		metric, terr = tx.RetrieveMetricByTaskSlug(taskID, slug)
		return terr
	})
	return metric, err
}

func (s *Store) UpdateMetric(ctx context.Context, metric *models.Metric) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		return tx.UpdateMetric(metric)
	})
}

func (s *Store) DeleteMetric(ctx context.Context, id ulid.ULID) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.DeleteMetric(id)
		return err
	})
}
