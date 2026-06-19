package postgres

import (
	"context"
	"database/sql"
	"embed"
	"time"

	"go.rtnl.ai/endeavor/pkg"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/tidal/conn"
	"go.rtnl.ai/tidal/migrations"
	"go.rtnl.ai/x/dsn"

	"github.com/jackc/pgx/v5/pgconn"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

// LoadMigrations loads embedded Postgres schema migrations.
func LoadMigrations() (migrations.Migrations, error) {
	return migrations.Load(migrationsFS)
}

var endeavorOptions = map[string]string{
	"sslmode":          "prefer",
	"connect_timeout":  "60",
	"application_name": "endeavor",
}

const initializeTimeout = 90 * time.Second

func Open(uri *dsn.DSN) (*Store, func(error) error, error) {
	// Stage 1: validate provider configuration.
	if uri.Provider != dsn.Postgres {
		return nil, nil, errors.ErrUnknownScheme
	}

	// Stage 2: load embedded migrations.
	var migrate migrations.Migrations
	var err error
	if migrate, err = migrations.Load(migrationsFS); err != nil {
		return nil, nil, errors.Fmt("could not load postgres schema migrations: %w", err)
	}

	// Stage 3: prepare connection options.
	connectURI := uri.Clone()
	if connectURI.Options == nil {
		connectURI.Options = dsn.Options{}
	}
	for key, val := range endeavorOptions {
		if _, ok := connectURI.Options[key]; !ok {
			connectURI.Options[key] = val
		}
	}

	// Stage 4: open and initialize database connection.
	ctx, cancel := context.WithTimeout(context.Background(), initializeTimeout)
	defer cancel()
	db, err := conn.Open(ctx, connectURI)
	if err != nil {
		return nil, nil, errors.Fmt("could not connect to postgres: %w", err)
	}

	// Stage 5: apply schema migrations.
	if err = migrate.Apply(ctx, db, pkg.Version(true)); err != nil {
		db.Close()
		return nil, nil, errors.Fmt("could not apply postgres schema migrations: %w", err)
	}

	// Stage 6: execute post-migration provider configuration.
	// None for postgres.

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
