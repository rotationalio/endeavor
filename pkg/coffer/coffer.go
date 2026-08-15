package coffer

// Package coffer uses [go.rtnl.ai/x/purser] to encrypt application secrets at rest.
//
// Application code works with plaintext through [purser.Purser] (see [Init], [Default],
// [DefaultJSON], [DefaultString]). Postgres stores opaque ciphertext in coffer_secrets;
// coffer_keys holds per-namespace key metadata and shibboleth proofs. Active PKCS#8 keys
// come from [config.CofferConfig.Keys]; [OpenKeyring] verifies them at startup and
// auto-registers namespaces that have no live row yet. Key rotation still requires the
// operator retire flow in go.rtnl.ai/endeavor/pkg/cli.
//
// FUN FACT: A coffer on a ship is a sturdy, lockable chest or strongbox in
// which valuables such as money, important papers, or precious items were
// securely stored; typically under the care of the ship's captain or purser
// during the age of sail.

// Package wiring: the singleton [purser.Purser] is created in [Init] and stored in
// defaultPurser; tests typically call [NewSecretHold] / [purser.New] directly.

import (
	"context"
	"fmt"
	"sync"

	"go.opentelemetry.io/otel"
	"go.rtnl.ai/endeavor/pkg/coffer/credentials"
	"go.rtnl.ai/endeavor/pkg/config"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/x/purser"
	jsonpurser "go.rtnl.ai/x/purser/wrappers/json"
	stringpurser "go.rtnl.ai/x/purser/wrappers/string"
	"go.rtnl.ai/x/rlog"
)

var (
	tracer              = otel.Tracer("go.rtnl.ai/endeavor/pkg/coffer")
	mu                  sync.RWMutex
	defaultPurser       *purser.Purser
	defaultJSONPurser   *jsonpurser.Purser
	defaultStringPurser *stringpurser.Purser
)

// Init wires the coffer secret store and installs the process-default [purser.Purser].
// It is a no-op when [config.CofferConfig.Enabled] is false; tests opt in by setting
// Enabled=true and providing key material; coffer_keys rows may be seeded or auto-registered.
func Init(ctx context.Context, st CofferStore, cfg config.CofferConfig) error {
	if !cfg.Enabled {
		rlog.Debug("coffer: disabled")
		return nil
	}

	rlog.Debug("coffer: initializing")
	ctx, _, end := teltrace.StartSpan(ctx, tracer, "coffer.Init")
	var err error
	defer func() { end("initialized coffer", err) }()

	if st == nil {
		return ErrNilStore
	}

	hold, err := NewSecretHold(st, keyIDFromCiphertext)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInit, err)
	}

	kr, err := OpenKeyring(ctx, st, cfg)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInit, err)
	}

	p, err := purser.New(hold, kr)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInit, err)
	}

	jp, err := jsonpurser.New(p)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInit, err)
	}

	sp, err := stringpurser.New(p)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInit, err)
	}

	mu.Lock()
	defaultPurser = p
	defaultJSONPurser = jp
	defaultStringPurser = sp
	mu.Unlock()

	credentials.SetPurser(Default)
	credentials.SetJSONPurser(DefaultJSON)

	rlog.Debug("coffer: initialized")
	return nil
}

// Default returns the [purser.Purser] registered by [Init], if any.
func Default() (*purser.Purser, bool) {
	mu.RLock()
	defer mu.RUnlock()
	if defaultPurser == nil {
		return nil, false
	}
	return defaultPurser, true
}

// DefaultJSON returns the JSON wrapper registered by [Init], if any.
func DefaultJSON() (*jsonpurser.Purser, bool) {
	mu.RLock()
	defer mu.RUnlock()
	if defaultJSONPurser == nil {
		return nil, false
	}
	return defaultJSONPurser, true
}

// DefaultString returns the string wrapper registered by [Init], if any.
func DefaultString() (*stringpurser.Purser, bool) {
	mu.RLock()
	defer mu.RUnlock()
	if defaultStringPurser == nil {
		return nil, false
	}
	return defaultStringPurser, true
}
