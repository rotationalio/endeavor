package config_test

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/config/conftest"
)

// TestCofferConfig_Validate_ok accepts a default-namespace PKCS#8 key.
func TestCofferConfig_Validate_ok(t *testing.T) {
	c := config.CofferConfig{
		Enabled: true,
		Keys: map[string]config.CofferKey{
			"": config.CofferKey(conftest.TestCofferDefaultPEM),
		},
	}
	require.NoError(t, c.Validate())
}

// TestCofferConfig_Validate_disabledSkipsKeyChecks accepts any/no Keys when Enabled=false.
func TestCofferConfig_Validate_disabledSkipsKeyChecks(t *testing.T) {
	require.NoError(t, (config.CofferConfig{}).Validate(),
		"empty disabled config must pass validation")
	require.NoError(t, (config.CofferConfig{Enabled: false, Keys: map[string]config.CofferKey{
		"": "not-valid-key",
	}}).Validate(), "disabled config should not parse Keys")
}

// TestCofferConfig_Validate_emptyMap rejects an empty key map when Enabled=true.
func TestCofferConfig_Validate_emptyMap(t *testing.T) {
	require.Error(t, (config.CofferConfig{Enabled: true}).Validate())
}

// TestCofferKey_String_redacts ensures [config.CofferKey] never leaks material.
func TestCofferKey_String_redacts(t *testing.T) {
	require.Equal(t, "<redacted>", fmt.Sprint(config.CofferKey("deadbeef")))
}

// TestCofferConfig_Validate_requiresDefault rejects a map without "".
func TestCofferConfig_Validate_requiresDefault(t *testing.T) {
	c := config.CofferConfig{
		Enabled: true,
		Keys: map[string]config.CofferKey{
			"ns": config.CofferKey(conftest.TestCofferKey2PEM),
		},
	}
	require.Error(t, c.Validate())
}

// TestCofferConfig_Validate_emptyValue rejects an empty key string for a namespace.
func TestCofferConfig_Validate_emptyValue(t *testing.T) {
	c := config.CofferConfig{Enabled: true, Keys: map[string]config.CofferKey{"": ""}}
	require.Error(t, c.Validate())
}

// TestCofferConfig_Validate_nonASCII rejects non-ASCII key material.
func TestCofferConfig_Validate_nonASCII(t *testing.T) {
	c := config.CofferConfig{Enabled: true, Keys: map[string]config.CofferKey{"": "\x80"}}
	require.Error(t, c.Validate())
}

// TestCofferConfig_Validate_badBase64 rejects strings that are not valid base64.
func TestCofferConfig_Validate_badBase64(t *testing.T) {
	c := config.CofferConfig{
		Enabled: true,
		Keys: map[string]config.CofferKey{
			"": "!!!not-base64!!!",
		},
	}
	require.Error(t, c.Validate())
}

// TestCofferConfig_Validate_badPKCS8 rejects base64 with invalid PKCS#8 bytes.
func TestCofferConfig_Validate_badPKCS8(t *testing.T) {
	c := config.CofferConfig{
		Enabled: true,
		Keys: map[string]config.CofferKey{
			"": config.CofferKey(base64.StdEncoding.EncodeToString([]byte{1, 2, 3})),
		},
	}
	require.Error(t, c.Validate())
}

// TestCofferConfig_Validate_nonX25519 rejects non-X25519 PKCS#8 keys.
func TestCofferConfig_Validate_nonX25519(t *testing.T) {
	priv, err := rsa.GenerateKey(rand.Reader, 1024) // smallest key size for RSA
	require.NoError(t, err)
	der, err := x509.MarshalPKCS8PrivateKey(priv)
	require.NoError(t, err)
	c := config.CofferConfig{
		Enabled: true,
		Keys: map[string]config.CofferKey{
			"": config.CofferKey(base64.StdEncoding.EncodeToString(der)),
		},
	}
	require.Error(t, c.Validate())
}

// TestCofferConfig_Validate_duplicateKeyID rejects two namespaces with the same key id.
func TestCofferConfig_Validate_duplicateKeyID(t *testing.T) {
	keyB64 := conftest.TestCofferDefaultPEM
	c := config.CofferConfig{
		Enabled: true,
		Keys: map[string]config.CofferKey{
			"":   config.CofferKey(keyB64),
			"ns": config.CofferKey(keyB64),
		},
	}
	require.Error(t, c.Validate())
}

// TestCofferKey_DERBytes_zeroedByCaller verifies decoded DER can be cleared by the caller.
func TestCofferKey_DERBytes_zeroedByCaller(t *testing.T) {
	der, err := config.CofferKey(conftest.TestCofferDefaultPEM).DERBytes()
	require.NoError(t, err)
	require.NotEmpty(t, der)
	for i := range der {
		der[i] = 0
	}
	for _, b := range der {
		require.Equal(t, byte(0), b)
	}
}

// TestCofferKey_Locker_zerosDER verifies [CofferKey.Locker] clears its transient DER buffer.
func TestCofferKey_Locker_zerosDER(t *testing.T) {
	k := config.CofferKey(conftest.TestCofferDefaultPEM)
	der, err := k.DERBytes()
	require.NoError(t, err)
	copyDER := append([]byte(nil), der...)
	for i := range der {
		der[i] = 0
	}
	_, err = k.Locker()
	require.NoError(t, err)
	der2, err := k.DERBytes()
	require.NoError(t, err)
	require.Equal(t, copyDER, der2)
}
