package coffer_test

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/coffer"
	"go.rtnl.ai/endeavor/pkg/config/conftest"
	endeavorerrs "go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/mock"
	models "go.rtnl.ai/endeavor/pkg/store/models/v1"
	"go.rtnl.ai/endeavor/pkg/store/txn"
	"go.rtnl.ai/ulid"
)

// TestRetire_sameKey rejects identical old and new lockers.
func TestRetire_sameKey(t *testing.T) {
	lck := testLocker(t, conftest.TestCofferDefaultPEMHex)
	st, err := mock.Open(nil)
	require.NoError(t, err)
	_, err = coffer.Retire(context.Background(), st, lck, lck, true)
	require.ErrorIs(t, err, coffer.ErrRetireSameKey)
}

// TestRetire_dryRun_noExclusiveLock validates crypto without LockCofferTables or Commit.
func TestRetire_dryRun_noExclusiveLock(t *testing.T) {
	// Set up old and new lockers for the dry-run retirement test.
	oldLck := testLocker(t, conftest.TestCofferDefaultPEMHex)
	newLck := testLocker(t, conftest.TestCofferKey2PEMHex)
	oldRow := liveKeyRow(t, "", oldLck)

	// Create a ciphertext using the old locker as would be found in storage.
	plainCT, err := oldLck.Seal("app", []byte("secret"))
	require.NoError(t, err)

	// Set up a spy transaction in read-only (dry run) mode.
	spy := newRetireMockTxn(true)

	// Mock retrieval of the old key row.
	spy.OnRetrieveCofferKey = func(keyID []byte) (*models.CofferKey, error) {
		require.Equal(t, oldLck.KeyID(), keyID)
		return oldRow, nil
	}

	// Mock listing secrets to return a single secret under the old key.
	spy.OnListSecrets = func(*models.CofferSecretCursor) (*models.CofferSecretPage, error) {
		return &models.CofferSecretPage{Secrets: []*models.CofferSecret{{
			Namespace:  "app",
			ID:         ulid.MakeSecure(),
			Ciphertext: plainCT,
			KeyID:      oldLck.KeyID(),
		}}}, nil
	}

	// Open a mock store and override Begin to enforce readonly transaction options.
	st, err := mock.Open(nil)
	require.NoError(t, err)
	st.OnBegin = func(_ context.Context, opts *sql.TxOptions) (txn.Txn, error) {
		require.NotNil(t, opts)
		require.True(t, opts.ReadOnly)         // Ensure the txn is read-only.
		require.Equal(t, store.ReadOpts, opts) // Should use the correct store option.
		return spy, nil
	}

	// Run the Retire function in dry-run mode and check results.
	report, err := coffer.Retire(context.Background(), st, oldLck, newLck, true)
	require.NoError(t, err)
	require.True(t, report.DryRun)         // Confirm dry-run was respected.
	require.Equal(t, 1, report.Candidates) // Should find one candidate secret.
	spy.AssertCalls(t, "LockCofferTables", 0)
	spy.AssertRollback(t)
	spy.AssertNoCommit(t)
}

