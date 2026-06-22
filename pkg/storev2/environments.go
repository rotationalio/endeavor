package store

// Implements store and transaction operations for the Environment model.

import (
	"context"
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

var environments *tidal.CRUD[*models.Environment] = tidal.New[*models.Environment]("environments")

//===========================================================================
// SQL Statements
//===========================================================================

// None defined yet.

//===========================================================================
// Txn Methods
//===========================================================================

func (tx *Txn) ListEnvironments(filter filter.ListFilter) (tidal.Cursor[*models.Environment], error) {
	if b, ok := tx.Tx.(EnvironmentStore); ok {
		return b.ListEnvironments(filter)
	}
	return environments.List(tx.Tx, filter)
}

func (tx *Txn) CreateEnvironment(environment *models.Environment) (sql.Result, error) {
	if b, ok := tx.Tx.(EnvironmentStore); ok {
		return b.CreateEnvironment(environment)
	}
	return environments.Create(tx.Tx, environment)
}

func (tx *Txn) RetrieveEnvironment(id ulid.ULID) (*models.Environment, error) {
	if b, ok := tx.Tx.(EnvironmentStore); ok {
		return b.RetrieveEnvironment(id)
	}
	return environments.Retrieve(tx.Tx, sql.Named("id", id))
}

func (tx *Txn) UpdateEnvironment(environment *models.Environment) error {
	if b, ok := tx.Tx.(EnvironmentStore); ok {
		return b.UpdateEnvironment(environment)
	}
	return environments.Update(tx.Tx, environment)
}

func (tx *Txn) DeleteEnvironment(id ulid.ULID) (sql.Result, error) {
	if b, ok := tx.Tx.(EnvironmentStore); ok {
		return b.DeleteEnvironment(id)
	}
	return environments.Delete(tx.Tx, sql.Named("id", id))
}

//===========================================================================
// Store Methods
//===========================================================================

// TODO: have the ListEnvironments method return a tidal.Page[*models.Environment] so that
// we can close the transaction and do a complete read of the tidal page. For
// now, we just return the list of environments.
func (s *Store) ListEnvironments(ctx context.Context, filter filter.ListFilter) (out []*models.Environment, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		var cursor tidal.Cursor[*models.Environment]
		if cursor, terr = tx.ListEnvironments(filter); terr != nil {
			return terr
		}
		defer cursor.CloseRows()
		out, terr = cursor.List()
		return terr
	})
	return out, err
}

func (s *Store) CreateEnvironment(ctx context.Context, environment *models.Environment) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.CreateEnvironment(environment)
		return err
	})
}

func (s *Store) RetrieveEnvironment(ctx context.Context, id ulid.ULID) (environment *models.Environment, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		environment, terr = tx.RetrieveEnvironment(id)
		return terr
	})
	return environment, err
}

func (s *Store) UpdateEnvironment(ctx context.Context, environment *models.Environment) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		return tx.UpdateEnvironment(environment)
	})
}

func (s *Store) DeleteEnvironment(ctx context.Context, id ulid.ULID) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.DeleteEnvironment(id)
		return err
	})
}
