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
var taskEnvironments = NewComposite[*models.TaskEnvironment]("task_environments", "task_version_id", "environment_id")

//===========================================================================
// Environment
//===========================================================================

// --- Txn Methods ---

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

// --- Store Methods ---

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

//===========================================================================
// TaskEnvironment
//===========================================================================

// --- Txn Methods ---

func (tx *Txn) ListTaskEnvironments(filter filter.ListFilter) (tidal.Cursor[*models.TaskEnvironment], error) {
	if b, ok := tx.Tx.(TaskEnvironmentStore); ok {
		return b.ListTaskEnvironments(filter)
	}
	return taskEnvironments.List(tx.Tx, filter)
}

func (tx *Txn) CreateTaskEnvironment(row *models.TaskEnvironment) (sql.Result, error) {
	if b, ok := tx.Tx.(TaskEnvironmentStore); ok {
		return b.CreateTaskEnvironment(row)
	}
	return taskEnvironments.Create(tx.Tx, row)
}

func (tx *Txn) RetrieveTaskEnvironment(taskVersionID, environmentID ulid.ULID) (*models.TaskEnvironment, error) {
	if b, ok := tx.Tx.(TaskEnvironmentStore); ok {
		return b.RetrieveTaskEnvironment(taskVersionID, environmentID)
	}
	return taskEnvironments.Retrieve(tx.Tx, sql.Named("task_version_id", taskVersionID), sql.Named("environment_id", environmentID))
}

func (tx *Txn) UpdateTaskEnvironment(row *models.TaskEnvironment) error {
	if b, ok := tx.Tx.(TaskEnvironmentStore); ok {
		return b.UpdateTaskEnvironment(row)
	}
	return taskEnvironments.Update(tx.Tx, row)
}

func (tx *Txn) DeleteTaskEnvironment(taskVersionID, environmentID ulid.ULID) (sql.Result, error) {
	if b, ok := tx.Tx.(TaskEnvironmentStore); ok {
		return b.DeleteTaskEnvironment(taskVersionID, environmentID)
	}
	return taskEnvironments.Delete(tx.Tx, sql.Named("task_version_id", taskVersionID), sql.Named("environment_id", environmentID))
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
