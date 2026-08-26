package store

// Implements store and transaction operations for the Environment model.

import (
	"context"
	"database/sql"
	"fmt"

	endeavorerrors "go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/server/endpoints"
	"go.rtnl.ai/endeavor/pkg/store/crud"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/tidal/model"
	"go.rtnl.ai/tidal/store"
	"go.rtnl.ai/ulid"
)

const (
	environmentTable     = "environments"
	countEnvironmentsSQL = "SELECT COUNT(id) FROM environments"
	countDefaultEnvsSQL  = "SELECT COUNT(id) FROM environments WHERE is_default = TRUE"
	environmentExistsSQL = "SELECT id FROM environments WHERE %s = :%s"
	clearDefaultEnvSQL   = "UPDATE environments SET is_default = FALSE, modified = :modified WHERE is_default = TRUE"
	promoteDefaultEnvSQL = "UPDATE environments SET is_default = TRUE, modified = :modified WHERE "
)

//===========================================================================
// Environment
//===========================================================================

// --- Txn Methods ---

// EnsureEnvironment ensures that the store has an environment and exactly one
// persisted default. An empty store receives the historical production environment;
// legacy stores without a default promote production or their sole environment.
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
			IsDefault:   true,
			Description: sql.NullString{String: "Live environment to integrate agents and tasks with end user systems and data.", Valid: true},
			Version:     sql.NullString{String: "1.0.0", Valid: true},
		}

		if _, err = tx.CreateEnvironment(environment); err != nil {
			return err
		}
		return nil
	}

	var defaultCount int64
	if err = tx.QueryRow(countDefaultEnvsSQL).Scan(&defaultCount); err != nil {
		return err
	}
	switch defaultCount {
	case 0:
		// Preserve the historical production environment as the default when
		// upgrading a database that predates the persisted default flag.
		var environment *models.Environment
		if environment, err = tx.RetrieveEnvironment("production"); err == nil {
			return tx.SetDefaultEnvironment(environment.ID)
		}

		// If production was intentionally renamed or removed, a sole remaining
		// environment is still an unambiguous default.
		if count == 1 {
			var environments []*models.Environment
			if environments, err = tx.MaterializeEnvironments(filter.OrderBy("created")); err != nil {
				return err
			}
			if len(environments) == 1 {
				return tx.SetDefaultEnvironment(environments[0].ID)
			}
		}
		return endeavorerrors.ErrNoDefaultEnvironment
	case 1:
		return nil
	default:
		return endeavorerrors.ErrMultipleDefaultEnvironments
	}
}

// Returns a filtered cursor to the environments.
func (tx *Txn) ListEnvironments(filter filter.ListFilter) (_ tidal.Cursor[*models.Environment], err error) {
	if b, ok := tx.Tx.(EnvironmentStore); ok {
		return b.ListEnvironments(filter)
	}
	return crud.Environments.List(tx.Tx, filter)
}

var listModelEnvironmentsSQL = fmt.Sprintf(
	`SELECT %s FROM environments e JOIN releases r ON r.environment_id = e.id JOIN experiments exp ON exp.id = r.experiment_id WHERE exp.model_id = :model_id GROUP BY e.id ORDER BY e.created`,
	store.FieldList("e", crud.Environments.Fields(model.List)))

func (tx *Txn) ListModelEnvironments(modelID ulid.ULID) (_ tidal.Cursor[*models.Environment], err error) {
	if b, ok := tx.Tx.(EnvironmentStore); ok {
		return b.ListModelEnvironments(modelID)
	}

	var rows *sql.Rows
	if rows, err = tx.Query(listModelEnvironmentsSQL, sql.Named("model_id", modelID)); err != nil {
		return nil, err
	}

	return store.Rows[*models.Environment](tx.Tx, rows), nil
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

	if environment.Slug, err = tx.uniqueSlug(environment.Name, environment.Slug, environmentTable, environment.ID); err != nil {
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

func (tx *Txn) SetDefaultEnvironment(ulidOrSlug any) error {
	if b, ok := tx.Tx.(EnvironmentStore); ok {
		arg, err := argumentFromID(ulidOrSlug)
		if err != nil {
			return err
		}
		return b.SetDefaultEnvironment(arg)
	}

	arg, err := argumentFromID(ulidOrSlug)
	if err != nil {
		return err
	}
	if _, err = tx.RetrieveEnvironment(ulidOrSlug); err != nil {
		return err
	}
	if _, err = tx.Exec(clearDefaultEnvSQL, sql.Named("modified", fields.TimeNow())); err != nil {
		return err
	}

	query := promoteDefaultEnvSQL + arg.Name + "=:" + arg.Name
	result, err := tx.Exec(query, sql.Named("modified", fields.TimeNow()), arg)
	if err != nil {
		return err
	}
	if nRows, _ := result.RowsAffected(); nRows == 0 {
		return endeavorerrors.TidalErrNotFound
	}
	return nil
}

func (tx *Txn) RetrieveDefaultEnvironment() (*models.Environment, error) {
	if b, ok := tx.Tx.(EnvironmentStore); ok {
		return b.RetrieveDefaultEnvironment()
	}

	cursor, err := tx.ListEnvironments(filter.Where("is_default", filter.Eq, true))
	if err != nil {
		return nil, err
	}
	defer cursor.CloseRows()

	environments, err := cursor.List()
	if err != nil {
		return nil, err
	}
	switch len(environments) {
	case 0:
		return nil, endeavorerrors.ErrNoDefaultEnvironment
	case 1:
		return environments[0], nil
	default:
		return nil, endeavorerrors.ErrMultipleDefaultEnvironments
	}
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

	if environment.Slug, err = tx.uniqueSlug(environment.Name, environment.Slug, environmentTable, environment.ID); err != nil {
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
func (s *Store) EnsureEnvironment() (err error) {
	var defaultEnvironment *models.Environment
	if err = s.WithTx(context.Background(), nil, func(tx *Txn) (terr error) {
		if terr = tx.EnsureEnvironment(); terr != nil {
			return terr
		}
		defaultEnvironment, terr = tx.RetrieveDefaultEnvironment()
		return terr
	}); err != nil {
		return err
	}

	endpoints.SetDefaultHorizonEnv(defaultEnvironment.Slug)
	return nil
}

func (s *Store) SetDefaultEnvironment(ctx context.Context, ulidOrSlug any) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		return tx.SetDefaultEnvironment(ulidOrSlug)
	})
}

func (s *Store) RetrieveDefaultEnvironment(ctx context.Context) (environment *models.Environment, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		environment, terr = tx.RetrieveDefaultEnvironment()
		return terr
	})
	return environment, err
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

func (s *Store) ListModelEnvironments(ctx context.Context, modelID ulid.ULID) (environments []*models.Environment, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		var cursor tidal.Cursor[*models.Environment]
		if cursor, terr = tx.ListModelEnvironments(modelID); terr != nil {
			return terr
		}
		defer cursor.CloseRows()
		environments, terr = cursor.List()
		return terr
	})
	return environments, err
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
