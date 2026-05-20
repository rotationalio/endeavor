package coffer

import (
	"encoding/hex"
	"testing"

	"github.com/stretchr/testify/require"
	cofferv1 "go.rtnl.ai/endeavor/pkg/coffer/v1"
	"go.rtnl.ai/endeavor/pkg/config/conftest"
	models "go.rtnl.ai/endeavor/pkg/store/models/v1"
)

// TestCurrentLockerSchema_IsV1 pins the bootstrap schema constant to v1.
func TestCurrentLockerSchema_IsV1(t *testing.T) {
	require.Equal(t, cofferv1.Name, CurrentLockerSchema)
}

// TestLockerFromRow_UnknownSchema verifies an unsupported coffer_keys.locker
// value surfaces [ErrUnsupportedLockerSchema].
func TestLockerFromRow_UnknownSchema(t *testing.T) {
	pw, err := hex.DecodeString(conftest.TestCofferKeyHex)
	require.NoError(t, err)

	row := &models.CofferKey{
		Generation:   1,
		Locker:       "v0", // we'll never have a v0 locker in production
		KeyID:        []byte{1},
		Salt:         make([]byte, 32),
		DeriveParams: []byte(`{"iterations":1,"memory_kib":1,"threads":1}`),
	}

	_, err = lockerFromRow(pw, row)
	require.ErrorIs(t, err, ErrUnsupportedLockerSchema)
}

//=============================================================================
// Future Testing TODOs
//=============================================================================

// TestFreshMaterial_UnknownSchema verifies freshMaterial rejects unknown
// bootstrap schema names.
func TestFreshMaterial_UnknownSchema(t *testing.T) {
	// TODO: implement
	t.Skip("sev 3: freshMaterial(\"v999\", pw) → ErrUnsupportedLockerSchema")
}
