package coffer_test

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/coffer"
	merrs "go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/mock"
	"go.rtnl.ai/endeavor/pkg/store/models/v1"
	"go.rtnl.ai/ulid"
)

// TestRetire_DryRunRollsBack checks that dry-run mode re-seals every secret
// under the retiring generation and bumps ReEncrypted without writing CAS
// updates or marking the key retired in the store.
func TestRetire_DryRunRollsBack(t *testing.T) {
	st, err := mock.Open(nil)
	require.NoError(t, err)
	kr, kids, lockers := setupKeyring(t, 1, 2)
	retireID := kids[1]

	// Build one secret sealed under the retiring locker.
	ns := "test"
	id := ulid.Make()
	ct, err := lockers[1].Seal(ns, []byte("secret"))
	require.NoError(t, err)

	// Store reports a single row and a live gen-1 key record.
	st.OnCountSecrets = func(_ context.Context, _ *models.CofferSecretCursor) (int64, error) {
		return 1, nil
	}
	st.OnListSecrets = func(_ context.Context, _ *models.CofferSecretCursor) (*models.CofferSecretPage, error) {
		return &models.CofferSecretPage{
			Secrets: []*models.CofferSecret{{
				Namespace: ns, ID: id, Ciphertext: ct, KeyID: retireID,
			}},
		}, nil
	}
	st.OnRetrieveCofferKey = func(context.Context, int) (*models.CofferKey, error) {
		return &models.CofferKey{Generation: 1, KeyID: retireID, Retired: sql.NullTime{}}, nil
	}

	// Dry-run migrates in memory only.
	report, err := coffer.Retire(context.Background(), st, kr, 1, 100, true)
	require.NoError(t, err)

	// Re-seal happened; generation was not marked retired.
	require.Equal(t, 1, report.ReEncrypted)
	require.False(t, report.Retired)

	// No durable CAS or retire call.
	st.AssertCalls(t, "CompareAndSwapSecret", 0)
	st.AssertCalls(t, "RetireCofferKey", 0)
	st.AssertCalls(t, "ListSecrets", 1)
}

// TestRetire_RefusesActive returns ErrRetireActiveGen when retirement is
// requested for the generation that is still the active write key.
func TestRetire_RefusesActive(t *testing.T) {
	st, err := mock.Open(nil)
	require.NoError(t, err)
	kr, kids, _ := setupKeyring(t, 1, 2)

	// Ask to retire generation 2, which is the active write key.
	st.OnRetrieveCofferKey = func(context.Context, int) (*models.CofferKey, error) {
		return &models.CofferKey{Generation: 2, KeyID: kids[2], Retired: sql.NullTime{}}, nil
	}

	// Refuses to retire the active generation.
	_, retireErr := coffer.Retire(context.Background(), st, kr, 2, 100, false)
	require.ErrorIs(t, retireErr, coffer.ErrRetireActiveGen)
}

// TestRetire_Success_FullCycle runs a happy-path retire: each row is
// re-sealed under the active locker, CASed, and the generation is marked
// retired in the store.
func TestRetire_Success_FullCycle(t *testing.T) {
	st, err := mock.Open(nil)
	require.NoError(t, err)
	kr, kids, lockers := setupKeyring(t, 1, 2)
	retireID := kids[1]
	activeID := kr.Active().KeyID()

	ns := "test"
	id := ulid.Make()
	ct, err := lockers[1].Seal(ns, []byte("secret"))
	require.NoError(t, err)

	// Gen 1 is eligible to retire; one secret row is waiting.
	st.OnRetrieveCofferKey = func(context.Context, int) (*models.CofferKey, error) {
		return &models.CofferKey{Generation: 1, KeyID: retireID, Retired: sql.NullTime{}}, nil
	}
	st.OnCountSecrets = func(_ context.Context, _ *models.CofferSecretCursor) (int64, error) {
		return 1, nil
	}
	listPages := []*models.CofferSecretPage{
		{Secrets: []*models.CofferSecret{{
			Namespace: ns, ID: id, Ciphertext: ct, KeyID: retireID,
		}}},
		{},
	}
	st.OnListSecrets = func(_ context.Context, _ *models.CofferSecretCursor) (*models.CofferSecretPage, error) {
		if len(listPages) == 0 {
			return &models.CofferSecretPage{}, nil
		}
		page := listPages[0]
		listPages = listPages[1:]
		return page, nil
	}

	// CAS must target the active locker key id.
	st.OnCompareAndSwapSecret = func(_ context.Context, _ string, _ ulid.ULID, _, _ []byte, newKeyID []byte) error {
		require.Equal(t, activeID, newKeyID)
		return nil
	}
	var retiredKeyID []byte
	st.OnRetireCofferKey = func(_ context.Context, gen int, keyID []byte, _ time.Time) error {
		require.Equal(t, 1, gen)
		retiredKeyID = append([]byte(nil), keyID...)
		return nil
	}

	report, err := coffer.Retire(context.Background(), st, kr, 1, 100, false)
	require.NoError(t, err)
	require.True(t, report.Retired)
	require.Equal(t, 1, report.ReEncrypted)
	require.Equal(t, retireID, retiredKeyID)
	st.AssertCalls(t, "ListSecrets", 2)
	st.AssertCalls(t, "CompareAndSwapSecret", 1)
	st.AssertCalls(t, "RetireCofferKey", 1)
}

