package config

import (
	"encoding/hex"
	"fmt"

	"go.rtnl.ai/confire"
)

// VaultConfig holds settings for encrypting application secrets at rest.
type VaultConfig struct {
	// Password is combined with Salt and Argon2id (see go.rtnl.ai/x/vault/keys)
	// to derive the v1 wrapping key.
	Password string `split_words:"true" default:"" desc:"vault password (required)"`
	// Salt is 32 hex characters (16 bytes) used with Password for Argon2id;
	// persist with the deployment, not per row.
	Salt string `split_words:"true" default:"" desc:"32 hex chars (16 bytes) Argon2 salt for vault (required)"`
}

// SaltBytes decodes Salt from hex; length must be exactly [go.rtnl.ai/x/vault/keys.SaltBytes].
func (v VaultConfig) SaltBytes() ([]byte, error) {
	return hex.DecodeString(v.Salt)
}

// ZeroPassword clears the in-memory password string (e.g. after vault init). It does not wipe all historical copies.
func (v *VaultConfig) ZeroPassword() {
	if v == nil {
		return
	}
	v.Password = ""
}

// Validate checks VaultConfig fields.
func (v VaultConfig) Validate() error {
	if v.Password == "" {
		return confire.Required("vault", "password")
	}
	if v.Salt == "" {
		return confire.Required("vault", "salt")
	}
	b, err := v.SaltBytes()
	if err != nil {
		return confire.Invalid("vault", "salt", err.Error())
	}
	const wantSaltLen = 16
	if len(b) != wantSaltLen {
		return confire.Invalid("vault", "salt", fmt.Sprintf("vault salt must decode to %d bytes, got %d", wantSaltLen, len(b)))
	}
	return nil
}
