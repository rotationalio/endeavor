package coffer_test

// Tests for committed material JSON under testdata/material.

import (
	"encoding/hex"
	"testing"

	"github.com/stretchr/testify/require"
	cofferv1 "go.rtnl.ai/endeavor/pkg/coffer/v1"
	"go.rtnl.ai/endeavor/pkg/config/conftest"
)

// TestMaterialVector_RoundTrip checks salt and derive_params in testdata reproduce key_id_hex.
func TestMaterialVector_RoundTrip(t *testing.T) {
	vec := loadMaterialVector(t, conftest.TestCofferKeyHex)
	material := materialFromVector(t, vec)

	pw, err := hex.DecodeString(vec.PasswordHex)
	require.NoError(t, err)

	derived, err := cofferv1.Derive(pw, material.Salt, material.Params)
	require.NoError(t, err)
	require.Equal(t, material.Locker.KeyID(), derived.KeyID())
}