// TestRetire_OverResealed_Aborts returns ErrRetireOverResealed when more
// rows are migrated than the initial secret count implied.
func TestRetire_OverResealed_Aborts(t *testing.T) {
	st, err := mock.Open(nil)
	require.NoError(t, err)
	kr, kids, lockers := setupKeyring(t, 1, 2)
	retireID := kids[1]

	ns := "test"
	id := ulid.Make()
	ct, err := lockers[1].Seal(ns, []byte("secret"))
	require.NoError(t, err)
	sec := &models.CofferSecret{Namespace: ns, ID: id, Ciphertext: ct, KeyID: retireID}

	// Initial count is one; the same row is still listed after CAS succeeds.
	st.OnRetrieveCofferKey = func(context.Context, int) (*models.CofferKey, error) {
		return &models.CofferKey{Generation: 1, KeyID: retireID, Retired: sql.NullTime{}}, nil
	}
	st.OnCountSecrets = func(_ context.Context, _ *models.CofferSecretCursor) (int64, error) {
		return 1, nil
	}
	st.OnListSecrets = func(_ context.Context, _ *models.CofferSecretCursor) (*models.CofferSecretPage, error) {
		return &models.CofferSecretPage{Secrets: []*models.CofferSecret{sec}}, nil
	}
	st.OnCompareAndSwapSecret = func(context.Context, string, ulid.ULID, []byte, []byte, []byte) error {
		return nil
	}

	_, err = coffer.Retire(context.Background(), st, kr, 1, 100, false)
	require.ErrorIs(t, err, coffer.ErrRetireOverResealed)
}

// TestRetire_PerRowFailure_AbortsImmediately stops on the first row that
// cannot be opened and records a single failure in the report.
func TestRetire_PerRowFailure_AbortsImmediately(t *testing.T) {
	st, err := mock.Open(nil)
	require.NoError(t, err)
	kr, kids, _ := setupKeyring(t, 1, 2)
	retireID := kids[1]

	// Gen 1 key exists; count says one row to migrate.
	st.OnRetrieveCofferKey = func(context.Context, int) (*models.CofferKey, error) {
		return &models.CofferKey{Generation: 1, KeyID: retireID, Retired: sql.NullTime{}}, nil
	}
	st.OnCountSecrets = func(_ context.Context, _ *models.CofferSecretCursor) (int64, error) {
		return 1, nil
	}

	// Ciphertext is not a valid envelope for the retiring locker.
	st.OnListSecrets = func(_ context.Context, _ *models.CofferSecretCursor) (*models.CofferSecretPage, error) {
		return &models.CofferSecretPage{
			Secrets: []*models.CofferSecret{{
				Namespace:  "test",
				ID:         ulid.Make(),
				Ciphertext: []byte("not-a-valid-envelope"),
				KeyID:      retireID,
			}},
		}, nil
	}

	report, err := coffer.Retire(context.Background(), st, kr, 1, 100, false)
	require.ErrorIs(t, err, coffer.ErrRetireRowMigrate)
	require.Len(t, report.Failures, 1)

	// Stops after the first list page; no second pass.
	st.AssertCalls(t, "ListSecrets", 1)
}

