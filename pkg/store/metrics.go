package store

// Implements store and transaction operations for the Metric model.

import (
	"context"
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/slugify"
	"go.rtnl.ai/endeavor/pkg/store/crud"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

const (
	metricsTable                = "metrics"
	listSystemMetricsForTaskSQL = `SELECT system_id FROM metrics`
	tasksSlugSQL                = `SELECT slug FROM tasks WHERE id=:id`
)

//===========================================================================
// Txn Methods
//===========================================================================

func (tx *Txn) ListMetrics(filter filter.ListFilter) (tidal.Cursor[*models.Metric], error) {
	if b, ok := tx.Tx.(MetricStore); ok {
		return b.ListMetrics(filter)
	}
	return crud.Metrics.List(tx.Tx, filter)
}

func (tx *Txn) ListMetricsForTask(taskIDorSlug any, filter *filter.Filter) (_ tidal.Cursor[*models.Metric], err error) {
	if b, ok := tx.Tx.(MetricStore); ok {
		return b.ListMetricsForTask(taskIDorSlug, filter)
	}

	var taskID ulid.ULID
	if taskID, err = tx.TaskExists(taskIDorSlug); err != nil {
		return nil, err
	}

	filter = filter.And("task_id", tidal.Eq, taskID)
	return crud.Metrics.List(tx.Tx, filter)
}

func (tx *Txn) ListSystemMetricsForTask(taskIDorSlug any, f *filter.Filter) (out []int16, err error) {
	if b, ok := tx.Tx.(MetricStore); ok {
		return b.ListSystemMetricsForTask(taskIDorSlug, f)
	}

	var taskID ulid.ULID
	if taskID, err = tx.TaskExists(taskIDorSlug); err != nil {
		return nil, err
	}

	f = f.And("task_id", tidal.Eq, taskID).And("is_system", tidal.Eq, tidal.True)
	query := listSystemMetricsForTaskSQL + f.Clause()

	var rows *sql.Rows
	if rows, err = tx.Query(query, f.Params()...); err != nil {
		return nil, err
	}
	defer rows.Close()

	out = make([]int16, 0)
	for rows.Next() {
		var systemID int16
		if err = rows.Scan(&systemID); err != nil {
			return nil, err
		}
		out = append(out, systemID)
	}

	return out, rows.Err()
}

// Create a metric inserting a row associated with a given task into the database.
// This method also determines if the metric slug is globally unique and if not, it
// prepends the task slug to the metric slug.
func (tx *Txn) CreateMetric(metric *models.Metric) (result sql.Result, err error) {
	if b, ok := tx.Tx.(MetricStore); ok {
		return b.CreateMetric(metric)
	}

	// Get the task associated with the metric.
	if metric.TaskID.IsZero() {
		if metric.TaskID, err = tx.TaskExists(metric.TaskSlug); err != nil {
			return nil, err
		}
	}

	// Prepare a name-derived slug before checking uniqueness. The CRUD layer
	// prepares the model again before insertion, so checking first would allow
	// a generated slug to bypass the uniqueness check.
	if metric.Slug == "" && metric.Name != "" {
		metric.Slug = slugify.Slugify(metric.Name)
	}

	// Ensure the metric slug is globally unique and not reserved.
	var exists bool
	if exists, err = slugTaken(tx, metricsTable, metric.Slug); err != nil {
		return nil, err
	}

	// If the slug already exists, prepend the task slug to the metric slug.
	if exists {
		var taskSlug string
		if err = tx.QueryRow(tasksSlugSQL, sql.Named("id", metric.TaskID)).Scan(&taskSlug); err != nil {
			return nil, err
		}
		metric.Slug = taskSlug + "-" + metric.Slug

		// Ensure the task metric slug name is unique
		for range maxSlugAttempts {
			if exists, err = slugTaken(tx, metricsTable, metric.Slug); err != nil {
				return nil, err
			}
			if !exists {
				break // we can use this slug
			}
			metric.Slug = slugify.AppendAlphaSuffix(metric.Slug)
		}
		if exists {
			// Somehow, we got 2 random suffixes that were taken.
			return nil, errors.ErrSlugConstraint
		}
	}

	if result, err = crud.Metrics.Create(tx.Tx, metric); err != nil {
		return nil, err
	}

	if err = tx.VerifyAndUpdateTaskState(metric.TaskID); err != nil {
		return nil, err
	}

	return result, nil
}

func (tx *Txn) RetrieveMetric(ulidOrSlug any) (_ *models.Metric, err error) {
	var arg sql.NamedArg
	if arg, err = argumentFromID(ulidOrSlug); err != nil {
		return nil, err
	}

	if b, ok := tx.Tx.(MetricStore); ok {
		return b.RetrieveMetric(arg)
	}
	return crud.Metrics.Retrieve(tx.Tx, arg)
}

// NOTE: this method does not check if the metric slug is globally unique and will error
// if a non-unique slug is provided.
func (tx *Txn) UpdateMetric(metric *models.Metric) error {
	if b, ok := tx.Tx.(MetricStore); ok {
		return b.UpdateMetric(metric)
	}
	return crud.Metrics.Update(tx.Tx, metric)
}

func (tx *Txn) DeleteMetric(ulidOrSlug any) (_ sql.Result, err error) {
	var arg sql.NamedArg
	if arg, err = argumentFromID(ulidOrSlug); err != nil {
		return nil, err
	}

	if b, ok := tx.Tx.(MetricStore); ok {
		return b.DeleteMetric(arg)
	}
	return crud.Metrics.Delete(tx.Tx, arg)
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

func (s *Store) ListMetricsForTask(ctx context.Context, taskIDorSlug any, filter *filter.Filter) (out []*models.Metric, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		var cursor tidal.Cursor[*models.Metric]
		if cursor, terr = tx.ListMetricsForTask(taskIDorSlug, filter); terr != nil {
			return terr
		}
		defer cursor.CloseRows()
		out, terr = cursor.List()
		return terr
	})
	return out, err
}

func (s *Store) ListSystemMetricsForTask(ctx context.Context, taskIDorSlug any, f *filter.Filter) (out []int16, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		out, terr = tx.ListSystemMetricsForTask(taskIDorSlug, f)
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

func (s *Store) RetrieveMetric(ctx context.Context, ulidOrSlug any) (metric *models.Metric, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		metric, terr = tx.RetrieveMetric(ulidOrSlug)
		return terr
	})
	return metric, err
}

func (s *Store) UpdateMetric(ctx context.Context, metric *models.Metric) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		return tx.UpdateMetric(metric)
	})
}

func (s *Store) DeleteMetric(ctx context.Context, ulidOrSlug any) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.DeleteMetric(ulidOrSlug)
		return err
	})
}
