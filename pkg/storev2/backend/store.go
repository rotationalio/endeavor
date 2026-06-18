package backend

import (
	"context"
	"database/sql"

	"go.rtnl.ai/tidal/conn"
)

// ErrMapper maps backend errors to Endeavor domain errors.
type ErrMapper func(error) error

// Store wraps a tidal connection and applies a provider error mapper.
type Store struct {
	*conn.DB
	mapErr ErrMapper
}

// New returns a Store that maps connection and transaction errors.
func New(db *conn.DB, mapErr ErrMapper) *Store {
	if mapErr == nil {
		mapErr = func(err error) error { return err } // identity function
	}

	return &Store{
		DB:     db,
		mapErr: mapErr,
	}
}

// Close closes the database connection pool.
func (s *Store) Close() error {
	return s.mapErr(s.DB.Close())
}

// BeginTx starts a transaction and wraps it with provider error mapping.
func (s *Store) BeginTx(ctx context.Context, opts *sql.TxOptions) (_ conn.Tx, err error) {
	var tx conn.Tx
	if tx, err = s.DB.BeginTx(ctx, opts); err != nil {
		return nil, s.mapErr(err)
	}
	return newTx(tx, s.mapErr), nil
}

// BeginReadTx starts a read-only transaction with provider error mapping.
func (s *Store) BeginReadTx(ctx context.Context) (_ conn.Tx, err error) {
	var tx conn.Tx
	if tx, err = s.DB.BeginReadTx(ctx); err != nil {
		return nil, s.mapErr(err)
	}
	return newTx(tx, s.mapErr), nil
}

// WithTx runs fn in a transaction and commits on success.
func (s *Store) WithTx(ctx context.Context, opts *sql.TxOptions, fn func(conn.Tx) error) (err error) {
	var tx conn.Tx
	if tx, err = s.BeginTx(ctx, opts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}

// WithReadTx runs fn in a read-only transaction.
func (s *Store) WithReadTx(ctx context.Context, fn func(conn.Tx) error) (err error) {
	var tx conn.Tx
	if tx, err = s.BeginReadTx(ctx); err != nil {
		return err
	}
	defer tx.Rollback()
	return fn(tx)
}