// TestRetire_MigrateSecret_AlreadyMigrated_Idempotent counts a row as
// migrated when CAS loses but a re-read shows it already uses the active key id.
func TestRetire_MigrateSecret_AlreadyMigrated_Idempotent(t *testing.T) {
	st, err := mock.Open(nil)
	require.NoError(t, err)
	kr, kids, lockers := setupKeyring(t, 1, 2)
	retireID := kids[1]
	activeID := kr.Active().KeyID()

	ns := "test"
	id := ulid.Make()
	ct, err := lockers[1].Seal(ns, []byte("secret"))
	require.NoError(t, err)

	// One row still tagged with the retiring key id.
	st.OnRetrieveCofferKey = func(context.Context, int) (*models.CofferKey, error) {
		return &models.CofferKey{Generation: 1, KeyID: retireID, Retired: sql.NullTime{}}, nil
	}
	st.OnCountSecrets = func(_ context.Context, _ *models.CofferSecretCursor) (int64, error) {
		return 1, nil
	}
	listPages := []*models.CofferSecretPage{
		{Secrets: []*models.CofferSecret{{
			Namespace: ns, ID: id, Ciphertext: ct, KeyID: retireID,
		}}},
		{},
	}
	st.OnListSecrets = func(_ context.Context, _ *models.CofferSecretCursor) (*models.CofferSecretPage, error) {
		if len(listPages) == 0 {
			return &models.CofferSecretPage{}, nil
		}
		page := listPages[0]
		listPages = listPages[1:]
		return page, nil
	}

	// CAS fails because another writer already migrated the row.
	st.OnCompareAndSwapSecret = func(context.Context, string, ulid.ULID, []byte, []byte, []byte) error {
		return merrs.ErrCASFailed
	}

	// Re-read shows the row already carries the active key id.
	st.OnRetrieveSecret = func(_ context.Context, _ string, _ ulid.ULID) (*models.CofferSecret, error) {
		return &models.CofferSecret{
			Namespace: ns, ID: id, Ciphertext: ct, KeyID: activeID,
		}, nil
	}
	st.OnRetireCofferKey = func(context.Context, int, []byte, time.Time) error { return nil }

	report, err := coffer.Retire(context.Background(), st, kr, 1, 100, false)
	require.NoError(t, err)
	require.Equal(t, 1, report.ReEncrypted)
	st.AssertCalls(t, "ListSecrets", 2)
	st.AssertCalls(t, "CompareAndSwapSecret", 1)
}

// TestRetire_MigrateSecret_CASConflict_RetriesUnderNew retries CAS after a
// conflict when another writer changed the ciphertext but the row still
// references the retiring key id.
func TestRetire_MigrateSecret_CASConflict_RetriesUnderNew(t *testing.T) {
	st, err := mock.Open(nil)
	require.NoError(t, err)
	kr, kids, lockers := setupKeyring(t, 1, 2)
	retireID := kids[1]

	ns := "test"
	id := ulid.Make()
	ct, err := lockers[1].Seal(ns, []byte("secret"))
	require.NoError(t, err)

	// Simulated concurrent writer changed the stored ciphertext.
	freshCT, err := lockers[1].Seal(ns, []byte("rotated"))
	require.NoError(t, err)

	st.OnRetrieveCofferKey = func(context.Context, int) (*models.CofferKey, error) {
		return &models.CofferKey{Generation: 1, KeyID: retireID, Retired: sql.NullTime{}}, nil
	}
	st.OnCountSecrets = func(_ context.Context, _ *models.CofferSecretCursor) (int64, error) {
		return 1, nil
	}
	listPages := []*models.CofferSecretPage{
		{Secrets: []*models.CofferSecret{{
			Namespace: ns, ID: id, Ciphertext: ct, KeyID: retireID,
		}}},
		{},
	}
	st.OnListSecrets = func(_ context.Context, _ *models.CofferSecretCursor) (*models.CofferSecretPage, error) {
		if len(listPages) == 0 {
			return &models.CofferSecretPage{}, nil
		}
		page := listPages[0]
		listPages = listPages[1:]
		return page, nil
	}

	// First CAS sees stale bytes; second CAS matches the refreshed ciphertext.
	casSteps := []struct {
		wantOld []byte
		err     error
	}{
		{wantOld: ct, err: merrs.ErrCASFailed},
		{wantOld: freshCT, err: nil},
	}
	st.OnCompareAndSwapSecret = func(_ context.Context, _ string, _ ulid.ULID, oldCipher, _, _ []byte) error {
		require.NotEmpty(t, casSteps, "unexpected CompareAndSwapSecret call")
		step := casSteps[0]
		casSteps = casSteps[1:]
		require.Equal(t, step.wantOld, oldCipher)
		return step.err
	}
	st.OnRetrieveSecret = func(_ context.Context, _ string, _ ulid.ULID) (*models.CofferSecret, error) {
		return &models.CofferSecret{
			Namespace: ns, ID: id, Ciphertext: freshCT, KeyID: retireID,
		}, nil
	}
	st.OnRetireCofferKey = func(context.Context, int, []byte, time.Time) error { return nil }

	_, err = coffer.Retire(context.Background(), st, kr, 1, 100, false)
	require.NoError(t, err)
	st.AssertCalls(t, "ListSecrets", 2)
	st.AssertCalls(t, "CompareAndSwapSecret", 2)
}

