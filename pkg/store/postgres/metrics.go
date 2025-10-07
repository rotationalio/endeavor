package postgres

import (
	"context"
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// Metrics Transaction Methods
//===========================================================================

const (
	listMetricsSQL = "SELECT id, task_id, name, description, type, widget, options, max_score, min_score, step, created, modified FROM metrics WHERE task_id=$1"
)

func (t *Tx) ListMetrics(taskID ulid.ULID, page *models.ULIDCursor) (out *models.MetricPage, err error) {
	// TODO: Handle pagination
	out = &models.MetricPage{
		Metrics: make([]*models.Metric, 0),
	}

	var rows *sql.Rows
	if rows, err = t.Query(listMetricsSQL, taskID); err != nil {
		return nil, dbe(err)
	}
	defer rows.Close()

	for rows.Next() {
		metric := &models.Metric{}
		if err = metric.Scan(rows); err != nil {
			return nil, dbe(err)
		}
		out.Metrics = append(out.Metrics, metric)
	}

	if err = rows.Err(); err != nil {
		return nil, dbe(err)
	}

	return out, nil
}

const (
	createMetricSQL = "INSERT INTO metrics (id, task_id, name, description, type, widget, options, max_score, min_score, step, created, modified) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)"
)

func (t *Tx) CreateMetric(in *models.Metric) (err error) {
	if !in.ID.IsZero() {
		return errors.ErrNoIDOnCreate
	}

	if _, err = in.Prepare(); err != nil {
		return err
	}

	if _, err = t.Exec(createMetricSQL, in.Params()...); err != nil {
		return dbe(err)
	}

	return nil
}

const (
	retrieveMetricByIDSQL = "SELECT id, task_id, name, description, type, widget, options, max_score, min_score, step, created, modified FROM metrics WHERE id=$1"
)

func (t *Tx) RetrieveMetric(metricID ulid.ULID) (out *models.Metric, err error) {
	if metricID.IsZero() {
		return nil, errors.ErrMissingID
	}

	out = &models.Metric{}
	if err = out.Scan(t.QueryRow(retrieveMetricByIDSQL, metricID)); err != nil {
		return nil, dbe(err)
	}

	return out, nil
}

const (
	updateMetricSQL = "UPDATE metrics SET name=$1, description=$2, type=$3, widget=$4, options=$5, max_score=$6, min_score=$7, step=$8, modified=$9 WHERE id=$10"
)

func (t *Tx) UpdateMetric(in *models.Metric) (err error) {
	if in.ID.IsZero() {
		return errors.ErrMissingID
	}

	if _, err = in.Prepare(); err != nil {
		return err
	}

	var result sql.Result
	if result, err = t.Exec(updateMetricSQL, in.UpdateParams()...); err != nil {
		return dbe(err)
	}

	if nRows, _ := result.RowsAffected(); nRows == 0 {
		return errors.ErrNotFound
	}

	return nil
}

const (
	deleteMetricSQL = "DELETE FROM metrics WHERE id=$1"
)

func (t *Tx) DeleteMetric(metricID ulid.ULID) (err error) {
	if metricID.IsZero() {
		return errors.ErrMissingID
	}

	var result sql.Result
	if result, err = t.Exec(deleteMetricSQL, metricID); err != nil {
		return dbe(err)
	}

	if nRows, _ := result.RowsAffected(); nRows == 0 {
		return errors.ErrNotFound
	}

	return nil
}

//===========================================================================
// Metrics Store Methods
//===========================================================================

func (s *Store) ListMetrics(ctx context.Context, taskID ulid.ULID, page *models.ULIDCursor) (out *models.MetricPage, err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, ReadOpts); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.ListMetrics(taskID, page); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Store) CreateMetric(ctx context.Context, in *models.Metric) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.CreateMetric(in); err != nil {
		return err
	}

	return tx.Commit()
}

func (s *Store) RetrieveMetric(ctx context.Context, metricID ulid.ULID) (out *models.Metric, err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, ReadOpts); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.RetrieveMetric(metricID); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Store) UpdateMetric(ctx context.Context, in *models.Metric) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.UpdateMetric(in); err != nil {
		return err
	}

	return tx.Commit()
}

func (s *Store) DeleteMetric(ctx context.Context, metricID ulid.ULID) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.DeleteMetric(metricID); err != nil {
		return err
	}

	return tx.Commit()
}

//===========================================================================
// Computed Metrics Transaction Methods
//===========================================================================

const (
	listComputedMetricsSQL = "SELECT name, description, type, widget FROM computed_metrics"
)

func (t *Tx) ListComputedMetrics(page *models.ULIDCursor) (out *models.MetricPage, err error) {
	// TODO: Handle pagination
	out = &models.MetricPage{
		Metrics: make([]*models.Metric, 0),
	}

	var rows *sql.Rows
	if rows, err = t.Query(listComputedMetricsSQL); err != nil {
		return nil, dbe(err)
	}
	defer rows.Close()

	for rows.Next() {
		metric := &models.Metric{}
		if err = metric.ScanComputed(rows); err != nil {
			return nil, dbe(err)
		}
		out.Metrics = append(out.Metrics, metric)
	}

	if err = rows.Err(); err != nil {
		return nil, dbe(err)
	}

	return out, nil
}

const (
	retrieveComputedMetricByIDSQL = "SELECT name, description, type, widget FROM computed_metrics WHERE type=$1"
)

func (t *Tx) RetrieveComputedMetric(mtype enum.MetricType) (out *models.Metric, err error) {
	if mtype < enum.MetricTypeComputed {
		return nil, errors.ErrInvalidIdentifier
	}

	out = &models.Metric{}
	if err = out.ScanComputed(t.QueryRow(retrieveComputedMetricByIDSQL, mtype)); err != nil {
		return nil, dbe(err)
	}

	return out, nil
}

//===========================================================================
// Computed Metrics Store Methods
//===========================================================================

func (s *Store) ListComputedMetrics(ctx context.Context, page *models.ULIDCursor) (out *models.MetricPage, err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, ReadOpts); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.ListComputedMetrics(page); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Store) RetrieveComputedMetric(ctx context.Context, mtype enum.MetricType) (out *models.Metric, err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, ReadOpts); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.RetrieveComputedMetric(mtype); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return out, nil
}
