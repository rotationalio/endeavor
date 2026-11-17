package store

// Implements store and transaction operations for the Model model.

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

const (
	deleteOrphanModelsSQL   = `DELETE FROM models WHERE provider_id IS NULL AND NOT EXISTS (SELECT 1 FROM experiments WHERE experiments.model_id = models.id)`
	restrictOrphanModelsSQL = `UPDATE models SET restricted = TRUE WHERE provider_id IS NULL AND EXISTS (SELECT 1 FROM experiments WHERE experiments.model_id = models.id)`
	modelExistsByNameSQL    = `SELECT id FROM models WHERE name = :name AND restricted = FALSE`
)

// CleanupOrphanModels deletes unreferenced orphan models and restricts models
// that are retained because experiments use them.
func (tx *Txn) CleanupOrphanModels() error {
	if _, err := tx.Exec(deleteOrphanModelsSQL); err != nil {
		return err
	}
	_, err := tx.Exec(restrictOrphanModelsSQL)
	return err
}

// Returns the ULID of an available model with the given name. Filters by
// providerID if it is non-nil and non-zero. Does not return restricted models.
func (tx *Txn) ModelExistsByName(name string, providerID *ulid.ULID) (id ulid.ULID, err error) {
	if b, ok := tx.Tx.(ModelStore); ok {
		return b.ModelExistsByName(name, providerID)
	}

	query := modelExistsByNameSQL
	args := []sql.NamedArg{sql.Named("name", name)}

	if providerID != nil && !providerID.IsZero() {
		query += ` AND provider_id = :provider_id`
		args = append(args, sql.Named("provider_id", *providerID))
	}

	if err = tx.QueryRow(query, args...).Scan(&id); err != nil {
		return ulid.Zero, err
	}
	return id, nil
}

func (tx *Txn) ListModels(filter *filter.Filter) (tidal.Cursor[*models.Model], error) {
	if b, ok := tx.Tx.(ModelStore); ok {
		return b.ListModels(filter)
	}
	return crud.Models.List(tx.Tx, filter.Prefix("m"))
}

func (tx *Txn) CreateModel(model *models.Model) (sql.Result, error) {
	if b, ok := tx.Tx.(ModelStore); ok {
		return b.CreateModel(model)
	}
	return crud.Models.Create(tx.Tx, model)
}

// RetrieveModel retrieves a model by its ULID.
func (tx *Txn) RetrieveModel(ulidOrSlug any) (model *models.Model, err error) {
	var arg sql.NamedArg
	if arg, err = argumentFromID(ulidOrSlug); err != nil {
		return nil, err
	}

	if b, ok := tx.Tx.(ModelStore); ok {
		return b.RetrieveModel(arg)
	}

	// Retrieve the model and its associations
	// NOTE: cannot use crud.Models.Retrieve because of the LEFT JOIN on provider that
	// requires a table alias to disambiguate the models ID column in the WHERE clause.
	model = &models.Model{}
	query := crud.Models.Queries.Retrieve + arg.Name + "=:" + arg.Name
	if err = model.Scan(tidal.Retrieve, tx.QueryRow(query, arg)); err != nil {
		return nil, err
	}

	// Retrieve the provider that hosts this model
	if model.ProviderID.Valid {
		if model.Provider, err = tx.RetrieveProvider(model.ProviderID.ULID); err != nil {
			return nil, err
		}
	}

	// Retrieve the license that governs use of this model
	if model.LicenseID.Valid {
		if model.License, err = tx.RetrieveLicense(model.LicenseID.ULID); err != nil {
			return nil, err
		}
	}

	// Retrieve the usage information for the model
	if model.UsageID.Valid {
		if model.Usage, err = tx.RetrieveUsage(model.UsageID.ULID); err != nil {
			return nil, err
		}
	}

	// Retrieve the model governance policies that restrict this model
	var restrictions tidal.Cursor[*models.ModelGovernancePolicy]
	if restrictions, err = tx.ListModelRestrictions(model.ID); err != nil {
		return nil, err
	}
	defer restrictions.CloseRows()

	if model.RestrictedBy, err = restrictions.List(); err != nil {
		return nil, err
	}

	return model, nil
}

func (tx *Txn) UpdateModel(model *models.Model) error {
	if b, ok := tx.Tx.(ModelStore); ok {
		return b.UpdateModel(model)
	}
	return crud.Models.Update(tx.Tx, model)
}

func (tx *Txn) DeleteModel(ulidOrSlug any) (_ sql.Result, err error) {
	var arg sql.NamedArg
	if arg, err = argumentFromID(ulidOrSlug); err != nil {
		return nil, err
	}

	if b, ok := tx.Tx.(ModelStore); ok {
		return b.DeleteModel(arg)
	}
	return crud.Models.Delete(tx.Tx, arg)
}

//===========================================================================
// Store Methods
//===========================================================================

// Returns the ULID of an available model with the given name. Filters by
// providerID if it is non-nil and non-zero. Does not return restricted models.
func (s *Store) ModelExistsByName(ctx context.Context, name string, providerID *ulid.ULID) (id ulid.ULID, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		id, terr = tx.ModelExistsByName(name, providerID)
		return terr
	})
	return id, err
}

// TODO: have the ListModels method return a tidal.Page[*models.Model] so that
// we can close the transaction and do a complete read of the tidal page. For
// now, we just return the list of models.
func (s *Store) ListModels(ctx context.Context, filter *filter.Filter) (out []*models.Model, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		var cursor tidal.Cursor[*models.Model]
		if cursor, terr = tx.ListModels(filter); terr != nil {
			return terr
		}
		defer cursor.CloseRows()
		out, terr = cursor.List()
		return terr
	})
	return out, err
}

func (s *Store) CreateModel(ctx context.Context, model *models.Model) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.CreateModel(model)
		return err
	})
}

// RetrieveModel retrieves a model by its ULID.
func (s *Store) RetrieveModel(ctx context.Context, ulidOrSlug any) (model *models.Model, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		model, terr = tx.RetrieveModel(ulidOrSlug)
		return terr
	})
	return model, err
}

func (s *Store) UpdateModel(ctx context.Context, model *models.Model) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		return tx.UpdateModel(model)
	})
}

func (s *Store) DeleteModel(ctx context.Context, ulidOrSlug any) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.DeleteModel(ulidOrSlug)
		return err
	})
}
