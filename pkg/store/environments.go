package store

// Implements store and transaction operations for the Environment model.

import (
	"context"
	"database/sql"
	"fmt"

	"go.rtnl.ai/endeavor/pkg/store/crud"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

const (
	countEnvironmentsSQL = "SELECT COUNT(id) FROM environments"
	environmentExistsSQL = "SELECT id FROM environments WHERE %s = :%s"
)

//===========================================================================
// Environment
//===========================================================================

// --- Txn Methods ---

// EnsureEnvironment checks to make sure that at least one environment, the production
// environment exists in the database. If it does not, then it is created. This check
// is as follows: count the number of environments, if the count is zero, then create
// the default production environment. Users can still delete or edit the production
// environment, so long as there exists at least one environment, the database is not
// modified. If users delete all of their environments, this method will recreate the
// production environment.
func (tx *Txn) EnsureEnvironment() (err error) {
	if b, ok := tx.Tx.(EnvironmentStore); ok {
		return b.EnsureEnvironment()
	}

	var count int64
	if err = tx.QueryRow(countEnvironmentsSQL).Scan(&count); err != nil {
		return err
	}

	if count == 0 {
		// Create the default production environment.
		environment := &models.Environment{
			Name:        "Production",
			Slug:        "production",
			Description: sql.NullString{String: "Live environment to integrate agents and tasks with end user systems and data.", Valid: true},
			Version:     sql.NullString{String: "1.0.0", Valid: true},
		}

		if _, err = tx.CreateEnvironment(environment); err != nil {
			return err
		}
	}

	return nil
}

// Returns a filtered cursor to the environments.
func (tx *Txn) ListEnvironments(filter filter.ListFilter) (_ tidal.Cursor[*models.Environment], err error) {
	if b, ok := tx.Tx.(EnvironmentStore); ok {
		return b.ListEnvironments(filter)
	}
	return crud.Environments.List(tx.Tx, filter)
}

// Helper function to materialize the environments into a list.
// NOTE: this is a helper function so is not part of the CompleteStore interface.
func (tx *Txn) MaterializeEnvironments(filter filter.ListFilter) (out []*models.Environment, err error) {
	var cursor tidal.Cursor[*models.Environment]
	if cursor, err = tx.ListEnvironments(filter); err != nil {
		return nil, err
	}
	defer cursor.CloseRows()
	return cursor.List()
}

func (tx *Txn) CreateEnvironment(environment *models.Environment) (_ sql.Result, err error) {
	if b, ok := tx.Tx.(EnvironmentStore); ok {
		return b.CreateEnvironment(environment)
	}

	if environment.Slug, err = tx.uniqueSlug(environment.Name, environment.Slug, "environments"); err != nil {
		return nil, err
	}

	return crud.Environments.Create(tx.Tx, environment)
}

func (tx *Txn) EnvironmentExists(ulidOrSlug any) (uid ulid.ULID, err error) {
	var arg sql.NamedArg
	if arg, err = argumentFromID(ulidOrSlug); err != nil {
		return ulid.Zero, err
	}

	if b, ok := tx.Tx.(EnvironmentStore); ok {
		return b.EnvironmentExists(arg)
	}

	if err = tx.QueryRow(fmt.Sprintf(environmentExistsSQL, arg.Name, arg.Name), arg).Scan(&uid); err != nil {
		return ulid.Zero, err
	}
	return uid, nil
}

func (tx *Txn) RetrieveEnvironment(ulidOrSlug any) (_ *models.Environment, err error) {
	var arg sql.NamedArg
	if arg, err = argumentFromID(ulidOrSlug); err != nil {
		return nil, err
	}

	if b, ok := tx.Tx.(EnvironmentStore); ok {
		return b.RetrieveEnvironment(arg)
	}

	return crud.Environments.Retrieve(tx.Tx, arg)
}

func (tx *Txn) UpdateEnvironment(environment *models.Environment) (err error) {
	if b, ok := tx.Tx.(EnvironmentStore); ok {
		return b.UpdateEnvironment(environment)
	}

	if environment.Slug, err = tx.uniqueSlug(environment.Name, environment.Slug, "environments"); err != nil {
		return err
	}
	return crud.Environments.Update(tx.Tx, environment)
}

func (tx *Txn) DeleteEnvironment(ulidOrSlug any) (res sql.Result, err error) {
	var arg sql.NamedArg
	if arg, err = argumentFromID(ulidOrSlug); err != nil {
		return nil, err
	}

	if b, ok := tx.Tx.(EnvironmentStore); ok {
		res, err = b.DeleteEnvironment(arg)
	} else {
		res, err = crud.Environments.Delete(tx.Tx, arg)
	}
	if err != nil {
		return nil, err
	}

	// Ensure we always have one environment
	if err = tx.EnsureEnvironment(); err != nil {
		return nil, err
	}
	return res, nil
}

// --- Store Methods ---

// EnsureEnvironment ensures that at least one environment exists in the store.
func (s *Store) EnsureEnvironment() error {
	return s.WithTx(context.Background(), nil, func(tx *Txn) error {
		return tx.EnsureEnvironment()
	})
}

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

func (s *Store) RetrieveEnvironment(ctx context.Context, ulidOrSlug any) (environment *models.Environment, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		environment, terr = tx.RetrieveEnvironment(ulidOrSlug)
		return terr
	})
	return environment, err
}

