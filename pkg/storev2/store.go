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
package store

import (
	"context"
	"database/sql"
	"fmt"

	"go.rtnl.ai/endeavor/pkg/storev2/mock"
	"go.rtnl.ai/endeavor/pkg/storev2/postgres"
	"go.rtnl.ai/endeavor/pkg/storev2/sqlite"
	"go.rtnl.ai/tidal/conn"
	"go.rtnl.ai/x/dsn"
)

//===========================================================================
// Open
//===========================================================================

// Open a store with the given database URL. When using a real database backend (e.g.
// not the mock backend), the database will be initialized with the latest schema and
// pinged to ensure that a connection has been established.
func Open(databaseURL string) (_ *Store, err error) {
	var uri *dsn.DSN
	if uri, err = dsn.Parse(databaseURL); err != nil {
		return nil, fmt.Errorf("cannot open store: %w", err)
	}

	var (
		db     Backend
		mapErr ErrMapper
	)

	switch uri.Provider {
	case dsn.Mock:
		if db, mapErr, err = mock.Open(uri); err != nil {
			return nil, fmt.Errorf("cannot open mock store: %w", err)
		}
	case dsn.SQLite3:
		if db, mapErr, err = sqlite.Open(uri); err != nil {
			return nil, fmt.Errorf("cannot open sqlite store: %w", err)
		}
	case dsn.Postgres:
		if db, mapErr, err = postgres.Open(uri); err != nil {
			return nil, fmt.Errorf("cannot open postgres store: %w", err)
		}
	default:
		return nil, fmt.Errorf("unhandled database scheme %q", uri.Provider)
	}

	if mapErr == nil {
		mapErr = func(err error) error { return err } // identity function
	}

	return &Store{db: db, mapErr: mapErr}, nil
}

//===========================================================================
// Store
//===========================================================================

// Provides the primary business logic for Endeavor relational database storage. Makes
// use of an underlying backend to connect to specific databases. Backends can override
// the store with specific interfaces to provide backend-specific functionality.
// Outside of the store package, users should only use the *store.Store type.
type Store struct {
	db     Backend
	mapErr ErrMapper
}

func (e *Store) Close() error {
	return e.mapErr(e.db.Close())
}

func (e *Store) Begin(ctx context.Context, opts *sql.TxOptions) (tx *Txn, err error) {
	tx = &Txn{mapErr: e.mapErr}
	if tx.Tx, err = e.db.BeginTx(ctx, opts); err != nil {
		return nil, e.mapErr(err)
	}
	return tx, nil
}

func (e *Store) BeginReadOnly(ctx context.Context) (tx *Txn, err error) {
	tx = &Txn{mapErr: e.mapErr}
	if tx.Tx, err = e.db.BeginReadTx(ctx); err != nil {
		return nil, e.mapErr(err)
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

//===========================================================================
// Txn
//===========================================================================

// Provides the primary business logic for Endeavor relational transactions. Where
// possible, it is recommended to use the [Store] methods directly; but in multi-step
// operations where consistency needs to be guaranteed, the [Txn] can be used.
type Txn struct {
	conn.Tx
	mapErr ErrMapper
}

// Commit commits the transaction.
func (t *Txn) Commit() error {
	return t.mapErr(t.Tx.Commit())
}

// Rollback rolls back the transaction.
func (t *Txn) Rollback() error {
	return t.mapErr(t.Tx.Rollback())
}

// Query executes a query and returns mapped errors.
func (t *Txn) Query(query string, args ...sql.NamedArg) (rows *sql.Rows, err error) {
	rows, err = t.Tx.Query(query, args...)
	return rows, t.mapErr(err)
}

// Exec executes a statement and returns mapped errors.
func (t *Txn) Exec(query string, args ...sql.NamedArg) (result sql.Result, err error) {
	result, err = t.Tx.Exec(query, args...)
	return result, t.mapErr(err)
}
