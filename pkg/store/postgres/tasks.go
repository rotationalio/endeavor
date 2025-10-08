package postgres

import (
	"context"
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// Task Transaction Methods
//===========================================================================

const (
	listTasksSQL = "SELECT id, agent_id, name, slug, description, input_type, output_type, created, modified FROM tasks WHERE agent_id=$1"
)

func (t *Tx) ListTasks(agentID ulid.ULID, page *models.ULIDCursor) (out *models.TaskPage, err error) {
	// TODO: handle pagination
	out = &models.TaskPage{
		Tasks: make([]*models.Task, 0),
	}

	var rows *sql.Rows
	if rows, err = t.Query(listTasksSQL, agentID); err != nil {
		return nil, dbe(err)
	}
	defer rows.Close()

	for rows.Next() {
		task := &models.Task{}
		if err = task.ScanSummary(rows); err != nil {
			return nil, dbe(err)
		}
		out.Tasks = append(out.Tasks, task)
	}

	if err = rows.Err(); err != nil {
		return nil, dbe(err)
	}
	return out, nil
}

const (
	createTaskSQL = "INSERT INTO tasks (id, agent_id, name, slug, description, input_type, output_type, created, modified) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)"
)

func (t *Tx) CreateTask(in *models.Task) (err error) {
	if !in.ID.IsZero() {
		return errors.ErrNoIDOnCreate
	}

	if _, err = in.Prepare(); err != nil {
		return err
	}

	if _, err = t.Exec(createTaskSQL, in.Params()...); err != nil {
		return dbe(err)
	}

	// Create any metrics or test cases associated with the task
	for _, metric := range in.Metrics() {
		metric.TaskID = in.ID
		if err = t.CreateMetric(metric); err != nil {
			return err
		}
	}

	for _, testcase := range in.TestCases() {
		testcase.TaskID = in.ID
		if err = t.CreateTestCase(testcase); err != nil {
			return err
		}
	}

	return nil
}

const (
	taskExistsByIDSQL   = "SELECT id FROM tasks WHERE id=$1"
	taskExistsBySlugSQL = "SELECT id FROM tasks WHERE slug=$1"
)

func (t *Tx) TaskExists(identifier any) (taskID ulid.ULID, err error) {
	var (
		stmt string
		arg  any
	)

	switch v := identifier.(type) {
	case ulid.ULID:
		if v.IsZero() {
			return taskID, errors.ErrMissingID
		}

		stmt = taskExistsByIDSQL
		arg = v
	case string:
		if v == "" {
			return taskID, errors.ErrMissingID
		}

		stmt = taskExistsBySlugSQL
		arg = v
	default:
		return taskID, errors.ErrInvalidIdentifier
	}

	if err = t.QueryRow(stmt, arg).Scan(&taskID); err != nil {
		return taskID, dbe(err)
	}

	return taskID, nil
}

const (
	retrieveTaskIDSQL = "SELECT id FROM tasks WHERE slug=$1"
	retrieveTaskSQL   = `WITH experiment_counts AS (
		SELECT task_id, COUNT(*) AS experiment_count
			FROM experiments
		WHERE task_id=$1
		GROUP BY task_id
	), testcase_counts AS (
		SELECT task_id, COUNT(*) AS testcase_count
			FROM testcases
		WHERE task_id=$1
		GROUP BY task_id
	), metric_counts AS (
		SELECT task_id, COUNT(*) AS metric_count
			FROM metrics
		WHERE task_id=$1
		GROUP BY task_id
	)
	SELECT t.id, t.agent_id, t.name, t.slug, t.description, t.input_type, t.output_type, t.created, t.modified, ec.experiment_count, tc.testcase_count, mc.metric_count
		FROM tasks t
	LEFT JOIN experiment_counts ec ON t.id = ec.task_id
	LEFT JOIN testcase_counts tc ON t.id = tc.task_id
	LEFT JOIN metric_counts mc ON t.id = mc.task_id
		WHERE t.id=$1`
)

func (t *Tx) RetrieveTask(identifier any) (out *models.Task, err error) {
	var taskID ulid.ULID
	switch v := identifier.(type) {
	case ulid.ULID:
		if v.IsZero() {
			return nil, errors.ErrMissingID
		}

		taskID = v
	case string:
		if v == "" {
			return nil, errors.ErrMissingID
		}

		if err = t.QueryRow(retrieveTaskIDSQL, v).Scan(&taskID); err != nil {
			return nil, dbe(err)
		}
	default:
		return nil, errors.ErrInvalidIdentifier
	}

	out = &models.Task{}
	if err = out.Scan(t.QueryRow(retrieveTaskSQL, taskID)); err != nil {
		return nil, dbe(err)
	}

	return out, nil
}

const (
	updateTaskSQL = "UPDATE tasks SET name=$1, slug=$2, description=$3, input_type=$4, output_type=$5, modified=$6 WHERE id=$7"
)

func (t *Tx) UpdateTask(in *models.Task) (err error) {
	if in.ID.IsZero() {
		return errors.ErrMissingID
	}

	if _, err = in.Prepare(); err != nil {
		return err
	}

	var result sql.Result
	if result, err = t.Exec(updateTaskSQL, in.UpdateParams()...); err != nil {
		return dbe(err)
	}

	if nRows, _ := result.RowsAffected(); nRows == 0 {
		return errors.ErrNotFound
	}

	return nil
}

const (
	deleteTaskSQL = "DELETE FROM tasks WHERE id=$1"
)

func (t *Tx) DeleteTask(taskID ulid.ULID) (err error) {
	if taskID.IsZero() {
		return errors.ErrMissingID
	}

	var result sql.Result
	if result, err = t.Exec(deleteTaskSQL, taskID); err != nil {
		return dbe(err)
	}

	if nRows, _ := result.RowsAffected(); nRows == 0 {
		return errors.ErrNotFound
	}

	return nil
}

//===========================================================================
// Task Store Methods
//===========================================================================

func (s *Store) ListTasks(ctx context.Context, agentID ulid.ULID, page *models.ULIDCursor) (out *models.TaskPage, err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, ReadOpts); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.ListTasks(agentID, page); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Store) CreateTask(ctx context.Context, in *models.Task) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.CreateTask(in); err != nil {
		return err
	}

	return tx.Commit()
}

func (s *Store) TaskExists(ctx context.Context, identifier any) (taskID ulid.ULID, err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, ReadOpts); err != nil {
		return ulid.ULID{}, err
	}
	defer tx.Rollback()

	if taskID, err = tx.TaskExists(identifier); err != nil {
		return ulid.ULID{}, err
	}

	if err = tx.Commit(); err != nil {
		return ulid.ULID{}, err
	}
	return taskID, nil
}

func (s *Store) RetrieveTask(ctx context.Context, identifier any) (out *models.Task, err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, ReadOpts); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.RetrieveTask(identifier); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Store) UpdateTask(ctx context.Context, in *models.Task) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.UpdateTask(in); err != nil {
		return err
	}

	return tx.Commit()
}

func (s *Store) DeleteTask(ctx context.Context, taskID ulid.ULID) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.DeleteTask(taskID); err != nil {
		return err
	}

	return tx.Commit()
}
