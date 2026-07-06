package postgres

import (
	"context"
	"database/sql"

	"go.opentelemetry.io/otel/attribute"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// Runs Transaction Methods
//===========================================================================

const (
	listRunsSQL = "SELECT id, experiment_id, status, created, modified FROM experiment_runs_v1 WHERE experiment_id=$1"
)

func (t *Tx) ListRuns(experimentID ulid.ULID, page *models.ULIDCursor) (out *models.RunPage, err error) {
	span, spanEnd := t.Span("listRuns", concatAttrs(teltrace.UlidAttrs("experiment.id", experimentID), ulidCursorAttrs(page))...)
	defer func() { spanEnd("listed runs", err) }()

	// TODO: handle pagination
	out = &models.RunPage{
		Runs: make([]*models.Run, 0),
	}

	var rows *sql.Rows
	if rows, err = t.Query(listRunsSQL, experimentID); err != nil {
		return nil, dbe(err)
	}
	defer rows.Close()

	for rows.Next() {
		run := &models.Run{}
		if err = run.ScanSummary(rows); err != nil {
			return nil, dbe(err)
		}
		out.Runs = append(out.Runs, run)
	}

	if err = rows.Err(); err != nil {
		return nil, dbe(err)
	}

	span.SetAttributes(attribute.Int("runs.count", len(out.Runs)))
	return out, nil
}

const (
	createRunSQL = "INSERT INTO experiment_runs_v1 (id, experiment_id, status, input_tokens, output_tokens, total_cost, energy_cost, inference_latency, completed, failed, canceled, scores, created, modified) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)"
)

func (t *Tx) CreateRun(in *models.Run) (err error) {
	span, spanEnd := t.Span("createRun", teltrace.UlidAttrs("experiment.id", in.ExperimentID)...)
	defer func() { spanEnd("created run", err) }()

	if !in.ID.IsZero() {
		return errors.ErrNoIDOnCreate
	}

	if _, err = in.Prepare(); err != nil {
		return err
	}
	span.SetAttributes(concatAttrs(teltrace.UlidAttrs("run.id", in.ID), teltrace.UlidAttrs("experiment.id", in.ExperimentID))...)

	if _, err = t.Exec(createRunSQL, in.Params()...); err != nil {
		return dbe(err)
	}

	return nil
}

const (
	retrieveRunSQL = `WITH run_task_counts AS (
		SELECT r.id AS run_id, COUNT(rt.testcase_id) AS task_count
		FROM experiment_runs_v1 r
		LEFT JOIN experiment_run_tasks_v1 rt ON r.id = rt.run_id
		GROUP BY r.id
	)
	SELECT
		r.id, r.experiment_id, r.status, r.input_tokens, r.output_tokens, r.total_cost, r.energy_cost, r.inference_latency, r.completed, r.failed, r.canceled, r.scores, r.created, r.modified, rt.task_count
	FROM experiment_runs_v1 r
	LEFT JOIN run_task_counts rt ON r.id = rt.run_id
	WHERE id=$1`
)

func (t *Tx) RetrieveRun(runID ulid.ULID) (out *models.Run, err error) {
	span, spanEnd := t.Span("retrieveRun", teltrace.UlidAttrs("run.id", runID)...)
	defer func() { spanEnd("retrieved run", err) }()

	if runID.IsZero() {
		return nil, errors.ErrMissingID
	}

	out = &models.Run{}
	if err = out.Scan(t.QueryRow(retrieveRunSQL, runID)); err != nil {
		return nil, dbe(err)
	}
	span.SetAttributes(concatAttrs(teltrace.UlidAttrs("run.id", out.ID), teltrace.UlidAttrs("experiment.id", out.ExperimentID))...)
	return out, nil
}

const (
	updateRunSQL = "UPDATE experiment_runs_v1 SET status=$1, input_tokens=$2, output_tokens=$3, total_cost=$4, energy_cost=$5, inference_latency=$6, completed=$7, failed=$8, canceled=$9, scores=$10, modified=$11 WHERE id=$12"
)

func (t *Tx) UpdateRun(in *models.Run) (err error) {
	span, spanEnd := t.Span("updateRun", concatAttrs(teltrace.UlidAttrs("run.id", in.ID), teltrace.UlidAttrs("experiment.id", in.ExperimentID))...)
	defer func() { spanEnd("updated run", err) }()

	if in.ID.IsZero() {
		return errors.ErrMissingID
	}

	if _, err = in.Prepare(); err != nil {
		return err
	}
	span.SetAttributes(enumStringAttr("run.status", in.Status))

	var result sql.Result
	if result, err = t.Exec(updateRunSQL, in.UpdateParams()...); err != nil {
		return dbe(err)
	}

	if nRows, _ := result.RowsAffected(); nRows == 0 {
		return errors.ErrNotFound
	}

	return nil
}

const (
	deleteRunSQL = "DELETE FROM experiment_runs_v1 WHERE id=$1"
)

func (t *Tx) DeleteRun(runID ulid.ULID) (err error) {
	_, spanEnd := t.Span("deleteRun", teltrace.UlidAttrs("run.id", runID)...)
	defer func() { spanEnd("deleted run", err) }()

	if runID.IsZero() {
		return errors.ErrMissingID
	}

	var result sql.Result
	if result, err = t.Exec(deleteRunSQL, runID); err != nil {
		return dbe(err)
	}

	if nRows, _ := result.RowsAffected(); nRows == 0 {
		return errors.ErrNotFound
	}

	return nil
}

//===========================================================================
// Run Tasks Transaction Methods
//===========================================================================

const (
	listRunTasksSQL = "SELECT run_id, testcase_id, generation_id, status, error, created, modified FROM experiment_run_tasks_v1 WHERE run_id=$1"
)

func (t *Tx) ListRunTasks(runID ulid.ULID) (out []*models.RunTask, err error) {
	span, spanEnd := t.Span("listRunTasks", teltrace.UlidAttrs("run.id", runID)...)
	defer func() { spanEnd("listed run tasks", err) }()

	out = make([]*models.RunTask, 0)

	var rows *sql.Rows
	if rows, err = t.Query(listRunTasksSQL, runID); err != nil {
		return nil, dbe(err)
	}
	defer rows.Close()

	for rows.Next() {
		rt := &models.RunTask{}
		if err = rt.Scan(rows); err != nil {
			return nil, dbe(err)
		}
		out = append(out, rt)
	}

	if err = rows.Err(); err != nil {
		return nil, dbe(err)
	}

	span.SetAttributes(attribute.Int("run_tasks.count", len(out)))
	return out, nil
}

const (
	createRunTaskSQL = "INSERT INTO experiment_run_tasks_v1 (run_id, testcase_id, generation_id, status, error, created, modified) VALUES ($1, $2, $3, $4, $5, $6, $7)"
)

func (t *Tx) CreateRunTask(in *models.RunTask) (err error) {
	span, spanEnd := t.Span("createRunTask", concatAttrs(teltrace.UlidAttrs("run.id", in.RunID), teltrace.UlidAttrs("testcase.id", in.TestCaseID))...)
	defer func() { spanEnd("created run task", err) }()

	if in.RunID.IsZero() || in.TestCaseID.IsZero() {
		return errors.ErrMissingID
	}

	if _, err = in.Prepare(); err != nil {
		return err
	}
	attrs := concatAttrs(teltrace.UlidAttrs("run.id", in.RunID), teltrace.UlidAttrs("testcase.id", in.TestCaseID))
	if in.GenerationID.Valid {
		attrs = concatAttrs(attrs, teltrace.UlidAttrs("generation.id", in.GenerationID.ULID))
	}
	span.SetAttributes(attrs...)

	if _, err = t.Exec(createRunTaskSQL, in.Params()...); err != nil {
		return dbe(err)
	}

	return nil
}

const (
	retrieveRunTaskSQL = "SELECT run_id, testcase_id, generation_id, status, error, created, modified FROM experiment_run_tasks_v1 WHERE run_id=$1 AND testcase_id=$2"
)

func (t *Tx) RetrieveRunTask(runID, testCaseID ulid.ULID) (out *models.RunTask, err error) {
	span, spanEnd := t.Span("retrieveRunTask", concatAttrs(teltrace.UlidAttrs("run.id", runID), teltrace.UlidAttrs("testcase.id", testCaseID))...)
	defer func() { spanEnd("retrieved run task", err) }()

	if runID.IsZero() || testCaseID.IsZero() {
		return nil, errors.ErrMissingID
	}

	out = &models.RunTask{}
	if err = out.Scan(t.QueryRow(retrieveRunTaskSQL, runID, testCaseID)); err != nil {
		return nil, dbe(err)
	}
	attrs := concatAttrs(teltrace.UlidAttrs("run.id", out.RunID), teltrace.UlidAttrs("testcase.id", out.TestCaseID))
	if out.GenerationID.Valid {
		attrs = concatAttrs(attrs, teltrace.UlidAttrs("generation.id", out.GenerationID.ULID))
	}
	span.SetAttributes(attrs...)
	return out, nil
}

const (
	lookupRunTaskSQL = "SELECT run_id, testcase_id, generation_id, status, error, created, modified FROM experiment_run_tasks_v1 WHERE generation_id=$1"
)

func (t *Tx) LookupRunTask(generationID ulid.ULID) (out *models.RunTask, err error) {
	span, spanEnd := t.Span("lookupRunTask", teltrace.UlidAttrs("generation.id", generationID)...)
	defer func() { spanEnd("looked up run task", err) }()

	if generationID.IsZero() {
		return nil, errors.ErrMissingID
	}

	out = &models.RunTask{}
	if err = out.Scan(t.QueryRow(lookupRunTaskSQL, generationID)); err != nil {
		return nil, dbe(err)
	}
	attrs := concatAttrs(teltrace.UlidAttrs("run.id", out.RunID), teltrace.UlidAttrs("testcase.id", out.TestCaseID))
	if out.GenerationID.Valid {
		attrs = concatAttrs(attrs, teltrace.UlidAttrs("generation.id", out.GenerationID.ULID))
	}
	span.SetAttributes(attrs...)
	return out, nil
}

const (
	updateRunTaskSQL = "UPDATE experiment_run_tasks_v1 SET generation_id=$1, status=$2, error=$3, modified=$4 WHERE run_id=$5 AND testcase_id=$6"
)

func (t *Tx) UpdateRunTask(in *models.RunTask) (err error) {
	span, spanEnd := t.Span("updateRunTask", concatAttrs(teltrace.UlidAttrs("run.id", in.RunID), teltrace.UlidAttrs("testcase.id", in.TestCaseID))...)
	defer func() { spanEnd("updated run task", err) }()

	if in.RunID.IsZero() || in.TestCaseID.IsZero() {
		return errors.ErrMissingID
	}

	if _, err = in.Prepare(); err != nil {
		return err
	}
	span.SetAttributes(enumStringAttr("run_task.status", in.Status))

	var result sql.Result
	if result, err = t.Exec(updateRunTaskSQL, in.UpdateParams()...); err != nil {
		return dbe(err)
	}

	if nRows, _ := result.RowsAffected(); nRows == 0 {
		return errors.ErrNotFound
	}

	return nil
}

const (
	deleteRunTaskSQL = "DELETE FROM experiment_run_tasks_v1 WHERE run_id=$1 AND testcase_id=$2"
)

func (t *Tx) DeleteRunTask(runID, testCaseID ulid.ULID) (err error) {
	_, spanEnd := t.Span("deleteRunTask", concatAttrs(teltrace.UlidAttrs("run.id", runID), teltrace.UlidAttrs("testcase.id", testCaseID))...)
	defer func() { spanEnd("deleted run task", err) }()

	if runID.IsZero() || testCaseID.IsZero() {
		return errors.ErrMissingID
	}

	var result sql.Result
	if result, err = t.Exec(deleteRunTaskSQL, runID, testCaseID); err != nil {
		return dbe(err)
	}

	if nRows, _ := result.RowsAffected(); nRows == 0 {
		return errors.ErrNotFound
	}

	return nil
}

//===========================================================================
// Runs Store Methods
//===========================================================================

func (s *Store) ListRuns(ctx context.Context, experimentID ulid.ULID, page *models.ULIDCursor) (out *models.RunPage, err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, ReadOpts); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.ListRuns(experimentID, page); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}

	return out, nil
}

