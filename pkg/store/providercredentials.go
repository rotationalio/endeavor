package store

// Implements store and transaction operations for the ProviderCredential model.

import (
	"context"
	"database/sql"
	"time"

	"go.rtnl.ai/endeavor/pkg/store/crud"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/horizon/client/types"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// SQL Constants
//===========================================================================

const clearDefaultProviderCredentialSQL = "UPDATE provider_credentials SET is_default = FALSE WHERE provider_id = :provider_id AND is_default = TRUE"
const promoteDefaultProviderCredentialSQL = "UPDATE provider_credentials SET is_default = TRUE WHERE provider_id = :provider_id AND secret_id = :secret_id"
const updateProviderCredentialLastUsedSQL = "UPDATE provider_credentials SET last_used = :last_used, modified = :modified WHERE provider_id = :provider_id AND secret_id = :secret_id"
const updateProviderCredentialStatusSQL = "UPDATE provider_credentials SET status = :status, modified = :modified WHERE provider_id = :provider_id AND secret_id = :secret_id"

//===========================================================================
// Txn Methods
//===========================================================================

func (tx *Txn) ListProviderCredentials(filter filter.ListFilter) (tidal.Cursor[*models.ProviderCredential], error) {
	if b, ok := tx.Tx.(ProviderCredentialStore); ok {
		return b.ListProviderCredentials(filter)
	}
	return crud.ProviderCredentials.List(tx.Tx, filter)
}

func (tx *Txn) CreateProviderCredential(row *models.ProviderCredential) (sql.Result, error) {
	if b, ok := tx.Tx.(ProviderCredentialStore); ok {
		return b.CreateProviderCredential(row)
	}
	return crud.ProviderCredentials.Create(tx.Tx, row)
}

func (tx *Txn) RetrieveProviderCredential(providerID, secretID ulid.ULID) (*models.ProviderCredential, error) {
	if b, ok := tx.Tx.(ProviderCredentialStore); ok {
		return b.RetrieveProviderCredential(providerID, secretID)
	}
	return crud.ProviderCredentials.Retrieve(tx.Tx, sql.Named("provider_id", providerID), sql.Named("secret_id", secretID))
}

func (tx *Txn) UpdateProviderCredential(row *models.ProviderCredential) error {
	if b, ok := tx.Tx.(ProviderCredentialStore); ok {
		return b.UpdateProviderCredential(row)
	}
	return crud.ProviderCredentials.Update(tx.Tx, row)
}

func (tx *Txn) DeleteProviderCredential(providerID, secretID ulid.ULID) (sql.Result, error) {
	if b, ok := tx.Tx.(ProviderCredentialStore); ok {
		return b.DeleteProviderCredential(providerID, secretID)
	}
	return crud.ProviderCredentials.Delete(tx.Tx, sql.Named("provider_id", providerID), sql.Named("secret_id", secretID))
}

func (tx *Txn) SetDefaultProviderCredential(providerID, secretID ulid.ULID) error {
	if b, ok := tx.Tx.(ProviderCredentialStore); ok {
		return b.SetDefaultProviderCredential(providerID, secretID)
	}

	if providerID.IsZero() || secretID.IsZero() {
		return errors.ErrMissingID
	}

	// Ensure the target credential exists before unsetting other defaults.
	if _, err := tx.RetrieveProviderCredential(providerID, secretID); err != nil {
		return err
	}

	// Clear any existing default credentials.
	if _, err := tx.Exec(clearDefaultProviderCredentialSQL,
		sql.Named("provider_id", providerID),
	); err != nil {
		return err
	}

	// Promote the target credential as the default.
	result, err := tx.Exec(promoteDefaultProviderCredentialSQL,
		sql.Named("provider_id", providerID),
		sql.Named("secret_id", secretID),
	)
	if err != nil {
		return err
	}
	if nRows, _ := result.RowsAffected(); nRows == 0 {
		return errors.TidalErrNotFound
	}
	return nil
}

func (tx *Txn) UpdateProviderCredentialLastUsed(providerID, secretID ulid.ULID, lastUsed time.Time) error {
	if b, ok := tx.Tx.(ProviderCredentialStore); ok {
		return b.UpdateProviderCredentialLastUsed(providerID, secretID, lastUsed)
	}

	if providerID.IsZero() || secretID.IsZero() {
		return errors.ErrMissingID
	}

	modified := fields.TimeNow()
	result, err := tx.Exec(updateProviderCredentialLastUsedSQL,
		sql.Named("last_used", fields.Time(lastUsed)),
		sql.Named("modified", modified),
		sql.Named("provider_id", providerID),
		sql.Named("secret_id", secretID),
	)
	if err != nil {
		return err
	}
	if nRows, _ := result.RowsAffected(); nRows == 0 {
		return errors.TidalErrNotFound
	}
	return nil
}

// UpdateProviderCredentialStatus sets status and the modified timestamp for providerID+secretID.
func (tx *Txn) UpdateProviderCredentialStatus(providerID, secretID ulid.ULID, status types.Status) error {
	if b, ok := tx.Tx.(ProviderCredentialStore); ok {
		return b.UpdateProviderCredentialStatus(providerID, secretID, status)
	}

	if providerID.IsZero() || secretID.IsZero() {
		return errors.ErrMissingID
	}

	modified := fields.TimeNow()
	result, err := tx.Exec(updateProviderCredentialStatusSQL,
		sql.Named("status", status),
		sql.Named("modified", modified),
		sql.Named("provider_id", providerID),
		sql.Named("secret_id", secretID),
	)
	if err != nil {
		return err
	}
	if nRows, _ := result.RowsAffected(); nRows == 0 {
		return errors.TidalErrNotFound
	}
	return nil
}

func (tx *Txn) RetrieveDefaultProviderCredential(providerID ulid.ULID) (*models.ProviderCredential, error) {
	if b, ok := tx.Tx.(ProviderCredentialStore); ok {
		return b.RetrieveDefaultProviderCredential(providerID)
	}

	if providerID.IsZero() {
		return nil, errors.ErrMissingID
	}

	f := filter.Where("provider_id", filter.Eq, providerID).And("is_default", filter.Eq, true)
	cursor, err := tx.ListProviderCredentials(f)
	if err != nil {
		return nil, err
	}
	defer cursor.CloseRows()

	rows, err := cursor.List()
	if err != nil {
		return nil, err
	}
	switch len(rows) {
	case 0:
		return nil, errors.ErrNoDefaultProviderCredential
	case 1:
		return rows[0], nil
	default:
		return nil, errors.ErrProviderMultipleDefaultCreds
	}
}

//===========================================================================
// Store Methods
//===========================================================================

func (s *Store) ListProviderCredentials(ctx context.Context, filter filter.ListFilter) (out []*models.ProviderCredential, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		var cursor tidal.Cursor[*models.ProviderCredential]
		if cursor, terr = tx.ListProviderCredentials(filter); terr != nil {
			return terr
		}
		defer cursor.CloseRows()
		out, terr = cursor.List()
		return terr
	})
	return out, err
}

