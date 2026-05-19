package coffer

// Secret hold adapter for Endeavor's coffer secret store.

import (
	"context"
	"errors"

	endeavorerrs "go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models/v1"
	"go.rtnl.ai/ulid"
	perrors "go.rtnl.ai/x/purser/errors"
	"go.rtnl.ai/x/purser/hold"
	"go.rtnl.ai/x/purser/hold/identifier"
)

// SecretHold adapts [store.CofferStore] to [hold.Hold].
type SecretHold struct {
	Store store.CofferStore
}

// SecretHold implements [hold.Hold].
var _ hold.Hold = (*SecretHold)(nil)

// NewSecretHold wraps the store implementation.
func NewSecretHold(s store.CofferStore) (*SecretHold, error) {
	if s == nil {
		return nil, perrors.ErrInvalidNewArgs
	}
	return &SecretHold{Store: s}, nil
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
	uid, err := ulid.Parse(id)
	if err != nil {
		return err
	}
	row := &models.CofferSecret{
		Namespace:  namespace,
		ID:         uid,
		Ciphertext: ciphertext,
	}
	return mapErr(h.Store.CreateSecret(ctx, row))
}

// Get returns the stored ciphertext for namespace and identifier.
func (h *SecretHold) Get(ctx context.Context, namespace, id string) ([]byte, error) {
	uid, err := ulid.Parse(id)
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
	uid, err := ulid.Parse(id)
	if err != nil {
		return err
	}
	return mapErr(h.Store.ReplaceSecret(ctx, namespace, uid, ciphertext))
}

// Delete removes a row by namespace and identifier.
func (h *SecretHold) Delete(ctx context.Context, namespace, id string) error {
	uid, err := ulid.Parse(id)
	if err != nil {
		return err
	}
	return mapErr(h.Store.DeleteSecret(ctx, namespace, uid))
}

// CompareAndSwap replaces ciphertext only when the stored value matches oldCiphertext.
func (h *SecretHold) CompareAndSwap(ctx context.Context, namespace, id string, oldCiphertext, newCiphertext []byte) error {
	uid, err := ulid.Parse(id)
	if err != nil {
		return err
	}
	return mapErr(h.Store.CompareAndSwapSecret(ctx, namespace, uid, oldCiphertext, newCiphertext))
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
