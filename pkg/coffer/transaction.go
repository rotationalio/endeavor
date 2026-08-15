package coffer

import (
	"context"
	"database/sql"
	"fmt"

	"go.rtnl.ai/endeavor/pkg/coffer/credentials"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/crud"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal/conn"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/purser"
)

// transactionSecretStore adapts an existing tidal transaction to
// [CofferSecretStore].
// It deliberately does not have transaction control methods: all operations
// remain part of the caller's transaction. Its CAS method is an interface
// compatibility stub; transaction-bound Coffer operations do not support CAS.
type transactionSecretStore struct {
	tx conn.Tx
}

func (s *transactionSecretStore) CreateCofferSecret(_ context.Context, row *models.CofferSecret) error {
	_, err := crud.CofferSecrets.Create(s.tx, row)
	return err
}

func (s *transactionSecretStore) RetrieveCofferSecret(_ context.Context, namespace string, id ulid.ULID) (*models.CofferSecret, error) {
	return crud.CofferSecrets.Retrieve(s.tx, sql.Named("namespace", namespace), sql.Named("id", id))
}

func (s *transactionSecretStore) UpdateCofferSecret(_ context.Context, row *models.CofferSecret) error {
	return crud.CofferSecrets.Update(s.tx, row)
}

func (s *transactionSecretStore) DeleteCofferSecret(_ context.Context, namespace string, id ulid.ULID) error {
	_, err := crud.CofferSecrets.Delete(s.tx, sql.Named("namespace", namespace), sql.Named("id", id))
	return err
}

func (s *transactionSecretStore) CompareAndSwapCofferSecret(_ context.Context, _ string, _ ulid.ULID, _ []byte, _ []byte, _ []byte) error {
	return errors.ErrNotImplemented
}

type transactionPurserWrapper struct{ *purser.Purser }

func (p *transactionPurserWrapper) Store(ctx context.Context, namespace string, value []byte) (string, error) {
	result, err := p.Purser.Store(ctx, namespace, value)
	return result.ID, err
}

func (p *transactionPurserWrapper) Retrieve(ctx context.Context, namespace, id string) ([]byte, error) {
	return p.Purser.Retrieve(ctx, namespace, id)
}

func (p *transactionPurserWrapper) Update(ctx context.Context, namespace, id string, value []byte) error {
	_, err := p.Purser.Update(ctx, namespace, id, value)
	return err
}

func (p *transactionPurserWrapper) Delete(ctx context.Context, namespace, id string) error {
	return p.Purser.Delete(ctx, namespace, id)
}

func transactionPurser(tx conn.Tx) (credentials.SecretPurser, error) {
	hold, err := NewSecretHold(&transactionSecretStore{tx: tx}, keyIDFromCiphertext)
	if err != nil {
		return nil, err
	}
	mu.RLock()
	kr := defaultKeyring
	mu.RUnlock()
	if kr == nil {
		return nil, fmt.Errorf("coffer is not initialized")
	}
	p, err := purser.New(hold, kr)
	if err != nil {
		return nil, err
	}
	return &transactionPurserWrapper{Purser: p}, nil
}
