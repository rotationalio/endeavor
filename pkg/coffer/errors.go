package coffer

// Sentinel errors returned by the coffer package. All errors produced by
// code in this package wrap one of these sentinels so callers can branch
// with [errors.Is]; underlying causes (store errors, decode errors) are
// joined with a second %w when present.

import "errors"

// Init / wiring sentinels.
var (
	// ErrNilStore is returned by [Init] when the supplied store is nil.
	ErrNilStore = errors.New("coffer: nil store")

	// ErrInit is the umbrella sentinel for any failure inside [Init]; the
	// underlying cause (open keyring, hold construction, purser composition)
	// is joined onto it with %w.
	ErrInit = errors.New("coffer: initialization failed")
)

// Keyring open / configuration validation sentinels.
var (
	// ErrKeyringOpen wraps any failure inside [OpenKeyring]; more specific
	// sentinels (below) are joined onto it where appropriate.
	ErrKeyringOpen = errors.New("coffer: open keyring failed")

	// ErrKeyringList is returned when the database call to load
	// coffer_keys fails.
	ErrKeyringList = errors.New("coffer: list coffer_keys failed")

	// ErrKeyringMemring is returned when the in-memory keyring (memring)
	// rejects the assembled lockers.
	ErrKeyringMemring = errors.New("coffer: memring construction failed")

	// ErrActiveGenMissing means the active generation declared by config
	// has no matching locker in the assembled keyring; usually indicates a
	// programming error in [OpenKeyring].
	ErrActiveGenMissing = errors.New("coffer: active generation has no locker")

	// ErrLiveGenMissingInCfg is returned when a non-retired coffer_keys row
	// is present in the database but the operator did not include the
	// matching password in cfg.Keys.
	ErrLiveGenMissingInCfg = errors.New("coffer: live generation missing from cfg.Keys")

	// ErrCfgGenNotInDB is returned when cfg.Keys names a generation that is
	// not present (live) in coffer_keys; either the operator drifted from
	// the database or a bootstrap row is missing.
	ErrCfgGenNotInDB = errors.New("coffer: cfg.Keys generation is not live in database")

	// ErrCfgKeysMismatch is returned when cfg.Keys and the live generations
	// in coffer_keys differ by more than one row (only a single bootstrap
	// addition is allowed per startup).
	ErrCfgKeysMismatch = errors.New("coffer: cfg.Keys must match live generations or add exactly one bootstrap generation")

	// ErrBootstrapNotAllowed is returned when cfg.Keys adds a generation
	// other than max(coffer_keys.generation)+1.
	ErrBootstrapNotAllowed = errors.New("coffer: cfg.Keys may only add the next generation for bootstrap")

	// ErrBootstrapNonMonotonic is returned when an in-flight cfg.Keys
	// extension would introduce a non-monotonic generation.
	ErrBootstrapNonMonotonic = errors.New("coffer: bootstrap generation must be strictly the next generation")
)

// Key derivation / verification sentinels.
var (
	// ErrPasswordDecode is returned when a cfg.Keys hex password cannot be
	// decoded prior to key derivation.
	ErrPasswordDecode = errors.New("coffer: decode key password failed")

	// ErrKeyIDMismatch is returned when a derived key id does not match the
	// key id persisted in coffer_keys; typically means the configured
	// password for that generation is wrong (or the row was tampered with).
	ErrKeyIDMismatch = errors.New("coffer: derived key id does not match database")

	// ErrUnsupportedLockerSchema is returned when a coffer_keys row names a
	// locker schema this binary does not know how to derive (typically
	// because the row was written by a newer release). Callers should
	// surface a clear "upgrade Endeavor" message to operators.
	ErrUnsupportedLockerSchema = errors.New("coffer: unsupported locker schema")
)

// Bootstrap insert sentinels.
var (
	// ErrBootstrapInsert wraps the CreateCofferKey failure during bootstrap.
	ErrBootstrapInsert = errors.New("coffer: bootstrap insert failed")

	// ErrBootstrapRace wraps the unique-conflict recovery path during
	// bootstrap (RetrieveCofferKey or re-verify failed).
	ErrBootstrapRace = errors.New("coffer: bootstrap race recovery failed")
)

