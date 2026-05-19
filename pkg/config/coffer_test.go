package config_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/confire"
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
	require.Error(t, err)
	require.True(t, confire.IsInvalidConfig(err))
}
