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

func createRun(tx *bolt.Tx, in *models.Run) (err error) {
	// Marshal the run to bytes
	var data []byte
	if data, err = json.Marshal(in); err != nil {
		return err
	}

	// Store the run in the bucket
	var bucket *bolt.Bucket
	if bucket = tx.Bucket([]byte(namespace.Runs)); bucket == nil {
		return dberr.ErrNotFound
	}

	return bucket.Put(in.ID[:], data)
}

func (s *Store) CreateRun(ctx context.Context, in *models.Run) (err error) {
	var tx *Transaction
	if tx, err = s.BeginTx(true); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.CreateRun(ctx, in); err != nil {
		return err
	}

	return tx.Commit()
}

func getRun(tx *bolt.Tx, id ulid.ULID) (out *models.Run, err error) {
	out = &models.Run{}

	var bucket *bolt.Bucket
	if bucket = tx.Bucket([]byte(namespace.Runs)); bucket == nil {
		return nil, dberr.ErrNotFound
	}

	// Fetch the run by ID
	var data []byte
	if data = bucket.Get(id[:]); data == nil {
		return nil, dberr.ErrNotFound
	}

	// Unmarshal the run data
	if err = json.Unmarshal(data, out); err != nil {
		return nil, err
	}

	return out, nil
}

func (s *Store) GetRun(ctx context.Context, id ulid.ULID) (out *models.Run, err error) {
	var tx *Transaction
	if tx, err = s.BeginTx(false); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.GetRun(ctx, id); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}

	return out, nil
}

func listRuns(tx *bolt.Tx, experimentID ulid.ULID, page *models.ULIDCursor) (out *models.RunPage, err error) {
	var bucket *bolt.Bucket
	if bucket = tx.Bucket([]byte(namespace.Runs)); bucket == nil {
		return nil, dberr.ErrNotFound
	}

	// Create a cursor for pagination
	cursor := NewPageCursor(bucket, page)
	runs := make([]*models.Run, 0)
	numObjects := uint32(0)
	for cursor.Next() {
		run := &models.Run{}
		if err = json.Unmarshal(cursor.Value(), run); err != nil {
			return nil, err
		}

		if experimentID.Compare(run.ExperimentID) != 0 {
			continue
		}

		numObjects++
		if page != nil && numObjects <= page.PageSize() {
			continue
		}

		runs = append(runs, run)
	}

	out = &models.RunPage{
		Runs: runs,
	}
	if page != nil {
		if len(out.Runs) > 0 {
			out.Page = models.NewPage(page, out.Runs[0].ID, out.Runs[len(out.Runs)-1].ID, numObjects)
		} else {
			out.Page = models.NewPage(page, ulid.Null, ulid.Null, numObjects)
		}
	}

	return out, nil
}

func (s *Store) ListRuns(ctx context.Context, experimentID ulid.ULID, cursor *models.ULIDCursor) (out *models.RunPage, err error) {
	var tx *Transaction
	if tx, err = s.BeginTx(false); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.ListRuns(ctx, experimentID, cursor); err != nil {
		return nil, err
	}

	return out, tx.Commit()
}

func updateRun(tx *bolt.Tx, in *models.Run) (err error) {
	// Marshal the run to bytes
	var data []byte
	if data, err = json.Marshal(in); err != nil {
		return err
	}

	// Store the run in the bucket
	var bucket *bolt.Bucket
	if bucket = tx.Bucket([]byte(namespace.Runs)); bucket == nil {
		return dberr.ErrNotFound
	}

	return bucket.Put(in.ID[:], data)
}

func (s *Store) UpdateRun(ctx context.Context, in *models.Run) (err error) {
	var tx *Transaction
	if tx, err = s.BeginTx(true); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.UpdateRun(ctx, in); err != nil {
		return err
	}

	return tx.Commit()
}

func deleteRun(tx *bolt.Tx, id ulid.ULID) (err error) {
	var bucket *bolt.Bucket
	if bucket = tx.Bucket([]byte(namespace.Runs)); bucket == nil {
		return dberr.ErrNotFound
	}

	// Delete the run by ID
	if err = bucket.Delete(id[:]); err != nil {
		return err
	}

	return nil
}

func (s *Store) DeleteRun(ctx context.Context, id ulid.ULID) (err error) {
	var tx *Transaction
	if tx, err = s.BeginTx(true); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.DeleteRun(ctx, id); err != nil {
		return err
	}

	return tx.Commit()
}
