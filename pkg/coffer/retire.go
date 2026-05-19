package coffer

// Key retirement: re-encrypts every secret sealed under one generation to the
// active key in fixed-size batches and then marks that generation retired.
// Supports a dry-run mode that proves decrypt/re-seal without touching the
// database.

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
	merrs "go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store"
	models "go.rtnl.ai/endeavor/pkg/store/models/v1"
	"go.rtnl.ai/endeavor/pkg/telemetry"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/purser"
	"go.rtnl.ai/x/rlog"
)

// DefaultRetireBatchLimit caps the number of rows ListSecrets returns per
// retire iteration. It is the recommended value for the batch argument to
// [Retire] (the CLI uses 500 by default to match).
const DefaultRetireBatchLimit = 500

//=============================================================================
// Exported API
//=============================================================================

// RetireReport summarises a retire-key operation; populated even on partial
// failure so callers can present what happened to the operator.
type RetireReport struct {
	Generation  int
	KeyID       []byte
	ReEncrypted int
	Failures    []RetireFailure
	Retired     bool
	Elapsed     time.Duration
}

// RetireFailure records a single row that could not be migrated.
type RetireFailure struct {
	Namespace string
	ID        ulid.ULID
	Err       error
}

// Retire re-encrypts every secret sealed under gen to the active key and
// marks the generation retired when dryRun is false and every row migrated
// successfully. The active generation cannot be retired and any per-row
// failure aborts the retire (the row stays under the old key id and the
// generation is left non-retired).
func Retire(ctx context.Context, st store.CofferStore, kr purser.Keyring, gen, batch int, dryRun bool) (*RetireReport, error) {
	ctx, span, end := teltrace.StartSpan(ctx, tracer, "coffer.Retire")
	var err error
	defer func() { end("retired coffer generation", err) }()

	start := time.Now()
	report := &RetireReport{Generation: gen}
	span.SetAttributes(
		attribute.Int("coffer.generation", gen),
		attribute.Int("coffer.batch", batch),
		attribute.Bool("coffer.dry_run", dryRun),
	)

	rlog.InfoAttrs(ctx, "coffer key retirement started",
		slog.Int("generation", gen), slog.Int("batch", batch), slog.Bool("dry_run", dryRun))

	// Preconditions: row exists, not already retired, not active, locker known.
	var row *models.CofferKey
	if row, err = st.RetrieveCofferKey(ctx, gen); err != nil {
		err = fmt.Errorf("%w (generation %d): %w", ErrRetireRetrieveGen, gen, err)
		return report, err
	}
	if row.Retired.Valid {
		err = fmt.Errorf("%w (generation %d)", ErrRetireAlreadyRetired, gen)
		return report, err
	}

	active := kr.Active()
	if bytes.Equal(row.KeyID, active.KeyID()) {
		err = fmt.Errorf("%w (generation %d)", ErrRetireActiveGen, gen)
		return report, err
	}

	retiringLck, ok := kr.Lookup(row.KeyID)
	if !ok {
		err = fmt.Errorf("%w (generation %d)", ErrRetireLockerMissing, gen)
		return report, err
	}
	report.KeyID = append([]byte(nil), row.KeyID...)

	// Iterate rows still sealed under retiringLck in fixed batches: each
	// successful CAS replaces the row's key_id with the active one so the
	// filter "key_id = retiringLck.KeyID()" shrinks until the loop terminates.
	//TODO: when we have pagination, refactor this for pagination.
	reEnc, mErr := migrateAll(ctx, st, retiringLck, active, batch, dryRun, report)
	if mErr != nil {
		err = mErr
		return report, err
	}
	report.ReEncrypted = reEnc

	if len(report.Failures) > 0 {
		err = fmt.Errorf("%w (%d rows failed; refusing to retire generation %d)", ErrRetireRowMigrate, len(report.Failures), gen)
		return report, err
	}

	if dryRun {
		rlog.InfoAttrs(ctx, "coffer key retire dry-run complete",
			slog.Int("generation", gen),
			slog.Int("would_re_encrypt", reEnc),
		)
		report.Elapsed = time.Since(start)
		return report, nil
	}

	// All rows migrated; flip retired_at atomically with the "no remaining
	// secrets" SQL guard.
	if err = st.RetireCofferKey(ctx, gen, row.KeyID, time.Now().UTC()); err != nil {
		err = explainRetireFailure(ctx, st, row, active, err, gen)
		return report, err
	}

	report.Retired = true
	report.Elapsed = time.Since(start)
	rlog.WarnAttrs(ctx, "coffer key retired",
		slog.Int("generation", gen),
		slog.Int("re_encrypted_count", reEnc),
		slog.Duration("elapsed", report.Elapsed),
	)
	if telemetry.CofferKeyRetiredCounter != nil {
		telemetry.CofferKeyRetiredCounter.Add(ctx, 1,
			metric.WithAttributes(attribute.Int("generation", gen)),
		)
	}
	return report, nil
}

