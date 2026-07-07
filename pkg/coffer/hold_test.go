package coffer

import (
	"context"
	"database/sql"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/config/conftest"
	"go.rtnl.ai/endeavor/pkg/errors"
	store "go.rtnl.ai/endeavor/pkg/storev2"
	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/purser"
	perrors "go.rtnl.ai/x/purser/errors"
	"go.rtnl.ai/x/purser/keyring/registry"
)

// TestSecretHold_CreateWithIdentifier_persistsKeyIDFromCiphertext stores key_id from the envelope.
func TestSecretHold_CreateWithIdentifier_persistsKeyIDFromCiphertext(t *testing.T) {
	lck := testLocker(t, conftest.TestCofferDefaultPEM)
	ct, err := lck.Seal("app", []byte("payload"))
	require.NoError(t, err)
	wantKeyID, err := registry.ParseKeyID(ct)
	require.NoError(t, err)

	var got *models.CofferSecret
	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)
	backend.OnCreateCofferSecret = func(row *models.CofferSecret) (sql.Result, error) {
		got = row
		return nil, nil
	}

	h, err := NewSecretHold(st, keyIDFromCiphertext)
	require.NoError(t, err)
	id := ulid.MakeSecure().String()
	require.NoError(t, h.CreateWithIdentifier(context.Background(), "app", id, ct))
	require.Equal(t, wantKeyID, got.KeyID)
}

// TestSecretHold_Replace_persistsKeyIDFromNewCiphertext updates key_id on replace.
func TestSecretHold_Replace_persistsKeyIDFromNewCiphertext(t *testing.T) {
	lck := testLocker(t, conftest.TestCofferDefaultPEM)
	ct, err := lck.Seal("app", []byte("next"))
	require.NoError(t, err)
	wantKeyID, err := registry.ParseKeyID(ct)
	require.NoError(t, err)

	var gotKeyID []byte
	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)
	backend.OnUpdateCofferSecret = func(row *models.CofferSecret) error {
		gotKeyID = append([]byte(nil), row.KeyID...)
		return nil
	}

	h, err := NewSecretHold(st, keyIDFromCiphertext)
	require.NoError(t, err)
	uid := ulid.MakeSecure()
	require.NoError(t, h.Replace(context.Background(), "app", uid.String(), ct))
	require.Equal(t, wantKeyID, gotKeyID)
}

// TestSecretHold_CompareAndSwap_persistsKeyIDFromNewCiphertext uses the new envelope key id.
func TestSecretHold_CompareAndSwap_persistsKeyIDFromNewCiphertext(t *testing.T) {
	oldLck := testLocker(t, conftest.TestCofferDefaultPEM)
	newLck := testLocker(t, conftest.TestCofferKey2PEM)
	oldCT, err := oldLck.Seal("app", []byte("plain"))
	require.NoError(t, err)
	newCT, err := newLck.Seal("app", []byte("plain"))
	require.NoError(t, err)
	wantKeyID, err := registry.ParseKeyID(newCT)
	require.NoError(t, err)

	var gotKeyID []byte
	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)
	uid := ulid.MakeSecure()
	backend.OnRetrieveCofferSecret = func(_ string, id ulid.ULID) (*models.CofferSecret, error) {
		require.Equal(t, uid, id)
		row := &models.CofferSecret{
			Namespace:  "app",
			Ciphertext: oldCT,
		}
		row.ID = uid
		return row, nil
	}
	backend.OnUpdateCofferSecret = func(row *models.CofferSecret) error {
		gotKeyID = append([]byte(nil), row.KeyID...)
		return nil
	}

	h, err := NewSecretHold(st, keyIDFromCiphertext)
	require.NoError(t, err)
	require.NoError(t, h.CompareAndSwap(context.Background(), "app", uid.String(), oldCT, newCT))
	require.Equal(t, wantKeyID, gotKeyID)
}

// TestSecretHold_CreateWithIdentifier_badCiphertext returns [ErrResolveKeyID].
func TestSecretHold_CreateWithIdentifier_badCiphertext(t *testing.T) {
	st, _, err := store.OpenMock("mock:///")
	require.NoError(t, err)
	h, err := NewSecretHold(st, keyIDFromCiphertext)
	require.NoError(t, err)
	err = h.CreateWithIdentifier(context.Background(), "app", ulid.MakeSecure().String(), []byte{0xff})
	require.Error(t, err)
	require.ErrorIs(t, err, ErrResolveKeyID)
}

// TestSecretHold_mapErr translates endeavor not-found to purser not-found.
func TestSecretHold_mapErr_notFound(t *testing.T) {
	require.ErrorIs(t, mapErr(errors.ErrNotFound), perrors.ErrNotFound)
}

// testLocker returns a locker built from a conftest base64 key constant.
func testLocker(t *testing.T, pemKey string) purser.Locker {
	t.Helper()
	lck, err := config.CofferKey(pemKey).Locker()
	require.NoError(t, err)
	return lck
}
