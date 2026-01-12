package postgres

import (
	"context"
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/dsn"
	"go.rtnl.ai/endeavor/pkg/store/txn"

	"github.com/lib/pq"
)

// Store implements the store.Store interface for a Postgres backend.
type Store struct {
	readonly bool
	conn     *sql.DB
}

// Tx implements the txn.Txn interface for a Postgres transaction.
type Tx struct {
	tx   *sql.Tx
	ctx  context.Context
	opts *sql.TxOptions
}

func Open(uri *dsn.DSN) (_ *Store, err error) {
	// Check the configuration
	if uri.Scheme != dsn.Postgres {
		return nil, errors.ErrUnknownScheme
	}

	ctx, cancel := context.WithTimeout(context.Background(), initializeTimeout)
	defer cancel()

	s := &Store{readonly: uri.ReadOnly}
	if s.conn, err = sql.Open("postgres", uri.String()); err != nil {
		return nil, errors.Fmt("could not connect to postgres: %w", err)
	}

	// Ping the database to ensure the connection is valid
	if err = s.conn.Ping(); err != nil {
		s.conn.Close()
		return nil, errors.Fmt("could not ping postgres: %w", err)
	}

	// Ensure the database has the latest schema
	if err = s.InitializeSchema(ctx); err != nil {
		s.conn.Close()
		return nil, errors.Fmt("could not initialize schema: %w", err)
	}

	// Initialize dashboard summary refreshed timestamp
	if refreshedDashboardSummary == nil {
		refreshedDashboardSummary = &refreshedTime{}
	}

	return s, nil
}

//===========================================================================
// Store methods
//===========================================================================

func (s *Store) Close() error {
	s.conn.Close()
	s.conn = nil
	return nil
}

func (s *Store) Begin(ctx context.Context, opts *sql.TxOptions) (txn.Txn, error) {
	return s.BeginTx(ctx, opts)
}

func (s *Store) BeginTx(ctx context.Context, opts *sql.TxOptions) (_ *Tx, err error) {
	// Enforce read-only constraint if store is read-only and options are passed in.
	if s.readonly && (opts != nil && !opts.ReadOnly) {
		return nil, errors.ErrReadOnly
	}

	var tx *sql.Tx
	if tx, err = s.conn.BeginTx(ctx, opts); err != nil {
		return nil, err
	}

	return &Tx{tx: tx, ctx: ctx, opts: opts}, nil
}

//===========================================================================
// Tx methods
//===========================================================================

var (
	ReadOpts  = &sql.TxOptions{ReadOnly: true, Isolation: sql.LevelReadCommitted}
	WriteOpts = &sql.TxOptions{ReadOnly: false, Isolation: sql.LevelReadCommitted}
)

func (t *Tx) Commit() error {
	return t.tx.Commit()
}

func (t *Tx) Rollback() error {
	return t.tx.Rollback()
}

func (t *Tx) Query(query string, args ...any) (rows *sql.Rows, err error) {
	return t.tx.Query(query, args...)
}

func (t *Tx) QueryRow(query string, args ...any) *sql.Row {
	return t.tx.QueryRow(query, args...)
}

func (t *Tx) Exec(query string, args ...any) (result sql.Result, err error) {
	return t.tx.Exec(query, args...)
}

// ===========================================================================
// Database Helpers
// ===========================================================================

func dbe(err error) error {
	if err == nil {
		return nil
	}

	if errors.Is(err, sql.ErrNoRows) {
		return errors.ErrNotFound
	}

	var pgErr *pq.Error
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505":
			return errors.ErrAlreadyExists
		case "23503":
			return errors.ErrDBReference
		case "23502":
			return errors.ErrNotNull
		case "23000", "23514":
			return errors.ErrConstraint
		case "23001":
			return errors.ErrDeleteRestricted
		case "25006":
			return errors.ErrReadOnly
		}
	}

	return errors.Fmt("pgx error: %w", err)
}
