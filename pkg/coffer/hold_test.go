package coffer_test

import (
	"encoding/hex"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/coffer"
	cofferv1 "go.rtnl.ai/endeavor/pkg/coffer/v1"
	"go.rtnl.ai/endeavor/pkg/config/conftest"
	"go.rtnl.ai/x/purser"
	"go.rtnl.ai/x/purser/keyring/memring"
)

// TestKeyringResolver_envelope verifies [coffer.KeyringResolver] returns the
// locker key id for a valid v1 envelope.
func TestKeyringResolver_envelope(t *testing.T) {
	// setup test key material
	pw, err := hex.DecodeString(conftest.TestCofferKeyHex)
	require.NoError(t, err)

	material, err := cofferv1.Fresh(pw)
	require.NoError(t, err)

	kr, err := memring.New(material.Locker)
	require.NoError(t, err)

	// encrypt/produce an envelope to test
	ct, err := material.Locker.Seal("ns", []byte("plaintext"))
	require.NoError(t, err)

	// resolve the key ID from the envelope
	resolve := coffer.KeyringResolver(kr)
	got, err := resolve(ct)

	// assert that there is no error and the correct key ID is returned
	require.NoError(t, err)
	require.Equal(t, material.Locker.KeyID(), got)
}

// TestKeyringResolver_unparseable verifies [coffer.KeyringResolver] wraps routing failures in [coffer.ErrResolveKeyID].
func TestKeyringResolver_unparseable(t *testing.T) {
	// decode test key, generate material, and create keyring
	pw, err := hex.DecodeString(conftest.TestCofferKeyHex)
	require.NoError(t, err)
	defer purser.Zero(pw)
	material, err := cofferv1.Fresh(pw)
	require.NoError(t, err)
	defer purser.Zero(material.Salt)
	kr, err := memring.New(material.Locker)
	require.NoError(t, err)

	// construct resolver and attempt to resolve a non-envelope ciphertext
	resolve := coffer.KeyringResolver(kr)
	_, err = resolve([]byte("not-an-envelope"))

	// error returned should be ErrResolveKeyID
	require.ErrorIs(t, err, coffer.ErrResolveKeyID)
}
