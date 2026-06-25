package coffer

// Key retirement: reseal secrets under an old key to a new key with dry-run support.

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"go.opentelemetry.io/otel/attribute"
	merrs "go.rtnl.ai/endeavor/pkg/errors"
	storev2 "go.rtnl.ai/endeavor/pkg/storev2"
	"go.rtnl.ai/endeavor/pkg/storev2/models"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/x/purser"
)

var (
	readTxOpts  = &sql.TxOptions{ReadOnly: true, Isolation: sql.LevelReadCommitted}
	writeTxOpts = &sql.TxOptions{ReadOnly: false, Isolation: sql.LevelReadCommitted}
)

const activateCofferKeySQL = `UPDATE coffer_keys SET active = TRUE WHERE key_id = :key_id AND retired IS NULL`

//=============================================================================
// RetireReport
//=============================================================================

// RetireReport summarizes a retire operation.
type RetireReport struct {
	DryRun     bool
	OldKeyID   []byte
	NewKeyID   []byte
	Namespace  string
	Candidates int
	Resealed   int
	Retired    bool
	Elapsed    time.Duration
}

//=============================================================================
// Retire
//=============================================================================

// beginCofferTx starts a read-only or read-write transaction for retire flows.
func beginCofferTx(ctx context.Context, st CofferStore, readonly bool) (*storev2.Txn, error) {
	if readonly {
		return st.Begin(ctx, readTxOpts)
	}
	return st.Begin(ctx, writeTxOpts)
}

// Retire reseals secrets from old to next and optionally commits key rotation.
func Retire(ctx context.Context, st CofferStore, old, next purser.Locker, dryRun bool) (*RetireReport, error) {
	ctx, span, end := teltrace.StartSpan(ctx, tracer, "coffer.Retire")
	var err error
	defer func() { end("retired coffer key", err) }()

	start := time.Now()
	report := &RetireReport{DryRun: dryRun}

	if bytes.Equal(old.KeyID(), next.KeyID()) {
		return report, ErrRetireSameKey
	}
	report.OldKeyID = append([]byte(nil), old.KeyID()...)
	report.NewKeyID = append([]byte(nil), next.KeyID()...)

	if dryRun {
		report.Candidates, err = retireDryRun(ctx, st, old, next, report)
	} else {
		report.Candidates, report.Resealed, report.Retired, err = retireLive(ctx, st, old, next, report)
	}
	report.Elapsed = time.Since(start)
	span.SetAttributes(
		attribute.Bool("coffer.dry_run", dryRun),
		attribute.Int("coffer.candidates", report.Candidates),
		attribute.Int("coffer.resealed", report.Resealed),
	)
	return report, err
}

// retireDryRun lists under a readonly txn, ends it, then validates crypto
// outside the txn. No locks, no CAS, no key-row changes.
func retireDryRun(ctx context.Context, st CofferStore, old, next purser.Locker, report *RetireReport) (int, error) {
	tx, err := beginCofferTx(ctx, st, true)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	oldRow, secrets, err := listRetireCandidates(tx, old.KeyID())
	if err != nil {
		return 0, err
	}
	report.Namespace = oldRow.Namespace

	if err = tx.Rollback(); err != nil {
		return 0, err
	}

	return resealAll(old, next, secrets, false, nil)
}

