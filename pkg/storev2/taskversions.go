package store

// Implements store and transaction operations for the TaskVersion model.

import (
	"context"
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

var taskVersions *tidal.CRUD[*models.TaskVersion] = tidal.New[*models.TaskVersion]("task_versions")

//===========================================================================
// Txn Methods
//===========================================================================

func (tx *Txn) ListTaskVersions(filter filter.ListFilter) (tidal.Cursor[*models.TaskVersion], error) {
	if b, ok := tx.Tx.(TaskVersionStore); ok {
		return b.ListTaskVersions(filter)
	}
	return taskVersions.List(tx.Tx, filter)
}

func (tx *Txn) CreateTaskVersion(version *models.TaskVersion) (sql.Result, error) {
	if b, ok := tx.Tx.(TaskVersionStore); ok {
		return b.CreateTaskVersion(version)
	}
	return taskVersions.Create(tx.Tx, version)
}

func (tx *Txn) RetrieveTaskVersion(id ulid.ULID) (*models.TaskVersion, error) {
	if b, ok := tx.Tx.(TaskVersionStore); ok {
		return b.RetrieveTaskVersion(id)
	}
	return taskVersions.Retrieve(tx.Tx, sql.Named("id", id))
}

func (tx *Txn) UpdateTaskVersion(version *models.TaskVersion) error {
	if b, ok := tx.Tx.(TaskVersionStore); ok {
		return b.UpdateTaskVersion(version)
	}
	return taskVersions.Update(tx.Tx, version)
}

func (tx *Txn) DeleteTaskVersion(id ulid.ULID) (sql.Result, error) {
	if b, ok := tx.Tx.(TaskVersionStore); ok {
		return b.DeleteTaskVersion(id)
	}
	return taskVersions.Delete(tx.Tx, sql.Named("id", id))
}

//===========================================================================
// Store Methods
//===========================================================================

func (s *Store) ListTaskVersions(ctx context.Context, filter filter.ListFilter) (out []*models.TaskVersion, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		var cursor tidal.Cursor[*models.TaskVersion]
		if cursor, terr = tx.ListTaskVersions(filter); terr != nil {
			return terr
		}
		defer cursor.CloseRows()
		out, terr = cursor.List()
		return terr
	})
	return out, err
}

func (s *Store) CreateTaskVersion(ctx context.Context, version *models.TaskVersion) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.CreateTaskVersion(version)
		return err
	})
}

func (s *Store) RetrieveTaskVersion(ctx context.Context, id ulid.ULID) (version *models.TaskVersion, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		version, terr = tx.RetrieveTaskVersion(id)
		return terr
	})
	return version, err
}

func (s *Store) UpdateTaskVersion(ctx context.Context, version *models.TaskVersion) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		return tx.UpdateTaskVersion(version)
	})
}

func (s *Store) DeleteTaskVersion(ctx context.Context, id ulid.ULID) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.DeleteTaskVersion(id)
		return err
	})
}