func (s *Store) CreateRun(ctx context.Context, in *models.Run) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.CreateRun(in); err != nil {
		return err
	}

	return tx.Commit()
}

func (s *Store) RetrieveRun(ctx context.Context, runID ulid.ULID) (out *models.Run, err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, ReadOpts); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.RetrieveRun(runID); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Store) UpdateRun(ctx context.Context, in *models.Run) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.UpdateRun(in); err != nil {
		return err
	}

	return tx.Commit()
}

func (s *Store) DeleteRun(ctx context.Context, runID ulid.ULID) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.DeleteRun(runID); err != nil {
		return err
	}

	return tx.Commit()
}

//===========================================================================
// Run Tasks Store Methods
//===========================================================================

func (s *Store) ListRunTasks(ctx context.Context, runID ulid.ULID) (out []*models.RunTask, err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, ReadOpts); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.ListRunTasks(runID); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}

	return out, nil
}

func (s *Store) CreateRunTask(ctx context.Context, in *models.RunTask) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.CreateRunTask(in); err != nil {
		return err
	}

	return tx.Commit()
}

func (s *Store) RetrieveRunTask(ctx context.Context, runID, testCaseID ulid.ULID) (out *models.RunTask, err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, ReadOpts); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.RetrieveRunTask(runID, testCaseID); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Store) LookupRunTask(ctx context.Context, generationID ulid.ULID) (out *models.RunTask, err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, ReadOpts); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.LookupRunTask(generationID); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Store) UpdateRunTask(ctx context.Context, in *models.RunTask) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.UpdateRunTask(in); err != nil {
		return err
	}

	return tx.Commit()
}

func (s *Store) DeleteRunTask(ctx context.Context, runID, testCaseID ulid.ULID) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.DeleteRunTask(runID, testCaseID); err != nil {
		return err
	}

	return tx.Commit()
}
