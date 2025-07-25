package sqlite

import (
	"context"
	"database/sql"

	dberr "github.com/rotationalio/endeavor/pkg/store/errors"
	"github.com/rotationalio/endeavor/pkg/store/models"
	"github.com/rotationalio/endeavor/pkg/store/sql/txn"
	"go.rtnl.ai/ulid"
)

const listMetricsSQL = `
SELECT id, task_id, name, description, type, created, modified
FROM metrics
WHERE task_id = :task_id
ORDER BY created DESC
`

func listMetrics(tx *sql.Tx, taskID ulid.ULID) (out *models.MetricPage, err error) {
	var rows *sql.Rows
	if rows, err = tx.Query(listMetricsSQL, sql.Named("task_id", taskID)); err != nil {
		return nil, dbe(err)
	}
	defer rows.Close()

	metrics := make([]*models.Metric, 0)
	for rows.Next() {
		metric := &models.Metric{}
		if err = metric.Scan(rows); err != nil {
			return nil, dbe(err)
		}
		metrics = append(metrics, metric)
	}

	out = &models.MetricPage{
		Metrics: metrics,
	}
	return out, nil
}

func (s *Store) ListMetrics(ctx context.Context, taskID ulid.ULID) (out *models.MetricPage, err error) {
	var tx txn.Txn
	if tx, err = s.BeginTx(ctx, &sql.TxOptions{ReadOnly: true}); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.ListMetrics(ctx, taskID); err != nil {
		return nil, err
	}

	tx.Commit()
	return out, nil
}

const getMetricSQL = `
SELECT id, task_id, name, description, type, created, modified
FROM metrics
WHERE id = :id
`

func getMetric(tx *sql.Tx, id ulid.ULID) (metric *models.Metric, err error) {
	metric = &models.Metric{}
	if err = metric.Scan(tx.QueryRow(getMetricSQL, sql.Named("id", id))); err != nil {
		return nil, dbe(err)
	}
	return metric, nil
}

func (s *Store) GetMetric(ctx context.Context, id ulid.ULID) (metric *models.Metric, err error) {
	var tx txn.Txn
	if tx, err = s.BeginTx(ctx, &sql.TxOptions{ReadOnly: true}); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if metric, err = tx.GetMetric(ctx, id); err != nil {
		return nil, err
	}

	tx.Commit()
	return metric, nil
}

const createMetricSQL = `
INSERT INTO metrics (id, task_id, name, description, type, created, modified)
VALUES (:id, :task_id, :name, :description, :type, :created, :modified)
`

func createMetric(tx *sql.Tx, metric *models.Metric) (err error) {
	if _, err = tx.Exec(createMetricSQL, metric.Params()...); err != nil {
		return dbe(err)
	}
	return nil
}

func (s *Store) CreateMetric(ctx context.Context, metric *models.Metric) (err error) {
	var tx txn.Txn
	if tx, err = s.BeginTx(ctx, nil); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.CreateMetric(ctx, metric); err != nil {
		return err
	}

	return tx.Commit()
}

const updateMetricSQL = `
UPDATE metrics
SET name = :name, description = :description, type = :type, modified = :modified
WHERE id = :id
`

func updateMetric(tx *sql.Tx, metric *models.Metric) (err error) {
	var result sql.Result
	if result, err = tx.Exec(updateMetricSQL, metric.Params()...); err != nil {
		return dbe(err)
	}

	if rows, _ := result.RowsAffected(); rows == 0 {
		return dberr.ErrNotFound
	}
	return nil
}

func (s *Store) UpdateMetric(ctx context.Context, metric *models.Metric) (err error) {
	var tx txn.Txn
	if tx, err = s.BeginTx(ctx, nil); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.UpdateMetric(ctx, metric); err != nil {
		return err
	}

	return tx.Commit()
}

const deleteMetricSQL = `
DELETE FROM metrics
WHERE id = :id
`

func deleteMetric(tx *sql.Tx, id ulid.ULID) (err error) {
	var result sql.Result
	if result, err = tx.Exec(deleteMetricSQL, sql.Named("id", id)); err != nil {
		return dbe(err)
	}

	if rows, _ := result.RowsAffected(); rows == 0 {
		return dberr.ErrNotFound
	}

	return nil
}

func (s *Store) DeleteMetric(ctx context.Context, id ulid.ULID) (err error) {
	var tx txn.Txn
	if tx, err = s.BeginTx(ctx, nil); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.DeleteMetric(ctx, id); err != nil {
		return err
	}

	tx.Commit()
	return nil
}
