package store

// Implements store and transaction operations for the CofferSecret model.

import (
	"bytes"
	"context"
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

var (
	cofferSecrets            = NewComposite[*models.CofferSecret]("coffer_secrets", "namespace", "id")
	cofferSecretRowLockScope = []byte("coffer_secrets")
)

const (
	countCofferSecretsSQL = "SELECT COUNT(*) FROM coffer_secrets"
)

//===========================================================================
// Txn Methods
//===========================================================================

func (tx *Txn) ListCofferSecrets(f filter.ListFilter) (tidal.Cursor[*models.CofferSecret], error) {
	if b, ok := tx.Tx.(CofferSecretStore); ok {
		return b.ListCofferSecrets(f)
	}
	return cofferSecrets.List(tx.Tx, f)
}

func (tx *Txn) CreateCofferSecret(row *models.CofferSecret) (sql.Result, error) {
	if b, ok := tx.Tx.(CofferSecretStore); ok {
		return b.CreateCofferSecret(row)
	}
	return cofferSecrets.Create(tx.Tx, row)
}

func (tx *Txn) RetrieveCofferSecret(namespace string, id ulid.ULID) (*models.CofferSecret, error) {
	if b, ok := tx.Tx.(CofferSecretStore); ok {
		return b.RetrieveCofferSecret(namespace, id)
	}
	return cofferSecrets.Retrieve(tx.Tx,
		sql.Named("namespace", namespace),
		sql.Named("id", id),
	)
}

func (tx *Txn) UpdateCofferSecret(row *models.CofferSecret) error {
	if row == nil {
		return tx.updateCofferSecret(row)
	}

	return tx.withRowLock(cofferSecretRowLockScope, func(tx *Txn) error {
		return tx.updateCofferSecret(row)
	},
		sql.Named("namespace", row.Namespace),
		sql.Named("id", row.ID),
	)
}

func (tx *Txn) updateCofferSecret(row *models.CofferSecret) error {
	if b, ok := tx.Tx.(CofferSecretStore); ok {
		return b.UpdateCofferSecret(row)
	}
	return cofferSecrets.Update(tx.Tx, row)
}

func (tx *Txn) DeleteCofferSecret(namespace string, id ulid.ULID) (sql.Result, error) {
	var (
		result sql.Result
		err    error
	)
	err = tx.withRowLock(cofferSecretRowLockScope, func(tx *Txn) error {
		result, err = tx.deleteCofferSecret(namespace, id)
		return err
	},
		sql.Named("namespace", namespace),
		sql.Named("id", id),
	)
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (tx *Txn) deleteCofferSecret(namespace string, id ulid.ULID) (sql.Result, error) {
	if b, ok := tx.Tx.(CofferSecretStore); ok {
		return b.DeleteCofferSecret(namespace, id)
	}
	return cofferSecrets.Delete(tx.Tx,
		sql.Named("namespace", namespace),
		sql.Named("id", id),
	)
}

// CountCofferSecrets counts rows matching filter. ORDER BY, LIMIT, and OFFSET on
// filter are ignored.
func (tx *Txn) CountCofferSecrets(f filter.ListFilter) (int64, error) {
	if b, ok := tx.Tx.(CofferSecretStore); ok {
		return b.CountCofferSecrets(f)
	}
	f = countCofferSecretsFilter(f)
	query := countCofferSecretsSQL
	var params []sql.NamedArg
	if f != nil {
		if clause := f.Clause(); clause != "" {
			query += " " + clause
			params = f.Params()
		}
	}
	var n int64
	if err := tx.QueryRow(query, params...).Scan(&n); err != nil {
		return 0, err
	}
	return n, nil
}

// CompareAndSwapCofferSecret replaces newCipher when the stored ciphertext equals oldCipher.
func (tx *Txn) CompareAndSwapCofferSecret(namespace string, id ulid.ULID, oldCipher, newCipher, newKeyID []byte) error {
	if id.IsZero() {
		return errors.ErrMissingID
	}

	return tx.withRowLock(cofferSecretRowLockScope, func(tx *Txn) error {
		cur, err := tx.RetrieveCofferSecret(namespace, id)
		if err != nil {
			return err
		}
		if !bytes.Equal(cur.Ciphertext, oldCipher) {
			return errors.ErrCASFailed
		}

		cur.Ciphertext = newCipher
		cur.KeyID = newKeyID
		cur.Modified = fields.TimeNow()
		return tx.updateCofferSecret(cur)
	},
		sql.Named("namespace", namespace),
		sql.Named("id", id),
	)
}

//===========================================================================
// Store Methods
//===========================================================================

func (s *Store) ListCofferSecrets(ctx context.Context, f filter.ListFilter) (out []*models.CofferSecret, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		var cursor tidal.Cursor[*models.CofferSecret]
		if cursor, terr = tx.ListCofferSecrets(f); terr != nil {
			return terr
		}
		defer cursor.CloseRows()
		out, terr = cursor.List()
		return terr
	})
	return out, err
}

func (s *Store) CreateCofferSecret(ctx context.Context, row *models.CofferSecret) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.CreateCofferSecret(row)
		return err
	})
}

func (s *Store) RetrieveCofferSecret(ctx context.Context, namespace string, id ulid.ULID) (row *models.CofferSecret, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		row, terr = tx.RetrieveCofferSecret(namespace, id)
		return terr
	})
	return row, err
}

func (s *Store) UpdateCofferSecret(ctx context.Context, row *models.CofferSecret) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		return tx.UpdateCofferSecret(row)
	})
}

func (s *Store) DeleteCofferSecret(ctx context.Context, namespace string, id ulid.ULID) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.DeleteCofferSecret(namespace, id)
		return err
	})
}

func (s *Store) CountCofferSecrets(ctx context.Context, f filter.ListFilter) (n int64, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		n, terr = tx.CountCofferSecrets(f)
		return terr
	})
	return n, err
}

func (s *Store) CompareAndSwapCofferSecret(ctx context.Context, namespace string, id ulid.ULID, oldCipher, newCipher, newKeyID []byte) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		return tx.CompareAndSwapCofferSecret(namespace, id, oldCipher, newCipher, newKeyID)
	})
}

// TODO: when tidal filters support getting just one clause, such as filter.GetWhere, we can remove this.
func countCofferSecretsFilter(f filter.ListFilter) filter.ListFilter {
	if f == nil {
		return nil
	}
	ff, ok := f.(*filter.Filter)
	if !ok {
		return f
	}
	cp := *ff
	cp.OrderBy().Limit(-1).Offset(-1)
	return &cp
}
