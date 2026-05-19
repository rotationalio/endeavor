package coffer

// Database-backed keyring: loads coffer_keys rows, verifies each configured
// generation against its stored salt + derive_params, and bootstraps a new
// generation when the operator adds one to ENDEAVOR_COFFER_KEYS.

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"slices"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
	"go.rtnl.ai/endeavor/pkg/config"
	merrs "go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store"
	models "go.rtnl.ai/endeavor/pkg/store/models/v1"
	"go.rtnl.ai/endeavor/pkg/telemetry"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/x/purser"
	"go.rtnl.ai/x/purser/keyring/memring"
	"go.rtnl.ai/x/rlog"
)

//=============================================================================
// Exported API
//=============================================================================

// Keyring implements [purser.Keyring] backed by Postgres-backed key metadata
// (load, verify, and one-shot bootstrap of new generations).
type Keyring struct {
	*memring.Memring
}

// Keyring implements [purser.Keyring].
var _ purser.Keyring = (*Keyring)(nil)

// NewFromMemring wraps an existing in-memory keyring; for conformance tests
// and other plumbing that needs a [Keyring] without database access.
func NewFromMemring(m *memring.Memring) *Keyring {
	return &Keyring{Memring: m}
}

// OpenKeyring loads coffer_keys, validates cfg.Keys against live rows,
// verifies or bootstraps each configured generation, and sets the active
// locker to the highest configured generation.
func OpenKeyring(ctx context.Context, st store.CofferStore, cfg config.CofferConfig) (*Keyring, error) {
	ctx, span, end := teltrace.StartSpan(ctx, tracer, "coffer.OpenKeyring")
	var err error
	defer func() { end("opened coffer keyring", err) }()

	// Fetch all key records from the database.
	var rows []*models.CofferKey
	if rows, err = st.ListCofferKeys(ctx); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrKeyringList, err)
	}

	// Partition key records into live and all generations.
	liveGens := make(map[int]*models.CofferKey) // Map from generation to non-retired row
	allGens := make(map[int]struct{})           // Set of all generations ever seen
	maxAll := 0                                 // Highest generation number present
	for _, row := range rows {
		allGens[row.Generation] = struct{}{}
		if row.Generation > maxAll {
			maxAll = row.Generation
		}
		if !row.Retired.Valid {
			liveGens[row.Generation] = row
		}
	}

	// Validate that operator-supplied cfg.Keys conform to on-disk coffer_keys.
	cfgGens := slices.Sorted(maps.Keys(cfg.Keys))     // Generations provided in config
	liveGenList := slices.Sorted(maps.Keys(liveGens)) // Non-retired generations present in DB
	if err = validateKeyGens(cfgGens, liveGenList, maxAll); err != nil {
		rlog.ErrorAttrs(ctx, "coffer keyring validation failed", slog.Any("err", err))
		return nil, err
	}

	// Instantiate lockers in config-supplied order. This also:
	// - Bootstraps a new generation if missing from DB (high-watermark +1)
	// - Selects the activeLocker as specified by cfg.ActiveGeneration()
	activeGen := cfg.ActiveGeneration()
	var (
		others       []purser.Locker
		activeLocker purser.Locker
	)
	for _, gen := range cfgGens {
		row := liveGens[gen]
		var (
			lck purser.Locker
			err error
		)

		if row == nil {
			// Generation missing from DB: perform one-shot bootstrap
			lck, _, err = bootstrapGen(ctx, st, cfg, gen)
		} else {
			// Generation present: verify with provided password, derive locker
			lck, err = verifyGen(ctx, cfg, row)
		}

		// If there is an error, log it and return.
		if err != nil {
			if errors.Is(err, ErrUnsupportedLockerSchema) {
				rlog.ErrorAttrs(ctx, "coffer keyring: unsupported locker schema in database",
					slog.Int("generation", gen),
					slog.Any("err", err),
				)
			}
			return nil, err
		}

		// Add locker to list and set active locker if it matches the active generation.
		if gen == activeGen {
			activeLocker = lck
		} else {
			others = append(others, lck)
		}
	}

	// If for any reason the requested active generation was not set, fail early.
	if activeLocker == nil {
		err = fmt.Errorf("%w (generation %d)", ErrActiveGenMissing, activeGen)
		return nil, err
	}

	// Create memring with active locker as root and others as children.
	var mem *memring.Memring
	if mem, err = memring.New(activeLocker, others...); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrKeyringMemring, err)
	}

	span.SetAttributes(
		attribute.Int("coffer.generations", len(cfgGens)),
		attribute.Int("coffer.active_generation", activeGen),
	)
	rlog.InfoAttrs(ctx, "coffer keyring opened",
		slog.Int("generations", len(cfgGens)),
		slog.Int("active_generation", activeGen),
	)

	return &Keyring{Memring: mem}, nil
}

//=============================================================================
// Unexported helpers
//=============================================================================

