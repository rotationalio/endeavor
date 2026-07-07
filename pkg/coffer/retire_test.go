package coffer_test

import (
	"bytes"
	"context"
	"database/sql"
	"database/sql/driver"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/coffer"
	"go.rtnl.ai/endeavor/pkg/config/conftest"
	"go.rtnl.ai/endeavor/pkg/errors"
	store "go.rtnl.ai/endeavor/pkg/storev2"
	"go.rtnl.ai/endeavor/pkg/storev2/mock"
	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/purser"
)

// TestRetire_sameKey rejects identical old and new lockers.
func TestRetire_sameKey(t *testing.T) {
	lck := testLocker(t, conftest.TestCofferDefaultPEM)
	st, _, err := store.OpenMock("mock:///")
	require.NoError(t, err)
	_, err = coffer.Retire(context.Background(), st, lck, lck, true)
	require.ErrorIs(t, err, coffer.ErrRetireSameKey)
}

// TestRetire_dryRun_noExclusiveLock validates crypto without LockCofferTables or Commit.
func TestRetire_dryRun_noExclusiveLock(t *testing.T) {
	// Set up old and new lockers for the dry-run retirement test.
	oldLck := testLocker(t, conftest.TestCofferDefaultPEM)
	newLck := testLocker(t, conftest.TestCofferKey2PEM)
	oldRow := liveKeyRow(t, "", oldLck)
	plainCT, err := oldLck.Seal("app", []byte("secret"))
	require.NoError(t, err)
	st, backend := openMockStore(t)

	backend.OnRetrieveCofferKey = func(keyID []byte) (*models.CofferKey, error) {
		require.Equal(t, oldLck.KeyID(), keyID)
		return oldRow, nil
	}
	backend.OnListCofferSecrets = func(filter.ListFilter) (tidal.Cursor[*models.CofferSecret], error) {
		return mock.SliceCursor([]*models.CofferSecret{
			secretRow("app", ulid.MakeSecure(), plainCT, oldLck.KeyID()),
		}), nil
	}

	report, err := coffer.Retire(context.Background(), st, oldLck, newLck, true)
	require.NoError(t, err)
	require.True(t, report.DryRun)
	require.Equal(t, 1, report.Candidates)
	backend.AssertNotCalled(t, mock.LockCofferTables)
	backend.AssertNotCalled(t, mock.Commit)
}

