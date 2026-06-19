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

func Open(uri *dsn.DSN) (*Store, func(error) error, error) {
	// Stage 1: validate provider configuration.
	if uri.Provider != dsn.SQLite3 {
		return nil, nil, errors.ErrUnknownScheme
	}

	// Stage 2: load embedded migrations.
	var migrate migrations.Migrations
	var err error
	if migrate, err = migrations.Load(migrationsFS); err != nil {
		return nil, nil, errors.Fmt("could not load sqlite schema migrations: %w", err)
	}

	// Stage 3: open and validate base connection.
	// Because we are executing PRAGMAs before the schema is applied, we cannot use [tidal.Open]
	var c *sql.DB
	if c, err = sql.Open(dsn.SQLite3, uri.Path); err != nil {
		return nil, nil, errors.Fmt("could not connect to sqlite: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), initializeTimeout)
	defer cancel()

	// Ping the database to ensure the connection is valid
	if err = c.PingContext(ctx); err != nil {
		_ = c.Close()
		return nil, nil, errors.Fmt("could not ping sqlite: %w", err)
	}

	// Stage 4: execute pre-migration provider configuration.
	// Enable SQLite foreign keys.
	if _, err = c.ExecContext(ctx, "PRAGMA foreign_keys = ON;"); err != nil {
		_ = c.Close()
		return nil, nil, errors.Fmt("could not enable foreign keys: %w", err)
	}

	// Set the busy timeout to 1 minute
	var busyTimeout time.Duration
	if busyTimeout, _ = uri.Options.Duration("busy_timeout"); busyTimeout == 0 {
		busyTimeout = 60 * time.Second
	}
	if _, err = c.ExecContext(ctx, fmt.Sprintf("PRAGMA busy_timeout = %d;", busyTimeout.Milliseconds())); err != nil {
		_ = c.Close()
		return nil, nil, errors.Fmt("could not set busy timeout: %w", err)
	}

	// Ensure the database is writable
	if _, err = c.ExecContext(ctx, "PRAGMA query_only = OFF;"); err != nil {
		_ = c.Close()
		return nil, nil, errors.Fmt("could not ensure database is writable: %w", err)
	}

	// Set locking mode to exclusive for the duration of the migration
	if _, err = c.ExecContext(ctx, "PRAGMA locking_mode = EXCLUSIVE;"); err != nil {
		_ = c.Close()
		return nil, nil, errors.Fmt("could not set locking mode to exclusive: %w", err)
	}

	// Stage 5: apply schema migrations.
	db := tidal.Wrap(c, uri)
	if err = migrate.Apply(ctx, db, pkg.Version(true)); err != nil {
		c.Close()
		return nil, nil, errors.Fmt("could not apply sqlite schema migrations: %w", err)
	}

	// Stage 6: execute post-migration provider configuration.
	// Reset locking mode to normal
	if _, err = c.ExecContext(ctx, "PRAGMA locking_mode = NORMAL;"); err != nil {
		_ = c.Close()
		return nil, nil, errors.Fmt("could not reset locking mode to normal: %w", err)
	}

	// Allow concurrent readers
	if _, err = c.ExecContext(ctx, "PRAGMA journal_mode = WAL;"); err != nil {
		_ = c.Close()
		return nil, nil, errors.Fmt("could not allow concurrent readers: %w", err)
	}

	// If in read-only mode disable queries
	if uri.Options.ReadOnly() {
		if _, err = c.ExecContext(ctx, "PRAGMA query_only = ON;"); err != nil {
			_ = c.Close()
			return nil, nil, errors.Fmt("could not enable query-only mode: %w", err)
		}
	}

	// Stage 7: return the wrapped db and error mapper.
	return &Store{DB: db}, dbe, nil
}

// Store wraps the raw DB connection to intercept transaction creation.
type Store struct {
	*conn.DB
}

// BeginTx intercepts transaction creation to return the custom tx wrapper.
func (s *Store) BeginTx(ctx context.Context, opts *sql.TxOptions) (conn.Tx, error) {
	rawTx, err := s.DB.BeginTx(ctx, opts)
	if err != nil {
		return nil, err
	}
	return &tx{Tx: rawTx}, nil
}

// BeginReadTx intercepts read-only transaction creation to return the custom tx wrapper.
func (s *Store) BeginReadTx(ctx context.Context) (conn.Tx, error) {
	rawTx, err := s.DB.BeginReadTx(ctx)
	if err != nil {
		return nil, err
	}
	return &tx{Tx: rawTx}, nil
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
