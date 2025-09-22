package honu

import (
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/dsn"
	"go.rtnl.ai/endeavor/pkg/store/txn"
	"go.rtnl.ai/honu/pkg/api/v1"
	"go.rtnl.ai/honu/pkg/store"
)

// Store implements the store.Store interface using a Honu client.
type Store struct {
	db api.Client
}

func Open(uri *dsn.DSN) (_ *Store, err error) {
	// Ensure that only honu scheme is used.
	if uri.Scheme != dsn.Honu {
		return nil, errors.ErrUnknownScheme
	}

	if uri.Path == "" {
		return nil, errors.ErrPathRequired
	}

	// Create the Honu client
	s := &Store{}
	if s.db, err = api.New(uri.Host); err != nil {
		return nil, err
	}

	return s, nil
}

func (s *Store) Begin(writeable bool) (txn.Txn, error) {
	return s.BeginTx(writeable)
}

func (s *Store) BeginTx(writeable bool) (tx *Transaction, err error) {
	// TODO: Implement Honu transactions
	return &Transaction{
		tx:        nil,
		writeable: writeable,
	}, nil
}

func (s *Store) Close() error {
	return nil
}

// Transaction implements the store.Tx interface using a Honu client.
type Transaction struct {
	tx        *store.Tx
	writeable bool
}

func (t *Transaction) Commit() error {
	return nil
}

func (t *Transaction) Rollback() error {
	return nil
}

func (t *Transaction) Close() error {
	t.tx = nil
	return nil
}
