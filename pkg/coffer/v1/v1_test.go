package v1_test

import (
	"encoding/hex"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	cofferv1 "go.rtnl.ai/endeavor/pkg/coffer/v1"
	"go.rtnl.ai/endeavor/pkg/config/conftest"
	"go.rtnl.ai/x/purser/keyring"
)

// TestDerive_EmptySalt returns [ErrEmptySalt].
func TestDerive_EmptySalt(t *testing.T) {
	pw, err := hex.DecodeString(conftest.TestCofferKeyHex)
	require.NoError(t, err)

	_, err = cofferv1.Derive(pw, nil, keyring.MemoryConstrainedParams())
	require.ErrorIs(t, err, cofferv1.ErrEmptySalt)
}

// TestDerive_WrongLengthSalt returns [ErrSaltLength].
func TestDerive_WrongLengthSalt(t *testing.T) {
	pw, err := hex.DecodeString(conftest.TestCofferKeyHex)
	require.NoError(t, err)

	_, err = cofferv1.Derive(pw, []byte{1, 2, 3}, keyring.MemoryConstrainedParams())
	require.ErrorIs(t, err, cofferv1.ErrSaltLength)
}

// TestDeriveFromRaw_InvalidJSON returns [ErrParamsDecode].
func TestDeriveFromRaw_InvalidJSON(t *testing.T) {
	pw, err := hex.DecodeString(conftest.TestCofferKeyHex)
	require.NoError(t, err)

	salt := make([]byte, keyring.SaltBytes)
	_, err = cofferv1.DeriveFromRaw(pw, salt, json.RawMessage(`not-json`))
	require.ErrorIs(t, err, cofferv1.ErrParamsDecode)
}

// TestDeriveFromRaw_ZeroThreads returns [ErrParamsInvalid].
func TestDeriveFromRaw_ZeroThreads(t *testing.T) {
	pw, err := hex.DecodeString(conftest.TestCofferKeyHex)
	require.NoError(t, err)

	salt := make([]byte, keyring.SaltBytes)
	raw := json.RawMessage(`{"iterations":1,"memory_kib":1,"threads":0}`)
	_, err = cofferv1.DeriveFromRaw(pw, salt, raw)
	require.ErrorIs(t, err, cofferv1.ErrParamsInvalid)
}

//=============================================================================
// Future Testing TODOs
//=============================================================================

// TestMarshalParams_Shape asserts the exact JSON bytes persisted in
// coffer_keys.derive_params for canonical Argon2 params.
func TestMarshalParams_Shape(t *testing.T) {
	// TODO: implement
	t.Skip("sev 3: MarshalParams(MemoryConstrainedParams) → stable JSON shape for at-rest regression")
}

// TestUnmarshalParams_RoundTrip verifies MarshalParams then UnmarshalParams
// returns equivalent keyring.Params.
func TestUnmarshalParams_RoundTrip(t *testing.T) {
	// TODO: implement
	t.Skip("sev 3: MarshalParams → UnmarshalParams round-trip preserves params")
}