//=============================================================================
// Unexported helpers
//=============================================================================

// migrateAll re-encrypts every row sealed under retiring.KeyID() to the
// active key.
//
// It first calls CountSecrets to record the initial population, then iterates
// ListSecrets with Limit=batch:
//
//   - Each successful migrateSecret CAS replaces the row's key_id with the
//     active one, so the next ListSecrets call returns a different set; the
//     loop terminates when ListSecrets returns 0 rows.
//   - Per-row failures abort the whole retire immediately so the loop cannot
//     spin on a row that will never CAS successfully.
//   - If reEnc ever exceeds the initial count (concurrent writer adding rows
//     under the old key_id) the retire aborts with an error so it cannot
//     loop indefinitely.
//
// In dryRun mode CAS does not run, so the "shrinking filter" trick does not
// apply: instead the function performs a single ListSecrets() pass and proves
// open/seal works for every row.
func migrateAll(ctx context.Context, st store.CofferStore, retiring, active purser.Locker, batch int, dryRun bool, report *RetireReport) (int, error) {
	var (
		keyID   = retiring.KeyID()
		initial int64
		err     error
	)
	if initial, err = st.CountSecrets(ctx, &models.CofferSecretCursor{KeyID: keyID}); err != nil {
		return 0, fmt.Errorf("%w: %w", ErrRetireCountSecrets, err)
	}

	rlog.InfoAttrs(ctx, "coffer key retirement: initial population",
		slog.Int("generation", report.Generation),
		slog.Int64("rows", initial),
		slog.Bool("dry_run", dryRun),
	)
	if initial == 0 {
		return 0, nil
	}

	// In dry-run mode, prove every row under retiring.KeyID() can be opened
	// with the retiring locker and resealed under active, without touching
	// the database.
	if dryRun {
		return migrateAllDryRun(ctx, st, retiring, active, report)
	}

	// Each iteration pulls up to batch rows still sealed under keyID; each
	// successful migrateSecret CAS replaces the row's key_id with the active
	// key, so the next ListSecrets call returns a different (smaller) set
	// pre-limit.
	var (
		cursor = &models.CofferSecretCursor{KeyID: keyID, Limit: batch}
		page   *models.CofferSecretPage
		reEnc  int
	)
	for {
		if page, err = st.ListSecrets(ctx, cursor); err != nil {
			return reEnc, fmt.Errorf("%w: %w", ErrRetireListSecrets, err)
		}
		if len(page.Secrets) == 0 {
			break
		}

		for _, sec := range page.Secrets {
			if mErr := migrateSecret(ctx, st, retiring, active, sec, false); mErr != nil {
				report.Failures = append(report.Failures, RetireFailure{
					Namespace: sec.Namespace,
					ID:        sec.ID,
					Err:       mErr,
				})
				rlog.ErrorAttrs(ctx, "coffer key retirement: row failed to migrate",
					slog.Int("generation", report.Generation),
					slog.String("namespace", sec.Namespace),
					slog.String("id", sec.ID.String()),
					slog.Any("err", mErr),
				)
				// Bail on first failure: leaving the row under the old key_id
				// would cause the next ListSecrets call to return it again
				// and spin forever.
				return reEnc, fmt.Errorf("%w (row %s/%s): %w", ErrRetireRowMigrate, sec.Namespace, sec.ID, mErr)
			}
			reEnc++
			if int64(reEnc) > initial {
				return reEnc, fmt.Errorf("%w (re-encrypted %d > initial %d for generation %d)", ErrRetireOverResealed, reEnc, initial, report.Generation)
			}
		}

		rlog.InfoAttrs(ctx, "coffer key retirement progress",
			slog.Int("generation", report.Generation),
			slog.Int("re_encrypted_so_far", reEnc),
			slog.Int64("initial", initial),
		)
	}
	return reEnc, nil
}

