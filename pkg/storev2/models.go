package store

// Implements store and transaction operations for the Model model.

import (
	"context"
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

var aiModels *tidal.CRUD[*models.Model] = tidal.New[*models.Model]("models")

//===========================================================================
// SQL Statements
//===========================================================================

// None defined yet.

//===========================================================================
// Txn Methods
//===========================================================================

func (tx *Txn) ListModels(filter filter.ListFilter) (tidal.Cursor[*models.Model], error) {
	if b, ok := tx.Tx.(ModelStore); ok {
		return b.ListModels(filter)
	}
	return aiModels.List(tx.Tx, filter)
}

func (tx *Txn) CreateModel(model *models.Model) (sql.Result, error) {
	if b, ok := tx.Tx.(ModelStore); ok {
		return b.CreateModel(model)
	}
	return aiModels.Create(tx.Tx, model)
}

// RetrieveModel retrieves a model by its ULID.
func (tx *Txn) RetrieveModel(id ulid.ULID) (model *models.Model, err error) {
	if b, ok := tx.Tx.(ModelStore); ok {
		return b.RetrieveModel(id)
	}

	// Retrieve the model and its associations
	if model, err = aiModels.Retrieve(tx.Tx, sql.Named("id", id)); err != nil {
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

	// Retrieve the model governance policies that restrict this model
	var restrictions tidal.Cursor[*models.ModelGovernancePolicy]
	if restrictions, err = tx.ListModelRestrictions(id); err != nil {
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
	return aiModels.Update(tx.Tx, model)
}

func (tx *Txn) DeleteModel(id ulid.ULID) (sql.Result, error) {
	if b, ok := tx.Tx.(ModelStore); ok {
		return b.DeleteModel(id)
	}
	return aiModels.Delete(tx.Tx, sql.Named("id", id))
}

//===========================================================================
// Store Methods
//===========================================================================

// TODO: have the ListModels method return a tidal.Page[*models.Model] so that
// we can close the transaction and do a complete read of the tidal page. For
// now, we just return the list of models.
func (s *Store) ListModels(ctx context.Context, filter filter.ListFilter) (out []*models.Model, err error) {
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
func (s *Store) RetrieveModel(ctx context.Context, id ulid.ULID) (model *models.Model, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		model, terr = tx.RetrieveModel(id)
		return terr
	})
	return model, err
}

func (s *Store) UpdateModel(ctx context.Context, model *models.Model) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		return tx.UpdateModel(model)
	})
}

func (s *Store) DeleteModel(ctx context.Context, id ulid.ULID) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.DeleteModel(id)
		return err
	})
}
