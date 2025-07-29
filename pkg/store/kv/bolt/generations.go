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

func createGeneration(tx *bolt.Tx, generation *models.Generation) (err error) {
	// Marshal the generation to bytes
	var data []byte
	if data, err = json.Marshal(generation); err != nil {
		return err
	}

	// Store the generation in the bucket
	var bucket *bolt.Bucket
	if bucket = tx.Bucket([]byte(namespace.Generations)); bucket == nil {
		return dberr.ErrNotFound
	}

	return bucket.Put(generation.ID[:], data)
}

func (s *Store) CreateGeneration(ctx context.Context, generation *models.Generation) (err error) {
	var tx *Transaction
	if tx, err = s.BeginTx(true); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.CreateGeneration(ctx, generation); err != nil {
		return err
	}

	return tx.Commit()
}

func getGeneration(tx *bolt.Tx, id ulid.ULID) (out *models.Generation, err error) {
	out = &models.Generation{}

	var bucket *bolt.Bucket
	if bucket = tx.Bucket([]byte(namespace.Generations)); bucket == nil {
		return nil, dberr.ErrNotFound
	}

	// Fetch the generation by ID
	var data []byte
	if data = bucket.Get(id[:]); data == nil {
		return nil, dberr.ErrNotFound
	}

	// Unmarshal the generation data
	if err = json.Unmarshal(data, out); err != nil {
		return nil, err
	}

	return out, nil
}

func (s *Store) GetGeneration(ctx context.Context, id ulid.ULID) (out *models.Generation, err error) {
	var tx *Transaction
	if tx, err = s.BeginTx(false); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.GetGeneration(ctx, id); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}

	return out, nil
}

func updateGeneration(tx *bolt.Tx, generation *models.Generation) (err error) {
	// Marshal the generation to bytes
	var data []byte
	if data, err = json.Marshal(generation); err != nil {
		return err
	}

	// Store the generation in the bucket
	var bucket *bolt.Bucket
	if bucket = tx.Bucket([]byte(namespace.Generations)); bucket == nil {
		return dberr.ErrNotFound
	}

	return bucket.Put(generation.ID[:], data)
}

func (s *Store) UpdateGeneration(ctx context.Context, generation *models.Generation) (err error) {
	var tx *Transaction
	if tx, err = s.BeginTx(true); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.UpdateGeneration(ctx, generation); err != nil {
		return err
	}

	if err = tx.Commit(); err != nil {
		return err
	}
	return nil
}

func deleteGeneration(tx *bolt.Tx, id ulid.ULID) (err error) {
	var bucket *bolt.Bucket
	if bucket = tx.Bucket([]byte(namespace.Generations)); bucket == nil {
		return dberr.ErrNotFound
	}

	// Delete the generation by ID
	if err = bucket.Delete(id[:]); err != nil {
		return err
	}

	return nil
}

func (s *Store) DeleteGeneration(ctx context.Context, id ulid.ULID) (err error) {
	var tx *Transaction
	if tx, err = s.BeginTx(true); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.DeleteGeneration(ctx, id); err != nil {
		return err
	}

	if err = tx.Commit(); err != nil {
		return err
	}
	return nil
}

func listGenerations(tx *bolt.Tx, experimentID, runID ulid.ULID, page *models.ULIDCursor) (out *models.GenerationPage, err error) {
	var bucket *bolt.Bucket
	if bucket = tx.Bucket([]byte(namespace.Generations)); bucket == nil {
		return nil, dberr.ErrNotFound
	}

	// Create a cursor to iterate through the generations
	cursor := NewPageCursor(bucket, page)
	generations := make([]*models.Generation, 0)
	numObjects := uint32(0)
	for cursor.Next() {
		generation := &models.Generation{}
		if err = json.Unmarshal(cursor.Value(), generation); err != nil {
			return nil, err
		}

		if !experimentID.IsZero() && experimentID.Compare(generation.ExperimentID) != 0 {
			continue
		}

		if !runID.IsZero() && runID.Compare(generation.RunID) != 0 {
			continue
		}

		numObjects++
		if page != nil && numObjects <= page.PageSize() {
			continue
		}

		generations = append(generations, generation)
	}

	out = &models.GenerationPage{
		Generations: generations,
	}
	if page != nil {
		if len(out.Generations) > 0 {
			out.Page = models.NewPage(page, out.Generations[0].ID, out.Generations[len(out.Generations)-1].ID, numObjects)
		} else {
			out.Page = models.NewPage(page, ulid.Null, ulid.Null, numObjects)
		}
	}

	return out, nil
}

func (s *Store) ListGenerations(ctx context.Context, experimentID ulid.ULID, page *models.ULIDCursor) (out *models.GenerationPage, err error) {
	var tx *Transaction
	if tx, err = s.BeginTx(false); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.ListGenerations(ctx, experimentID, page); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return out, nil
}
