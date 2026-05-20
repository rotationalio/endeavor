package coffer_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/coffer"
	"go.rtnl.ai/endeavor/pkg/config/conftest"
	"go.rtnl.ai/endeavor/pkg/store/models/v1"
	"go.rtnl.ai/ulid"
	perrors "go.rtnl.ai/x/purser/errors"
	"go.rtnl.ai/x/purser/keyring/memring"
)

// TestKeyringResolver_envelope verifies [coffer.KeyringResolver] returns the
// locker key id for a valid v1 envelope.
func TestKeyringResolver_envelope(t *testing.T) {
	material := cachedMaterial(t, conftest.TestCofferKeyHex)
	kr, err := memring.New(material.Locker)
	require.NoError(t, err)

	ct, err := material.Locker.Seal("ns", []byte("plaintext"))
	require.NoError(t, err)

	resolve := coffer.KeyringResolver(kr)
	got, err := resolve(ct)
	require.NoError(t, err)
	require.Equal(t, material.Locker.KeyID(), got)
}

// TestKeyringResolver_unparseable verifies routing failures wrap [ErrResolveKeyID].
func TestKeyringResolver_unparseable(t *testing.T) {
	material := cachedMaterial(t, conftest.TestCofferKeyHex)
	kr, err := memring.New(material.Locker)
	require.NoError(t, err)

	resolve := coffer.KeyringResolver(kr)
	_, err = resolve([]byte("not-an-envelope"))
	require.ErrorIs(t, err, coffer.ErrResolveKeyID)
}

// TestSecretHold_Create_PersistsResolvedKeyID stores the active locker key id.
func TestSecretHold_Create_PersistsResolvedKeyID(t *testing.T) {
	// Arrange test material and in-memory keyring using the test hex key.
	material := cachedMaterial(t, conftest.TestCofferKeyHex)
	kr, err := memring.New(material.Locker)
	require.NoError(t, err)
	keyring := coffer.NewFromMemring(kr)

	// Set up a mock store that captures created secret rows.
	st := openMock(t)
	var created *models.CofferSecret
	st.OnCreateSecret = func(_ context.Context, row *models.CofferSecret) error {
		created = row // Save the row passed into CreateSecret for later assertions.
		return nil
	}

	// Create a new SecretHold that resolves keys via the keyring.
	h, err := coffer.NewSecretHold(st, coffer.KeyringResolver(keyring))
	require.NoError(t, err)

	// Encrypt a plaintext using the test locker.
	ct, err := material.Locker.Seal("ns", []byte("plaintext"))
	require.NoError(t, err)

	// Call Create, which should persist encrypted secret and key id.
	_, err = h.Create(context.Background(), "ns", ct)
	require.NoError(t, err)
	require.NotNil(t, created)

	// Assert that the stored secret row persisted the correct key id.
	require.Equal(t, material.Locker.KeyID(), created.KeyID)
}

// TestSecretHold_Replace_PersistsResolvedKeyID updates key id on replace.
func TestSecretHold_Replace_PersistsResolvedKeyID(t *testing.T) {
	// Create a material and keyring with the test key
	material := cachedMaterial(t, conftest.TestCofferKeyHex)
	kr, err := memring.New(material.Locker)
	require.NoError(t, err)
	keyring := coffer.NewFromMemring(kr)

	// Set up a mock store that captures the keyID passed to ReplaceSecret
	st := openMock(t)
	var keyID []byte
	st.OnReplaceSecret = func(_ context.Context, _ string, _ ulid.ULID, _ []byte, kid []byte) error {
		keyID = append([]byte(nil), kid...)
		return nil
	}

	// Create a new SecretHold with the keyring resolver
	h, err := coffer.NewSecretHold(st, coffer.KeyringResolver(keyring))
	require.NoError(t, err)

	// Encrypt a sample plaintext using the locker
	ct, err := material.Locker.Seal("ns", []byte("plaintext"))
	require.NoError(t, err)

	// Call Replace and check that the correct keyID was passed and persisted
	err = h.Replace(context.Background(), "ns", ulid.Make().String(), ct)
	require.NoError(t, err)
	require.Equal(t, material.Locker.KeyID(), keyID)
}

