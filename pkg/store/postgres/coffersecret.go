package postgres

// Coffer secret persistence for the coffer_secrets table ([models.CofferSecret]).

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"go.opentelemetry.io/otel/attribute"
	merrs "go.rtnl.ai/endeavor/pkg/errors"
	models "go.rtnl.ai/endeavor/pkg/store/models"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/ulid"
)

const (
	createSecretSQL            = `INSERT INTO coffer_secrets_v1 (namespace, id, ciphertext, key_id, created, modified) VALUES ($1, $2, $3, $4, $5, $6)`
	retrieveSecretSQL          = `SELECT namespace, id, ciphertext, key_id, created, modified FROM coffer_secrets_v1 WHERE namespace=$1 AND id=$2`
	retrieveSecretForUpdateSQL = `SELECT namespace, id, ciphertext, key_id, created, modified FROM coffer_secrets_v1 WHERE namespace=$1 AND id=$2 FOR UPDATE`
	replaceSecretSQL           = `UPDATE coffer_secrets_v1 SET ciphertext=$3, key_id=$4, modified=$5 WHERE namespace=$1 AND id=$2`
	deleteSecretSQL            = `DELETE FROM coffer_secrets_v1 WHERE namespace=$1 AND id=$2`
	listSecretsBaseSQL         = `SELECT namespace, id, ciphertext, key_id, created, modified FROM coffer_secrets_v1`
	countSecretsBaseSQL        = `SELECT COUNT(*) FROM coffer_secrets_v1`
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

// ReplaceSecret overwrites ciphertext and key_id for an existing row.
func (t *Tx) ReplaceSecret(namespace string, id ulid.ULID, ciphertext, keyID []byte) (err error) {
	_, spanEnd := t.Span("replaceSecret", teltrace.UlidAttrs("coffer.secret.id", id)...)
	defer func() { spanEnd("replaced coffer secret", err) }()

	mod := time.Now().UTC()
	var res sql.Result
	if res, err = t.Exec(replaceSecretSQL, namespace, id, ciphertext, keyID, mod); err != nil {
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
func (t *Tx) CompareAndSwapSecret(namespace string, id ulid.ULID, oldCipher, newCipher, newKeyID []byte) (err error) {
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
	if res, err = t.Exec(replaceSecretSQL, namespace, id, newCipher, newKeyID, mod); err != nil {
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

// ListSecrets returns coffer_secrets rows that match the filters in cursor
// (namespace, key_id). When cursor.Limit > 0 the query applies a SQL LIMIT;
// otherwise every matching row is returned.
func (t *Tx) ListSecrets(cursor *models.CofferSecretCursor) (out *models.CofferSecretPage, err error) {
	span, spanEnd := t.Span("listSecrets", cofferSecretCursorAttrs(cursor)...)
	defer func() { spanEnd("listed coffer secrets", err) }()

	// TODO: handle pagination with page cursor
	out = &models.CofferSecretPage{Secrets: make([]*models.CofferSecret, 0)}

	where, args := cursor.Where(1)
	q := listSecretsBaseSQL + where + " ORDER BY id"
	if cursor != nil && cursor.Limit > 0 {
		q += fmt.Sprintf(" LIMIT $%d", len(args)+1)
		args = append(args, cursor.Limit)
	}

	var rows *sql.Rows
	if rows, err = t.Query(q, args...); err != nil {
		return nil, dbe(err)
	}
	defer rows.Close()

	for rows.Next() {
		row := &models.CofferSecret{}
		if err = row.Scan(rows); err != nil {
			return nil, dbe(err)
		}
		out.Secrets = append(out.Secrets, row)
	}
	if err = rows.Err(); err != nil {
		return nil, dbe(err)
	}

	span.SetAttributes(attribute.Int("coffer.secret.count", len(out.Secrets)))
	return out, nil
}

// CountSecrets returns the number of coffer_secrets rows that match the
// filters in cursor; cursor.Limit is ignored.
func (t *Tx) CountSecrets(cursor *models.CofferSecretCursor) (n int64, err error) {
	_, spanEnd := t.Span("countSecrets", cofferSecretCursorAttrs(cursor)...)
	defer func() { spanEnd("counted coffer secrets", err) }()

	where, args := cursor.Where(1)
	if err = t.QueryRow(countSecretsBaseSQL+where, args...).Scan(&n); err != nil {
		return 0, dbe(err)
	}
	return n, nil
}

// cofferSecretCursorAttrs emits non-sensitive cursor metadata for spans.
func cofferSecretCursorAttrs(cursor *models.CofferSecretCursor) []attribute.KeyValue {
	if cursor == nil {
		return nil
	}
	return []attribute.KeyValue{
		attribute.Bool("coffer.filter.key_id", len(cursor.KeyID) > 0),
		attribute.Bool("coffer.filter.namespace", cursor.Namespace != nil),
		attribute.Int("coffer.limit", cursor.Limit),
	}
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
func (s *Store) ReplaceSecret(ctx context.Context, namespace string, id ulid.ULID, ciphertext, keyID []byte) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.ReplaceSecret(namespace, id, ciphertext, keyID); err != nil {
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
func (s *Store) CompareAndSwapSecret(ctx context.Context, namespace string, id ulid.ULID, oldCipher, newCipher, newKeyID []byte) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.CompareAndSwapSecret(namespace, id, oldCipher, newCipher, newKeyID); err != nil {
		return err
	}
	return tx.Commit()
}

// ListSecrets runs [Tx.ListSecrets] in a read-only transaction.
func (s *Store) ListSecrets(ctx context.Context, cursor *models.CofferSecretCursor) (out *models.CofferSecretPage, err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, ReadOpts); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.ListSecrets(cursor); err != nil {
		return nil, err
	}
	return out, tx.Commit()
}

// CountSecrets runs [Tx.CountSecrets] in a read-only transaction.
func (s *Store) CountSecrets(ctx context.Context, cursor *models.CofferSecretCursor) (n int64, err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, ReadOpts); err != nil {
		return 0, err
	}
	defer tx.Rollback()

	if n, err = tx.CountSecrets(cursor); err != nil {
		return 0, err
	}
	return n, tx.Commit()
}
