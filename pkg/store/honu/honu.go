//go:build honu

package honu

import (
	"context"
	"database/sql"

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

	// Create the Honu client
	s := &Store{}
	if s.db, err = api.New(uri.Host); err != nil {
		return nil, err
	}

	return s, nil
}

func (s *Store) Begin(ctx context.Context, opts *sql.TxOptions) (txn.Txn, error) {
	return s.BeginTx(ctx, opts)
}

func (s *Store) BeginTx(ctx context.Context, opts *sql.TxOptions) (tx *Tx, err error) {
	// TODO: Implement Honu transactions
	return &Tx{
		tx:   nil,
		opts: opts,
	}, nil
}

func (s *Store) Close() error {
	return nil
}

// Transaction implements the store.Tx interface using a Honu client.
type Tx struct {
	tx   *store.Tx
	opts *sql.TxOptions
}

func (t *Tx) Commit() error {
	return nil
}

func (t *Tx) Rollback() error {
	return nil
}

func (t *Tx) Close() error {
	t.tx = nil
	return nil
}
