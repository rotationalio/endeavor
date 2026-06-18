package postgres

import (
	"context"
	"database/sql"
	"embed"
	"time"

	"go.rtnl.ai/endeavor/pkg"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/conn"
	"go.rtnl.ai/tidal/migrations"
	"go.rtnl.ai/x/dsn"

	"github.com/jackc/pgx/v5/pgconn"
	_ "github.com/jackc/pgx/v5/stdlib"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

// LoadMigrations loads embedded Postgres schema migrations.
func LoadMigrations() (migrations.Migrations, error) {
	return migrations.Load(migrationsFS)
}

var defaultOptions = map[string]string{
	"sslmode":                   "prefer",
	"connect_timeout":           "60",
	"fallback_application_name": "endeavor",
}

const initializeTimeout = 90 * time.Second

func Open(uri *dsn.DSN) (_ *Store, err error) {
	// Check the configuration
	if uri.Provider != dsn.Postgres {
		return nil, errors.ErrUnknownScheme
	}

	// Load the schema migrations
	var migrate migrations.Migrations
	if migrate, err = migrations.Load(migrationsFS); err != nil {
		return nil, errors.Fmt("could not load postgres schema migrations: %w", err)
	}

	// [tidal.Open] performs much of the same functionality as below, but we're specifying
	// it explicitly so that we have more control over the Endeavor postgres connection.
	var (
		connStr string
		opts    *dsn.PostgresOptions
	)
	if connStr, opts, err = dsn.PGConnectionOptions(uri, defaultOptions); err != nil {
		return nil, err
	}

	var conn *sql.DB
	if conn, err = sql.Open("pgx", connStr); err != nil {
		return nil, errors.Fmt("could not connect to postgres: %w", err)
	}

	// Apply any options to the connection string.
	conn.SetMaxIdleConns(opts.MaxIdleConns)
	conn.SetMaxOpenConns(opts.MaxOpenConns)
	conn.SetConnMaxLifetime(opts.ConnMaxLifetime)
	conn.SetConnMaxIdleTime(opts.ConnMaxIdleTime)

	ctx, cancel := context.WithTimeout(context.Background(), initializeTimeout)
	defer cancel()

	// Ping the database to ensure the connection is valid
	if err = conn.PingContext(ctx); err != nil {
		conn.Close()
		return nil, errors.Fmt("could not ping postgres: %w", err)
	}

	// Ensure the database has the latest schema
	db := tidal.Wrap(conn, uri)
	if err = migrate.Apply(ctx, db, pkg.Version(true)); err != nil {
		conn.Close()
		return nil, errors.Fmt("could not apply postgres schema migrations: %w", err)
	}

	return &Store{DB: db}, nil
}

type Store struct {
	*conn.DB
}

func (s *Store) Close() error {
	err := s.DB.Close()
	return dbe(err)
}

// Uses the postgres Tx type to return custom errors.
func (s *Store) Begin(ctx context.Context, opts *sql.TxOptions) (_ conn.Tx, err error) {
	var tx conn.Tx
	if tx, err = s.DB.BeginTx(ctx, opts); err != nil {
		return nil, dbe(err)
	}
	return &Tx{Txn: tx.(*conn.Txn)}, nil
}

// Uses the postgres Tx type to return custom errors.
func (s *Store) BeginReadOnly(ctx context.Context) (_ conn.Tx, err error) {
	var tx conn.Tx
	if tx, err = s.DB.BeginReadTx(ctx); err != nil {
		return nil, dbe(err)
	}
	return &Tx{Txn: tx.(*conn.Txn)}, nil
}

// Uses the postgres Tx type to return custom errors.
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

// Uses the postgres Tx type to return custom errors.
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

	return errors.Fmt("postgres error: %w", err)
}