// validateKeyGens enforces the rule that cfg.Keys must match the set of live
// (non-retired) generations exactly, OR add exactly one new generation equal
// to max(all) + 1 for bootstrap. Retired rows are intentionally ignored.
func validateKeyGens(cfgGens, liveGens []int, maxAll int) error {
	// Create sets of live and cfg generations.
	liveSet := make(map[int]struct{}, len(liveGens))
	for _, g := range liveGens {
		liveSet[g] = struct{}{}
	}
	cfgSet := make(map[int]struct{}, len(cfgGens))
	for _, g := range cfgGens {
		cfgSet[g] = struct{}{}
	}

	// Every live generation must be present in cfg.Keys.
	for _, g := range liveGens {
		if _, ok := cfgSet[g]; !ok {
			return fmt.Errorf("%w (generation %d)", ErrLiveGenMissingInCfg, g)
		}
	}

	// If the number of generations in cfg.Keys is equal to the number of live generations,
	// then every generation in cfg.Keys must be present in the live generations.
	if len(cfgGens) == len(liveGens) {
		for _, g := range cfgGens {
			if _, ok := liveSet[g]; !ok {
				return fmt.Errorf("%w (generation %d)", ErrCfgGenNotInDB, g)
			}
		}
		return nil
	}

	// If the number of generations in cfg.Keys is not equal to the number of live generations,
	// then the number of generations in cfg.Keys must be equal to the number of live generations + 1.
	// This is the case where we are bootstrapping a new generation.
	if len(cfgGens) != len(liveGens)+1 {
		return ErrCfgKeysMismatch
	}

	// The bootstrap generation must be the next generation after the highest live generation.
	bootstrap := maxAll + 1
	if _, ok := cfgSet[bootstrap]; !ok {
		return fmt.Errorf("%w (expected generation %d)", ErrBootstrapNotAllowed, bootstrap)
	}

	// Every generation in cfg.Keys must be present in the live generations, except for the bootstrap generation.
	for _, g := range cfgGens {
		if _, ok := liveSet[g]; !ok && g != bootstrap {
			return fmt.Errorf("%w (generation %d)", ErrBootstrapNonMonotonic, g)
		}
	}
	return nil
}

// verifyGen derives a [purser.Locker] from cfg.Keys[row.Generation] and the
// stored salt/derive_params, and verifies that the resulting key id matches
// the row.
func verifyGen(ctx context.Context, cfg config.CofferConfig, row *models.CofferKey) (purser.Locker, error) {
	var (
		pw  []byte
		lck purser.Locker
		err error
	)

	// Intentionally do not wrap any underlying hex decode error: it would
	// surface the offending byte from the password input.
	if pw, err = cfg.Keys[row.Generation].Decode(); err != nil {
		return nil, fmt.Errorf("%w (generation %d)", ErrPasswordDecode, row.Generation)
	}
	defer purser.Zero(pw)

	if lck, err = lockerFromRow(pw, row); err != nil {
		return nil, fmt.Errorf("generation %d: %w", row.Generation, err)
	}

	if !bytes.Equal(lck.KeyID(), row.KeyID) {
		return nil, fmt.Errorf("%w (generation %d)", ErrKeyIDMismatch, row.Generation)
	}

	return lck, nil
}

// bootstrapGen creates a fresh salt and locker for gen under
// [CurrentLockerSchema], inserts the row, and emits WARN log + metric. If a
// concurrent process inserted the same row first the unique-constraint
// conflict is recovered by verifying the existing row against our password.
func bootstrapGen(ctx context.Context, st store.CofferStore, cfg config.CofferConfig, gen int) (purser.Locker, *models.CofferKey, error) {
	ctx, _, end := teltrace.StartSpan(ctx, tracer, "coffer.bootstrapGen")
	var err error
	defer func() { end("bootstrapped coffer key", err) }()

	// Intentionally do not wrap any underlying hex decode error: it would
	// surface the offending byte from the password input.
	var pw []byte
	if pw, err = cfg.Keys[gen].Decode(); err != nil {
		return nil, nil, fmt.Errorf("%w (generation %d)", ErrPasswordDecode, gen)
	}
	defer purser.Zero(pw)

	var material Material
	if material, err = freshMaterial(CurrentLockerSchema, pw); err != nil {
		return nil, nil, fmt.Errorf("bootstrap generation %d: %w", gen, err)
	}
	defer purser.Zero(material.Salt)

	row := &models.CofferKey{
		Generation:   gen,
		Locker:       CurrentLockerSchema,
		KeyID:        append([]byte(nil), material.Locker.KeyID()...),
		Salt:         material.Salt,
		DeriveParams: material.DeriveParams,
		Retired:      sql.NullTime{},
	}
	if err = st.CreateCofferKey(ctx, row); err != nil {
		if errors.Is(err, merrs.ErrAlreadyExists) {
			// Another serve process beat us to the insert; verify the existing
			// row was derived from the same password and reuse it.
			existing, rerr := st.RetrieveCofferKey(ctx, gen)
			if rerr != nil {
				return nil, nil, fmt.Errorf("%w (generation %d): %w", ErrBootstrapRace, gen, rerr)
			}

			var vlck purser.Locker
			if vlck, err = verifyGen(ctx, cfg, existing); err != nil {
				// verifyGen already wraps its own sentinels (ErrPasswordDecode /
				// ErrKeyIDMismatch / ErrUnsupportedLockerSchema); return it raw.
				return nil, nil, err
			}
			rlog.WarnAttrs(ctx, "coffer key bootstrap race recovered",
				slog.Int("generation", gen),
			)
			return vlck, existing, nil
		}
		return nil, nil, fmt.Errorf("%w (generation %d): %w", ErrBootstrapInsert, gen, err)
	}

	rlog.WarnAttrs(ctx, "coffer key bootstrapped",
		slog.Int("generation", gen),
		slog.String("locker_schema", CurrentLockerSchema),
	)
	if telemetry.CofferKeyBootstrappedCounter != nil {
		telemetry.CofferKeyBootstrappedCounter.Add(ctx, 1,
			metric.WithAttributes(
				attribute.Int("generation", gen),
				attribute.String("locker_schema", CurrentLockerSchema),
			),
		)
	}
	return material.Locker, row, nil
}
