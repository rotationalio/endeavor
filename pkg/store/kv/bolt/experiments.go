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

func createExperiment(tx *bolt.Tx, experiment *models.Experiment) (err error) {
	// Marshal the experiment to bytes
	var data []byte
	if data, err = json.Marshal(experiment); err != nil {
		return err
	}

	// Store the experiment in the bucket
	var bucket *bolt.Bucket
	if bucket = tx.Bucket([]byte(namespace.Experiments)); bucket == nil {
		return dberr.ErrNotFound
	}

	return bucket.Put(experiment.ID[:], data)
}

func (s *Store) CreateExperiment(ctx context.Context, experiment *models.Experiment) (err error) {
	var tx *Transaction
	if tx, err = s.BeginTx(true); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.CreateExperiment(ctx, experiment); err != nil {
		return err
	}

	return tx.Commit()
}

func getExperiment(tx *bolt.Tx, id ulid.ULID) (out *models.Experiment, err error) {
	out = &models.Experiment{}

	var bucket *bolt.Bucket
	if bucket = tx.Bucket([]byte(namespace.Experiments)); bucket == nil {
		return nil, dberr.ErrNotFound
	}

	// Fetch the experiment by ID
	var data []byte
	if data = bucket.Get(id[:]); data == nil {
		return nil, dberr.ErrNotFound
	}

	// Unmarshal the experiment data
	if err = json.Unmarshal(data, out); err != nil {
		return nil, err
	}

	return out, nil
}

func (s *Store) GetExperiment(ctx context.Context, id ulid.ULID) (out *models.Experiment, err error) {
	var tx *Transaction
	if tx, err = s.BeginTx(false); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.GetExperiment(ctx, id); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}

	return out, nil
}

func listExperiments(tx *bolt.Tx, taskID ulid.ULID, page *models.ULIDCursor) (out *models.ExperimentPage, err error) {
	var bucket *bolt.Bucket
	if bucket = tx.Bucket([]byte(namespace.Experiments)); bucket == nil {
		return nil, dberr.ErrNotFound
	}

	// Create a cursor for the experiments bucket
	cursor := NewPageCursor(bucket, page)
	experiments := make([]*models.Experiment, 0)
	numObjects := uint32(0)
	for cursor.Next() {
		experiment := &models.Experiment{}
		if err = json.Unmarshal(cursor.Value(), experiment); err != nil {
			return nil, err
		}

		if experiment.TaskID.Compare(taskID) != 0 {
			continue
		}

		numObjects++
		if page != nil && numObjects <= page.PageSize() {
			continue
		}

		experiments = append(experiments, experiment)
	}

	out = &models.ExperimentPage{
		Experiments: experiments,
	}
	if cursor != nil {
		if len(out.Experiments) > 0 {
			out.Page = models.NewPage(page, out.Experiments[0].ID, out.Experiments[len(out.Experiments)-1].ID, numObjects)
		} else {
			out.Page = models.NewPage(page, ulid.Null, ulid.Null, numObjects)
		}
	}

	return out, nil
}

func (s *Store) ListExperiments(ctx context.Context, taskID ulid.ULID, page *models.ULIDCursor) (out *models.ExperimentPage, err error) {
	var tx *Transaction
	if tx, err = s.BeginTx(false); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.ListExperiments(ctx, taskID, page); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}

	return out, nil
}

func updateExperiment(tx *bolt.Tx, experiment *models.Experiment) (err error) {
	var bucket *bolt.Bucket
	if bucket = tx.Bucket([]byte(namespace.Experiments)); bucket == nil {
		return dberr.ErrNotFound
	}

	// Marshal the experiment to bytes
	var data []byte
	if data, err = json.Marshal(experiment); err != nil {
		return err
	}

	// Update the experiment in the bucket
	return bucket.Put(experiment.ID[:], data)
}

func (s *Store) UpdateExperiment(ctx context.Context, experiment *models.Experiment) (err error) {
	var tx *Transaction
	if tx, err = s.BeginTx(true); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = updateExperiment(tx.tx, experiment); err != nil {
		return err
	}

	return tx.Commit()
}

func deleteExperiment(tx *bolt.Tx, id ulid.ULID) (err error) {
	var bucket *bolt.Bucket
	if bucket = tx.Bucket([]byte(namespace.Experiments)); bucket == nil {
		return dberr.ErrNotFound
	}

	// Delete the experiment from the bucket
	return bucket.Delete(id[:])
}

func (s *Store) DeleteExperiment(ctx context.Context, id ulid.ULID) (err error) {
	var tx *Transaction
	if tx, err = s.BeginTx(true); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = deleteExperiment(tx.tx, id); err != nil {
		return err
	}

	return tx.Commit()
}