// TestRetire_live_commitsWhenAllStepsSucceed performs CAS, insert, and retire in one txn.
func TestRetire_live_commitsWhenAllStepsSucceed(t *testing.T) {
	// Set up old and new lockers to simulate a key retirement event.
	oldLck := testLocker(t, conftest.TestCofferDefaultPEMHex) // Old (to be retired) locker
	newLck := testLocker(t, conftest.TestCofferKey2PEMHex)    // New (replacement) locker
	oldRow := liveKeyRow(t, "", oldLck)                       // DB row for the old locker
	plainCT, err := oldLck.Seal("app", []byte("secret"))      // Encrypt a secret with the old locker
	require.NoError(t, err)
	secID := ulid.MakeSecure() // Generate a unique secret ID

	// In-memory state updated by the spy txn and read back via store hooks after commit.
	keys := map[string]*models.CofferKey{string(oldLck.KeyID()): oldRow}
	secret := &models.CofferSecret{
		Namespace:  "app",
		ID:         secID,
		Ciphertext: append([]byte(nil), plainCT...),
		KeyID:      append([]byte(nil), oldLck.KeyID()...),
	}

	// Build a mock transaction to simulate the live retirement path (not dry-run).
	spy := newRetireMockTxn(false)

	// OnRetrieveCofferKey: load the live old key row so Retire can list candidates.
	spy.OnRetrieveCofferKey = func([]byte) (*models.CofferKey, error) {
		return oldRow, nil
	}

	// OnListSecrets: return the single secret still sealed under the old key id.
	spy.OnListSecrets = func(*models.CofferSecretCursor) (*models.CofferSecretPage, error) {
		return &models.CofferSecretPage{Secrets: []*models.CofferSecret{{
			Namespace:  secret.Namespace,
			ID:         secret.ID,
			Ciphertext: secret.Ciphertext,
			KeyID:      secret.KeyID,
		}}}, nil
	}

	// OnCompareAndSwapSecret: apply reseal output from Retire into in-memory secret state.
	spy.OnCompareAndSwapSecret = func(_ string, id ulid.ULID, _, newCipher, newKeyID []byte) error {
		require.Equal(t, secID, id)
		secret.Ciphertext = append([]byte(nil), newCipher...)
		secret.KeyID = append([]byte(nil), newKeyID...)
		return nil
	}

	// OnCountSecrets: after reseal, the secret no longer matches the old key id, so count is zero.
	spy.OnCountSecrets = func(cur *models.CofferSecretCursor) (int64, error) {
		if bytes.Equal(secret.KeyID, cur.KeyID) {
			return 1, nil
		}
		return 0, nil
	}

	// OnCreateCofferKey: persist the new live key row Retire builds from the next locker.
	spy.OnCreateCofferKey = func(row *models.CofferKey) error {
		keys[string(row.KeyID)] = row
		return nil
	}

	// OnMarkCofferKeyRetired: stamp the old key row retired at the time Retire supplies.
	spy.OnMarkCofferKeyRetired = func(keyID []byte, at time.Time) error {
		keys[string(keyID)].Retired = sql.NullTime{Time: at, Valid: true}
		return nil
	}

	// OnCommit: allow retireLive to finish successfully after all txn steps succeed.
	spy.OnCommit = func() error { return nil }

	// Open a mock store and override Begin to enforce write transaction options.
	st, err := mock.Open(nil)
	require.NoError(t, err)

	// OnBegin: assert live retire opens a write txn and hand back the spy.
	st.OnBegin = func(_ context.Context, opts *sql.TxOptions) (txn.Txn, error) {
		require.NotNil(t, opts)
		require.False(t, opts.ReadOnly)
		require.Equal(t, store.WriteOpts, opts)
		return spy, nil
	}

	// OnRetrieveCofferKey: read committed key rows for post-commit retirement checks.
	st.OnRetrieveCofferKey = func(_ context.Context, keyID []byte) (*models.CofferKey, error) {
		row, ok := keys[string(keyID)]
		if !ok {
			return nil, endeavorerrs.ErrNotFound
		}
		return row, nil
	}

	// OnCountSecrets: confirm no secrets remain under the old key id after commit.
	st.OnCountSecrets = func(_ context.Context, cur *models.CofferSecretCursor) (int64, error) {
		if bytes.Equal(secret.KeyID, cur.KeyID) {
			return 1, nil
		}
		return 0, nil
	}

	// OnRetrieveSecret: return the resealed secret for decrypt and KeyID assertions.
	st.OnRetrieveSecret = func(_ context.Context, namespace string, id ulid.ULID) (*models.CofferSecret, error) {
		if namespace != secret.Namespace || id != secret.ID {
			return nil, endeavorerrs.ErrNotFound
		}
		return &models.CofferSecret{
			Namespace:  secret.Namespace,
			ID:         secret.ID,
			Ciphertext: append([]byte(nil), secret.Ciphertext...),
			KeyID:      append([]byte(nil), secret.KeyID...),
		}, nil
	}

	// Perform the retirement and check that all intended steps and invariants succeeded.
	report, err := coffer.Retire(context.Background(), st, oldLck, newLck, false)
	require.NoError(t, err)
	require.True(t, report.Retired)           // The report should indicate a successful retirement
	require.Equal(t, 1, report.Resealed)      // Exactly one secret was resealed
	spy.AssertCalls(t, "LockCofferTables", 1) // Locking should have been called once
	spy.AssertCommit(t)                       // The txn should have committed

	// Verify the old key is now retired and the new key is live.
	oldRow, err = st.RetrieveCofferKey(context.Background(), oldLck.KeyID())
	require.NoError(t, err)
	require.True(t, oldRow.Retired.Valid)
	newRow, err := st.RetrieveCofferKey(context.Background(), newLck.KeyID())
	require.NoError(t, err)
	require.False(t, newRow.Retired.Valid)
	require.NoError(t, coffer.VerifyShibbolethForTest(newLck, newRow))

	// Verify no secrets remain under the old key.
	n, err := st.CountSecrets(context.Background(), &models.CofferSecretCursor{KeyID: oldLck.KeyID()})
	require.NoError(t, err)
	require.Equal(t, int64(0), n)

	// Verify the retrieved ciphertext can be decrypted with the new key.
	gotCT, err := st.RetrieveSecret(context.Background(), "app", secID)
	require.NoError(t, err)
	plain, err := newLck.Open("app", gotCT.Ciphertext)
	require.NoError(t, err)
	require.True(t, bytes.Equal([]byte("secret"), plain))

	// Verify the persistence: the underlying CofferSecret now points to the new key.
	sec, err := st.RetrieveSecret(context.Background(), "app", secID)
	require.NoError(t, err)
	require.Equal(t, newLck.KeyID(), sec.KeyID)
}

