package postgres

import (
	"context"
	"database/sql"
	"log/slog"
	"slices"

	"go.opentelemetry.io/otel/attribute"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/randstr"
	"go.rtnl.ai/x/rlog"
	"go.rtnl.ai/x/slugify"
)

//===========================================================================
// Experiment Transaction Methods
//===========================================================================

const (
	listExperimentsSQL = "SELECT e.id, e.name, e.slug, e.status, e.task_id, e.llm_id, e.prompts, e.model_params, e.created, e.modified, COUNT(tc.id) AS testcases FROM experiments_v1 e LEFT JOIN testcases_v1 tc ON e.task_id = tc.task_id WHERE e.task_id=$1 GROUP BY e.id"
)

func (t *Tx) ListExperiments(taskID ulid.ULID, page *models.ULIDCursor) (out *models.ExperimentPage, err error) {
	span, spanEnd := t.Span("listExperiments", concatAttrs(teltrace.UlidAttrs("task.id", taskID), ulidCursorAttrs(page))...)
	defer func() { spanEnd("listed experiments", err) }()

	// TODO: handle pagination
	out = &models.ExperimentPage{
		Experiments: make([]*models.Experiment, 0),
	}

	var rows *sql.Rows
	if rows, err = t.Query(listExperimentsSQL, taskID); err != nil {
		return nil, dbe(err)
	}
	defer rows.Close()

	for rows.Next() {
		exp := &models.Experiment{}
		if err = exp.ListScan(rows); err != nil {
			return nil, dbe(err)
		}
		out.Experiments = append(out.Experiments, exp)
	}

	if err = rows.Err(); err != nil {
		return nil, dbe(err)
	}

	span.SetAttributes(attribute.Int("experiments.count", len(out.Experiments)))
	return out, nil
}

const (
	createExperimentSQL = "INSERT INTO experiments_v1 (id, name, slug, status, task_id, llm_id, prompts, model_params, created, modified, available_capabilities) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)"
)

func (t *Tx) CreateExperiment(in *models.Experiment) (err error) {
	span, spanEnd := t.Span("createExperiment", teltrace.UlidAttrs("task.id", in.TaskID)...)
	defer func() { spanEnd("created experiment", err) }()

	if !in.ID.IsZero() {
		return errors.ErrNoIDOnCreate
	}

	// Before prepare (which will slugify the experiment title without uniqueness checks); perform the unique slug creation.
	if in.Slug == "" {
		if in.Slug, err = t.SlugifyExperiment(in.Name, in.TaskID); err != nil {
			return err
		}
	}

	if _, err := in.Prepare(); err != nil {
		return err
	}
	span.SetAttributes(slices.Concat(
		teltrace.UlidAttrs("experiment.id", in.ID),
		[]attribute.KeyValue{slugResultAttr(in.Slug)},
	)...)

	if _, err = t.Exec(createExperimentSQL, in.Params()...); err != nil {
		return dbe(err)
	}

	// Check if the task state will need to be updated from the default state.
	if err = t.VerifyAndUpdateTaskState(in.TaskID); err != nil {
		return err
	}

	if err = t.RefreshDashboardSummary(nil); err != nil {
		// Refreshing the dashboard summary should not cause the op to fail
		rlog.DebugAttrs(t.ctx, "could not refresh dashboard summary",
			slog.String("operation", "CreateExperiment"),
			slog.Any("err", err),
		)
	}

	return nil
}

const (
	experimentExistsByIDSQL   = "SELECT id FROM experiments_v1 WHERE id = $1"
	experimentExistsBySlugSQL = "SELECT id FROM experiments_v1 WHERE slug = $1"
)

func (t *Tx) ExperimentExists(identifier any) (out ulid.ULID, err error) {
	_, spanEnd := t.Span("experimentExists", teltrace.IdentifierAttrs(identifier)...)
	defer func() { spanEnd("checked experiment exists", err) }()

	var (
		stmt string
		arg  any
	)

	switch v := identifier.(type) {
	case ulid.ULID:
		if v.IsZero() {
			return ulid.Zero, errors.ErrMissingID
		}
		stmt = experimentExistsByIDSQL
		arg = v
	case string:
		if v == "" {
			return ulid.Zero, errors.ErrMissingID
		}
		stmt = experimentExistsBySlugSQL
		arg = v
	default:
		return ulid.Zero, errors.ErrInvalidIdentifier
	}

	if err = t.QueryRow(stmt, arg).Scan(&out); err != nil {
		return out, dbe(err)
	}

	return out, nil
}

