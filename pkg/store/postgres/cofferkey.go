package postgres

// Coffer key persistence for the coffer_keys table ([models.CofferKey]).

import (
	"context"
	"database/sql"
	"errors"
	"time"

	merrs "go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models/v1"
)

//=============================================================================
// CofferKey Txn methods
//=============================================================================

const (
	createCofferKeySQL   = `INSERT INTO coffer_keys (generation, locker, key_id, salt, derive_params, retired, created) VALUES ($1, $2, $3, $4, $5, $6, $7)`
	listCofferKeysSQL    = `SELECT generation, locker, key_id, salt, derive_params, retired, created FROM coffer_keys ORDER BY generation`
	retrieveCofferKeySQL = `SELECT generation, locker, key_id, salt, derive_params, retired, created FROM coffer_keys WHERE generation=$1`
	retireCofferKeySQL   = `UPDATE coffer_keys SET retired = $3 WHERE generation = $1 AND key_id = $2 AND retired IS NULL AND generation < (SELECT MAX(generation) FROM coffer_keys WHERE retired IS NULL) AND NOT EXISTS (SELECT 1 FROM coffer_secrets WHERE key_id = $2)`
)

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

// ListCofferKeys returns all key rows ordered by generation.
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

// RetrieveCofferKey loads one row by generation.
func (t *Tx) RetrieveCofferKey(generation int) (out *models.CofferKey, err error) {
	_, spanEnd := t.Span("retrieveCofferKey")
	defer func() { spanEnd("retrieved coffer key", err) }()

	out = &models.CofferKey{}
	if err = out.Scan(t.QueryRow(retrieveCofferKeySQL, generation)); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, merrs.ErrNotFound
		}
		return nil, dbe(err)
	}
	return out, nil
}

// RetireCofferKey marks a generation retired when it is not active and has no remaining secrets.
func (t *Tx) RetireCofferKey(generation int, keyID []byte, retiredAt time.Time) (err error) {
	_, spanEnd := t.Span("retireCofferKey")
	defer func() { spanEnd("retired coffer key", err) }()

	var res sql.Result
	if res, err = t.Exec(retireCofferKeySQL, generation, keyID, retiredAt); err != nil {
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
func (s *Store) RetrieveCofferKey(ctx context.Context, generation int) (out *models.CofferKey, err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, ReadOpts); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.RetrieveCofferKey(generation); err != nil {
		return nil, err
	}
	return out, tx.Commit()
}

// RetireCofferKey runs RetireCofferKey in a read-write transaction.
func (s *Store) RetireCofferKey(ctx context.Context, generation int, keyID []byte, retiredAt time.Time) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.RetireCofferKey(generation, keyID, retiredAt); err != nil {
		return err
	}
	return tx.Commit()
}