// TestRetire_live_rollbackOnCASFailure does not commit when CAS fails.
func TestRetire_live_rollbackOnCASFailure(t *testing.T) {
	// Setup test locker keys for the old and new lockers.
	oldLck := testLocker(t, conftest.TestCofferDefaultPEMHex)
	newLck := testLocker(t, conftest.TestCofferKey2PEMHex)
	// Create a live row for the old key.
	oldRow := liveKeyRow(t, "", oldLck)
	// Seal some plaintext as the old key to simulate a real ciphertext.
	plainCT, err := oldLck.Seal("app", []byte("secret"))
	require.NoError(t, err)

	// Setup the mock transaction for the retire operation. Simulate failure on CompareAndSwap.
	spy := newRetireMockTxn(false)
	// Return the old row when retrieving the coffer key.
	spy.OnRetrieveCofferKey = func([]byte) (*models.CofferKey, error) { return oldRow, nil }
	// List a single secret sealed with the old key.
	spy.OnListSecrets = func(*models.CofferSecretCursor) (*models.CofferSecretPage, error) {
		return &models.CofferSecretPage{Secrets: []*models.CofferSecret{{
			Namespace: "app", ID: ulid.MakeSecure(), Ciphertext: plainCT, KeyID: oldLck.KeyID(),
		}}}, nil
	}
	// Simulate CompareAndSwap failure (CAS error) to trigger a rollback.
	spy.OnCompareAndSwapSecret = func(string, ulid.ULID, []byte, []byte, []byte) error {
		return endeavorerrs.ErrCASFailed
	}

	// Setup the mock store and patch OnBegin to return the spy txn.
	st, err := mock.Open(nil)
	require.NoError(t, err)
	st.OnBegin = func(context.Context, *sql.TxOptions) (txn.Txn, error) {
		return spy, nil
	}

	// Run the Retire operation. Should error due to CAS failure and NOT commit the txn.
	_, err = coffer.Retire(context.Background(), st, oldLck, newLck, false)
	require.Error(t, err)
	spy.AssertNoCommit(t)
}

