package store

// Implements store and transaction operations for the CofferKey model.

import (
	"context"
	"database/sql"
	"time"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/tidal/filter"
)

var (
	cofferKeys            = NewComposite[*models.CofferKey]("coffer_keys", "key_id")
	cofferKeyRowLockScope = []byte("coffer_keys")
)

const (
	markCofferKeyRetiredSQL = `UPDATE coffer_keys SET retired = :retired, active = FALSE WHERE key_id = :key_id AND retired IS NULL AND NOT EXISTS (SELECT 1 FROM coffer_secrets WHERE key_id = :key_id)`
)

//===========================================================================
// Txn Methods
//===========================================================================

func (tx *Txn) ListCofferKeys(f filter.ListFilter) (tidal.Cursor[*models.CofferKey], error) {
	if b, ok := tx.Tx.(CofferKeyStore); ok {
		return b.ListCofferKeys(f)
	}
	return cofferKeys.List(tx.Tx, f)
}

func (tx *Txn) CreateCofferKey(row *models.CofferKey) (sql.Result, error) {
	if b, ok := tx.Tx.(CofferKeyStore); ok {
		return b.CreateCofferKey(row)
	}
	return cofferKeys.Create(tx.Tx, row)
}

func (tx *Txn) RetrieveCofferKey(keyID []byte) (*models.CofferKey, error) {
	if b, ok := tx.Tx.(CofferKeyStore); ok {
		return b.RetrieveCofferKey(keyID)
	}
	return cofferKeys.Retrieve(tx.Tx, sql.Named("key_id", keyID))
}

func (tx *Txn) UpdateCofferKey(row *models.CofferKey) error {
	if row == nil {
		return tx.updateCofferKey(row)
	}
	return tx.withRowLock(cofferKeyRowLockScope, func(tx *Txn) error {
		return tx.updateCofferKey(row)
	}, sql.Named("key_id", row.KeyID))
}

func (tx *Txn) updateCofferKey(row *models.CofferKey) error {
	if b, ok := tx.Tx.(CofferKeyStore); ok {
		return b.UpdateCofferKey(row)
	}
	return cofferKeys.Update(tx.Tx, row)
}

// MarkCofferKeyRetired sets keyID retired at retiredAt and deactivates it when no secrets reference it.
func (tx *Txn) MarkCofferKeyRetired(keyID []byte, retiredAt time.Time) error {
	if len(keyID) == 0 {
		return errors.ErrKeyIDRequired
	}

	return tx.withRowLock(cofferKeyRowLockScope, func(tx *Txn) error {
		return tx.markCofferKeyRetired(keyID, retiredAt)
	}, sql.Named("key_id", keyID))
}

func (tx *Txn) markCofferKeyRetired(keyID []byte, retiredAt time.Time) error {
	if b, ok := tx.Tx.(CofferKeyStore); ok {
		return b.MarkCofferKeyRetired(keyID, retiredAt)
	}
	result, err := tx.Exec(markCofferKeyRetiredSQL,
		sql.Named("retired", fields.Time(retiredAt)),
		sql.Named("key_id", keyID),
	)
	if err != nil {
		return err
	}
	if nRows, _ := result.RowsAffected(); nRows == 0 {
		return errors.TidalErrNotFound
	}
	return nil
}

// LockCofferTables acquires exclusive locks for coffer retire (CLI).
// Returns [errors.ErrUnimplemented] if the backend does not implement it.
func (tx *Txn) LockCofferTables() error {
	if b, ok := tx.Tx.(CofferKeyStoreBackend); ok {
		return b.LockCofferTables()
	}
	return errors.ErrUnimplemented
}

//===========================================================================
// Store Methods
//===========================================================================

func (s *Store) ListCofferKeys(ctx context.Context, f filter.ListFilter) (out []*models.CofferKey, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		var cursor tidal.Cursor[*models.CofferKey]
		if cursor, terr = tx.ListCofferKeys(f); terr != nil {
			return terr
		}
		defer cursor.CloseRows()
		out, terr = cursor.List()
		return terr
	})
	return out, err
}

func (s *Store) CreateCofferKey(ctx context.Context, row *models.CofferKey) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.CreateCofferKey(row)
		return err
	})
}

func (s *Store) RetrieveCofferKey(ctx context.Context, keyID []byte) (row *models.CofferKey, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		row, terr = tx.RetrieveCofferKey(keyID)
		return terr
	})
	return row, err
}

func (s *Store) UpdateCofferKey(ctx context.Context, row *models.CofferKey) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		return tx.UpdateCofferKey(row)
	})
}

func (s *Store) MarkCofferKeyRetired(ctx context.Context, keyID []byte, retiredAt time.Time) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		return tx.MarkCofferKeyRetired(keyID, retiredAt)
	})
}

func (s *Store) LockCofferTables(ctx context.Context) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		return tx.LockCofferTables()
	})
}
