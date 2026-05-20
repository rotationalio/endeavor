package config_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
	confireerrors "go.rtnl.ai/confire/errors"
	"go.rtnl.ai/endeavor/pkg/config"
)

// testHex64 is a 32-byte hex-encoded password used to exercise the minimum
// length and uniqueness invariants in [config.CofferConfig.Validate].
const testHex64 = "00112233445566778899aabbccddeeff00112233445566778899aabbccddeeff"

// TestCofferConfig_Validate_happyPath checks that a single generation with a
// 32-byte hex-encoded password validates and becomes the active generation.
func TestCofferConfig_Validate_happyPath(t *testing.T) {
	c := config.CofferConfig{Keys: map[int]config.CofferPassword{1: config.CofferPassword(testHex64)}}
	require.NoError(t, c.Validate())
	require.Equal(t, 1, c.ActiveGeneration())
}

// TestCofferPassword_String_redacts ensures the [config.CofferPassword]
// stringer never leaks the underlying hex value through fmt.Sprint or logs.
func TestCofferPassword_String_redacts(t *testing.T) {
	require.Equal(t, "<redacted>", fmt.Sprint(config.CofferPassword("deadbeef")))
}

// TestCofferConfig_Validate_duplicatePasswords verifies that the validator
// rejects two generations sharing the same decoded password (a security
// invariant: each generation must derive a distinct key id).
func TestCofferConfig_Validate_duplicatePasswords(t *testing.T) {
	c := config.CofferConfig{Keys: map[int]config.CofferPassword{
		1: config.CofferPassword(testHex64),
		2: config.CofferPassword(testHex64),
	}}
	err := c.Validate()
	requireInvalidCofferKeysConfig(t, err)
}

// TestCofferConfig_Validate_EmptyKeys rejects a missing keys map.
func TestCofferConfig_Validate_EmptyKeys(t *testing.T) {
	err := (config.CofferConfig{}).Validate()
	require.ErrorIs(t, err, confireerrors.ErrMissingRequired)
	requireInvalidCofferKeysConfig(t, err)
}

// TestCofferConfig_Validate_NegativeGeneration rejects non-positive generations.
func TestCofferConfig_Validate_NegativeGeneration(t *testing.T) {
	c := config.CofferConfig{Keys: map[int]config.CofferPassword{
		-1: config.CofferPassword(testHex64),
	}}
	err := c.Validate()
	requireInvalidCofferKeysConfig(t, err)
}

// TestCofferConfig_Validate_EmptyPassword rejects blank hex passwords.
func TestCofferConfig_Validate_EmptyPassword(t *testing.T) {
	c := config.CofferConfig{Keys: map[int]config.CofferPassword{1: ""}}
	err := c.Validate()
	requireInvalidCofferKeysConfig(t, err)
}

// TestCofferConfig_Validate_NonHexPassword rejects invalid hex encoding.
func TestCofferConfig_Validate_NonHexPassword(t *testing.T) {
	c := config.CofferConfig{Keys: map[int]config.CofferPassword{1: "not-hex"}}
	err := c.Validate()
	requireInvalidCofferKeysConfig(t, err)
}

// TestCofferConfig_Validate_TooShortPassword rejects short decoded passwords.
func TestCofferConfig_Validate_TooShortPassword(t *testing.T) {
	c := config.CofferConfig{Keys: map[int]config.CofferPassword{1: "aabb"}}
	err := c.Validate()
	requireInvalidCofferKeysConfig(t, err)
}

//=============================================================================
// Future Testing TODOs
//=============================================================================

// TestCofferConfig_ZeroKeys_Clears verifies ZeroKeys wipes map entries.
func TestCofferConfig_ZeroKeys_Clears(t *testing.T) {
	// TODO: implement
	t.Skip("sev 3: CofferConfig.ZeroKeys clears Keys map and zeroes password material")
}

// TestCofferConfig_ActiveGeneration_Max verifies ActiveGeneration returns the
// highest generation key when multiple keys are configured.
func TestCofferConfig_ActiveGeneration_Max(t *testing.T) {
	// TODO: implement
	t.Skip("sev 3: ActiveGeneration with keys {1,2,5} returns 5 after Validate")
}

// TestWipeCofferKeys_ClearsSingletonAndExtras verifies WipeCofferKeys clears
// the process singleton and any extra Config copies passed in.
func TestWipeCofferKeys_ClearsSingletonAndExtras(t *testing.T) {
	// TODO: implement
	t.Skip("sev 3: WipeCofferKeys clears config.Get singleton and extras[] copies")
}

// TestCofferConfig_ActiveGeneration_Empty verifies ActiveGeneration on empty
// Keys returns zero.
func TestCofferConfig_ActiveGeneration_Empty(t *testing.T) {
	// TODO: implement
	t.Skip("sev 2: ActiveGeneration on empty Keys map returns 0")
}

// TestCofferPassword_Decode_Hex verifies Decode round-trips hex passwords.
func TestCofferPassword_Decode_Hex(t *testing.T) {
	// TODO: implement
	t.Skip("sev 2: CofferPassword.Decode returns original bytes for valid hex")
}

//=============================================================================
// Helpers
//=============================================================================

// requireInvalidCofferKeysConfig asserts err is a confire InvalidConfig for
// coffer.keys (all CofferConfig.Validate failures use that field).
func requireInvalidCofferKeysConfig(t *testing.T, err error) {
	t.Helper()
	var ic *confireerrors.InvalidConfig
	require.ErrorAs(t, err, &ic)
	require.Equal(t, "coffer.keys", ic.Field())
}
