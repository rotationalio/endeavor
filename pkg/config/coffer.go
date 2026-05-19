package config

// Coffer configuration: the ENDEAVOR_COFFER_* env vars that source key
// generations for pkg/coffer. Passwords are hex-encoded so that arbitrary
// bytes can be carried through env vars (and so confire's map parsing does
// not collide with delimiter characters in the password itself).

import (
	"bytes"
	"encoding/hex"
	"fmt"

	"go.rtnl.ai/confire"
	"go.rtnl.ai/x/purser"
)

// minCofferPasswordBytes is the minimum decoded byte length we accept for a
// coffer password; 16 bytes is the floor recommended for Argon2id inputs.
const minCofferPasswordBytes = 16

// CofferPassword is a hex-encoded password for coffer key derivation.
type CofferPassword string

// Decode returns the raw password bytes used for derivation. Callers MUST
// purser.Zero the returned slice once derivation completes.
func (p CofferPassword) Decode() ([]byte, error) {
	return hex.DecodeString(string(p))
}

// String redacts the value so accidental log dumps do not leak the password.
func (p CofferPassword) String() string {
	return "<redacted>"
}

// CofferConfig holds settings for encrypting application secrets at rest.
type CofferConfig struct {
	// Keys maps key generation -> hex-encoded password. Parsed by confire as
	// "1:<hex>,2:<hex>". Highest generation is the active key for new writes.
	Keys map[int]CofferPassword `split_words:"true" desc:"map of generation:hex-password (highest is active; gaps allowed after retirement)"`
}

// ActiveGeneration returns the implicit active generation (maximum key in
// Keys). Only valid after Validate has succeeded.
func (c CofferConfig) ActiveGeneration() int {
	maxGen := 0
	for g := range c.Keys {
		if g > maxGen {
			maxGen = g
		}
	}
	return maxGen
}

// ZeroKeys clears in-memory key material.
func (c *CofferConfig) ZeroKeys() {
	if c == nil {
		return
	}
	for g := range c.Keys {
		c.Keys[g] = ""
	}
	c.Keys = nil
}

// Validate checks CofferConfig fields.
func (c CofferConfig) Validate() error {
	if len(c.Keys) == 0 {
		return confire.Required("coffer", "keys")
	}

	decoded := make([][]byte, 0, len(c.Keys))
	generations := make([]int, 0, len(c.Keys))
	defer func() {
		for _, b := range decoded {
			purser.Zero(b)
		}
	}()

	for gen, pw := range c.Keys {
		if gen <= 0 {
			return confire.Invalid("coffer", "keys", fmt.Sprintf("generation %d must be positive", gen))
		}
		if pw == "" {
			return confire.Invalid("coffer", "keys", fmt.Sprintf("generation %d: password is empty", gen))
		}
		raw, err := pw.Decode()
		if err != nil {
			return confire.Invalid("coffer", "keys", fmt.Sprintf("generation %d: invalid hex", gen))
		}
		decoded = append(decoded, raw)
		if len(raw) < minCofferPasswordBytes {
			return confire.Invalid("coffer", "keys", fmt.Sprintf("generation %d: password must decode to at least %d bytes", gen, minCofferPasswordBytes))
		}
		for idx, prev := range decoded[:len(decoded)-1] {
			if bytes.Equal(prev, raw) {
				return confire.Invalid("coffer", "keys", fmt.Sprintf("generations %d and %d share the same password", generations[idx], gen))
			}
		}
		generations = append(generations, gen)
	}
	return nil
}

// WipeCofferKeys clears coffer key passwords on the loaded singleton [Config], if any.
// Each non-nil entry in extras is also cleared (e.g. the server's copy after [Get]).
// Call after successful [coffer.Init].
func WipeCofferKeys(extras ...*Config) {
	mu.Lock()
	if conf != nil {
		conf.Coffer.ZeroKeys()
	}
	mu.Unlock()
	for _, c := range extras {
		if c != nil {
			c.Coffer.ZeroKeys()
		}
	}
}
