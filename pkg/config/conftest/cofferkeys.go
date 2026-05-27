package conftest

// Deterministic coffer test keys (base64 PKCS#8 DER, X25519 v1).

import (
	"crypto/ecdh"
	"crypto/x509"
	"encoding/base64"
)

var (
	// TestCofferDefaultPEM is the default-namespace test key (base64 PKCS#8 DER).
	TestCofferDefaultPEM string
	// TestCofferKey2PEM is a named-namespace test key.
	TestCofferKey2PEM string
	// TestCofferKey3PEM is another distinct test key.
	TestCofferKey3PEM string
)

func init() {
	TestCofferDefaultPEM = mustKeyB64(repeatByte(0x00, 32))
	TestCofferKey2PEM = mustKeyB64(repeatByte(0xfe, 32))
	TestCofferKey3PEM = mustKeyB64(repeatByte(0xaa, 32))
}

// repeatByte returns a slice of n bytes, each set to the given byte.
func repeatByte(b byte, n int) []byte {
	out := make([]byte, n)
	for i := range out {
		out[i] = b
	}
	return out
}

// mustKeyB64 converts a seed to a standard-base64 PKCS#8 private key string.
func mustKeyB64(seed []byte) string {
	priv, err := ecdh.X25519().NewPrivateKey(seed)
	if err != nil {
		panic("conftest: coffer test seed: " + err.Error())
	}
	der, err := x509.MarshalPKCS8PrivateKey(priv)
	if err != nil {
		panic("conftest: marshal pkcs8: " + err.Error())
	}
	return base64.StdEncoding.EncodeToString(der)
}
