// Package coffer uses [go.rtnl.ai/x/purser] to encrypt secrets at rest.
//
// Application code works with plaintext secrets through [purser.Purser], while
// Postgres stores opaque ciphertext in coffer_secrets. Keys are managed in
// coffer_keys with passwords supplied via [config.CofferConfig.Keys]; the
// highest configured generation is the active write key.
//
// FUN FACT: A coffer on a ship is a sturdy, lockable chest or strongbox in
// which valuables such as money, important papers, or precious items were
// securely stored; typically under the care of the ship's captain or purser
// during the age of sail.
package coffer

// Package wiring: the singleton [purser.Purser] used by application code is
// created in [Init] and stored in defaultPurser; tests typically call
// [NewSecretHold] / [purser.New] directly instead.

import (
	"context"
	"fmt"
	"sync"

	"go.opentelemetry.io/otel"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/x/purser"
)

// tracer emits coffer span data; one tracer per package matches the rest of
// the codebase (see e.g. pkg/backup/backup.go).
var tracer = otel.Tracer("go.rtnl.ai/endeavor/pkg/coffer")

// Package-level singleton for [Default] / [MustDefault], protected by mu.
var (
	mu            sync.RWMutex
	defaultPurser purser.Purser
)

// Init opens the keyring from the database, wires [SecretHold], and registers
// the composed [purser.Purser] as the process default. Call [config.WipeCofferKeys]
// afterward to remove the in-memory password material.
//
// Errors returned from Init wrap [ErrInit] (and, for the specific case of a
// nil store, [ErrNilStore]); the underlying cause is joined with %w.
func Init(st store.CofferStore, cfg config.CofferConfig) error {
	if st == nil {
		return fmt.Errorf("%w: %w", ErrInit, ErrNilStore)
	}

	var (
		kr  *Keyring
		h   *SecretHold
		p   purser.Purser
		err error
	)

	if kr, err = OpenKeyring(context.Background(), st, cfg); err != nil {
		return fmt.Errorf("%w: keyring: %w", ErrInit, err)
	}
	if h, err = NewSecretHold(st, KeyringResolver(kr)); err != nil {
		return fmt.Errorf("%w: hold: %w", ErrInit, err)
	}
	if p, err = purser.New(h, kr); err != nil {
		return fmt.Errorf("%w: purser: %w", ErrInit, err)
	}

	mu.Lock()
	defer mu.Unlock()
	defaultPurser = p
	return nil
}

// Default returns the [purser.Purser] registered by [Init], if any.
func Default() (purser.Purser, bool) {
	mu.RLock()
	defer mu.RUnlock()
	if defaultPurser == nil {
		return nil, false
	}
	return defaultPurser, true
}

// MustDefault returns the [purser.Purser] from [Init] or panics when [Init]
// has not succeeded; intended for application startup paths that require it.
func MustDefault() purser.Purser {
	p, ok := Default()
	if !ok {
		panic("coffer: not initialized")
	}
	return p
}
