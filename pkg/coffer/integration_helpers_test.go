package coffer_test

import (
	"bytes"
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/coffer"
	"go.rtnl.ai/endeavor/pkg/coffer/namespace"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
	perrors "go.rtnl.ai/x/purser/errors"
)

// nullLockerMagic is the magic prefix for NULL locker ciphertexts.
var nullLockerMagic = []byte("NULL")

// keyIDforHoldConformanceTesting implements [coffer.KeyResolver] for hold conformance
// testing; it returns a fixed key ID for NULL locker ciphertexts.
func keyIDforHoldConformanceTesting(ciphertext []byte) ([]byte, error) {
	if len(ciphertext) < len(nullLockerMagic) || !bytes.Equal(ciphertext[:len(nullLockerMagic)], nullLockerMagic) {
		return nil, fmt.Errorf("ciphertext is not from NULL locker; keyIDforHoldConformanceTesting is only for conformance testing")
	}
	return []byte("test-key-id"), nil
}

// keyIDforHoldConformanceTesting implements [coffer.KeyResolver].
var _ coffer.KeyResolver = keyIDforHoldConformanceTesting

// runSecretHoldConformsIntegration runs hold integration checks on [coffer.NewSecretHold] backed by st.
func runSecretHoldConformsIntegration(t *testing.T, st coffer.CofferStore) {
	t.Helper()
	require.NoError(t, st.CreateCofferKey(context.Background(), &models.CofferKey{
		KeyID:         []byte("test-key-id"),
		Namespace:     namespace.Default,
		LockerEdition: "v1",
		Shibboleth:    []byte("coffer-hold-conformance-shibboleth"),
		Active:        true,
	}))

	h, err := coffer.NewSecretHold(st, keyIDforHoldConformanceTesting)
	require.NoError(t, err)

	ctx := context.Background()

	// Create/Get roundtrip.
	idA, err := h.Create(ctx, "ns-a", []byte("NULL-a"))
	require.NoError(t, err)
	gotA, err := h.Get(ctx, "ns-a", idA)
	require.NoError(t, err)
	require.Equal(t, []byte("NULL-a"), gotA)

	// Replace updates ciphertext.
	require.NoError(t, h.Replace(ctx, "ns-a", idA, []byte("NULL-a2")))
	gotA, err = h.Get(ctx, "ns-a", idA)
	require.NoError(t, err)
	require.Equal(t, []byte("NULL-a2"), gotA)

	// CAS success then failure.
	require.NoError(t, h.CompareAndSwap(ctx, "ns-a", idA, []byte("NULL-a2"), []byte("NULL-a3")))
	err = h.CompareAndSwap(ctx, "ns-a", idA, []byte("NULL-a2"), []byte("NULL-a4"))
	require.ErrorIs(t, err, perrors.ErrCASFailed)

	// Duplicate create in same namespace/id maps to duplicate-key.
	dupID := ulid.MakeSecure().String()
	require.NoError(t, h.CreateWithIdentifier(ctx, "ns-dup", dupID, []byte("NULL-dup-1")))
	err = h.CreateWithIdentifier(ctx, "ns-dup", dupID, []byte("NULL-dup-2"))
	require.ErrorIs(t, err, perrors.ErrDuplicateKey)

	// Namespace isolation (distinct IDs) and delete behavior.
	idB, err := h.Create(ctx, "ns-b", []byte("NULL-b"))
	require.NoError(t, err)
	gotB, err := h.Get(ctx, "ns-b", idB)
	require.NoError(t, err)
	require.Equal(t, []byte("NULL-b"), gotB)
	require.NoError(t, h.Delete(ctx, "ns-b", idB))
	_, err = h.Get(ctx, "ns-b", idB)
	require.ErrorIs(t, err, perrors.ErrNotFound)
}