// TestRetire_live_rollbackOnCreateKeyFailure does not commit when the new key row cannot be inserted.
func TestRetire_live_rollbackOnCreateKeyFailure(t *testing.T) {
	// Setup test lockers for old and new keys.
	oldLck := testLocker(t, conftest.TestCofferDefaultPEMHex)
	newLck := testLocker(t, conftest.TestCofferKey2PEMHex)
	// Create a live key row for the old key.
	oldRow := liveKeyRow(t, "", oldLck)
	// Seal a plaintext secret using the old key.
	plainCT, err := oldLck.Seal("app", []byte("secret"))
	require.NoError(t, err)

	// Setup a mock transaction that simulates error on key creation (insertion).
	spy := newRetireMockTxn(false)
	// Return the old row when retrieving the coffer key.
	spy.OnRetrieveCofferKey = func([]byte) (*models.CofferKey, error) { return oldRow, nil }
	// List a single secret sealed with the old key.
	spy.OnListSecrets = func(*models.CofferSecretCursor) (*models.CofferSecretPage, error) {
		return &models.CofferSecretPage{Secrets: []*models.CofferSecret{{
			Namespace: "app", ID: ulid.MakeSecure(), Ciphertext: plainCT, KeyID: oldLck.KeyID(),
		}}}, nil
	}
	// Allow CompareAndSwap to succeed.
	spy.OnCompareAndSwapSecret = func(string, ulid.ULID, []byte, []byte, []byte) error { return nil }
	// Simulate zero secrets remaining after reseal.
	spy.OnCountSecrets = func(*models.CofferSecretCursor) (int64, error) { return 0, nil }
	// Allow marking the old key as retired to succeed.
	spy.OnMarkCofferKeyRetired = func([]byte, time.Time) error { return nil }
	// Simulate failure when trying to insert the new key (insertion error).
	spy.OnCreateCofferKey = func(*models.CofferKey) error { return errors.New("insert failed") }

	// Setup the mock store and patch OnBegin to use the above spy transaction.
	st, err := mock.Open(nil)
	require.NoError(t, err)
	st.OnBegin = func(context.Context, *sql.TxOptions) (txn.Txn, error) { return spy, nil }

	// Run the retire operation—it should error on key insertion and not commit.
	_, err = coffer.Retire(context.Background(), st, oldLck, newLck, false)
	require.Error(t, err)
	spy.AssertNoCommit(t)
}

// TestRetire_live_secretsRemain aborts when old key id still has rows after reseal.
func TestRetire_live_secretsRemain(t *testing.T) {
	// Setup test lockers for old and new keys.
	oldLck := testLocker(t, conftest.TestCofferDefaultPEMHex)
	newLck := testLocker(t, conftest.TestCofferKey2PEMHex)
	// Create a live key row for the old key.
	oldRow := liveKeyRow(t, "", oldLck)
	// Seal a plaintext secret using the old key for testing.
	plainCT, err := oldLck.Seal("app", []byte("secret"))
	require.NoError(t, err)

	// Create a mock transaction to simulate secrets remain after reseal.
	spy := newRetireMockTxn(false)
	// Mock retrieving the old key's row successfully.
	spy.OnRetrieveCofferKey = func([]byte) (*models.CofferKey, error) { return oldRow, nil }
	// Mock listing secrets to return a single secret encrypted with the old key.
	spy.OnListSecrets = func(*models.CofferSecretCursor) (*models.CofferSecretPage, error) {
		return &models.CofferSecretPage{Secrets: []*models.CofferSecret{{
			Namespace: "app", ID: ulid.MakeSecure(), Ciphertext: plainCT, KeyID: oldLck.KeyID(),
		}}}, nil
	}
	// Allow resealing of the secret to succeed.
	spy.OnCompareAndSwapSecret = func(string, ulid.ULID, []byte, []byte, []byte) error { return nil }
	// Simulate that there is still 1 secret remaining after reseal.
	spy.OnCountSecrets = func(*models.CofferSecretCursor) (int64, error) { return 1, nil }

	// Setup the mock store and patch OnBegin to use the above spy transaction.
	st, err := mock.Open(nil)
	require.NoError(t, err)
	st.OnBegin = func(context.Context, *sql.TxOptions) (txn.Txn, error) {
		return spy, nil
	}

	// Run the Retire operation—should error because one or more secrets remain using the old key.
	_, err = coffer.Retire(context.Background(), st, oldLck, newLck, false)
	require.ErrorIs(t, err, coffer.ErrRetireSecretsRemain)

	// Ensure no transaction commit happened due to the error.
	spy.AssertNoCommit(t)
}
