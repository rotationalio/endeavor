package coffer

// SecretHold adapts a [CofferSecretStore] to [hold.Hold] for [purser.Purser].

import (
	"context"
	"fmt"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/ulid"
	perrors "go.rtnl.ai/x/purser/errors"
	"go.rtnl.ai/x/purser/hold"
	"go.rtnl.ai/x/purser/hold/identifier"
	"go.rtnl.ai/x/purser/keyring/registry"
)

//=============================================================================
// SecretHold
//=============================================================================

// KeyResolver is a function that resolves the key id from a ciphertext. It is
// needed because the hold conformance tests use a null locker which doesn't
// work with the [registry.ParseKeyID] resolver.
type KeyResolver func(ciphertext []byte) (keyID []byte, err error)

// SecretHold adapts a secret store to [hold.Hold].
type SecretHold struct {
	Store       CofferSecretStore
	KeyResolver KeyResolver
}

// SecretHold implements [hold.Hold].
var _ hold.Hold = (*SecretHold)(nil)

// NewSecretHold wraps the store implementation. When resolve is nil, [keyIDFromCiphertext] is used.
func NewSecretHold(s CofferSecretStore, resolve KeyResolver) (*SecretHold, error) {
	if s == nil {
		return nil, perrors.ErrInvalidNewArgs
	}
	if resolve == nil {
		resolve = keyIDFromCiphertext
	}
	return &SecretHold{Store: s, KeyResolver: resolve}, nil
}

// Identifier returns the coffer ULID identifier strategy.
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
	keyID, err := h.KeyResolver(ciphertext)
	if err != nil {
		return err
	}
	uid, err := parseULID(id)
	if err != nil {
		return err
	}
	row := &models.CofferSecret{
		BaseModel:  tidal.BaseModel{ID: uid},
		Namespace:  namespace,
		Ciphertext: ciphertext,
		KeyID:      keyID,
	}
	return mapErr(h.Store.CreateCofferSecret(ctx, row))
}

// Get returns the stored ciphertext for namespace and identifier.
func (h *SecretHold) Get(ctx context.Context, namespace, id string) ([]byte, error) {
	uid, err := parseULID(id)
	if err != nil {
		return nil, err
	}
	row, err := h.Store.RetrieveCofferSecret(ctx, namespace, uid)
	if err != nil {
		return nil, mapErr(err)
	}
	return row.Ciphertext, nil
}

// Replace overwrites ciphertext for an existing row.
func (h *SecretHold) Replace(ctx context.Context, namespace, id string, ciphertext []byte) error {
	keyID, err := h.KeyResolver(ciphertext)
	if err != nil {
		return err
	}
	uid, err := parseULID(id)
	if err != nil {
		return err
	}
	row := &models.CofferSecret{
		BaseModel:  tidal.BaseModel{ID: uid},
		Namespace:  namespace,
		Ciphertext: ciphertext,
		KeyID:      keyID,
	}
	return mapErr(h.Store.UpdateCofferSecret(ctx, row))
}

// Delete removes a row by namespace and identifier.
func (h *SecretHold) Delete(ctx context.Context, namespace, id string) error {
	uid, err := parseULID(id)
	if err != nil {
		return err
	}
	return mapErr(h.Store.DeleteCofferSecret(ctx, namespace, uid))
}

// CompareAndSwap replaces ciphertext only when the stored value matches oldCiphertext.
func (h *SecretHold) CompareAndSwap(ctx context.Context, namespace, id string, oldCiphertext, newCiphertext []byte) error {
	keyID, err := h.KeyResolver(newCiphertext)
	if err != nil {
		return err
	}
	uid, err := parseULID(id)
	if err != nil {
		return err
	}
	return mapErr(h.Store.CompareAndSwapCofferSecret(ctx, namespace, uid, oldCiphertext, newCiphertext, keyID))
}

// mapErr translates endeavor store errors into purser sentinels where applicable.
func mapErr(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, errors.ErrNotFound) {
		return perrors.ErrNotFound
	}
	if errors.Is(err, errors.TidalErrNotFound) {
		return perrors.ErrNotFound
	}
	if errors.Is(err, errors.ErrCASFailed) {
		return perrors.ErrCASFailed
	}
	if errors.Is(err, errors.ErrAlreadyExists) {
		return perrors.ErrDuplicateKey
	}
	if errors.Is(err, errors.TidalErrAlreadyExists) {
		return perrors.ErrDuplicateKey
	}
	if errors.Is(err, errors.ErrInvalidIdentifier) {
		return perrors.ErrDuplicateKey
	}
	if errors.Is(err, errors.TidalErrInvalidIdentifier) {
		return perrors.ErrDuplicateKey
	}
	return err
}

// keyIDFromCiphertext extracts the sealing key id from purser ciphertext.
func keyIDFromCiphertext(ciphertext []byte) ([]byte, error) {
	keyID, err := registry.ParseKeyID(ciphertext)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrResolveKeyID, err)
	}
	return keyID, nil
}

// keyIDFromCiphertext implements [KeyResolver].
var _ KeyResolver = keyIDFromCiphertext

// parseULID validates id as a [ulid.ULID] for hold operations.
func parseULID(id string) (ulid.ULID, error) {
	u, err := ulid.Parse(id)
	if err != nil {
		return ulid.ULID{}, errors.Join(perrors.ErrInvalidIdentifier, err)
	}
	return u, nil
}

//=============================================================================
// ULIDIdentifier
//=============================================================================

// ULIDIdentifier implements [identifier.Identifier] using [go.rtnl.ai/ulid].
type ULIDIdentifier struct{}

// ULIDIdentifier implements [identifier.Identifier].
var _ identifier.Identifier = ULIDIdentifier{}

// New mints a cryptographically secure [ulid.ULID] string.
func (ULIDIdentifier) New() (string, error) {
	return ulid.MakeSecure().String(), nil
}

// Parse validates id as a [ulid.ULID] string.
func (ULIDIdentifier) Parse(id string) error {
	_, err := parseULID(id)
	return err
}

// MarshalBinary encodes the canonical [ulid.ULID] string to 16 raw octets.
func (ULIDIdentifier) MarshalBinary(id string) ([]byte, error) {
	u, err := ulid.Parse(id)
	if err != nil {
		return nil, err
	}
	return append([]byte(nil), u.Bytes()...), nil
}

// UnmarshalBinary decodes 16 raw [ulid.ULID] octets to the canonical string form.
func (ULIDIdentifier) UnmarshalBinary(src []byte) (string, error) {
	if len(src) != 16 {
		return "", ErrInvalidULIDLen
	}
	return ulid.ULID(src).String(), nil
}
