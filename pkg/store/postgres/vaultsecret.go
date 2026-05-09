package postgres

// Vault secret persistence for the vault_secrets table ([models.VaultSecret]).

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
	createVaultSecretSQL            = `INSERT INTO vault_secrets (namespace, id, ciphertext, created, modified) VALUES ($1, $2, $3, $4, $5)`
	retrieveVaultSecretSQL          = `SELECT namespace, id, ciphertext, created, modified FROM vault_secrets WHERE namespace=$1 AND id=$2`
	retrieveVaultSecretForUpdateSQL = `SELECT namespace, id, ciphertext, created, modified FROM vault_secrets WHERE namespace=$1 AND id=$2 FOR UPDATE`
	replaceVaultSecretSQL           = `UPDATE vault_secrets SET ciphertext=$3, modified=$4 WHERE namespace=$1 AND id=$2`
	deleteVaultSecretSQL            = `DELETE FROM vault_secrets WHERE namespace=$1 AND id=$2`
)

//=============================================================================
// Transaction methods (vault_secrets)
//=============================================================================

// CreateVaultSecret inserts a new vault_secrets row.
func (t *Tx) CreateVaultSecret(row *models.VaultSecret) (err error) {
	_, spanEnd := t.Span("createVaultSecret", teltrace.UlidAttrs("vault.secret.id", row.ID)...)
	defer func() { spanEnd("created vault secret", err) }()

	if _, err = row.Prepare(); err != nil {
		return err
	}

	if _, err = t.Exec(createVaultSecretSQL, row.Params()...); err != nil {
		return dbe(err)
	}
	return nil
}

// RetrieveVaultSecret loads one row by namespace and ULID id.
func (t *Tx) RetrieveVaultSecret(namespace string, id ulid.ULID) (out *models.VaultSecret, err error) {
	_, spanEnd := t.Span("retrieveVaultSecret", teltrace.UlidAttrs("vault.secret.id", id)...)
	defer func() { spanEnd("retrieved vault secret", err) }()

	out = &models.VaultSecret{}
	if err = out.Scan(t.QueryRow(retrieveVaultSecretSQL, namespace, id)); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, merrs.ErrNotFound
		}
		return nil, dbe(err)
	}
	return out, nil
}

// ReplaceVaultSecret overwrites ciphertext for an existing row.
func (t *Tx) ReplaceVaultSecret(namespace string, id ulid.ULID, ciphertext []byte) (err error) {
	_, spanEnd := t.Span("replaceVaultSecret", teltrace.UlidAttrs("vault.secret.id", id)...)
	defer func() { spanEnd("replaced vault secret", err) }()

	mod := time.Now().UTC()
	var res sql.Result
	if res, err = t.Exec(replaceVaultSecretSQL, namespace, id, ciphertext, mod); err != nil {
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

// DeleteVaultSecret removes a row by namespace and ULID id.
func (t *Tx) DeleteVaultSecret(namespace string, id ulid.ULID) (err error) {
	_, spanEnd := t.Span("deleteVaultSecret", teltrace.UlidAttrs("vault.secret.id", id)...)
	defer func() { spanEnd("deleted vault secret", err) }()

	if _, err = t.Exec(deleteVaultSecretSQL, namespace, id); err != nil {
		return dbe(err)
	}
	return nil
}

// CompareAndSwapVaultSecret updates ciphertext when the row exists and ciphertext matches oldCipher.
func (t *Tx) CompareAndSwapVaultSecret(namespace string, id ulid.ULID, oldCipher, newCipher []byte) (err error) {
	_, spanEnd := t.Span("compareAndSwapVaultSecret", teltrace.UlidAttrs("vault.secret.id", id)...)
	defer func() { spanEnd("compare-and-swapped vault secret", err) }()

	row := &models.VaultSecret{}
	if err = row.Scan(t.QueryRow(retrieveVaultSecretForUpdateSQL, namespace, id)); err != nil {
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
	if res, err = t.Exec(replaceVaultSecretSQL, namespace, id, newCipher, mod); err != nil {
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
// Store-level VaultSecretStore
//=============================================================================

// CreateVaultSecret runs CreateVaultSecret in a read-write transaction.
func (s *Store) CreateVaultSecret(ctx context.Context, row *models.VaultSecret) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.CreateVaultSecret(row); err != nil {
		return err
	}
	return tx.Commit()
}

// RetrieveVaultSecret loads one row in a read-only transaction.
func (s *Store) RetrieveVaultSecret(ctx context.Context, namespace string, id ulid.ULID) (out *models.VaultSecret, err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, ReadOpts); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.RetrieveVaultSecret(namespace, id); err != nil {
		return nil, err
	}
	return out, tx.Commit()
}

// ReplaceVaultSecret runs ReplaceVaultSecret in a read-write transaction.
func (s *Store) ReplaceVaultSecret(ctx context.Context, namespace string, id ulid.ULID, ciphertext []byte) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.ReplaceVaultSecret(namespace, id, ciphertext); err != nil {
		return err
	}
	return tx.Commit()
}

// DeleteVaultSecret runs DeleteVaultSecret in a read-write transaction.
func (s *Store) DeleteVaultSecret(ctx context.Context, namespace string, id ulid.ULID) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.DeleteVaultSecret(namespace, id); err != nil {
		return err
	}
	return tx.Commit()
}

// CompareAndSwapVaultSecret runs CompareAndSwapVaultSecret in a read-write transaction.
func (s *Store) CompareAndSwapVaultSecret(ctx context.Context, namespace string, id ulid.ULID, oldCipher, newCipher []byte) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.CompareAndSwapVaultSecret(namespace, id, oldCipher, newCipher); err != nil {
		return err
	}
	return tx.Commit()
}