// TestRetire_AlreadyRetired returns ErrRetireAlreadyRetired when the
// generation was already marked retired in the database.
func TestRetire_AlreadyRetired(t *testing.T) {
	st, err := mock.Open(nil)
	require.NoError(t, err)
	kr, kids, _ := setupKeyring(t, 1, 2)

	// Gen 1 row already has retired set in the database.
	st.OnRetrieveCofferKey = func(context.Context, int) (*models.CofferKey, error) {
		return &models.CofferKey{
			Generation: 1,
			KeyID:      kids[1],
			Retired:    sql.NullTime{Valid: true, Time: time.Now().UTC()},
		}, nil
	}

	_, err = coffer.Retire(context.Background(), st, kr, 1, 100, false)

	// Fails before any migrate work starts.
	require.ErrorIs(t, err, coffer.ErrRetireAlreadyRetired)
}

// TestRetire_LockerMissing returns ErrRetireLockerMissing when the keyring
// cannot resolve a locker for the retiring key id.
func TestRetire_LockerMissing(t *testing.T) {
	st, err := mock.Open(nil)
	require.NoError(t, err)

	// Keyring only has generation 2 loaded.
	kr, _, _ := setupKeyring(t, 2)
	unknownID := []byte("unknown-key-id")

	// DB row points at a key id the keyring cannot route.
	st.OnRetrieveCofferKey = func(context.Context, int) (*models.CofferKey, error) {
		return &models.CofferKey{Generation: 1, KeyID: unknownID, Retired: sql.NullTime{}}, nil
	}

	_, err = coffer.Retire(context.Background(), st, kr, 1, 100, false)
	require.ErrorIs(t, err, coffer.ErrRetireLockerMissing)
}

// TestRetire_NoRowsToMigrate marks the generation retired without listing
// or CAS when no secrets remain for that key id.
func TestRetire_NoRowsToMigrate(t *testing.T) {
	st, err := mock.Open(nil)
	require.NoError(t, err)
	kr, kids, _ := setupKeyring(t, 1, 2)
	retireID := kids[1]

	st.OnRetrieveCofferKey = func(context.Context, int) (*models.CofferKey, error) {
		return &models.CofferKey{Generation: 1, KeyID: retireID, Retired: sql.NullTime{}}, nil
	}

	// Count is zero so listing is skipped.
	st.OnCountSecrets = func(_ context.Context, _ *models.CofferSecretCursor) (int64, error) {
		return 0, nil
	}
	st.OnRetireCofferKey = func(context.Context, int, []byte, time.Time) error { return nil }

	report, err := coffer.Retire(context.Background(), st, kr, 1, 100, false)
	require.NoError(t, err)
	require.True(t, report.Retired)
	require.Equal(t, 0, report.ReEncrypted)
	st.AssertCalls(t, "ListSecrets", 0)
	st.AssertCalls(t, "CompareAndSwapSecret", 0)
}

