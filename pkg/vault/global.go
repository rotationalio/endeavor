package vault

import (
	"fmt"
	"sync"

	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/store"
	rtvault "go.rtnl.ai/x/vault"
	"go.rtnl.ai/x/vault/keys"
	vaultv1 "go.rtnl.ai/x/vault/v1"
)

var (
	mu           sync.RWMutex
	defaultVault rtvault.Vault
)

// Init derives the v1 wrapping key from cfg (Argon2id), opens a [go.rtnl.ai/x/vault/v1.Vault]
// over st, and registers it as the process default. Call [config.WipeVaultPassword]
// afterward.
func Init(st store.VaultSecretStore, cfg config.VaultConfig) error {
	if st == nil {
		return fmt.Errorf("vault init: nil store")
	}

	saltBytes, err := cfg.SaltBytes()
	if err != nil {
		return fmt.Errorf("vault init: invalid salt: %w", err)
	}
	defer keys.Zero(saltBytes)

	pw := []byte(cfg.Password)
	defer keys.Zero(pw)

	// RFC 9106 second profile (64 MiB, t=3): predictable RAM in containers/VMs;
	// avoid [go.rtnl.ai/x/vault/keys.DefaultParams] (~2 GiB per derive).
	seed, err := keys.Derive(pw, saltBytes, keys.MemoryConstrainedParams(), keys.DerivedKeyBytes)
	if err != nil {
		return fmt.Errorf("vault init: derive: %w", err)
	}
	defer keys.Zero(seed)

	priv, err := keys.FromSeed(seed)
	if err != nil {
		return fmt.Errorf("vault init: wrapping key: %w", err)
	}

	v, err := vaultv1.New(priv, NewSecretStorage(st), ULIDIdentifier{})
	if err != nil {
		return fmt.Errorf("vault init: v1: %w", err)
	}

	mu.Lock()
	defer mu.Unlock()
	defaultVault = v
	return nil
}

// Default returns the vault from [Init], if any.
func Default() (rtvault.Vault, bool) {
	mu.RLock()
	defer mu.RUnlock()
	if defaultVault == nil {
		return nil, false
	}
	return defaultVault, true
}

// MustDefault returns the vault from [Init] or panics if [Init] has not succeeded.
func MustDefault() rtvault.Vault {
	v, ok := Default()
	if !ok {
		panic("vault: not initialized")
	}
	return v
}
