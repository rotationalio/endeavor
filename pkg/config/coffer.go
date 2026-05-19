package config

import (
	"encoding/hex"
	"fmt"

	"go.rtnl.ai/confire"
)

// CofferConfig holds settings for encrypting application secrets at rest.
type CofferConfig struct {
	// Password is combined with Salt and Argon2id (see go.rtnl.ai/x/purser/keyring)
	// to derive the v1 wrapping key.
	Password string `split_words:"true" default:"" desc:"coffer password (required)"`
	// Salt is 32 hex characters (16 bytes) used with Password for Argon2id;
	// persist with the deployment, not per row.
	Salt string `split_words:"true" default:"" desc:"32 hex chars (16 bytes) Argon2 salt for coffer (required)"`
}

// SaltBytes decodes Salt from hex; length must be exactly the purser keyring salt length.
func (v CofferConfig) SaltBytes() ([]byte, error) {
	return hex.DecodeString(v.Salt)
}

// ZeroPassword clears the in-memory password string (e.g. after coffer init). It does not wipe all historical copies.
func (v *CofferConfig) ZeroPassword() {
	if v == nil {
		return
	}
	v.Password = ""
}

// Validate checks CofferConfig fields.
func (v CofferConfig) Validate() error {
	if v.Password == "" {
		return confire.Required("coffer", "password")
	}
	if v.Salt == "" {
		return confire.Required("coffer", "salt")
	}
	b, err := v.SaltBytes()
	if err != nil {
		return confire.Invalid("coffer", "salt", err.Error())
	}
	const wantSaltLen = 16
	if len(b) != wantSaltLen {
		return confire.Invalid("coffer", "salt", fmt.Sprintf("coffer salt must decode to %d bytes, got %d", wantSaltLen, len(b)))
	}
	return nil
}
