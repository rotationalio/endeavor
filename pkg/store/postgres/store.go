package postgres

import (
	"context"
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/dsn"
	"go.rtnl.ai/endeavor/pkg/store/txn"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ReadOpts = pgx.TxOptions{
		AccessMode:     pgx.ReadOnly,
		IsoLevel:       pgx.ReadCommitted,
		DeferrableMode: pgx.NotDeferrable,
	}

	WriteOpts = pgx.TxOptions{
		AccessMode:     pgx.ReadWrite,
		IsoLevel:       pgx.ReadCommitted,
		DeferrableMode: pgx.NotDeferrable,
	}
)

// Store implements the store.Store interface for a Postgres backend.
type Store struct {
	readonly bool
	conn     *pgxpool.Pool
}

// Tx implements the txn.Txn interface for a Postgres transaction.
type Tx struct {
	tx   pgx.Tx
	ctx  context.Context
	opts pgx.TxOptions
}

func Open(uri *dsn.DSN) (_ *Store, err error) {
	// Check the configuration
	if uri.Scheme != dsn.Postgres {
		return nil, errors.ErrUnknownScheme
	}

	if _, err = pgx.ParseConfig(uri.String()); err != nil {
		return nil, errors.Fmt("could not parse postgres dsn: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), initializeTimeout)
	defer cancel()

	s := &Store{readonly: uri.ReadOnly}
	if s.conn, err = pgxpool.New(context.Background(), uri.String()); err != nil {
		return nil, errors.Fmt("could not connect to postgres: %w", err)
	}

	// Ping the database to ensure the connection is valid
	if err = s.conn.Ping(ctx); err != nil {
		s.conn.Close()
		return nil, errors.Fmt("could not ping postgres: %w", err)
	}

	// Ensure the database has the latest schema
	if err = s.InitializeSchema(ctx); err != nil {
		s.conn.Close()
		return nil, errors.Fmt("could not initialize schema: %w", err)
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
	// Enforce read-only constraint if store is read-only and options are passed in.
	if s.readonly && (opts != nil && !opts.ReadOnly) {
		return nil, errors.ErrReadOnly
	}

	// Create default transaction options
	pxo := pgx.TxOptions{
		IsoLevel:       pgx.ReadCommitted,
		DeferrableMode: pgx.NotDeferrable,
	}

	if s.readonly {
		pxo.AccessMode = pgx.ReadOnly
	} else {
		pxo.AccessMode = pgx.ReadWrite
	}

	if opts != nil {
		if opts.ReadOnly {
			pxo.AccessMode = pgx.ReadOnly
		}

		switch opts.Isolation {
		case sql.LevelDefault, sql.LevelReadCommitted:
			// Use the default isolation level of ReadCommitted
		case sql.LevelReadUncommitted:
			pxo.IsoLevel = pgx.ReadUncommitted
		case sql.LevelRepeatableRead:
			pxo.IsoLevel = pgx.RepeatableRead
		case sql.LevelSerializable:
			pxo.IsoLevel = pgx.Serializable
		default:
			return nil, errors.Fmt("unknown isolation level: %d", opts.Isolation)
		}
	}

	return s.BeginTx(ctx, pxo)
}

func (s *Store) BeginTx(ctx context.Context, opts pgx.TxOptions) (_ *Tx, err error) {
	if s.readonly && opts.AccessMode == pgx.ReadWrite {
		return nil, errors.ErrReadOnly
	}

	var tx pgx.Tx
	if tx, err = s.conn.BeginTx(ctx, opts); err != nil {
		return nil, err
	}

	return &Tx{tx: tx, ctx: ctx, opts: opts}, nil
}

//===========================================================================
// Tx methods
//===========================================================================

func (t *Tx) Commit() error {
	return t.tx.Commit(t.ctx)
}

func (t *Tx) Rollback() error {
	return t.tx.Rollback(t.ctx)
}

func (t *Tx) Query(query string, args ...any) (rows pgx.Rows, err error) {
	return t.tx.Query(t.ctx, query, args...)
}

func (t *Tx) QueryRow(query string, args ...any) pgx.Row {
	return t.tx.QueryRow(t.ctx, query, args...)
}

func (t *Tx) Exec(query string, args ...any) (result pgconn.CommandTag, err error) {
	return t.tx.Exec(t.ctx, query, args...)
}

// ===========================================================================
// Database Helpers
// ===========================================================================

func dbe(err error) error {
	if err == nil {
		return nil
	}

	if errors.Is(err, pgx.ErrNoRows) {
		return errors.ErrNotFound
	}

	var pgErr *pgconn.PgError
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
