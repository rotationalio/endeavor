package store

// Implements store and transaction operations for the Task model.

import (
	"context"
	"database/sql"
	"fmt"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

var tasks *tidal.CRUD[*models.Task] = tidal.New[*models.Task]("tasks")

//===========================================================================
// SQL Statements
//===========================================================================

const (
	taskExistsSQL = "SELECT id FROM tasks WHERE %s = :%s"

	verifyTaskStateSQL = `SELECT
	(SELECT COUNT(*) FROM experiments WHERE task_id = :task_id) AS experiment_count,
	(SELECT COUNT(*) FROM task_test_cases WHERE task_id = :task_id) AS testcase_count,
	(SELECT COUNT(*) FROM metrics WHERE task_id = :task_id) AS metric_count,
	status
	FROM tasks WHERE id = :task_id`

	updateTaskStatusSQL = "UPDATE tasks SET status = :status, modified = :modified WHERE id = :id"
)

//===========================================================================
// Txn Methods
//===========================================================================

func (tx *Txn) ListTasks(filter filter.ListFilter) (tidal.Cursor[*models.Task], error) {
	if b, ok := tx.Tx.(TaskStore); ok {
		return b.ListTasks(filter)
	}
	return tasks.List(tx.Tx, filter)
}

func (tx *Txn) CreateTask(task *models.Task) (sql.Result, error) {
	if b, ok := tx.Tx.(TaskStore); ok {
		return b.CreateTask(task)
	}
	var err error
	if task.Slug, err = tx.uniqueSlug(task.Name, task.Slug, "tasks"); err != nil {
		return nil, err
	}
	return tasks.Create(tx.Tx, task)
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

// RetrieveTask returns a task by ULID or slug.
// ulidOrSlug must be a [ulid.ULID] or non-empty slug string.
func (tx *Txn) RetrieveTask(ulidOrSlug any) (*models.Task, error) {
	arg, err := argumentFromID(ulidOrSlug)
	if err != nil {
		return nil, err
	}
	if b, ok := tx.Tx.(TaskStore); ok {
		return b.RetrieveTask(arg)
	}
	return tasks.Retrieve(tx.Tx, arg)
}

func (tx *Txn) UpdateTask(task *models.Task) error {
	if b, ok := tx.Tx.(TaskStore); ok {
		return b.UpdateTask(task)
	}
	var err error
	if task.Slug, err = tx.uniqueSlug(task.Name, task.Slug, "tasks"); err != nil {
		return err
	}
	return tasks.Update(tx.Tx, task)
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
	return tasks.Delete(tx.Tx, arg)
}

// VerifyAndUpdateTaskState checks the counts of experiments, test cases, and metrics
// and updates the task state accordingly.
// - If the task has no experiments, test cases, or metrics, it remains in draft.
// - If the task has at least one experiment, test case, and metric, it is promoted to experimenting.
// - If the task is in a state other than draft or experimenting, it remains in its current state.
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

// TODO: implement CreateCompassAgentTasks for Compass batch import.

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