const (
	experimentSlugExistsSQL = "SELECT count(1) FROM experiments_v1 WHERE slug=$1"
	fetchTaskSlugSQL        = "SELECT slug FROM tasks_v1 WHERE id=$1"
)

// This is a transaction-only method to generate a unique slug from an experiment title.
// This method checks the database to ensure the slug is unique, and if not it will
// first try to append the task title and if that's still not unique, it will attempt
// to append a random alpha string up to three times before giving up and returning
// an error.
//
// NOTE: we could adapt this method to add an incrementing numeric suffix instead.
func (t *Tx) SlugifyExperiment(title string, taskID ulid.ULID) (slug string, err error) {
	span, spanEnd := t.Span("slugifyExperiment", slices.Concat(
		teltrace.UlidAttrs("task.id", taskID),
		[]attribute.KeyValue{titlePrefixAttr(title)},
	)...)
	defer func() { spanEnd("resolved experiment slug", err) }()

	if title == "" {
		return "", errors.ErrEmptySlug
	}

	// Create a closure for executing the slug existence check
	var exists bool
	checkSlugExists := func() {
		var count int
		if err = t.QueryRow(experimentSlugExistsSQL, slug).Scan(&count); err != nil {
			exists = false
			err = dbe(err)
			return
		}
		exists = count > 0
	}

	// Try the base slug without modifications first
	slug = slugify.Slugify(title)
	checkSlugExists()
	if err != nil {
		return "", err
	} else if !exists {
		span.SetAttributes(slugResultAttr(slug))
		return slug, nil
	}

	// Try adding the task slug as a prefix
	var prefix string
	if err = t.QueryRow(fetchTaskSlugSQL, taskID).Scan(&prefix); err != nil {
		rlog.WarnAttrs(t.ctx, "could not fetch task slug for experiment slugification", slog.Any("err", err))
		teltrace.AddSpanEvent(t.ctx, "store.slugify.task_prefix_unavailable",
			teltrace.EndeavorString("error", err.Error()),
		)
	} else {
		slug = slugify.Slugify(prefix + "-" + title)
		checkSlugExists()
		if err != nil {
			return "", err
		} else if !exists {
			span.SetAttributes(slugResultAttr(slug))
			return slug, nil
		}
	}

	// Try adding an alpha suffix up to three times
	for range 3 {
		slug = slugify.Slugify(title + " " + randstr.Alpha(4))
		checkSlugExists()
		if err != nil {
			return "", err
		} else if !exists {
			span.SetAttributes(slugResultAttr(slug))
			return slug, nil
		}
	}

	return "", errors.ErrSlugConstraint
}

// select the experiment and count of test cases
const (
	retrieveExperimentByIDSQL   = "SELECT *, (SELECT count(1) FROM testcases_v1 WHERE task_id = experiments_v1.task_id) AS test_cases FROM experiments_v1 WHERE id=$1"
	retrieveExperimentBySlugSQL = "SELECT *, (SELECT count(1) FROM testcases_v1 WHERE task_id = experiments_v1.task_id) AS test_cases FROM experiments_v1 WHERE slug=$1"
)

func (t *Tx) RetrieveExperiment(identifier any) (out *models.Experiment, err error) {
	span, spanEnd := t.Span("retrieveExperiment", teltrace.IdentifierAttrs(identifier)...)
	defer func() { spanEnd("retrieved experiment", err) }()

	var (
		stmt string
		arg  any
	)

	switch v := identifier.(type) {
	case ulid.ULID:
		if v.IsZero() {
			return nil, errors.ErrMissingID
		}
		stmt = retrieveExperimentByIDSQL
		arg = v
	case string:
		if v == "" {
			return nil, errors.ErrMissingID
		}
		stmt = retrieveExperimentBySlugSQL
		arg = v
	default:
		return nil, errors.ErrInvalidIdentifier
	}

	out = &models.Experiment{}
	if err = out.Scan(t.QueryRow(stmt, arg)); err != nil {
		return nil, dbe(err)
	}
	span.SetAttributes(concatAttrs(teltrace.UlidAttrs("experiment.id", out.ID), teltrace.UlidAttrs("task.id", out.TaskID))...)

	return out, nil
}

