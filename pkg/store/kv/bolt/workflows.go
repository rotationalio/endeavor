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

func createWorkflow(tx *bolt.Tx, in *models.Workflow) (err error) {
	// Marshal the workflow to bytes
	var data []byte
	if data, err = json.Marshal(in); err != nil {
		return err
	}

	// Store the workflow in the bucket
	var bucket *bolt.Bucket
	if bucket = tx.Bucket([]byte(namespace.Workflows)); bucket == nil {
		return dberr.ErrNotFound
	}

	return bucket.Put(in.ID[:], data)
}

func (s *Store) CreateWorkflow(ctx context.Context, in *models.Workflow) (err error) {
	var tx *Transaction
	if tx, err = s.BeginTx(true); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.CreateWorkflow(ctx, in); err != nil {
		return err
	}

	return tx.Commit()
}

func getWorkflow(tx *bolt.Tx, id ulid.ULID) (out *models.Workflow, err error) {
	out = &models.Workflow{}

	var bucket *bolt.Bucket
	if bucket = tx.Bucket([]byte(namespace.Workflows)); bucket == nil {
		return nil, dberr.ErrNotFound
	}

	// Fetch the workflow by ID
	var data []byte
	if data = bucket.Get(id[:]); data == nil {
		return nil, dberr.ErrNotFound
	}

	// Unmarshal the workflow data
	if err = json.Unmarshal(data, out); err != nil {
		return nil, err
	}

	return out, nil
}

func (s *Store) GetWorkflow(ctx context.Context, id ulid.ULID) (out *models.Workflow, err error) {
	var tx *Transaction
	if tx, err = s.BeginTx(false); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.GetWorkflow(ctx, id); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}

	return out, nil
}

func listWorkflows(tx *bolt.Tx, agentID ulid.ULID, page *models.ULIDCursor) (out *models.WorkflowPage, err error) {
	var bucket *bolt.Bucket
	if bucket = tx.Bucket([]byte(namespace.Workflows)); bucket == nil {
		return nil, dberr.ErrNotFound
	}

	// Create a cursor to iterate over the workflows
	cursor := NewPageCursor(bucket, page)
	workflows := make([]*models.Workflow, 0)
	numObjects := uint32(0)
	for cursor.Next() {
		workflow := &models.Workflow{}
		if err = json.Unmarshal(cursor.Value(), workflow); err != nil {
			return nil, err
		}

		if agentID.Compare(workflow.AgentID) != 0 {
			continue
		}

		numObjects++
		if page != nil && numObjects <= page.PageSize() {
			continue
		}

		workflows = append(workflows, workflow)
	}

	// Create a cursor for the next page
	out = &models.WorkflowPage{
		Workflows: workflows,
	}
	if page != nil {
		if len(workflows) > 0 {
			out.Page = models.NewPage(page, workflows[0].ID, workflows[len(workflows)-1].ID, numObjects)
		} else {
			out.Page = models.NewPage(page, ulid.Null, ulid.Null, numObjects)
		}
	}
	return out, nil
}

func (s *Store) ListWorkflows(ctx context.Context, id ulid.ULID, page *models.ULIDCursor) (out *models.WorkflowPage, err error) {
	var tx *Transaction
	if tx, err = s.BeginTx(false); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.ListWorkflows(ctx, id, page); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}

	return out, nil
}

func updateWorkflow(tx *bolt.Tx, in *models.Workflow) (err error) {
	// Marshal the workflow to bytes
	var data []byte
	if data, err = json.Marshal(in); err != nil {
		return err
	}

	// Store the workflow in the bucket
	var bucket *bolt.Bucket
	if bucket = tx.Bucket([]byte(namespace.Workflows)); bucket == nil {
		return dberr.ErrNotFound
	}

	return bucket.Put(in.ID[:], data)
}

func (s *Store) UpdateWorkflow(ctx context.Context, in *models.Workflow) (err error) {
	var tx *Transaction
	if tx, err = s.BeginTx(true); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.UpdateWorkflow(ctx, in); err != nil {
		return err
	}

	return tx.Commit()
}

func deleteWorkflow(tx *bolt.Tx, id ulid.ULID) (err error) {
	var bucket *bolt.Bucket
	if bucket = tx.Bucket([]byte(namespace.Workflows)); bucket == nil {
		return dberr.ErrNotFound
	}

	if err = bucket.Delete(id[:]); err != nil {
		return err
	}

	return nil
}

func (s *Store) DeleteWorkflow(ctx context.Context, id ulid.ULID) (err error) {
	var tx *Transaction
	if tx, err = s.BeginTx(true); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.DeleteWorkflow(ctx, id); err != nil {
		return err
	}

	return tx.Commit()
}
