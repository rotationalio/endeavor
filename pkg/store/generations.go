package store

// Implements store and transaction operations for the Generation model.

import (
	"context"
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/store/crud"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// Txn Methods
//===========================================================================

func (tx *Txn) ListGenerations(filter filter.ListFilter) (tidal.Cursor[*models.Generation], error) {
	if b, ok := tx.Tx.(GenerationStore); ok {
		return b.ListGenerations(filter)
	}
	return crud.Generations.List(tx.Tx, filter)
}

// Lists generations associated with a release.
func (tx *Txn) ListGenerationsForRelease(releaseID ulid.ULID, filter *filter.Filter) (tidal.Cursor[*models.Generation], error) {
	if b, ok := tx.Tx.(GenerationStore); ok {
		return b.ListGenerationsForRelease(releaseID, filter)
	}
	return crud.Generations.List(tx.Tx, filter.And("release_id", tidal.Eq, releaseID))
}

func (tx *Txn) CreateGeneration(generation *models.Generation) (sql.Result, error) {
	if b, ok := tx.Tx.(GenerationStore); ok {
		return b.CreateGeneration(generation)
	}
	return crud.Generations.Create(tx.Tx, generation)
}

// Helper to retrieve associated media for a generation.
func (tx *Txn) retrieveGenerationMedia(generationID ulid.ULID, isOutput bool) (out []*models.Media, err error) {
	var query *filter.Filter
	if isOutput {
		query = filter.New().Where("gm.is_output", filter.Eq, true)
	} else {
		query = filter.New().Where("gm.is_output", filter.Eq, false)
	}

	var cursor tidal.Cursor[*models.Media]
	if cursor, err = tx.ListMediaForGeneration(generationID, query); err != nil {
		return nil, err
	}
	defer cursor.CloseRows()

	for cursor.Next() {
		var media *models.Media
		if media, err = cursor.Model(); err != nil {
			return nil, err
		}
		out = append(out, media)
	}
	return out, nil
}

// RetrieveGenerationAttachments populates the input and output media associations
// on a generation without reloading the generation row or its examples.
func (tx *Txn) RetrieveGenerationAttachments(generation *models.Generation) (err error) {
	if generation == nil {
		return nil
	}
	if generation.InputAttachments, err = tx.retrieveGenerationMedia(generation.ID, false); err != nil {
		return err
	}
	generation.OutputAttachments, err = tx.retrieveGenerationMedia(generation.ID, true)
	return err
}

func (tx *Txn) RetrieveGeneration(id ulid.ULID) (generation *models.Generation, err error) {
	if b, ok := tx.Tx.(GenerationStore); ok {
		return b.RetrieveGeneration(id)
	}

	if generation, err = crud.Generations.Retrieve(tx.Tx, sql.Named("id", id)); err != nil {
		return nil, err
	}

	// Retrieve media attachments
	if err = tx.RetrieveGenerationAttachments(generation); err != nil {
		return nil, err
	}

	// Retrieve test cases that this generation is an example of
	var cursor tidal.Cursor[*models.TestCase]
	if cursor, err = tx.ListTestCases(filter.New().Where("golden_example", filter.Eq, generation.ID)); err != nil {
		return nil, err
	}
	defer cursor.CloseRows()

	for cursor.Next() {
		var testCase *models.TestCase
		if testCase, err = cursor.Model(); err != nil {
			return nil, err
		}
		generation.Examples = append(generation.Examples, testCase)
	}

	return generation, nil
}

func (tx *Txn) RetrievePrevNextGenerations(generation *models.Generation) (prev *models.Generation, next *models.Generation, err error) {
	var prevCursor, nextCursor tidal.Cursor[*models.Generation]

	if b, ok := tx.Tx.(GenerationStore); ok {
		return b.RetrievePrevNextGenerations(generation)
	}

	// Neighbors share the generation's parent: experiment reviews or release
	// (API/production) traffic. Generations are XOR-parented, so only one applies.
	parentCol, parentID, ok := generationParent(generation)
	if !ok {
		return nil, nil, nil
	}

	// Neighbors follow the default generation list order (-created / newer first):
	// Previous is the next-newer sibling, Next is the next-older sibling.
	prevFilter := filter.New().Where(parentCol, filter.Eq, parentID).And("id", filter.Gt, generation.ID).OrderBy("id").Limit(1)
	if prevCursor, err = tx.ListGenerations(prevFilter); err != nil {
		return nil, nil, err
	}

	if prevCursor.Next() {
		prev, err = prevCursor.Model()
		if err != nil {
			return nil, nil, err
		}
	}
	prevCursor.CloseRows()

	nextFilter := filter.New().Where(parentCol, filter.Eq, parentID).And("id", filter.Lt, generation.ID).OrderBy("-id").Limit(1)
	if nextCursor, err = tx.ListGenerations(nextFilter); err != nil {
		return nil, nil, err
	}
	defer nextCursor.CloseRows()

	if nextCursor.Next() {
		next, err = nextCursor.Model()
		if err != nil {
			return nil, nil, err
		}
	}
	return prev, next, nil
}

func generationParent(generation *models.Generation) (col string, id ulid.ULID, ok bool) {
	if generation.ExperimentID.Valid && !generation.ExperimentID.ULID.IsZero() {
		return "experiment_id", generation.ExperimentID.ULID, true
	}
	if generation.ReleaseID.Valid && !generation.ReleaseID.ULID.IsZero() {
		return "release_id", generation.ReleaseID.ULID, true
	}
	return "", ulid.ULID{}, false
}

func (tx *Txn) UpdateGeneration(generation *models.Generation) error {
	if b, ok := tx.Tx.(GenerationStore); ok {
		return b.UpdateGeneration(generation)
	}
	return crud.Generations.Update(tx.Tx, generation)
}

func (tx *Txn) DeleteGeneration(id ulid.ULID) (sql.Result, error) {
	if b, ok := tx.Tx.(GenerationStore); ok {
		return b.DeleteGeneration(id)
	}
	return crud.Generations.Delete(tx.Tx, sql.Named("id", id))
}

//===========================================================================
// Store Methods
//===========================================================================

func (s *Store) ListGenerations(ctx context.Context, filter filter.ListFilter) (out []*models.Generation, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		var cursor tidal.Cursor[*models.Generation]
		if cursor, terr = tx.ListGenerations(filter); terr != nil {
			return terr
		}
		defer cursor.CloseRows()
		out, terr = cursor.List()
		return terr
	})
	return out, err
}

