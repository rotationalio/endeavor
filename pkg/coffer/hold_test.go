package coffer

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/config/conftest"
	endeavorerrs "go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/mock"
	models "go.rtnl.ai/endeavor/pkg/store/models/v1"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/purser"
	perrors "go.rtnl.ai/x/purser/errors"
	"go.rtnl.ai/x/purser/keyring/registry"
)

// TestSecretHold_CreateWithIdentifier_persistsKeyIDFromCiphertext stores key_id from the envelope.
func TestSecretHold_CreateWithIdentifier_persistsKeyIDFromCiphertext(t *testing.T) {
	lck := testLocker(t, conftest.TestCofferDefaultPEMHex)
	ct, err := lck.Seal("app", []byte("payload"))
	require.NoError(t, err)
	wantKeyID, err := registry.ParseKeyID(ct)
	require.NoError(t, err)

	var got *models.CofferSecret
	st, err := mock.Open(nil)
	require.NoError(t, err)
	st.OnCreateSecret = func(_ context.Context, row *models.CofferSecret) error {
		got = row
		return nil
	}

	h, err := NewSecretHold(st, keyIDFromCiphertext)
	require.NoError(t, err)
	id := ulid.MakeSecure().String()
	require.NoError(t, h.CreateWithIdentifier(context.Background(), "app", id, ct))
	require.Equal(t, wantKeyID, got.KeyID)
}

// TestSecretHold_Replace_persistsKeyIDFromNewCiphertext updates key_id on replace.
func TestSecretHold_Replace_persistsKeyIDFromNewCiphertext(t *testing.T) {
	lck := testLocker(t, conftest.TestCofferDefaultPEMHex)
	ct, err := lck.Seal("app", []byte("next"))
	require.NoError(t, err)
	wantKeyID, err := registry.ParseKeyID(ct)
	require.NoError(t, err)

	var gotKeyID []byte
	st, err := mock.Open(nil)
	require.NoError(t, err)
	st.OnReplaceSecret = func(_ context.Context, _ string, _ ulid.ULID, _ []byte, keyID []byte) error {
		gotKeyID = append([]byte(nil), keyID...)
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
	oldLck := testLocker(t, conftest.TestCofferDefaultPEMHex)
	newLck := testLocker(t, conftest.TestCofferKey2PEMHex)
	oldCT, err := oldLck.Seal("app", []byte("plain"))
	require.NoError(t, err)
	newCT, err := newLck.Seal("app", []byte("plain"))
	require.NoError(t, err)
	wantKeyID, err := registry.ParseKeyID(newCT)
	require.NoError(t, err)

	var gotKeyID []byte
	st, err := mock.Open(nil)
	require.NoError(t, err)
	st.OnCompareAndSwapSecret = func(_ context.Context, _ string, _ ulid.ULID, _, _ []byte, keyID []byte) error {
		gotKeyID = append([]byte(nil), keyID...)
		return nil
	}

	h, err := NewSecretHold(st, keyIDFromCiphertext)
	require.NoError(t, err)
	uid := ulid.MakeSecure()
	require.NoError(t, h.CompareAndSwap(context.Background(), "app", uid.String(), oldCT, newCT))
	require.Equal(t, wantKeyID, gotKeyID)
}

// TestSecretHold_CreateWithIdentifier_badCiphertext returns [ErrResolveKeyID].
func TestSecretHold_CreateWithIdentifier_badCiphertext(t *testing.T) {
	st, err := mock.Open(nil)
	require.NoError(t, err)
	h, err := NewSecretHold(st, keyIDFromCiphertext)
	require.NoError(t, err)
	err = h.CreateWithIdentifier(context.Background(), "app", ulid.MakeSecure().String(), []byte{0xff})
	require.Error(t, err)
	require.ErrorIs(t, err, ErrResolveKeyID)
}

// TestSecretHold_mapErr translates endeavor not-found to purser not-found.
func TestSecretHold_mapErr_notFound(t *testing.T) {
	require.ErrorIs(t, mapErr(endeavorerrs.ErrNotFound), perrors.ErrNotFound)
}

// testLocker returns a locker built from a conftest PEM hex constant.
func testLocker(t *testing.T, hexPEM string) purser.Locker {
	t.Helper()
	lck, err := config.CofferKey(hexPEM).Locker()
	require.NoError(t, err)
	return lck
}
