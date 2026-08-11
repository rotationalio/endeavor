package store

// Implements store and transaction operations for the Task model.

import (
	"context"
	"database/sql"
	"fmt"

	"go.rtnl.ai/endeavor/pkg/store/crud"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

const (
	taskTable     = "tasks"
	taskExistsSQL = "SELECT id FROM tasks WHERE %s = :%s"

	taskInfoSQL = `SELECT
    (SELECT COUNT(*) FROM task_versions WHERE task_id=:task_id) AS version_count,
    (SELECT COUNT(*) FROM experiments WHERE task_id=:task_id) AS experiments_count,
    (SELECT COUNT(*) FROM task_test_cases WHERE task_id=:task_id) AS testcase_count,
    (SELECT COUNT(*) FROM metrics WHERE task_id=:task_id) AS metrics_count
	`

	verifyTaskStateSQL = `SELECT
	(SELECT COUNT(*) FROM experiments WHERE task_id = :task_id) AS experiment_count,
	(SELECT COUNT(*) FROM task_test_cases WHERE task_id = :task_id) AS testcase_count,
	(SELECT COUNT(*) FROM metrics WHERE task_id = :task_id) AS metric_count,
	status
	FROM tasks WHERE id = :task_id`

	taskDeployedSQL = `SELECT EXISTS (
		SELECT 1
		FROM task_versions tv
		JOIN deployed_tasks dt ON dt.task_version_id = tv.id
		WHERE tv.task_id = :task_id AND NOT dt.is_deprecated
	)`

	updateTaskStatusSQL = "UPDATE tasks SET status = :status, modified = :modified WHERE id = :id"

	nextExperimentNameSQL = `SELECT t.id, t.name, COUNT(e.id) AS experiment_count
		FROM tasks t
	LEFT JOIN experiments e ON t.id=e.task_id
	WHERE t.%s=:%s
	GROUP BY t.id`

	listTaskVersionIDsSQL = `SELECT id FROM task_versions WHERE task_id = :task_id`
)

//===========================================================================
// Txn Methods
//===========================================================================

func (tx *Txn) ListTasks(filter filter.ListFilter) (tidal.Cursor[*models.Task], error) {
	if b, ok := tx.Tx.(TaskStore); ok {
		return b.ListTasks(filter)
	}
	return crud.Tasks.List(tx.Tx, filter)
}

func (tx *Txn) MaterializeTasks(filter filter.ListFilter) (out []*models.Task, err error) {
	var cursor tidal.Cursor[*models.Task]
	if cursor, err = tx.ListTasks(filter); err != nil {
		return nil, err
	}
	defer cursor.CloseRows()
	return cursor.List()
}

func (tx *Txn) CreateTask(task *models.Task) (sql.Result, error) {
	if b, ok := tx.Tx.(TaskStore); ok {
		return b.CreateTask(task)
	}
	var err error
	if task.Slug, err = tx.uniqueSlug(task.Name, task.Slug, taskTable, task.ID); err != nil {
		return nil, err
	}
	return crud.Tasks.Create(tx.Tx, task)
}

// TaskExists checks whether a task exists and returns its ULID.
// ulidOrSlug must be a [ulid.ULID] or non-empty slug string.
func (tx *Txn) TaskExists(ulidOrSlug any) (uid ulid.ULID, err error) {
	arg, err := argumentFromID(ulidOrSlug)
	if err != nil {
		return ulid.Zero, err
	}
	if b, ok := tx.Tx.(TaskStore); ok {
		return b.TaskExists(arg)
	}
	if err = tx.QueryRow(fmt.Sprintf(taskExistsSQL, arg.Name, arg.Name), arg).Scan(&uid); err != nil {
		return ulid.Zero, err
	}
	return uid, nil
}

// IsTaskDeployed reports whether a task has an active deployment.
func (tx *Txn) IsTaskDeployed(taskID ulid.ULID) (deployed bool, err error) {
	if taskID.IsZero() {
		return false, errors.ErrMissingID
	}
	err = tx.QueryRow(taskDeployedSQL, sql.Named("task_id", taskID)).Scan(&deployed)
	return deployed, err
}

// UpdateTaskStatus updates a task's lifecycle status.
func (tx *Txn) UpdateTaskStatus(taskID ulid.ULID, status enum.TaskState) error {
	if taskID.IsZero() {
		return errors.ErrMissingID
	}
	_, err := tx.Exec(updateTaskStatusSQL,
		sql.Named("status", status),
		sql.Named("modified", fields.TimeNow()),
		sql.Named("id", taskID),
	)
	return err
}

// RetrieveTask returns a task by ULID or slug.
// ulidOrSlug must be a [ulid.ULID] or non-empty slug string.
func (tx *Txn) RetrieveTask(ulidOrSlug any) (task *models.Task, err error) {
	arg, err := argumentFromID(ulidOrSlug)
	if err != nil {
		return nil, err
	}
	if b, ok := tx.Tx.(TaskStore); ok {
		return b.RetrieveTask(arg)
	}

	// Retrieve the task first
	if task, err = crud.Tasks.Retrieve(tx.Tx, arg); err != nil {
		return nil, err
	}

	// Retrieve the task info
	task.Info = &models.TaskInfo{}
	if err = task.Info.Scan(tx.QueryRow(taskInfoSQL, sql.Named("task_id", task.ID))); err != nil {
		return nil, err
	}

	// Retrieve the task usage
	if task.UsageID.Valid {
		if task.Usage, err = tx.RetrieveUsage(task.UsageID.ULID); err != nil {
			return nil, err
		}
	}

	return task, nil
}

func (tx *Txn) UpdateTask(task *models.Task) error {
	if b, ok := tx.Tx.(TaskStore); ok {
		return b.UpdateTask(task)
	}
	var err error
	if task.Slug, err = tx.uniqueSlug(task.Name, task.Slug, taskTable, task.ID); err != nil {
		return err
	}
	return crud.Tasks.Update(tx.Tx, task)
}

// DeleteTask deletes a task by ULID or slug.
// ulidOrSlug must be a [ulid.ULID] or non-empty slug string.
func (tx *Txn) DeleteTask(ulidOrSlug any) (sql.Result, error) {
	arg, err := argumentFromID(ulidOrSlug)
	if err != nil {
		return nil, err
	}
	if b, ok := tx.Tx.(TaskStore); ok {
		return b.DeleteTask(arg)
	}
	return crud.Tasks.Delete(tx.Tx, arg)
}

// VerifyAndUpdateTaskState checks the counts of experiments, test cases, and metrics
// and updates the task state accordingly.
//   - If the task has no experiments, test cases, or metrics, it remains in draft.
//   - If the task has at least one experiment, test case, and metric, it is promoted to experimenting.
//   - If the task is deployed, it returns to draft or experimenting based on its
//     related rows after its last deployment is removed.
func (tx *Txn) VerifyAndUpdateTaskState(taskID ulid.ULID) error {
	if b, ok := tx.Tx.(TaskStore); ok {
		return b.VerifyAndUpdateTaskState(taskID)
	}

	if taskID.IsZero() {
		return errors.ErrMissingID
	}

	var (
		experimentCount,
		testcaseCount,
		metricCount int64
		current enum.TaskState
	)
	if err := tx.QueryRow(verifyTaskStateSQL, sql.Named("task_id", taskID)).Scan(
		&experimentCount, &testcaseCount, &metricCount, &current,
	); err != nil {
		return err
	}

	next := current
	hasAll := experimentCount > 0 && testcaseCount > 0 && metricCount > 0
	switch current {
	case enum.TaskStateDraft:
		if hasAll {
			next = enum.TaskStateExperimenting
		}
	case enum.TaskStateExperimenting:
		if !hasAll {
			next = enum.TaskStateDraft
		}
	case enum.TaskStateDeployed:
		if hasAll {
			next = enum.TaskStateExperimenting
		} else {
			next = enum.TaskStateDraft
		}
	default:
		return nil
	}

	if current == next {
		return nil
	}

	_, err := tx.Exec(updateTaskStatusSQL,
		sql.Named("status", next),
		sql.Named("modified", fields.TimeNow()),
		sql.Named("id", taskID),
	)
	return err
}

func (tx *Txn) NextExperimentName(ulidOrSlug any) (_ string, err error) {
	var arg sql.NamedArg
	if arg, err = argumentFromID(ulidOrSlug); err != nil {
		return "", err
	}

	if b, ok := tx.Tx.(TaskStore); ok {
		return b.NextExperimentName(arg)
	}

	var (
		id             ulid.ULID
		name           string
		numExperiments int64
	)

	query := fmt.Sprintf(nextExperimentNameSQL, arg.Name, arg.Name)
	if err = tx.QueryRow(query, arg).Scan(&id, &name, &numExperiments); err != nil {
		return "", err
	}

	return fmt.Sprintf("%s Experiment %d", name, numExperiments+1), nil
}

func (tx *Txn) CreateCompassAgentTasks(tasks []*models.Task) (created []*models.Task, err error) {
	created = make([]*models.Task, 0, len(tasks))
	for _, task := range tasks {
		if task == nil {
			continue
		}

		if _, err = tx.CreateTask(task); err != nil {
			return nil, err
		}

		// Create metrics for the task
		for _, metric := range task.Metrics {
			metric.TaskID = task.ID
			if _, err = tx.CreateMetric(metric); err != nil {
				return nil, err
			}
		}

		created = append(created, task)
	}
	return created, nil
}

// Helper function query all of the IDs of the task versions for a task.
func (tx *Txn) listTaskVersionIDs(taskID ulid.ULID) (out []ulid.ULID, err error) {
	var rows *sql.Rows
	if rows, err = tx.Query(listTaskVersionIDsSQL, sql.Named("task_id", taskID)); err != nil {
		return nil, err
	}
	defer rows.Close()

	out = make([]ulid.ULID, 0)
	for rows.Next() {
		var id ulid.ULID
		if err = rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}

	return out, nil
}

//===========================================================================
// Store Methods
//===========================================================================

func (s *Store) ListTasks(ctx context.Context, filter filter.ListFilter) (out []*models.Task, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		var cursor tidal.Cursor[*models.Task]
		if cursor, terr = tx.ListTasks(filter); terr != nil {
			return terr
		}
		defer cursor.CloseRows()
		out, terr = cursor.List()
		return terr
	})
	return out, err
}

