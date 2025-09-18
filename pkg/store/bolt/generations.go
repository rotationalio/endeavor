package bolt

import (
	"context"
	"encoding/json"
	"errors"

	bolt "go.etcd.io/bbolt"
	dberr "go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/namespace"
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
		if page != nil && numObjects >= page.PageSize()+1 {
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

//===========================================================================
// Generation Review Notes
//===========================================================================

func (t *Transaction) CreateGenerationComment(id ulid.ULID, comment *models.Comment) (err error) {
	return errors.New("not implemented")
}

func (s *Store) CreateGenerationComment(ctx context.Context, generationID ulid.ULID, comment *models.Comment) (err error) {
	var tx *Transaction
	if tx, err = s.BeginTx(true); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.CreateGenerationComment(generationID, comment); err != nil {
		return err
	}

	return tx.Commit()
}

func (t *Transaction) UpdateGenerationComment(id ulid.ULID, comment *models.Comment) (err error) {
	return errors.New("not implemented")
}

func (s *Store) UpdateGenerationComment(ctx context.Context, generationID ulid.ULID, comment *models.Comment) (err error) {
	var tx *Transaction
	if tx, err = s.BeginTx(true); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.UpdateGenerationComment(generationID, comment); err != nil {
		return err
	}

	return tx.Commit()
}

func (t *Transaction) DeleteGenerationComment(generationID, commentID ulid.ULID) (err error) {
	return errors.New("not implemented")
}

func (s *Store) DeleteGenerationComment(ctx context.Context, generationID, commentID ulid.ULID) (err error) {
	var tx *Transaction
	if tx, err = s.BeginTx(true); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.DeleteGenerationComment(generationID, commentID); err != nil {
		return err
	}

	return tx.Commit()
}