// TestRetire_live_commitsWhenAllStepsSucceed performs CAS, insert, and retire in one txn.
func TestRetire_live_commitsWhenAllStepsSucceed(t *testing.T) {
	// Set up old and new lockers to simulate a key retirement event.
	oldLck := testLocker(t, conftest.TestCofferDefaultPEM) // Old (to be retired) locker
	newLck := testLocker(t, conftest.TestCofferKey2PEM)    // New (replacement) locker
	oldRow := liveKeyRow(t, "", oldLck)                    // DB row for the old locker
	plainCT, err := oldLck.Seal("app", []byte("secret"))   // Encrypt a secret with the old locker
	require.NoError(t, err)
	secID := ulid.MakeSecure() // Generate a unique secret ID

	// In-memory state updated by mock callbacks and read back through store methods.
	keys := map[string]*models.CofferKey{string(oldLck.KeyID()): oldRow}
	secret := &models.CofferSecret{
		Namespace:  "app",
		Ciphertext: append([]byte(nil), plainCT...),
		KeyID:      append([]byte(nil), oldLck.KeyID()...),
	}
	secret.ID = secID
	st, backend := openMockStore(t)
	backend.OnLockCofferTables = func() error { return nil }
	backend.OnRetrieveCofferKey = func(keyID []byte) (*models.CofferKey, error) {
		row, ok := keys[string(keyID)]
		if !ok {
			return nil, errors.TidalErrNotFound
		}
		return row, nil
	}
	backend.OnListCofferSecrets = func(filter.ListFilter) (tidal.Cursor[*models.CofferSecret], error) {
		return mock.SliceCursor([]*models.CofferSecret{
			secretRow(secret.Namespace, secret.ID, secret.Ciphertext, secret.KeyID),
		}), nil
	}
	backend.OnUpdateCofferSecret = func(row *models.CofferSecret) error {
		require.Equal(t, secID, row.ID)
		secret.Ciphertext = append([]byte(nil), row.Ciphertext...)
		secret.KeyID = append([]byte(nil), row.KeyID...)
		return nil
	}
	backend.OnCountCofferSecrets = func(filter.ListFilter) (int64, error) {
		if bytes.Equal(secret.KeyID, oldLck.KeyID()) {
			return 1, nil
		}
		return 0, nil
	}
	backend.OnCreateCofferKey = func(row *models.CofferKey) (sql.Result, error) {
		require.False(t, row.Active)
		keys[string(row.KeyID)] = row
		return nil, nil
	}
	backend.OnMarkCofferKeyRetired = func(keyID []byte, at time.Time) error {
		keys[string(keyID)].Retired = fields.Time(at)
		keys[string(keyID)].Active = false
		return nil
	}
	backend.OnExec = func(_ string, args ...sql.NamedArg) (sql.Result, error) {
		var keyID []byte
		for _, arg := range args {
			if arg.Name == "key_id" {
				keyID, _ = arg.Value.([]byte)
				break
			}
		}
		row := keys[string(keyID)]
		if row == nil {
			return driver.RowsAffected(0), nil
		}
		row.Active = true
		return driver.RowsAffected(1), nil
	}
	backend.OnRetrieveCofferSecret = func(namespace string, id ulid.ULID) (*models.CofferSecret, error) {
		if namespace != secret.Namespace || id != secret.ID {
			return nil, errors.TidalErrNotFound
		}
		out := &models.CofferSecret{
			Namespace:  secret.Namespace,
			Ciphertext: append([]byte(nil), secret.Ciphertext...),
			KeyID:      append([]byte(nil), secret.KeyID...),
		}
		out.ID = secret.ID
		return out, nil
	}

	report, err := coffer.Retire(context.Background(), st, oldLck, newLck, false)
	require.NoError(t, err)
	require.True(t, report.Retired)
	require.Equal(t, 1, report.Resealed)
	backend.AssertCalls(t, mock.LockCofferTables, 1)
	backend.AssertCalls(t, mock.Commit, 1)

	oldRow, err = st.RetrieveCofferKey(context.Background(), oldLck.KeyID())
	require.NoError(t, err)
	require.False(t, oldRow.Active)
	require.False(t, oldRow.Retired.IsZero())
	newRow, err := st.RetrieveCofferKey(context.Background(), newLck.KeyID())
	require.NoError(t, err)
	require.True(t, newRow.Active)
	require.True(t, newRow.Retired.IsZero())
	require.NoError(t, verifyShibbolethForTest(newLck, newRow))

	n, err := st.CountCofferSecrets(context.Background(), (&filter.Filter{}).Where("key_id", filter.Eq, oldLck.KeyID()))
	require.NoError(t, err)
	require.Equal(t, int64(0), n)

	gotCT, err := st.RetrieveCofferSecret(context.Background(), "app", secID)
	require.NoError(t, err)
	plain, err := newLck.Open("app", gotCT.Ciphertext)
	require.NoError(t, err)
	require.True(t, bytes.Equal([]byte("secret"), plain))

	sec, err := st.RetrieveCofferSecret(context.Background(), "app", secID)
	require.NoError(t, err)
	require.Equal(t, newLck.KeyID(), sec.KeyID)
}

// TestRetire_live_rollbackOnCASFailure does not commit when CAS fails.
func TestRetire_live_rollbackOnCASFailure(t *testing.T) {
	// Setup test locker keys for the old and new lockers.
	oldLck := testLocker(t, conftest.TestCofferDefaultPEM)
	newLck := testLocker(t, conftest.TestCofferKey2PEM)
	oldRow := liveKeyRow(t, "", oldLck)
	plainCT, err := oldLck.Seal("app", []byte("secret"))
	require.NoError(t, err)
	secID := ulid.MakeSecure()
	secret := secretRow("app", secID, plainCT, oldLck.KeyID())
	st, backend := openMockStore(t)
	backend.OnLockCofferTables = func() error { return nil }
	backend.OnRetrieveCofferKey = func([]byte) (*models.CofferKey, error) { return oldRow, nil }
	backend.OnListCofferSecrets = func(filter.ListFilter) (tidal.Cursor[*models.CofferSecret], error) {
		return mock.SliceCursor([]*models.CofferSecret{secret}), nil
	}
	backend.OnRetrieveCofferSecret = func(namespace string, id ulid.ULID) (*models.CofferSecret, error) {
		if namespace != secret.Namespace || id != secret.ID {
			return nil, errors.TidalErrNotFound
		}
		return secretRow(secret.Namespace, secret.ID, secret.Ciphertext, secret.KeyID), nil
	}
	backend.OnUpdateCofferSecret = func(*models.CofferSecret) error {
		return errors.ErrCASFailed
	}
	backend.OnCreateCofferKey = func(*models.CofferKey) (sql.Result, error) { return nil, nil }

	_, err = coffer.Retire(context.Background(), st, oldLck, newLck, false)
	require.Error(t, err)
	backend.AssertNotCalled(t, mock.Commit)
}