func (s *Store) CreateTask(ctx context.Context, task *models.Task) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.CreateTask(task)
		return err
	})
}

// TaskExists checks whether a task exists and returns its ULID.
// ulidOrSlug must be a [ulid.ULID] or non-empty slug string.
func (s *Store) TaskExists(ctx context.Context, ulidOrSlug any) (uid ulid.ULID, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		uid, terr = tx.TaskExists(ulidOrSlug)
		return terr
	})
	return uid, err
}

// RetrieveTask returns a task by ULID or slug.
// ulidOrSlug must be a [ulid.ULID] or non-empty slug string.
func (s *Store) RetrieveTask(ctx context.Context, ulidOrSlug any) (task *models.Task, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		task, terr = tx.RetrieveTask(ulidOrSlug)
		return terr
	})
	return task, err
}

func (s *Store) UpdateTask(ctx context.Context, task *models.Task) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		return tx.UpdateTask(task)
	})
}

// DeleteTask deletes a task by ULID or slug.
// ulidOrSlug must be a [ulid.ULID] or non-empty slug string.
func (s *Store) DeleteTask(ctx context.Context, ulidOrSlug any) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.DeleteTask(ulidOrSlug)
		return err
	})
}

func (s *Store) NextExperimentName(ctx context.Context, ulidOrSlug any) (name string, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		name, terr = tx.NextExperimentName(ulidOrSlug)
		return terr
	})
	return name, err
}

func (s *Store) CreateCompassAgentTasks(ctx context.Context, tasks []*models.Task) (created []*models.Task, err error) {
	err = s.WithTx(ctx, nil, func(tx *Txn) (terr error) {
		created, terr = tx.CreateCompassAgentTasks(tasks)
		return terr
	})
	return created, err
}
