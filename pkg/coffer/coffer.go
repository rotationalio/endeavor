// Package coffer provides encrypted, database-backed secret storage using
// [go.rtnl.ai/x/purser].
//
// Configure Coffer with [config.CofferConfig] and initialize it once at
// application startup by calling [Init] with a [CofferStore]. Initialization
// loads and verifies the configured PKCS#8 keys, registers missing namespaces,
// and installs the process-wide default Pursers. A disabled configuration is
// supported and leaves Coffer uninitialized.
//
// # Everyday secret operations
//
// After [Init], use [Default] for opaque bytes, [DefaultString] for strings,
// or [DefaultJSON] for structured values:
//
//	p, ok := coffer.Default()
//	if !ok {
//		return errors.New("coffer is not initialized")
//	}
//	id, err := p.Store(ctx, "credentials.provider", []byte("secret"))
//
//	jp, ok := coffer.DefaultJSON()
//	if !ok {
//		return errors.New("coffer is not initialized")
//	}
//	id, err := jp.Store(ctx, "credentials.provider", map[string]string{
//		"api_key": "secret",
//	})
//
// Application code will usually prefer the helpers in [credentials]:
//
//	id, err := credentials.Store(ctx, namespace.ProviderCredentials,
//		credentials.APIKey(apiKey))
//	loaded, err := credentials.Load(ctx, namespace.ProviderCredentials, id)
//
// Use constants from [coffer/namespace] for namespaces because namespace names
// are persisted identifiers. PostgreSQL stores encrypted values in
// coffer_secrets and key metadata in coffer_keys; plaintext and encryption keys
// are never stored in those tables.
//
// # Transaction-bound operations
//
// If a multi-step operation already owns a [tidal/conn.Tx], create one
// [credentials.Transaction] from that transaction and reuse it for every
// secret operation. Do not call the process-wide helpers from inside the
// transaction; those helpers open their own transaction.
//
//	tx, err := st.Begin(ctx, nil)
//	if err != nil {
//		return err
//	}
//	defer tx.Rollback()
//
//	secrets, err := credentials.NewTransaction(tx.Tx)
//	if err != nil {
//		return err
//	}
//
//	id, err := secrets.Store(ctx, namespace.OAuthCredentials,
//		credentials.OAuth2Token(token))
//	if err != nil {
//		return err
//	}
//
//	if err := saveOAuthRow(tx.Tx, id); err != nil {
//		return err
//	}
//	return tx.Commit()
//
// The transaction-bound wrapper uses the caller's transaction for storing,
// retrieving, updating, and deleting secrets. It does not support
// compare-and-swap (CAS). Use the regular [CofferTransactionStore] and
// [CofferSecretStore] APIs for CAS-based key rotation.
//
// # Initialization and key rotation
//
// [Init] may register a configured namespace when no live coffer_keys row exists.
// Existing live rows must match the configured key ID and locker edition.
// Key rotation is an operator workflow and should use the Endeavor coffer
// retire command, which performs the required locking and CAS operations.
//
// Tests can initialize Coffer against the test store like the application.
// Tests needing an isolated hold can construct [NewSecretHold] directly with a
// [CofferSecretStore] and a test key resolver.
//
// FUN FACT: A coffer on a ship is a sturdy, lockable chest or strongbox in
// which valuables such as money, important papers, or precious items were
// securely stored; typically under the care of the ship's captain or purser
// during the age of sail.
package coffer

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
	defaultKeyring      *Keyring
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
	defaultKeyring = kr
	mu.Unlock()

	credentials.SetPurser(Default)
	credentials.SetJSONPurser(DefaultJSON)
	credentials.SetTransactionPurser(transactionPurser)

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
