package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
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
	// TDOO: Handle pagination
	out = &models.MetricPage{
		Metrics: make([]*models.Metric, 0),
	}

	var rows pgx.Rows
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
	updateMetricSQL = "UPDATE metrics SET name=$3, description=$4, type=$5, widget=$6, options=$7, max_score=$8, min_score=$9, step=$10, modified=$12 WHERE id=$1 AND task_id=$2"
)

func (t *Tx) UpdateMetric(in *models.Metric) (err error) {
	if in.ID.IsZero() {
		return errors.ErrMissingID
	}

	if in.TaskID.IsZero() {
		return errors.ErrMissingAssociation
	}

	if _, err = in.Prepare(); err != nil {
		return err
	}

	var result pgconn.CommandTag
	if result, err = t.Exec(updateMetricSQL, in.Params()...); err != nil {
		return dbe(err)
	}

	if result.RowsAffected() == 0 {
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

	var result pgconn.CommandTag
	if result, err = t.Exec(deleteMetricSQL, metricID); err != nil {
		return dbe(err)
	}

	if result.RowsAffected() == 0 {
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
