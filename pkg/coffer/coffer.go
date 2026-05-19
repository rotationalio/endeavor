// Package coffer uses [go.rtnl.ai/x/purser] to encrypt secrets at rest.
//
// Application code works with plaintext secrets through [purser.Purser], while
// Postgres stores opaque ciphertext in coffer_secrets. This package wires the
// database-backed [SecretHold] to a purser keyring and v1 locker derived from
// [config.CofferConfig].
//
// FUN FACT: A coffer on a ship is a sturdy, lockable chest or strongbox in
// which valuables such as money, important papers, or precious items were
// securely stored; typically under the care of the ship's captain or purser
// during the age of sail.
package coffer

import (
	"fmt"
	"sync"

	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/x/purser"
	"go.rtnl.ai/x/purser/keyring"
	"go.rtnl.ai/x/purser/keyring/memring"
	lockerv1 "go.rtnl.ai/x/purser/locker/v1"
)

var (
	mu            sync.RWMutex
	defaultPurser purser.Purser
)

// Init derives the v1 locker from cfg, opens a [SecretHold] over st, and
// registers the composed [purser.Purser] as the process default. Call
// [config.WipeCofferPassword] afterward.
func Init(st store.CofferStore, cfg config.CofferConfig) error {
	if st == nil {
		return fmt.Errorf("coffer init: nil store")
	}

	saltBytes, err := cfg.SaltBytes()
	if err != nil {
		return fmt.Errorf("coffer init: invalid salt: %w", err)
	}
	defer purser.Zero(saltBytes)

	pw := []byte(cfg.Password)
	defer purser.Zero(pw)

	lck, err := lockerv1.FromPassword(pw, saltBytes, keyring.MemoryConstrainedParams())
	if err != nil {
		return fmt.Errorf("coffer init: locker: %w", err)
	}

	h, err := NewSecretHold(st)
	if err != nil {
		return fmt.Errorf("coffer init: hold: %w", err)
	}

	kr, err := memring.New(lck)
	if err != nil {
		return fmt.Errorf("coffer init: keyring: %w", err)
	}

	p, err := purser.New(h, kr)
	if err != nil {
		return fmt.Errorf("coffer init: purser: %w", err)
	}

	mu.Lock()
	defer mu.Unlock()
	defaultPurser = p
	return nil
}

// Default returns the purser from [Init], if any.
func Default() (purser.Purser, bool) {
	mu.RLock()
	defer mu.RUnlock()
	if defaultPurser == nil {
		return nil, false
	}
	return defaultPurser, true
}

// MustDefault returns the purser from [Init] or panics if [Init] has not succeeded.
func MustDefault() purser.Purser {
	p, ok := Default()
	if !ok {
		panic("coffer: not initialized")
	}
	return p
}