// migrateAllDryRun proves every row under retiring.KeyID() can be opened
// with the retiring locker and resealed under active, without touching the
// database. Pulled out of [migrateAll] because dry-run cannot rely on CAS
// shrinking the filter between iterations. This loads all secrets under
// the key in a single call to ListSecrets.
func migrateAllDryRun(ctx context.Context, st store.CofferStore, retiring, active purser.Locker, report *RetireReport) (int, error) {
	var (
		cursor = &models.CofferSecretCursor{KeyID: retiring.KeyID()}
		page   *models.CofferSecretPage
		err    error
	)

	if page, err = st.ListSecrets(ctx, cursor); err != nil {
		return 0, fmt.Errorf("%w: %w", ErrRetireListSecrets, err)
	}

	var reEnc int
	for _, sec := range page.Secrets {
		if mErr := migrateSecret(ctx, st, retiring, active, sec, true); mErr != nil {
			report.Failures = append(report.Failures, RetireFailure{
				Namespace: sec.Namespace,
				ID:        sec.ID,
				Err:       mErr,
			})
			rlog.ErrorAttrs(ctx, "coffer key retirement: row failed to migrate (dry-run)",
				slog.Int("generation", report.Generation),
				slog.String("namespace", sec.Namespace),
				slog.String("id", sec.ID.String()),
				slog.Any("err", mErr),
			)
			return reEnc, fmt.Errorf("%w (dry-run row %s/%s): %w", ErrRetireRowMigrate, sec.Namespace, sec.ID, mErr)
		}
		reEnc++
	}
	return reEnc, nil
}

// migrateSecret opens sec with retiring, re-seals under active, and CAS-swaps
// the row to the new ciphertext + key id; in dryRun the open/seal happens but
// the database is not modified. Concurrent writers are handled by re-reading
// the row on CAS conflict; if the row has already been migrated to the new
// key id the migration is treated as successful.
func migrateSecret(ctx context.Context, st store.CofferStore, retiring, active purser.Locker, sec *models.CofferSecret, dryRun bool) error {
	var (
		pt  []byte
		nc  []byte
		err error
	)

	if pt, err = retiring.Open(sec.Namespace, sec.Ciphertext); err != nil {
		return err
	}
	defer purser.Zero(pt)

	if nc, err = active.Seal(sec.Namespace, pt); err != nil {
		return err
	}

	// In dry-run mode, the open/seal happens but the database is not modified.
	if dryRun {
		return nil
	}

	// In non-dry-run mode, the open/seal happens and the database is modified.
	newKeyID := active.KeyID()
	if err = st.CompareAndSwapSecret(ctx, sec.Namespace, sec.ID, sec.Ciphertext, nc, newKeyID); err != nil {
		if errors.Is(err, merrs.ErrCASFailed) || errors.Is(err, merrs.ErrNotFound) {
			// Re-read in case another writer just migrated this row; if so,
			// treat the migration as already-done.
			fresh, rerr := st.RetrieveSecret(ctx, sec.Namespace, sec.ID)
			if rerr != nil {
				return rerr
			}
			if bytes.Equal(fresh.KeyID, newKeyID) {
				return nil
			}
			return st.CompareAndSwapSecret(ctx, sec.Namespace, sec.ID, fresh.Ciphertext, nc, newKeyID)
		}
		return err
	}
	return nil
}

// explainRetireFailure turns a generic [merrs.ErrNotFound] from the SQL guard
// in RetireCofferKey into a more actionable error message (and falls through
// for anything else). Returned errors always wrap a coffer sentinel so
// callers can detect the case with [errors.Is].
func explainRetireFailure(ctx context.Context, st store.CofferStore, row *models.CofferKey, active purser.Locker, retireErr error, gen int) error {
	// Not found
	if !errors.Is(retireErr, merrs.ErrNotFound) {
		return fmt.Errorf("%w (generation %d): %w", ErrRetireMarkRetired, gen, retireErr)
	}

	// Secrets still under generation
	if n, cerr := st.CountSecrets(ctx, &models.CofferSecretCursor{KeyID: row.KeyID}); cerr == nil && n > 0 {
		return fmt.Errorf("%w (%d secrets still under generation %d; re-run retirekey)", ErrRetireSecretsRemain, n, gen)
	}

	// Active generation
	if bytes.Equal(row.KeyID, active.KeyID()) {
		return fmt.Errorf("%w (generation %d)", ErrRetireActiveGen, gen)
	}

	// Already retired
	if row.Retired.Valid {
		return fmt.Errorf("%w (generation %d)", ErrRetireAlreadyRetired, gen)
	}

	// Other failure
	return fmt.Errorf("%w (generation %d): %w", ErrRetireMarkRetired, gen, retireErr)
}
