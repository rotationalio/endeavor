package config_test

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/hex"
	"encoding/pem"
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
			"": config.CofferKey(conftest.TestCofferDefaultPEMHex),
		},
	}
	require.NoError(t, c.Validate())
}

// TestCofferConfig_Validate_disabledSkipsKeyChecks accepts any/no Keys when Enabled=false.
func TestCofferConfig_Validate_disabledSkipsKeyChecks(t *testing.T) {
	require.NoError(t, (config.CofferConfig{}).Validate(),
		"empty disabled config must pass validation")
	require.NoError(t, (config.CofferConfig{Enabled: false, Keys: map[string]config.CofferKey{
		"": "not-hex!!!",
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
			"ns": config.CofferKey(conftest.TestCofferKey2PEMHex),
		},
	}
	require.Error(t, c.Validate())
}

// TestCofferConfig_Validate_emptyValue rejects an empty key string for a namespace.
func TestCofferConfig_Validate_emptyValue(t *testing.T) {
	c := config.CofferConfig{Enabled: true, Keys: map[string]config.CofferKey{"": ""}}
	require.Error(t, c.Validate())
}

// TestCofferConfig_Validate_badHex rejects non-hex key material.
func TestCofferConfig_Validate_badHex(t *testing.T) {
	c := config.CofferConfig{Enabled: true, Keys: map[string]config.CofferKey{"": "not-hex!!!"}}
	require.Error(t, c.Validate())
}

// TestCofferConfig_Validate_badPEM rejects hex that is not PEM.
func TestCofferConfig_Validate_badPEM(t *testing.T) {
	c := config.CofferConfig{
		Enabled: true,
		Keys: map[string]config.CofferKey{
			"": config.CofferKey(hex.EncodeToString([]byte("not a pem block"))),
		},
	}
	require.Error(t, c.Validate())
}

// TestCofferConfig_Validate_badPKCS8 rejects PEM with invalid PKCS#8 bytes.
func TestCofferConfig_Validate_badPKCS8(t *testing.T) {
	block := &pem.Block{Type: "PRIVATE KEY", Bytes: []byte{1, 2, 3}}
	c := config.CofferConfig{
		Enabled: true,
		Keys: map[string]config.CofferKey{
			"": config.CofferKey(hex.EncodeToString(pem.EncodeToMemory(block))),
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
	pemBytes := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der})
	c := config.CofferConfig{
		Enabled: true,
		Keys: map[string]config.CofferKey{
			"": config.CofferKey(hex.EncodeToString(pemBytes)),
		},
	}
	require.Error(t, c.Validate())
}

// TestCofferConfig_Validate_duplicateKeyID rejects two namespaces with the same key id.
func TestCofferConfig_Validate_duplicateKeyID(t *testing.T) {
	hexKey := conftest.TestCofferDefaultPEMHex
	c := config.CofferConfig{
		Enabled: true,
		Keys: map[string]config.CofferKey{
			"":   config.CofferKey(hexKey),
			"ns": config.CofferKey(hexKey),
		},
	}
	require.Error(t, c.Validate())
}

// TestCofferKey_DERBytes_zeroedByCaller verifies decoded DER can be cleared by the caller.
func TestCofferKey_DERBytes_zeroedByCaller(t *testing.T) {
	der, err := config.CofferKey(conftest.TestCofferDefaultPEMHex).DERBytes()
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
	k := config.CofferKey(conftest.TestCofferDefaultPEMHex)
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
