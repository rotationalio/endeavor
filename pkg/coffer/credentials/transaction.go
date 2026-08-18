package credentials

import (
	"context"
	"encoding/json"
	"fmt"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/tidal/conn"
	"go.rtnl.ai/ulid"
)

var transactionPurserGetFn func(conn.Tx) (SecretPurser, error)

// SecretPurser is the transaction-bound subset of a Coffer purser. It supports
// CRUD operations only; transaction-bound compare-and-swap is not supported.
type SecretPurser interface {
	Store(context.Context, string, []byte) (string, error)
	Retrieve(context.Context, string, string) ([]byte, error)
	Update(context.Context, string, string, []byte) error
	Delete(context.Context, string, string) error
}

// SetTransactionPurser registers a factory for transaction-bound secret stores.
func SetTransactionPurser(fn func(conn.Tx) (SecretPurser, error)) {
	transactionPurserGetFn = fn
}

// Transaction provides Coffer credential operations on an existing database
// transaction. Construct it with [NewTransaction] after coffer.Init has
// registered the transaction Purser factory. The purser is created once and
// reused for its lifetime. This API does not support compare-and-swap.
type Transaction struct {
	p SecretPurser
}

// NewTransaction constructs a transaction-bound credential store.
func NewTransaction(tx conn.Tx) (*Transaction, error) {
	if transactionPurserGetFn == nil {
		return nil, fmt.Errorf("coffer transaction purser is not initialized")
	}
	p, err := transactionPurserGetFn(tx)
	if err != nil {
		return nil, err
	}
	return &Transaction{p: p}, nil
}

// Store encrypts and stores structured credentials in the transaction.
func (t *Transaction) Store(ctx context.Context, namespace string, creds *Credentials) (ulid.ULID, error) {
	if creds == nil {
		return ulid.Zero, fmt.Errorf("credentials are required")
	}
	data, err := json.Marshal(creds)
	if err != nil {
		return ulid.Zero, err
	}
	id, err := t.p.Store(ctx, namespace, data)
	if err != nil {
		return ulid.Zero, err
	}
	return ulid.Parse(id)
}

// Load retrieves and decrypts structured credentials from the transaction.
func (t *Transaction) Load(ctx context.Context, namespace string, id ulid.ULID) (*Credentials, error) {
	data, err := t.p.Retrieve(ctx, namespace, id.String())
	if err != nil {
		return nil, err
	}
	creds := &Credentials{}
	if err = json.Unmarshal(data, creds); err != nil {
		return nil, err
	}
	return creds, nil
}

// StoreOpaque encrypts and stores an opaque value in the transaction.
func (t *Transaction) StoreOpaque(ctx context.Context, namespace, value string) (ulid.ULID, error) {
	if value == "" {
		return ulid.Zero, fmt.Errorf("opaque secret value is required")
	}
	id, err := t.p.Store(ctx, namespace, []byte(value))
	if err != nil {
		return ulid.Zero, err
	}
	return ulid.Parse(id)
}

// LoadOpaque retrieves and decrypts an opaque value from the transaction.
func (t *Transaction) LoadOpaque(ctx context.Context, namespace string, id ulid.ULID) (string, error) {
	data, err := t.p.Retrieve(ctx, namespace, id.String())
	if err != nil {
		return "", err
	}
	if len(data) == 0 {
		return "", fmt.Errorf("opaque secret value is empty")
	}
	return string(data), nil
}

// DeleteUnlessFK deletes a secret, ignoring foreign-key restriction errors.
func (t *Transaction) DeleteUnlessFK(ctx context.Context, namespace string, id ulid.ULID) error {
	if err := t.p.Delete(ctx, namespace, id.String()); err != nil {
		if errors.Is(err, errors.ErrDeleteRestricted) ||
			errors.Is(err, errors.TidalErrDeleteRestricted) ||
			errors.Is(err, errors.ErrConstraint) {
			return nil
		}
		return err
	}
	return nil
}
