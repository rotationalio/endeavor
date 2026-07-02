package postgres

// Coffer key persistence for the coffer_keys table ([models.CofferKey]).

import (
	"context"
	"database/sql"
	"errors"
	"time"

	merrs "go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
)

const (
	// -- CRUD --

	createCofferKeySQL       = `INSERT INTO coffer_keys_v1 (key_id, namespace, locker, shibboleth, retired, created) VALUES ($1, $2, $3, $4, $5, $6)`
	listCofferKeysSQL        = `SELECT key_id, namespace, locker, shibboleth, retired, created FROM coffer_keys_v1 ORDER BY namespace, key_id`
	retrieveCofferKeyByIDSQL = `SELECT key_id, namespace, locker, shibboleth, retired, created FROM coffer_keys_v1 WHERE key_id=$1`

	// -- Retirement --

	lockCofferTablesSQL     = `LOCK TABLE coffer_keys_v1, coffer_secrets_v1 IN ACCESS EXCLUSIVE MODE`
	markCofferKeyRetiredSQL = `UPDATE coffer_keys_v1 ck SET retired = $2 WHERE ck.key_id = $1 AND ck.retired IS NULL AND NOT EXISTS (SELECT 1 FROM coffer_secrets_v1 cs WHERE cs.key_id = ck.key_id)`
)

//=============================================================================
// CofferKey Txn methods
//=============================================================================

// CreateCofferKey inserts a new coffer_keys row.
func (t *Tx) CreateCofferKey(row *models.CofferKey) (err error) {
	_, spanEnd := t.Span("createCofferKey")
	defer func() { spanEnd("created coffer key", err) }()

	if _, err = row.Prepare(); err != nil {
		return err
	}

	if _, err = t.Exec(createCofferKeySQL, row.Params()...); err != nil {
		return dbe(err)
	}
	return nil
}

// ListCofferKeys returns all key rows ordered by namespace.
func (t *Tx) ListCofferKeys() (out []*models.CofferKey, err error) {
	_, spanEnd := t.Span("listCofferKeys")
	defer func() { spanEnd("listed coffer keys", err) }()

	rows, err := t.Query(listCofferKeysSQL)
	if err != nil {
		return nil, dbe(err)
	}
	defer rows.Close()

	for rows.Next() {
		row := &models.CofferKey{}
		if err = row.Scan(rows); err != nil {
			return nil, dbe(err)
		}
		out = append(out, row)
	}
	if err = rows.Err(); err != nil {
		return nil, dbe(err)
	}
	return out, nil
}

// RetrieveCofferKey loads one row by key id.
func (t *Tx) RetrieveCofferKey(keyID []byte) (out *models.CofferKey, err error) {
	_, spanEnd := t.Span("retrieveCofferKey")
	defer func() { spanEnd("retrieved coffer key", err) }()

	out = &models.CofferKey{}
	if err = out.Scan(t.QueryRow(retrieveCofferKeyByIDSQL, keyID)); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, merrs.ErrNotFound
		}
		return nil, dbe(err)
	}
	return out, nil
}

// MarkCofferKeyRetired sets retired when the row is live.
// NOTE: this does not have a store method and is only used for CLI key retirement.
func (t *Tx) MarkCofferKeyRetired(keyID []byte, retiredAt time.Time) (err error) {
	_, spanEnd := t.Span("markCofferKeyRetired")
	defer func() { spanEnd("marked coffer key retired", err) }()

	var res sql.Result
	if res, err = t.Exec(markCofferKeyRetiredSQL, keyID, retiredAt); err != nil {
		return dbe(err)
	}
	var n int64
	if n, err = res.RowsAffected(); err != nil {
		return dbe(err)
	}
	if n == 0 {
		return merrs.ErrNotFound
	}
	return nil
}

// LockCofferTables acquires ACCESS EXCLUSIVE locks on coffer_keys_v1 and coffer_secrets.
// NOTE: this does not have a store method and is only used for CLI key retirement.
func (t *Tx) LockCofferTables() error {
	if _, err := t.Exec(lockCofferTablesSQL); err != nil {
		return dbe(err)
	}
	return nil
}

//=============================================================================
// CofferKey Store methods
//=============================================================================

// CreateCofferKey runs CreateCofferKey in a read-write transaction.
func (s *Store) CreateCofferKey(ctx context.Context, row *models.CofferKey) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.CreateCofferKey(row); err != nil {
		return err
	}
	return tx.Commit()
}

// ListCofferKeys returns all key rows in a read-only transaction.
func (s *Store) ListCofferKeys(ctx context.Context) (out []*models.CofferKey, err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, ReadOpts); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.ListCofferKeys(); err != nil {
		return nil, err
	}
	return out, tx.Commit()
}

// RetrieveCofferKey loads one row in a read-only transaction.
func (s *Store) RetrieveCofferKey(ctx context.Context, keyID []byte) (out *models.CofferKey, err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, ReadOpts); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.RetrieveCofferKey(keyID); err != nil {
		return nil, err
	}
	return out, tx.Commit()
}
