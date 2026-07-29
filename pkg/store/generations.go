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

// Lists generations associated with the task (e.g. any task version)
// TODO: this would be more performant with one query where the IN filter is embedded in
// the query with a subselect. However, to use the CRUD model the way it is now, we're
// doing two queries, first for the IDs and then for the generations.
func (tx *Txn) ListGenerationsForTask(taskIDorSlug any, filter *filter.Filter) (_ tidal.Cursor[*models.Generation], err error) {
	var arg sql.NamedArg
	if arg, err = argumentFromID(taskIDorSlug); err != nil {
		return nil, err
	}

	if b, ok := tx.Tx.(GenerationStore); ok {
		return b.ListGenerationsForTask(arg, filter)
	}

	// Get the task ID from the argument.
	var taskID ulid.ULID
	if taskID, err = tx.TaskExists(arg); err != nil {
		return nil, err
	}

	// Execute a query to get the task version IDs for the task.
	var taskVersionIDs []ulid.ULID
	if taskVersionIDs, err = tx.listTaskVersionIDs(taskID); err != nil {
		return nil, err
	}

	filter = filter.And("task_version_id", tidal.In, taskVersionIDs)
	return crud.Generations.List(tx.Tx, filter)
}

func (tx *Txn) CreateGeneration(generation *models.Generation) (sql.Result, error) {
	if b, ok := tx.Tx.(GenerationStore); ok {
		return b.CreateGeneration(generation)
	}
	return crud.Generations.Create(tx.Tx, generation)
}

func (tx *Txn) RetrieveGeneration(id ulid.ULID) (*models.Generation, error) {
	if b, ok := tx.Tx.(GenerationStore); ok {
		return b.RetrieveGeneration(id)
	}
	return crud.Generations.Retrieve(tx.Tx, sql.Named("id", id))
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

func (s *Store) ListGenerationsForTask(ctx context.Context, taskID any, filter *filter.Filter) (out []*models.Generation, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		var cursor tidal.Cursor[*models.Generation]
		if cursor, terr = tx.ListGenerationsForTask(taskID, filter); terr != nil {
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