func (s *Store) CreateProviderCredential(ctx context.Context, row *models.ProviderCredential) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.CreateProviderCredential(row)
		return err
	})
}

func (s *Store) RetrieveProviderCredential(ctx context.Context, providerID, secretID ulid.ULID) (row *models.ProviderCredential, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		row, terr = tx.RetrieveProviderCredential(providerID, secretID)
		return terr
	})
	return row, err
}

func (s *Store) UpdateProviderCredential(ctx context.Context, row *models.ProviderCredential) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		return tx.UpdateProviderCredential(row)
	})
}

func (s *Store) DeleteProviderCredential(ctx context.Context, providerID, secretID ulid.ULID) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.DeleteProviderCredential(providerID, secretID)
		return err
	})
}

func (s *Store) SetDefaultProviderCredential(ctx context.Context, providerID, secretID ulid.ULID) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		return tx.SetDefaultProviderCredential(providerID, secretID)
	})
}

func (s *Store) RetrieveDefaultProviderCredential(ctx context.Context, providerID ulid.ULID) (row *models.ProviderCredential, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		row, terr = tx.RetrieveDefaultProviderCredential(providerID)
		return terr
	})
	return row, err
}

func (s *Store) UpdateProviderCredentialLastUsed(ctx context.Context, providerID, secretID ulid.ULID, lastUsed time.Time) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		return tx.UpdateProviderCredentialLastUsed(providerID, secretID, lastUsed)
	})
}

func (s *Store) UpdateProviderCredentialStatus(ctx context.Context, providerID, secretID ulid.ULID, status types.Status) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		return tx.UpdateProviderCredentialStatus(providerID, secretID, status)
	})
}
