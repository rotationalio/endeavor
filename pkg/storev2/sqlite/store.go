package sqlite

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"time"

	"go.rtnl.ai/endeavor/pkg"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/conn"
	"go.rtnl.ai/tidal/migrations"
	"go.rtnl.ai/x/dsn"

	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

// LoadMigrations loads embedded SQLite schema migrations.
func LoadMigrations() (migrations.Migrations, error) {
	return migrations.Load(migrationsFS)
}

const initializeTimeout = 36 * time.Second

func Open(uri *dsn.DSN) (_ *Store, err error) {
	// Check the configuration
	if uri.Provider != dsn.SQLite3 {
		return nil, errors.ErrUnknownScheme
	}

	// Load the schema migrations
	var migrate migrations.Migrations
	if migrate, err = migrations.Load(migrationsFS); err != nil {
		return nil, errors.Fmt("could not load sqlite schema migrations: %w", err)
	}

	// Because we are executing PRAGMAs before the schema is applied, we cannot use [tidal.Open]
	var conn *sql.DB
	if conn, err = sql.Open(dsn.SQLite3, uri.Path); err != nil {
		return nil, errors.Fmt("could not connect to sqlite: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), initializeTimeout)
	defer cancel()

	// Ping the database to ensure the connection is valid
	if err = conn.PingContext(ctx); err != nil {
		_ = conn.Close()
		return nil, errors.Fmt("could not ping sqlite: %w", err)
	}

	// Execute pre-migration PRAGMAs
	// Enable SQLite foreign keys.
	if _, err = conn.ExecContext(ctx, "PRAGMA foreign_keys = ON;"); err != nil {
		_ = conn.Close()
		return nil, errors.Fmt("could not enable foreign keys: %w", err)
	}

	// Set the busy timeout to 1 minute
	var busyTimeout time.Duration
	if busyTimeout, _ = uri.Options.Duration("busy_timeout"); busyTimeout == 0 {
		busyTimeout = 60 * time.Second
	}
	if _, err = conn.ExecContext(ctx, fmt.Sprintf("PRAGMA busy_timeout = %d;", busyTimeout.Milliseconds())); err != nil {
		_ = conn.Close()
		return nil, errors.Fmt("could not set busy timeout: %w", err)
	}

	// Ensure the database is writable
	if _, err = conn.ExecContext(ctx, "PRAGMA query_only = OFF;"); err != nil {
		_ = conn.Close()
		return nil, errors.Fmt("could not ensure database is writable: %w", err)
	}

	// Set locking mode to exclusive for the duration of the migration
	if _, err = conn.ExecContext(ctx, "PRAGMA locking_mode = EXCLUSIVE;"); err != nil {
		_ = conn.Close()
		return nil, errors.Fmt("could not set locking mode to exclusive: %w", err)
	}

	// Ensure the database has the latest schema
	db := tidal.Wrap(conn, uri)
	if err = migrate.Apply(ctx, db, pkg.Version(true)); err != nil {
		conn.Close()
		return nil, errors.Fmt("could not apply sqlite schema migrations: %w", err)
	}

	// Reset locking mode to normal
	if _, err = conn.ExecContext(ctx, "PRAGMA locking_mode = NORMAL;"); err != nil {
		_ = conn.Close()
		return nil, errors.Fmt("could not reset locking mode to normal: %w", err)
	}

	// Allow concurrent readers
	if _, err = conn.ExecContext(ctx, "PRAGMA journal_mode = WAL;"); err != nil {
		_ = conn.Close()
		return nil, errors.Fmt("could not allow concurrent readers: %w", err)
	}

	// If in read-only mode disable queries
	if uri.Options.ReadOnly() {
		if _, err = conn.ExecContext(ctx, "PRAGMA query_only = ON;"); err != nil {
			_ = conn.Close()
			return nil, errors.Fmt("could not enable query-only mode: %w", err)
		}
	}

	return &Store{DB: db}, nil
}

type Store struct {
	*conn.DB
}

func (s *Store) Close() error {
	return s.DB.Close()
}

// Uses the sqlite Tx type to return custom errors.
func (s *Store) Begin(ctx context.Context, opts *sql.TxOptions) (_ conn.Tx, err error) {
	var tx conn.Tx
	if tx, err = s.DB.BeginTx(ctx, opts); err != nil {
		return nil, dbe(err)
	}
	return &Tx{Txn: tx.(*conn.Txn)}, nil
}

// Uses the sqlite Tx type to return custom errors.
func (s *Store) BeginReadOnly(ctx context.Context) (_ conn.Tx, err error) {
	var tx conn.Tx
	if tx, err = s.DB.BeginReadTx(ctx); err != nil {
		return nil, dbe(err)
	}
	return &Tx{Txn: tx.(*conn.Txn)}, nil
}

// Uses the sqlite Tx type to return custom errors.
func (s *Store) WithTx(ctx context.Context, opts *sql.TxOptions, fn func(tx conn.Tx) error) (err error) {
	var tx conn.Tx
	if tx, err = s.Begin(ctx, opts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}

// Uses the sqlite Tx type to return custom errors.
func (s *Store) WithReadOnly(ctx context.Context, fn func(tx conn.Tx) error) (err error) {
	var tx conn.Tx
	if tx, err = s.BeginReadOnly(ctx); err != nil {
		return err
	}
	defer tx.Rollback()
	return fn(tx)
}

// Convert a database error to an Endeavor error if possible.
// TODO: it would be nice if this was in Tidal to make conversion more consistent.
func dbe(err error) error {
	if err == nil {
		return nil
	}

	if errors.Is(err, sql.ErrNoRows) {
		return errors.ErrNotFound
	}

	var sqliteErr sqlite.Error
	if errors.As(err, &sqliteErr) {
		switch sqliteErr.Code() {
		case sqlite3.SQLITE_READONLY:
			return errors.ErrReadOnly
		case sqlite3.SQLITE_CONSTRAINT:
			return errors.ErrConstraint
		case sqlite3.SQLITE_CONSTRAINT_UNIQUE:
			return errors.ErrAlreadyExists
		}
	}

	return errors.Fmt("sqlite3 error: %w", err)
}