const (
	updateExperimentSQL = "UPDATE experiments_v1 SET name=$1, slug=$2, status=$3, llm_id=$4, prompts=$5, model_params=$6, modified=$7, available_capabilities=$8 WHERE id=$9"
)

func (t *Tx) UpdateExperiment(in *models.Experiment) (err error) {
	span, spanEnd := t.Span("updateExperiment", concatAttrs(teltrace.UlidAttrs("experiment.id", in.ID), teltrace.UlidAttrs("task.id", in.TaskID))...)
	defer func() { spanEnd("updated experiment", err) }()

	if in.ID.IsZero() {
		return errors.ErrMissingID
	}

	// Before prepare (which will slugify the experiment title without uniqueness checks); perform the unique slug creation.
	if in.Slug == "" {
		if in.Slug, err = t.SlugifyExperiment(in.Name, in.TaskID); err != nil {
			return err
		}
	}

	if _, err = in.Prepare(); err != nil {
		return err
	}
	span.SetAttributes(slugResultAttr(in.Slug))

	var result sql.Result
	if result, err = t.Exec(updateExperimentSQL, in.UpdateParams()...); err != nil {
		return dbe(err)
	}

	if nRows, _ := result.RowsAffected(); nRows == 0 {
		return errors.ErrNotFound
	}

	return nil
}

const (
	deleteExperimentSQL = "DELETE FROM experiments_v1 WHERE id=$1"
)

func (t *Tx) DeleteExperiment(experimentID ulid.ULID) (err error) {
	_, spanEnd := t.Span("deleteExperiment", teltrace.UlidAttrs("experiment.id", experimentID)...)
	defer func() { spanEnd("deleted experiment", err) }()

	if experimentID.IsZero() {
		return errors.ErrMissingID
	}

	var result sql.Result
	if result, err = t.Exec(deleteExperimentSQL, experimentID); err != nil {
		return dbe(err)
	}

	if nRows, _ := result.RowsAffected(); nRows == 0 {
		return errors.ErrNotFound
	}

	// Delete all comments associated with the experiment
	if err = t.DeleteAllComments(experimentID, enum.ContentTypeExperiment); err != nil {
		return err
	}

	if err = t.RefreshDashboardSummary(nil); err != nil {
		// Refreshing the dashboard summary should not cause the op to fail
		rlog.DebugAttrs(t.ctx, "could not refresh dashboard summary",
			slog.String("operation", "DeleteExperiment"),
			slog.Any("err", err),
		)
	}

	return nil
}

//===========================================================================
// Experiment Store Methods
//===========================================================================

func (s *Store) ListExperiments(ctx context.Context, taskID ulid.ULID, page *models.ULIDCursor) (out *models.ExperimentPage, err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, ReadOpts); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.ListExperiments(taskID, page); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Store) CreateExperiment(ctx context.Context, in *models.Experiment) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.CreateExperiment(in); err != nil {
		return err
	}

	return tx.Commit()
}

func (s *Store) CreateCompassExperiments(ctx context.Context, experiments []*models.Experiment) (created []*models.Experiment, err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	created = make([]*models.Experiment, 0, len(experiments))
	for _, experiment := range experiments {
		if experiment == nil {
			continue
		}
		if err = tx.CreateExperiment(experiment); err != nil {
			return nil, err
		}
		created = append(created, experiment)
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return created, nil
}

func (s *Store) ExperimentExists(ctx context.Context, identifier any) (experimentID ulid.ULID, err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, ReadOpts); err != nil {
		return ulid.Zero, err
	}
	defer tx.Rollback()

	if experimentID, err = tx.ExperimentExists(identifier); err != nil {
		return ulid.Zero, err
	}

	if err = tx.Commit(); err != nil {
		return ulid.Zero, err
	}
	return experimentID, nil
}

func (s *Store) RetrieveExperiment(ctx context.Context, identifier any) (out *models.Experiment, err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, ReadOpts); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.RetrieveExperiment(identifier); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Store) UpdateExperiment(ctx context.Context, in *models.Experiment) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.UpdateExperiment(in); err != nil {
		return err
	}

	return tx.Commit()
}

func (s *Store) DeleteExperiment(ctx context.Context, experimentID ulid.ULID) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.DeleteExperiment(experimentID); err != nil {
		return err
	}

	return tx.Commit()
}