// Hold adapter sentinels.
var (
	// ErrResolveKeyID is returned when [SecretHold] cannot route ciphertext
	// to a registered locker (envelope key id unknown / unparseable).
	ErrResolveKeyID = errors.New("coffer: resolve key id from ciphertext failed")
)

// Identifier sentinels.
var (
	// ErrInvalidULIDLen is returned by [ULIDIdentifier.UnmarshalBinary]
	// when src is not exactly 16 bytes.
	ErrInvalidULIDLen = errors.New("coffer: ulid raw id must be 16 bytes")
)

// Retire sentinels.
var (
	// ErrRetire is the umbrella sentinel for any failure inside [Retire];
	// the more specific sentinels below are joined onto it where useful.
	ErrRetire = errors.New("coffer retire: operation failed")

	// ErrRetireRetrieveGen is returned when fetching the coffer_keys row
	// for the target generation fails.
	ErrRetireRetrieveGen = errors.New("coffer retire: retrieve generation failed")

	// ErrRetireAlreadyRetired is returned when the target generation is
	// already marked retired.
	ErrRetireAlreadyRetired = errors.New("coffer retire: generation already retired")

	// ErrRetireActiveGen is returned when the caller asks to retire the
	// currently-active write key.
	ErrRetireActiveGen = errors.New("coffer retire: cannot retire active generation")

	// ErrRetireLockerMissing is returned when the keyring has no locker for
	// the target generation (the password is missing from cfg.Keys).
	ErrRetireLockerMissing = errors.New("coffer retire: generation locker not in keyring")

	// ErrRetireCountSecrets wraps a CountSecrets failure during retire.
	ErrRetireCountSecrets = errors.New("coffer retire: count secrets failed")

	// ErrRetireListSecrets wraps a ListSecrets failure during retire.
	ErrRetireListSecrets = errors.New("coffer retire: list secrets failed")

	// ErrRetireRowMigrate is returned when a single secret cannot be
	// re-encrypted under the active key (abort condition for the whole
	// retire so the loop cannot spin on a stuck row).
	ErrRetireRowMigrate = errors.New("coffer retire: row failed to migrate")

	// ErrRetireOverResealed is returned when the re-encrypted count exceeds
	// the initial population, suggesting a concurrent writer is inserting
	// rows under the retiring key id.
	ErrRetireOverResealed = errors.New("coffer retire: re-encrypted more rows than initial count")

	// ErrRetireSecretsRemain is returned when [explainRetireFailure]
	// detects rows still sealed under the generation that should have been
	// drained before retirement.
	ErrRetireSecretsRemain = errors.New("coffer retire: secrets still sealed under generation")

	// ErrRetireMarkRetired wraps a [store.CofferStore.RetireCofferKey]
	// failure that is not otherwise diagnosable by [explainRetireFailure].
	ErrRetireMarkRetired = errors.New("coffer retire: mark generation retired failed")

	// ErrRetireListKeys wraps a [store.CofferStore.ListCofferKeys] failure
	// raised while gathering the metadata table for the operator
	// confirmation step (see [RunOperatorRetireKey]).
	ErrRetireListKeys = errors.New("coffer retire: list coffer keys failed")

	// ErrRetireConfirmMismatch is returned by the operator confirmation
	// step when the typed password does not match the configured
	// password for the retiring generation (in either decoded or hex
	// form). Returned before [Retire] runs so no database writes happen
	// on a wrong-password confirmation.
	ErrRetireConfirmMismatch = errors.New("coffer retire: password confirmation does not match")

	// ErrRetireConfirmCanceled is returned by the operator confirmation
	// step when the operator submits empty input (or stdin closes)
	// before typing the password.
	ErrRetireConfirmCanceled = errors.New("coffer retire: operator canceled confirmation")
)
