package bolt

import (
	"context"
	"encoding/json"

	bolt "go.etcd.io/bbolt"
	dberr "go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/namespace"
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

	// Get the last run for the experiment to populate the current run field
	if len(out.RunIDs) > 0 {
		var run *models.Run
		if run, err = getRun(tx, out.RunIDs[0]); err != nil {
			return nil, err
		}
		out.SetRuns([]*models.Run{run})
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
		if page != nil && numObjects >= page.PageSize()+1 {
			break
		}
		experiments = append(experiments, experiment)
	}

	out = &models.ExperimentPage{
		Experiments: experiments,
	}
	if page != nil {
		if len(experiments) > 0 {
			out.Page = models.NewPage(page, experiments[0].ID, experiments[len(experiments)-1].ID, numObjects)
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

func putExperimentID(tx *bolt.Tx, in *models.Experiment) (err error) {
	var bucket *bolt.Bucket
	if bucket = tx.Bucket([]byte(namespace.ExperimentsIndex)); bucket == nil {
		return dberr.ErrNotFound
	}

	// Store the slug to ID mapping
	return bucket.Put([]byte(in.Slug), in.ID[:])
}

func deleteExperimentID(tx *bolt.Tx, slug string) (err error) {
	var bucket *bolt.Bucket
	if bucket = tx.Bucket([]byte(namespace.ExperimentsIndex)); bucket == nil {
		return dberr.ErrNotFound
	}

	// Delete the slug from the index
	return bucket.Delete([]byte(slug))
}

func getExperimentID(tx *bolt.Tx, slug string) (id ulid.ULID, err error) {
	var bucket *bolt.Bucket
	if bucket = tx.Bucket([]byte(namespace.ExperimentsIndex)); bucket == nil {
		return ulid.Null, dberr.ErrNotFound
	}

	var data []byte
	if data = bucket.Get([]byte(slug)); data == nil {
		return ulid.Null, dberr.ErrNotFound
	}

	return ulid.Parse(data)
}

func (s *Store) GetExperimentID(ctx context.Context, slug string) (id ulid.ULID, err error) {
	var tx *Transaction
	if tx, err = s.BeginTx(false); err != nil {
		return ulid.Null, err
	}
	defer tx.Rollback()

	if id, err = tx.GetExperimentID(ctx, slug); err != nil {
		return ulid.Null, err
	}

	return id, tx.Commit()
}
