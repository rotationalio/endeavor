package store

// Implements store and transaction operations for the ProviderCredential model.

import (
	"context"
	"database/sql"
	"time"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

var providerCredentials = NewComposite[*models.ProviderCredential]("provider_credentials", "provider_id", "secret_id")

//===========================================================================
// SQL Constants
//===========================================================================

const setDefaultProviderCredentialSQL = "UPDATE provider_credentials SET is_default = CASE WHEN secret_id = :secret_id THEN TRUE ELSE FALSE END WHERE provider_id = :provider_id"
const updateProviderCredentialLastUsedSQL = "UPDATE provider_credentials SET last_used = :last_used, modified = :modified WHERE provider_id = :provider_id AND secret_id = :secret_id"

//===========================================================================
// Txn Methods
//===========================================================================

func (tx *Txn) ListProviderCredentials(filter filter.ListFilter) (tidal.Cursor[*models.ProviderCredential], error) {
	if b, ok := tx.Tx.(ProviderCredentialStore); ok {
		return b.ListProviderCredentials(filter)
	}
	return providerCredentials.List(tx.Tx, filter)
}

func (tx *Txn) CreateProviderCredential(row *models.ProviderCredential) (sql.Result, error) {
	if b, ok := tx.Tx.(ProviderCredentialStore); ok {
		return b.CreateProviderCredential(row)
	}
	return providerCredentials.Create(tx.Tx, row)
}

func (tx *Txn) RetrieveProviderCredential(providerID, secretID ulid.ULID) (*models.ProviderCredential, error) {
	if b, ok := tx.Tx.(ProviderCredentialStore); ok {
		return b.RetrieveProviderCredential(providerID, secretID)
	}
	return providerCredentials.Retrieve(tx.Tx, sql.Named("provider_id", providerID), sql.Named("secret_id", secretID))
}

func (tx *Txn) UpdateProviderCredential(row *models.ProviderCredential) error {
	if b, ok := tx.Tx.(ProviderCredentialStore); ok {
		return b.UpdateProviderCredential(row)
	}
	return providerCredentials.Update(tx.Tx, row)
}

func (tx *Txn) DeleteProviderCredential(providerID, secretID ulid.ULID) (sql.Result, error) {
	if b, ok := tx.Tx.(ProviderCredentialStore); ok {
		return b.DeleteProviderCredential(providerID, secretID)
	}
	return providerCredentials.Delete(tx.Tx, sql.Named("provider_id", providerID), sql.Named("secret_id", secretID))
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

	result, err := tx.Exec(setDefaultProviderCredentialSQL,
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

func (s *Store) UpdateProviderCredentialLastUsed(ctx context.Context, providerID, secretID ulid.ULID, lastUsed time.Time) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		return tx.UpdateProviderCredentialLastUsed(providerID, secretID, lastUsed)
	})
}