// TestRetire_MultiBatch migrates several secrets across paginated list calls
// when the batch size is smaller than the row count.
func TestRetire_MultiBatch(t *testing.T) {
	st, err := mock.Open(nil)
	require.NoError(t, err)
	kr, kids, lockers := setupKeyring(t, 1, 2)
	retireID := kids[1]

	// Three distinct secrets, each sealed under gen 1.
	makeRow := func() *models.CofferSecret {
		ns := "test"
		id := ulid.Make()
		ct, err := lockers[1].Seal(ns, []byte("secret"))
		require.NoError(t, err)
		return &models.CofferSecret{Namespace: ns, ID: id, Ciphertext: ct, KeyID: retireID}
	}
	rows := []*models.CofferSecret{makeRow(), makeRow(), makeRow()}

	st.OnRetrieveCofferKey = func(context.Context, int) (*models.CofferKey, error) {
		return &models.CofferKey{Generation: 1, KeyID: retireID, Retired: sql.NullTime{}}, nil
	}
	st.OnCountSecrets = func(_ context.Context, _ *models.CofferSecretCursor) (int64, error) {
		return 3, nil
	}

	// One row per list call; empty page ends pagination.
	listPages := []*models.CofferSecretPage{
		{Secrets: []*models.CofferSecret{rows[0]}},
		{Secrets: []*models.CofferSecret{rows[1]}},
		{Secrets: []*models.CofferSecret{rows[2]}},
		{},
	}
	st.OnListSecrets = func(_ context.Context, _ *models.CofferSecretCursor) (*models.CofferSecretPage, error) {
		if len(listPages) == 0 {
			return &models.CofferSecretPage{}, nil
		}
		page := listPages[0]
		listPages = listPages[1:]
		return page, nil
	}
	st.OnCompareAndSwapSecret = func(context.Context, string, ulid.ULID, []byte, []byte, []byte) error {
		return nil
	}
	st.OnRetireCofferKey = func(context.Context, int, []byte, time.Time) error { return nil }

	// Batch size 1 forces four list calls for three rows plus a terminal empty page.
	report, err := coffer.Retire(context.Background(), st, kr, 1, 1, false)
	require.NoError(t, err)
	require.Equal(t, 3, report.ReEncrypted)
	st.AssertCalls(t, "ListSecrets", 4)
	st.AssertCalls(t, "CompareAndSwapSecret", 3)
}

// TestRetire_ExplainRetireFailure_SecretsRemain returns ErrRetireSecretsRemain
// when RetireCofferKey fails and secrets still reference the retiring key id.
func TestRetire_ExplainRetireFailure_SecretsRemain(t *testing.T) {
	st, err := mock.Open(nil)
	require.NoError(t, err)
	kr, kids, _ := setupKeyring(t, 1, 2)
	retireID := kids[1]

	st.OnRetrieveCofferKey = func(context.Context, int) (*models.CofferKey, error) {
		return &models.CofferKey{Generation: 1, KeyID: retireID, Retired: sql.NullTime{}}, nil
	}

	// Post-migrate count still sees rows for this key id.
	st.OnCountSecrets = func(_ context.Context, cursor *models.CofferSecretCursor) (int64, error) {
		if cursor != nil && len(cursor.KeyID) > 0 {
			return 2, nil
		}
		return 0, nil
	}

	// Listing returns nothing during migrate.
	st.OnListSecrets = func(_ context.Context, _ *models.CofferSecretCursor) (*models.CofferSecretPage, error) {
		return &models.CofferSecretPage{}, nil
	}

	// RetireCofferKey fails as if the row vanished.
	st.OnRetireCofferKey = func(context.Context, int, []byte, time.Time) error {
		return merrs.ErrNotFound
	}

	_, err = coffer.Retire(context.Background(), st, kr, 1, 100, false)
	require.ErrorIs(t, err, coffer.ErrRetireSecretsRemain)
}

// TestRetire_ExplainRetireFailure_NowActive checks explainRetireFailure maps
// NotFound to ErrRetireActiveGen when the retiring key id matches active.
func TestRetire_ExplainRetireFailure_NowActive(t *testing.T) {
	kr, _, _ := setupKeyring(t, 1, 2)
	active := kr.Active()
	row := &models.CofferKey{
		Generation: 1,
		KeyID:      append([]byte(nil), active.KeyID()...),
	}

	st, err := mock.Open(nil)
	require.NoError(t, err)
	st.OnCountSecrets = func(_ context.Context, _ *models.CofferSecretCursor) (int64, error) {
		return 0, nil
	}

	err = coffer.ExplainRetireFailureForTest(
		context.Background(), st, row, active, merrs.ErrNotFound, 1,
	)
	require.ErrorIs(t, err, coffer.ErrRetireActiveGen)
}

