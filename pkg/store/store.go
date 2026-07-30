// Package store provides the relational database storage layer for Endeavor.
//
// It provides two primary ways to interact with the database: the [Store] and the [Txn].
//
// The [Store] provides easy-to-use methods that automatically manage transaction
// lifecycles. For single operations, use the Store directly:
//
//	err := s.CreateProvider(ctx, provider)
//
// For multi-step operations that require atomicity, use [Store.WithTx] or
// [Store.WithReadOnly] to obtain a [Txn]. The [Txn] provides the same methods as the
// Store, but executes them within a single database transaction:
//
//	err := s.WithTx(ctx, nil, func(tx *store.Txn) error {
//		if _, err := tx.CreateProvider(provider); err != nil {
//			return err
//		}
//		model.ProviderID = provider.ID
//		_, err := tx.CreateModel(model)
//		return err
//	})
//
// You can also use [Store.Begin] or [Store.BeginReadOnly] to obtain a [Txn]
// that you can use anywhere, but you must manually manage the transaction
// lifecycle (rollback, commit, and closing row sets).
//
//	tx, err := s.Begin(ctx, nil)
//	if err != nil {
//		return err
//	}
//	defer tx.Rollback()
//
//	_, err = tx.Exec("INSERT INTO users (name) VALUES (?)", "John")
//	if err != nil {
//		return err
//	}
//	if err = tx.Commit(); err != nil {
//		return err
//	}
//
//	tx, err := s.BeginReadOnly(ctx)
//	if err != nil {
//		return err
//	}
//	defer tx.Rollback()
//
//	rows, err := tx.Query("SELECT * FROM users")
//	if err != nil {
//		return err
//	}
//	defer rows.Close()
//
//	for rows.Next() {
//		var user *models.User
//		if err = user.Scan(rows); err != nil {
//			return err
//		}
//		fmt.Println(user.Name)
//	}
//
//	if err = rows.Err(); err != nil {
//		return err
//	}
//
// For testing purposes, you can use [OpenMock] to open a mock store and provide
// the [Store] and backend [mock.Store] interfaces together, so that the user can
// use the store to interact with the database and use the backend mock store to
// set hooks and assert on the database interactions.
//
//	store, backend, err := store.OpenMock("mock:///")
package store

import (
	"context"
	"database/sql"
	"fmt"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/mock"
	"go.rtnl.ai/endeavor/pkg/store/postgres"
	"go.rtnl.ai/endeavor/pkg/store/sqlite"
	"go.rtnl.ai/tidal/conn"
	"go.rtnl.ai/x/dsn"
)

// Asserts that the mock, postgres, and sqlite stores implement the Backend
// interface.
var (
	_ Backend = (*mock.Store)(nil)
	_ Backend = (*postgres.Store)(nil)
	_ Backend = (*sqlite.Store)(nil)
)

//===========================================================================
// Open
//===========================================================================

// Open a store with the given database URL. When using a real database backend (e.g.
// not the mock backend), the database will be initialized with the latest schema and
// pinged to ensure that a connection has been established.
func Open(databaseURL string) (s *Store, err error) {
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
		return &Store{db: db}, nil // Do not run initialization on a mock store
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

	s = &Store{db: db}

	if err = s.Initialize(); err != nil {
		db.Close()
		return nil, fmt.Errorf("cannot initialize store: %w", err)
	}

	return s, nil
}

// OpenMock opens a mock store and provides the [Store] and backend [mock.Store]
// interfaces together, so that the user can use the store to interact with the
// database and use the backend mock store to set hooks and assert on the
// database interactions.
func OpenMock(databaseURL string) (store *Store, backend *mock.Store, err error) {
	var uri *dsn.DSN
	if uri, err = dsn.Parse(databaseURL); err != nil {
		return nil, nil, fmt.Errorf("cannot open mock store: %w", err)
	}
	if uri.Provider != dsn.Mock {
		return nil, nil, fmt.Errorf("cannot open mock store: %w", errors.ErrUnknownScheme)
	}
	if backend, err = mock.Open(uri); err != nil {
		return nil, nil, fmt.Errorf("cannot open mock store: %w", err)
	}

	return &Store{db: backend}, backend, nil
}

//===========================================================================
// Store
//===========================================================================

// Provides the primary business logic for Endeavor relational database storage.
// Makes use of an underlying backend to connect to specific databases. Backends
// can override the store with specific interfaces to provide backend-specific
// functionality. Outside of the store package, users should call the [Open]
// function to obtain a [Store] instance. In multi-step operations where
// consistency needs to be guaranteed, the [Txn] can be used inside of a
// [Store.WithTx] or [Store.WithReadOnly] call, or by creating a transaction
// manually with [Store.Begin] or [Store.BeginReadOnly] and handling the
// transaction lifecycle manually.
type Store struct {
	db Backend
}

// Runs any special initialization steps that are required after opening the
// store.
//
// NOTE: Anything added here should be idempotent and should not take too much
// time, as it will be run each time that the store is opened and will affect
// server startup times.
func (e *Store) Initialize() (err error) {
	// Ensure we always have one environment in the store.
	if err = e.EnsureEnvironment(); err != nil {
		return err
	}

	return nil
}

func (e *Store) Close() error {
	return e.db.Close()
}

// SQLDB returns the underlying database pool when the backend supports it.
func (e *Store) SQLDB() (*sql.DB, error) {
	if b, ok := e.db.(interface{ SQLDB() *sql.DB }); ok {
		if db := b.SQLDB(); db != nil {
			return db, nil
		}
	}
	return nil, errors.ErrNotImplemented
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

// Runs the function in a transaction. If the backend has a WithTx method, use it.
// Otherwise, create a transaction manually and use the [Txn] type.
func (e *Store) WithTx(ctx context.Context, opts *sql.TxOptions, fn func(tx *Txn) error) (err error) {
	if b, ok := e.db.(withTxBackend); ok {
		return b.WithTx(ctx, opts, func(tx conn.Tx) error {
			return fn(&Txn{Tx: tx})
		})
	}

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

// Runs the function in a read-only transaction. If the backend has a WithReadTx
// method, use it. Otherwise, create a read-only transaction manually and use the
// [Txn] type.
func (e *Store) WithReadOnly(ctx context.Context, fn func(tx *Txn) error) (err error) {
	if b, ok := e.db.(withReadTxBackend); ok {
		return b.WithReadTx(ctx, func(tx conn.Tx) error {
			return fn(&Txn{Tx: tx})
		})
	}

	var tx *Txn
	if tx, err = e.BeginReadOnly(ctx); err != nil {
		return err
	}
	defer tx.Rollback()
	return fn(tx)
}

//===========================================================================
// Txn
//===========================================================================

// Provides the primary business logic for Endeavor relational transactions. Where
// possible, it is recommended to use the [Store] methods directly; but in multi-step
// operations where consistency needs to be guaranteed, the [Txn] can be used inside
// of a [Store.WithTx] or [Store.WithReadOnly] call, or by creating a transaction
// manually with [Store.Begin] or [Store.BeginReadOnly] and handling the transaction
// lifecycle manually.
type Txn struct {
	conn.Tx
}
