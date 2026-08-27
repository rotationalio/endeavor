// Package adapter bridges the root store to the OAuth persistence ports.
package adapter

import (
	"context"
	"time"

	rootstore "go.rtnl.ai/endeavor/pkg/store"
	storeoauth "go.rtnl.ai/endeavor/pkg/store/oauth"
	"go.rtnl.ai/endeavor/pkg/store/oauth/types"
	"go.rtnl.ai/ulid"
	"golang.org/x/oauth2"
)

// Storage adapts root store transactions to the OAuth storage and flow-store
// contracts.
type Storage struct {
	store *rootstore.Store
}

// New constructs an OAuth persistence adapter over the root store.
func New(store *rootstore.Store) *Storage {
	return &Storage{store: store}
}

var (
	_ storeoauth.Storage   = (*Storage)(nil)
	_ storeoauth.FlowStore = (*Storage)(nil)
)

func (s *Storage) LoadClient(ctx context.Context, key storeoauth.ClientKey) (out *storeoauth.ClientRecord, err error) {
	err = s.store.WithReadOnly(ctx, func(tx *rootstore.Txn) error {
		out, err = storeoauth.NewRepository(tx.Tx).LoadClient(ctx, key)
		return err
	})
	return out, err
}

func (s *Storage) LoadClientByID(ctx context.Context, id ulid.ULID) (out *storeoauth.ClientRecord, err error) {
	err = s.store.WithReadOnly(ctx, func(tx *rootstore.Txn) error {
		out, err = storeoauth.NewRepository(tx.Tx).LoadClientByID(ctx, id)
		return err
	})
	return out, err
}

// Commits client, secret, grant, token invalidation, and flow invalidation
// through one root-store transaction.
func (s *Storage) SaveClientGrant(
	ctx context.Context,
	client storeoauth.ClientRecord,
	secret storeoauth.ClientSecretMaterial,
	grant storeoauth.GrantRecord,
) error {
	return s.store.WithTx(ctx, nil, func(tx *rootstore.Txn) error {
		return storeoauth.NewRepository(tx.Tx).SaveClientGrant(ctx, client, secret, grant)
	})
}

func (s *Storage) DeleteClient(ctx context.Context, key storeoauth.ClientKey) error {
	return s.store.WithTx(ctx, nil, func(tx *rootstore.Txn) error {
		return storeoauth.NewRepository(tx.Tx).DeleteClient(ctx, key)
	})
}

func (s *Storage) LoadClientSecret(ctx context.Context, id ulid.ULID) (out string, err error) {
	err = s.store.WithReadOnly(ctx, func(tx *rootstore.Txn) error {
		out, err = storeoauth.NewRepository(tx.Tx).LoadClientSecret(ctx, id)
		return err
	})
	return out, err
}

func (s *Storage) LoadGrant(ctx context.Context, key storeoauth.GrantKey) (out *storeoauth.GrantRecord, err error) {
	err = s.store.WithReadOnly(ctx, func(tx *rootstore.Txn) error {
		out, err = storeoauth.NewRepository(tx.Tx).LoadGrant(ctx, key)
		return err
	})
	return out, err
}

// LoadOwnerGrant retrieves an owner's current OAuth grant without requiring
// the caller to know the canonical protected-resource value.
func (s *Storage) LoadOwnerGrant(ctx context.Context, ownerKind types.OwnerKind, ownerID ulid.ULID) (out *storeoauth.GrantRecord, err error) {
	err = s.store.WithReadOnly(ctx, func(tx *rootstore.Txn) error {
		out, err = storeoauth.NewRepository(tx.Tx).LoadOwnerGrant(ctx, ownerKind, ownerID)
		return err
	})
	return out, err
}

func (s *Storage) DeleteGrant(ctx context.Context, key storeoauth.GrantKey) error {
	return s.store.WithTx(ctx, nil, func(tx *rootstore.Txn) error {
		return storeoauth.NewRepository(tx.Tx).DeleteGrant(ctx, key)
	})
}

// Removes one grant and invalidates its pending flows in the same root-store
// transaction while retaining the reusable client.
func (s *Storage) DeleteGrantConfiguration(ctx context.Context, key storeoauth.GrantKey) error {
	return s.store.WithTx(ctx, nil, func(tx *rootstore.Txn) error {
		return storeoauth.NewRepository(tx.Tx).DeleteGrantConfiguration(ctx, key)
	})
}

