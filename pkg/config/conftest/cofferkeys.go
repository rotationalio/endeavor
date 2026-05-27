package conftest

// Deterministic coffer test keys (PKCS#8 PEM, X25519 v1).

import (
	"crypto/ecdh"
	"crypto/x509"
	"encoding/pem"
)

var (
	// TestCofferDefaultPEM is the default-namespace test key.
	TestCofferDefaultPEM string
	// TestCofferKey2PEM is a named-namespace test key.
	TestCofferKey2PEM string
	// TestCofferKey3PEM is another distinct test key.
	TestCofferKey3PEM string
)

func init() {
	TestCofferDefaultPEM = mustPEM(repeatByte(0x00, 32))
	TestCofferKey2PEM = mustPEM(repeatByte(0xfe, 32))
	TestCofferKey3PEM = mustPEM(repeatByte(0xaa, 32))
}

// repeatByte returns a slice of n bytes, each set to the given byte.
func repeatByte(b byte, n int) []byte {
	out := make([]byte, n)
	for i := range out {
		out[i] = b
	}
	return out
}

// mustPEM converts a seed to a PKCS#8 PEM private key string.
func mustPEM(seed []byte) string {
	priv, err := ecdh.X25519().NewPrivateKey(seed)
	if err != nil {
		panic("conftest: coffer test seed: " + err.Error())
	}
	der, err := x509.MarshalPKCS8PrivateKey(priv)
	if err != nil {
		panic("conftest: marshal pkcs8: " + err.Error())
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}))
}