// runRetireIntegration exercises dry-run and live retire against st.
func runRetireIntegration(t *testing.T, st coffer.CofferStore, oldKey, newKey config.CofferKey) {
	t.Helper()
	ctx := context.Background()

	// Parse old (retiring) key and new (replacement) key as Lockers.
	oldLck, err := oldKey.Locker()
	require.NoError(t, err)
	newLck, err := newKey.Locker()
	require.NoError(t, err)

	// Register the old key in the store.
	oldRow, err := coffer.NewCofferKeyRow(namespace.Default, oldLck)
	require.NoError(t, err)
	require.NoError(t, st.CreateCofferKey(ctx, oldRow))

	// Create a SecretHold linked to the store and seed a secret using the old key.
	hold, err := coffer.NewSecretHold(st, nil)
	require.NoError(t, err)
	ct, err := oldLck.Seal("app", []byte("secret"))
	require.NoError(t, err)
	uid := ulid.MakeSecure()
	id := uid.String()
	seed := &models.CofferSecret{
		Namespace:  "app",
		Ciphertext: ct,
		KeyID:      append([]byte(nil), oldLck.KeyID()...),
	}
	seed.ID = uid
	err = st.CreateCofferSecret(ctx, seed)
	require.NoError(t, err)

	// --- Dry-run retire (should not mutate DB, just report) ---
	report, err := coffer.Retire(ctx, st, oldLck, newLck, true)
	require.NoError(t, err)
	require.True(t, report.DryRun, "expected dry run")
	require.Equal(t, 1, report.Candidates, "expected 1 candidate for retire")
	require.Equal(t, 0, report.Resealed, "expected no secrets to be resealed in dry run")
	secret, err := hold.Store.RetrieveCofferSecret(ctx, "app", uid)
	require.NoError(t, err, "expected secret to be retrieved")
	require.Equal(t, oldLck.KeyID(), secret.KeyID, "expected secret to point to old key")

	// --- Live retire: actually rotate secret to new key, update DB ---
	report, err = coffer.Retire(ctx, st, oldLck, newLck, false)
	if errors.Is(err, errors.ErrNotImplemented) {
		// SQLite currently does not support lock-based retire transactions.
		t.Skip("SQLite does not support lock-based retire transactions")
	}
	require.NoError(t, err)
	require.False(t, report.DryRun, "expected live run")
	require.True(t, report.Retired, "expected key to be retired")
	require.Equal(t, 1, report.Resealed, "expected 1 secret to be resealed")
	secret, err = hold.Store.RetrieveCofferSecret(ctx, "app", uid)
	require.NoError(t, err, "expected secret to be retrieved")
	require.Equal(t, newLck.KeyID(), secret.KeyID, "expected secret to point to new key")

	// --- Confirm old key is now retired and new key is live ---
	oldRow, err = st.RetrieveCofferKey(ctx, oldLck.KeyID())
	require.NoError(t, err)
	require.False(t, oldRow.Active, "old key should be inactive after retire")
	require.False(t, oldRow.Retired.IsZero(), "old key should be marked retired")

	newRow, err := st.RetrieveCofferKey(ctx, newLck.KeyID())
	require.NoError(t, err)
	require.True(t, newRow.Active, "new key should be active")
	require.True(t, newRow.Retired.IsZero(), "new key should be live (not retired)")
	require.NoError(t, verifyShibbolethForTest(newLck, newRow), "shibboleth must verify for new key")

	// --- Verify old key has no live secrets ---
	n, err := st.CountCofferSecrets(ctx, filter.Where("key_id", filter.Eq, oldLck.KeyID()))
	require.NoError(t, err)
	require.Equal(t, int64(0), n, "no live secrets should remain for the old key")

	// --- Confirm retrieved ciphertext can be decrypted with the new key ---
	gotCT, err := hold.Get(ctx, "app", id)
	require.NoError(t, err)
	plain, err := newLck.Open("app", gotCT)
	require.NoError(t, err)
	require.True(t, bytes.Equal([]byte("secret"), plain), "decrypted secret should match original")

	// --- Validate persistence: underlying CofferSecret now points to new key ---
	sec, err := st.RetrieveCofferSecret(ctx, "app", uid)
	require.NoError(t, err)
	require.Equal(t, newLck.KeyID(), sec.KeyID, "stored secret should reference new key ID")
}
