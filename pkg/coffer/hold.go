package coffer

// SecretHold adapts [store.CofferStore] to [hold.Hold] for [purser.Purser].
// The adapter persists a key id alongside each ciphertext row via an injected
// [KeyIDResolver] so concurrent rotations cannot accidentally persist a row
// with a key id that does not match its ciphertext.

import (
	"context"
	"errors"
	"fmt"

	endeavorerrs "go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models/v1"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/purser"
	perrors "go.rtnl.ai/x/purser/errors"
	"go.rtnl.ai/x/purser/hold"
	"go.rtnl.ai/x/purser/hold/identifier"
)

//=============================================================================
// SecretHold
//=============================================================================

// SecretHold adapts [store.CofferStore] to [hold.Hold].
type SecretHold struct {
	Store store.CofferStore
	KeyID KeyIDResolver
}

// SecretHold implements [hold.Hold].
var _ hold.Hold = (*SecretHold)(nil)

// NewSecretHold wraps the store implementation.
func NewSecretHold(s store.CofferStore, resolver KeyIDResolver) (*SecretHold, error) {
	if s == nil || resolver == nil {
		return nil, perrors.ErrInvalidNewArgs
	}
	return &SecretHold{Store: s, KeyID: resolver}, nil
}

// Identifier returns the configured coffer identifier strategy ([ULIDIdentifier]).
func (h *SecretHold) Identifier() identifier.Identifier {
	return ULIDIdentifier{}
}

// Create inserts a row with a generated identifier.
func (h *SecretHold) Create(ctx context.Context, namespace string, ciphertext []byte) (string, error) {
	id, err := h.Identifier().New()
	if err != nil {
		return "", errors.Join(perrors.ErrInvalidIdentifier, err)
	}
	return id, h.CreateWithIdentifier(ctx, namespace, id, ciphertext)
}

// CreateWithIdentifier inserts a row using a caller-provided identifier.
func (h *SecretHold) CreateWithIdentifier(ctx context.Context, namespace, id string, ciphertext []byte) error {
	keyID, err := h.KeyID(ciphertext)
	if err != nil {
		return err
	}
	uid, err := parseULID(id)
	if err != nil {
		return err
	}
	row := &models.CofferSecret{
		Namespace:  namespace,
		ID:         uid,
		Ciphertext: ciphertext,
		KeyID:      keyID,
	}
	return mapErr(h.Store.CreateSecret(ctx, row))
}

// Get returns the stored ciphertext for namespace and identifier.
func (h *SecretHold) Get(ctx context.Context, namespace, id string) ([]byte, error) {
	uid, err := parseULID(id)
	if err != nil {
		return nil, err
	}
	row, err := h.Store.RetrieveSecret(ctx, namespace, uid)
	if err != nil {
		return nil, mapErr(err)
	}
	return row.Ciphertext, nil
}

// Replace overwrites ciphertext for an existing row.
func (h *SecretHold) Replace(ctx context.Context, namespace, id string, ciphertext []byte) error {
	keyID, err := h.KeyID(ciphertext)
	if err != nil {
		return err
	}
	uid, err := parseULID(id)
	if err != nil {
		return err
	}
	return mapErr(h.Store.ReplaceSecret(ctx, namespace, uid, ciphertext, keyID))
}

// Delete removes a row by namespace and identifier.
func (h *SecretHold) Delete(ctx context.Context, namespace, id string) error {
	uid, err := parseULID(id)
	if err != nil {
		return err
	}
	return mapErr(h.Store.DeleteSecret(ctx, namespace, uid))
}

// CompareAndSwap replaces ciphertext only when the stored value matches oldCiphertext.
func (h *SecretHold) CompareAndSwap(ctx context.Context, namespace, id string, oldCiphertext, newCiphertext []byte) error {
	keyID, err := h.KeyID(newCiphertext)
	if err != nil {
		return err
	}
	uid, err := parseULID(id)
	if err != nil {
		return err
	}
	return mapErr(h.Store.CompareAndSwapSecret(ctx, namespace, uid, oldCiphertext, newCiphertext, keyID))
}

// mapErr translates [pkg/errors] values into [perrors] sentinels where applicable.
func mapErr(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, endeavorerrs.ErrNotFound) {
		return perrors.ErrNotFound
	}
	if errors.Is(err, endeavorerrs.ErrCASFailed) {
		return perrors.ErrCASFailed
	}
	if errors.Is(err, endeavorerrs.ErrAlreadyExists) {
		return perrors.ErrDuplicateKey
	}
	return err
}

// parseULID validates id as a [ulid.ULID] for hold operations.
func parseULID(id string) (ulid.ULID, error) {
	u, err := ulid.Parse(id)
	if err != nil {
		return ulid.ULID{}, errors.Join(perrors.ErrInvalidIdentifier, err)
	}
	return u, nil
}

//=============================================================================
// KeyIDResolver
//=============================================================================

// KeyIDResolver returns the key id to persist alongside a ciphertext row.
// Production resolvers MUST derive the key id from the ciphertext envelope
// (see [KeyringResolver]) so that rows survive concurrent rotations with a
// key id that matches their bytes; test-only resolvers may stub this out.
type KeyIDResolver func(ciphertext []byte) ([]byte, error)

// KeyringResolver returns the strict, production [KeyIDResolver]: it routes
// ciphertext through kr.RouteKeyID and returns the matching locker's KeyID,
// or wraps the routing failure in [ErrResolveKeyID]. This preserves the
// invariant that coffer_secrets.key_id always matches its ciphertext.
func KeyringResolver(kr purser.Keyring) KeyIDResolver {
	return func(ciphertext []byte) ([]byte, error) {
		lck, err := kr.RouteKeyID(ciphertext)
		if err != nil {
			return nil, fmt.Errorf("%w: %w", ErrResolveKeyID, err)
		}
		return lck.KeyID(), nil
	}
}

// StaticKeyIDResolver returns a [KeyIDResolver] that returns keyID for every
// ciphertext (ciphertext is ignored). Intended ONLY for conformance tests
// against [hold.Hold] that exercise SecretHold with opaque-blob fixtures.
func StaticKeyIDResolver(keyID []byte) KeyIDResolver {
	fixed := append([]byte(nil), keyID...)
	return func(_ []byte) ([]byte, error) {
		return append([]byte(nil), fixed...), nil
	}
}
