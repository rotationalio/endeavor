package config

import (
	"encoding/hex"
	"fmt"

	"go.rtnl.ai/confire"
)

// VaultConfig holds settings for encrypting application secrets at rest ([go.rtnl.ai/x/vault]).
type VaultConfig struct {
	// AESKeyHex is a 64-character hex string encoding a 32-byte AES-256 key.
	AESKeyHex string `split_words:"true" default:"" desc:"64 hex chars (32 bytes) AES key for vault (required)"`
}

// KeyBytes decodes AESKeyHex.
func (v VaultConfig) KeyBytes() ([]byte, error) {
	return hex.DecodeString(v.AESKeyHex)
}

// Validate checks VaultConfig fields.
func (v VaultConfig) Validate() error {
	if v.AESKeyHex == "" {
		return confire.Required("vault", "aesKeyHex")
	}
	b, err := v.KeyBytes()
	if err != nil {
		return confire.Invalid("vault", "aesKeyHex", err.Error())
	}
	if len(b) != 32 {
		return confire.Invalid("vault", "aesKeyHex", fmt.Sprintf("vault AES key must decode to 32 bytes, got %d", len(b)))
	}
	return nil
}