// TestSecretHold_CompareAndSwap_PersistsResolvedKeyID updates key id on CAS.
func TestSecretHold_CompareAndSwap_PersistsResolvedKeyID(t *testing.T) {
	// Create material and keyring with the test key.
	material := cachedMaterial(t, conftest.TestCofferKeyHex)
	kr, err := memring.New(material.Locker)
	require.NoError(t, err)
	keyring := coffer.NewFromMemring(kr)

	// Open a mock store and capture the keyID passed to CompareAndSwapSecret.
	st := openMock(t)
	var keyID []byte
	st.OnCompareAndSwapSecret = func(_ context.Context, _ string, _ ulid.ULID, _, _ []byte, kid []byte) error {
		keyID = append([]byte(nil), kid...)
		return nil
	}

	// Create a new SecretHold using the keyring resolver.
	h, err := coffer.NewSecretHold(st, coffer.KeyringResolver(keyring))
	require.NoError(t, err)

	// Encrypt "old" and "new" plaintexts using the test locker.
	oldCT, err := material.Locker.Seal("ns", []byte("old"))
	require.NoError(t, err)
	newCT, err := material.Locker.Seal("ns", []byte("new"))
	require.NoError(t, err)

	// Call CompareAndSwap and check that the correct keyID was persisted.
	err = h.CompareAndSwap(context.Background(), "ns", ulid.Make().String(), oldCT, newCT)
	require.NoError(t, err)
	require.Equal(t, material.Locker.KeyID(), keyID)
}

// TestNewSecretHold_NilStore rejects a nil store.
func TestNewSecretHold_NilStore(t *testing.T) {
	_, err := coffer.NewSecretHold(nil, coffer.StaticKeyIDResolver([]byte("kid")))
	require.ErrorIs(t, err, perrors.ErrInvalidNewArgs)
}

// TestNewSecretHold_NilResolver rejects a nil resolver.
func TestNewSecretHold_NilResolver(t *testing.T) {
	st := openMock(t)
	_, err := coffer.NewSecretHold(st, nil)
	require.ErrorIs(t, err, perrors.ErrInvalidNewArgs)
}

// TestSecretHold_NonULIDIdentifier_Across_Methods wraps invalid identifiers.
func TestSecretHold_NonULIDIdentifier_Across_Methods(t *testing.T) {
	// Prepare a keyring and SecretHold for testing invalid identifier handling.
	material := cachedMaterial(t, conftest.TestCofferKeyHex)
	kr, err := memring.New(material.Locker)
	require.NoError(t, err)
	keyring := coffer.NewFromMemring(kr)

	// Open a mock store and instantiate SecretHold.
	st := openMock(t)
	h, err := coffer.NewSecretHold(st, coffer.KeyringResolver(keyring))
	require.NoError(t, err)

	// Seal a sample ciphertext using the test locker.
	ct, err := material.Locker.Seal("ns", []byte("x"))
	require.NoError(t, err)
	const badID = "not-a-ulid" // Deliberately invalid identifier.

	// All operations with an invalid identifier should return ErrInvalidIdentifier.
	_, err = h.Get(context.Background(), "ns", badID)
	require.ErrorIs(t, err, perrors.ErrInvalidIdentifier)

	err = h.Replace(context.Background(), "ns", badID, ct)
	require.ErrorIs(t, err, perrors.ErrInvalidIdentifier)

	err = h.Delete(context.Background(), "ns", badID)
	require.ErrorIs(t, err, perrors.ErrInvalidIdentifier)

	err = h.CompareAndSwap(context.Background(), "ns", badID, ct, ct)
	require.ErrorIs(t, err, perrors.ErrInvalidIdentifier)

	err = h.CreateWithIdentifier(context.Background(), "ns", badID, ct)
	require.ErrorIs(t, err, perrors.ErrInvalidIdentifier)
}

// TestSecretHold_Identifier_ReturnsULIDIdentifier verifies Identifier() returns
// coffer.ULIDIdentifier.
func TestSecretHold_Identifier_ReturnsULIDIdentifier(t *testing.T) {
	material := cachedMaterial(t, conftest.TestCofferKeyHex)
	kr, err := memring.New(material.Locker)
	require.NoError(t, err)
	keyring := coffer.NewFromMemring(kr)

	st := openMock(t)
	h, err := coffer.NewSecretHold(st, coffer.KeyringResolver(keyring))
	require.NoError(t, err)

	// Hold wiring should expose the coffer ULID strategy to purser.
	_, ok := h.Identifier().(coffer.ULIDIdentifier)
	require.True(t, ok, "expected Identifier() to return coffer.ULIDIdentifier")
}
