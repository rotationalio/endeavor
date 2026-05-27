package config

// Coffer configuration: ENDEAVOR_COFFER_KEYS supplies active namespace PKCS#8 keys.

import (
	"crypto/ecdh"
	"crypto/x509"
	"encoding/pem"
	"fmt"

	"go.rtnl.ai/confire"
	"go.rtnl.ai/x/purser"
)

//=============================================================================
// CofferKey
//=============================================================================

// CofferKey is a PKCS#8 PEM private key (X25519 v1) as ASCII bytes.
type CofferKey string

// DERBytes returns a copy of PKCS#8 DER from the PEM value. The caller must clear
// the returned slice when finished; transient decode buffers are zeroed before return.
func (k CofferKey) DERBytes() ([]byte, error) {
	pemBytes := []byte(k)
	if err := validateASCIIPEM(pemBytes); err != nil {
		return nil, err
	}
	defer zeroBytes(pemBytes)

	block, _ := pem.Decode(pemBytes)
	if block == nil {
		return nil, confire.Invalid("coffer", "keys", "invalid PEM block")
	}
	defer zeroBytes(block.Bytes)

	if block.Type != "PRIVATE KEY" {
		return nil, confire.Invalid("coffer", "keys", fmt.Sprintf("unexpected PEM type %q", block.Type))
	}
	return append([]byte(nil), block.Bytes...), nil
}

// Locker builds a purser locker and clears transient DER bytes.
func (k CofferKey) Locker() (purser.Locker, error) {
	der, err := k.DERBytes()
	if err != nil {
		return nil, err
	}
	defer zeroBytes(der)

	if err = validateX25519PKCS8(der); err != nil {
		return nil, err
	}

	spec, err := purser.NewPKCS8(der, purser.EditionV1)
	if err != nil {
		return nil, confire.Invalid("coffer", "keys", fmt.Sprintf("pkcs8: %v", err))
	}
	return spec.Locker()
}

// String redacts the key for logs and config dumps.
func (k CofferKey) String() string {
	return "<redacted>"
}

//=============================================================================
// CofferConfig
//=============================================================================

// CofferConfig holds active key material per write namespace. Production sets
// Enabled=true (the default) and supplies Keys. Tests leave Enabled=false to
// disable coffer at startup so [server.New] does not require seeded key rows.
type CofferConfig struct {
	Enabled bool                 `default:"true" desc:"verify configured PKCS#8 keys against coffer_keys at startup; disable to skip coffer.Init"`
	Keys    map[string]CofferKey `split_words:"true" desc:"namespace:pem; empty namespace is the default write namespace"`
}

// Validate checks the active key map; it is a no-op when [CofferConfig.Enabled] is false.
func (c CofferConfig) Validate() error {
	if !c.Enabled {
		return nil
	}
	if len(c.Keys) == 0 {
		return confire.Invalid("coffer", "keys", "at least one active key is required when coffer is enabled")
	}
	if _, ok := c.Keys[""]; !ok {
		return confire.Invalid("coffer", "keys", "default namespace key (empty map key) is required when coffer is enabled")
	}

	seenKeyID := make(map[string]string)
	for ns, key := range c.Keys {
		if key == "" {
			return confire.Invalid("coffer", "keys", fmt.Sprintf("namespace %q: key value is empty", ns))
		}
		lck, err := key.Locker()
		if err != nil {
			return err
		}
		id := string(lck.KeyID())
		if other, dup := seenKeyID[id]; dup {
			return confire.Invalid("coffer", "keys",
				fmt.Sprintf("namespaces %q and %q share key id %x", other, ns, lck.KeyID()))
		}
		seenKeyID[id] = ns
	}
	return nil
}

// ZeroKeys clears key strings from the config.
func (c *CofferConfig) ZeroKeys() {
	for k := range c.Keys {
		c.Keys[k] = ""
		delete(c.Keys, k)
	}
}

// WipeCofferKeys clears coffer key material on the loaded singleton [Config], if any.
func WipeCofferKeys(extras ...*Config) {
	if c, err := Get(); err == nil {
		c.Coffer.ZeroKeys()
	}
	for _, extra := range extras {
		if extra != nil {
			extra.Coffer.ZeroKeys()
		}
	}
}

// validateASCIIPEM rejects non-ASCII bytes in PEM key material.
func validateASCIIPEM(pemBytes []byte) error {
	for i, b := range pemBytes {
		if b >= 0x80 {
			return confire.Invalid("coffer", "keys",
				fmt.Sprintf("key material must be ASCII PEM (non-ASCII byte at offset %d)", i))
		}
	}
	return nil
}

// validateX25519PKCS8 checks that der is an X25519 PKCS#8 private key.
func validateX25519PKCS8(der []byte) error {
	priv, err := x509.ParsePKCS8PrivateKey(der)
	if err != nil {
		return confire.Invalid("coffer", "keys", fmt.Sprintf("pkcs8 parse: %v", err))
	}
	if _, ok := priv.(*ecdh.PrivateKey); !ok {
		return confire.Invalid("coffer", "keys", "key must be X25519")
	}
	return nil
}

// zeroBytes clears sensitive bytes in place.
func zeroBytes(der []byte) {
	for i := range der {
		der[i] = 0
	}
}