// TestRetire_ExplainRetireFailure_NowAlreadyRetired checks explainRetireFailure
// maps NotFound to ErrRetireAlreadyRetired when the row is already retired.
func TestRetire_ExplainRetireFailure_NowAlreadyRetired(t *testing.T) {
	kr, kids, _ := setupKeyring(t, 1, 2)
	row := &models.CofferKey{
		Generation: 1,
		KeyID:      kids[1],
		Retired:    sql.NullTime{Valid: true, Time: time.Now().UTC()},
	}

	st, err := mock.Open(nil)
	require.NoError(t, err)
	st.OnCountSecrets = func(_ context.Context, _ *models.CofferSecretCursor) (int64, error) {
		return 0, nil
	}

	err = coffer.ExplainRetireFailureForTest(
		context.Background(), st, row, kr.Active(), merrs.ErrNotFound, 1,
	)
	require.ErrorIs(t, err, coffer.ErrRetireAlreadyRetired)
}

// TestRetire_ExplainRetireFailure_GenericNotFound checks that other NotFound
// cases from RetireCofferKey surface as ErrRetireMarkRetired.
func TestRetire_ExplainRetireFailure_GenericNotFound(t *testing.T) {
	kr, kids, _ := setupKeyring(t, 1, 2)
	row := &models.CofferKey{
		Generation: 1,
		KeyID:      kids[1],
	}

	st, err := mock.Open(nil)
	require.NoError(t, err)
	st.OnCountSecrets = func(_ context.Context, _ *models.CofferSecretCursor) (int64, error) {
		return 0, nil
	}

	err = coffer.ExplainRetireFailureForTest(
		context.Background(), st, row, kr.Active(), merrs.ErrNotFound, 1,
	)
	require.ErrorIs(t, err, coffer.ErrRetireMarkRetired)
}

// TestRetire_CountSecretsFailure checks that CountSecrets errors during
// migrate wrap ErrRetireCountSecrets.
func TestRetire_CountSecretsFailure(t *testing.T) {
	st, err := mock.Open(nil)
	require.NoError(t, err)
	kr, kids, _ := setupKeyring(t, 1, 2)
	retireID := kids[1]

	st.OnRetrieveCofferKey = func(context.Context, int) (*models.CofferKey, error) {
		return &models.CofferKey{Generation: 1, KeyID: retireID, Retired: sql.NullTime{}}, nil
	}
	countErr := errors.New("count failed")
	st.OnCountSecrets = func(_ context.Context, _ *models.CofferSecretCursor) (int64, error) {
		return 0, countErr
	}

	_, err = coffer.Retire(context.Background(), st, kr, 1, 100, false)
	require.ErrorIs(t, err, coffer.ErrRetireCountSecrets)
	require.ErrorIs(t, err, countErr)
}

// TestRetire_ListSecretsFailure checks that ListSecrets errors during
// migrate wrap ErrRetireListSecrets.
func TestRetire_ListSecretsFailure(t *testing.T) {
	st, err := mock.Open(nil)
	require.NoError(t, err)
	kr, kids, _ := setupKeyring(t, 1, 2)
	retireID := kids[1]

	st.OnRetrieveCofferKey = func(context.Context, int) (*models.CofferKey, error) {
		return &models.CofferKey{Generation: 1, KeyID: retireID, Retired: sql.NullTime{}}, nil
	}
	st.OnCountSecrets = func(_ context.Context, _ *models.CofferSecretCursor) (int64, error) {
		return 1, nil
	}
	listErr := errors.New("list failed")
	st.OnListSecrets = func(_ context.Context, _ *models.CofferSecretCursor) (*models.CofferSecretPage, error) {
		return nil, listErr
	}

	_, err = coffer.Retire(context.Background(), st, kr, 1, 100, false)
	require.ErrorIs(t, err, coffer.ErrRetireListSecrets)
	require.ErrorIs(t, err, listErr)
}

// TestRetire_RetrieveCofferKeyFailure checks that RetrieveCofferKey errors
// at the start of retire wrap ErrRetireRetrieveGen.
func TestRetire_RetrieveCofferKeyFailure(t *testing.T) {
	st, err := mock.Open(nil)
	require.NoError(t, err)
	kr, _, _ := setupKeyring(t, 1, 2)

	retrieveErr := errors.New("retrieve failed")
	st.OnRetrieveCofferKey = func(context.Context, int) (*models.CofferKey, error) {
		return nil, retrieveErr
	}

	_, err = coffer.Retire(context.Background(), st, kr, 1, 100, false)
	require.ErrorIs(t, err, coffer.ErrRetireRetrieveGen)
	require.ErrorIs(t, err, retrieveErr)
}