// TestRetire_live_rollbackOnCreateKeyFailure does not commit when the new key row cannot be inserted.
func TestRetire_live_rollbackOnCreateKeyFailure(t *testing.T) {
	// Setup test lockers for old and new keys.
	oldLck := testLocker(t, conftest.TestCofferDefaultPEM)
	newLck := testLocker(t, conftest.TestCofferKey2PEM)
	oldRow := liveKeyRow(t, "", oldLck)
	plainCT, err := oldLck.Seal("app", []byte("secret"))
	require.NoError(t, err)
	secID := ulid.MakeSecure()
	secret := secretRow("app", secID, plainCT, oldLck.KeyID())
	st, backend := openMockStore(t)
	backend.OnLockCofferTables = func() error { return nil }
	backend.OnRetrieveCofferKey = func([]byte) (*models.CofferKey, error) { return oldRow, nil }
	backend.OnListCofferSecrets = func(filter.ListFilter) (tidal.Cursor[*models.CofferSecret], error) {
		return mock.SliceCursor([]*models.CofferSecret{secret}), nil
	}
	backend.OnRetrieveCofferSecret = func(namespace string, id ulid.ULID) (*models.CofferSecret, error) {
		if namespace != secret.Namespace || id != secret.ID {
			return nil, errors.TidalErrNotFound
		}
		return secretRow(secret.Namespace, secret.ID, secret.Ciphertext, secret.KeyID), nil
	}
	backend.OnUpdateCofferSecret = func(row *models.CofferSecret) error {
		secret.Ciphertext = append([]byte(nil), row.Ciphertext...)
		secret.KeyID = append([]byte(nil), row.KeyID...)
		return nil
	}
	backend.OnCountCofferSecrets = func(filter.ListFilter) (int64, error) { return 0, nil }
	backend.OnMarkCofferKeyRetired = func([]byte, time.Time) error { return nil }
	backend.OnCreateCofferKey = func(*models.CofferKey) (sql.Result, error) { return nil, errors.New("insert failed") }

	_, err = coffer.Retire(context.Background(), st, oldLck, newLck, false)
	require.Error(t, err)
	backend.AssertNotCalled(t, mock.Commit)
}

// TestRetire_live_secretsRemain aborts when old key id still has rows after reseal.
func TestRetire_live_secretsRemain(t *testing.T) {
	// Setup test lockers for old and new keys.
	oldLck := testLocker(t, conftest.TestCofferDefaultPEM)
	newLck := testLocker(t, conftest.TestCofferKey2PEM)
	oldRow := liveKeyRow(t, "", oldLck)
	plainCT, err := oldLck.Seal("app", []byte("secret"))
	require.NoError(t, err)
	secID := ulid.MakeSecure()
	secret := secretRow("app", secID, plainCT, oldLck.KeyID())
	st, backend := openMockStore(t)
	backend.OnLockCofferTables = func() error { return nil }
	backend.OnRetrieveCofferKey = func([]byte) (*models.CofferKey, error) { return oldRow, nil }
	backend.OnListCofferSecrets = func(filter.ListFilter) (tidal.Cursor[*models.CofferSecret], error) {
		return mock.SliceCursor([]*models.CofferSecret{secret}), nil
	}
	backend.OnRetrieveCofferSecret = func(namespace string, id ulid.ULID) (*models.CofferSecret, error) {
		if namespace != secret.Namespace || id != secret.ID {
			return nil, errors.TidalErrNotFound
		}
		return secretRow(secret.Namespace, secret.ID, secret.Ciphertext, secret.KeyID), nil
	}
	backend.OnUpdateCofferSecret = func(row *models.CofferSecret) error {
		secret.Ciphertext = append([]byte(nil), row.Ciphertext...)
		secret.KeyID = append([]byte(nil), row.KeyID...)
		return nil
	}
	backend.OnCountCofferSecrets = func(filter.ListFilter) (int64, error) { return 1, nil }
	backend.OnCreateCofferKey = func(*models.CofferKey) (sql.Result, error) { return nil, nil }

	_, err = coffer.Retire(context.Background(), st, oldLck, newLck, false)
	require.ErrorIs(t, err, coffer.ErrRetireSecretsRemain)
	backend.AssertNotCalled(t, mock.Commit)
}

// secretRow builds a coffer secret row with BaseModel.ID set.
func secretRow(namespace string, id ulid.ULID, ciphertext, keyID []byte) *models.CofferSecret {
	row := &models.CofferSecret{
		Namespace:  namespace,
		Ciphertext: ciphertext,
		KeyID:      keyID,
	}
	row.ID = id
	return row
}

// verifyShibbolethForTest validates the shibboleth ciphertext on a coffer key row.
func verifyShibbolethForTest(lck purser.Locker, row *models.CofferKey) error {
	plain, err := lck.Open(coffer.ShibbolethNSForTest(), row.Shibboleth)
	if err != nil {
		return err
	}
	if !bytes.Equal(plain, []byte(coffer.ShibbolethPlainForTest())) {
		return fmt.Errorf("unexpected shibboleth plaintext")
	}
	return nil
}
