package bolt

import (
	"context"
	"encoding/json"

	dberr "github.com/rotationalio/endeavor/pkg/store/errors"
	"github.com/rotationalio/endeavor/pkg/store/kv/namespace"
	"github.com/rotationalio/endeavor/pkg/store/models"
	bolt "go.etcd.io/bbolt"
	"go.rtnl.ai/ulid"
)

func listTasks(tx *bolt.Tx, workflowID ulid.ULID, page *models.ULIDCursor) (out *models.TaskPage, err error) {
	var bucket *bolt.Bucket
	if bucket = tx.Bucket([]byte(namespace.Tasks)); bucket == nil {
		return nil, dberr.ErrNotFound
	}

	// Create a cursor for the tasks bucket
	cursor := NewPageCursor(bucket, page)
	tasks := make([]*models.Task, 0)
	numObjects := uint32(0)
	for cursor.Next() {
		task := &models.Task{}
		if err = json.Unmarshal(cursor.Value(), task); err != nil {
			return nil, err
		}

		if workflowID.Compare(task.WorkflowID) != 0 {
			continue
		}

		numObjects++
		if page != nil && numObjects <= page.PageSize() {
			continue
		}

		tasks = append(tasks, task)
	}

	out = &models.TaskPage{
		Tasks: tasks,
	}
	if page != nil {
		if len(tasks) > 0 {
			out.Page = models.NewPage(page, tasks[0].ID, tasks[len(tasks)-1].ID, numObjects)
		} else {
			out.Page = models.NewPage(page, ulid.Null, ulid.Null, numObjects)
		}
	}
	return out, nil
}

func (s *Store) ListTasks(ctx context.Context, workflowID ulid.ULID, cursor *models.ULIDCursor) (out *models.TaskPage, err error) {
	var tx *Transaction
	if tx, err = s.BeginTx(false); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.ListTasks(ctx, workflowID, cursor); err != nil {
		return nil, err
	}

	return out, tx.Commit()
}

func createTask(tx *bolt.Tx, task *models.Task) (err error) {
	var bucket *bolt.Bucket
	if bucket = tx.Bucket([]byte(namespace.Tasks)); bucket == nil {
		return dberr.ErrNotFound
	}

	var data []byte
	if data, err = json.Marshal(task); err != nil {
		return err
	}

	return bucket.Put(task.ID[:], data)
}

func (s *Store) CreateTask(ctx context.Context, task *models.Task) (err error) {
	var tx *Transaction
	if tx, err = s.BeginTx(true); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = createTask(tx.tx, task); err != nil {
		return err
	}

	return tx.Commit()
}

func getTask(tx *bolt.Tx, id ulid.ULID) (out *models.Task, err error) {
	var bucket *bolt.Bucket
	if bucket = tx.Bucket([]byte(namespace.Tasks)); bucket == nil {
		return nil, dberr.ErrNotFound
	}

	var data []byte
	if data = bucket.Get(id[:]); data == nil {
		return nil, dberr.ErrNotFound
	}

	out = &models.Task{}
	if err = json.Unmarshal(data, out); err != nil {
		return nil, err
	}

	return out, nil
}

func (s *Store) GetTask(ctx context.Context, id ulid.ULID) (out *models.Task, err error) {
	var tx *Transaction
	if tx, err = s.BeginTx(false); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.GetTask(ctx, id); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}

	return out, nil
}

func updateTask(tx *bolt.Tx, task *models.Task) (err error) {
	var bucket *bolt.Bucket
	if bucket = tx.Bucket([]byte(namespace.Tasks)); bucket == nil {
		return dberr.ErrNotFound
	}

	var data []byte
	if data, err = json.Marshal(task); err != nil {
		return err
	}

	if err = bucket.Put(task.ID[:], data); err != nil {
		return err
	}

	return nil
}

func (s *Store) UpdateTask(ctx context.Context, task *models.Task) (err error) {
	var tx *Transaction
	if tx, err = s.BeginTx(true); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.UpdateTask(ctx, task); err != nil {
		return err
	}

	return tx.Commit()
}

func deleteTask(tx *bolt.Tx, id ulid.ULID) (err error) {
	var bucket *bolt.Bucket
	if bucket = tx.Bucket([]byte(namespace.Tasks)); bucket == nil {
		return dberr.ErrNotFound
	}

	if err = bucket.Delete(id[:]); err != nil {
		return err
	}

	return nil
}

func (s *Store) DeleteTask(ctx context.Context, id ulid.ULID) (err error) {
	var tx *Transaction
	if tx, err = s.BeginTx(true); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.DeleteTask(ctx, id); err != nil {
		return err
	}

	return tx.Commit()
}
