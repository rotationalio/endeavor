package conftest

// Deterministic coffer test keys (hex-encoded PKCS#8 PEM, X25519 v1).

import (
	"crypto/ecdh"
	"crypto/x509"
	"encoding/hex"
	"encoding/pem"
)

var (
	// TestCofferDefaultPEMHex is the default-namespace test key (hex-encoded PEM).
	TestCofferDefaultPEMHex string
	// TestCofferKey2PEMHex is a named-namespace test key.
	TestCofferKey2PEMHex string
	// TestCofferKey3PEMHex is another distinct test key.
	TestCofferKey3PEMHex string
)

func init() {
	TestCofferDefaultPEMHex = mustPEMHex(repeatByte(0x00, 32))
	TestCofferKey2PEMHex = mustPEMHex(repeatByte(0xfe, 32))
	TestCofferKey3PEMHex = mustPEMHex(repeatByte(0xaa, 32))
}

// repeatByte returns a slice of n bytes, each set to the given byte.
func repeatByte(b byte, n int) []byte {
	out := make([]byte, n)
	for i := range out {
		out[i] = b
	}
	return out
}

// mustPEMHex converts a seed to a hex-encoded PKCS#8 PEM private key.
func mustPEMHex(seed []byte) string {
	priv, err := ecdh.X25519().NewPrivateKey(seed)
	if err != nil {
		panic("conftest: coffer test seed: " + err.Error())
	}
	der, err := x509.MarshalPKCS8PrivateKey(priv)
	if err != nil {
		panic("conftest: marshal pkcs8: " + err.Error())
	}
	pemBytes := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der})
	return hex.EncodeToString(pemBytes)
}