// retireLive locks, stages the new key row, reseals with CAS, retires the old row,
// and then activates the new row.
func retireLive(ctx context.Context, st CofferStore, old, next purser.Locker, report *RetireReport) (candidates, resealed int, retired bool, err error) {
	// Begin a transaction for retiring a key (write mode).
	tx, err := beginCofferTx(ctx, st, false)
	if err != nil {
		return 0, 0, false, err
	}
	defer tx.Rollback()

	// Lock the coffer tables to ensure exclusive access during the operation.
	if err = tx.LockCofferTables(); err != nil {
		return 0, 0, false, err
	}

	// Load the old key record and all secrets sealed with its key id.
	oldRow, secrets, err := listRetireCandidates(tx, old.KeyID())
	if err != nil {
		return 0, 0, false, err
	}
	report.Namespace = oldRow.Namespace
	candidates = len(secrets)

	// Insert the new key row as inactive so key_id references are valid during reseal
	// while preserving one active key per namespace.
	newRow, err := NewCofferKeyRow(oldRow.Namespace, next)
	if err != nil {
		return candidates, resealed, false, err
	}
	newRow.Active = false
	if _, err = tx.CreateCofferKey(newRow); err != nil {
		return candidates, resealed, false, err
	}

	// Reseal all candidate secrets using the new key, updating rows via the txn.
	if resealed, err = resealAll(old, next, secrets, true, tx); err != nil {
		return candidates, resealed, false, err
	}

	// Validate early: no secrets remain sealed under the old key id.
	n, err := tx.CountCofferSecrets(keyIDFilter(old.KeyID()))
	if err != nil {
		return candidates, resealed, false, err
	}
	if n != 0 {
		return candidates, resealed, false, fmt.Errorf("%w: %d secrets remain", ErrRetireSecretsRemain, n)
	}

	// Attempt to mark the old key as retired.
	if err = tx.MarkCofferKeyRetired(old.KeyID(), time.Now().UTC()); err != nil {
		// If an error occurs, diagnose it more granularly.

		// 1) Check if the key exists at all in the DB.
		key, keyErr := tx.RetrieveCofferKey(old.KeyID())
		if keyErr != nil {
			if errors.Is(keyErr, merrs.ErrNotFound) || errors.Is(keyErr, merrs.TidalErrNotFound) {
				return candidates, resealed, false, merrs.TidalErrNotFound
			}
			// Key is not missing, but had some other error. Return that.
			return candidates, resealed, false, keyErr
		}

		// 2) Was the key already marked retired previously?
		if key.Retired.Valid {
			return candidates, resealed, false, ErrKeyRetired
		}

		// 3) Are there secrets still present for this key id?
		if n, countErr := tx.CountCofferSecrets(keyIDFilter(old.KeyID())); countErr == nil && n > 0 {
			return candidates, resealed, false, ErrRetireSecretsRemain
		} else if countErr != nil {
			return candidates, resealed, false, countErr
		}

		// If no known cause found, return the original error.
		return candidates, resealed, false, err
	}

	// Activate the new row once the old row is retired.
	if err = activateCofferKey(tx, newRow.KeyID); err != nil {
		return candidates, resealed, false, err
	}

	// Commit the transaction to record all changes atomically.
	if err = tx.Commit(); err != nil {
		return candidates, resealed, false, err
	}

	// Success: return all counters and retired=true.
	return candidates, resealed, true, nil
}

// activateCofferKey marks keyID as active when it is not retired.
func activateCofferKey(tx *storev2.Txn, keyID []byte) error {
	res, err := tx.Exec(activateCofferKeySQL, sql.Named("key_id", keyID))
	if err != nil {
		return err
	}
	if res == nil {
		return merrs.TidalErrNotFound
	}
	if nRows, _ := res.RowsAffected(); nRows == 0 {
		return merrs.TidalErrNotFound
	}
	return nil
}

// listRetireCandidates loads the old key row and secrets sealed under its key id.
func listRetireCandidates(tx *storev2.Txn, oldKeyID []byte) (*models.CofferKey, []*models.CofferSecret, error) {
	oldRow, err := tx.RetrieveCofferKey(oldKeyID)
	if err != nil {
		return nil, nil, err
	}
	if oldRow.Retired.Valid {
		return nil, nil, ErrKeyRetired
	}
	cursor, err := tx.ListCofferSecrets(keyIDFilter(oldKeyID))
	if err != nil {
		return nil, nil, err
	}
	defer cursor.CloseRows()
	rows, err := cursor.List()
	if err != nil {
		return nil, nil, err
	}
	return oldRow, rows, nil
}

// resealAll reseals each secret; when live is true, updates rows via tx.
func resealAll(old, next purser.Locker, secrets []*models.CofferSecret, live bool, tx *storev2.Txn) (int, error) {
	resealed := 0
	for _, sec := range secrets {
		if err := resealOne(old, next, sec, live, tx); err != nil {
			return resealed, err
		}
		resealed++
	}
	return resealed, nil
}

// resealOne opens with old, seals with next, optionally CAS-updates, and zeros
// plaintext.
func resealOne(old, next purser.Locker, sec *models.CofferSecret, live bool, tx *storev2.Txn) error {
	plain, err := old.Open(sec.Namespace, sec.Ciphertext)
	defer zero(plain)
	if err != nil {
		return err
	}
	nextCipher, err := next.Seal(sec.Namespace, plain)
	if err != nil {
		return err
	}
	if !live {
		return nil
	}
	return tx.CompareAndSwapCofferSecret(sec.Namespace, sec.ID, sec.Ciphertext, nextCipher, next.KeyID())
}
