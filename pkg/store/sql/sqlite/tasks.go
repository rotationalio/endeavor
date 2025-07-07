package sqlite

import (
	"context"
	"database/sql"

	dberr "github.com/rotationalio/endeavor/pkg/store/errors"
	"github.com/rotationalio/endeavor/pkg/store/models"
	"github.com/rotationalio/endeavor/pkg/store/sql/txn"
	"go.rtnl.ai/ulid"
)

const listTasksSQL = `
SELECT t.id, t.experiment_id, t.name, t.description, t.type, t.created, t.modified, count(distinct p.id) as num_prompt_templates, count(distinct m.id) as num_metrics
FROM tasks t
LEFT JOIN prompt_templates p ON t.id = p.task_id
LEFT JOIN metrics m ON t.id = m.task_id
WHERE t.experiment_id = :experiment_id
GROUP BY t.id
ORDER BY t.created DESC
`

func listTasks(tx *sql.Tx, experimentID ulid.ULID) (tasks []*models.Task, err error) {
	var rows *sql.Rows
	if rows, err = tx.Query(listTasksSQL, sql.Named("experiment_id", experimentID)); err != nil {
		return nil, dbe(err)
	}
	defer rows.Close()

	tasks = make([]*models.Task, 0)
	for rows.Next() {
		task := &models.Task{}
		if err = task.ScanWithCount(rows); err != nil {
			return nil, dbe(err)
		}
		tasks = append(tasks, task)
	}

	return tasks, nil
}

func (s *Store) ListTasks(ctx context.Context, experimentID ulid.ULID) (out []*models.Task, err error) {
	var tx txn.Txn
	if tx, err = s.BeginTx(ctx, &sql.TxOptions{ReadOnly: true}); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.ListTasks(ctx, experimentID); err != nil {
		return nil, err
	}

	tx.Commit()
	return out, nil
}

const createTaskSQL = `
INSERT INTO tasks (id, experiment_id, name, description, type, created, modified)
VALUES (:id, :experiment_id, :name, :description, :type, :created, :modified)
`

func createTask(tx *sql.Tx, task *models.Task) (err error) {
	if _, err = tx.Exec(createTaskSQL, task.Params()...); err != nil {
		return dbe(err)
	}
	return nil
}

func (s *Store) CreateTask(ctx context.Context, task *models.Task) (err error) {
	var tx txn.Txn
	if tx, err = s.BeginTx(ctx, nil); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.CreateTask(ctx, task); err != nil {
		return err
	}

	return tx.Commit()
}

const getTaskSQL = `
SELECT *
FROM tasks
WHERE id = :id
`

func getTask(tx *sql.Tx, id ulid.ULID) (task *models.Task, err error) {
	task = &models.Task{}
	if err = task.Scan(tx.QueryRow(getTaskSQL, sql.Named("id", id))); err != nil {
		return nil, dbe(err)
	}
	return task, nil
}

func (s *Store) GetTask(ctx context.Context, id ulid.ULID) (out *models.Task, err error) {
	var tx txn.Txn
	if tx, err = s.BeginTx(ctx, &sql.TxOptions{ReadOnly: true}); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.GetTask(ctx, id); err != nil {
		return nil, err
	}

	tx.Commit()
	return out, nil
}

const updateTaskSQL = `
UPDATE tasks
SET name = :name, description = :description, type = :type, modified = :modified
WHERE id = :id
`

func updateTask(tx *sql.Tx, task *models.Task) (err error) {
	var result sql.Result
	if result, err = tx.Exec(updateTaskSQL, task.Params()...); err != nil {
		return dbe(err)
	}

	if rows, _ := result.RowsAffected(); rows == 0 {
		return dberr.ErrNotFound
	}

	return nil
}

func (s *Store) UpdateTask(ctx context.Context, task *models.Task) (err error) {
	var tx txn.Txn
	if tx, err = s.BeginTx(ctx, nil); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.UpdateTask(ctx, task); err != nil {
		return err
	}

	tx.Commit()
	return nil
}

const deleteTaskSQL = `
DELETE FROM tasks
WHERE id = :id
`

func deleteTask(tx *sql.Tx, id ulid.ULID) (err error) {
	var result sql.Result
	if result, err = tx.Exec(deleteTaskSQL, sql.Named("id", id)); err != nil {
		return dbe(err)
	}

	if rows, _ := result.RowsAffected(); rows == 0 {
		return dberr.ErrNotFound
	}

	return nil
}

func (s *Store) DeleteTask(ctx context.Context, id ulid.ULID) (err error) {
	var tx txn.Txn
	if tx, err = s.BeginTx(ctx, nil); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.DeleteTask(ctx, id); err != nil {
		return err
	}

	tx.Commit()
	return nil
}