func (s *Storage) SaveGrantToken(ctx context.Context, key storeoauth.GrantKey, token *oauth2.Token) error {
	return s.store.WithTx(ctx, nil, func(tx *rootstore.Txn) error {
		return storeoauth.NewRepository(tx.Tx).SaveGrantToken(ctx, key, token)
	})
}

// Clears an unusable token and its encrypted material in one root-store
// transaction.
func (s *Storage) ClearGrantToken(ctx context.Context, key storeoauth.GrantKey) error {
	return s.store.WithTx(ctx, nil, func(tx *rootstore.Txn) error {
		return storeoauth.NewRepository(tx.Tx).ClearGrantToken(ctx, key)
	})
}

func (s *Storage) ClaimGrantRefresh(ctx context.Context, key storeoauth.GrantKey, duration time.Duration) (out *storeoauth.RefreshLease, err error) {
	err = s.store.WithTx(ctx, nil, func(tx *rootstore.Txn) error {
		out, err = storeoauth.NewRepository(tx.Tx).ClaimGrantRefresh(ctx, key, duration)
		return err
	})
	return out, err
}

func (s *Storage) ReleaseGrantRefresh(ctx context.Context, key storeoauth.GrantKey, id ulid.ULID) error {
	return s.store.WithTx(ctx, nil, func(tx *rootstore.Txn) error {
		return storeoauth.NewRepository(tx.Tx).ReleaseGrantRefresh(ctx, key, id)
	})
}

func (s *Storage) LoadToken(ctx context.Context, id ulid.ULID) (out *oauth2.Token, err error) {
	err = s.store.WithReadOnly(ctx, func(tx *rootstore.Txn) error {
		out, err = storeoauth.NewRepository(tx.Tx).LoadToken(ctx, id)
		return err
	})
	return out, err
}

func (s *Storage) CreateFlow(ctx context.Context, flow storeoauth.FlowRecord) error {
	return s.store.WithTx(ctx, nil, func(tx *rootstore.Txn) error {
		return storeoauth.NewRepository(tx.Tx).CreateFlow(ctx, flow)
	})
}

func (s *Storage) LoadFlow(ctx context.Context, owner storeoauth.GrantKey, id ulid.ULID) (out *storeoauth.FlowRecord, err error) {
	err = s.store.WithReadOnly(ctx, func(tx *rootstore.Txn) error {
		out, err = storeoauth.NewRepository(tx.Tx).LoadFlow(ctx, owner, id)
		return err
	})
	return out, err
}

func (s *Storage) LoadCodeVerifier(ctx context.Context, id ulid.ULID) (out string, err error) {
	err = s.store.WithReadOnly(ctx, func(tx *rootstore.Txn) error {
		out, err = storeoauth.NewRepository(tx.Tx).LoadCodeVerifier(ctx, id)
		return err
	})
	return out, err
}

func (s *Storage) DeleteCodeVerifier(ctx context.Context, id ulid.ULID) error {
	return s.store.WithTx(ctx, nil, func(tx *rootstore.Txn) error {
		return storeoauth.NewRepository(tx.Tx).DeleteCodeVerifier(ctx, id)
	})
}

func (s *Storage) ClaimFlow(ctx context.Context, hash []byte) (out *storeoauth.FlowRecord, err error) {
	err = s.store.WithTx(ctx, nil, func(tx *rootstore.Txn) error {
		out, err = storeoauth.NewRepository(tx.Tx).ClaimFlow(ctx, hash)
		return err
	})
	return out, err
}

func (s *Storage) FinishFlow(ctx context.Context, id ulid.ULID, status types.FlowStatus, message string) error {
	return s.store.WithTx(ctx, nil, func(tx *rootstore.Txn) error {
		return storeoauth.NewRepository(tx.Tx).FinishFlow(ctx, id, status, message)
	})
}

func (s *Storage) CancelFlow(ctx context.Context, owner storeoauth.GrantKey, id ulid.ULID) error {
	return s.store.WithTx(ctx, nil, func(tx *rootstore.Txn) error {
		return storeoauth.NewRepository(tx.Tx).CancelFlow(ctx, owner, id)
	})
}
