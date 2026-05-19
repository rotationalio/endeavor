package postgres

// Coffer secret persistence for the coffer_secrets table ([models.CofferSecret]).

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"time"

	merrs "go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models/v1"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/ulid"
)

const (
	createSecretSQL            = `INSERT INTO coffer_secrets (namespace, id, ciphertext, created, modified) VALUES ($1, $2, $3, $4, $5)`
	retrieveSecretSQL          = `SELECT namespace, id, ciphertext, created, modified FROM coffer_secrets WHERE namespace=$1 AND id=$2`
	retrieveSecretForUpdateSQL = `SELECT namespace, id, ciphertext, created, modified FROM coffer_secrets WHERE namespace=$1 AND id=$2 FOR UPDATE`
	replaceSecretSQL           = `UPDATE coffer_secrets SET ciphertext=$3, modified=$4 WHERE namespace=$1 AND id=$2`
	deleteSecretSQL            = `DELETE FROM coffer_secrets WHERE namespace=$1 AND id=$2`
)

//=============================================================================
// Transaction methods (coffer_secrets)
//=============================================================================

// CreateSecret inserts a new coffer_secrets row.
func (t *Tx) CreateSecret(row *models.CofferSecret) (err error) {
	_, spanEnd := t.Span("createSecret", teltrace.UlidAttrs("coffer.secret.id", row.ID)...)
	defer func() { spanEnd("created coffer secret", err) }()

	if _, err = row.Prepare(); err != nil {
		return err
	}

	if _, err = t.Exec(createSecretSQL, row.Params()...); err != nil {
		return dbe(err)
	}
	return nil
}

// RetrieveSecret loads one row by namespace and ULID id.
func (t *Tx) RetrieveSecret(namespace string, id ulid.ULID) (out *models.CofferSecret, err error) {
	_, spanEnd := t.Span("retrieveSecret", teltrace.UlidAttrs("coffer.secret.id", id)...)
	defer func() { spanEnd("retrieved coffer secret", err) }()

	out = &models.CofferSecret{}
	if err = out.Scan(t.QueryRow(retrieveSecretSQL, namespace, id)); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, merrs.ErrNotFound
		}
		return nil, dbe(err)
	}
	return out, nil
}

// ReplaceSecret overwrites ciphertext for an existing row.
func (t *Tx) ReplaceSecret(namespace string, id ulid.ULID, ciphertext []byte) (err error) {
	_, spanEnd := t.Span("replaceSecret", teltrace.UlidAttrs("coffer.secret.id", id)...)
	defer func() { spanEnd("replaced coffer secret", err) }()

	mod := time.Now().UTC()
	var res sql.Result
	if res, err = t.Exec(replaceSecretSQL, namespace, id, ciphertext, mod); err != nil {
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

// DeleteSecret removes a row by namespace and ULID id.
func (t *Tx) DeleteSecret(namespace string, id ulid.ULID) (err error) {
	_, spanEnd := t.Span("deleteSecret", teltrace.UlidAttrs("coffer.secret.id", id)...)
	defer func() { spanEnd("deleted coffer secret", err) }()

	if _, err = t.Exec(deleteSecretSQL, namespace, id); err != nil {
		return dbe(err)
	}
	return nil
}

// CompareAndSwapSecret updates ciphertext when the row exists and ciphertext matches oldCipher.
func (t *Tx) CompareAndSwapSecret(namespace string, id ulid.ULID, oldCipher, newCipher []byte) (err error) {
	_, spanEnd := t.Span("compareAndSwapSecret", teltrace.UlidAttrs("coffer.secret.id", id)...)
	defer func() { spanEnd("compare-and-swapped coffer secret", err) }()

	row := &models.CofferSecret{}
	if err = row.Scan(t.QueryRow(retrieveSecretForUpdateSQL, namespace, id)); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return merrs.ErrNotFound
		}
		return dbe(err)
	}
	if !bytes.Equal(row.Ciphertext, oldCipher) {
		return merrs.ErrCASFailed
	}

	mod := time.Now().UTC()
	var res sql.Result
	if res, err = t.Exec(replaceSecretSQL, namespace, id, newCipher, mod); err != nil {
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
// Store-level CofferStore
//=============================================================================

// CreateSecret runs CreateSecret in a read-write transaction.
func (s *Store) CreateSecret(ctx context.Context, row *models.CofferSecret) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.CreateSecret(row); err != nil {
		return err
	}
	return tx.Commit()
}

// RetrieveSecret loads one row in a read-only transaction.
func (s *Store) RetrieveSecret(ctx context.Context, namespace string, id ulid.ULID) (out *models.CofferSecret, err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, ReadOpts); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.RetrieveSecret(namespace, id); err != nil {
		return nil, err
	}
	return out, tx.Commit()
}

// ReplaceSecret runs ReplaceSecret in a read-write transaction.
func (s *Store) ReplaceSecret(ctx context.Context, namespace string, id ulid.ULID, ciphertext []byte) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.ReplaceSecret(namespace, id, ciphertext); err != nil {
		return err
	}
	return tx.Commit()
}

// DeleteSecret runs DeleteSecret in a read-write transaction.
func (s *Store) DeleteSecret(ctx context.Context, namespace string, id ulid.ULID) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.DeleteSecret(namespace, id); err != nil {
		return err
	}
	return tx.Commit()
}

// CompareAndSwapSecret runs CompareAndSwapSecret in a read-write transaction.
func (s *Store) CompareAndSwapSecret(ctx context.Context, namespace string, id ulid.ULID, oldCipher, newCipher []byte) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.CompareAndSwapSecret(namespace, id, oldCipher, newCipher); err != nil {
		return err
	}
	return tx.Commit()
}