func (s *Store) ListGenerationsForRelease(ctx context.Context, releaseID ulid.ULID, filter *filter.Filter) (out []*models.Generation, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		var cursor tidal.Cursor[*models.Generation]
		if cursor, terr = tx.ListGenerationsForRelease(releaseID, filter); terr != nil {
			return terr
		}
		defer cursor.CloseRows()
		out, terr = cursor.List()
		return terr
	})
	return out, err
}

func (s *Store) CreateGeneration(ctx context.Context, generation *models.Generation) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.CreateGeneration(generation)
		return err
	})
}

func (s *Store) RetrieveGeneration(ctx context.Context, id ulid.ULID) (generation *models.Generation, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		generation, terr = tx.RetrieveGeneration(id)
		return terr
	})
	return generation, err
}

func (s *Store) RetrievePrevNextGenerations(ctx context.Context, generation *models.Generation) (prev *models.Generation, next *models.Generation, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		prev, next, terr = tx.RetrievePrevNextGenerations(generation)
		return terr
	})
	return prev, next, err
}

func (s *Store) UpdateGeneration(ctx context.Context, generation *models.Generation) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		return tx.UpdateGeneration(generation)
	})
}

func (s *Store) DeleteGeneration(ctx context.Context, id ulid.ULID) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.DeleteGeneration(id)
		return err
	})
}
