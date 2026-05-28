package coffer

// Integration helper for Postgres retire tests.

import (
	"bytes"
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/store"
	models "go.rtnl.ai/endeavor/pkg/store/models/v1"
	"go.rtnl.ai/ulid"
)

// RunRetireIntegration exercises dry-run and live retire against st.
func RunRetireIntegration(t *testing.T, st store.Store, oldKey, newKey config.CofferKey) {
	t.Helper()
	ctx := context.Background()

	// Parse old (retiring) key and new (replacement) key as Lockers.
	oldLck, err := oldKey.Locker()
	require.NoError(t, err)
	newLck, err := newKey.Locker()
	require.NoError(t, err)

	// Register the old key in the store.
	oldRow, err := NewCofferKeyRow("", oldLck)
	require.NoError(t, err)
	require.NoError(t, st.CreateCofferKey(ctx, oldRow))

	// Create a SecretHold linked to the store, and encrypt a secret using the old key.
	hold, err := NewSecretHold(st, keyIDFromCiphertext)
	require.NoError(t, err)
	ct, err := oldLck.Seal("app", []byte("secret"))
	require.NoError(t, err)
	id, err := hold.Create(ctx, "app", ct)
	require.NoError(t, err)
	_ = id // id of the stored ciphertext

	// --- Dry-run retire (should not mutate DB, just report) ---
	report, err := Retire(ctx, st, oldLck, newLck, true)
	require.NoError(t, err)
	require.True(t, report.DryRun, "expected dry run")
	require.Equal(t, 1, report.Candidates, "expected 1 candidate for retire")
	require.Equal(t, 0, report.Resealed, "expected no secrets to be resealed in dry run")
	secret, err := hold.Store.RetrieveSecret(ctx, "app", ulid.MustParse(id))
	require.NoError(t, err, "expected secret to be retrieved")
	require.Equal(t, oldLck.KeyID(), secret.KeyID, "expected secret to point to old key")

	// --- Live retire: actually rotate secret to new key, update DB ---
	report, err = Retire(ctx, st, oldLck, newLck, false)
	require.NoError(t, err)
	require.False(t, report.DryRun, "expected live run")
	require.True(t, report.Retired, "expected key to be retired")
	require.Equal(t, 1, report.Resealed, "expected 1 secret to be resealed")
	secret, err = hold.Store.RetrieveSecret(ctx, "app", ulid.MustParse(id))
	require.NoError(t, err, "expected secret to be retrieved")
	require.Equal(t, newLck.KeyID(), secret.KeyID, "expected secret to point to new key")

	// --- Confirm old key is now retired and new key is live ---
	oldRow, err = st.RetrieveCofferKey(ctx, oldLck.KeyID())
	require.NoError(t, err)
	require.True(t, oldRow.Retired.Valid, "old key should be marked retired")

	newRow, err := st.RetrieveCofferKey(ctx, newLck.KeyID())
	require.NoError(t, err)
	require.False(t, newRow.Retired.Valid, "new key should be live (not retired)")
	require.NoError(t, verifyShibboleth(newLck, newRow), "shibboleth must verify for new key")

	// --- Verify old key has no live secrets ---
	n, err := st.CountSecrets(ctx, &models.CofferSecretCursor{KeyID: oldLck.KeyID()})
	require.NoError(t, err)
	require.Equal(t, int64(0), n, "no live secrets should remain for the old key")

	// --- Confirm retrieved ciphertext can be decrypted with the new key ---
	gotCT, err := hold.Get(ctx, "app", id)
	require.NoError(t, err)
	plain, err := newLck.Open("app", gotCT)
	require.NoError(t, err)
	require.True(t, bytes.Equal([]byte("secret"), plain), "decrypted secret should match original")

	// --- Validate persistence: underlying CofferSecret now points to new key ---
	uid, err := ulid.Parse(id)
	require.NoError(t, err)
	sec, err := st.RetrieveSecret(ctx, "app", uid)
	require.NoError(t, err)
	require.Equal(t, newLck.KeyID(), sec.KeyID, "stored secret should reference new key ID")
}
