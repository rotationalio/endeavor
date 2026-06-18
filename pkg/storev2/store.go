package store

import (
	"context"
	"database/sql"
	"fmt"

	"go.rtnl.ai/endeavor/pkg/storev2/backend/postgres"
	"go.rtnl.ai/endeavor/pkg/storev2/backend/sqlite"
	"go.rtnl.ai/endeavor/pkg/storev2/mock"
	"go.rtnl.ai/tidal/conn"
	"go.rtnl.ai/x/dsn"
)

// Open a store with the given database URL. When using a real database backend (e.g.
// not the mock backend), the database will be initialized with the latest schema and
// pinged to ensure that a connection has been established.
func Open(databaseURL string) (_ *Store, err error) {
	var uri *dsn.DSN
	if uri, err = dsn.Parse(databaseURL); err != nil {
		return nil, fmt.Errorf("cannot open store: %w", err)
	}

	var db Backend
	switch uri.Provider {
	case dsn.Mock:
		if db, err = mock.Open(uri); err != nil {
			return nil, fmt.Errorf("cannot open mock store: %w", err)
		}
	case dsn.SQLite3:
		if db, err = sqlite.Open(uri); err != nil {
			return nil, fmt.Errorf("cannot open sqlite store: %w", err)
		}
	case dsn.Postgres:
		if db, err = postgres.Open(uri); err != nil {
			return nil, fmt.Errorf("cannot open postgres store: %w", err)
		}
	default:
		return nil, fmt.Errorf("unhandled database scheme %q", uri.Provider)
	}

	return &Store{db: db}, nil
}

// Provides the primary business logic for Endeavor relational database storage. Makes
// use of an underlying backend to connect to specific databases. Backends can override
// the store with specific interfaces to provide backend-specific functionality.
// Outside of the store package, users should only use the *store.Store type.
type Store struct {
	db Backend
}

// Provides the primary business logic for Endeavor relational transactions. Where
// possible, it is recommended to use the [Store] methods directly; but in multi-step
// operations where consistency needs to be guaranteed, the [Txn] can be used.
type Txn struct {
	conn.Tx
}

func (e *Store) Close() error {
	return e.db.Close()
}

func (e *Store) Begin(ctx context.Context, opts *sql.TxOptions) (tx *Txn, err error) {
	tx = &Txn{}
	if tx.Tx, err = e.db.BeginTx(ctx, opts); err != nil {
		return nil, err
	}
	return tx, nil
}

func (e *Store) BeginReadOnly(ctx context.Context) (tx *Txn, err error) {
	tx = &Txn{}
	if tx.Tx, err = e.db.BeginReadTx(ctx); err != nil {
		return nil, err
	}
	return tx, nil
}

func (e *Store) WithTx(ctx context.Context, opts *sql.TxOptions, fn func(tx *Txn) error) (err error) {
	var tx *Txn
	if tx, err = e.Begin(ctx, opts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = fn(tx); err != nil {
		return err
	}

	if err = tx.Commit(); err != nil {
		return err
	}
	return nil
}

func (e *Store) WithReadOnly(ctx context.Context, fn func(tx *Txn) error) (err error) {
	var tx *Txn
	if tx, err = e.BeginReadOnly(ctx); err != nil {
		return err
	}
	defer tx.Rollback()
	return fn(tx)
}