func (s *Store) UpdateEnvironment(ctx context.Context, environment *models.Environment) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		return tx.UpdateEnvironment(environment)
	})
}

func (s *Store) DeleteEnvironment(ctx context.Context, ulidOrSlug any) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.DeleteEnvironment(ulidOrSlug)
		return err
	})
}

//===========================================================================
// TaskEnvironment
//===========================================================================

// --- Txn Methods ---

func (tx *Txn) ListTaskEnvironments(filter filter.ListFilter) (tidal.Cursor[*models.TaskEnvironment], error) {
	if b, ok := tx.Tx.(TaskEnvironmentStore); ok {
		return b.ListTaskEnvironments(filter)
	}
	return crud.TaskEnvironments.List(tx.Tx, filter)
}

func (tx *Txn) CreateTaskEnvironment(row *models.TaskEnvironment) (sql.Result, error) {
	if b, ok := tx.Tx.(TaskEnvironmentStore); ok {
		return b.CreateTaskEnvironment(row)
	}
	return crud.TaskEnvironments.Create(tx.Tx, row)
}

func (tx *Txn) RetrieveTaskEnvironment(taskVersionID, environmentID ulid.ULID) (*models.TaskEnvironment, error) {
	if b, ok := tx.Tx.(TaskEnvironmentStore); ok {
		return b.RetrieveTaskEnvironment(taskVersionID, environmentID)
	}
	return crud.TaskEnvironments.Retrieve(tx.Tx, sql.Named("task_version_id", taskVersionID), sql.Named("environment_id", environmentID))
}

func (tx *Txn) UpdateTaskEnvironment(row *models.TaskEnvironment) error {
	if b, ok := tx.Tx.(TaskEnvironmentStore); ok {
		return b.UpdateTaskEnvironment(row)
	}
	return crud.TaskEnvironments.Update(tx.Tx, row)
}

func (tx *Txn) DeleteTaskEnvironment(taskVersionID, environmentID ulid.ULID) (sql.Result, error) {
	if b, ok := tx.Tx.(TaskEnvironmentStore); ok {
		return b.DeleteTaskEnvironment(taskVersionID, environmentID)
	}
	return crud.TaskEnvironments.Delete(tx.Tx, sql.Named("task_version_id", taskVersionID), sql.Named("environment_id", environmentID))
}

// --- Store Methods ---

func (s *Store) ListTaskEnvironments(ctx context.Context, filter filter.ListFilter) (out []*models.TaskEnvironment, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		var cursor tidal.Cursor[*models.TaskEnvironment]
		if cursor, terr = tx.ListTaskEnvironments(filter); terr != nil {
			return terr
		}
		defer cursor.CloseRows()
		out, terr = cursor.List()
		return terr
	})
	return out, err
}

func (s *Store) CreateTaskEnvironment(ctx context.Context, row *models.TaskEnvironment) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.CreateTaskEnvironment(row)
		return err
	})
}

func (s *Store) RetrieveTaskEnvironment(ctx context.Context, taskVersionID, environmentID ulid.ULID) (row *models.TaskEnvironment, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		row, terr = tx.RetrieveTaskEnvironment(taskVersionID, environmentID)
		return terr
	})
	return row, err
}

func (s *Store) UpdateTaskEnvironment(ctx context.Context, row *models.TaskEnvironment) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		return tx.UpdateTaskEnvironment(row)
	})
}

func (s *Store) DeleteTaskEnvironment(ctx context.Context, taskVersionID, environmentID ulid.ULID) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.DeleteTaskEnvironment(taskVersionID, environmentID)
		return err
	})
}
